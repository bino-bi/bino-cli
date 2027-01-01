// Package pipeline provides shared build/preview/serve logic for manifest loading,
// artifact selection, and HTML rendering. Both CLI build and preview commands
// use these helpers to ensure consistent behavior and options.
package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/cover"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	reportgraph "bino.bi/bino/internal/report/graph"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/markdown"
	"bino.bi/bino/internal/report/mdscan"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// LoadResult captures the outcome of loading and validating manifests from a workdir.
type LoadResult struct {
	Workdir         string
	Documents       []config.Document
	Artifacts       []config.Artifact
	SigningProfiles map[string]config.SigningProfile
}

// LoadManifests loads and validates all manifest documents from the given workdir.
// It returns collected artifacts and signing profiles ready for further processing.
// The kindProvider parameter is optional and enables plugin kind validation.
func LoadManifests(ctx context.Context, workdir string, kindProvider config.KindProvider) (LoadResult, error) {
	absDir, err := ResolveWorkdir(workdir)
	if err != nil {
		return LoadResult{}, err
	}

	docs, err := config.LoadDirWithOptions(ctx, absDir, config.LoadOptions{KindProvider: kindProvider})
	if err != nil {
		return LoadResult{}, fmt.Errorf("load manifests: %w", err)
	}
	if len(docs) == 0 {
		return LoadResult{}, fmt.Errorf("no YAML documents found in %s", absDir)
	}

	artifacts, err := config.CollectArtefacts(docs)
	if err != nil {
		return LoadResult{}, fmt.Errorf("collect artefacts: %w", err)
	}

	signingProfiles, err := config.CollectSigningProfiles(docs)
	if err != nil {
		return LoadResult{}, fmt.Errorf("collect signing profiles: %w", err)
	}

	return LoadResult{
		Workdir:         absDir,
		Documents:       docs,
		Artifacts:       artifacts,
		SigningProfiles: signingProfiles,
	}, nil
}

// FilterOptions specifies which artifacts to include or exclude from processing.
type FilterOptions struct {
	// Include lists specific metadata.name entries to process (empty means all).
	Include []string
	// Exclude lists metadata.name entries to skip.
	Exclude []string
}

// FilterArtefacts selects artifacts based on include/exclude rules.
// If Include is non-empty, only those names are selected (in order).
// Exclude names are always removed from the result.
// Names in Include that don't match any artifact are skipped (they may be ScreenshotArtefact names).
// Use ValidateArtefactNames to check that all include names exist before calling this function.
func FilterArtefacts(all []config.Artifact, opts FilterOptions) []config.Artifact {
	excludeSet := make(map[string]struct{})
	for _, name := range opts.Exclude {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		excludeSet[name] = struct{}{}
	}

	if len(opts.Include) > 0 {
		index := make(map[string]config.Artifact, len(all))
		for _, art := range all {
			index[art.Document.Name] = art
		}
		seen := make(map[string]struct{})
		var filtered []config.Artifact
		for _, raw := range opts.Include {
			name := strings.TrimSpace(raw)
			if name == "" {
				continue
			}
			if _, dup := seen[name]; dup {
				continue
			}
			art, ok := index[name]
			if !ok {
				// Skip - may be a ScreenshotArtefact name
				continue
			}
			if _, blocked := excludeSet[name]; blocked {
				continue
			}
			filtered = append(filtered, art)
			seen[name] = struct{}{}
		}
		return filtered
	}

	filtered := make([]config.Artifact, 0, len(all))
	for _, art := range all {
		if _, blocked := excludeSet[art.Document.Name]; blocked {
			continue
		}
		filtered = append(filtered, art)
	}
	return filtered
}

// FilterDocumentArtefacts selects document artifacts based on include/exclude rules.
// If Include is non-empty, only those names are selected (in order).
// Exclude names are always removed from the result.
func FilterDocumentArtefacts(all []config.DocumentArtefact, opts FilterOptions) []config.DocumentArtefact {
	excludeSet := make(map[string]struct{})
	for _, name := range opts.Exclude {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		excludeSet[name] = struct{}{}
	}

	if len(opts.Include) > 0 {
		index := make(map[string]config.DocumentArtefact, len(all))
		for _, art := range all {
			index[art.Document.Name] = art
		}
		seen := make(map[string]struct{})
		var filtered []config.DocumentArtefact
		for _, raw := range opts.Include {
			name := strings.TrimSpace(raw)
			if name == "" {
				continue
			}
			if _, dup := seen[name]; dup {
				continue
			}
			art, ok := index[name]
			if !ok {
				// Skip - may be another artifact type
				continue
			}
			if _, blocked := excludeSet[name]; blocked {
				continue
			}
			filtered = append(filtered, art)
			seen[name] = struct{}{}
		}
		return filtered
	}

	filtered := make([]config.DocumentArtefact, 0, len(all))
	for _, art := range all {
		if _, blocked := excludeSet[art.Document.Name]; blocked {
			continue
		}
		filtered = append(filtered, art)
	}
	return filtered
}

// FilterScreenshotArtefacts selects screenshot artifacts based on include/exclude rules.
// If Include is non-empty, only those names are selected (in order).
// Exclude names are always removed from the result.
// Unlike FilterArtefacts, this function does not error when an include name is not found,
// as it may be a ReportArtefact name instead.
func FilterScreenshotArtefacts(all []config.ScreenshotArtefact, opts FilterOptions) []config.ScreenshotArtefact {
	excludeSet := make(map[string]struct{})
	for _, name := range opts.Exclude {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		excludeSet[name] = struct{}{}
	}

	if len(opts.Include) > 0 {
		index := make(map[string]config.ScreenshotArtefact, len(all))
		for _, art := range all {
			index[art.Document.Name] = art
		}
		seen := make(map[string]struct{})
		var filtered []config.ScreenshotArtefact
		for _, raw := range opts.Include {
			name := strings.TrimSpace(raw)
			if name == "" {
				continue
			}
			if _, dup := seen[name]; dup {
				continue
			}
			art, ok := index[name]
			if !ok {
				// Skip - may be a ReportArtefact name
				continue
			}
			if _, blocked := excludeSet[name]; blocked {
				continue
			}
			filtered = append(filtered, art)
			seen[name] = struct{}{}
		}
		return filtered
	}

	filtered := make([]config.ScreenshotArtefact, 0, len(all))
	for _, art := range all {
		if _, blocked := excludeSet[art.Document.Name]; blocked {
			continue
		}
		filtered = append(filtered, art)
	}
	return filtered
}

// ValidateArtefactNames checks that all include names exist in either the ReportArtefact
// or ScreenshotArtefact lists.
func ValidateArtefactNames(artifacts []config.Artifact, screenshots []config.ScreenshotArtefact, include []string) error {
	return ValidateAllArtefactNames(artifacts, screenshots, nil, include)
}

// ValidateAllArtefactNames checks that all include names exist in any of the artifact type lists.
func ValidateAllArtefactNames(artifacts []config.Artifact, screenshots []config.ScreenshotArtefact, documents []config.DocumentArtefact, include []string) error {
	if len(include) == 0 {
		return nil
	}

	// Build a set of all known artifact names
	known := make(map[string]struct{})
	for _, art := range artifacts {
		known[art.Document.Name] = struct{}{}
	}
	for _, ss := range screenshots {
		known[ss.Document.Name] = struct{}{}
	}
	for _, doc := range documents {
		known[doc.Document.Name] = struct{}{}
	}

	// Check that all include names exist
	for _, raw := range include {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if _, ok := known[name]; !ok {
			return fmt.Errorf("artefact %q not found", name)
		}
	}
	return nil
}

// EnsureSigningProfiles verifies that all artifacts referencing a signing profile
// have that profile available in the provided map.
func EnsureSigningProfiles(artifacts []config.Artifact, profiles map[string]config.SigningProfile) error {
	for _, art := range artifacts {
		ref := strings.TrimSpace(art.Spec.SigningProfile)
		if ref == "" {
			continue
		}
		if _, ok := profiles[ref]; !ok {
			return fmt.Errorf("artefact %s references unknown SigningProfile %q", art.Document.Name, ref)
		}
	}
	return nil
}

// LogArtefactWarnings logs any warnings collected during artifact validation.
func LogArtefactWarnings(logger logx.Logger, artifacts []config.Artifact) {
	if logger == nil {
		return
	}
	for _, art := range artifacts {
		for _, warn := range art.Warnings {
			logger.Warnf("%s", warn)
		}
	}
}

// RenderOptions configures HTML rendering for a single artifact or preview.
type RenderOptions struct {
	// Workdir is the working directory for dataset execution. Required for datasets.
	Workdir string
	// Language for internationalization (defaults to "de" if empty).
	Language string
	// Orientation for rendering (e.g., "landscape", "portrait").
	Orientation string
	// Format for page sizing (e.g., "xga", "a4").
	Format string
	// Mode indicates whether this is a build or preview render.
	Mode RenderMode
	// EngineVersion specifies the template engine version to use (e.g., "v1.2.3").
	EngineVersion string
	// QueryLogger is called for each SQL query executed. May be nil.
	QueryLogger func(query string)
	// QueryExecLogger is called for each query execution with detailed metadata. May be nil.
	QueryExecLogger duckdb.QueryExecLogger
	// EmbedOptions configures CSV embedding for build logs.
	EmbedOptions buildlog.EmbedOptions
	// ExecutionPlan tracks build execution steps. May be nil.
	ExecutionPlan *buildlog.ExecutionPlan
	// ConstraintContext provides the context for evaluating inline child constraints.
	// May be nil if no constraint filtering is needed for inline children.
	ConstraintContext *spec.ConstraintContext
	// AllDocs is the complete unfiltered document set. Used to distinguish between
	// refs that don't exist vs refs that were filtered by constraints. When provided,
	// refs that exist in AllDocs but not in the filtered docs are silently skipped.
	// Refs that don't exist in AllDocs at all will error unless marked optional.
	AllDocs []config.Document
	// DataValidation controls how data validation errors are handled.
	DataValidation dataset.DataValidationMode
	// DataValidationSampleSize limits how many rows are validated.
	DataValidationSampleSize int
	// ContinueOnQueryError downgrades dataset query failures to warnings
	// instead of failing the render. See dataset.ExecuteOptions.
	ContinueOnQueryError bool
	// LayoutPageParams provides override values for LayoutPage parameters.
	// Used by serve mode to pass URL query params as LayoutPage param values.
	LayoutPageParams map[string]string
	// Session is an optional pre-existing DuckDB session to reuse across renders.
	// When set, dataset execution reuses this session instead of creating a fresh one.
	// The caller is responsible for closing the session.
	Session *duckdb.Session

	// PluginOptions carries plugin integration state (datasource routing, extra head markup).
	// May be nil when no plugins are loaded.
	PluginOptions *render.PluginOptions

	// PostRenderHTMLHook is called after HTML generation with the rendered markup.
	// Returns potentially modified HTML. May be nil.
	PostRenderHTMLHook func(ctx context.Context, html []byte) ([]byte, error)

	// PostDatasetHook is called after dataset execution with the dataset results.
	// Receives dataset name/JSONRows/columns tuples. May be nil.
	PostDatasetHook func(ctx context.Context, datasets []DatasetPayload) error
	// DatasetShape counts the rows and reads the columns of the executed
	// datasets (RenderResult.Datasets), for the build fact sheet.
	DatasetShape bool

	// DataChecks are the checks of the data that drawn components bind.
	DataChecks DataChecks

	// RootComponent, when set, renders the named standalone component directly
	// inside <bn-context> with no wrapping LayoutPage. Only leaf component kinds
	// (Text, Table, ChartStructure, ChartTime, ChartScatter, ChartBubble, ChartBullet, Image) are supported. Used by the
	// embedding endpoint to preview a single component.
	RootComponent string

	// SelectedStyle is the artefact-level ComponentStyle name inherited as a
	// default by LayoutPages and their descendants (nearest ancestor wins).
	SelectedStyle string

	// I18nNamespace is the artefact-level i18n namespace inherited as a
	// default by LayoutPages and their descendants (nearest ancestor wins).
	I18nNamespace string

	// UsesOnly and OptionSets: see FrameRenderOptions.
	UsesOnly   bool
	OptionSets []string
}

