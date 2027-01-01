package cli

import (
	"cmp"
	"container/list"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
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

const (
	defaultServePort     = 8080
	defaultServeCacheTTL = 5 * time.Minute
)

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
		cacheTTL       time.Duration
		basePath       string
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
				// A page that still renders after the stop signal needs them.
				env.PluginManager.OutliveContext()
				defer stopServePlugins(ctx, env.PluginManager)
			}

			port = env.Resolver.ResolveInt("port", "port", port)
			logSQL = env.Resolver.ResolveBool("log-sql", "log-sql", logSQL)
			live = env.Resolver.ResolveString("live", "live", live)
			resolvedDataMode, dataValidationMode, err := resolveServeModes(env.Resolver, dataMode, dataValidation)
			if err != nil {
				return err
			}

			if cacheTTL, err = resolveServeCacheTTL(env.Resolver, cacheTTL); err != nil {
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
			warnUndefinedDatasets(ctx, logger, env.ProjectRoot, docs)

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

			if err := setServeBasePath(env.Resolver, basePath, liveArtefact); err != nil {
				return err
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
			// The header and the footer of the shell are the same kind of case.
			pwaContent, extraFiles, err := buildServeExtras(liveArtefact, docs, env.EngineVersion)
			if err != nil {
				return ConfigError(err)
			}

			// Create the server
			serverConfig := serveServerConfig(addr, env.CacheDir, logger.Channel("server"))
			serverConfig.BasePath = liveArtefact.BasePath
			server, err := httpserver.New(serverConfig)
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
				CacheTTL:           cacheTTL,
			})
			if err != nil {
				return ConfigError(err)
			}
			server.SetContentRoutes(routeSetup.RouteMap)
			if routeSetup.RootContent != nil {
				server.SetContentFunc(routeSetup.RootContent)
			}
			// The pre-render pass finds only the files of the report pages.
			server.SetLocalAssets(append(routeSetup.collectAssets(ctx), pipeline.ConvertLocalAssets(extraFiles)...))

			url := server.URL() + liveArtefact.BasePath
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
	cmd.Flags().DurationVar(&cacheTTL, "cache-ttl", defaultServeCacheTTL,
		"How old a rendered page may be to answer another request, e.g. 30s or 1h. 0 renders the page for every request")
	cmd.Flags().StringVar(&basePath, "base-path", "", "Path of the app on its host, e.g. /dash for https://example.com/dash/")

	return cmd
}

// buildServeExtras builds what stands around the report pages: the content for
// spec.pwa, and the header and the footer in live. files are the images of both.
func buildServeExtras(live *config.LiveArtefact, docs []config.Document, engineVersion string) (pwa *serve.PWAContent, files []render.LocalAsset, err error) {
	if files, err = serve.BuildShell(live, docs); err != nil {
		return nil, nil, err
	}
	if pwa, err = serve.BuildPWAContent(*live, docs, engineVersion); err != nil {
		return nil, nil, err
	}
	if pwa != nil {
		files = append(files, pwa.LocalAssets...)
	}
	return pwa, files, nil
}

// serveShutdownTimeout leaves time to end before the 30 seconds that
// Kubernetes gives a pod by default.
const serveShutdownTimeout = 25 * time.Second

// stopServePlugins ends the plugins after the last request. The stop signal has
// ended ctx by then. The time is short, because all of it must fit into the 30
// seconds of serveShutdownTimeout.
func stopServePlugins(ctx context.Context, plugins *plugin.Manager) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	plugins.ShutdownAll(ctx)
}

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
	// turn has room for the one request that uses the shared DuckDB session:
	// renders execute ATTACH and CREATE OR REPLACE VIEW with request-scoped
	// ${VAR} values, so concurrent renders would race on session bookkeeping
	// and could read another request's views. See pkg/duckdb.Session docs.
	turn      chan struct{}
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
	fixed := serve.FixedParams(r.routeSpec, reqInfo.Header.Values(serve.FixedParamsHeader), validation.Params)
	if !validation.IsValid() {
		return r.form(ctx, reqInfo, fixed, validation.MissingNames, validation.Invalid)
	}
	entry, err := r.load(ctx, cacheKey(validation.Params), validation.Values, true)
	var refused *config.RefusedValueError
	if errors.As(err, &refused) {
		return r.form(ctx, reqInfo, fixed, nil, serve.RefusedParams(r.routeSpec, reqInfo.Query, refused.Names))
	}
	if err != nil {
		return nil, "", err
	}
	return serve.BuildHTML(entry.frameHTML, entry.contextHTML, cfg.LiveArtefact, r.routePath, r.routeSpec, reqInfo.RawQuery, fixed, entry.options, entry.readAt, cfg.EngineVersion), serveContentType, nil
}

