package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"bino.bi/bino/internal/chrome"
	"bino.bi/bino/internal/hooks"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/pdf"
	"bino.bi/bino/internal/plugin"
	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	reportgraph "bino.bi/bino/internal/report/graph"
	"bino.bi/bino/internal/report/layoutstate"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/numbervalues"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/signing"
	"bino.bi/bino/internal/version"
	"bino.bi/bino/pkg/duckdb"
)

const componentReadyConsolePrefix = "componentRegisterIsRendered:"

// resolveChromePath falls back to the chrome manager when no path was configured
// via --chrome-path or bino.toml. The manager honors CHROME_PATH and the binary
// downloaded by `bino setup`, neither of which chromedp's own findExecPath
// consults. An empty result leaves chromedp to scan PATH as before.
func resolveChromePath(configured string) string {
	if configured != "" {
		return configured
	}

	mgr, err := chrome.NewManager()
	if err != nil {
		return ""
	}

	path, err := mgr.ResolveExecPath()
	if err != nil {
		return ""
	}

	return path
}

// newBuildCommand creates the build subcommand.
// The build command respects context cancellation at multiple checkpoints:
//   - Before loading manifests
//   - Before building each artefact
//   - During datasource collection (queries)
//   - During PDF rendering via Chrome headless shell
//
// On cancellation, partial work is abandoned and resources are cleaned up.
func newBuildCommand() *cobra.Command { //nolint:gocognit,funlen // grandfathered complexity - refactor before extending
	var (
		workdir    string
		outDir     string
		include    []string
		exclude    []string
		chromePath string
		noGraph    bool
		logSQL     bool
		noLint     bool
		// Skip the fact sheet.
		noFactSheet bool

		// CSV embedding options
		embedDataCSV      bool
		embedDataMaxRows  int
		embedDataMaxBytes int
		embedDataBase64   bool
		embedDataRedact   bool

		// Build log format
		buildLogFormat string

		// Detailed execution plan
		detailedExecutionPlan bool

		// Data validation
		dataValidation string

		// Data delivery mode for dataset/datasource payloads.
		dataMode string

		// Downgrade dataset query errors to warnings (legacy behavior).
		warnOnQueryErrors bool

		// Capture the rendered layout alongside each PDF.
		layoutState bool

		// Read the build from the project with these files on top.
		overlayDir string

		// Write what every table and chart shows, and check it against the data.
		numberValues  bool
		verifyNumbers bool

		// Stateless single-shot mode (see build_stateless.go).
		stateless       bool
		statelessFormat string

		// PNGs without a ScreenshotArtefact (see build_screenshot.go).
		screenshots     []string
		screenshotScale int
		reviewMap       bool
		skipPostBuild   bool
	)

	cmd := &cobra.Command{
		Use:   "build",
		Short: "Validate manifests and render report artefacts to PDF",
		Long: strings.TrimSpace(`Validate the manifest bundle, collect data, and render every ReportArtefact to PDF.
Tweak manifest scan and query limits via environment variables:
  - BNR_MAX_MANIFEST_FILES (default 500)
  - BNR_MAX_MANIFEST_DOCS (default unlimited per file)
  - BNR_MAX_MANIFEST_BYTES (default 10 MB total)
  - BNR_MAX_QUERY_ROWS (default 100000 per dataset query)
  - BNR_MAX_QUERY_DURATION_MS (default 60000 per dataset query)

A failed dataset query fails the build, and so does a DataSource that cannot be
read when a drawn component binds it. Pass --warn-on-query-errors to downgrade
both to warnings and render the report with the remaining data. A drawn component
that names a dataset that does not exist fails the build too (lint rule
dataset-reference-undefined, see [lint] in bino.toml).

Set SOURCE_DATE_EPOCH (unix seconds) to normalize PDF timestamps and document
IDs for byte-reproducible builds.

Use --artefact/--exclude-artefact to control which metadata.name entries produce output.

Use --screenshot to write PNGs of report pages or components to <out-dir>/screenshots
without a ScreenshotArtefact manifest. Without --artefact, only the screenshots are built.`),
		Example: strings.TrimSpace(`  bino build
  bino build --work-dir ./reports --artefact weekly --artefact monthly --out-dir dist
  bino build --screenshot ReportArtefact/weekly --build-log-format json
  bino build --screenshot LayoutPage/overview --screenshot ChartStructure/revenue --screenshot-scale 2`),
		RunE: func(cmd *cobra.Command, args []string) (retErr error) {
			ctx := cmd.Context()

			// Stateless single-shot mode bypasses project-root discovery entirely:
			// read a self-contained YAML, render it, stream bytes to stdout, and
			// report any error as JSON on stderr. See build_stateless.go.
			if stateless {
				if len(screenshots) > 0 {
					return ConfigErrorf("--screenshot cannot be combined with --stateless")
				}
				if err := checkStatelessDraftFlags(overlayDir, numberValues, verifyNumbers, reviewMap); err != nil {
					return err
				}
				var inputArg string
				if len(args) > 0 {
					inputArg = args[0]
				}
				if serr := runStatelessBuild(cmd, statelessFormat, inputArg); serr != nil {
					emitStatelessError(cmd, serr)
					// Return instead of os.Exit so main's deferred cancel
					// and cleanup run before the process exits.
					return &ExitCodeError{Code: serr.exitCode()}
				}
				return nil
			}

			if err := checkScreenshotFlags(screenshots, screenshotScale, reviewMap); err != nil {
				return err
			}

			logger := logx.FromContext(ctx).Channel("build")
			startTime := time.Now()

			// Create structured output
			out := NewOutput(OutputConfig{
				Stdout:  cmd.OutOrStdout(),
				Stderr:  cmd.ErrOrStderr(),
				NoColor: logx.NoColorEnabled(ctx),
			})

			// Get run ID for log file
			runID := logx.RunIDFromContext(ctx)
			shortRunID := runID
			if len(runID) > 8 {
				shortRunID = runID[:8]
			}

			// Print header
			out.Header(fmt.Sprintf("BINO %s", version.Version))

			env, err := initCommandEnv(ctx, cmd, workdir, "build", logger)
			if err != nil {
				return err
			}
			if env.PluginManager != nil {
				defer env.PluginManager.ShutdownAll(ctx)
			}

			// With --overlay the manifests are read from a temporary tree;
			// everything else (bino.toml, out-dir, hooks) stays the project's.
			manifestRoot := env.ProjectRoot
			var overlay *buildOverlay
			if overlayDir != "" {
				overlay, err = newBuildOverlay(env.ProjectRoot, overlayDir)
				if err != nil {
					return ConfigError(err)
				}
				defer overlay.Close() //nolint:errcheck // a temporary directory
				defer func() { retErr = overlay.WrapError(retErr) }()
				manifestRoot = overlay.Root
				logger.Infof("Reading the project with the files of %s on top", overlay.Dir)
			}
			outDir = env.Resolver.ResolveString("out-dir", "out-dir", outDir)
			chromePath = resolveChromePath(env.Resolver.ResolveString("chrome-path", "chrome-path", chromePath))
			buildLogFormat = env.Resolver.ResolveString("build-log-format", "build-log-format", buildLogFormat)
			// Deprecated bino.toml alias: the build-log file format used to be
			// configured as "log-format", which now names the root logging
			// flag/key. An explicit "text" under the new key cannot be told
			// apart from the default, so the legacy key only applies when the
			// new one resolves to the default.
			if f := cmd.Flags().Lookup("build-log-format"); (f == nil || !f.Changed) && buildLogFormat == "text" {
				if legacy := env.Resolver.ResolveString("build-log-format", "log-format", "text"); legacy != "text" {
					logger.Warnf("bino.toml: \"log-format\" is deprecated for the build log; rename the key to \"build-log-format\"")
					buildLogFormat = legacy
				}
			}
			noGraph = env.Resolver.ResolveBool("no-graph", "no-graph", noGraph)
			noFactSheet = env.Resolver.ResolveBool("no-fact-sheet", "no-fact-sheet", noFactSheet)
			noLint = env.Resolver.ResolveBool("no-lint", "no-lint", noLint)
			logSQL = env.Resolver.ResolveBool("log-sql", "log-sql", logSQL)
			warnOnQueryErrors = env.Resolver.ResolveBool("warn-on-query-errors", "warn-on-query-errors", warnOnQueryErrors)
			embedDataCSV = env.Resolver.ResolveBool("embed-data-csv", "embed-data-csv", embedDataCSV)
			embedDataMaxRows = env.Resolver.ResolveInt("embed-data-max-rows", "embed-data-max-rows", embedDataMaxRows)
			embedDataMaxBytes = env.Resolver.ResolveInt("embed-data-max-bytes", "embed-data-max-bytes", embedDataMaxBytes)
			embedDataBase64 = env.Resolver.ResolveBool("embed-data-base64", "embed-data-base64", embedDataBase64)
			embedDataRedact = env.Resolver.ResolveBool("embed-data-redact", "embed-data-redact", embedDataRedact)
			detailedExecutionPlan = env.Resolver.ResolveBool("detailed-execution-plan", "detailed-execution-plan", detailedExecutionPlan)
			include = env.Resolver.ResolveStringSlice("artefact", "artefact", include)
			exclude = env.Resolver.ResolveStringSlice("exclude-artefact", "exclude-artefact", exclude)

			// Only an explicit --artefact adds normal artefacts to a screenshot
			// run; an artefact list in bino.toml does not.
			screenshotOnly := len(screenshots) > 0 && !cmd.Flags().Changed("artefact")

			// Check for cancellation before starting expensive manifest loading
			if err := ctx.Err(); err != nil {
				return err
			}

			// Step 1: Load, validate, and filter manifests
			var pluginLinters lint.PluginLinterRegistry
			if env.PluginRegistry != nil {
				pluginLinters = plugin.NewLinterRegistry(env.PluginRegistry)
			}
			manifests, err := loadBuildManifests(ctx, out, logger, manifestRoot, include, exclude, noLint, noGraph, screenshotOnly, env.PluginRegistry, pluginLinters)
			if err != nil {
				return err
			}
			documents := manifests.Documents
			lintFindings := manifests.LintFindings

			var screenshotJobs []screenshotJob
			if len(screenshots) > 0 {
				screenshotJobs, err = resolveScreenshotJobs(documents, screenshots)
				if err != nil {
					return ConfigError(err)
				}
			}

			outputDir := pipeline.ResolveOutputDir(env.ProjectRoot, outDir)
			if err := pathutil.EnsureDir(outputDir); err != nil {
				return RuntimeErrorf("create out dir %s: %w", outputDir, err)
			}

			// Track build warnings for logs
			var buildWarnings []string
			if !env.EngineVersionPinned {
				warnMsg := "No engine-version set in bino.toml - using latest local version. Pin a version for reproducible builds."
				out.Warning(warnMsg)
				buildWarnings = append(buildWarnings, warnMsg)
			}

			// Set up SQL query logger if --log-sql is enabled
			var executedQueries []string
			var queryLoggerMu sync.Mutex
			var queryLogger func(string)
			if logSQL {
				queryLogger = func(query string) {
					queryLoggerMu.Lock()
					executedQueries = append(executedQueries, query)
					queryLoggerMu.Unlock()

					// Always print to terminal when --log-sql is enabled
					if logx.DebugEnabled(ctx) {
						// Verbose mode: print with extra formatting
						out.Info(fmt.Sprintf("SQL query:\n%s", query))
					} else {
						// Normal mode: compact output
						out.Info(fmt.Sprintf("SQL: %s", strings.ReplaceAll(strings.TrimSpace(query), "\n", " ")))
					}
				}
			}

			// Set up CSV embedding options from CLI flags
			embedOpts := buildlog.EmbedOptions{
				Enable:   embedDataCSV,
				MaxRows:  embedDataMaxRows,
				MaxBytes: embedDataMaxBytes,
				Base64:   embedDataBase64,
				Redact:   embedDataRedact,
			}

			// Set up execution plan options
			planOpts := buildlog.ExecutionPlanOptions{
				Enabled: detailedExecutionPlan,
			}

			// Create execution plan if detailed tracking is enabled
			var execPlan *buildlog.ExecutionPlan
			if planOpts.Enabled {
				execPlan = buildlog.NewExecutionPlan()
			}

			// Set up query execution logger for detailed metadata collection
			var queryExecMetas []duckdb.QueryExecMeta
			var queryExecMu sync.Mutex
			var queryExecLogger duckdb.QueryExecLogger
			if embedDataCSV || detailedExecutionPlan {
				queryExecLogger = func(meta duckdb.QueryExecMeta) {
					queryExecMu.Lock()
					queryExecMetas = append(queryExecMetas, meta)
					queryExecMu.Unlock()
				}
			}

			// Mark variables as used (will be wired into build log in later steps)
			_ = planOpts
			_ = queryExecMetas

			// Resolve data validation mode
			dataValidation = env.Resolver.ResolveString("data-validation", "data-validation", dataValidation)
			dataValidationMode, err := resolveDataValidationMode(dataValidation)
			if err != nil {
				return ConfigError(err)
			}

			// Run pre-build hooks
			buildHookEnv := hooks.HookEnv{
				Mode:      "build",
				Workdir:   env.ProjectRoot,
				ReportID:  env.ProjectCfg.ReportID,
				Verbose:   logx.DebugEnabled(ctx),
				OutputDir: outputDir,
				Include:   strings.Join(include, ","),
				Exclude:   strings.Join(exclude, ","),
			}
			if err := env.HookRunner.Run(ctx, "pre-build", buildHookEnv); err != nil {
				return RuntimeError(err)
			}
			if err := overlay.Sync(); err != nil {
				return RuntimeError(err)
			}

			dataMode = env.Resolver.ResolveString("data-mode", "data-mode", dataMode)
			resolvedDataMode, err := normalizeDataMode(dataMode)
			if err != nil {
				return RuntimeError(err)
			}

			// Set up plugin integration for the build pipeline.
			var pluginOpts *render.PluginOptions
			var postRenderHTMLHook func(context.Context, []byte) ([]byte, error)
			var postDatasetHook func(context.Context, []pipeline.DatasetPayload) error
			var hostSvc *plugin.BinoHostServer
			if env.PluginManager != nil {
				hostSvc = env.PluginManager.HostService()
			}
			if env.PluginRegistry != nil {
				pluginOpts = plugin.BuildRenderOptions(ctx, env.PluginRegistry, manifestRoot, "build")
				hookBus := plugin.NewHookBus(env.PluginRegistry, logger.Channel("plugin-hooks"))
				postRenderHTMLHook = func(hookCtx context.Context, html []byte) ([]byte, error) {
					modified, _, err := hookBus.DispatchPostRenderHTML(hookCtx, html)
					return modified, err
				}
				postDatasetHook = func(hookCtx context.Context, datasets []pipeline.DatasetPayload) error {
					pluginDatasets := make([]plugin.DatasetPayload, len(datasets))
					for i, ds := range datasets {
						pluginDatasets[i] = plugin.DatasetPayload{Name: ds.Name, JSONRows: ds.JSONRows, Columns: ds.Columns}
					}
					if hostSvc != nil {
						hostSvc.SetDatasets(pluginDatasets)
					}
					_, _, err := hookBus.DispatchPostDatasetExecute(hookCtx, pluginDatasets)
					return err
				}
				if hostSvc != nil {
					hostSvc.SetDocuments(plugin.DocumentsFromConfig(manifests.Documents))
					hostSvc.SetDefaultDuckDBOpener()
				}
			}
			if resolvedDataMode == render.DataModeURL {
				if pluginOpts == nil {
					pluginOpts = &render.PluginOptions{}
				}
				pluginOpts.DataMode = render.DataModeURL
				// Relative URLs work for the ephemeral PDF/screenshot server too,
				// so DataBaseURL stays empty here.
			}

			// Step 2: Build all artifacts
			builder := &pipeline.Builder{
				Workdir:                  manifestRoot,
				EngineVersion:            env.EngineVersion,
				CacheDir:                 env.CacheDir,
				Logger:                   logger,
				QueryLogger:              queryLogger,
				QueryExecLogger:          queryExecLogger,
				EmbedOptions:             embedOpts,
				ExecutionPlan:            execPlan,
				DataValidation:           dataValidationMode,
				DataValidationSampleSize: dataset.GetDataValidationSampleSize(),
				ContinueOnQueryError:     warnOnQueryErrors,
				PluginOptions:            pluginOpts,
				PostRenderHTMLHook:       postRenderHTMLHook,
				PostDatasetHook:          postDatasetHook,
				KindProvider:             env.PluginRegistry,
				DatasetShape:             !noFactSheet,
			}
			dataFinds := &dataFindings{runner: manifests.LintRunner}
			builder.DataChecks = dataFinds.dataChecks(lintFindings, env.PluginRegistry)

			var projectPath func(string) string
			if overlay != nil {
				projectPath = overlay.ProjectPath
			}
			execCfg := buildExecutionConfig{
				CaptureLayoutState: layoutState,
				ReviewMap:          reviewMap,
				ProjectRoot:        env.ProjectRoot,
				ProjectPath:        projectPath,
				NumberValues:       numberValues || verifyNumbers,
				SyncOverlay:        overlay.Sync,
				ConfineOutput:      overlay != nil,
				VerifyNumbers:      verifyNumbers,
				Builder:            builder,
				Logger:             logger,
				OutputDir:          outputDir,
				ChromePath:         chromePath,
				Debug:              logx.DebugEnabled(ctx),
				NoColor:            logx.NoColorEnabled(ctx),
				Stdout:             cmd.OutOrStdout(),
				HookRunner:         env.HookRunner,
				HookEnv:            buildHookEnv,
				HostService:        hostSvc,
			}
			buildResults := &buildAllResults{}
			if !screenshotOnly {
				buildResults, err = buildAllArtefacts(ctx, out, manifests, execCfg)
				if err != nil {
					return err
				}
			}
			results := buildResults.Reports
			screenshotResults := buildResults.Screenshots
			documentResults := buildResults.Documents

			for _, r := range results {
				buildWarnings = append(buildWarnings, r.RenderWarnings...)
				buildWarnings = append(buildWarnings, r.LayoutWarnings...)
				if r.NumbersWarning != "" {
					out.Warning(r.NumbersWarning)
					buildWarnings = append(buildWarnings, r.NumbersWarning)
				}
			}
			logDocuments := overlay.projectDocuments(documents)

			var screenshotEntries []buildlog.ScreenshotEntry
			if len(screenshotJobs) > 0 {
				var shotWarnings []string
				screenshotEntries, shotWarnings, err = runScreenshotJobs(ctx, out, documents, screenshotJobs, float64(screenshotScale), execCfg)
				if err != nil {
					return err
				}
				buildWarnings = append(buildWarnings, shotWarnings...)
			}

			buildWarnings = append(buildWarnings, dataFinds.report(out, logger, env.ProjectRoot, overlay, lintFindings)...)
			lintFindings = append(lintFindings, dataFinds.list...)

			// The fact sheet is written before the post-build hook, so the
			// hook can read it.
			writeFactSheetUnless(noFactSheet, factSheetPath(outputDir, shortRunID), logger, factSheetInput{
				RunID:         runID,
				ReportID:      env.ProjectCfg.ReportID,
				Started:       startTime,
				Overlay:       overlay != nil,
				ProjectRoot:   env.ProjectRoot,
				EngineVersion: env.EngineVersion,
				EnginePinned:  env.EngineVersionPinned,
				Plugins:       env.PluginRegistry,
				Build: fsBuild{
					OutDir:                relOut(env.ProjectRoot, outputDir),
					Artefacts:             include,
					ExcludeArtefacts:      exclude,
					DataMode:              resolvedDataMode,
					DataValidation:        dataValidation,
					NoLint:                noLint,
					NoGraph:               noGraph,
					LayoutState:           layoutState,
					NumberValues:          execCfg.NumberValues,
					VerifyNumbers:         verifyNumbers,
					WarnOnQueryErrors:     warnOnQueryErrors,
					EmbedDataCSV:          embedDataCSV,
					DetailedExecutionPlan: detailedExecutionPlan,
					BuildLogFormat:        buildLogFormat,
					LintDisabled:          env.ProjectCfg.Lint.Disable,
					LintOverrides:         env.ProjectCfg.Lint.Severity,
					TrustRequire:          env.ProjectCfg.Trust.Require,
				},
				Manifests: manifests,
				Documents: logDocuments,
				SpecDocs: func() []config.Document {
					return overlay.projectDocuments(loadSpecDocuments(ctx, manifestRoot, env.PluginRegistry))
				},
				Results:  buildResults,
				Lint:     overlay.projectFindings(lintFindings),
				Warnings: buildWarnings,
			})

			// Run post-build hooks
			if err := runPostBuildHook(ctx, env.HookRunner, buildHookEnv, skipPostBuild); err != nil {
				return RuntimeError(err)
			}

			// Write build log
			logPath := filepath.Join(outputDir, fmt.Sprintf("bino-build-%s.log", shortRunID))
			if err := writeBuildLog(logPath, runID, env.ProjectCfg.ReportID, env.EngineVersion, startTime, env.ProjectRoot, logDocuments, results, documentResults, executedQueries, buildWarnings); err != nil {
				logger.Warnf("failed to write build log: %v", err)
			}

			// Write JSON build log if requested or if CSV embedding is enabled
			var jsonLogPath string
			if buildLogFormat == "json" || embedDataCSV {
				jsonLogPath = filepath.Join(outputDir, fmt.Sprintf("bino-build-%s.json", shortRunID))
				jsonLog := assembleJSONBuildLog(runID, env.ProjectCfg.ReportID, env.EngineVersion, startTime, env.ProjectRoot, logDocuments, results, queryExecMetas, embedOpts, execPlan, overlay.projectFindings(lintFindings), buildWarnings)
				jsonLog.Screenshots = append(screenshotArtefactEntries(screenshotResults), screenshotEntries...)
				if err := buildlog.WriteJSONBuildLog(jsonLogPath, jsonLog); err != nil {
					logger.Warnf("failed to write JSON build log: %v", err)
				}
			}

			// Print results
			if !screenshotOnly {
				printBuildSummary(ctx, out, env.ProjectRoot, results, screenshotResults, documentResults)
			}
			if len(screenshotEntries) > 0 {
				printScreenshotSummary(ctx, out, env.ProjectRoot, screenshotEntries)
			}
			if jl, ok := logger.(*logx.JSONLogger); ok {
				logGeneratedJSON(jl, results, documentResults, screenshotEntries)
			}

			// Print final success
			out.Done("Build complete")

			// Show log file location in verbose mode
			if logx.DebugEnabled(ctx) {
				out.Info(fmt.Sprintf("Build log: %s", logPath))
				if jsonLogPath != "" {
					out.Info(fmt.Sprintf("JSON build log: %s", jsonLogPath))
				}
			}

			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.Flags().StringVarP(&workdir, "work-dir", "w", ".", "Working directory containing report manifests")
	cmd.Flags().StringVar(&outDir, "out-dir", "dist", "Directory (relative to --work-dir) for generated artefacts")
	cmd.Flags().StringSliceVar(&include, "artefact", nil, "metadata.name entries to build (default: all)")
	cmd.Flags().StringSliceVar(&exclude, "exclude-artefact", nil, "metadata.name entries to skip")
	cmd.Flags().StringVar(&chromePath, "chrome-path", "", "Path to chrome-headless-shell binary (default: auto-detected or CHROME_PATH env)")
	cmd.Flags().BoolVar(&noGraph, "no-graph", false, "Skip writing .bngraph dependency summaries next to PDFs")
	cmd.Flags().BoolVar(&noLint, "no-lint", false, "Skip running lint rules")
	cmd.Flags().BoolVar(&noFactSheet, "no-fact-sheet", false, "Skip writing <out-dir>/bino-factsheet-<run-id>.json, the versioned summary of the build")
	cmd.Flags().BoolVar(&logSQL, "log-sql", false, "Log all executed SQL queries to terminal and build log")
	cmd.Flags().BoolVar(&layoutState, "layout-state", false,
		"Write <artefact>.layout.json describing the rendered report, and report render issues (empty components, overflow, diverging scales) as build warnings")
	cmd.Flags().StringVar(&overlayDir, "overlay", "",
		"Build with the files of this directory on top of the project: each replaces the project file at the same relative path or is added (this run only, nothing is written to the project)")
	cmd.Flags().BoolVar(&numberValues, "number-values", false,
		"Write <artefact>.values.json with every number each table and chart shows (raw value, printed text, scenario or variance, data point)")
	cmd.Flags().BoolVar(&verifyNumbers, "verify-numbers", false,
		"Check the shown numbers against the DataSet rows and list differences in <artefact>.values.json (implies --number-values; differences do not fail the build)")

	// CSV embedding flags - WARNING: enabling may include sensitive data in build logs
	cmd.Flags().BoolVar(&embedDataCSV, "embed-data-csv", false,
		"Enable embedding CSV data samples in build log (SECURITY: may expose sensitive data)")
	cmd.Flags().IntVar(&embedDataMaxRows, "embed-data-max-rows", 10,
		"Maximum rows to embed per query when CSV embedding is enabled")
	cmd.Flags().IntVar(&embedDataMaxBytes, "embed-data-max-bytes", 65536,
		"Maximum bytes per embedded CSV (data is truncated if exceeded)")
	cmd.Flags().BoolVar(&embedDataBase64, "embed-data-base64", true,
		"Base64 encode embedded CSV data for safe transport")
	cmd.Flags().BoolVar(&embedDataRedact, "embed-data-redact", true,
		"Redact values in columns matching sensitive patterns (password, token, key, etc.)")

	// Build log format
	cmd.Flags().StringVar(&buildLogFormat, "build-log-format", "text",
		"Build log file format: 'text' for human-readable or 'json' for machine-parseable (dist/bino-build-*.json)")

	// Detailed execution plan
	cmd.Flags().BoolVar(&detailedExecutionPlan, "detailed-execution-plan", false,
		"Enable detailed step-by-step timing in build log for performance analysis")

	// Data validation
	cmd.Flags().StringVar(&dataValidation, "data-validation", "warn",
		"Data validation mode: 'fail' treats errors as fatal, 'warn' logs and continues, 'off' skips validation")

	// Data delivery mode
	cmd.Flags().BoolVar(&warnOnQueryErrors, "warn-on-query-errors", false,
		"Downgrade dataset query errors and unreadable DataSources to warnings instead of failing the build")

	cmd.Flags().StringVar(&dataMode, "data-mode", "url",
		"Dataset/datasource delivery: 'url' fetches data via HTTP from the bino server (default), 'inline' embeds gzip+base64 in the HTML")

	// Stateless single-shot mode: render a self-contained report YAML to bytes
	// on stdout with no project on disk. Errors are reported as JSON on stderr.
	// See build_stateless.go for the full contract and error-code set.
	cmd.Flags().BoolVar(&stateless, "stateless", false,
		"Stateless single-shot mode: read a self-contained report YAML from [<file>|-], render it, and write the artifact bytes to stdout (JSON error on stderr, no files written)")
	cmd.Flags().StringVar(&statelessFormat, "format", "pdf",
		"Stateless output format: 'pdf' or 'png' (only used with --stateless)")

	cmd.Flags().StringSliceVar(&screenshots, "screenshot", nil,
		"Write a PNG of ReportArtefact/<name> (every page), LayoutPage/<name>, <ComponentKind>/<name>, or a bare page or report name to <out-dir>/screenshots (repeatable; without --artefact only screenshots are built)")
	cmd.Flags().IntVar(&screenshotScale, "screenshot-scale", 1,
		"Device scale factor for --screenshot: 1 or 2 (sharper, twice the pixels)")
	cmd.Flags().BoolVar(&reviewMap, "review-map", false,
		"With --screenshot: write <name>.map.json next to each PNG with the box of every component and data point on it")

	cmd.Flags().BoolVar(&skipPostBuild, "skip-post-build", false,
		"Do not run the post-build hook: the output is only looked at, not handed on")
	_ = cmd.Flags().MarkHidden("skip-post-build") //nolint:errcheck // the flag exists

	// Accept both UK and US spellings for artefact flags
	cmd.Flags().SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "artifact":
			return pflag.NormalizedName("artefact")
		case "exclude-artifact":
			return pflag.NormalizedName("exclude-artefact")
		}
		return pflag.NormalizedName(name)
	})

	return cmd
}