// DatasetPayload carries dataset results through pipeline hooks.
type DatasetPayload struct {
	Name     string
	JSONRows []byte
	// Columns are the keys of the first row, in row order, and RowCount the
	// number of rows. Both are set only with DatasetShape.
	Columns  []string
	RowCount int
	// Cached is true when the rows came from the dataset cache.
	Cached bool
	// Duration is the time the dataset took, see dataset.Result.
	Duration time.Duration
}

// RenderResult captures the outcome of rendering HTML from documents.
type RenderResult struct {
	HTML        []byte
	LocalAssets []render.LocalAsset
	Diagnostics []datasource.Diagnostic
	// EmittedData carries dataset/datasource bodies that must be registered on
	// httpserver.Server when the renderer ran in url mode. Nil in inline mode.
	EmittedData []render.EmittedData
	// Warnings are render-time findings destined for the build log.
	Warnings []string
	// Datasets are the rows of every executed dataset, by name.
	Datasets []DatasetPayload
	// Facts is what a build render drew, for the fact sheet; nil outside
	// build mode.
	Facts *render.Facts
}

// FrameRenderResult captures the outcome of a two-phase (frame + context) render.
// This is used for preview mode to enable faster initial page loads.
type FrameRenderResult struct {
	// FrameHTML is the lightweight shell with template engine and placeholder.
	FrameHTML []byte
	// ContextHTML is the full bn-context block for SSE delivery.
	ContextHTML []byte
	// LocalAssets lists files that need to be served by the preview HTTP server.
	LocalAssets []render.LocalAsset
	// Diagnostics contains any warnings or errors from datasource/dataset processing.
	Diagnostics []datasource.Diagnostic
	// EmittedData carries dataset/datasource bodies that must be registered on
	// httpserver.Server when the renderer ran in url mode. Nil in inline mode.
	EmittedData []render.EmittedData
	// DataErr is set in serve mode when a DataSource that a component binds
	// could not be read. The page has no rows for it.
	DataErr error
	// Uses is only set with FrameRenderOptions.UsesOnly.
	Uses []config.Document
}

// RenderHTML generates HTML from the provided documents using the given options.
// This is the shared entry point for both build and preview rendering.
// If Workdir is provided, datasets will be executed and their results included.
func RenderHTML(ctx context.Context, docs []config.Document, opts RenderOptions) (RenderResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	var datasetResults []dataset.Result
	var diags []datasource.Diagnostic

	// Execute datasets if workdir is provided
	if opts.Workdir != "" {
		// Track dataset execution step if execution plan is enabled
		var stepID string
		if opts.ExecutionPlan != nil {
			stepID = opts.ExecutionPlan.StartStep(buildlog.StepExecuteDatasets, "pipeline")
		}

		execOpts := &dataset.ExecuteOptions{
			QueryLogger:              opts.QueryLogger,
			QueryExecLogger:          opts.QueryExecLogger,
			EmbedOptions:             opts.EmbedOptions,
			DataValidation:           opts.DataValidation,
			DataValidationSampleSize: opts.DataValidationSampleSize,
			ContinueOnQueryError:     opts.ContinueOnQueryError,
			Session:                  opts.Session,
		}
		results, warnings, err := dataset.Execute(ctx, opts.Workdir, docs, execOpts)

		// End dataset execution step
		if opts.ExecutionPlan != nil {
			opts.ExecutionPlan.EndStep(stepID, err)
		}

		if err != nil {
			return RenderResult{}, fmt.Errorf("pipeline: execute datasets: %w", err)
		}
		datasetResults = results
		// Convert dataset warnings to diagnostics
		for _, w := range warnings {
			diags = append(diags, datasource.Diagnostic{
				Datasource: w.DataSet,
				Stage:      "dataset",
				Err:        fmt.Errorf("%s", w.Message),
			})
		}

		// Dispatch post-dataset hook if set.
		if opts.PostDatasetHook != nil {
			payloads := make([]DatasetPayload, len(datasetResults))
			for i, r := range datasetResults {
				payloads[i] = DatasetPayload{Name: r.Name, JSONRows: r.Data}
			}
			if hookErr := opts.PostDatasetHook(ctx, payloads); hookErr != nil {
				logx.FromContext(ctx).Warnf("post-dataset hook error: %v", hookErr)
			}
		}
	}

	// Track render step if execution plan is enabled
	var renderStepID string
	if opts.ExecutionPlan != nil {
		renderStepID = opts.ExecutionPlan.StartStep(buildlog.StepRenderHTML, "pipeline")
	}

	result, renderDiags, err := render.GenerateHTMLFromDocumentsWithDatasets(ctx, docs, datasetResults, opts.Language, opts.Orientation, opts.Format, opts.Mode, diags, opts.ConstraintContext, opts.EngineVersion, opts.AllDocs, opts.PluginOptions, opts.RootComponent, opts.SelectedStyle, opts.I18nNamespace)

	// End render step
	if opts.ExecutionPlan != nil {
		opts.ExecutionPlan.EndStep(renderStepID, err)
	}

	if err != nil {
		return RenderResult{Diagnostics: append(diags, renderDiags...)}, err
	}
	if opts.Mode == RenderModeBuild {
		uses := render.FindUses(ctx, docs, datasetResults, opts.Format, opts.ConstraintContext, opts.AllDocs)
		drawn := drawnData{docs: docs, allDocs: opts.AllDocs, drawn: uses.Docs, bound: uses.Read, results: datasetResults, sources: result.Sources, diags: renderDiags}
		if drawn.allDocs == nil {
			drawn.allDocs = docs
		}
		if c := opts.ConstraintContext; c != nil && c.ArtefactKind == "screenshot" {
			drawn.given = render.FindUses(ctx, withMarkedParams(docs), datasetResults, opts.Format, c, opts.AllDocs).Read
		}
		if err := opts.DataChecks.checkBound(opts.Workdir, drawn, opts.ContinueOnQueryError); err != nil {
			return RenderResult{Diagnostics: renderDiags}, err
		}
		opts.DataChecks.checkPages(ctx, drawn, result.Facts, opts.ConstraintContext)
	}

	// Dispatch post-render-html hook.
	if opts.PostRenderHTMLHook != nil {
		modifiedHTML, hookErr := opts.PostRenderHTMLHook(ctx, result.HTML)
		if hookErr != nil {
			logx.FromContext(ctx).Warnf("post-render-html hook error: %v", hookErr)
		} else {
			result.HTML = modifiedHTML
		}
	}

	return RenderResult{
		HTML:        result.HTML,
		LocalAssets: result.LocalAssets,
		Diagnostics: renderDiags,
		EmittedData: result.EmittedData,
		Warnings:    result.Warnings,
		Datasets:    datasetPayloads(datasetResults, opts.DatasetShape),
		Facts:       result.Facts,
	}, nil
}

// datasetPayloads returns the executed datasets. withShape also counts the
// rows and reads the columns, for the build fact sheet.
func datasetPayloads(results []dataset.Result, withShape bool) []DatasetPayload {
	if len(results) == 0 {
		return nil
	}
	payloads := make([]DatasetPayload, len(results))
	for i, r := range results {
		payloads[i] = DatasetPayload{Name: r.Name, JSONRows: r.Data, Cached: r.Cached, Duration: r.Duration}
		if withShape {
			payloads[i].RowCount, payloads[i].Columns = rowShape(r.Data)
		}
	}
	return payloads
}

// rowShape counts the rows of a JSON array of objects and returns the keys
// of the first row in their order. Malformed input gives what was read so far.
func rowShape(data []byte) (rows int, columns []string) {
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return 0, nil
	}
	for dec.More() {
		if rows == 0 {
			if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
				return rows, columns
			}
			for dec.More() {
				key, err := dec.Token()
				if err != nil {
					return rows, columns
				}
				if k, ok := key.(string); ok {
					columns = append(columns, k)
				}
				var skip json.RawMessage
				if err := dec.Decode(&skip); err != nil {
					return rows, columns
				}
			}
			if _, err := dec.Token(); err != nil {
				return rows, columns
			}
		} else {
			var skip json.RawMessage
			if err := dec.Decode(&skip); err != nil {
				return rows, columns
			}
		}
		rows++
	}
	return rows, columns
}

