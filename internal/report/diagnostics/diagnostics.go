// Package diagnostics is the single bundle-validation pipeline behind every
// editor-facing diagnostic surface: the daemon (HTTP/SSE), `bino lsp`, and
// `bino lsp-helper validate` all call Collect with their own Options instead
// of reimplementing the load → convert → lint → query-check sequence. Keeping
// one implementation makes the historic divergences (kind providers, plugin
// linters, engine compat, finding severity, nil-vs-[] JSON) impossible by
// construction.
package diagnostics

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"bino.bi/bino/internal/engine"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/annotation"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/schema"
)

// Diagnostic represents a single diagnostic message for a file/document. The
// JSON tags are the daemon's stable HTTP/SSE contract (and the lsp-helper
// stdout contract) - do not change them.
type Diagnostic struct {
	File     string `json:"file"`
	Position int    `json:"position"` // 1-based document index within multi-doc YAML
	Line     int    `json:"line"`     // 1-based line number (0 if unknown)
	Column   int    `json:"column"`   // 1-based column number (0 if unknown)
	Severity string `json:"severity"` // "error", "warning", "info", "hint"
	Message  string `json:"message"`
	Code     string `json:"code,omitempty"`  // optional error code
	Field    string `json:"field,omitempty"` // optional field path
	Hint     string `json:"hint,omitempty"`  // actionable guidance (spec.Hint)
}

// Valid reports whether a project with these diagnostics is fine: it has none,
// or only a hint (see lint.IsHint).
func Valid(diags []Diagnostic) bool {
	return !slices.ContainsFunc(diags, func(d Diagnostic) bool {
		return !lint.IsHint(lint.Finding{RuleID: d.Code, Severity: d.Severity})
	})
}

// Options configures Collect. The zero value runs the base pipeline: strict
// load, env-var check, and the default lint rules.
type Options struct {
	// KindProvider supplies plugin-registered kinds so plugin manifests are
	// not flagged as unknown. May be nil when no plugins are loaded.
	KindProvider config.KindProvider

	// SkipForeign skips strict validation of non-bino YAML (docker-compose,
	// CI files) instead of scolding it. Editor-facing callers set this.
	SkipForeign bool

	// PluginLinters, when non-nil, runs plugin-provided lint rules in
	// addition to the built-in ones.
	PluginLinters lint.PluginLinterRegistry

	// EngineCompat, when non-nil, is consulted once per Collect with the
	// bundle directory; ok=true appends the returned diagnostic (the
	// engine-version compatibility check lives in the CLI layer).
	EngineCompat func(dir string) (Diagnostic, bool)

	// ConfigDiagnostics are bino.toml problems found by the caller, such as a
	// declared plugin that did not load. They are always reported: [lint]
	// disable does not apply, because the build fails on them anyway.
	ConfigDiagnostics []Diagnostic

	// ExecuteQueries additionally executes dataset queries and appends
	// data-validation diagnostics (slower but catches data issues).
	ExecuteQueries bool
}