type artefactResult struct {
	Name      string
	PDFPath   string
	GraphPath string
	// LayoutStatePath is the captured layout snapshot, empty unless
	// --layout-state was passed and the engine supports the API.
	LayoutStatePath string
	// LayoutWarnings are the render-time findings derived from that snapshot.
	LayoutWarnings []string
	// ValuesPath is the --number-values file, empty without the flag or
	// when the engine gave no capture.
	ValuesPath string
	// NumberCheck is the --verify-numbers outcome, nil without the flag.
	NumberCheck *numbervalues.Summary
	// NumbersWarning is set when shown numbers differ from the data.
	NumbersWarning string
	// RenderWarnings are the HTML renderer's findings (dataset defaults).
	RenderWarnings []string
	// Facts is what the render drew; Datasets the executed datasets without
	// their rows; Layout the decoded layout snapshot (nil without one) and
	// LayoutFindings the findings reported for it. All for the fact sheet.
	Facts          *render.Facts
	Datasets       []pipeline.DatasetPayload
	Layout         *layoutstate.Snapshot
	LayoutFindings []layoutstate.Finding
	// Output describes the written PDF.
	Output outputFacts
}

// outputFacts describes a written artefact file for the fact sheet.
type outputFacts struct {
	Pages     int
	Bytes     int64
	Duration  time.Duration
	Signature *signing.Signature
}