// RenderArtefactOptions configures HTML rendering for a specific artifact.
type RenderArtefactOptions struct {
	// EngineVersion specifies the template engine version to use (e.g., "v1.2.3").
	EngineVersion string
	// QueryLogger is called for each SQL query executed. May be nil.
	QueryLogger func(query string)
	// QueryExecLogger is called for each query execution with detailed metadata. May be nil.
	QueryExecLogger duckdb.QueryExecLogger
	// EmbedOptions configures CSV embedding for build logs.
	EmbedOptions buildlog.EmbedOptions
	// ExecutionPlan tracks build execution steps. May be nil.
	ExecutionPlan *buildlog.ExecutionPlan
	// DataValidation controls how data validation errors are handled.
	DataValidation dataset.DataValidationMode
	// DataValidationSampleSize limits how many rows are validated.
	DataValidationSampleSize int
	// ContinueOnQueryError downgrades dataset query failures to warnings
	// instead of failing the render. See dataset.ExecuteOptions.
	ContinueOnQueryError bool
	// PluginOptions carries plugin integration state. May be nil.
	PluginOptions *render.PluginOptions
	// PostRenderHTMLHook is called after HTML generation. May be nil.
	PostRenderHTMLHook func(ctx context.Context, html []byte) ([]byte, error)
	// PostDatasetHook is called after dataset execution. May be nil.
	PostDatasetHook func(ctx context.Context, datasets []DatasetPayload) error
	// DatasetShape counts the rows and reads the columns of the executed
	// datasets (RenderResult.Datasets), for the build fact sheet.
	DatasetShape bool
	// DataChecks are the checks of the data that drawn components bind.
	DataChecks DataChecks
}

// RenderArtefactHTML generates HTML for a specific artifact using its spec settings.
// It uses RenderModeBuild by default since artifacts are typically rendered for PDF generation.
// For preview rendering, use RenderArtefactHTMLForPreview instead.
// The workdir parameter is required for dataset execution.
func RenderArtefactHTML(ctx context.Context, workdir string, docs []config.Document, artifact config.Artifact, opts RenderArtefactOptions) (RenderResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	// Build constraint context from artifact
	constraintCtx, err := buildConstraintContext(artifact, spec.ModeBuild)
	if err != nil {
		return RenderResult{}, err
	}

	// Filter documents by constraints for this artifact
	filtered, err := filterArtefactDocsByConstraints(docs, constraintCtx, artifact.Spec.LayoutPages)
	if err != nil {
		return RenderResult{}, err
	}

	// Validate name uniqueness after filtering, before LayoutPages are selected by name
	if err := config.ValidateArtefactNames(artifact.Document.Name, filtered, nil); err != nil {
		return RenderResult{}, err
	}

	skipped := constraintSkippedPages(docs, filtered, artifact.Spec.LayoutPages)

	// Select LayoutPages by refs
	filtered, err = selectLayoutPagesByRefs(filtered, artifact.Spec.LayoutPages)
	if err != nil {
		return RenderResult{}, fmt.Errorf("artefact %s: %w", artifact.Document.Name, err)
	}

	result, err := RenderHTML(ctx, filtered, RenderOptions{
		Workdir:                  workdir,
		Language:                 artifact.Spec.Language,
		Orientation:              artifact.Spec.Orientation,
		Format:                   artifact.Spec.Format,
		Mode:                     RenderModeBuild,
		EngineVersion:            opts.EngineVersion,
		QueryLogger:              opts.QueryLogger,
		QueryExecLogger:          opts.QueryExecLogger,
		EmbedOptions:             opts.EmbedOptions,
		ExecutionPlan:            opts.ExecutionPlan,
		ConstraintContext:        constraintCtx,
		AllDocs:                  docs,
		DataValidation:           opts.DataValidation,
		DataValidationSampleSize: opts.DataValidationSampleSize,
		ContinueOnQueryError:     opts.ContinueOnQueryError,
		PluginOptions:            opts.PluginOptions,
		PostRenderHTMLHook:       opts.PostRenderHTMLHook,
		PostDatasetHook:          opts.PostDatasetHook,
		DataChecks:               opts.DataChecks,
		SelectedStyle:            artifact.Spec.SelectedStyle,
		I18nNamespace:            artifact.Spec.I18nNamespace,
		DatasetShape:             opts.DatasetShape,
	})
	if result.Facts != nil {
		result.Facts.SkippedPages = append(skipped, result.Facts.SkippedPages...)
	}
	return result, err
}

// constraintSkippedPages lists the LayoutPages the artefact selects that its
// constraints removed.
func constraintSkippedPages(all, kept []config.Document, refs config.LayoutPagesOrRefs) []render.SkippedPageFact {
	keptPages := map[string]bool{}
	for _, doc := range kept {
		if doc.Kind == "LayoutPage" {
			keptPages[doc.Name] = true
		}
	}
	var out []render.SkippedPageFact
	for _, doc := range all {
		if doc.Kind == "LayoutPage" && !keptPages[doc.Name] && layoutPageListed(refs, doc.Name) {
			out = append(out, render.SkippedPageFact{Name: doc.Name, Reason: render.SkipConstraint})
		}
	}
	return out
}

// RenderScreenshotArtefactOptions configures screenshot artifact HTML rendering.
type RenderScreenshotArtefactOptions struct {
	EngineVersion            string
	QueryLogger              func(string)
	QueryExecLogger          duckdb.QueryExecLogger
	EmbedOptions             buildlog.EmbedOptions
	ExecutionPlan            *buildlog.ExecutionPlan
	DataValidation           dataset.DataValidationMode
	DataValidationSampleSize int
	ContinueOnQueryError     bool
	PluginOptions            *render.PluginOptions
	PostRenderHTMLHook       func(ctx context.Context, html []byte) ([]byte, error)
	PostDatasetHook          func(ctx context.Context, datasets []DatasetPayload) error
	DataChecks               DataChecks
}

// RenderScreenshotArtefactHTML generates HTML for capturing screenshots.
// It renders the specified layout pages and their dependencies.
// When layoutPages is empty, pages are auto-discovered from refs.
// The workdir parameter is required for dataset execution.
func RenderScreenshotArtefactHTML(ctx context.Context, workdir string, docs []config.Document, artifact config.ScreenshotArtefact, opts RenderScreenshotArtefactOptions) (RenderResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	// Build constraint context from screenshot artifact
	constraintCtx, err := buildScreenshotConstraintContext(artifact, spec.ModeBuild)
	if err != nil {
		return RenderResult{}, err
	}

	// Filter documents by constraints for this artifact
	filtered, err := filterDocsByConstraintsWithContext(docs, constraintCtx)
	if err != nil {
		return RenderResult{}, err
	}

	// Validate name uniqueness after filtering
	if err := config.ValidateArtefactNames(artifact.Document.Name, filtered, nil); err != nil {
		return RenderResult{}, err
	}

	// Determine which layout pages to render
	layoutPages := artifact.Spec.LayoutPages
	if len(layoutPages) == 0 {
		// Auto-discover pages containing the referenced components,
		// and synthesize wrapper pages for standalone components not on any page.
		var syntheticDocs []config.Document
		layoutPages, syntheticDocs, err = resolveScreenshotRefs(filtered, artifact.Spec.Refs, artifact.Spec.Format, artifact.Spec.Orientation)
		if err != nil {
			return RenderResult{}, fmt.Errorf("screenshot artefact %s: %w", artifact.Document.Name, err)
		}
		if len(syntheticDocs) > 0 {
			filtered = append(filtered, syntheticDocs...)
		}
	}

	// Further filter to only include specified layout pages and their dependencies
	filtered, err = filterDocsForLayoutPages(filtered, layoutPages)
	if err != nil {
		return RenderResult{}, err
	}

	return RenderHTML(ctx, filtered, RenderOptions{
		Workdir:                  workdir,
		Language:                 artifact.Spec.Language,
		Orientation:              artifact.Spec.Orientation,
		Format:                   artifact.Spec.Format,
		Mode:                     RenderModeBuild,
		EngineVersion:            opts.EngineVersion,
		QueryLogger:              opts.QueryLogger,
		QueryExecLogger:          opts.QueryExecLogger,
		EmbedOptions:             opts.EmbedOptions,
		ExecutionPlan:            opts.ExecutionPlan,
		ConstraintContext:        constraintCtx,
		AllDocs:                  docs,
		DataValidation:           opts.DataValidation,
		DataValidationSampleSize: opts.DataValidationSampleSize,
		ContinueOnQueryError:     opts.ContinueOnQueryError,
		PluginOptions:            opts.PluginOptions,
		PostRenderHTMLHook:       opts.PostRenderHTMLHook,
		PostDatasetHook:          opts.PostDatasetHook,
		DataChecks:               opts.DataChecks,
	})
}

// buildScreenshotConstraintContext creates a constraint context from a screenshot artifact.
func buildScreenshotConstraintContext(artifact config.ScreenshotArtefact, mode spec.Mode) (*spec.ConstraintContext, error) {
	specMap, err := spec.ToMap(artifact.Document.Raw)
	if err != nil {
		return nil, fmt.Errorf("screenshot artefact %s: parse spec for constraints: %w", artifact.Document.Name, err)
	}

	return &spec.ConstraintContext{
		Labels:       artifact.Labels,
		Spec:         specMap,
		Mode:         mode,
		ArtefactKind: "screenshot",
	}, nil
}

// resolveScreenshotRefs resolves screenshot refs to layout pages.
// For each ref it first looks for an existing LayoutPage containing a matching child.
// If none is found it checks whether a standalone component document exists with
// the matching kind+name and synthesizes a minimal wrapper LayoutPage for it.
// Returns the list of page names to render and any synthetic documents to inject.
func resolveScreenshotRefs(docs []config.Document, refs []config.ScreenshotRef, format, orientation string) (pages []string, syntheticDocs []config.Document, err error) {
	if len(refs) == 0 {
		return nil, nil, fmt.Errorf("no refs specified")
	}

	type pageChild struct {
		Kind     string `json:"kind"`
		Ref      string `json:"ref,omitempty"`
		Metadata struct {
			Name string `json:"name"`
		} `json:"metadata"`
	}
	type pageLayout struct {
		Spec struct {
			Children []pageChild `json:"children"`
		} `json:"spec"`
	}

	// Build lookup set from refs
	type refKey struct{ Kind, Name string }
	refSet := make(map[refKey]bool, len(refs))
	for _, r := range refs {
		refSet[refKey{r.Kind, r.Name}] = true
	}

	// Phase 1: scan LayoutPages for children matching the refs
	resolved := make(map[refKey]bool)
	seen := make(map[string]bool)
	for _, doc := range docs {
		if doc.Kind != "LayoutPage" {
			continue
		}
		var layout pageLayout
		if err := json.Unmarshal(doc.Raw, &layout); err != nil {
			continue
		}
		for _, child := range layout.Spec.Children {
			name := child.Metadata.Name
			if name == "" {
				name = child.Ref
			}
			key := refKey{child.Kind, name}
			if name != "" && refSet[key] {
				resolved[key] = true
				if !seen[doc.Name] {
					seen[doc.Name] = true
					pages = append(pages, doc.Name)
				}
			}
		}
	}

	// Phase 2: for unresolved refs, look for standalone component documents
	// and synthesize minimal wrapper pages
	for _, r := range refs {
		key := refKey{r.Kind, r.Name}
		if resolved[key] {
			continue
		}
		// Look for a standalone document matching kind+name
		found := false
		for _, doc := range docs {
			if doc.Kind == r.Kind && doc.Name == r.Name {
				found = true
				break
			}
		}
		if !found {
			return nil, nil, fmt.Errorf("ref %s/%s not found as page child or standalone component", r.Kind, r.Name)
		}

		// Synthesize a minimal LayoutPage that wraps this component via ref
		pageName := "_screenshot_" + strings.ToLower(r.Kind) + "_" + r.Name
		raw, _ := json.Marshal(map[string]any{ //nolint:errcheck // literal map of strings cannot fail to marshal
			"apiVersion": "bino.bi/v1alpha1",
			"kind":       "LayoutPage",
			"metadata":   map[string]any{"name": pageName},
			"spec": map[string]any{
				"pageFormat":      format,
				"pageOrientation": orientation,
				"children": []map[string]any{
					{"kind": r.Kind, "ref": r.Name},
				},
			},
		})
		syntheticDocs = append(syntheticDocs, config.Document{
			Kind: "LayoutPage",
			Name: pageName,
			Raw:  raw,
		})
		pages = append(pages, pageName)
	}

	if len(pages) == 0 {
		refNames := make([]string, len(refs))
		for i, r := range refs {
			refNames[i] = r.Kind + "/" + r.Name
		}
		return nil, nil, fmt.Errorf("no layout pages found containing refs: %s", strings.Join(refNames, ", "))
	}
	return pages, syntheticDocs, nil
}

