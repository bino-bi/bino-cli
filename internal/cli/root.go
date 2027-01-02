// Package cli implements the bino command-line interface.
//
// # Context and Cancellation Semantics
//
// The CLI uses Go's context.Context to propagate cancellation signals throughout
// the application. This enables graceful shutdown when users press Ctrl+C or when
// the process receives SIGTERM.
//
// ## Signal Handling
//
// The main package creates a root context using signal.NotifyContext that listens
// for os.Interrupt (Ctrl+C) and syscall.SIGTERM. This context is passed to
// app.Execute() and propagated to all subcommands via cobra's ExecuteContext.
//
// ## Cancellation Behavior by Command
//
// ### build
// - Checks ctx.Err() before starting each artifact build
// - Propagates context to datasource collection (DuckDB queries)
// - Propagates context to ephemeral HTTP server for PDF rendering
// - Propagates context to Chrome PDF rendering
// - On cancellation: stops current artifact, shuts down ephemeral server, returns
//
// ### preview
// - Propagates context to HTTP server's Start() method
// - Propagates context to file watcher's Run() method
// - Propagates context to content refresh operations
// - On cancellation: gracefully shuts down HTTP server with 5s timeout
//
// ## Package-Level Context Expectations
//
// ### internal/report/datasource
// - Collect() respects context for DuckDB session lifecycle
// - Individual queries use context with configurable timeout (BNR_MAX_QUERY_DURATION_MS)
// - Parent context cancellation stops in-flight queries
//
// ### internal/httpserver
// - Server.Start() blocks until context is canceled
// - Graceful shutdown with 5-second timeout for in-flight requests, 25 seconds in serve
// - SSE connections respect request context for cleanup
//
// ### internal/chrome
// - RenderPDF() checks ctx.Err() at entry
// - Page navigation timeout is separate from context cancellation
// - waitForComponentReady() respects context for early termination
//
// ## Implementation Guidelines
//
// 1. Always check ctx.Err() at function entry points before expensive operations
// 2. Use context.WithTimeout for operations with bounded duration
// 3. Propagate context to all I/O operations (HTTP requests, database queries)
// 4. On cancellation, clean up resources (close connections, stop servers)
// 5. Return ctx.Err() or wrap it with additional context
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/updater"
	"bino.bi/bino/internal/version"
)

// newRootCommand creates the root cobra command for the bino CLI.
// The command's context is set via ExecuteContext from the main package
// and carries cancellation signals for graceful shutdown.
// annotationStdoutIsData marks a command (or command group) whose stdout is
// machine-consumed data. The root PersistentPreRunE routes all logging to
// stderr for such commands so log lines cannot corrupt the output stream.
const annotationStdoutIsData = "stdout-is-data"