// pdfOutputFacts reads the page count and size of a written PDF. A failure
// leaves the value zero: the facts must never fail a build.
func pdfOutputFacts(path string, start time.Time, sig *signing.Signature) outputFacts {
	out := outputFacts{Duration: time.Since(start), Signature: sig}
	if n, err := pdf.PageCount(path); err == nil {
		out.Pages = n
	}
	if info, err := os.Stat(path); err == nil {
		out.Bytes = info.Size()
	}
	return out
}

type buildArtefactConfig struct {
	// CaptureLayoutState requests a layout snapshot next to the PDF and the
	// render checks derived from it.
	CaptureLayoutState bool
	Builder            *pipeline.Builder
	Logger             logx.Logger
	Docs               []config.Document
	Artifact           config.Artifact
	SigningProfiles    map[string]config.SigningProfile
	OutputDir          string
	ChromePath         string
	Debug              bool
	Graph              *reportgraph.Graph
	GraphRoot          *reportgraph.Node
	GraphBase          string
	Spinner            *Spinner
	HookRunner         *hooks.Runner
	HookEnv            hooks.HookEnv
	// AllowIncompletePlugins logs a failed or never-defined plugin element
	// as a warning instead of failing the PDF. Only the preview PDF sets it.
	AllowIncompletePlugins bool
	// NumberValues writes what the tables and charts show next to the PDF,
	// VerifyNumbers also checks it against the DataSet rows.
	NumberValues  bool
	VerifyNumbers bool
	// SyncOverlay and ConfineOutput work as in buildExecutionConfig.
	SyncOverlay   func() error
	ConfineOutput bool
}