// filterDocsForLayoutPages filters documents to include only the specified layout pages
// and all documents they depend on (datasources, datasets, components, etc.).
func filterDocsForLayoutPages(docs []config.Document, layoutPageNames []string) ([]config.Document, error) {
	if len(layoutPageNames) == 0 {
		return nil, fmt.Errorf("no layout pages specified")
	}

	// Build a set of required layout page names
	requiredPages := make(map[string]bool)
	for _, name := range layoutPageNames {
		requiredPages[name] = true
	}

	// Filter documents: keep all non-LayoutPage docs (they might be dependencies)
	// and only the specified LayoutPage docs
	result := make([]config.Document, 0, len(docs))
	foundPages := make(map[string]bool)
	for _, doc := range docs {
		if doc.Kind == "LayoutPage" {
			if requiredPages[doc.Name] {
				result = append(result, doc)
				foundPages[doc.Name] = true
			}
		} else {
			// Keep all other documents (dependencies will be resolved by the renderer)
			result = append(result, doc)
		}
	}

	// Verify all requested pages were found
	for name := range requiredPages {
		if !foundPages[name] {
			return nil, fmt.Errorf("layout page %q not found", name)
		}
	}

	return result, nil
}

// SelectedLayoutPage represents a LayoutPage selected for rendering,
// along with any params that should be applied to it.
type SelectedLayoutPage struct {
	Doc    config.Document
	Params map[string]string // Params to apply when rendering this page
}

// expandLayoutPageWithParams expands params into a LayoutPage document.
// Returns a new document with:
// - Params expanded into the Raw content using ${PARAM} substitution
// - For select params, ${PARAM_LABEL} is also available with the label from the option item
// - A unique name suffix based on the param values (e.g., "page#REGION=EU,YEAR=2024")
// If both params is empty and doc has no params defined, returns the original document unchanged.
// The error is about a request value of a served document, see config.ExpandDocument.
func expandLayoutPageWithParams(doc config.Document, params map[string]string) (config.Document, error) {
	// If no explicit params and no defined params, return unchanged
	if len(params) == 0 && len(doc.Params) == 0 {
		return doc, doc.RefusedValues()
	}

	// Expand params into the document content (explicit params > defaults > ENV)
	expandedContent, effectiveParams, err := config.ExpandDocument(doc, params)
	if err != nil {
		return config.Document{}, fmt.Errorf("layout page %q: %w", doc.Name, err)
	}

	// Generate unique name suffix based on effective param values
	keys := make([]string, 0, len(doc.Params))
	pageParams := make(map[string]string, len(doc.Params))
	for _, def := range doc.Params {
		if v, ok := effectiveParams[def.Name]; ok {
			keys = append(keys, def.Name+"="+v)
			pageParams[def.Name] = v
		}
	}
	var nameSuffix string
	if len(keys) > 0 {
		nameSuffix = "#" + strings.Join(keys, ",")
	}

	// A page of a served request is complete now. Without its declarations it
	// is not expanded again, so a request value is never read as a reference.
	declared := doc.Params
	if doc.ForRequest() {
		declared = nil
	}

	// Create new document with expanded content and unique name
	return config.Document{
		File:           doc.File,
		Position:       doc.Position,
		Kind:           doc.Kind,
		Name:           doc.Name + nameSuffix,
		Labels:         doc.Labels,
		Constraints:    doc.Constraints,
		Params:         declared,
		Raw:            []byte(expandedContent),
		MissingEnvVars: nil, // Params should have resolved any missing vars
		PageParams:     pageParams,
		Given:          config.Given{Params: slices.Concat(doc.Given.Params, slices.Collect(maps.Keys(params)))},
	}, nil
}

// selectLayoutPagesByRefs filters and orders LayoutPage documents by LayoutPageRef entries.
// Refs can be glob patterns (no params) or explicit page names with params.
// Returns pages in ref order; within glob patterns, pages are sorted alphabetically by name.
// Non-LayoutPage documents are preserved at the beginning of the result in their original order.
// If refs is empty or contains only "*", the function returns docs unchanged (default behavior).
// LayoutPages with defined params are expanded with default values even without explicit params.
func selectLayoutPagesByRefs(docs []config.Document, refs config.LayoutPagesOrRefs) ([]config.Document, error) {
	// Check if using default pattern (select all)
	if len(refs) == 0 || (len(refs) == 1 && refs[0].Page == "*" && len(refs[0].Params) == 0) {
		// Return all LayoutPages, expanding those with params using defaults
		var expandedDocs []config.Document
		for _, doc := range docs {
			if doc.Kind == "LayoutPage" {
				// Expand with defaults if the page has params defined
				expandedDoc, err := expandLayoutPageWithParams(doc, nil)
				if err != nil {
					return nil, err
				}
				expandedDocs = append(expandedDocs, expandedDoc)
			} else {
				expandedDocs = append(expandedDocs, doc)
			}
		}
		return expandedDocs, nil
	}

	// Separate LayoutPage documents from others
	var layoutPages []config.Document
	var others []config.Document
	for _, doc := range docs {
		if doc.Kind == "LayoutPage" {
			layoutPages = append(layoutPages, doc)
		} else {
			others = append(others, doc)
		}
	}

	// Build name-to-document map for LayoutPages
	pagesByName := make(map[string]config.Document, len(layoutPages))
	for _, doc := range layoutPages {
		pagesByName[doc.Name] = doc
	}

	// Select pages in ref order
	// For globs: track seen to avoid duplicates
	// For explicit refs with params: allow same page multiple times with different params
	seenGlob := make(map[string]bool)
	var selectedDocs []config.Document

	for _, ref := range refs {
		pageName := strings.TrimSpace(ref.Page)
		if pageName == "" {
			continue
		}

		// Check if this is a glob pattern
		if ref.IsGlob() {
			// Validate pattern syntax
			if _, err := path.Match(pageName, ""); err != nil {
				return nil, fmt.Errorf("invalid layoutPages pattern %q: %w", pageName, err)
			}

			// Find all matching pages
			var matches []config.Document
			for name, doc := range pagesByName {
				if seenGlob[name] {
					continue
				}
				matched, _ := path.Match(pageName, name) //nolint:errcheck // an invalid pattern counts as no match
				if matched {
					matches = append(matches, doc)
				}
			}

			// Sort matches alphabetically by name for deterministic order
			sort.Slice(matches, func(i, j int) bool {
				return matches[i].Name < matches[j].Name
			})

			// Add to selected (mark as seen to avoid duplicates from globs)
			// Expand pages with params using their defaults
			for _, doc := range matches {
				expandedDoc, err := expandLayoutPageWithParams(doc, nil)
				if err != nil {
					return nil, err
				}
				selectedDocs = append(selectedDocs, expandedDoc)
				seenGlob[doc.Name] = true
			}
		} else {
			// Explicit page name with optional params
			doc, found := pagesByName[pageName]
			if !found {
				// Page not found - will be caught during rendering
				continue
			}

			// For explicit refs with params, allow duplicates (same page, different params)
			// For explicit refs without params, treat like globs (skip if already seen)
			// Expand pages with params using their defaults or provided params
			if len(ref.Params) == 0 {
				if seenGlob[pageName] {
					continue
				}
				seenGlob[pageName] = true
			}
			// Expand params into document to create unique instance
			expandedDoc, err := expandLayoutPageWithParams(doc, ref.Params)
			if err != nil {
				return nil, err
			}
			selectedDocs = append(selectedDocs, expandedDoc)
		}
	}

	// Combine: non-LayoutPage docs first, then selected LayoutPages
	result := make([]config.Document, 0, len(others)+len(selectedDocs))
	result = append(result, others...)
	result = append(result, selectedDocs...)

	return result, nil
}

// selectLayoutPagesByPatterns filters and orders LayoutPage documents by name patterns.
// Patterns are matched against metadata.name using path.Match (glob syntax).
// Returns pages in pattern order; within each pattern, pages are sorted alphabetically by name.
// Non-LayoutPage documents are preserved at the beginning of the result in their original order.
// If patterns is empty or contains only "*", the function returns docs unchanged (default behavior).
//
// Deprecated: Use selectLayoutPagesByRefs for full LayoutPagesOrRefs support.
func selectLayoutPagesByPatterns(docs []config.Document, patterns []string) ([]config.Document, error) {
	// Convert string patterns to LayoutPagesOrRefs
	refs := make(config.LayoutPagesOrRefs, len(patterns))
	for i, p := range patterns {
		refs[i] = config.LayoutPageRef{Page: p}
	}
	return selectLayoutPagesByRefs(docs, refs)
}