// Collect validates the bundle at dir and returns its diagnostics. The result
// is never nil, so serializing it always yields [] rather than null.
func Collect(ctx context.Context, dir string, opts Options) []Diagnostic {
	// The runner carries the project's [lint] table. disable governs every
	// report, the editor's included: a rule the project silenced must not
	// squiggle. It never repairs the bundle - `bino lint` and `bino build`
	// still fail on manifests they cannot read, only the rendering is hidden.
	runner := lint.NewProjectRunner(dir)

	// Load documents in strict mode to catch schema errors. Errors are
	// collected per document so every schema issue is reported, not just
	// the first one. ValidateDocuments runs inside the loader and its
	// failures land in loadErrs as well.
	var loadErrs []error
	docs, err := config.LoadDirWithOptions(ctx, dir, config.LoadOptions{
		Lenient:       false,
		KindProvider:  opts.KindProvider,
		CollectErrors: &loadErrs,
		SkipForeign:   opts.SkipForeign,
	})
	if err != nil {
		loadErrs = append(loadErrs, err)
	}
	diagnostics := make([]Diagnostic, 0, len(loadErrs))
	for _, loadErr := range loadErrs {
		for _, d := range FromLoadError(loadErr) {
			if runner.Skip(lintRuleID(d.Code)) {
				continue
			}
			diagnostics = append(diagnostics, d)
		}
	}
	if len(loadErrs) > 0 {
		// Use lenient docs so downstream checks still see schema-invalid documents
		docs, _ = config.LoadDirWithOptions(ctx, dir, config.LoadOptions{Lenient: true, KindProvider: opts.KindProvider}) //nolint:errcheck // lenient fallback pass; the strict errors were already collected
	}

	// Check for missing environment variables. Param names defined in
	// LayoutPages are excluded (they are resolved at render time).
	paramNames := config.CollectLayoutPageParamNames(docs)
	missingVars := config.CollectMissingEnvVarsExcluding(docs, paramNames)
	for _, mv := range missingVars {
		diagnostics = append(diagnostics, Diagnostic{
			File:     mv.File,
			Severity: "warning",
			Message:  fmt.Sprintf("Unresolved environment variable: %s", mv.VarName),
			Code:     "missing-env-var",
		})
	}

	if d, ok := annotationEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := gridCellLayoutEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := stackSeriesEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := structureSumsEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := timeTotalsEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := smallMultipleSpanEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := operationSentimentEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := tableOrderMeasureEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := categoryIntervalPositionEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}
	if d, ok := tableCalculationSchemeEngineDiagnostic(dir, docs); ok && !runner.Skip(d.Code) {
		diagnostics = append(diagnostics, d)
	}

	if opts.EngineCompat != nil {
		if d, ok := opts.EngineCompat(dir); ok && !runner.Skip(d.Code) {
			diagnostics = append(diagnostics, d)
		}
	}
	diagnostics = append(diagnostics, opts.ConfigDiagnostics...)

	// Run lint rules. DocumentsFromConfig carries metadata.params too - the
	// ref-params rule is inert without the declarations.
	lintDocs := lint.DocumentsFromConfig(docs)
	findings := runner.Run(ctx, lintDocs)
	if opts.PluginLinters != nil {
		pluginFindings := lint.RunPluginLinters(ctx, lintDocs, opts.PluginLinters)
		findings = append(findings, pluginFindings...)
	}
	findings = runner.Apply(findings)
	for _, f := range findings {
		sev := f.Severity
		if sev == "" {
			sev = "warning"
		}
		diagnostics = append(diagnostics, Diagnostic{
			File:     f.File,
			Position: f.DocIdx,
			Line:     f.Line,
			Column:   f.Column,
			Severity: sev,
			Message:  f.Message,
			Code:     f.RuleID,
			Field:    f.Path,
		})
	}

	if opts.ExecuteQueries && len(docs) > 0 {
		diagnostics = append(diagnostics, RunQueryValidation(ctx, dir, docs)...)
	}

	return diagnostics
}

// annotationEngineDiagnostic reports a project with Annotation documents whose
// engine is older than the release with the overlay.
func annotationEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	used := false
	for _, doc := range docs {
		used = used || doc.Kind == schema.KindAnnotation
	}
	return engineGateDiagnostic(dir, used, engine.CheckAnnotationSupport, "annotation-engine-version")
}

// gridCellLayoutEngineDiagnostic reports a project that uses grid cell size,
// alignment or captions on an engine older than the release with them.
func gridCellLayoutEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	check := engine.GridCellLayoutCheck(config.UsesSmallMultipleCard(docs))
	return engineGateDiagnostic(dir, config.UsesGridCellLayout(docs), check, "grid-cell-layout-engine-version")
}

// timeTotalsEngineDiagnostic reports a project that uses the total columns of
// a time chart or another field of that engine release on an older engine.
func timeTotalsEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	features := config.TimeTotalsFeatures(docs, nil)
	return engineGateDiagnostic(dir, len(features) > 0, engine.TimeTotalsCheck(features), "time-totals-engine-version")
}

