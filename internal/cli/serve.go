package cli

import (
	"container/list"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"bino.bi/bino/internal/engine"
	"bino.bi/bino/internal/hooks"
	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/plugin"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

const defaultServePort = 8080

// defaultServeDataMode differs from preview and build: a served page carries
// its rows itself, so it does not depend on a second request.
const defaultServeDataMode = render.DataModeInline

// newServeCommand creates the serve subcommand for production serving.
// Unlike preview, serve:
//   - Does not watch for file changes
//   - Renders on-demand per request (with caching)
//   - Uses query parameters for dynamic variable substitution
//   - Serves a single LiveReportArtefact with navigation
func newServeCommand() *cobra.Command { //nolint:gocognit // grandfathered complexity - refactor before extending
	var (
		port           int
		workdir        string
		live           string
		logSQL         bool
		addr           string
		dataMode       string
		dataValidation string
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve a live report application for production",
		Long: strings.TrimSpace(`Serve a LiveReportArtefact as a production web application.
Unlike preview, serve does not watch for file changes and renders on-demand
per request. Query parameters defined in the LiveReportArtefact spec are
substituted into report documents using ${VAR} syntax.

Environment knobs:
  - BNR_MAX_QUERY_ROWS (default 100k)
  - BNR_MAX_QUERY_DURATION_MS (default 60s)
  - BNR_CDN_MAX_BYTES (default 50 MB)
  - BNR_CDN_TIMEOUT_MS (default 10s)`),
		Example: strings.TrimSpace(`  bino serve --live my-dashboard
  bino serve --live my-dashboard --port 8080
  bino serve --live my-dashboard --work-dir ./reports --addr 0.0.0.0:8080`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			datasource.SetGatewayReuse(datasource.LiveGatewayReuse)
			ctx := cmd.Context()
			logger := logx.FromContext(ctx).Channel("serve")

			env, err := initCommandEnv(ctx, cmd, workdir, "serve", logger)
			if err != nil {
				return err
			}
			if env.PluginManager != nil {
				defer env.PluginManager.ShutdownAll(ctx)
			}

			port = env.Resolver.ResolveInt("port", "port", port)
			logSQL = env.Resolver.ResolveBool("log-sql", "log-sql", logSQL)
			live = env.Resolver.ResolveString("live", "live", live)
			resolvedDataMode, dataValidationMode, err := resolveServeModes(env.Resolver, dataMode, dataValidation)
			if err != nil {
				return err
			}

			// Determine listen address
			if addr == "" {
				addr = fmt.Sprintf("127.0.0.1:%d", port)
			}

			// Validate --live flag is provided
			if live == "" {
				return ConfigErrorf("--live flag is required: specify the name of a LiveReportArtefact to serve")
			}

			if err := engine.CheckServeSupport(env.EngineVersion); err != nil {
				return ConfigError(err)
			}

			logger.Infof("Starting serve on %s", addr)
			logger.Infof("Project directory %s", env.ProjectRoot)
			logger.Infof("Serving LiveReportArtefact %q", live)

			queryLogger := newQueryLogger(ctx, logger, logSQL)

			// Create a shared DuckDB session for the lifetime of the serve process.
			// Extensions are loaded once; views and queries reuse the session.
			duckdbOpts, err := duckdb.DefaultOptions()
			if err != nil {
				return RuntimeError(err)
			}
			duckdbOpts.QueryLogger = queryLogger
			sharedSession, err := duckdb.OpenSession(ctx, duckdbOpts)
			if err != nil {
				return RuntimeError(err)
			}
			defer sharedSession.Close() //nolint:errcheck // in-memory session teardown at shutdown

			if err := sharedSession.InstallAndLoadExtensions(ctx, duckdb.DefaultExtensions()); err != nil {
				return RuntimeError(err)
			}

			// Load documents once at startup
			docs, err := config.LoadDirWithOptions(ctx, env.ProjectRoot, config.LoadOptions{KindProvider: env.PluginRegistry})
			if err != nil {
				return ConfigError(err)
			}

			// Collect live artifacts and find the requested one
			liveArtefacts, err := config.CollectLiveArtefacts(docs)
			if err != nil {
				return ConfigError(err)
			}

			liveArtefact := config.FindLiveArtefact(liveArtefacts, live)
			if liveArtefact == nil {
				var available []string
				for _, la := range liveArtefacts {
					available = append(available, la.Document.Name)
				}
				if len(available) == 0 {
					return ConfigErrorf("LiveReportArtefact %q not found; no LiveReportArtefact documents exist", live)
				}
				return ConfigErrorf("LiveReportArtefact %q not found; available: %s", live, strings.Join(available, ", "))
			}

			if err := checkServeParams(ctx, *liveArtefact, docs, env.PluginRegistry); err != nil {
				return ConfigError(err)
			}

			// Collect report artifacts for validation
			artifacts, err := config.CollectArtefacts(docs)
			if err != nil {
				return ConfigError(err)
			}

			// Validate the live artifact
			if err := validateLiveArtefact(*liveArtefact, artifacts, docs); err != nil {
				return ConfigError(err)
			}

			// Build artifact lookup map
			artefactMap := make(map[string]config.Artifact, len(artifacts))
			for _, a := range artifacts {
				artefactMap[a.Document.Name] = a
			}

			// Generate PWA payloads (manifest, service worker, icon assets)
			// when the artefact opts in via spec.pwa. Icon files are resolved
			// here so a missing file fails at startup, not at request time.
			pwaContent, err := serve.BuildPWAContent(*liveArtefact, docs, env.EngineVersion)
			if err != nil {
				return ConfigError(err)
			}

			// Create the server
			server, err := httpserver.New(serveServerConfig(addr, env.CacheDir, logger.Channel("server")))
			if err != nil {
				return RuntimeError(err)
			}

			// Run pre-serve hook (once, before route setup)
			serveHookEnv := hooks.HookEnv{
				Mode:         "serve",
				Workdir:      env.ProjectRoot,
				ReportID:     env.ProjectCfg.ReportID,
				Verbose:      logx.DebugEnabled(ctx),
				ListenAddr:   addr,
				LiveArtefact: live,
			}
			if err := env.HookRunner.Run(ctx, "pre-serve", serveHookEnv); err != nil {
				return RuntimeError(err)
			}

			// Set up plugin integration for serve pipeline.
			var servePluginOpts *render.PluginOptions
			var servePostRenderHook func(context.Context, []byte) ([]byte, error)
			var servePostDatasetHook func(context.Context, []pipeline.DatasetPayload) error
			var serveHostSvcRef *plugin.BinoHostServer
			if env.PluginManager != nil {
				serveHostSvcRef = env.PluginManager.HostService()
				serveHostSvcRef.SetDocuments(plugin.DocumentsFromConfig(docs))
				serveHostSvcRef.SetDefaultDuckDBOpener()
			}
			if env.PluginRegistry != nil {
				servePluginOpts = plugin.BuildRenderOptions(ctx, env.PluginRegistry, env.ProjectRoot, "preview")
				hookBus := plugin.NewHookBus(env.PluginRegistry, logger.Channel("plugin-hooks"))
				servePostRenderHook = func(hookCtx context.Context, htmlData []byte) ([]byte, error) {
					modified, _, err := hookBus.DispatchPostRenderHTML(hookCtx, htmlData)
					return modified, err
				}
				servePostDatasetHook = func(hookCtx context.Context, datasets []pipeline.DatasetPayload) error {
					pluginDatasets := make([]plugin.DatasetPayload, len(datasets))
					for i, ds := range datasets {
						pluginDatasets[i] = plugin.DatasetPayload{Name: ds.Name, JSONRows: ds.JSONRows, Columns: ds.Columns}
					}
					if serveHostSvcRef != nil {
						serveHostSvcRef.SetDatasets(pluginDatasets)
					}
					_, _, err := hookBus.DispatchPostDatasetExecute(hookCtx, pluginDatasets)
					return err
				}
			}
			servePluginOpts = applyServeDataMode(servePluginOpts, resolvedDataMode)
			if servePluginOpts != nil {
				server.SetPluginAssets(servePluginOpts.AssetHandler)
			}

			// Set up routes and assets
			routeSetup, err := setupServeRoutes(serveRouteConfig{
				LiveArtefact:       *liveArtefact,
				ArtefactMap:        artefactMap,
				HookRunner:         env.HookRunner,
				HookEnv:            serveHookEnv,
				Logger:             logger,
				Workdir:            env.ProjectRoot,
				BaseDocs:           docs,
				QueryLogger:        queryLogger,
				EngineVersion:      env.EngineVersion,
				Session:            sharedSession,
				KindProvider:       env.PluginRegistry,
				PluginOptions:      servePluginOpts,
				PostRenderHTMLHook: servePostRenderHook,
				PostDatasetHook:    servePostDatasetHook,
				HostService:        serveHostSvcRef,
				Server:             server,
				PWA:                pwaContent,
				DataValidation:     dataValidationMode,
			})
			if err != nil {
				return ConfigError(err)
			}
			server.SetContentRoutes(routeSetup.RouteMap)
			if routeSetup.RootContent != nil {
				server.SetContentFunc(routeSetup.RootContent)
			}
			serveAssets := collectServeAssets(ctx, logger, *liveArtefact, artefactMap, env.ProjectRoot, docs, env.EngineVersion, sharedSession, servePluginOpts, servePostRenderHook, servePostDatasetHook)
			if pwaContent != nil {
				// Icons referenced only by the pwa block are not harvested by
				// the pre-render pass above, so register them explicitly.
				serveAssets = append(serveAssets, pipeline.ConvertLocalAssets(pwaContent.LocalAssets)...)
			}
			server.SetLocalAssets(serveAssets)

			url := server.URL()
			logger.Successf("Serving at %s", url)
			logger.Infof("Press Ctrl+C to stop")

			if err := server.Start(ctx); err != nil {
				return RuntimeError(err)
			}
			return nil
		},
	}

	cmd.Flags().IntVarP(&port, "port", "p", defaultServePort, "Port to run the server on")
	cmd.Flags().StringVarP(&workdir, "work-dir", "w", ".", "Working directory containing bino manifests")
	cmd.Flags().StringVar(&live, "live", "", "Name of the LiveReportArtefact to serve (required)")
	cmd.Flags().BoolVar(&logSQL, "log-sql", false, "Log all executed SQL queries to terminal")
	cmd.Flags().StringVar(&addr, "addr", "", "Full listen address (overrides --port, e.g. 0.0.0.0:8080)")
	cmd.Flags().StringVar(&dataMode, "data-mode", defaultServeDataMode,
		"Dataset/datasource delivery: 'inline' embeds gzip+base64 in the HTML (default), 'url' fetches data via HTTP from the bino server")
	cmd.Flags().StringVar(&dataValidation, "data-validation", "warn",
		"Data validation mode: 'fail' answers with an error page, 'warn' logs and continues, 'off' skips validation")

	return cmd
}

// serveShutdownTimeout leaves time to end before the 30 seconds that
// Kubernetes gives a pod by default.
const serveShutdownTimeout = 25 * time.Second

// serveServerConfig is the HTTP server configuration of serve. Its pages and
// data bodies are one viewer's result, so no cache may store them.
func serveServerConfig(addr, cacheDir string, logger logx.Logger) httpserver.Config {
	return httpserver.Config{
		ListenAddr:      addr,
		CacheDir:        cacheDir,
		Logger:          logger,
		NoStore:         true,
		Public:          true,
		Command:         "serve",
		ShutdownTimeout: serveShutdownTimeout,
	}
}

// serveRequest is one request to a route of the LiveReportArtefact.
type serveRequest struct {
	cfg       *serveRouteConfig
	templates *config.RequestTemplates
	cache     *serveRenderCache
	routePath string
	routeSpec config.LiveRouteSpec
}

const serveContentType = "text/html; charset=utf-8"

// handle answers a request: the parameter form when a value is missing or not
// allowed, else the page.
func (r *serveRequest) handle(ctx context.Context, cacheKey func(params map[string]string) string) (body []byte, contentType string, err error) {
	cfg := r.cfg
	reqInfo := httpserver.GetRequestInfo(ctx)
	validation := serve.ValidateAndMergeQueryParams(r.routeSpec, reqInfo.Query)
	if !validation.IsValid() {
		return r.form(ctx, reqInfo, validation.MissingNames)
	}
	page := func(entry *serveRenderEntry, docs []config.Document) ([]byte, string, error) {
		constraintCtx, err := r.optionContext(docs)
		if err != nil {
			return nil, "", err
		}
		return serve.BuildHTML(ctx, entry.frameHTML, entry.contextHTML, cfg.LiveArtefact, r.routePath, r.routeSpec, reqInfo.RawQuery, cfg.Workdir, docs, constraintCtx, cfg.Session), serveContentType, nil
	}

	key := cacheKey(validation.Params)
	if entry, ok := r.cache.Get(key); ok {
		docs, err := r.optionDocs(ctx, validation.Values)
		if err != nil {
			return nil, "", err
		}
		return page(entry, docs)
	}

	docs, err := r.runDocs(ctx, validation.Values)
	var result pipeline.FrameRenderResult
	if err == nil {
		if cfg.HostService != nil {
			hostDocs, err := config.WithValues(docs, validation.Values)
			if err != nil {
				return nil, "", err
			}
			cfg.HostService.SetDocuments(plugin.DocumentsFromConfig(hostDocs))
		}
		result, err = r.draw(ctx, docs, validation.Values, pipeline.FrameRenderOptions{
			QueryLogger:        cfg.QueryLogger,
			EngineVersion:      cfg.EngineVersion,
			DataValidation:     cfg.DataValidation,
			Session:            cfg.Session,
			PluginOptions:      cfg.PluginOptions,
			PostRenderHTMLHook: cfg.PostRenderHTMLHook,
			PostDatasetHook:    cfg.PostDatasetHook,
		})
		if err == nil {
			err = result.DataErr
		}
	}
	var refused *config.RefusedValueError
	if errors.As(err, &refused) {
		return r.form(ctx, reqInfo, refused.Names)
	}
	if err != nil {
		if ctx.Err() == nil { // a canceled render has not failed
			cfg.Logger.Errorf("Render failed for route %s: %v", r.routePath, err)
		}
		return nil, "", err
	}
	diagnostics := cfg.Logger.Channel("datasource")
	if r.routeSpec.Artifact != "" {
		diagnostics = diagnostics.Channel(r.routeSpec.Artifact)
	}
	pipeline.LogDiagnostics(diagnostics, result.Diagnostics)

	entry := &serveRenderEntry{
		frameHTML:   serve.WithStyles(result.FrameHTML),
		contextHTML: result.ContextHTML,
		assets:      result.LocalAssets,
		emitted:     result.EmittedData,
	}
	if ctx.Err() == nil { // a canceled render can have gaps
		r.cache.Set(key, entry)
	}
	return page(entry, docs)
}

// form returns the parameter form. names are the params without a usable
// value, or references that a param provides, like NAME_max.
func (r *serveRequest) form(ctx context.Context, reqInfo httpserver.RequestInfo, names []string) (body []byte, contentType string, err error) {
	query := maps.Clone(reqInfo.Query)
	var missing []string
	for {
		for _, p := range r.routeSpec.QueryParams {
			if slices.Contains(names, p.Name) || slices.Contains(names, p.Name+"_max") || slices.Contains(names, p.Name+"_LABEL") {
				missing = append(missing, p.Name)
				delete(query, p.Name)
				delete(query, p.Name+"_max")
			}
		}
		// The options of a select can depend on the values that are left.
		docs, err := r.optionDocs(ctx, serve.ValidateAndMergeQueryParams(r.routeSpec, query).Values)
		var refused *config.RefusedValueError
		if errors.As(err, &refused) {
			names = refused.Names
			continue
		}
		if err != nil {
			return nil, "", err
		}
		constraintCtx, err := r.optionContext(docs)
		if err != nil {
			return nil, "", err
		}
		options := serve.ResolveDatasetOptions(ctx, r.cfg.Workdir, docs, constraintCtx, r.routeSpec, r.cfg.Session)
		return serve.BuildMissingParamsHTML(r.cfg.LiveArtefact, r.routePath, r.routeSpec, reqInfo.RawQuery, missing, options, r.cfg.EngineVersion), serveContentType, nil
	}
}

// optionDocs returns the documents to resolve the select options of the route
// with. Only options that come from a DataSet need the values of the request.
func (r *serveRequest) optionDocs(ctx context.Context, values config.QueryValues) ([]config.Document, error) {
	for _, p := range r.routeSpec.QueryParams {
		if p.Options != nil && p.Options.Dataset != "" {
			return r.runDocs(ctx, values)
		}
	}
	return r.cfg.BaseDocs, nil
}

// runDocs returns the documents of fill for a run on the shared session.
func (r *serveRequest) runDocs(ctx context.Context, values config.QueryValues) ([]config.Document, error) {
	// What this request does not have can be there from the last run.
	if err := datasource.Unregister(ctx, r.cfg.Session, r.cfg.lastRun); err != nil {
		return nil, err
	}
	docs, err := r.fill(ctx, values)
	if err == nil {
		r.cfg.lastRun = docs
	}
	return docs, err
}

// fill returns the documents with the values of a request to the route.
func (r *serveRequest) fill(ctx context.Context, values config.QueryValues) ([]config.Document, error) {
	kind, name := r.artefactName()
	return r.templates.Fill(ctx, values, kind, name)
}

// artefactName names the document that the constraints on the route are checked
// against.
func (r *serveRequest) artefactName() (kind, name string) {
	if r.routeSpec.Artifact != "" {
		return "ReportArtefact", r.routeSpec.Artifact
	}
	return "LiveReportArtefact", r.cfg.LiveArtefact.Document.Name
}

// artefactDoc returns the document of artefactName from docs.
func (r *serveRequest) artefactDoc(docs []config.Document) (config.Document, error) {
	kind, name := r.artefactName()
	i := slices.IndexFunc(docs, func(doc config.Document) bool { return doc.Kind == kind && doc.Name == name })
	if i < 0 {
		return config.Document{}, fmt.Errorf("%s %s not found", kind, name)
	}
	return docs[i], nil
}

// optionContext returns what the constraints of docs are checked against for
// the options of a select. A constraint that cannot be evaluated is an error of
// the page, not of its options.
func (r *serveRequest) optionContext(docs []config.Document) (*spec.ConstraintContext, error) {
	doc, err := r.artefactDoc(docs)
	if err != nil {
		return nil, err
	}
	constraintCtx, err := config.ServeConstraintContext(doc)
	if err != nil {
		return nil, err
	}
	constraintCtx.KeepUnknown = true
	return constraintCtx, nil
}

// serveRouteConfig holds configuration for setting up serve routes.
type serveRouteConfig struct {
	LiveArtefact       config.LiveArtefact
	ArtefactMap        map[string]config.Artifact
	HookRunner         *hooks.Runner
	HookEnv            hooks.HookEnv
	Logger             logx.Logger
	Workdir            string
	BaseDocs           []config.Document
	QueryLogger        func(string)
	EngineVersion      string
	Session            *duckdb.Session
	KindProvider       config.KindProvider
	PluginOptions      *render.PluginOptions
	PostRenderHTMLHook func(ctx context.Context, html []byte) ([]byte, error)
	PostDatasetHook    func(ctx context.Context, datasets []pipeline.DatasetPayload) error
	HostService        *plugin.BinoHostServer
	// Server serves the dataset/datasource payloads of the rendered pages
	// when the renderer runs in url mode. May be nil in inline mode.
	Server *httpserver.Server
	// PWA holds the generated manifest and service worker; nil when the
	// artefact has no spec.pwa block.
	PWA *serve.PWAContent
	// DataValidation is the --data-validation mode.
	DataValidation dataset.DataValidationMode

	// lastRun are the documents of the last run on Session. A name in them can
	// hold a request value.
	lastRun []config.Document
}

// serveRouteSetup holds the results of route setup.
type serveRouteSetup struct {
	RouteMap    map[string]httpserver.ContentFunc
	RootContent httpserver.ContentFunc // nil if "/" not in routes
}

// setupServeRoutes builds the route map and root content function from a LiveReportArtefact.
func setupServeRoutes(cfg serveRouteConfig) (*serveRouteSetup, error) {
	// The manifests are parsed once. Requests only fill in their values.
	templates, err := config.NewRequestTemplates(cfg.BaseDocs, cfg.LiveArtefact.Spec.QueryParamNames(), nil, cfg.KindProvider)
	if err != nil {
		return nil, err
	}
	cfg.lastRun = cfg.BaseDocs // the run that collects the assets at the start
	renderCache := newServeRenderCache()
	if cfg.Server != nil {
		cfg.Server.SetDataFunc(renderCache.data)
	}
	routeMap := make(map[string]httpserver.ContentFunc)

	// renderMu serializes request handling across the shared DuckDB session:
	// renders execute ATTACH and CREATE OR REPLACE VIEW with request-scoped
	// ${VAR} values, so concurrent renders would race on session bookkeeping
	// and could read another request's views. See pkg/duckdb.Session docs.
	var renderMu sync.Mutex

	for path, route := range cfg.LiveArtefact.Spec.Routes {
		request := &serveRequest{cfg: &cfg, templates: templates, cache: renderCache, routePath: path, routeSpec: route}
		answer := request.layoutPages
		if route.Artifact != "" {
			if _, ok := cfg.ArtefactMap[route.Artifact]; !ok {
				return nil, fmt.Errorf("route %q references unknown artefact %q", path, route.Artifact)
			}
			answer = request.artefact
		}
		routeMap[path] = func(reqCtx context.Context) ([]byte, string, error) {
			reqCtx = logx.WithLogger(reqCtx, cfg.Logger)
			if err := cfg.HookRunner.Run(reqCtx, "pre-request", cfg.HookEnv); err != nil {
				return nil, "", err
			}
			renderMu.Lock()
			defer renderMu.Unlock()
			return answer(reqCtx)
		}
	}

	// PWA serving paths. These are reserved route paths
	// (config.ReservedLiveRoutePaths), so they can never collide with a
	// tenant route. They must live in the route map: once the map is
	// non-empty, lookupContentFunc hard-404s any path not present.
	if cfg.PWA != nil {
		routeMap["/manifest.webmanifest"] = httpserver.StaticContent(cfg.PWA.Manifest, "application/manifest+json")
		routeMap["/sw.js"] = httpserver.StaticContent(cfg.PWA.ServiceWorker, "text/javascript; charset=utf-8")
	}

	return &serveRouteSetup{RouteMap: routeMap, RootContent: routeMap["/"]}, nil
}

// resolveServeModes reads --data-mode and --data-validation, from the flag or
// from bino.toml.
func resolveServeModes(r *pathutil.ArgResolver, dataMode, dataValidation string) (string, dataset.DataValidationMode, error) {
	data, err := resolveServeDataMode(r.ResolveString("data-mode", "data-mode", dataMode))
	if err != nil {
		return "", "", RuntimeError(err)
	}
	validation, err := resolveDataValidationMode(r.ResolveString("data-validation", "data-validation", dataValidation))
	if err != nil {
		return "", "", ConfigError(err)
	}
	return data, validation, nil
}

// resolveServeDataMode validates the --data-mode value of serve. An empty
// value, from the flag or from bino.toml, means the serve default.
func resolveServeDataMode(s string) (string, error) {
	if strings.TrimSpace(s) == "" {
		s = defaultServeDataMode
	}
	return normalizeDataMode(s)
}

// applyServeDataMode configures url-mode data emission on the serve plugin
// options; any other mode returns opts unchanged. DataBaseURL is deliberately
// left empty so the renderer emits relative, same-origin data URLs
// (/__bino/data/...): serve binds one host (e.g. 127.0.0.1) but clients may
// load the page via another (localhost, a reverse-proxy hostname), and the
// data route sends no CORS headers, so an absolute base pinned to the bind
// address makes every data fetch fail cross-origin ("No Data"). Relative
// URLs are fetched by every supported engine (the >=1.0.0-alpha.19 floor
// postdates same-origin path support, added in alpha.14).
func applyServeDataMode(opts *render.PluginOptions, resolvedDataMode string) *render.PluginOptions {
	if resolvedDataMode != render.DataModeURL {
		return opts
	}
	if opts == nil {
		opts = &render.PluginOptions{}
	}
	opts.DataMode = render.DataModeURL
	return opts
}

// validateLiveArtefact checks live against docs, the documents of the project.
// serve does not start when it fails, and lint reports it.
func validateLiveArtefact(live config.LiveArtefact, artifacts []config.Artifact, docs []config.Document) error {
	layoutPageNames, dataSetNames := make(map[string]struct{}), make(map[string]struct{})
	for _, doc := range docs {
		switch doc.Kind {
		case "LayoutPage":
			layoutPageNames[doc.Name] = struct{}{}
		case "DataSet":
			dataSetNames[doc.Name] = struct{}{}
		}
	}
	assetInfos, err := collectAssetInfos(docs)
	if err != nil {
		return err
	}
	return config.ValidateLiveArtefact(live, artifacts, layoutPageNames, dataSetNames, assetInfos)
}

// collectAssetInfos summarizes the project's Asset documents for
// ValidateLiveArtefact's PWA icon checks (spec.type and whether the source is
// a local file).
func collectAssetInfos(docs []config.Document) (map[string]config.AssetInfo, error) {
	assetInfos := make(map[string]config.AssetInfo)
	for _, doc := range docs {
		if doc.Kind != "Asset" {
			continue
		}
		var payload struct {
			Spec struct {
				Type   string `json:"type"`
				Source struct {
					LocalPath string `json:"localPath"`
				} `json:"source"`
			} `json:"spec"`
		}
		if err := json.Unmarshal(doc.Raw, &payload); err != nil {
			return nil, fmt.Errorf("parse Asset %s: %w", doc.Name, err)
		}
		assetInfos[doc.Name] = config.AssetInfo{
			Type:         payload.Spec.Type,
			HasLocalPath: payload.Spec.Source.LocalPath != "",
		}
	}
	return assetInfos, nil
}

// collectServeAssets pre-renders routes to collect all local assets needed for serving.
func collectServeAssets(
	ctx context.Context, logger logx.Logger, liveArtefact config.LiveArtefact,
	artefactMap map[string]config.Artifact, watchDir string, docs []config.Document,
	engineVersion string, session *duckdb.Session, pluginOpts *render.PluginOptions,
	postRenderHook func(context.Context, []byte) ([]byte, error),
	postDatasetHook func(context.Context, []pipeline.DatasetPayload) error,
) []httpserver.LocalAsset {
	allAssets := make([]httpserver.LocalAsset, 0)
	for _, route := range liveArtefact.Spec.Routes {
		if route.Artifact != "" {
			art := artefactMap[route.Artifact]
			renderResult, err := pipeline.RenderArtefactFrameAndContextWithModeAndOptions(ctx, watchDir, docs, art, spec.ModeServe, pipeline.FrameRenderOptions{
				EngineVersion:      engineVersion,
				Session:            session,
				PluginOptions:      pluginOpts,
				PostRenderHTMLHook: postRenderHook,
				PostDatasetHook:    postDatasetHook,
			})
			if err != nil {
				logger.Warnf("Could not pre-render artefact %s for asset collection: %v", art.Document.Name, err)
				continue
			}
			allAssets = append(allAssets, pipeline.ConvertLocalAssets(renderResult.LocalAssets)...)
		} else {
			renderResult, err := pipeline.RenderPagesFrameAndContext(ctx, watchDir, docs, liveArtefact.Document, liveArtefact.Spec.Language, route.LayoutPages, pipeline.FrameRenderOptions{
				EngineVersion:      engineVersion,
				Session:            session,
				PluginOptions:      pluginOpts,
				PostRenderHTMLHook: postRenderHook,
				PostDatasetHook:    postDatasetHook,
			})
			if err != nil {
				logger.Warnf("Could not pre-render layoutPages route for asset collection: %v", err)
				continue
			}
			allAssets = append(allAssets, pipeline.ConvertLocalAssets(renderResult.LocalAssets)...)
		}
	}
	return allAssets
}

// maxServeRenderCacheEntries bounds the render cache. Every distinct
// query-param combination creates an entry and params arrive from untrusted
// clients, so an unbounded map is a memory-growth vector on the production
// serve surface.
const maxServeRenderCacheEntries = 100

// serveRenderCache provides thread-safe caching for rendered content with
// LRU eviction once maxServeRenderCacheEntries is exceeded.
type serveRenderCache struct {
	mu    sync.Mutex
	cache map[string]*list.Element
	lru   *list.List // front=oldest, back=most recently used
}

// serveRenderCacheItem is the LRU list element value; it stores its own key
// so eviction can delete the map entry in O(1).
type serveRenderCacheItem struct {
	key   string
	entry *serveRenderEntry
}

type serveRenderEntry struct {
	frameHTML   []byte
	contextHTML []byte
	assets      []render.LocalAsset
	// emitted is the set of dataset/datasource bodies the page fetches in url
	// mode. The data route serves them from here (see data), so a body is
	// available for as long as the page that points at it is cached.
	emitted []render.EmittedData
}

func newServeRenderCache() *serveRenderCache {
	return &serveRenderCache{
		cache: make(map[string]*list.Element),
		lru:   list.New(),
	}
}

func (c *serveRenderCache) Get(key string) (*serveRenderEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	c.lru.MoveToBack(elem)
	item, _ := elem.Value.(*serveRenderCacheItem)
	return item.entry, true
}

func (c *serveRenderCache) Set(key string, entry *serveRenderEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.cache[key]; ok {
		item, _ := elem.Value.(*serveRenderCacheItem)
		item.entry = entry
		c.lru.MoveToBack(elem)
		return
	}
	c.cache[key] = c.lru.PushBack(&serveRenderCacheItem{key: key, entry: entry})
	for c.lru.Len() > maxServeRenderCacheEntries {
		oldest := c.lru.Front()
		item, _ := oldest.Value.(*serveRenderCacheItem)
		delete(c.cache, item.key)
		c.lru.Remove(oldest)
	}
}

// data returns the body of a dataset/datasource payload that a cached page
// references. A page holds few payloads and the cache is small, so it scans,
// newest page first.
func (c *serveRenderCache) data(kind, name, hash string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for elem := c.lru.Back(); elem != nil; elem = elem.Prev() {
		item, _ := elem.Value.(*serveRenderCacheItem)
		for _, e := range item.entry.emitted {
			if e.Kind == kind && e.Name == name && e.Hash == hash {
				return e.Body, true
			}
		}
	}
	return nil, false
}

// artefact answers a request to a route with a ReportArtefact.
func (r *serveRequest) artefact(ctx context.Context) (body []byte, contentType string, err error) {
	name := r.routeSpec.Artifact
	// The default of one route can be a request value on another one.
	cacheKey := func(params map[string]string) string { return r.routePath + " " + buildCacheKey(name, params) }
	return r.handle(ctx, cacheKey)
}

// layoutPages answers a request to a route with layoutPages.
func (r *serveRequest) layoutPages(ctx context.Context) (body []byte, contentType string, err error) {
	// Two routes can list the same pages and still render differently: in
	// another order, or with entry params that take different query params.
	cacheKey := func(params map[string]string) string {
		return r.routePath + " " + buildLayoutPagesCacheKey(r.routeSpec.LayoutPages, params)
	}
	return r.handle(ctx, cacheKey)
}

// draw renders the route from docs, the documents with values.
func (r *serveRequest) draw(ctx context.Context, docs []config.Document, values config.QueryValues, opts pipeline.FrameRenderOptions) (pipeline.FrameRenderResult, error) {
	cfg := r.cfg
	if name := r.routeSpec.Artifact; name != "" {
		artefacts, err := config.CollectArtefacts(docs)
		if err != nil {
			return pipeline.FrameRenderResult{}, err
		}
		i := slices.IndexFunc(artefacts, func(a config.Artifact) bool { return a.Document.Name == name })
		if i < 0 {
			return pipeline.FrameRenderResult{}, fmt.Errorf("artefact %s not found", name)
		}
		return pipeline.RenderArtefactFrameAndContextWithModeAndOptions(ctx, cfg.Workdir, docs, artefacts[i], spec.ModeServe, opts)
	}
	live, err := r.artefactDoc(docs)
	if err != nil {
		return pipeline.FrameRenderResult{}, err
	}
	// Select the route's pages like a ReportArtefact does: globs, entry
	// params, a page listed more than once, and route order.
	refs := r.templates.LayoutPages(live.Name, r.routePath, r.routeSpec.LayoutPages, values)
	docs = withQueryParamDefaults(selectablePages(docs, cfg.BaseDocs), values)
	return pipeline.RenderPagesFrameAndContext(ctx, cfg.Workdir, docs, live, cfg.LiveArtefact.Spec.Language, refs, opts)
}

// selectablePages returns docs without the LayoutPages that the startup load
// does not have: their name takes a query param. Such a page must not match a
// glob of the route.
func selectablePages(docs, baseDocs []config.Document) []config.Document {
	known := make(map[string]struct{})
	for _, doc := range baseDocs {
		if doc.Kind == "LayoutPage" {
			known[doc.Name] = struct{}{}
		}
	}
	return slices.DeleteFunc(slices.Clone(docs), func(doc config.Document) bool {
		_, ok := known[doc.Name]
		return doc.Kind == "LayoutPage" && !ok
	})
}

// withQueryParamDefaults makes each query param the default of the LayoutPage
// param with the same name. The page selector then uses it wherever a
// layoutPages entry does not set that param itself. The end of a range counts
// only for a param without a default.
func withQueryParamDefaults(docs []config.Document, values config.QueryValues) []config.Document {
	result := slices.Clone(docs)
	for i, doc := range result {
		if doc.Kind != "LayoutPage" || len(doc.Params) == 0 {
			continue
		}
		params := slices.Clone(doc.Params)
		for j, param := range params {
			_, sent := values.Sent[param.Name]
			_, hasDefault := values.Defaults[param.Name]
			_, isRangeEnd := values.RangeEnds[param.Name]
			if sent || hasDefault || isRangeEnd && param.Default == nil {
				value := config.QueryReference(param.Name)
				params[j].Default = &value
				result[i].Given.Params = append(result[i].Given.Params, param.Name)
			}
		}
		result[i].Params = params
	}
	return result
}

// buildLayoutPagesCacheKey creates a cache key from layout page refs and sorted query params.
func buildLayoutPagesCacheKey(layoutPages config.LayoutPagesOrRefs, params map[string]string) string {
	// Build page+params strings and sort for consistent key
	pageKeys := make([]string, 0, len(layoutPages))
	for _, ref := range layoutPages {
		pageKey := ref.Page
		if len(ref.Params) > 0 {
			// Include params in the key
			paramParts := make([]string, 0, len(ref.Params))
			for k, v := range ref.Params {
				paramParts = append(paramParts, k+"="+v)
			}
			sort.Strings(paramParts)
			pageKey += "#" + strings.Join(paramParts, ",")
		}
		pageKeys = append(pageKeys, pageKey)
	}
	sort.Strings(pageKeys)
	key := "layoutPages:" + strings.Join(pageKeys, ";")

	if len(params) == 0 {
		return key
	}

	// Sort keys for consistent cache key
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+url.QueryEscape(params[k]))
	}

	return key + "?" + strings.Join(parts, "&")
}

// buildCacheKey creates a cache key from artifact name and sorted query params.
// Values come from the request and are escaped, so a value cannot imitate the
// separators of the key and collide with another parameter set.
func buildCacheKey(artefactName string, params map[string]string) string {
	if len(params) == 0 {
		return artefactName
	}

	// Sort keys for consistent cache key
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	sb.WriteString(artefactName)
	for _, k := range keys {
		sb.WriteByte('?')
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(url.QueryEscape(params[k]))
	}
	return sb.String()
}