// load returns the select options for the values of a request, and the page
// when withPage is set. What the cache has is there at once. For anything else
// the request waits for its turn, or until another request has loaded the same.
func (r *serveRequest) load(ctx context.Context, key string, values config.QueryValues, withPage bool) (*serveRenderEntry, error) {
	came := time.Now()
	stored, leave := r.cache.wait(key, came) // before Get, or a page stored in between is missed
	defer leave()
	if entry, ok := r.cache.Get(key, came); ok && len(entry.options.Failed) == 0 {
		return entry, nil
	}
	docs, err := r.fill(ctx, values) // a refused value does not wait
	if err != nil {
		return nil, err
	}
	select {
	case r.turn <- struct{}{}:
		defer func() { <-r.turn }()
	case entry := <-stored:
		return entry, nil
	case <-ctx.Done():
	}
	if err := ctx.Err(); err != nil { // the visitor is gone
		return nil, err
	}
	cached, ok := r.cache.Get(key, came)
	if ok && len(cached.options.Failed) == 0 {
		return cached, nil
	}

	entry := &serveRenderEntry{readAt: time.Now()}
	if err := r.startRun(ctx, docs); err != nil {
		return nil, err
	}
	if ok {
		*entry = *cached // only its options failed
	} else if withPage {
		if err := r.render(ctx, docs, values, entry); err != nil {
			return nil, err
		}
	}
	constraintCtx, err := r.optionContext(docs)
	if err != nil {
		return nil, err
	}
	entry.options = serve.ResolveDatasetOptions(ctx, r.cfg.Workdir, docs, constraintCtx, r.routeSpec, r.cfg.Session)
	if err := ctx.Err(); err != nil { // a canceled render can have gaps
		return nil, err
	}
	r.cache.Set(key, entry)
	return entry, nil
}

// render puts the page into entry. docs are the documents with values.
func (r *serveRequest) render(ctx context.Context, docs []config.Document, values config.QueryValues, entry *serveRenderEntry) error {
	cfg := r.cfg
	if cfg.HostService != nil {
		hostDocs, err := config.WithValues(docs, values)
		if err != nil {
			return err
		}
		cfg.HostService.SetDocuments(plugin.DocumentsFromConfig(hostDocs))
	}
	result, err := r.draw(ctx, docs, values, pipeline.FrameRenderOptions{
		QueryLogger:        cfg.QueryLogger,
		EngineVersion:      cfg.EngineVersion,
		DataValidation:     cfg.DataValidation,
		Session:            cfg.Session,
		PluginOptions:      cfg.PluginOptions,
		PostRenderHTMLHook: cfg.PostRenderHTMLHook,
		PostDatasetHook:    cfg.PostDatasetHook,
	})
	if err != nil {
		return err
	}
	if result.DataErr != nil {
		return result.DataErr
	}
	diagnostics := cfg.Logger.Channel("datasource")
	if r.routeSpec.Artifact != "" {
		diagnostics = diagnostics.Channel(r.routeSpec.Artifact)
	}
	pipeline.LogDiagnostics(diagnostics, result.Diagnostics)

	entry.frameHTML = serve.WithStyles(result.FrameHTML)
	entry.contextHTML = result.ContextHTML
	if cfg.Server != nil {
		cfg.Server.AddLocalAssets(pipeline.ConvertLocalAssets(result.LocalAssets))
	}
	entry.emitted = result.EmittedData
	return nil
}