// structureSumsEngineDiagnostic reports a project that uses the sum rows of a
// structure chart or another field of that engine release on an older engine.
func structureSumsEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	features := config.StructureSumsFeatures(docs, nil)
	return engineGateDiagnostic(dir, len(features) > 0, engine.StructureSumsCheck(features), "structure-sums-engine-version")
}

// stackSeriesEngineDiagnostic reports a project that uses the stack fields,
// the two-row axis labels or the annotation marks of that engine release on an
// older engine.
func stackSeriesEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	features := config.StackSeriesFeatures(docs, nil)
	return engineGateDiagnostic(dir, len(features) > 0, engine.StackSeriesCheck(features), "stack-series-engine-version")
}

// smallMultipleSpanEngineDiagnostic reports a project that uses cell spans,
// cell backgrounds or the other fields of that engine release on an older
// engine.
func smallMultipleSpanEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	features := config.SmallMultipleSpanFeatures(docs, nil)
	return engineGateDiagnostic(dir, len(features) > 0, engine.SmallMultipleSpanCheck(features), "small-multiple-span-engine-version")
}

// operationSentimentEngineDiagnostic reports a project that uses the variance
// sentiments _op or _opinv on an engine older than the release with them.
func operationSentimentEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	return engineGateDiagnostic(dir, config.UsesOperationSentiment(docs), engine.CheckOperationSentimentSupport, "operation-sentiment-engine-version")
}

// tableOrderMeasureEngineDiagnostic reports a project that sorts a Table by a
// variance or an interval block on an engine older than the release with it.
func tableOrderMeasureEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	return engineGateDiagnostic(dir, config.UsesTableOrderMeasure(docs), engine.CheckTableOrderMeasureSupport, "table-order-engine-version")
}

// categoryIntervalPositionEngineDiagnostic reports a project that sets a Table
// categoryIntervalPosition on an engine older than the release with it.
func categoryIntervalPositionEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	return engineGateDiagnostic(dir, config.UsesCategoryIntervalPosition(docs), engine.CheckCategoryIntervalPositionSupport, "table-category-interval-position-engine-version")
}

// tableCalculationSchemeEngineDiagnostic reports a project whose Tables turn
// on runningSum, thereofPosition or varianceWaterfall on an engine older than
// the release with them.
func tableCalculationSchemeEngineDiagnostic(dir string, docs []config.Document) (Diagnostic, bool) {
	props := config.TableCalculationSchemeProps(docs, nil)
	return engineGateDiagnostic(dir, len(props) > 0, engine.TableCalculationSchemeCheck(props), "table-calculation-scheme-engine-version")
}

// engineGateDiagnostic runs a feature gate of the engine when the project uses
// the feature, and reports a failure on the engine-version line of bino.toml.
func engineGateDiagnostic(dir string, used bool, check func(string) error, code string) (Diagnostic, bool) {
	if !used {
		return Diagnostic{}, false
	}
	cfg, err := pathutil.LoadProjectConfig(dir)
	if err != nil {
		cfg = &pathutil.ProjectConfig{}
	}
	if err := check(engine.ResolveVersion(cfg.EngineVersion)); err != nil {
		configPath := pathutil.ProjectConfigPath(dir)
		line, col := pathutil.FindEngineVersionLine(configPath)
		return Diagnostic{File: configPath, Line: line, Column: col, Severity: "error", Message: err.Error(), Code: code}, true
	}
	return Diagnostic{}, false
}

// AnnotationPointFindings checks the data points of the annotations against the
// executed datasets. A DataSource is collected only when a component binds one.
func AnnotationPointFindings(ctx context.Context, docs []config.Document, results []dataset.Result) []lint.Finding {
	// the ChartStructure fields a dataset sets by default, as the renderer merges them: any, then the kind
	defaults := func(binding string) map[string]json.RawMessage {
		for _, r := range results {
			if r.Name != binding {
				continue
			}
			fields := map[string]json.RawMessage{}
			for _, token := range []string{dataset.AnyToken, "chartstructure"} {
				for field, value := range r.Defaults[token] {
					fields[field] = value
				}
			}
			return fields
		}
		return nil
	}
	return lint.AnnotationPointFindingsWithDefaults(lint.DocumentsFromConfig(docs), AnnotationRows(ctx, docs, results), defaults)
}

