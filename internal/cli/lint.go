package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/plugin"
	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/version"
)

// newLintCommand creates the lint subcommand.
// It loads and validates manifests, then runs lint rules and reports findings.
func newLintCommand() *cobra.Command { //nolint:gocognit // grandfathered complexity - refactor before extending
	var (
		workdir        string
		outDir         string
		lintLogFormat  string
		executeQueries bool
		dataTimeout    time.Duration
		failOnWarnings bool
	)

	cmd := &cobra.Command{
		Use:   "lint",
		Short: "Validate manifests and run lint rules without building",
		Long: strings.TrimSpace(`Load manifests, validate against the schema, and run lint rules.
It never generates PDFs. Without --with-data it runs no query.

With --with-data (alias --execute-queries) lint also checks the data: every
DataSet query runs with LIMIT 0, the columns components read are compared
with the query results, DataSources that components bind must be readable, and
local CSV files are sniffed for header, delimiter and date format problems. --data-timeout bounds these checks.

Lint findings are warnings by default; the exit code is non-zero when manifests
fail to load, when a rule is raised to "error" in bino.toml's [lint] table, when
--with-data finds a failing query, a missing column or an unreadable DataSource,
or with --fail-on-warnings.`),
		Example: strings.TrimSpace(`  bino lint
  bino lint --work-dir ./reports
  bino lint --lint-log-format json
  bino lint --with-data --data-timeout 2m`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			logger := logx.FromContext(ctx).Channel("lint")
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
			out.Header(fmt.Sprintf("BINO LINT %s", version.Version))

			// Find project root (directory containing bino.toml)
			projectRoot, err := pipeline.ResolveProjectRoot(workdir)
			if err != nil {
				return ConfigError(err)
			}

			// Load plugins if declared.
			var kindProvider config.KindProvider
			var pluginLinters lint.PluginLinterRegistry
			projectCfg, cfgErr := pathutil.LoadProjectConfig(projectRoot)
			if cfgErr == nil {
				mgr, err := loadProjectPlugins(ctx, logger, projectCfg, projectRoot)
				if err != nil {
					return err
				}
				if mgr != nil {
					defer mgr.ShutdownAll(ctx)
					kindProvider = mgr.Registry()
					pluginLinters = plugin.NewLinterRegistry(mgr.Registry())
				}
			}

			runner := lint.NewProjectRunner(projectRoot)
			for _, w := range runner.ConfigWarnings() {
				out.Warning("bino.toml: " + w)
			}
			if cfgErr != nil {
				// The runner falls back to defaults when bino.toml cannot be
				// read, so a [lint] table in an unparseable file is silently
				// inert. Say so instead of letting the entries vanish.
				out.Warning(fmt.Sprintf("bino.toml could not be read, so any [lint] configuration was ignored: %v", cfgErr))
			}

			// Engine version compatibility check. Runs before manifest loading so
			// the finding is reported even when YAML manifests fail to parse -
			// the engine pin is the more actionable problem in that case. Forces
			// a non-zero exit independent of --fail-on-warnings.
			var compatFatal bool
			var compatFinding lint.Finding
			if cfgErr == nil && !runner.Skip("engine-version-incompatible") {
				if f, fatal := engineCompatFinding(projectRoot, projectCfg.EngineVersion); fatal {
					compatFinding = f
					compatFatal = true
				}
			}

			// Check for cancellation before starting expensive manifest loading
			if err := ctx.Err(); err != nil {
				return err
			}

			// Step 1: Load and validate manifests. Schema errors are collected
			// instead of aborting so every issue in the bundle is reported.
			out.Step("Loading manifests...")
			loadStart := time.Now()
			var loadErrors []error
			documents, err := config.LoadDirWithOptions(ctx, projectRoot, config.LoadOptions{KindProvider: kindProvider, CollectErrors: &loadErrors})
			if err != nil {
				if compatFatal {
					out.Blank()
					printCompatFinding(out, projectRoot, compatFinding)
				}
				return ConfigError(err)
			}
			if len(documents) == 0 && len(loadErrors) == 0 {
				if compatFatal {
					out.Blank()
					printCompatFinding(out, projectRoot, compatFinding)
					return RuntimeErrorf("engine-version-incompatible")
				}
				return ConfigErrorf("no YAML documents found in %s", projectRoot)
			}

			rawSchemaFindings := schemaFindingsFromErrors(loadErrors)
			schemaFindings := runner.Apply(rawSchemaFindings)
			if len(loadErrors) > 0 {
				out.StepDone(fmt.Sprintf("Validated %d document(s), %d failed validation", len(documents), len(loadErrors)), time.Since(loadStart))
			} else {
				out.StepDone(fmt.Sprintf("Validated %d document(s)", len(documents)), time.Since(loadStart))
			}

			// Convert config.Document to lint.Document
			lintDocs := lint.DocumentsFromConfig(documents)

			// Step 2: Run lint rules
			out.Step("Running lint rules...")
			lintStart := time.Now()
			findings := runner.Run(ctx, lintDocs)

			// Run plugin linters.
			if pluginLinters != nil {
				pluginFindings := lint.RunPluginLinters(ctx, lintDocs, pluginLinters)
				findings = append(findings, pluginFindings...)
			}
			if len(loadErrors) == 0 { // a document that did not load is no missing reference
				var serveEnv map[string]string
				if cfgErr == nil {
					serveEnv = projectCfg.Serve.Env.Values
				}
				findings = append(findings, serveFindings(ctx, projectRoot, documents, kindProvider, serveEnv)...)
			}
			findings = runner.Apply(findings)

			out.StepDone(fmt.Sprintf("Checked %d rule(s)", len(runner.Rules())), time.Since(lintStart))

			// Prepend the compat finding (resolved earlier) so it renders first.
			if compatFatal {
				findings = append([]lint.Finding{compatFinding}, findings...)
			}

			// A feature like annotations needs a newer engine than a project without it.
			gateFindings, gateFatalID := featureGateFindings(projectRoot, projectCfg, documents)
			findings = append(gateFindings, findings...)
			opGateFinding, opGateFatal := operationSentimentEngineFinding(projectRoot, projectCfg, documents)
			if opGateFatal {
				findings = append([]lint.Finding{opGateFinding}, findings...)
			}
			findings = append(tableEngineFindings(projectRoot, projectCfg, documents), findings...)

			// Step 3: Check the data (optional)
			var dataValidationWarnings []dataset.Warning
			if executeQueries {
				findings, dataValidationWarnings = runDataChecks(ctx, out, dataRun{
					projectRoot: projectRoot,
					projectCfg:  projectCfg,
					documents:   documents,
					kinds:       kindProvider,
					runner:      runner,
					timeout:     dataTimeout,
				}, findings)
			}

			// Print schema validation issues
			if len(schemaFindings) > 0 {
				out.Blank()
				out.Warning(fmt.Sprintf("Found %d schema validation issue(s):", len(schemaFindings)))
				printFindingLines(out, projectRoot, schemaFindings, runner)
			}

			// Only severities the project set in bino.toml carry weight: "error"
			// fails on its own, "info" is exempt from --fail-on-warnings. Rules
			// that emit "error" natively stay advisory, as they always were. The
			// printed report and the exit code read the same counts, so the body
			// can never contradict the exit.
			errCount, warnCount, infoCount := countByLintSeverity(runner, findings)

			// Print lint findings
			if len(findings) > 0 {
				out.Blank()
				out.Warning(lintFindingSummary(errCount, warnCount, infoCount))
				printFindingLines(out, projectRoot, findings, runner)
			} else {
				out.Blank()
				out.Done("No lint warnings found")
			}

			// Print data validation warnings
			if len(dataValidationWarnings) > 0 {
				out.Blank()
				out.Warning(fmt.Sprintf("Found %d data validation warning(s):", len(dataValidationWarnings)))
				for _, w := range dataValidationWarnings {
					out.List(fmt.Sprintf("[data-validation] %s: %s", w.DataSet, w.Message))
				}
			}

			// Build output directory
			outputDir := pipeline.ResolveOutputDir(projectRoot, outDir)
			if err := pathutil.EnsureDir(outputDir); err != nil {
				logger.Warnf("failed to create output directory: %v", err)
			}

			// Write lint log (schema issues first, then lint findings)
			logFindings := append(append([]lint.Finding{}, schemaFindings...), findings...)
			logPath := filepath.Join(outputDir, fmt.Sprintf("bino-lint-%s.log", shortRunID))
			if err := writeLintLog(logPath, runID, startTime, projectRoot, documents, logFindings); err != nil {
				logger.Warnf("failed to write lint log: %v", err)
			}

			// Write JSON lint log if requested
			if lintLogFormat == "json" {
				jsonLogPath := filepath.Join(outputDir, fmt.Sprintf("bino-lint-%s.json", shortRunID))
				if err := writeLintJSONLog(jsonLogPath, runID, startTime, projectRoot, documents, logFindings, dataValidationWarnings); err != nil {
					logger.Warnf("failed to write JSON lint log: %v", err)
				}
			}

			out.Blank()
			out.Done("Lint complete")

			// Engine version incompatibility is a runtime-fatal condition; force
			// a non-zero exit regardless of --fail-on-warnings.
			if compatFatal {
				return RuntimeErrorf("engine-version-incompatible")
			}
			if gateFatalID != "" {
				return RuntimeErrorf("%s", gateFatalID)
			}

			// Manifests that failed to load stay fatal even when [lint] hides
			// their findings: lint must never report success on a bundle it
			// could not read. The count is the pre-filter one, so it is honest.
			if len(loadErrors) > 0 {
				return ConfigErrorf("schema validation failed: %d issue(s) in %d document(s)", len(rawSchemaFindings), len(loadErrors))
			}

			if errCount > 0 {
				return RuntimeErrorf("lint found %d error(s)", errCount)
			}

			totalWarnings := warnCount + len(dataValidationWarnings)
			if failOnWarnings && totalWarnings > 0 {
				return RuntimeErrorf("lint found %d warning(s)", totalWarnings)
			}

			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.Flags().StringVarP(&workdir, "work-dir", "w", ".", "Working directory containing report manifests")
	cmd.Flags().StringVar(&outDir, "out-dir", "dist", "Directory (relative to --work-dir) for lint logs")
	cmd.Flags().StringVar(&lintLogFormat, "lint-log-format", "text", "Lint log file format: 'text' for human-readable or 'json' for machine-parseable")
	cmd.Flags().BoolVar(&executeQueries, "with-data", false,
		"Run the dataset queries and check the data: SQL errors, missing columns, CSV format (slower)")
	cmd.Flags().BoolVar(&executeQueries, "execute-queries", false, "Alias for --with-data")
	cmd.Flags().DurationVar(&dataTimeout, "data-timeout", 60*time.Second,
		"Time limit for the --with-data checks; on expiry lint reports what it found so far (0 = no limit)")
	cmd.Flags().BoolVar(&failOnWarnings, "fail-on-warnings", false,
		"Exit with non-zero code if any warnings are found (useful for CI)")

	return cmd
}

// schemaFindingsFromErrors converts manifest load errors collected by
// config.LoadDirWithOptions into findings, one per schema issue, so that
// every issue is listed (and logged) alongside lint warnings.
func schemaFindingsFromErrors(loadErrors []error) []lint.Finding {
	var findings []lint.Finding
	for _, err := range loadErrors {
		var schemaErr *spec.SchemaValidationError
		if errors.As(err, &schemaErr) {
			for _, se := range schemaErr.Errors {
				message := se.Description
				if h := spec.Hint(se); h != "" {
					message += "; hint: " + h
				}
				findings = append(findings, lint.Finding{
					RuleID:  "schema-validation",
					File:    schemaErr.File,
					DocIdx:  schemaErr.DocPosition,
					Path:    se.Field,
					Line:    se.Line,
					Column:  se.Column,
					Message: message,
				})
			}
			continue
		}
		findings = append(findings, lint.Finding{
			RuleID:  "manifest-load",
			Message: err.Error(),
		})
	}
	return findings
}

// serveFindings returns the liveArtefactFindings of a project with the variables
// that `bino serve` gets from serveEnv, the [serve.env] table of bino.toml. docs
// was loaded without them.
func serveFindings(ctx context.Context, projectRoot string, docs []config.Document, provider config.KindProvider, serveEnv map[string]string) []lint.Finding {
	hasLive := slices.ContainsFunc(docs, func(doc config.Document) bool { return doc.Kind == "LiveReportArtefact" })
	if len(serveEnv) > 0 && hasLive {
		var added []string
		for name := range serveEnv {
			if _, ok := os.LookupEnv(name); !ok {
				added = append(added, name)
			}
		}
		pathutil.CommandEnv{Values: serveEnv}.Apply(nil)
		defer func() {
			for _, name := range added {
				os.Unsetenv(name) //nolint:errcheck // best effort, like Apply
			}
		}()
		var err error
		if docs, err = config.LoadDirWithOptions(ctx, projectRoot, config.LoadOptions{KindProvider: provider}); err != nil {
			findings := schemaFindingsFromErrors([]error{err})
			for i := range findings {
				f := &findings[i]
				f.RuleID, f.Severity = "live-artefact-invalid", "error"
				f.Message = "the project does not load with the values of [serve.env]: " + f.Message
				if f.File == "" {
					f.File, f.DocIdx = errorSource(err)
				}
			}
			return findings
		}
	}
	return liveArtefactFindings(ctx, docs, provider)
}

// liveArtefactFindings reports each LiveReportArtefact that `bino serve` does
// not start. It is not a lint.Rule because lint often runs without the
// environment of the server, and a lint.Document does not tell what is missing.
func liveArtefactFindings(ctx context.Context, docs []config.Document, provider config.KindProvider) []lint.Finding {
	finding := func(doc config.Document, err error) lint.Finding {
		return lint.Finding{RuleID: "live-artefact-invalid", Message: err.Error(), File: doc.File, DocIdx: doc.Position, Severity: "error"}
	}
	liveArtefacts, err := config.CollectLiveArtefacts(docs)
	if err != nil {
		file, position := errorSource(err)
		return []lint.Finding{finding(config.Document{File: file, Position: position}, err)}
	}
	artifacts, err := config.CollectArtefacts(docs)
	if err != nil {
		return nil //nolint:nilerr // two of the same name, a load error already
	}

	var findings []lint.Finding
	for _, live := range liveArtefacts {
		findings = append(findings, undeclaredParamFindings(ctx, live, docs, provider)...)
		// An error: the text of a missing environment variable can be a part of the YAML.
		if misplaced, err := misplacedLists(ctx, live, docs, provider); err == nil {
			for _, m := range misplaced {
				f := finding(config.Document{File: m.File, Position: m.Position},
					fmt.Errorf("%s %q %s. Route %q of LiveReportArtefact %q declares it with multiple. %s", m.Kind, m.Doc, m.problem(), m.route, live.Document.Name, misplacedListHint))
				f.Path = m.Path
				findings = append(findings, f)
			}
		}
		if config.LiveCheckNeedsServer(live.Document) {
			continue
		}
		if err := validateLiveArtefact(live, artifacts, docs); err != nil {
			findings = append(findings, finding(live.Document, err))
		}
	}
	return findings
}

// undeclaredParamFindings reports what stops the start of `bino serve` when the
// environment of the server has no value for it, and the texts that it shows
// with a gap.
func undeclaredParamFindings(ctx context.Context, live config.LiveArtefact, docs []config.Document, provider config.KindProvider) []lint.Finding {
	var findings []lint.Finding
	reported := make(map[[2]string]bool) // file and name
	add := func(u undeclaredParam, format string, args ...any) {
		reported[[2]string{u.file, u.name}] = true
		findings = append(findings, lint.Finding{
			RuleID:   "live-artefact-undeclared-param",
			Message:  fmt.Sprintf(format, args...) + ". A variable that only the server has counts too, but lint does not see it",
			File:     u.file,
			DocIdx:   u.position,
			Severity: "warning",
		})
	}
	// An error of the two checks: the text of a missing environment variable can
	// be a part of the YAML.
	if undeclared, err := undeclaredParams(ctx, live, docs, provider); err == nil {
		for _, u := range undeclared {
			add(u, "route %q of LiveReportArtefact %q uses ${%s} and does not declare it. %s", u.route, live.Document.Name, u.name, undeclaredParamHint)
		}
	}
	if open, err := openFixedText(live, docs, provider); err == nil {
		for _, u := range open {
			add(u, "%s of LiveReportArtefact %q uses ${%s}. No parameter fills this place, so bino serve shows a gap or does not start. "+
				"Give the reference a default like ${NAME:x}, or set the environment variable", u.route, live.Document.Name, u.name)
		}
	}
	for _, m := range config.CollectMissingEnvVarsExcluding(docs, appParamNames(live, docs)) {
		if !reported[[2]string{m.File, m.VarName}] {
			add(undeclaredParam{file: m.File, name: m.VarName}, "a file of LiveReportArtefact %q uses ${%s}, and nothing in the app declares it. %s",
				live.Document.Name, m.VarName, undeclaredParamHint)
		}
	}
	return findings
}

// countByLintSeverity splits findings by the severity the project set in
// bino.toml's [lint] table. A rule without an override counts as a warning
// whatever severity it emits natively - that is what the exit code has always
// keyed on.
func countByLintSeverity(runner *lint.Runner, findings []lint.Finding) (errCount, warnCount, infoCount int) {
	for _, f := range findings {
		switch lintSeverity(runner, f) {
		case "error":
			errCount++
		case "info":
			infoCount++
		default:
			warnCount++
		}
	}
	return errCount, warnCount, infoCount
}

// lintSeverity is the severity a finding counts with: the [lint] override,
// else the own severity of a data check or a hint, else none (a warning).
func lintSeverity(runner *lint.Runner, f lint.Finding) string {
	if sev := runner.SeverityOverride(f.RuleID); sev != "" {
		return sev
	}
	if lint.IsDataRule(f.RuleID) || lint.IsHint(f) {
		return f.Severity
	}
	return ""
}

// lintFindingSummary renders the count line above the finding list. Without a
// [lint] table every finding is a warning and the wording is the historic one.
func lintFindingSummary(errCount, warnCount, infoCount int) string {
	if errCount == 0 && infoCount == 0 {
		return fmt.Sprintf("Found %d lint warning(s):", warnCount)
	}
	parts := make([]string, 0, 3)
	if errCount > 0 {
		parts = append(parts, fmt.Sprintf("%d error(s)", errCount))
	}
	if warnCount > 0 {
		parts = append(parts, fmt.Sprintf("%d warning(s)", warnCount))
	}
	if infoCount > 0 {
		parts = append(parts, fmt.Sprintf("%d info", infoCount))
	}
	return "Found " + strings.Join(parts, ", ") + " lint finding(s):"
}

// printFindingLines prints findings one per line with file:line:col locations.
// A rule the project re-graded in [lint] severity leads with that severity;
// without a [lint] table the line is byte-for-byte what it always was.
func printFindingLines(out *Output, projectRoot string, findings []lint.Finding, runner *lint.Runner) {
	for _, f := range findings {
		relPath := pathutil.RelPath(projectRoot, f.File)
		loc := relPath
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d:%d", relPath, f.Line, f.Column)
		} else if f.DocIdx > 0 {
			loc = fmt.Sprintf("%s #%d", relPath, f.DocIdx)
		}
		if f.Path != "" {
			loc = fmt.Sprintf("%s (%s)", loc, f.Path)
		}
		line := fmt.Sprintf("[%s] %s: %s", f.RuleID, loc, f.Message)
		if sev := lintSeverity(runner, f); sev != "" {
			line = fmt.Sprintf("[%s] %s", sev, line)
		}
		out.List(line)
	}
}

// findingsToLintEntries converts lint findings to build log lint entries.
func findingsToLintEntries(findings []lint.Finding) []buildlog.LintEntry {
	entries := make([]buildlog.LintEntry, 0, len(findings))
	for _, f := range findings {
		entries = append(entries, buildlog.BuildLintEntry(
			f.RuleID, f.Severity, f.Message, f.File, f.DocIdx, f.Path, f.Line, f.Column,
		))
	}
	return entries
}

// writeLintLog writes a human-readable lint log file.
func writeLintLog(path, runID string, startTime time.Time, workdir string, docs []config.Document, findings []lint.Finding) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create lint log: %w", err)
	}

	fmt.Fprintf(file, "BINO LINT LOG\n")
	fmt.Fprintf(file, "=============\n\n")
	fmt.Fprintf(file, "Run ID:     %s\n", runID)
	fmt.Fprintf(file, "Started:    %s\n", startTime.Format(time.RFC3339))
	fmt.Fprintf(file, "Completed:  %s\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(file, "Duration:   %s\n", time.Since(startTime).Round(time.Millisecond))
	fmt.Fprintf(file, "Workdir:    %s\n\n", workdir)

	fmt.Fprintf(file, "DOCUMENTS (%d)\n", len(docs))
	fmt.Fprintf(file, "--------------\n")
	for _, doc := range docs {
		relPath := pathutil.RelPath(workdir, doc.File)
		fmt.Fprintf(file, "  - %s #%d: kind=%s name=%s\n", relPath, doc.Position, doc.Kind, doc.Name)
	}
	fmt.Fprintln(file)

	header := "LINT WARNINGS"
	for _, f := range findings {
		if f.Severity != "" && f.Severity != "warning" {
			header = "LINT FINDINGS"
			break
		}
	}
	fmt.Fprintf(file, "%s (%d)\n", header, len(findings))
	fmt.Fprintf(file, "------------------\n")
	if len(findings) == 0 {
		fmt.Fprintln(file, "  (none)")
	} else {
		for _, f := range findings {
			relPath := pathutil.RelPath(workdir, f.File)
			loc := relPath
			if f.DocIdx > 0 {
				loc = fmt.Sprintf("%s #%d", relPath, f.DocIdx)
			}
			if f.Path != "" {
				loc = fmt.Sprintf("%s (%s)", loc, f.Path)
			}
			fmt.Fprintf(file, "  - [%s] %s: %s\n", f.RuleID, loc, f.Message)
		}
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close lint log %s: %w", path, err)
	}
	return nil
}