// form returns the parameter form. missing are the params without a usable
// value, invalid those whose value was refused. fixed is the result of
// serve.FixedParams.
func (r *serveRequest) form(ctx context.Context, reqInfo httpserver.RequestInfo, fixed map[string][]string, missing []string, invalid []serve.InvalidParam) (body []byte, contentType string, err error) {
	query := maps.Clone(reqInfo.Query)
	for {
		for _, p := range invalid {
			missing = append(missing, p.Name)
		}
		for _, name := range missing {
			delete(query, name)
			delete(query, name+"_max")
		}
		var options serve.DatasetOptions
		if r.hasOptionSets() {
			// The options of a select can depend on the values that are left.
			left := serve.ValidateAndMergeQueryParams(r.routeSpec, query)
			entry, err := r.load(ctx, buildCacheKey("form "+r.routePath, left.Params), left.Values, false)
			var refused *config.RefusedValueError
			if errors.As(err, &refused) {
				more := serve.RefusedParams(r.routeSpec, query, refused.Names)
				// A refused default is not in the query and stays refused.
				if slices.ContainsFunc(more, func(p serve.InvalidParam) bool { return query[p.Name] != nil || query[p.Name+"_max"] != nil }) {
					invalid = append(invalid, more...)
					continue
				}
			}
			if err != nil {
				return nil, "", err
			}
			options = entry.options
		}
		httpserver.SetStatus(ctx, http.StatusBadRequest)
		return serve.BuildMissingParamsHTML(r.cfg.LiveArtefact, r.routePath, r.routeSpec, reqInfo.RawQuery, fixed, missing, invalid, options, r.cfg.EngineVersion), serveContentType, nil
	}
}

// hasOptionSets reports whether a select of the route takes its options from a
// DataSet.
func (r *serveRequest) hasOptionSets() bool {
	return slices.ContainsFunc(r.routeSpec.QueryParams, func(p config.LiveQueryParamSpec) bool {
		return p.Options != nil && p.Options.Dataset != ""
	})
}

// startRun prepares the shared session for a run with docs, the result of fill.
func (r *serveRequest) startRun(ctx context.Context, docs []config.Document) error {
	// What this request does not have can be there from the last run.
	if err := datasource.Unregister(ctx, r.cfg.Session, r.cfg.lastRun); err != nil {
		return err
	}
	r.cfg.lastRun = docs
	if !slices.ContainsFunc(docs, func(doc config.Document) bool {
		return doc.Kind == "ConnectionSecret" && (doc.VariesByRequest() || len(doc.Constraints) > 0)
	}) {
		return nil
	}
	// The cache for remote files knows the address and the ETag or date of a
	// file, but not the secret it was read with.
	_, err := r.cfg.Session.DB().ExecContext(ctx, "SET enable_external_file_cache = false")
	return err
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
	// Server serves the asset files of the rendered pages, and their
	// dataset/datasource payloads when the renderer runs in url mode. May be
	// nil in inline mode.
	Server *httpserver.Server
	// PWA holds the generated manifest and service worker; nil when the
	// artefact has no spec.pwa block.
	PWA *serve.PWAContent
	// DataValidation is the --data-validation mode.
	DataValidation dataset.DataValidationMode
	// CacheTTL is how old a page may be to answer another request. Zero means
	// that no page is used again.
	CacheTTL time.Duration

	// lastRun are the documents of the last run on Session. A name in them can
	// hold a request value.
	lastRun []config.Document
}

// serveRouteSetup holds the results of route setup.
type serveRouteSetup struct {
	RouteMap    map[string]httpserver.ContentFunc
	RootContent httpserver.ContentFunc // nil if "/" not in routes
	requests    map[string]*serveRequest
}