// syncOverlay adds files the pre-datasource hook wrote, with --overlay.
func (cfg buildArtefactConfig) syncOverlay() error {
	if cfg.SyncOverlay == nil {
		return nil
	}
	return cfg.SyncOverlay()
}

// buildArtefact renders a single report artifact to PDF.
// It respects context cancellation at the following checkpoints:
//   - Function entry
//   - Before starting the ephemeral server
//   - Before generating the PDF
//   - Before signing (if configured)
//
// The ephemeral server is automatically shut down on cancellation or completion.
func buildArtefact(ctx context.Context, cfg buildArtefactConfig) (artefactResult, error) {
	if err := ctx.Err(); err != nil {
		return artefactResult{}, err
	}
	start := time.Now()
	logger := cfg.Logger
	if logger == nil {
		logger = logx.Nop()
	}

	spinner := cfg.Spinner
	artefactName := cfg.Artifact.Document.Name

	// Run pre-datasource hook
	if cfg.HookRunner != nil {
		if err := cfg.HookRunner.Run(ctx, "pre-datasource", cfg.HookEnv); err != nil {
			if spinner != nil {
				spinner.StopWithError(fmt.Sprintf("Hook failed for %s", artefactName))
			}
			return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
		}
	}
	if err := cfg.syncOverlay(); err != nil {
		return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
	}

	// Start spinner for HTML rendering
	if spinner != nil {
		spinner.Start(fmt.Sprintf("Rendering %s", artefactName))
	}
	logger.Debugf("Rendering HTML for %s", artefactName)

	renderResult, err := cfg.Builder.RenderArtefactHTML(ctx, cfg.Docs, cfg.Artifact)
	pipeline.LogDiagnostics(logger.Channel("datasource"), renderResult.Diagnostics)
	for _, w := range renderResult.Warnings {
		logger.Warnf("%s", w)
	}
	if err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to render %s", artefactName))
		}
		return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
	}

	// Run pre-render hook (after HTML rendered, before PDF generation)
	if cfg.HookRunner != nil {
		if err := cfg.HookRunner.Run(ctx, "pre-render", cfg.HookEnv); err != nil {
			if spinner != nil {
				spinner.StopWithError(fmt.Sprintf("Hook failed for %s", artefactName))
			}
			return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
		}
	}

	// Check for cancellation before PDF generation
	if err := ctx.Err(); err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Canceled %s", artefactName))
		}
		return artefactResult{}, err
	}

	pdfFilename := cfg.Artifact.Spec.Filename
	if pdfFilename == "" {
		pdfFilename = artefactName + ".pdf"
	}
	pdfPath, err := pathutil.ResolveFilePath(cfg.OutputDir, pdfFilename)
	if err == nil {
		err = checkOutputPath(cfg.ConfineOutput, cfg.OutputDir, pdfFilename)
	}
	if err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to resolve PDF path for %s", artefactName))
		}
		return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
	}

	// Update spinner for PDF generation
	if spinner != nil {
		spinner.Update(fmt.Sprintf("Generating PDF for %s", artefactName))
	}
	logger.Debugf("Generating PDF at %s", pdfPath)

	// The rendered layout is always read: content that is cut off, and a
	// component that is not drawn because of an error, is reported in every
	// build. With --layout-state the snapshot is also written next to
	// the PDF and all render checks are reported.
	capture := &layoutStateCapture{Logger: logger}
	if cfg.CaptureLayoutState {
		capture.SnapshotPath = layoutStatePath(pdfPath)
	}
	onLayoutState := capture.Handle
	numbers := newNumberValuesCapture(cfg, pdfPath, logger)

	if err := renderReportPDF(ctx, cfg, renderResult, pdfPath, onLayoutState, numbers.handler()); err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to generate PDF for %s", artefactName))
		}
		return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
	}

	graphPath, err := writeGraphReport(cfg.Graph, cfg.GraphRoot, pdfPath, cfg.GraphBase)
	if err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to write graph for %s", artefactName))
		}
		return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
	}

	// Check for cancellation before signing
	if err := ctx.Err(); err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Canceled %s", artefactName))
		}
		return artefactResult{}, err
	}

	var sig *signing.Signature
	if ref := strings.TrimSpace(cfg.Artifact.Spec.SigningProfile); ref != "" {
		if spinner != nil {
			spinner.Update(fmt.Sprintf("Signing %s", artefactName))
		}
		profile, ok := cfg.SigningProfiles[ref]
		if !ok {
			if spinner != nil {
				spinner.StopWithError(fmt.Sprintf("Signing profile missing for %s", artefactName))
			}
			return artefactResult{}, fmt.Errorf("artefact %s: signing profile %s missing", artefactName, ref)
		}
		logger.Debugf("Signing PDF %s with profile %s", pdfPath, ref)
		s, err := cfg.Builder.SignPDF(ctx, pdfPath, profile)
		if err != nil {
			if spinner != nil {
				spinner.StopWithError(fmt.Sprintf("Failed to sign %s", artefactName))
			}
			return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
		}
		sig = &s
	}

	// Run post-render hook
	if cfg.HookRunner != nil {
		postRenderEnv := cfg.HookEnv
		postRenderEnv.PDFPath = pdfPath
		if err := cfg.HookRunner.Run(ctx, "post-render", postRenderEnv); err != nil {
			if spinner != nil {
				spinner.StopWithError(fmt.Sprintf("Hook failed for %s", artefactName))
			}
			return artefactResult{}, fmt.Errorf("artefact %s: %w", artefactName, err)
		}
	}

	// Success
	if spinner != nil {
		spinner.Stop()
	}
	result := artefactResult{Name: artefactName, PDFPath: pdfPath, GraphPath: graphPath, RenderWarnings: renderResult.Warnings}
	result.LayoutStatePath = capture.WrittenPath()
	result.LayoutWarnings = capture.Warnings(artefactName)
	numbers.apply(&result, renderResult.Datasets)
	result.Facts = renderResult.Facts
	result.Datasets = withoutRows(renderResult.Datasets)
	result.Layout = capture.Snapshot
	result.LayoutFindings = capture.Findings
	result.Output = pdfOutputFacts(pdfPath, start, sig)
	for _, f := range capture.Findings {
		logger.Warnf("%s", f)
	}
	return result, nil
}