// AnnotationRows returns the lookup of the rows of a binding, "$name" for a
// DataSource. It gives nil for a binding without known rows.
func AnnotationRows(ctx context.Context, docs []config.Document, results []dataset.Result) func(binding string) annotation.Rows {
	raw := make(map[string]json.RawMessage, len(results))
	for _, r := range results {
		raw[r.Name] = r.Data
	}
	collected := false
	decoded := map[string]annotation.Rows{}
	return func(binding string) annotation.Rows {
		if rows, ok := decoded[binding]; ok {
			return rows
		}
		if strings.HasPrefix(binding, "$") && !collected {
			collected = true
			if sources, _, err := datasource.Collect(ctx, docs, nil); err == nil {
				for _, s := range sources {
					raw["$"+s.Name] = s.Data
				}
			}
		}
		var rows annotation.Rows
		if data := raw[binding]; len(data) > 0 {
			if parsed, err := annotation.DecodeRows(data); err == nil {
				rows = parsed
			}
		}
		decoded[binding] = rows
		return rows
	}
}

// CategoryIntervalPositionFindings checks the categoryIntervalPosition of the
// Tables with interval setname against the executed datasets.
func CategoryIntervalPositionFindings(docs []config.Document, results []dataset.Result) []lint.Finding {
	raw := make(map[string]json.RawMessage, len(results))
	defaults := make(map[string]dataset.Defaults, len(results))
	for _, r := range results {
		raw[r.Name] = r.Data
		defaults[r.Name] = r.Defaults
	}
	return lint.CategoryIntervalPositionFindings(lint.DocumentsFromConfig(docs), func(binding string) json.RawMessage {
		return raw[binding]
	}, func(binding string) map[string]any {
		return tableDefaults(defaults[binding])
	})
}

// SmallMultipleOverrideFindings checks the panels.overrides values of the
// SmallMultiples against the executed datasets.
func SmallMultipleOverrideFindings(docs []config.Document, results []dataset.Result) []lint.Finding {
	raw := make(map[string]json.RawMessage, len(results))
	for _, r := range results {
		raw[r.Name] = r.Data
	}
	return lint.SmallMultipleOverrideFindings(lint.DocumentsFromConfig(docs), func(binding string) json.RawMessage {
		return raw[binding]
	})
}

// tableDefaults decodes the spec defaults a dataset carries for a Table: the
// `table` defaults over the `any` defaults.
func tableDefaults(defaults dataset.Defaults) map[string]any {
	out := map[string]any{}
	for _, token := range []string{dataset.AnyToken, "table"} {
		for field, raw := range defaults[token] {
			var v any
			if json.Unmarshal(raw, &v) == nil {
				out[field] = v
			}
		}
	}
	return out
}