func newRootCommand() *cobra.Command {
	var (
		verbose   bool
		noColor   bool
		logFormat string
	)
	cmd := &cobra.Command{
		Use:   "bino",
		Short: "Generate report bundles for BinoBI",
		Long:  "bino orchestrates data collection and rendering pipelines for report automation.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			updater.CleanupOldFiles()

			// Check if setup has been completed for commands that need it.
			// Skip for: setup, version, update, help, completion, about, and
			// publish - publishing talks to the registry and needs no engine
			// or browser, so the setup banner would only be noise.
			cmdName := cmd.Name()
			skipSetupCheck := cmdName == "setup" || cmdName == "version" || cmdName == "update" ||
				cmdName == "help" || cmdName == "completion" || cmdName == "about" ||
				cmdName == "publish"
			// Stateless builds promise that stderr holds only one JSON error,
			// so neither the banner nor the update notice may print there.
			stateless := isStatelessBuild(cmd)
			if !skipSetupCheck && !stateless {
				state, err := updater.LoadState()
				if err == nil && !state.SetupCompleted {
					fmt.Fprintln(os.Stderr, "")
					fmt.Fprintln(os.Stderr, "┌─────────────────────────────────────────────────────┐")
					fmt.Fprintln(os.Stderr, "│  Setup required: run 'bino setup' to download      │")
					fmt.Fprintln(os.Stderr, "│  Chrome headless shell needed for PDF rendering.   │")
					fmt.Fprintln(os.Stderr, "└─────────────────────────────────────────────────────┘")
					fmt.Fprintln(os.Stderr, "")
				}
			}

			// Run non-blocking update check in background
			// Skip if CI=1 or BINO_DISABLE_UPDATE_CHECK=1 (for CI/air-gapped/IDE usage)
			if !stateless && os.Getenv("CI") == "" && os.Getenv("BINO_DISABLE_UPDATE_CHECK") == "" {
				go func() {
					if result, _ := updater.CheckForUpdate(ctx); result != nil { //nolint:errcheck // best-effort check; failure just means no update notice
						// Print to stderr to avoid polluting stdout (e.g. json output)
						fmt.Fprintf(os.Stderr, "\nUpdate available: %s -> %s\nRun 'bino update' to upgrade.\n\n",
							version.Version, result.LatestVersion)
					}
				}()
			}

			ctx = logx.WithDebug(ctx, verbose)

			// Initialize centralized styling with NO_COLOR handling
			// This sets color.NoColor globally and initializes the style palette
			effectiveNoColor := noColor || os.Getenv("NO_COLOR") != ""
			InitStyle(effectiveNoColor)
			ctx = WithStyle(ctx, GetStyle())
			ctx = logx.WithNoColor(ctx, effectiveNoColor)

			// Create the logger: colored terminal output by default, JSON
			// lines for production deployments (log aggregation). Commands
			// whose stdout is machine-consumed data (annotationStdoutIsData,
			// inherited from any ancestor) get all logging on stderr instead.
			infoOut := cmd.OutOrStdout()
			for c := cmd; c != nil; c = c.Parent() {
				if c.Annotations[annotationStdoutIsData] == "true" {
					infoOut = cmd.ErrOrStderr()
					break
				}
			}
			var logger logx.Logger
			switch logFormat {
			case "", "text":
				logger = logx.NewTerminalWithColor(infoOut, cmd.ErrOrStderr(), verbose, effectiveNoColor)
			case "json":
				logger = logx.NewJSON(infoOut, cmd.ErrOrStderr(), verbose)
			default:
				return ConfigErrorf("invalid --log-format %q: expected \"text\" or \"json\"", logFormat)
			}

			// Only show run ID in logger prefix when verbose mode is enabled
			if verbose {
				if runID := logx.RunIDFromContext(ctx); runID != "" {
					// Use short run ID (first 8 characters) for display
					shortID := runID
					if len(runID) > 8 {
						shortID = runID[:8]
					}
					logger = logger.Channel(shortID)
				}
			}

			ctx = logx.WithLogger(ctx, logger)
			cmd.SetContext(ctx)
			return nil
		},
	}

	cmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose logging and show run ID")
	cmd.PersistentFlags().BoolVar(&verbose, "debug", false, "Enable verbose logging (alias for --verbose)")
	_ = cmd.PersistentFlags().MarkHidden("debug") //nolint:errcheck // static flag name; keep --debug working but prefer --verbose in docs
	cmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colored output")
	cmd.PersistentFlags().StringVar(&logFormat, "log-format", "text", "Log output format: 'text' (colored terminal) or 'json' (one JSON object per line)")

	cmd.AddCommand(newVersionCommand())
	cmd.AddCommand(newAboutCommand())
	cmd.AddCommand(newSetupCommand())
	cmd.AddCommand(newBuildCommand())
	cmd.AddCommand(newPreviewCommand())
	cmd.AddCommand(newServeCommand())
	cmd.AddCommand(newLintCommand())
	cmd.AddCommand(newGraphCommand())
	cmd.AddCommand(newDatasetCommand())
	cmd.AddCommand(newInitCommand())
	cmd.AddCommand(newLSPCommand())
	cmd.AddCommand(newCacheCommand())
	cmd.AddCommand(newUpdateCommand())
	cmd.AddCommand(newAddCommand())
	cmd.AddCommand(newDaemonCommand())
	cmd.AddCommand(newMCPCommand())
	cmd.AddCommand(newLSPServerCommand())
	cmd.AddCommand(newSchemaCommand())
	cmd.AddCommand(newPluginCommand())
	cmd.AddCommand(newRegistryCommand())
	cmd.AddCommand(newPublishCommand())
	return cmd
}

// isStatelessBuild reports whether cmd is `bino build --stateless`.
func isStatelessBuild(cmd *cobra.Command) bool {
	if cmd.Name() != "build" {
		return false
	}
	v, err := cmd.Flags().GetBool("stateless")
	return err == nil && v
}