// renderReportPDF prints the report to pdfPath and writes its metadata.
func renderReportPDF(ctx context.Context, cfg buildArtefactConfig, renderResult pipeline.RenderResult, pdfPath string, onLayoutState, onNumberValues func([]byte)) error {
	spec := cfg.Artifact.Spec
	// Generate PDF via Builder (ephemeral server + Chrome headless shell)
	if err := cfg.Builder.RenderPDFWithData(ctx, renderResult.HTML, renderResult.LocalAssets, renderResult.EmittedData, pipeline.PDFRenderOptions{
		PDFPath:                pdfPath,
		ChromePath:             cfg.ChromePath,
		Format:                 spec.Format,
		Orientation:            spec.Orientation,
		Debug:                  cfg.Debug,
		WaitForComponentReady:  true,
		ReadyConsolePrefix:     componentReadyConsolePrefix,
		AllowIncompletePlugins: cfg.AllowIncompletePlugins,
		OnLayoutState:          onLayoutState,
		OnNumberValues:         onNumberValues,
	}); err != nil {
		return err
	}
	if err := cfg.Builder.SetPDFInfo(pdfPath, pdf.Info{Title: spec.Title, Author: spec.Author, Subject: spec.Subject, Keywords: spec.Keywords}); err != nil {
		return fmt.Errorf("write pdf metadata: %w", err)
	}
	return nil
}

func writeGraphReport(g *reportgraph.Graph, root *reportgraph.Node, pdfPath, base string) (string, error) {
	if g == nil || root == nil || pdfPath == "" {
		return "", nil
	}
	graphPath := pathutil.ResolveGraphPath(pdfPath)
	file, err := os.Create(graphPath)
	if err != nil {
		return "", fmt.Errorf("create graph file %s: %w", graphPath, err)
	}
	printGraphFlat(file, g, []*reportgraph.Node{root}, base)
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close graph file %s: %w", graphPath, err)
	}
	return graphPath, nil
}

type documentArtefactResult struct {
	Name    string
	PDFPath string
	Output  outputFacts
}

type buildDocumentArtefactConfig struct {
	Builder         *pipeline.Builder
	Logger          logx.Logger
	Docs            []config.Document
	Artifact        config.DocumentArtefact
	SigningProfiles map[string]config.SigningProfile
	OutputDir       string
	ChromePath      string
	Debug           bool
	Spinner         *Spinner
	// AllowIncompletePlugins works as in buildArtefactConfig.
	AllowIncompletePlugins bool
	// ConfineOutput works as in buildExecutionConfig.
	ConfineOutput bool
}

// buildDocumentArtefact renders a DocumentArtefact (markdown to PDF) using Chrome.
// It converts markdown files to HTML, serves them via an ephemeral server, and captures a PDF.
func buildDocumentArtefact(ctx context.Context, cfg buildDocumentArtefactConfig) (documentArtefactResult, error) {
	if err := ctx.Err(); err != nil {
		return documentArtefactResult{}, err
	}

	start := time.Now()
	logger := cfg.Logger
	artifact := cfg.Artifact
	artefactName := artifact.Document.Name
	spec := artifact.Spec
	spinner := cfg.Spinner

	if spinner != nil {
		spinner.Start(fmt.Sprintf("Building document %s", artefactName))
	}

	// Determine output filename
	filename := spec.Filename
	if filename == "" {
		filename = artefactName + ".pdf"
	}
	pdfPath := filepath.Join(cfg.OutputDir, filename)
	if err := checkOutputPath(cfg.ConfineOutput, cfg.OutputDir, filename); err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to resolve PDF path for %s", artefactName))
		}
		return documentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artefactName, err)
	}

	// Build shared PDF render options (used for both passes)
	basePDFOpts := pipeline.PDFRenderOptions{
		ChromePath:  cfg.ChromePath,
		Format:      spec.Format,
		Orientation: spec.Orientation,
		Debug:       cfg.Debug,
		// Covers and content can hold plugin components.
		WaitForPlugins:         true,
		AllowIncompletePlugins: cfg.AllowIncompletePlugins,
	}
	// Header/footer support
	if spec.DisplayHeaderFooter {
		basePDFOpts.DisplayHeaderFooter = true
		basePDFOpts.HeaderTemplate = spec.HeaderTemplate
		basePDFOpts.FooterTemplate = spec.FooterTemplate
		basePDFOpts.MarginTop = spec.MarginTop
		basePDFOpts.MarginBottom = spec.MarginBottom
		if basePDFOpts.HeaderTemplate == "" {
			basePDFOpts.HeaderTemplate = pipeline.DefaultDocumentHeaderTemplate(spec.Title)
		}
		if basePDFOpts.FooterTemplate == "" {
			basePDFOpts.FooterTemplate = pipeline.DefaultDocumentFooterTemplate()
		}
	}

	renderPDF := renderDocumentBody
	if spec.HasCover() {
		renderPDF = renderDocumentWithCovers
	}
	if err := renderPDF(ctx, cfg, basePDFOpts, pdfPath); err != nil {
		return documentArtefactResult{}, err
	}
	if err := cfg.Builder.SetPDFInfo(pdfPath, pdf.Info{Title: spec.Title, Author: spec.Author, Subject: spec.Subject, Keywords: spec.Keywords}); err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to write PDF metadata for %s", artefactName))
		}
		return documentArtefactResult{}, fmt.Errorf("document artefact %s: write pdf metadata: %w", artefactName, err)
	}

	// Check for cancellation before signing
	if err := ctx.Err(); err != nil {
		return documentArtefactResult{}, err
	}

	// Apply digital signature if configured
	var sig *signing.Signature
	ref := strings.TrimSpace(spec.SigningProfile)
	if ref != "" {
		if spinner != nil {
			spinner.Update(fmt.Sprintf("Signing %s", artefactName))
		}
		profile, ok := cfg.SigningProfiles[ref]
		if !ok {
			if spinner != nil {
				spinner.StopWithError(fmt.Sprintf("Signing profile not found for %s", artefactName))
			}
			return documentArtefactResult{}, fmt.Errorf("document artefact %s: signing profile %s missing", artefactName, ref)
		}
		logger.Debugf("Signing PDF %s with profile %s", pdfPath, ref)
		s, err := cfg.Builder.SignPDF(ctx, pdfPath, profile)
		if err != nil {
			if spinner != nil {
				spinner.StopWithError(fmt.Sprintf("Failed to sign %s", artefactName))
			}
			return documentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artefactName, err)
		}
		sig = &s
	}

	// Success
	if spinner != nil {
		spinner.Stop()
	}
	return documentArtefactResult{Name: artefactName, PDFPath: pdfPath, Output: pdfOutputFacts(pdfPath, start, sig)}, nil
}

// renderDocumentWithCovers prints the cover pages and the body (TOC +
// content) separately and merges them into outPath, so covers stay out of the
// body's page numbers, header and footer.
func renderDocumentWithCovers(ctx context.Context, cfg buildDocumentArtefactConfig, basePDFOpts pipeline.PDFRenderOptions, outPath string) error {
	artefactName := cfg.Artifact.Document.Name
	spinner := cfg.Spinner
	if spinner != nil {
		spinner.Update(fmt.Sprintf("Rendering cover pages for %s", artefactName))
	}
	covers, err := cfg.Builder.RenderCoverPDFs(ctx, cfg.Docs, cfg.Artifact, basePDFOpts)
	if err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to render cover pages for %s", artefactName))
		}
		return err
	}
	defer covers.Remove()

	tmp, err := os.CreateTemp("", "bino-doc-body-*.pdf")
	if err != nil {
		return fmt.Errorf("document artefact %s: create temp pdf file: %w", artefactName, err)
	}
	bodyPath := tmp.Name()
	tmp.Close() //nolint:errcheck // reserves a temp name; the PDF renderer rewrites it
	defer os.Remove(bodyPath)

	if err := renderDocumentBody(ctx, cfg, basePDFOpts, bodyPath); err != nil {
		return err
	}

	if spinner != nil {
		spinner.Update(fmt.Sprintf("Merging cover pages for %s", artefactName))
	}
	parts := append(append(append([]string(nil), covers.Front...), bodyPath), covers.Back...)
	if err := cfg.Builder.MergePDFs(ctx, parts, outPath); err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to merge cover pages for %s", artefactName))
		}
		return fmt.Errorf("document artefact %s: merge cover pages: %w", artefactName, err)
	}
	return nil
}