// setupServeRoutes builds the route map and root content function from a LiveReportArtefact.
func setupServeRoutes(cfg serveRouteConfig) (*serveRouteSetup, error) {
	// The manifests are parsed once. Requests only fill in their values.
	templates, err := config.NewRequestTemplates(cfg.BaseDocs, cfg.LiveArtefact.Spec.QueryParamNames(), nil, cfg.KindProvider)
	if err != nil {
		return nil, err
	}
	if basePath := cfg.LiveArtefact.BasePath; basePath != "" {
		var opts render.PluginOptions
		if cfg.PluginOptions != nil {
			opts = *cfg.PluginOptions
		}
		opts.BasePath = basePath
		cfg.PluginOptions = &opts
	}
	renderCache := newServeRenderCache(cfg.CacheTTL)
	if cfg.Server != nil {
		cfg.Server.SetDataFunc(renderCache.data)
	}
	routeMap := make(map[string]httpserver.ContentFunc)
	requests := make(map[string]*serveRequest)
	turn := make(chan struct{}, 1)

	cfg.LiveArtefact.Spec.Routes = maps.Clone(cfg.LiveArtefact.Spec.Routes) // the caller keeps its titles
	for path, route := range cfg.LiveArtefact.Spec.Routes {
		route.Language = cmp.Or(cfg.LiveArtefact.Spec.Language, config.DefaultArtefactLanguage)
		if artefact, ok := cfg.ArtefactMap[route.Artifact]; ok {
			route.Title = cmp.Or(route.Title, artefact.Spec.Title)
			route.Language = artefact.Spec.Language
		}
		cfg.LiveArtefact.Spec.Routes[path] = route
		request := &serveRequest{cfg: &cfg, templates: templates, cache: renderCache, turn: turn, routePath: path, routeSpec: route}
		answer := request.layoutPages
		if route.Artifact != "" {
			if _, ok := cfg.ArtefactMap[route.Artifact]; !ok {
				return nil, fmt.Errorf("route %q references unknown artefact %q", path, route.Artifact)
			}
			answer = request.artefact
		}
		requests[path] = request
		routeMap[path] = func(reqCtx context.Context) ([]byte, string, error) {
			reqCtx = logx.WithLogger(reqCtx, cfg.Logger)
			if err := cfg.HookRunner.Run(reqCtx, "pre-request", cfg.HookEnv); err != nil {
				return nil, "", err
			}
			return answer(reqCtx)
		}
	}

	// A route also answers with a slash at the end. No redirect: behind a proxy
	// that adds a path it would lead away from the proxy.
	for path := range requests {
		if slashed := path + "/"; path != "/" && routeMap[slashed] == nil {
			routeMap[slashed] = routeMap[path]
		}
	}
	if cfg.Server != nil {
		cfg.Server.SetErrorPageFunc(func(info httpserver.RequestInfo, status int, id string) []byte {
			path, route := info.Path, serve.NotFoundRoute(cfg.LiveArtefact.Spec.Routes["/"].Language)
			if status != http.StatusNotFound {
				request, ok := requests[path]
				if !ok {
					request = requests[strings.TrimSuffix(path, "/")]
				}
				path, route = request.routePath, request.routeSpec
			}
			params := serve.ValidateAndMergeQueryParams(route, info.Query).Params
			fixed := serve.FixedParams(route, info.Header.Values(serve.FixedParamsHeader), params)
			return serve.BuildErrorHTML(cfg.LiveArtefact, path, route, info.RawQuery, fixed, serve.PageError{Status: status, ID: id}, cfg.EngineVersion)
		})
	}

	// PWA serving paths. These are reserved route paths
	// (config.ReservedLiveRoutePaths), so they can never collide with a
	// tenant route. They must live in the route map: once the map is
	// non-empty, lookupContentFunc hard-404s any path not present.
	if cfg.PWA != nil {
		routeMap["/manifest.webmanifest"] = httpserver.StaticContent(cfg.PWA.Manifest, "application/manifest+json")
		routeMap["/sw.js"] = httpserver.StaticContent(cfg.PWA.ServiceWorker, "text/javascript; charset=utf-8")
	}

	return &serveRouteSetup{RouteMap: routeMap, RootContent: routeMap["/"], requests: requests}, nil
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

// resolveServeCacheTTL reads --cache-ttl, from the flag or from bino.toml.
func resolveServeCacheTTL(r *pathutil.ArgResolver, flag time.Duration) (time.Duration, error) {
	ttl, err := r.ResolveDuration("cache-ttl", "cache-ttl", flag)
	if err != nil {
		return 0, ConfigError(err)
	}
	if ttl < 0 {
		return 0, ConfigErrorf("cache-ttl must not be negative, got %s", ttl)
	}
	return ttl, nil
}

// setServeBasePath gives live the --base-path, from the flag or from bino.toml.
func setServeBasePath(r *pathutil.ArgResolver, flag string, live *config.LiveArtefact) error {
	return ConfigError(live.SetBasePath(r.ResolveString("base-path", "base-path", flag)))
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
	if err := config.ValidateLiveArtefact(live, artifacts, layoutPageNames, dataSetNames, assetInfos); err != nil {
		return err
	}
	return validateShellImages(live, docs)
}

// validateShellImages checks that the images in the header and the footer of
// the shell are Asset documents.
func validateShellImages(live config.LiveArtefact, docs []config.Document) error {
	shell := live.Spec.Shell
	for _, part := range []struct{ field, text string }{{"header", shell.Header}, {"footer", shell.Footer}} {
		for _, name := range render.CollectAssetRefs(part.text) {
			assets, err := config.AssetsForServe(docs, live.Document, name)
			if err != nil {
				return fmt.Errorf("LiveReportArtefact %q: shell.%s: %w", live.Document.Name, part.field, err)
			}
			infos, err := collectAssetInfos(assets)
			if err != nil {
				return err
			}
			info, ok := infos[name]
			if !ok {
				return fmt.Errorf("LiveReportArtefact %q: shell.%s references unknown Asset %q", live.Document.Name, part.field, name)
			}
			if info.Type != "image" {
				return fmt.Errorf("LiveReportArtefact %q: shell.%s Asset %q has spec.type %q; must be \"image\"", live.Document.Name, part.field, name, info.Type)
			}
		}
	}
	return nil
}

// collectAssetInfos summarizes the project's Asset documents for
// the checks of the PWA icons and of the images in the shell (spec.type and
// whether the source is a local file).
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

// collectAssets renders each route once, with the defaults of its query
// parameters, for the local assets of its page. A page that fails here adds its
// assets with the first request that works.
func (s *serveRouteSetup) collectAssets(ctx context.Context) []httpserver.LocalAsset {
	var named, assets []render.LocalAsset
	for _, path := range slices.Sorted(maps.Keys(s.requests)) {
		r := s.requests[path]
		values := serve.ValidateAndMergeQueryParams(r.routeSpec, nil).Values
		docs, err := r.fill(ctx, values)
		if err == nil {
			err = r.startRun(ctx, docs)
		}
		var result pipeline.FrameRenderResult
		if err == nil {
			result, err = r.draw(ctx, docs, values, pipeline.FrameRenderOptions{
				EngineVersion:      r.cfg.EngineVersion,
				Session:            r.cfg.Session,
				PluginOptions:      r.cfg.PluginOptions,
				PostRenderHTMLHook: r.cfg.PostRenderHTMLHook,
				PostDatasetHook:    r.cfg.PostDatasetHook,
			})
		}
		if err != nil {
			r.cfg.Logger.Warnf("Could not pre-render route %s for asset collection: %v", path, err)
			continue
		}
		assets = append(assets, result.LocalAssets...)
		for _, asset := range result.LocalAssets {
			if asset.NamePath != "" { // a manifest can have this address written out
				asset.URLPath = asset.NamePath
				named = append(named, asset)
			}
		}
	}
	return pipeline.ConvertLocalAssets(append(named, assets...)) // the last file of an address counts
}

// maxServeRenderCacheEntries bounds the render cache. Every distinct
// query-param combination creates an entry and params arrive from untrusted
// clients, so an unbounded map is a memory-growth vector on the production
// serve surface.
const maxServeRenderCacheEntries = 100

// serveDataKeep is how long the data of a page can be read after the page was
// sent.
const serveDataKeep = 5 * time.Minute

// serveRenderCache keeps the pages that were sent last, at most
// maxServeRenderCacheEntries. A page answers other requests until it is older
// than ttl. After that it stays for its data: in url mode a browser reads the
// data with a second request, and a newer page can be there by then.
type serveRenderCache struct {
	ttl     time.Duration
	mu      sync.Mutex
	cache   map[string]*list.Element // the newest page of each key
	lru     *list.List               // front=oldest, back=most recently sent
	waiting map[*serveWaiter]struct{}
}

// serveWaiter is a request that waits for a page. A channel for all of them
// would cost each its place in the queue for the next render.
type serveWaiter struct {
	key    string
	came   time.Time
	stored chan *serveRenderEntry
}

// serveRenderCacheItem is the LRU list element value; it stores its own key
// so eviction can delete the map entry in O(1).
type serveRenderCacheItem struct {
	key    string
	entry  *serveRenderEntry
	sentAt time.Time
}

// serveRenderEntry is a rendered page with the options of its selects, or only
// the options for the parameter form. It does not change once it is in the
// cache, because requests read it without a lock.
type serveRenderEntry struct {
	readAt      time.Time // just before the data was read
	frameHTML   []byte
	contextHTML []byte
	options     serve.DatasetOptions
	// emitted is the set of dataset/datasource bodies the page fetches in url
	// mode. The data route serves them from here (see data).
	emitted []render.EmittedData
}

// body returns a dataset/datasource payload of the page.
func (e *serveRenderEntry) body(kind, name, hash string) ([]byte, bool) {
	for _, d := range e.emitted {
		if d.Kind == kind && d.Name == name && d.Hash == hash {
			return d.Body, true
		}
	}
	return nil, false
}

func newServeRenderCache(ttl time.Duration) *serveRenderCache {
	return &serveRenderCache{
		ttl:     ttl,
		cache:   make(map[string]*list.Element),
		lru:     list.New(),
		waiting: make(map[*serveWaiter]struct{}),
	}
}

// answers reports whether the page can answer a request that came at the given
// time. The age counts up to that time and not to the end of the wait for a
// turn. So requests that come together share one render, also when it takes
// longer than ttl.
func (c *serveRenderCache) answers(entry *serveRenderEntry, came time.Time) bool {
	return c.ttl > 0 && came.Sub(entry.readAt) <= c.ttl
}

// wait returns a channel that gets the page of key when another request stores
// it. The caller calls leave when it does not wait any more.
func (c *serveRenderCache) wait(key string, came time.Time) (stored <-chan *serveRenderEntry, leave func()) {
	w := &serveWaiter{key: key, came: came, stored: make(chan *serveRenderEntry, 1)}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.waiting[w] = struct{}{}
	return w.stored, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.waiting, w)
	}
}