// RenderHTMLFrameAndContext generates a two-phase render output for preview mode.
// It returns a lightweight frame HTML that loads quickly, and context HTML that
// contains the full report content for SSE delivery.
// The workdir parameter is required for dataset execution.
func RenderHTMLFrameAndContext(ctx context.Context, docs []config.Document, opts RenderOptions) (FrameRenderResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	// Expand LayoutPages with defined params using overrides/defaults/env values
	expandedDocs := make([]config.Document, 0, len(docs))
	for _, doc := range docs {
		if doc.Kind == "LayoutPage" && len(doc.Params) > 0 {
			expandedDoc, err := expandLayoutPageWithParams(doc, opts.LayoutPageParams)
			if err != nil {
				return FrameRenderResult{}, err
			}
			expandedDocs = append(expandedDocs, expandedDoc)
		} else {
			expandedDocs = append(expandedDocs, doc)
		}
	}
	docs = expandedDocs
	if opts.UsesOnly {
		return FrameRenderResult{Uses: usedDocuments(ctx, docs, opts)}, nil
	}

	var datasetResults []dataset.Result
	var diags []datasource.Diagnostic

	// Execute datasets if workdir is provided
	if opts.Workdir != "" {
		execOpts := &dataset.ExecuteOptions{
			QueryLogger:              opts.QueryLogger,
			DataValidation:           opts.DataValidation,
			DataValidationSampleSize: opts.DataValidationSampleSize,
			ContinueOnQueryError:     opts.ContinueOnQueryError,
			Session:                  opts.Session,
			NoCache:                  opts.Mode == RenderModeServe,
		}
		var warnings []dataset.Warning
		var err error
		if opts.Mode == RenderModeServe {
			datasetResults, _, err = followUses(ctx, docs, opts, func(docs []config.Document) ([]dataset.Result, error) {
				results, more, err := dataset.Execute(ctx, opts.Workdir, docs, execOpts)
				for _, w := range more {
					if !slices.Contains(warnings, w) { // each run opens the DataSources again
						warnings = append(warnings, w)
					}
				}
				return results, err
			})
		} else {
			datasetResults, warnings, err = dataset.Execute(ctx, opts.Workdir, docs, execOpts)
		}
		if err != nil {
			return FrameRenderResult{}, fmt.Errorf("pipeline: execute datasets: %w", err)
		}
		for _, w := range warnings {
			diags = append(diags, datasource.Diagnostic{
				Datasource: w.DataSet,
				Stage:      "dataset",
				Err:        fmt.Errorf("%s", w.Message),
			})
		}

		// Dispatch post-dataset hook if set.
		if opts.PostDatasetHook != nil {
			payloads := make([]DatasetPayload, len(datasetResults))
			for i, r := range datasetResults {
				payloads[i] = DatasetPayload{Name: r.Name, JSONRows: r.Data}
			}
			if hookErr := opts.PostDatasetHook(ctx, payloads); hookErr != nil {
				logx.FromContext(ctx).Warnf("post-dataset hook error: %v", hookErr)
			}
		}
	}

	result, renderDiags, err := render.GenerateFrameAndContext(ctx, docs, datasetResults, opts.Language, opts.Orientation, opts.Format, opts.Mode, diags, opts.ConstraintContext, opts.EngineVersion, opts.AllDocs, opts.PluginOptions, opts.SelectedStyle, opts.I18nNamespace)
	if err != nil {
		return FrameRenderResult{Diagnostics: append(diags, renderDiags...)}, err
	}
	return FrameRenderResult{
		FrameHTML:   result.FrameHTML,
		ContextHTML: result.ContextHTML,
		LocalAssets: result.LocalAssets,
		Diagnostics: renderDiags,
		EmittedData: result.EmittedData,
		DataErr:     result.DataErr,
	}, nil
}

// followUses calls run with the DataSets that the pages of docs use, and with
// what they can read. The rows of a DataSet can bind another one, through a
// _spec_ column or a panel, so it looks again until there is nothing new.
func followUses(ctx context.Context, docs []config.Document, opts RenderOptions, run func(docs []config.Document) ([]dataset.Result, error)) (results []dataset.Result, uses render.Uses, err error) {
	done := map[string]bool{}
	all := opts.PluginOptions != nil && opts.PluginOptions.ReadsDatasets
	for {
		uses = render.FindUses(ctx, docs, results, opts.Format, opts.ConstraintContext, opts.AllDocs)
		next := map[string]bool{}
		for _, doc := range docs {
			if doc.Kind == "DataSet" && !done[doc.Name] && (all || uses.AnyData || uses.BindsDataSet(doc.Name)) {
				next[doc.Name] = true
			}
		}
		if len(next) == 0 {
			return results, uses, nil
		}
		maps.Copy(done, next)
		more, err := run(dataset.RunDocs(docs, func(name string) bool { return next[name] }))
		if err != nil {
			return nil, uses, err
		}
		results = append(results, more...)
	}
}

// usedDocuments returns the documents that the pages of docs use, as far as the
// manifests say it: no DataSet runs, and what only the rows or a plugin can tell
// is not in the result.
func usedDocuments(ctx context.Context, docs []config.Document, opts RenderOptions) []config.Document {
	_, uses, _ := followUses(ctx, docs, opts, func(docs []config.Document) (results []dataset.Result, _ error) { //nolint:errcheck // it has no error
		for _, doc := range docs {
			if doc.Kind == "DataSet" {
				results = append(results, dataset.Result{Name: doc.Name, Defaults: dataset.ConstantDefaults(doc)})
			}
		}
		return results, nil
	})
	used := uses.Docs
	var sets []config.Document
	for _, doc := range docs {
		if doc.Kind == "DataSet" && (uses.BindsDataSet(doc.Name) || slices.Contains(opts.OptionSets, doc.Name)) {
			sets = append(sets, doc)
		}
	}
	for _, doc := range docs {
		reads := func(set config.Document) bool { return dataset.ReadsSource(set, doc.Name) }
		if doc.Kind == "DataSource" && (uses.Data["$"+doc.Name] || slices.ContainsFunc(sets, reads)) {
			used = append(used, doc)
		}
	}
	return append(used, sets...)
}

// FrameRenderOptions configures frame rendering for preview mode.
type FrameRenderOptions struct {
	// QueryLogger is called for each SQL query executed. May be nil.
	QueryLogger func(string)
	// EngineVersion specifies the template engine version to use.
	EngineVersion string
	// DataValidation controls how data validation errors are handled.
	DataValidation dataset.DataValidationMode
	// DataValidationSampleSize limits how many rows are validated.
	DataValidationSampleSize int
	// ContinueOnQueryError downgrades dataset query failures to warnings
	// instead of failing the render. See dataset.ExecuteOptions.
	ContinueOnQueryError bool
	// Session is an optional pre-existing DuckDB session to reuse across renders.
	Session *duckdb.Session
	// PluginOptions carries plugin integration state. May be nil.
	PluginOptions *render.PluginOptions
	// PostRenderHTMLHook is called after HTML generation. May be nil.
	PostRenderHTMLHook func(ctx context.Context, html []byte) ([]byte, error)
	// PostDatasetHook is called after dataset execution. May be nil.
	PostDatasetHook func(ctx context.Context, datasets []DatasetPayload) error
	// UsesOnly renders nothing. The result has the documents that the pages use.
	UsesOnly bool
	// OptionSets are DataSets that the route uses for a select. They count as
	// used with UsesOnly.
	OptionSets []string
}

// RenderArtefactFrameAndContextWithOptions generates a two-phase render for a specific artifact in preview mode with options.
// It returns a lightweight frame HTML and context HTML for SSE delivery.
// The workdir parameter is required for dataset execution.
func RenderArtefactFrameAndContextWithOptions(ctx context.Context, workdir string, docs []config.Document, artifact config.Artifact, opts FrameRenderOptions) (FrameRenderResult, error) {
	return RenderArtefactFrameAndContextWithModeAndOptions(ctx, workdir, docs, artifact, spec.ModePreview, opts)
}

// RenderArtefactFrameAndContextWithModeAndOptions generates a two-phase render for a specific artifact with a specified mode and options.
// It returns a lightweight frame HTML and context HTML for SSE delivery.
// The workdir parameter is required for dataset execution.
// The mode parameter controls constraint evaluation (preview, serve, or build).
func RenderArtefactFrameAndContextWithModeAndOptions(ctx context.Context, workdir string, docs []config.Document, artifact config.Artifact, mode spec.Mode, opts FrameRenderOptions) (FrameRenderResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	// Build constraint context from artifact
	constraintCtx, err := buildConstraintContext(artifact, mode)
	if err != nil {
		return FrameRenderResult{}, err
	}

	// Filter documents by constraints for this artifact
	filtered, err := filterArtefactDocsByConstraints(docs, constraintCtx, artifact.Spec.LayoutPages)
	if err != nil {
		return FrameRenderResult{}, err
	}

	// Validate name uniqueness after filtering, before LayoutPages are selected by name
	if err := config.ValidateArtefactNames(artifact.Document.Name, filtered, nil); err != nil {
		return FrameRenderResult{}, err
	}

	// Select LayoutPages by refs
	filtered, err = selectLayoutPagesByRefs(filtered, artifact.Spec.LayoutPages)
	if err != nil {
		return FrameRenderResult{}, fmt.Errorf("artefact %s: %w", artifact.Document.Name, err)
	}

	// Map spec.Mode to RenderMode
	var renderMode RenderMode
	switch mode {
	case spec.ModeBuild:
		renderMode = RenderModeBuild
	case spec.ModeServe:
		renderMode = RenderModeServe
	default:
		renderMode = RenderModePreview
	}

	return RenderHTMLFrameAndContext(ctx, filtered, RenderOptions{
		Workdir:                  workdir,
		Language:                 artifact.Spec.Language,
		Orientation:              artifact.Spec.Orientation,
		Format:                   artifact.Spec.Format,
		Mode:                     renderMode,
		EngineVersion:            opts.EngineVersion,
		QueryLogger:              opts.QueryLogger,
		ConstraintContext:        constraintCtx,
		AllDocs:                  docs,
		DataValidation:           opts.DataValidation,
		DataValidationSampleSize: opts.DataValidationSampleSize,
		ContinueOnQueryError:     opts.ContinueOnQueryError,
		Session:                  opts.Session,
		PluginOptions:            opts.PluginOptions,
		PostRenderHTMLHook:       opts.PostRenderHTMLHook,
		PostDatasetHook:          opts.PostDatasetHook,
		SelectedStyle:            artifact.Spec.SelectedStyle,
		I18nNamespace:            artifact.Spec.I18nNamespace,
		UsesOnly:                 opts.UsesOnly,
		OptionSets:               opts.OptionSets,
	})
}