// renderDocumentBody prints the TOC and content of a DocumentArtefact to outPath.
func renderDocumentBody(ctx context.Context, cfg buildDocumentArtefactConfig, basePDFOpts pipeline.PDFRenderOptions, outPath string) error {
	artifact := cfg.Artifact
	artefactName := artifact.Document.Name
	spinner := cfg.Spinner

	if artifact.Spec.TableOfContents {
		// ── Split-PDF pipeline: content PDF → extract page numbers → TOC PDF → merge ──
		tocOpts := pipeline.DocumentTOCPDFOptions{
			PDFOptions: basePDFOpts,
			OutputPath: outPath,
		}
		if spinner != nil {
			tocOpts.Progress = spinner.Update
		}
		if err := cfg.Builder.BuildDocumentPDFWithTOC(ctx, cfg.Docs, artifact, tocOpts); err != nil {
			if spinner != nil {
				spinner.StopWithError(fmt.Sprintf("Failed to generate PDF for %s", artefactName))
			}
			return err
		}
		return nil
	}

	// ── Single-pass: no TOC ──
	renderResult, err := cfg.Builder.RenderDocumentHTML(ctx, cfg.Docs, artifact, pipeline.DocumentArtefactRenderOptions{})
	if err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to render %s", artefactName))
		}
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if spinner != nil {
		spinner.Update(fmt.Sprintf("Generating PDF for %s", artefactName))
	}

	finalPDFOpts := basePDFOpts
	finalPDFOpts.PDFPath = outPath
	if err := cfg.Builder.RenderPDFWithData(ctx, renderResult.HTML, renderResult.LocalAssets, renderResult.EmittedData, finalPDFOpts); err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to generate PDF for %s", artefactName))
		}
		return fmt.Errorf("document artefact %s: %w", artefactName, err)
	}
	return nil
}

// writeBuildLog writes a detailed build log file with run information.
func writeBuildLog(path, runID, reportID, engineVersion string, startTime time.Time, workdir string, docs []config.Document, results []artefactResult, docResults []documentArtefactResult, sqlQueries []string, warnings []string) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create build log: %w", err)
	}

	fmt.Fprintf(file, "BINO BUILD LOG\n")
	fmt.Fprintf(file, "==============\n\n")
	fmt.Fprintf(file, "Run ID:         %s\n", runID)
	fmt.Fprintf(file, "Report ID:      %s\n", reportID)
	fmt.Fprintf(file, "Engine Version: %s\n", engineVersion)
	fmt.Fprintf(file, "Started:        %s\n", startTime.Format(time.RFC3339))
	fmt.Fprintf(file, "Completed:      %s\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(file, "Duration:       %s\n", time.Since(startTime).Round(time.Millisecond))
	fmt.Fprintf(file, "Workdir:        %s\n", workdir)

	if len(warnings) > 0 {
		fmt.Fprintf(file, "\nWARNINGS (%d)\n", len(warnings))
		fmt.Fprintf(file, "-------------\n")
		for _, w := range warnings {
			fmt.Fprintf(file, "  - %s\n", w)
		}
	}
	fmt.Fprintln(file)

	fmt.Fprintf(file, "DOCUMENTS (%d)\n", len(docs))
	fmt.Fprintf(file, "--------------\n")
	for _, doc := range docs {
		fmt.Fprintf(file, "  - %s #%d: kind=%s name=%s\n", doc.File, doc.Position, doc.Kind, doc.Name)
	}
	fmt.Fprintln(file)

	fmt.Fprintf(file, "ARTEFACTS (%d)\n", len(results))
	fmt.Fprintf(file, "--------------\n")
	for _, res := range results {
		fmt.Fprintf(file, "  - %s\n", res.Name)
		fmt.Fprintf(file, "    PDF:   %s\n", res.PDFPath)
		if res.GraphPath != "" {
			fmt.Fprintf(file, "    Graph: %s\n", res.GraphPath)
		}
		if res.ValuesPath != "" {
			fmt.Fprintf(file, "    Values: %s\n", res.ValuesPath)
		}
		if c := res.NumberCheck; c != nil {
			fmt.Fprintf(file, "    Numbers: %d values, %d matched, %d unmatched, %d differences\n", c.Values, c.Matched, c.Unmatched, c.Differences)
		}
	}

	if len(docResults) > 0 {
		fmt.Fprintln(file)
		fmt.Fprintf(file, "DOCUMENT ARTEFACTS (%d)\n", len(docResults))
		fmt.Fprintf(file, "-----------------------\n")
		for _, res := range docResults {
			fmt.Fprintf(file, "  - %s\n", res.Name)
			fmt.Fprintf(file, "    PDF: %s\n", res.PDFPath)
		}
	}

	if len(sqlQueries) > 0 {
		fmt.Fprintln(file)
		fmt.Fprintf(file, "SQL QUERIES (%d)\n", len(sqlQueries))
		fmt.Fprintf(file, "----------------\n")
		for i, query := range sqlQueries {
			fmt.Fprintf(file, "\n-- Query %d --\n", i+1)
			fmt.Fprintf(file, "%s\n", query)
		}
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close build log %s: %w", path, err)
	}
	return nil
}

type screenshotArtefactResult struct {
	ArtefactName string
	RefKind      string
	RefName      string
	FilePath     string
	Width        int
	Height       int
	Error        error
	// Duration is the time of the whole screenshot artefact.
	Duration time.Duration
}

type buildScreenshotArtefactConfig struct {
	Builder    *pipeline.Builder
	Logger     logx.Logger
	Docs       []config.Document
	Artifact   config.ScreenshotArtefact
	OutputDir  string
	ChromePath string
	Debug      bool
	Spinner    *Spinner
	// ConfineOutput works as in buildExecutionConfig.
	ConfineOutput bool
}

// buildScreenshotArtefact captures screenshots of specific components.
// It renders the HTML containing the specified layout pages, starts an ephemeral
// server, and uses Chrome to capture screenshots of individual elements.
func buildScreenshotArtefact(ctx context.Context, cfg buildScreenshotArtefactConfig) ([]screenshotArtefactResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	logger := cfg.Logger
	if logger == nil {
		logger = logx.Nop()
	}

	start := time.Now()
	spinner := cfg.Spinner
	artefactName := cfg.Artifact.Document.Name

	// Start spinner for HTML rendering
	if spinner != nil {
		spinner.Start(fmt.Sprintf("Rendering %s", artefactName))
	}
	logger.Debugf("Rendering HTML for screenshot artefact %s", artefactName)
	if err := checkOutputPath(cfg.ConfineOutput, cfg.OutputDir, cfg.Artifact.Spec.FilenamePrefix+"-x.png"); err != nil {
		return nil, fmt.Errorf("screenshot artefact %s: filenamePrefix: %w", artefactName, err)
	}

	renderResult, err := cfg.Builder.RenderScreenshotHTML(ctx, cfg.Docs, cfg.Artifact)
	if err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to render %s", artefactName))
		}
		return nil, fmt.Errorf("screenshot artefact %s: %w", artefactName, err)
	}

	// Check for cancellation before screenshot capture
	if err := ctx.Err(); err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Canceled %s", artefactName))
		}
		return nil, err
	}

	// Update spinner for screenshot capture
	if spinner != nil {
		spinner.Update(fmt.Sprintf("Capturing screenshots for %s", artefactName))
	}
	logger.Debugf("Capturing screenshots for %s", artefactName)

	// Convert config refs to Builder refs
	refs := make([]pipeline.ScreenshotRef, len(cfg.Artifact.Spec.Refs))
	for i, ref := range cfg.Artifact.Spec.Refs {
		refs[i] = pipeline.ScreenshotRef{Kind: ref.Kind, Name: ref.Name}
	}

	// Map scale setting to device scale factor
	var scaleFactor float64
	if strings.EqualFold(cfg.Artifact.Spec.Scale, "device") {
		scaleFactor = 2.0
	}

	// Capture screenshots via Builder (ephemeral server + Chrome)
	captureResults, err := cfg.Builder.CaptureScreenshotsWithData(ctx, renderResult.HTML, renderResult.LocalAssets, renderResult.EmittedData, pipeline.ScreenshotRenderOptions{
		OutputDir:             cfg.OutputDir,
		ChromePath:            cfg.ChromePath,
		Format:                cfg.Artifact.Spec.Format,
		Orientation:           cfg.Artifact.Spec.Orientation,
		Debug:                 cfg.Debug,
		WaitForComponentReady: true,
		ReadyConsolePrefix:    componentReadyConsolePrefix,
		Refs:                  refs,
		FilenamePrefix:        cfg.Artifact.Spec.FilenamePrefix,
		FilenamePattern:       cfg.Artifact.Spec.FilenamePattern,
		Scale:                 scaleFactor,
	})
	if err != nil {
		if spinner != nil {
			spinner.StopWithError(fmt.Sprintf("Failed to capture screenshots for %s", artefactName))
		}
		return nil, fmt.Errorf("screenshot artefact %s: %w", artefactName, err)
	}

	// Convert Builder results to CLI result type
	duration := time.Since(start)
	results := make([]screenshotArtefactResult, len(captureResults))
	for i, r := range captureResults {
		results[i] = screenshotArtefactResult{
			ArtefactName: artefactName,
			RefKind:      r.Ref.Kind,
			RefName:      r.Ref.Name,
			FilePath:     r.FilePath,
			Width:        r.Width,
			Height:       r.Height,
			Error:        r.Error,
			Duration:     duration,
		}
	}

	// Success
	if spinner != nil {
		spinner.Stop()
	}
	return results, nil
}