// RunQueryValidation executes dataset queries with data validation enabled and
// maps the warnings to diagnostics, locating each warning's DataSet document
// for file/position. It backs Collect's ExecuteQueries option and the daemon's
// two-phase ValidateWithQueries. The result is never nil.
func RunQueryValidation(ctx context.Context, dir string, docs []config.Document) []Diagnostic {
	diagnostics := []Diagnostic{}

	execOpts := &dataset.ExecuteOptions{
		DataValidation:           dataset.DataValidationWarn,
		DataValidationSampleSize: dataset.GetDataValidationSampleSize(),
		ContinueOnQueryError:     true,
	}
	results, warnings, err := dataset.Execute(ctx, dir, docs, execOpts)
	if err != nil {
		diagnostics = append(diagnostics, Diagnostic{
			Severity: "warning",
			Message:  fmt.Sprintf("Query execution failed: %v", err),
			Code:     "data-validation-error",
		})
	} else {
		dataFindings := append(AnnotationPointFindings(ctx, docs, results), CategoryIntervalPositionFindings(docs, results)...)
		dataFindings = append(dataFindings, SmallMultipleOverrideFindings(docs, results)...)
		runner := lint.NewProjectRunner(dir)
		// Collect reports the gate for a value in a manifest; this one is for a dataset default.
		defaultUsed := !config.UsesCategoryIntervalPosition(docs) && dataset.DefaultsSetCategoryIntervalPosition(results)
		if d, ok := engineGateDiagnostic(dir, defaultUsed, engine.CheckCategoryIntervalPositionSupport, "table-category-interval-position-engine-version"); ok && !runner.Skip(d.Code) {
			diagnostics = append(diagnostics, d)
		}
		if len(config.StackSeriesFeatures(docs, nil)) == 0 {
			features := dataset.StackSeriesFeatures(docs, results)
			if d, ok := engineGateDiagnostic(dir, len(features) > 0, engine.StackSeriesCheck(features), "stack-series-engine-version"); ok && !runner.Skip(d.Code) {
				diagnostics = append(diagnostics, d)
			}
		}
		// the manifest check reports what the manifests use: here only what a default adds
		if features := dataset.StructureSumsDefaultFeatures(docs, results); len(features) > 0 {
			if d, ok := engineGateDiagnostic(dir, true, engine.StructureSumsCheck(features), "structure-sums-engine-version"); ok && !runner.Skip(d.Code) {
				diagnostics = append(diagnostics, d)
			}
		}
		// the manifest check reports what the manifests use: here only what a default adds
		if features := dataset.TimeTotalsDefaultFeatures(docs, results); len(features) > 0 {
			if d, ok := engineGateDiagnostic(dir, true, engine.TimeTotalsCheck(features), "time-totals-engine-version"); ok && !runner.Skip(d.Code) {
				diagnostics = append(diagnostics, d)
			}
		}
		if len(config.SmallMultipleSpanFeatures(docs, nil)) == 0 {
			features := dataset.SmallMultipleSpanFeatures(docs, results)
			if d, ok := engineGateDiagnostic(dir, len(features) > 0, engine.SmallMultipleSpanCheck(features), "small-multiple-span-engine-version"); ok && !runner.Skip(d.Code) {
				diagnostics = append(diagnostics, d)
			}
		}
		if len(config.TableCalculationSchemeProps(docs, nil)) == 0 {
			props := dataset.TableCalculationSchemeProps(docs, results)
			if d, ok := engineGateDiagnostic(dir, len(props) > 0, engine.TableCalculationSchemeCheck(props), "table-calculation-scheme-engine-version"); ok && !runner.Skip(d.Code) {
				diagnostics = append(diagnostics, d)
			}
		}
		for _, f := range runner.Apply(dataFindings) {
			diagnostics = append(diagnostics, Diagnostic{
				File:     f.File,
				Position: f.DocIdx,
				Severity: f.Severity,
				Message:  f.Message,
				Code:     f.RuleID,
				Field:    f.Path,
			})
		}
	}
	for _, w := range warnings {
		var file string
		var position int
		for _, doc := range docs {
			if doc.Kind == "DataSet" && doc.Name == w.DataSet {
				file = doc.File
				position = doc.Position
				break
			}
		}
		diagnostics = append(diagnostics, Diagnostic{
			File:     file,
			Position: position,
			Severity: "warning",
			Message:  w.Message,
			Code:     "data-validation",
			Field:    w.DataSet,
		})
	}

	return diagnostics
}

// lintRuleID maps a diagnostic code to the rule ID the lint command reports for
// the same condition. The diagnostics vocabulary splits what `bino lint` calls
// a single "manifest-load" finding into yaml-syntax and validation-error, so
// without this a [lint] disable entry could silence the CLI but not the editor.
func lintRuleID(code string) string {
	switch code {
	case "yaml-syntax", "validation-error":
		return "manifest-load"
	default:
		return code
	}
}