// LintJSONLog represents the JSON structure for lint-only logs.
type LintJSONLog struct {
	RunID      string                   `json:"run_id"`
	Started    time.Time                `json:"started"`
	Completed  time.Time                `json:"completed"`
	DurationMs int64                    `json:"duration_ms"`
	Workdir    string                   `json:"workdir"`
	Documents  []buildlog.DocumentEntry `json:"documents"`
	Lint       []buildlog.LintEntry     `json:"lint"`
	// DataWarnings are what running the datasets warned about, with --with-data.
	// They have no file and line.
	DataWarnings []LintDataWarning `json:"data_warnings,omitempty"`
}

// LintDataWarning is one warning of a dataset.
type LintDataWarning struct {
	DataSet string `json:"dataset"`
	Message string `json:"message"`
}

// writeLintJSONLog writes a JSON lint log file.
func writeLintJSONLog(path, runID string, startTime time.Time, workdir string, docs []config.Document, findings []lint.Finding, warnings []dataset.Warning) error {
	completedTime := time.Now()

	// Build document entries
	docEntries := make([]buildlog.DocumentEntry, 0, len(docs))
	for _, doc := range docs {
		docEntries = append(docEntries, buildlog.DocumentEntry{
			File:     doc.File,
			Position: doc.Position,
			Kind:     doc.Kind,
			Name:     doc.Name,
		})
	}

	log := &LintJSONLog{
		RunID:      runID,
		Started:    startTime,
		Completed:  completedTime,
		DurationMs: completedTime.Sub(startTime).Milliseconds(),
		Workdir:    workdir,
		Documents:  docEntries,
		Lint:       findingsToLintEntries(findings),
	}
	for _, w := range warnings {
		log.DataWarnings = append(log.DataWarnings, LintDataWarning{DataSet: w.DataSet, Message: w.Message})
	}

	return writeJSON(path, log)
}

// writeJSON writes any value as indented JSON to a file.
func writeJSON(path string, v any) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create JSON file: %w", err)
	}

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	encErr := enc.Encode(v)
	closeErr := file.Close()
	if encErr != nil {
		return fmt.Errorf("encode JSON: %w", encErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close JSON file %s: %w", path, closeErr)
	}
	return nil
}

// printLintFindings prints lint findings to the output.
// This is a helper for use in build and preview commands.
func printLintFindings(out *Output, findings []lint.Finding, baseDir string) {
	findings = slices.DeleteFunc(slices.Clone(findings), lint.IsHint)
	if len(findings) == 0 {
		return
	}
	out.Blank()
	out.Warning(fmt.Sprintf("Lint warnings (%d):", len(findings)))
	for _, f := range findings {
		relPath := pathutil.RelPath(baseDir, f.File)
		loc := relPath
		if f.DocIdx > 0 {
			loc = fmt.Sprintf("%s #%d", relPath, f.DocIdx)
		}
		if f.Path != "" {
			loc = fmt.Sprintf("%s (%s)", loc, f.Path)
		}
		out.List(fmt.Sprintf("[%s] %s: %s", f.RuleID, loc, f.Message))
	}
}