// runPostBuildHook runs the hook that often hands the output on, by an upload
// or a mail. A render that is only looked at skips it.
func runPostBuildHook(ctx context.Context, runner *hooks.Runner, env hooks.HookEnv, skip bool) error {
	if skip {
		return nil
	}
	return runner.Run(ctx, "post-build", env)
}

// buildExecutionConfig holds configuration for building all artifact types.
type buildExecutionConfig struct {
	CaptureLayoutState bool
	// ReviewMap writes a map next to each --screenshot PNG, with paths below
	// ProjectRoot. ProjectPath is set with --overlay.
	ReviewMap     bool
	ProjectRoot   string
	ProjectPath   func(file string) string
	NumberValues  bool
	VerifyNumbers bool
	Builder       *pipeline.Builder
	Logger        logx.Logger
	OutputDir     string
	ChromePath    string
	Debug         bool
	NoColor       bool
	Stdout        io.Writer
	HookRunner    *hooks.Runner
	HookEnv       hooks.HookEnv
	HostService   *plugin.BinoHostServer
	// SyncOverlay, with --overlay, adds files a hook wrote to the project.
	SyncOverlay func() error
	// ConfineOutput, with --overlay, refuses an artefact file name that
	// leaves the output directory.
	ConfineOutput bool
}

// clearPluginDatasets drops the previous artefact's datasets so plugin calls
// never see them.
func (cfg buildExecutionConfig) clearPluginDatasets() {
	if cfg.HostService != nil {
		cfg.HostService.SetDatasets(nil)
	}
}

type buildAllResults struct {
	Reports     []artefactResult
	Screenshots []screenshotArtefactResult
	Documents   []documentArtefactResult
}

// buildAllArtefacts iterates over all selected artifact types and builds them.
func buildAllArtefacts(ctx context.Context, out *Output, manifests *buildManifestData, cfg buildExecutionConfig) (*buildAllResults, error) {
	ctx = dataset.WithPeriodLog(ctx)
	spinnerCfg := SpinnerConfig{Stdout: cfg.Stdout, NoColor: cfg.NoColor}

	// Build report artifacts
	out.Step(fmt.Sprintf("Building %d artefact(s)...", len(manifests.Selected)))
	results := make([]artefactResult, 0, len(manifests.Selected))
	for _, artifact := range manifests.Selected {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		cfg.clearPluginDatasets()

		var root *reportgraph.Node
		if manifests.Graph != nil {
			node, ok := manifests.Graph.ReportArtefactByName(artifact.Document.Name)
			if !ok {
				return nil, RuntimeErrorf("graph: artefact node %s not found", artifact.Document.Name)
			}
			root = node
		}

		artefactHookEnv := cfg.HookEnv
		artefactHookEnv.ArtefactName = artifact.Document.Name
		artefactHookEnv.ArtefactKind = "report"

		entry, err := buildArtefact(ctx, buildArtefactConfig{
			CaptureLayoutState: cfg.CaptureLayoutState,
			NumberValues:       cfg.NumberValues,
			VerifyNumbers:      cfg.VerifyNumbers,
			SyncOverlay:        cfg.SyncOverlay,
			ConfineOutput:      cfg.ConfineOutput,
			Builder:            cfg.Builder,
			Logger:             cfg.Logger.Channel(artifact.Document.Name),
			Docs:               manifests.Documents,
			Artifact:           artifact,
			SigningProfiles:    manifests.SigningProfiles,
			OutputDir:          cfg.OutputDir,
			ChromePath:         cfg.ChromePath,
			Debug:              cfg.Debug,
			Graph:              manifests.Graph,
			GraphRoot:          root,
			GraphBase:          cfg.Builder.Workdir,
			Spinner:            NewSpinner(spinnerCfg),
			HookRunner:         cfg.HookRunner,
			HookEnv:            artefactHookEnv,
		})
		if err != nil {
			err = config.WithSource(artifact.Document, err)
			policy := pipeline.ClassifyInvalidLayout(err, pipeline.RenderModeBuild)
			if policy.IsInvalidRoot {
				return nil, ConfigError(err)
			}
			return nil, RuntimeError(err)
		}
		results = append(results, entry)
	}

	// Build screenshot artifacts
	var screenshotResults []screenshotArtefactResult
	if len(manifests.SelectedScreenshots) > 0 {
		out.Step(fmt.Sprintf("Capturing %d screenshot artefact(s)...", len(manifests.SelectedScreenshots)))
		for _, ssArtefact := range manifests.SelectedScreenshots {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			cfg.clearPluginDatasets()
			ssResults, err := buildScreenshotArtefact(ctx, buildScreenshotArtefactConfig{
				Builder:    cfg.Builder,
				Logger:     cfg.Logger.Channel(ssArtefact.Document.Name),
				Docs:       manifests.Documents,
				Artifact:   ssArtefact,
				OutputDir:  cfg.OutputDir,
				ChromePath: cfg.ChromePath,
				Debug:      cfg.Debug,
				Spinner:    NewSpinner(spinnerCfg),

				ConfineOutput: cfg.ConfineOutput,
			})
			if err != nil {
				return nil, RuntimeError(config.WithSource(ssArtefact.Document, err))
			}
			screenshotResults = append(screenshotResults, ssResults...)
		}
	}

	// Build document artifacts
	var documentResults []documentArtefactResult
	if len(manifests.SelectedDocuments) > 0 {
		out.Step(fmt.Sprintf("Building %d document artefact(s)...", len(manifests.SelectedDocuments)))
		for _, docArtefact := range manifests.SelectedDocuments {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			cfg.clearPluginDatasets()
			docResult, err := buildDocumentArtefact(ctx, buildDocumentArtefactConfig{
				Builder:         cfg.Builder,
				Logger:          cfg.Logger.Channel(docArtefact.Document.Name),
				Docs:            manifests.Documents,
				Artifact:        docArtefact,
				SigningProfiles: manifests.SigningProfiles,
				OutputDir:       cfg.OutputDir,
				ChromePath:      cfg.ChromePath,
				Debug:           cfg.Debug,
				Spinner:         NewSpinner(spinnerCfg),
				ConfineOutput:   cfg.ConfineOutput,
			})
			if err != nil {
				return nil, RuntimeError(config.WithSource(docArtefact.Document, err))
			}
			documentResults = append(documentResults, docResult)
		}
	}

	return &buildAllResults{
		Reports:     results,
		Screenshots: screenshotResults,
		Documents:   documentResults,
	}, nil
}

// buildManifestData holds validated manifest data ready for building.
type buildManifestData struct {
	Documents           []config.Document
	Selected            []config.Artifact
	SelectedScreenshots []config.ScreenshotArtefact
	SelectedDocuments   []config.DocumentArtefact
	SigningProfiles     map[string]config.SigningProfile
	Graph               *reportgraph.Graph
	LintFindings        []lint.Finding
	LintRunner          *lint.Runner // nil with --no-lint
}