// RenderPagesFrameAndContext renders the LayoutPages that refs select for bino
// serve, on a route without a ReportArtefact. The constraints are checked
// against live, its LiveReportArtefact.
func RenderPagesFrameAndContext(ctx context.Context, workdir string, docs []config.Document, live config.Document, language string, refs config.LayoutPagesOrRefs, opts FrameRenderOptions) (FrameRenderResult, error) {
	constraintCtx, err := config.ServeConstraintContext(live)
	if err != nil {
		return FrameRenderResult{}, err
	}
	filtered, err := filterDocsByConstraintsWithContext(docs, constraintCtx)
	if err != nil {
		return FrameRenderResult{}, err
	}

	// A name without a decision is only an error where a page uses it. The
	// renderer checks that, but not for the pages and the secrets.
	undecided := dataset.UndecidedNames(filtered, constraintCtx)
	var decided []config.Document
	for _, doc := range filtered {
		err := undecided[doc.Kind+":"+doc.Name]
		if err != nil && doc.Kind == "LayoutPage" && layoutPageListed(refs, doc.Name) {
			return FrameRenderResult{}, err
		}
		if err == nil {
			decided = append(decided, doc)
		}
	}
	if err := config.ValidateArtefactNames(live.Name, decided, nil); err != nil {
		return FrameRenderResult{}, err
	}

	if !opts.UsesOnly { // that run reads no source
		filtered = dataset.WithoutUndecidedSecrets(ctx, filtered, undecided)
	}
	filtered, err = selectLayoutPagesByRefs(filtered, refs)
	if err != nil {
		return FrameRenderResult{}, err
	}
	return RenderHTMLFrameAndContext(ctx, filtered, RenderOptions{
		Workdir:                  workdir,
		Language:                 language,
		Mode:                     RenderModeServe,
		EngineVersion:            opts.EngineVersion,
		QueryLogger:              opts.QueryLogger,
		ConstraintContext:        constraintCtx,
		AllDocs:                  docs,
		DataValidation:           opts.DataValidation,
		DataValidationSampleSize: opts.DataValidationSampleSize,
		ContinueOnQueryError:     opts.ContinueOnQueryError,
		Session:                  opts.Session,
		PluginOptions:            opts.PluginOptions,
		PostRenderHTMLHook:       opts.PostRenderHTMLHook,
		PostDatasetHook:          opts.PostDatasetHook,
		UsesOnly:                 opts.UsesOnly,
		OptionSets:               opts.OptionSets,
	})
}

// buildConstraintContext creates a constraint context from an artifact and mode.
func buildConstraintContext(artifact config.Artifact, mode spec.Mode) (*spec.ConstraintContext, error) {
	specMap, err := spec.ToMap(artifact.Document.Raw)
	if err != nil {
		return nil, fmt.Errorf("artefact %s: parse spec for constraints: %w", artifact.Document.Name, err)
	}

	return &spec.ConstraintContext{
		Labels:       artifact.Labels,
		Spec:         specMap,
		Mode:         mode,
		ArtefactKind: "report",
	}, nil
}

// filterDocsByConstraints filters documents based on the artefact's labels, spec, and the mode.
func filterDocsByConstraints(docs []config.Document, artifact config.Artifact, mode spec.Mode) ([]config.Document, error) {
	constraintCtx, err := buildConstraintContext(artifact, mode)
	if err != nil {
		return nil, err
	}
	return filterDocsByConstraintsWithContext(docs, constraintCtx)
}

// filterDocsByConstraintsWithContext filters documents using a pre-built constraint context.
func filterDocsByConstraintsWithContext(docs []config.Document, constraintCtx *spec.ConstraintContext) ([]config.Document, error) {
	if constraintCtx == nil {
		return docs, nil
	}

	// Filter documents by constraints
	result := make([]config.Document, 0, len(docs))
	for _, doc := range docs {
		// Artefact kinds are never filtered by constraints
		if doc.Kind == "ReportArtefact" {
			result = append(result, doc)
			continue
		}

		// No constraints means always included
		if len(doc.Constraints) == 0 {
			result = append(result, doc)
			continue
		}

		// Evaluate constraints
		match, err := spec.EvaluateParsedConstraintsWithContext(doc.Constraints, constraintCtx, doc.Kind, doc.Name)
		if err != nil {
			return nil, err
		}

		if match {
			result = append(result, doc)
		}
	}

	return result, nil
}

// filterArtefactDocsByConstraints filters documents for a ReportArtefact like
// filterDocsByConstraintsWithContext. A LayoutPage that no layoutPages ref selects
// is dropped when its constraints cannot be evaluated for this artefact (for
// example a label the artefact does not have), instead of failing the render.
func filterArtefactDocsByConstraints(docs []config.Document, constraintCtx *spec.ConstraintContext, refs config.LayoutPagesOrRefs) ([]config.Document, error) {
	kept := make([]config.Document, 0, len(docs))
	for _, doc := range docs {
		if doc.Kind == "LayoutPage" && len(doc.Constraints) > 0 && !layoutPageListed(refs, doc.Name) {
			if _, err := spec.EvaluateParsedConstraints(doc.Constraints, constraintCtx); err != nil {
				continue
			}
		}
		kept = append(kept, doc)
	}
	return filterDocsByConstraintsWithContext(kept, constraintCtx)
}

// layoutPageListed reports whether any layoutPages ref selects the page name.
// Empty refs or a lone "*" select every page, as in selectLayoutPagesByRefs.
func layoutPageListed(refs config.LayoutPagesOrRefs, name string) bool {
	if len(refs) == 0 || (len(refs) == 1 && refs[0].Page == "*" && len(refs[0].Params) == 0) {
		return true
	}
	for _, ref := range refs {
		pageName := strings.TrimSpace(ref.Page)
		if ref.IsGlob() {
			if matched, _ := path.Match(pageName, name); matched { //nolint:errcheck // an invalid pattern counts as no match
				return true
			}
		} else if pageName == name {
			return true
		}
	}
	return false
}

// LogDiagnostics logs datasource diagnostics as errors.
func LogDiagnostics(logger logx.Logger, diags []datasource.Diagnostic) {
	logNewDiagnostics(logger, nil, diags)
}

// logNewDiagnostics logs diags without repeats and without those in logged.
// Running the DataSets and collecting the DataSources both read every source.
func logNewDiagnostics(logger logx.Logger, logged, diags []datasource.Diagnostic) {
	if logger == nil {
		return
	}
	seen := map[string]bool{}
	key := func(d datasource.Diagnostic) string {
		return d.Datasource + "\n" + strings.TrimPrefix(d.Err.Error(), "datasource: ")
	}
	for _, d := range logged {
		seen[key(d)] = true
	}
	for _, d := range diags {
		if !seen[key(d)] {
			logger.Errorf("%s", d.Error())
			seen[key(d)] = true
		}
	}
}

// IsInvalidRootError delegates to render.IsInvalidRootError for error classification.
func IsInvalidRootError(err error) bool {
	return render.IsInvalidRootError(err)
}

// RenderMode describes the caller context for rendering.
type RenderMode = render.Mode

const (
	// RenderModeBuild indicates a build (PDF generation) context.
	RenderModeBuild RenderMode = render.ModeBuild
	// RenderModePreview indicates a live preview (HTTP server) context.
	RenderModePreview RenderMode = render.ModePreview
	// RenderModeServe indicates a production serve (bino serve) context.
	RenderModeServe RenderMode = render.ModeServe
)

// InvalidLayoutPolicy describes how callers should react to an invalid layout error.
type InvalidLayoutPolicy = render.InvalidLayoutPolicy

// ClassifyInvalidLayout inspects err and returns policy info for handling invalid layouts.
func ClassifyInvalidLayout(err error, mode RenderMode) InvalidLayoutPolicy {
	return render.ClassifyInvalidLayout(err, mode)
}

// DocumentArtefactResult captures the outcome of rendering a document artifact.
type DocumentArtefactResult struct {
	HTML        []byte
	LocalAssets []render.LocalAsset
	// HeadingIDs contains heading anchor IDs extracted from the TOC tree.
	// Populated when TableOfContents is enabled in the spec.
	HeadingIDs []string
	// EmittedData carries the dataset/datasource bodies that must be
	// registered on httpserver.Server when the renderer ran in url mode.
	// Nil in inline mode.
	EmittedData []render.EmittedData
}

// DocumentArtefactRenderOptions configures document artifact rendering.
type DocumentArtefactRenderOptions struct {
	// EngineVersion is the template engine version to use (e.g., "v1.2.3").
	// If empty, a default version is used.
	EngineVersion string
	// TOCPageNumbers maps heading IDs to page numbers (from two-pass rendering).
	// If provided and TableOfContents is enabled, page numbers are included in the TOC.
	TOCPageNumbers map[string]int
	// ExcludeTOC suppresses TOC rendering even if the spec enables it.
	// Used to render content-only HTML for the split-PDF pipeline.
	ExcludeTOC bool
	// TOCOnly renders only the TOC section without content body.
	// Used to render the TOC as a separate PDF with Roman numeral page numbers.
	TOCOnly bool
	// Session is an optional pre-existing DuckDB session to reuse.
	Session *duckdb.Session
	// ContinueOnQueryError downgrades dataset query failures to warnings
	// instead of failing the render. See dataset.ExecuteOptions.
	ContinueOnQueryError bool
	// PluginOptions carries plugin integration state. May be nil.
	PluginOptions *render.PluginOptions
	// RenderMode is sent to plugin renderers: "build" or "preview". Empty
	// means "build". Not taken from PluginOptions: the preview PDF export
	// reuses preview's PluginOptions but renders as "build".
	RenderMode string
	// KindProvider supplies plugin kinds for the data-scoping graph. May be nil.
	KindProvider config.KindProvider
	// PostRenderHTMLHook is called after HTML generation. May be nil.
	PostRenderHTMLHook func(ctx context.Context, html []byte) ([]byte, error)
	// PostDatasetHook is called after dataset execution. May be nil.
	PostDatasetHook func(ctx context.Context, datasets []DatasetPayload) error
	// DataChecks are the checks of the data that drawn components bind.
	DataChecks DataChecks
}