// Get returns the page for a request that came at the given time.
func (c *serveRenderCache) Get(key string, came time.Time) (*serveRenderEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	item, _ := elem.Value.(*serveRenderCacheItem)
	if !c.answers(item.entry, came) {
		return nil, false
	}
	item.sentAt = time.Now()
	c.lru.MoveToBack(elem)
	return item.entry, true
}

// Set stores the page that answers the request now.
func (c *serveRenderCache) Set(key string, entry *serveRenderEntry) {
	if c.ttl == 0 && len(entry.emitted) == 0 {
		return // nobody asks for it again
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.cache[key]; ok {
		item, _ := elem.Value.(*serveRenderCacheItem)
		if !slices.ContainsFunc(item.entry.emitted, func(d render.EmittedData) bool {
			_, ok := entry.body(d.Kind, d.Name, d.Hash)
			return !ok
		}) {
			c.lru.Remove(elem) // the new page has all of its data
		}
	}
	c.cache[key] = c.lru.PushBack(&serveRenderCacheItem{key: key, entry: entry, sentAt: time.Now()})
	c.drop()
	for w := range c.waiting {
		if w.key == key && c.answers(entry, w.came) && len(entry.options.Failed) == 0 {
			w.stored <- entry
			delete(c.waiting, w) // the channel has room for one
		}
	}
}

// drop removes the pages over the limit, and those that are too old for another
// request and for their data. c.mu is held.
func (c *serveRenderCache) drop() {
	var next *list.Element
	for elem := c.lru.Front(); elem != nil; elem = next {
		next = elem.Next()
		item, _ := elem.Value.(*serveRenderCacheItem)
		if c.lru.Len() > maxServeRenderCacheEntries || time.Since(item.sentAt) > serveDataKeep && time.Since(item.entry.readAt) > c.ttl {
			c.lru.Remove(elem)
			if c.cache[item.key] == elem {
				delete(c.cache, item.key)
			}
		}
	}
}

// data returns the body of a dataset/datasource payload that a page in the
// cache references. A page holds few payloads and the cache is small, so it
// scans, newest page first.
func (c *serveRenderCache) data(kind, name, hash string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.drop()
	for elem := c.lru.Back(); elem != nil; elem = elem.Prev() {
		item, _ := elem.Value.(*serveRenderCacheItem)
		if body, ok := item.entry.body(kind, name, hash); ok {
			return body, true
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