// loadBuildManifests loads YAML documents, validates them, collects and filters
// artifacts, and builds the dependency graph. It prints progress to out.
// With screenshotOnly it stops after lint: no artefact is selected or needed.
func loadBuildManifests(ctx context.Context, out *Output, logger logx.Logger, projectRoot string, include, exclude []string, noLint, noGraph, screenshotOnly bool, kindProvider config.KindProvider, pluginLinters lint.PluginLinterRegistry) (*buildManifestData, error) {
	out.Step("Loading manifests...")
	loadStart := time.Now()
	documents, err := config.LoadDirWithOptions(ctx, projectRoot, config.LoadOptions{KindProvider: kindProvider})
	if err != nil {
		return nil, ConfigError(err)
	}
	if len(documents) == 0 {
		return nil, ConfigErrorf("no YAML documents found in %s", projectRoot)
	}

	// Fail build if any environment variables are unresolved
	// Exclude param names defined in LayoutPages (they're resolved at render time)
	paramNames := config.CollectLayoutPageParamNames(documents)
	if err := config.CheckMissingEnvVarsExcluding(documents, paramNames); err != nil {
		return nil, ConfigError(err)
	}

	out.StepDone(fmt.Sprintf("Validated %d document(s)", len(documents)), time.Since(loadStart))

	// Show manifest summary
	out.Blank()
	out.Info("Manifest summary:")
	for _, doc := range documents {
		relPath := pathutil.RelPath(projectRoot, doc.File)
		out.ListColored(fmt.Sprintf("%s #%d", relPath, doc.Position), "kind", doc.Kind, "name", doc.Name)
	}
	out.Blank()

	// Run lint rules unless disabled
	var lintFindings []lint.Finding
	var runner *lint.Runner
	if !noLint {
		lintDocs := lint.DocumentsFromConfig(documents)
		runner = lint.NewProjectRunner(projectRoot)
		lintFindings = runner.Run(ctx, lintDocs)

		// Run plugin linters.
		if pluginLinters != nil {
			pluginFindings := lint.RunPluginLinters(ctx, lintDocs, pluginLinters)
			lintFindings = append(lintFindings, pluginFindings...)
		}
		lintFindings = runner.Apply(lintFindings)

		if len(lintFindings) > 0 {
			printLintFindings(out, lintFindings, projectRoot)
			out.Blank()
		}
	}
	if screenshotOnly {
		return &buildManifestData{Documents: documents, LintFindings: lintFindings, LintRunner: runner}, nil
	}

	artifacts, err := config.CollectArtefacts(documents)
	if err != nil {
		return nil, ConfigError(err)
	}

	screenshotArtefacts, err := config.CollectScreenshotArtefacts(documents)
	if err != nil {
		return nil, ConfigError(err)
	}

	documentArtefacts, err := config.CollectDocumentArtefacts(documents)
	if err != nil {
		return nil, ConfigError(err)
	}

	if len(artifacts) == 0 && len(screenshotArtefacts) == 0 && len(documentArtefacts) == 0 {
		return nil, ConfigErrorf("no ReportArtefact, ScreenshotArtefact, or DocumentArtefact manifests found in %s", projectRoot)
	}

	signingProfiles, err := config.CollectSigningProfiles(documents)
	if err != nil {
		return nil, ConfigError(err)
	}

	// Validate that all include names exist in any artifact type
	if err := pipeline.ValidateAllArtefactNames(artifacts, screenshotArtefacts, documentArtefacts, include); err != nil {
		return nil, ConfigError(err)
	}

	filterOpts := pipeline.FilterOptions{
		Include: include,
		Exclude: exclude,
	}
	selected := pipeline.FilterArtefacts(artifacts, filterOpts)
	selectedScreenshots := pipeline.FilterScreenshotArtefacts(screenshotArtefacts, filterOpts)
	selectedDocuments := pipeline.FilterDocumentArtefacts(documentArtefacts, filterOpts)

	if len(selected) == 0 && len(selectedScreenshots) == 0 && len(selectedDocuments) == 0 {
		return nil, ConfigErrorf("no artefacts selected (check --artefact / --exclude-artefact)")
	}
	pipeline.LogArtefactWarnings(logger, selected)
	pipeline.LogDocumentArtefactWarnings(logger, selectedDocuments)

	if err := pipeline.EnsureSigningProfiles(selected, signingProfiles); err != nil {
		return nil, ConfigError(err)
	}
	if err := pipeline.EnsureDocumentSigningProfiles(selectedDocuments, signingProfiles); err != nil {
		return nil, ConfigError(err)
	}

	var graph *reportgraph.Graph
	if !noGraph {
		graph, err = reportgraph.Build(ctx, documents, kindProvider)
		if err != nil {
			return nil, RuntimeError(err)
		}
	}

	return &buildManifestData{
		Documents:           documents,
		Selected:            selected,
		SelectedScreenshots: selectedScreenshots,
		SelectedDocuments:   selectedDocuments,
		SigningProfiles:     signingProfiles,
		Graph:               graph,
		LintFindings:        lintFindings,
		LintRunner:          runner,
	}, nil
}

// resolveDataValidationMode parses a data validation mode string.
func resolveDataValidationMode(value string) (dataset.DataValidationMode, error) {
	switch value {
	case "fail":
		return dataset.DataValidationFail, nil
	case "warn":
		return dataset.DataValidationWarn, nil
	case "off":
		return dataset.DataValidationOff, nil
	default:
		return "", fmt.Errorf("invalid data-validation value %q, expected 'fail', 'warn', or 'off'", value)
	}
}

// assembleJSONBuildLog creates a JSON build log structure from collected build data.
func assembleJSONBuildLog(runID, reportID, engineVersion string, startTime time.Time, projectRoot string, documents []config.Document, results []artefactResult, queryExecMetas []duckdb.QueryExecMeta, embedOpts buildlog.EmbedOptions, execPlan *buildlog.ExecutionPlan, lintFindings []lint.Finding, buildWarnings []string) *buildlog.JSONBuildLog {
	completedTime := time.Now()

	docEntries := make([]buildlog.DocumentEntry, 0, len(documents))
	for _, doc := range documents {
		docEntries = append(docEntries, buildlog.DocumentEntry{
			File:     doc.File,
			Position: doc.Position,
			Kind:     doc.Kind,
			Name:     doc.Name,
		})
	}

	artefactEntries := make([]buildlog.ArtefactEntry, 0, len(results))
	for _, res := range results {
		entry := buildlog.ArtefactEntry{
			Name:        res.Name,
			PDF:         res.PDFPath,
			Graph:       res.GraphPath,
			LayoutState: res.LayoutStatePath,
			Values:      res.ValuesPath,
		}
		if c := res.NumberCheck; c != nil {
			entry.NumberCheck = &buildlog.NumberCheck{Values: c.Values, Matched: c.Matched, Unmatched: c.Unmatched, Differences: c.Differences}
		}
		artefactEntries = append(artefactEntries, entry)
	}

	queryEntries := make([]buildlog.QueryEntry, 0, len(queryExecMetas))
	for _, meta := range queryExecMetas {
		queryEntries = append(queryEntries, buildlog.BuildQueryEntry(meta, embedOpts))
	}

	var planSteps []buildlog.ExecutionStep
	if execPlan != nil {
		planSteps = execPlan.GetSteps()
	}

	return &buildlog.JSONBuildLog{
		RunID:         runID,
		ReportID:      reportID,
		EngineVersion: engineVersion,
		Started:       startTime,
		Completed:     completedTime,
		DurationMs:    completedTime.Sub(startTime).Milliseconds(),
		Workdir:       projectRoot,
		Documents:     docEntries,
		Artifacts:     artefactEntries,
		Queries:       queryEntries,
		ExecutionPlan: planSteps,
		Lint:          findingsToLintEntries(lintFindings),
		Warnings:      buildWarnings,
	}
}

// screenshotArtefactEntries lists the PNGs that ScreenshotArtefacts wrote.
func screenshotArtefactEntries(results []screenshotArtefactResult) []buildlog.ScreenshotEntry {
	var entries []buildlog.ScreenshotEntry
	for _, r := range results {
		if r.Error != nil {
			continue
		}
		entries = append(entries, buildlog.ScreenshotEntry{
			Ref:      r.RefKind + "/" + r.RefName,
			Artefact: r.ArtefactName,
			Path:     r.FilePath,
			Width:    r.Width,
			Height:   r.Height,
		})
	}
	return entries
}

// printBuildSummary prints the build results to the structured output.
func printBuildSummary(ctx context.Context, out *Output, projectRoot string, results []artefactResult, screenshotResults []screenshotArtefactResult, documentResults []documentArtefactResult) {
	out.Blank()
	style := StyleFromContext(ctx)
	resultItems := make([]string, 0, len(results))
	for _, res := range results {
		relPDFPath := pathutil.RelPath(projectRoot, res.PDFPath)
		item := fmt.Sprintf("%s %s %s", FormatName(res.Name), style.Dim.Sprint(SymbolArrow), FormatPath(relPDFPath))
		if res.GraphPath != "" {
			item += style.Dim.Sprintf(" (+graph)")
		}
		resultItems = append(resultItems, item)
	}
	out.Summary(fmt.Sprintf("Generated %d artefact(s):", len(results)), resultItems)

	if len(screenshotResults) > 0 {
		out.Blank()
		ssItems := make([]string, 0, len(screenshotResults))
		var ssErrors []string
		for _, res := range screenshotResults {
			if res.Error != nil {
				ssErrors = append(ssErrors, fmt.Sprintf("%s/%s: %v", res.RefKind, res.RefName, res.Error))
				continue
			}
			relPath := pathutil.RelPath(projectRoot, res.FilePath)
			item := fmt.Sprintf("%s/%s %s %s", res.RefKind, res.RefName, style.Dim.Sprint(SymbolArrow), FormatPath(relPath))
			ssItems = append(ssItems, item)
		}
		out.Summary(fmt.Sprintf("Generated %d screenshot(s):", len(ssItems)), ssItems)
		if len(ssErrors) > 0 {
			for _, errMsg := range ssErrors {
				out.Warning(fmt.Sprintf("Screenshot error: %s", errMsg))
			}
		}
	}

	if len(documentResults) > 0 {
		out.Blank()
		docItems := make([]string, 0, len(documentResults))
		for _, res := range documentResults {
			relPath := pathutil.RelPath(projectRoot, res.PDFPath)
			item := fmt.Sprintf("%s %s %s", res.Name, style.Dim.Sprint(SymbolArrow), FormatPath(relPath))
			docItems = append(docItems, item)
		}
		out.Summary(fmt.Sprintf("Generated %d document(s):", len(documentResults)), docItems)
	}
}