// RenderDocumentArtefactHTML generates HTML from markdown files for a DocumentArtefact.
// It reads the specified source markdown files, converts them to HTML using goldmark,
// and wraps them in a full bino HTML document with template engine, bn-context, datasources, etc.
// docs is the bundle's full manifest set; only the datasets reachable from the
// artefact in the dependency graph are executed, and only reachable
// datasources are embedded.
func RenderDocumentArtefactHTML(ctx context.Context, workdir string, docs []config.Document, artifact config.DocumentArtefact, opts DocumentArtefactRenderOptions) (DocumentArtefactResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	logger := logx.FromContext(ctx).Channel("document")
	s := artifact.Spec

	scope, scoped := documentDataScope(ctx, logger, docs, artifact.Document.Name, opts.KindProvider)

	// Execute datasets scoped to the artefact's closure. All DataSource docs
	// stay in for execution: a dataset query may reference a source it never
	// declared in spec.dependencies, and dropping the doc would unregister
	// the view the query reads from.
	execDocs := docs
	if scoped {
		execDocs = filterDataDocs(docs, scope.dataSets, nil)
	}
	execOpts := &dataset.ExecuteOptions{
		Session:              opts.Session,
		ContinueOnQueryError: opts.ContinueOnQueryError,
	}
	datasetResults, warnings, err := dataset.Execute(ctx, workdir, execDocs, execOpts)
	// The TOC pass repeats the content pass, so it would log every line twice.
	// A canceled run reports the interrupted query as failed; that is not a finding.
	var datasetDiags []datasource.Diagnostic
	if !opts.TOCOnly && ctx.Err() == nil {
		for _, w := range warnings {
			datasetDiags = append(datasetDiags, datasource.Diagnostic{
				Datasource: w.DataSet,
				Stage:      "dataset",
				Err:        fmt.Errorf("%s", w.Message),
			})
		}
		LogDiagnostics(logger, datasetDiags)
	}
	if err != nil {
		return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: execute datasets: %w", artifact.Document.Name, err)
	}

	// Dispatch post-dataset hook if set.
	if opts.PostDatasetHook != nil {
		payloads := make([]DatasetPayload, len(datasetResults))
		for i, r := range datasetResults {
			payloads[i] = DatasetPayload{Name: r.Name, JSONRows: r.Data}
		}
		if hookErr := opts.PostDatasetHook(ctx, payloads); hookErr != nil {
			logx.FromContext(ctx).Warnf("post-dataset hook error: %v", hookErr)
		}
	}

	var collectOpts *datasource.CollectOptions
	if opts.PluginOptions != nil {
		collectOpts = opts.PluginOptions.CollectOptions
	}
	// Collecting only feeds the embedded <bn-datasource> payloads, so unlike
	// execution it can scope datasources too.
	collectDocs := docs
	if scoped {
		collectDocs = filterDataDocs(docs, scope.dataSets, scope.dataSources)
	}
	datasourceResults, diags, err := datasource.Collect(ctx, collectDocs, collectOpts)
	if !opts.TOCOnly {
		logNewDiagnostics(logger, datasetDiags, diags)
	}
	if err != nil {
		return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: collect datasources: %w", artifact.Document.Name, err)
	}

	// Get the manifest file's directory to resolve relative paths
	manifestDir := filepath.Dir(artifact.Document.File)
	if manifestDir == "" {
		manifestDir = workdir
	}

	logger.Debugf("Rendering DocumentArtefact %s with %d source pattern(s)", artifact.Document.Name, len(s.Sources))

	// Resolve source files (expand globs, filter .md files, sort)
	files, err := mdscan.ResolveSourceFiles(manifestDir, s.Sources)
	if err != nil {
		return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artifact.Document.Name, err)
	}

	logger.Debugf("Resolved %d markdown file(s) from sources", len(files))

	// Load custom stylesheet if specified
	var customCSS string
	if s.Stylesheet != "" {
		var err error
		customCSS, err = markdown.LoadStylesheet(manifestDir, s.Stylesheet)
		if err != nil {
			return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artifact.Document.Name, err)
		}
	}

	// Get template engine version (use provided or default)
	engineVersion := opts.EngineVersion
	if engineVersion == "" {
		engineVersion = "latest"
	}

	// Resolve asset URLs for asset: image references in markdown
	assetURLs, assetLocals, err := render.ResolveAssetURLs(docs)
	if err != nil {
		return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artifact.Document.Name, err)
	}

	scalingGroups, err := render.ScalingGroupElements(docs)
	if err != nil {
		return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artifact.Document.Name, err)
	}

	// Create render context with documents, datasets, and datasources
	renderCtx := markdown.NewRenderContext(docs, datasetResults, datasourceResults, engineVersion)
	renderCtx.AssetURLs = assetURLs
	renderCtx.ScalingGroups = scalingGroups
	renderCtx.Ctx = ctx
	renderCtx.RenderMode = opts.RenderMode
	if opts.PluginOptions != nil {
		renderCtx.DataMode = opts.PluginOptions.DataMode
		renderCtx.DataBaseURL = opts.PluginOptions.DataBaseURL
		renderCtx.PluginRenderer = opts.PluginOptions.ComponentRenderer
		renderCtx.PluginHead = opts.PluginOptions.ExtraHeadMarkup
	}

	codeHighlight, err := markdown.ResolveCodeHighlight(s.CodeHighlight)
	if err != nil {
		return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: spec.codeHighlight.theme: %w", artifact.Document.Name, err)
	}

	// The preview shows cover pages around the content; the PDF build prints
	// them as separate PDFs (see Builder.RenderCoverPDFs).
	var frontCoverHTML, backCoverHTML string
	if opts.RenderMode == "preview" && s.HasCover() {
		front, back, err := cover.Resolve(docs, s)
		if err != nil {
			return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artifact.Document.Name, err)
		}
		frontCoverHTML = cover.PreviewHTML(front, s.Format, s.Orientation, "bn-cover-front")
		backCoverHTML = cover.PreviewHTML(back, s.Format, s.Orientation, "bn-cover-back")
		for _, page := range append(front, back...) {
			assetLocals = append(assetLocals, page.LocalAssets...)
		}
	}

	// Render markdown files to HTML content with full context
	mathEnabled := s.MathEnabled()
	mdResult, err := markdown.RenderFilesWithContext(ctx, files, markdown.FullRenderOptions{
		RenderOptions: markdown.RenderOptions{
			BaseDir:               manifestDir,
			Stylesheet:            s.Stylesheet,
			TableOfContents:       s.TableOfContents,
			PageBreakBetweenFiles: s.PageBreakBetweenSources,
			Math:                  mathEnabled,
		},
		RenderContext:  renderCtx,
		Locale:         s.Locale,
		TOCPageNumbers: opts.TOCPageNumbers,
		Math:           mathEnabled,
		CodeHighlight:  codeHighlight,
		ExcludeTOC:     opts.ExcludeTOC,
		TOCOnly:        opts.TOCOnly,
		TOCNumbering:   s.TOCNumberingEnabled(),
		ProjectRoot:    workdir,
	})
	if err != nil {
		return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artifact.Document.Name, err)
	}

	if opts.RenderMode != "preview" && !opts.TOCOnly {
		drawn := drawnData{docs: docs, allDocs: docs, drawn: renderCtx.Drawn, results: datasetResults, sources: datasourceResults, diags: diags}
		if err := opts.DataChecks.checkDocument(ctx, workdir, drawn, artifact.Document, opts.ContinueOnQueryError); err != nil {
			return DocumentArtefactResult{}, fmt.Errorf("document artefact %s: %w", artifact.Document.Name, err)
		}
	}

	// Wrap in full bino HTML document with template engine, bn-context, etc.
	html, emitted := markdown.WrapDocumentWithContext(mdResult.HTML, markdown.FullDocumentOptions{
		DocumentOptions: markdown.DocumentOptions{
			Title:       s.Title,
			Author:      s.Author,
			Subject:     s.Subject,
			Keywords:    s.Keywords,
			Format:      s.Format,
			Orientation: s.Orientation,
			Stylesheet:  customCSS,
		},
		Locale:         s.Locale,
		RenderContext:  renderCtx,
		Math:           mathEnabled,
		CodeHighlight:  codeHighlight,
		FrontCoverHTML: frontCoverHTML,
		BackCoverHTML:  backCoverHTML,
	})

	// Dispatch post-render-html hook.
	if opts.PostRenderHTMLHook != nil {
		modifiedHTML, hookErr := opts.PostRenderHTMLHook(ctx, html)
		if hookErr != nil {
			logx.FromContext(ctx).Warnf("post-render-html hook error: %v", hookErr)
		} else {
			html = modifiedHTML
		}
	}

	return DocumentArtefactResult{HTML: html, LocalAssets: assetLocals, HeadingIDs: mdResult.HeadingIDs, EmittedData: emitted}, nil
}

// docDataScope holds the DataSet/DataSource names reachable from one
// DocumentArtefact's graph node.
type docDataScope struct {
	dataSets    map[string]struct{}
	dataSources map[string]struct{}
}

// documentDataScope computes the data closure of the named DocumentArtefact:
// the datasets and datasources reachable through its markdown :ref component
// embeds. ok=false means the scope could not be computed (graph build failed
// or the artefact has no node) and the caller must fall back to the full
// document set - rendering must never fail because scoping failed.
func documentDataScope(ctx context.Context, logger logx.Logger, docs []config.Document, name string, kindProvider config.KindProvider) (docDataScope, bool) {
	g, err := reportgraph.Build(ctx, docs, kindProvider)
	if err != nil {
		logger.Warnf("document artefact %s: data scoping skipped (graph: %v)", name, err)
		return docDataScope{}, false
	}
	root, ok := g.DocumentArtefactByName(name)
	if !ok {
		logger.Warnf("document artefact %s: data scoping skipped (no graph node)", name)
		return docDataScope{}, false
	}
	scope := docDataScope{
		dataSets:    make(map[string]struct{}),
		dataSources: make(map[string]struct{}),
	}
	for _, node := range g.CollectReachable(withTotals(g, docs, root)) {
		switch node.Kind {
		case reportgraph.NodeDataSet:
			scope.dataSets[node.Name] = struct{}{}
		case reportgraph.NodeDataSource:
			scope.dataSources[node.Name] = struct{}{}
		default:
			// Markdown files, components, layouts: structural nodes on the way down -
			// only the data leaves matter for scoping.
		}
	}
	return scope, true
}

// withTotals returns root and the data that the charts below it read for their
// totals. The graph has no edges for those.
func withTotals(g *reportgraph.Graph, docs []config.Document, root *reportgraph.Node) []*reportgraph.Node {
	roots := []*reportgraph.Node{root}
	below := g.CollectReachable(roots)
	all := lint.DocumentsFromConfig(docs)
	drawn := slices.DeleteFunc(slices.Clone(all), func(doc lint.Document) bool {
		node := g.NodeByManifest(doc.Kind, doc.Name)
		return node == nil || node.Kind != reportgraph.NodeComponent || below[node.ID] == nil
	})
	for name := range lint.DatasetNames(all, drawn) {
		for _, kind := range []string{"DataSet", "DataSource"} {
			if data := g.NodeByManifest(kind, strings.TrimPrefix(name, "$")); data != nil {
				roots = append(roots, data)
			}
		}
	}
	return roots
}

// filterDataDocs drops DataSet documents not in sets and - when sources is
// non-nil - DataSource documents not in sources. Every other kind passes
// through unchanged.
func filterDataDocs(docs []config.Document, sets, sources map[string]struct{}) []config.Document {
	filtered := make([]config.Document, 0, len(docs))
	for _, doc := range docs {
		switch doc.Kind {
		case "DataSet":
			if _, ok := sets[doc.Name]; !ok {
				continue
			}
		case "DataSource":
			if sources != nil {
				if _, ok := sources[doc.Name]; !ok {
					continue
				}
			}
		}
		filtered = append(filtered, doc)
	}
	return filtered
}

// LogDocumentArtefactWarnings logs any warnings collected during document artifact validation.
func LogDocumentArtefactWarnings(logger logx.Logger, artifacts []config.DocumentArtefact) {
	if logger == nil {
		return
	}
	for _, art := range artifacts {
		for _, warn := range art.Warnings {
			logger.Warnf("%s", warn)
		}
	}
}

// EnsureDocumentSigningProfiles verifies that all document artifacts referencing a signing profile
// have that profile available in the provided map.
func EnsureDocumentSigningProfiles(artifacts []config.DocumentArtefact, profiles map[string]config.SigningProfile) error {
	for _, art := range artifacts {
		ref := strings.TrimSpace(art.Spec.SigningProfile)
		if ref == "" {
			continue
		}
		if _, ok := profiles[ref]; !ok {
			return fmt.Errorf("document artefact %s references unknown SigningProfile %q", art.Document.Name, ref)
		}
	}
	return nil
}

// PresentationArtefactRenderOptions configures presentation artifact HTML rendering.
type PresentationArtefactRenderOptions struct {
	EngineVersion            string
	QueryLogger              func(string)
	QueryExecLogger          duckdb.QueryExecLogger
	DataValidation           dataset.DataValidationMode
	DataValidationSampleSize int
	ContinueOnQueryError     bool
	PluginOptions            *render.PluginOptions
	PostDatasetHook          func(ctx context.Context, datasets []DatasetPayload) error
	// Session is an optional pre-existing DuckDB session to reuse (e.g., from preview).
	Session *duckdb.Session
}

// PresentationArtefactResult captures the rendered presentation HTML.
type PresentationArtefactResult struct {
	HTML        []byte
	LocalAssets []render.LocalAsset
	// EmittedData carries dataset/datasource bodies that must be registered on
	// httpserver.Server when the renderer ran in url mode. Nil in inline mode.
	EmittedData []render.EmittedData
}

// RenderPresentationArtefactHTML generates Reveal.js HTML for a ReportArtefact (build mode, standalone).
func RenderPresentationArtefactHTML(ctx context.Context, workdir string, docs []config.Document, artifact config.Artifact, opts PresentationArtefactRenderOptions) (PresentationArtefactResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	return renderPresentationArtefactHTML(ctx, workdir, docs, artifact, opts, spec.ModeBuild, true)
}

// RenderPresentationArtefactHTMLForPreview generates Reveal.js HTML for preview mode (server-relative CDN paths).
func RenderPresentationArtefactHTMLForPreview(ctx context.Context, workdir string, docs []config.Document, artifact config.Artifact, opts PresentationArtefactRenderOptions) (PresentationArtefactResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	return renderPresentationArtefactHTML(ctx, workdir, docs, artifact, opts, spec.ModePreview, false)
}

// PresentationFrameRenderResult captures a two-phase render for presentation preview.
type PresentationFrameRenderResult struct {
	FrameHTML   []byte
	ContextHTML []byte
	LocalAssets []render.LocalAsset
	// EmittedData carries dataset/datasource bodies that must be registered on
	// httpserver.Server when the renderer ran in url mode. Nil in inline mode.
	EmittedData []render.EmittedData
}

// RenderPresentationFrameAndContext generates a two-phase render for preview mode with SSE support.
func RenderPresentationFrameAndContext(ctx context.Context, workdir string, docs []config.Document, artifact config.Artifact, opts PresentationArtefactRenderOptions) (PresentationFrameRenderResult, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	constraintCtx, err := buildPresentationConstraintContext(artifact, spec.ModePreview)
	if err != nil {
		return PresentationFrameRenderResult{}, err
	}

	filtered, err := filterArtefactDocsByConstraints(docs, constraintCtx, artifact.Spec.LayoutPages)
	if err != nil {
		return PresentationFrameRenderResult{}, err
	}

	if err := config.ValidateArtefactNames(artifact.Document.Name, filtered, nil); err != nil {
		return PresentationFrameRenderResult{}, err
	}

	// Select LayoutPages by refs
	filtered, err = selectLayoutPagesByRefs(filtered, artifact.Spec.LayoutPages)
	if err != nil {
		return PresentationFrameRenderResult{}, fmt.Errorf("presentation for artefact %s: %w", artifact.Document.Name, err)
	}

	execOpts := &dataset.ExecuteOptions{
		QueryLogger:              opts.QueryLogger,
		DataValidation:           opts.DataValidation,
		DataValidationSampleSize: opts.DataValidationSampleSize,
		ContinueOnQueryError:     opts.ContinueOnQueryError,
		Session:                  opts.Session,
	}
	datasetResults, _, err := dataset.Execute(ctx, workdir, filtered, execOpts)
	if err != nil {
		return PresentationFrameRenderResult{}, fmt.Errorf("presentation for artefact %s: execute datasets: %w", artifact.Document.Name, err)
	}

	if opts.PostDatasetHook != nil {
		payloads := make([]DatasetPayload, len(datasetResults))
		for i, r := range datasetResults {
			payloads[i] = DatasetPayload{Name: r.Name, JSONRows: r.Data}
		}
		if hookErr := opts.PostDatasetHook(ctx, payloads); hookErr != nil {
			logx.FromContext(ctx).Warnf("post-dataset hook error: %v", hookErr)
		}
	}

	presCfg := config.ExtractPresentationConfig(artifact.Labels, artifact.Spec.Format)
	result, _, err := render.GeneratePresentationFrameAndContext(ctx, filtered, datasetResults, artifact, presCfg, nil, constraintCtx, opts.EngineVersion, docs, opts.PluginOptions)
	if err != nil {
		return PresentationFrameRenderResult{}, fmt.Errorf("presentation for artefact %s: render: %w", artifact.Document.Name, err)
	}

	return PresentationFrameRenderResult{
		FrameHTML:   result.FrameHTML,
		ContextHTML: result.ContextHTML,
		LocalAssets: result.LocalAssets,
		EmittedData: result.EmittedData,
	}, nil
}

func renderPresentationArtefactHTML(ctx context.Context, workdir string, docs []config.Document, artifact config.Artifact, opts PresentationArtefactRenderOptions, mode spec.Mode, standalone bool) (PresentationArtefactResult, error) {
	// Build constraint context
	constraintCtx, err := buildPresentationConstraintContext(artifact, mode)
	if err != nil {
		return PresentationArtefactResult{}, err
	}

	// Filter documents by constraints
	filtered, err := filterArtefactDocsByConstraints(docs, constraintCtx, artifact.Spec.LayoutPages)
	if err != nil {
		return PresentationArtefactResult{}, err
	}

	// Validate name uniqueness after filtering, before LayoutPages are selected by name
	if err := config.ValidateArtefactNames(artifact.Document.Name, filtered, nil); err != nil {
		return PresentationArtefactResult{}, err
	}

	// Select LayoutPages by refs
	filtered, err = selectLayoutPagesByRefs(filtered, artifact.Spec.LayoutPages)
	if err != nil {
		return PresentationArtefactResult{}, fmt.Errorf("presentation for artefact %s: %w", artifact.Document.Name, err)
	}

	// Execute datasets
	execOpts := &dataset.ExecuteOptions{
		QueryLogger:              opts.QueryLogger,
		DataValidation:           opts.DataValidation,
		DataValidationSampleSize: opts.DataValidationSampleSize,
		ContinueOnQueryError:     opts.ContinueOnQueryError,
		Session:                  opts.Session,
	}
	if opts.QueryExecLogger != nil {
		execOpts.QueryExecLogger = opts.QueryExecLogger
	}
	datasetResults, _, err := dataset.Execute(ctx, workdir, filtered, execOpts)
	if err != nil {
		return PresentationArtefactResult{}, fmt.Errorf("presentation for artefact %s: execute datasets: %w", artifact.Document.Name, err)
	}

	// Dispatch post-dataset hook
	if opts.PostDatasetHook != nil {
		payloads := make([]DatasetPayload, len(datasetResults))
		for i, r := range datasetResults {
			payloads[i] = DatasetPayload{Name: r.Name, JSONRows: r.Data}
		}
		if hookErr := opts.PostDatasetHook(ctx, payloads); hookErr != nil {
			logx.FromContext(ctx).Warnf("post-dataset hook error: %v", hookErr)
		}
	}

	var presOpts *render.PresentationOptions
	if standalone {
		presOpts = &render.PresentationOptions{Standalone: true}
	}

	presCfg := config.ExtractPresentationConfig(artifact.Labels, artifact.Spec.Format)
	result, _, err := render.GeneratePresentationHTML(ctx, filtered, datasetResults, artifact, presCfg, nil, constraintCtx, opts.EngineVersion, docs, opts.PluginOptions, presOpts)
	if err != nil {
		return PresentationArtefactResult{}, fmt.Errorf("presentation for artefact %s: render: %w", artifact.Document.Name, err)
	}

	return PresentationArtefactResult{
		HTML:        result.HTML,
		LocalAssets: result.LocalAssets,
		EmittedData: result.EmittedData,
	}, nil
}

// buildPresentationConstraintContext builds a constraint evaluation context for a presentation view of a ReportArtefact.
func buildPresentationConstraintContext(artifact config.Artifact, mode spec.Mode) (*spec.ConstraintContext, error) {
	specMap, err := spec.ToMap(artifact.Document.Raw)
	if err != nil {
		return nil, fmt.Errorf("presentation for artefact %s: parse spec for constraints: %w", artifact.Document.Name, err)
	}

	return &spec.ConstraintContext{
		Labels:       artifact.Labels,
		Spec:         specMap,
		Mode:         mode,
		ArtefactKind: "report",
	}, nil
}
