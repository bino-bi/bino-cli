package render

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strings"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	embedkinds "bino.bi/bino/internal/report/embed"
	"bino.bi/bino/internal/report/spec"
)

const (
	defaultLocale           = "de"
	defaultLayoutPageFormat = "xga"
)

// baseTemplate format args: locale, engineVersion, engineVersion, fontMarkup, contextAttrs, locale, body
var baseTemplate = strings.TrimSpace(`<!DOCTYPE html>
<html dir='ltr' lang='%s'>

<head>
  <meta charset='utf-8'>
  <meta name='viewport' content='width=device-width, initial-scale=1.0, minimum-scale=1.0, maximum-scale=1.0'>
  <script type='module' src='/cdn/bn-template-engine/%s/bn-template-engine.esm.js'></script>
  <script nomodule src='/cdn/bn-template-engine/%s/bn-template-engine.esm.js'></script>
  <style>
    html,
    body {
      margin: 0;
      display: flex;
      justify-content: center;
      padding: 0;
    }
  </style>
%s
</head>
<body>
	<bn-context%s locale='%s'>
%s
  </bn-context>
</body>

</html>
`)

// LoadingText is what the frame shows until the engine is ready.
const LoadingText = "Loading report…"

// frameTemplate is a lightweight HTML shell that loads the template engine
// and contains an empty bn-context placeholder. Content is loaded asynchronously
// via SSE to reduce initial page load time.
// Format args: locale, engineVersion, engineVersion, fontMarkup, locale
var frameTemplate = strings.TrimSpace(`<!DOCTYPE html>
<html dir='ltr' lang='%s'>

<head>
  <meta charset='utf-8'>
  <meta name='viewport' content='width=device-width, initial-scale=1, viewport-fit=cover'>
  <script type='module' src='/cdn/bn-template-engine/%s/bn-template-engine.esm.js'></script>
  <script nomodule src='/cdn/bn-template-engine/%s/bn-template-engine.esm.js'></script>
  <style>
    html,
    body {
      margin: 0;
      display: flex;
      justify-content: center;
      padding: 0;
    }
  </style>
%s
</head>
<body>
  <bn-context locale='%s'>
    <div class='bn-loading' style='display:flex;align-items:center;justify-content:center;min-height:100vh;font-family:-apple-system,BlinkMacSystemFont,Segoe UI,sans-serif;color:#6b7280;'>
      ` + LoadingText + `
    </div>
  </bn-context>
</body>

</html>
`)

// contextTemplate wraps context-only content in a bn-context element for SSE delivery.
// This is used by FrameResult.ContextHTML so the client-side swapContext logic can
// parse and replace the bn-context element.
var contextTemplate = strings.TrimSpace(`<bn-context%s locale='%s'>
%s
</bn-context>
`)

// i18nNamespaceAttr renders the artefact-level i18n namespace as an
// i18n-namespace attribute for <bn-context>, or "" when unset. The engine
// resolves a component's namespace from the nearest ancestor carrying the
// attribute, so the context acts as the artefact-wide default provider.
func i18nNamespaceAttr(namespace string) string {
	trimmed := strings.TrimSpace(namespace)
	if trimmed == "" {
		return ""
	}
	return fmt.Sprintf(" i18n-namespace='%s'", html.EscapeString(trimmed))
}

// PluginOptions bundles plugin-related parameters and data-delivery options
// for rendering. All fields are optional.
type PluginOptions struct {
	// CollectOptions routes plugin datasource kinds to the owning plugin.
	CollectOptions *datasource.CollectOptions

	// ExtraHeadMarkup is additional HTML to inject into <head> (e.g., plugin assets).
	ExtraHeadMarkup string

	// AssetHandler serves the plugin assets referenced by ExtraHeadMarkup
	// under /plugins/. May be nil.
	AssetHandler http.Handler

	// ComponentRenderer renders HTML for plugin-provided component kinds.
	ComponentRenderer PluginComponentRenderer

	// HasComponentKinds is true when a loaded plugin provides a component
	// kind. Only then do PDF and screenshot renders wait for plugin elements.
	HasComponentKinds bool

	// ReadsDatasets is true when a loaded plugin gets the rows of the DataSets
	// after they ran. Then bino serve runs also those that no page uses.
	ReadsDatasets bool

	// DataMode selects how dataset/datasource payloads are delivered to the
	// browser. "" or "inline" embeds gzip+base64 in the HTML (default for
	// backward compatibility). "url" emits an HTTP URL pointing at the
	// httpserver.Server data store; the caller must register the bodies
	// returned in Result.EmittedData / FrameResult.EmittedData on the server
	// before the HTML becomes reachable to the browser.
	DataMode string

	// DataBaseURL is the absolute base URL used when DataMode is "url" (e.g.
	// "http://127.0.0.1:45678"). Required for url mode; ignored otherwise.
	DataBaseURL string

	// BasePath goes in front of every address in FrameResult.ContextHTML that
	// is a path on the server, like /dash. The caller adds it to FrameHTML with
	// AddBasePathToHTML. FrameResult.LocalAssets do not have it.
	BasePath string
}

// EmittedData is the payload that must be registered on httpserver.Server
// when the renderer ran in url mode. Each entry corresponds to one
// <bn-datasource> or <bn-dataset> element in the HTML.
type EmittedData struct {
	// Kind is one of "datasource" or "dataset" (matching the URL path).
	Kind string
	// Name is the manifest metadata.name.
	Name string
	// Hash is the FNV-1a content hash that appears in the URL ?hash=…
	// query parameter.
	Hash string
	// Body is the raw JSON bytes the server should return for this URL.
	Body []byte
}

// Result captures the rendered HTML alongside metadata about local assets that must be proxied by the preview server.
type Result struct {
	HTML        []byte
	LocalAssets []LocalAsset
	// EmittedData is non-nil only when PluginOptions.DataMode == "url". The
	// caller must register these on httpserver.Server before serving HTML.
	EmittedData []EmittedData
	// Warnings are render-time findings for the build log, e.g. a dataset
	// that carries defaults but is not a component's primary dataset.
	Warnings []string
	// Facts is what a build render drew; nil in the other modes.
	Facts *Facts
	// Sources are the rows of the DataSources that components name with "$".
	Sources []datasource.Result
}

// FrameResult captures a two-phase render output: a lightweight frame HTML
// that loads quickly, and context HTML that contains the actual report content.
// This enables faster initial page loads by serving the frame first and then
// pushing context via SSE.
type FrameResult struct {
	// FrameHTML is a lightweight shell containing <head>, template engine scripts,
	// and an empty bn-context placeholder with a loading indicator.
	FrameHTML []byte
	// ContextHTML is a standalone <bn-context>...</bn-context> block containing
	// the full report content, suitable for SSE delivery and DOM replacement.
	ContextHTML []byte
	// LocalAssets lists files that need to be served by the preview HTTP server.
	LocalAssets []LocalAsset
	// EmittedData is non-nil only when PluginOptions.DataMode == "url". The
	// caller must register these on httpserver.Server before serving HTML.
	EmittedData []EmittedData
	// DataErr is set in ModeServe when a DataSource that a component binds
	// could not be read. The page has no rows for it.
	DataErr error
}

// InvalidRootError indicates that a manifest attempted to render a root component other than LayoutPage.
type InvalidRootError struct {
	Kind string
	Name string
}

func (e *InvalidRootError) Error() string {
	if e == nil {
		return ""
	}
	target := "LayoutPage"
	if e.Name != "" {
		return fmt.Sprintf("document %s of kind %s cannot render as root; define a %s instead", e.Name, e.Kind, target)
	}
	return fmt.Sprintf("document kind %s cannot render as root; define a %s instead", e.Kind, target)
}

// IsInvalidRootError reports whether the provided error represents an unsupported root manifest kind.
func IsInvalidRootError(err error) bool {
	if err == nil {
		return false
	}
	var target *InvalidRootError
	return errors.As(err, &target)
}

// LocalAsset describes a file on disk that should be exposed through the preview HTTP server.
type LocalAsset struct {
	URLPath   string
	FilePath  string
	MediaType string
	// NamePath is the address with the name of the Asset when URLPath is
	// another one, because the name stands for several files.
	NamePath string
}

// GenerateHTML walks the workdir manifests and renders HTML markup that can be served to the preview browser.
// Datasource diagnostics and local assets that need HTTP proxying are returned alongside the rendered markup.
// The engineVersion parameter specifies which template engine version to use (e.g., "v1.2.3").
func GenerateHTML(ctx context.Context, workdir string, locale string, renderOrientation string, renderFormat string, mode Mode, engineVersion string) (Result, []datasource.Diagnostic, error) {
	ctx = datasource.WithGatewayScope(ctx) // one gateway answer per query for this render
	docs, err := config.LoadDirWithOptions(ctx, workdir, config.LoadOptions{})
	if err != nil {
		return Result{}, nil, fmt.Errorf("render: load manifests: %w", err)
	}

	// Execute datasets and collect warnings
	datasetResults, datasetWarnings, err := dataset.Execute(ctx, workdir, docs, nil)
	if err != nil {
		return Result{}, nil, fmt.Errorf("render: execute datasets: %w", err)
	}

	// Convert dataset warnings to diagnostics
	var diags []datasource.Diagnostic
	for _, w := range datasetWarnings {
		diags = append(diags, datasource.Diagnostic{
			Datasource: w.DataSet,
			Stage:      "dataset",
			Err:        fmt.Errorf("%s", w.Message),
		})
	}

	return GenerateHTMLFromDocumentsWithDatasets(ctx, docs, datasetResults, locale, renderOrientation, renderFormat, mode, diags, nil, engineVersion, nil, nil, "", "", "")
}

// GenerateHTMLFromDocuments renders HTML using an already loaded set of manifests.
// The mode parameter determines whether build-specific attributes like render-orientation are included.
// The engineVersion parameter specifies which template engine version to use (e.g., "v1.2.3").
func GenerateHTMLFromDocuments(ctx context.Context, docs []config.Document, locale string, renderOrientation string, renderFormat string, mode Mode, engineVersion string) (Result, []datasource.Diagnostic, error) {
	return GenerateHTMLFromDocumentsWithDatasets(ctx, docs, nil, locale, renderOrientation, renderFormat, mode, nil, nil, engineVersion, nil, nil, "", "", "")
}

// GenerateHTMLFromDocumentsWithDatasets renders HTML using loaded manifests and pre-executed dataset results.
// The constraintCtx parameter is optional and used for filtering inline layout children by constraints.
// The engineVersion parameter specifies which template engine version to use (e.g., "v1.2.3").
// The allDocs parameter is the complete unfiltered document set, used to distinguish refs filtered by
// constraints from refs that don't exist at all. If nil, docs is used (treating all missing refs as errors).
// The artefactStyle parameter is the artefact-level ComponentStyle name inherited as a default by pages
// and their descendants (nearest ancestor wins). Empty means no artefact-level default.
// The artefactNamespace parameter is the artefact-level i18n namespace; it is written as the
// i18n-namespace attribute on <bn-context>, from which the engine resolves it at runtime for
// every component without a nearer provider.
func GenerateHTMLFromDocumentsWithDatasets(ctx context.Context, docs []config.Document, datasetResults []dataset.Result, locale string, renderOrientation string, renderFormat string, mode Mode, existingDiags []datasource.Diagnostic, constraintCtx *spec.ConstraintContext, engineVersion string, allDocs []config.Document, pluginOpts *PluginOptions, rootComponent string, artefactStyle string, artefactNamespace string) (Result, []datasource.Diagnostic, error) {
	if locale == "" {
		locale = defaultLocale
	}
	targetFormat := strings.TrimSpace(renderFormat)

	var collectOpts *datasource.CollectOptions
	var extraHeadMarkup string
	var pluginRenderer PluginComponentRenderer
	var dataMode, dataBaseURL string
	if pluginOpts != nil {
		collectOpts = pluginOpts.CollectOptions
		extraHeadMarkup = pluginOpts.ExtraHeadMarkup
		pluginRenderer = pluginOpts.ComponentRenderer
		dataMode = pluginOpts.DataMode
		dataBaseURL = pluginOpts.DataBaseURL
	}

	renderModeStr := "build"
	if mode == ModePreview {
		renderModeStr = "preview"
	}

	sources, diags, err := datasource.Collect(ctx, docs, collectOpts)
	if err != nil {
		return Result{}, append(existingDiags, diags...), fmt.Errorf("render: collect datasources: %w", err)
	}
	// Merge existing diagnostics (from dataset warnings) with datasource diagnostics
	diags = append(existingDiags, diags...)

	internationalizations, err := collectInternationalizations(docs, locale)
	if err != nil {
		return Result{}, diags, err
	}

	componentStyles, err := collectComponentStyles(docs)
	if err != nil {
		return Result{}, diags, err
	}

	ruleSets, err := collectRuleSets(docs)
	if err != nil {
		return Result{}, diags, err
	}

	fontAssets, assetComponents, localAssets, err := collectAssets(docs)
	if err != nil {
		return Result{}, diags, err
	}

	scalingGroups, err := collectScalingGroups(docs)
	if err != nil {
		return Result{}, diags, err
	}

	segments := renderInternationalizations(internationalizations)
	if renderedStyles := renderComponentStyles(componentStyles); len(renderedStyles) > 0 {
		segments = append(segments, renderedStyles...)
	}
	if renderedRuleSets := renderRuleSets(ruleSets); len(renderedRuleSets) > 0 {
		segments = append(segments, renderedRuleSets...)
	}
	if renderedAssets := renderAssetComponents(assetComponents); len(renderedAssets) > 0 {
		segments = append(segments, renderedAssets...)
	}
	if sg := renderScalingGroups(scalingGroups); len(sg) > 0 {
		segments = append(segments, sg...)
	}
	// Filter datasources to only include those directly referenced by components via $ prefix.
	referencedSources := boundDatasources(ctx, docs, datasetResults, targetFormat, constraintCtx, allDocs)
	sources = filterDatasourcesByRefs(sources, referencedSources)

	var emitted []EmittedData
	if ds, em := renderDatasources(sources, dataMode, dataBaseURL); len(ds) > 0 {
		segments = append(segments, ds...)
		emitted = append(emitted, em...)
	}
	// Render dataset results as <bn-dataset> elements
	if ds, em := renderDatasets(datasetResults, dataMode, dataBaseURL); len(ds) > 0 {
		segments = append(segments, ds...)
		emitted = append(emitted, em...)
	}

	// Build asset URL map for resolving asset: image references in markdown.
	assetURLMap := make(map[string]string, len(assetComponents))
	for _, ac := range assetComponents {
		assetURLMap[ac.name] = ac.value
	}

	// Create render context for layout children ref resolution.
	rc := newRenderCtx(ctx, docs, constraintCtx, allDocs, assetURLMap, pluginRenderer, renderModeStr)
	rc.inheritedStyle = strings.TrimSpace(artefactStyle)
	rc.withDatasetResults(datasetResults)
	var renderWarnings []string
	rc.warnings = &renderWarnings
	if mode == ModeBuild {
		rc.facts = newFactSink(scalingGroups)
	}
	if err := rc.withAnnotations(docs, datasetResults, sources, mode, engineVersion); err != nil {
		return Result{}, diags, err
	}
	if err := checkGridCellLayoutEngine(docs, engineVersion); err != nil {
		return Result{}, diags, err
	}
	if err := checkSmallMultipleSpanEngine(docs, datasetResults, engineVersion); err != nil {
		return Result{}, diags, err
	}
	if err := checkOperationSentimentEngine(docs, engineVersion); err != nil {
		return Result{}, diags, err
	}
	if err := checkTableOrderMeasureEngine(docs, engineVersion); err != nil {
		return Result{}, diags, err
	}
	if err := checkCategoryIntervalPositionEngine(docs, datasetResults, engineVersion); err != nil {
		return Result{}, diags, err
	}
	if err := checkTableCalculationSchemeEngine(docs, datasetResults, engineVersion); err != nil {
		return Result{}, diags, err
	}

	targetOrientation := strings.TrimSpace(renderOrientation)

	for _, doc := range docs {
		switch doc.Kind {
		case "LayoutPage":
			if rc.facts != nil {
				rc.facts.pageParams = doc.PageParams
			}
			htmlContent, include, err := renderLayoutPage(doc.Raw, doc.Name, targetFormat, targetOrientation, rc.withSourceDoc(doc))
			if err != nil {
				return Result{}, diags, fmt.Errorf("render: layout page %s: %w", doc.Name, err)
			}
			if !include {
				continue
			}
			segments = append(segments, htmlContent)
		default:
			// Root-renderable kinds are normally only rendered when referenced
			// via ref in a LayoutPage. When rootComponent names one of them,
			// render it directly into the context so it can be embedded
			// without a wrapping LayoutPage.
			if !embedkinds.IsRootRenderable(doc.Kind) {
				continue
			}
			if rootComponent == "" || doc.Name != rootComponent {
				continue
			}
			htmlContent, err := renderStandaloneComponentDoc(doc, rc.withSourceDoc(doc))
			if err != nil {
				return Result{}, diags, fmt.Errorf("render: component %s: %w", doc.Name, err)
			}
			segments = append(segments, htmlContent)
		}
	}

	var body strings.Builder
	if len(segments) == 0 {
		body.WriteString("<section class='empty-state'>Define a LayoutPage or Text manifest to see the preview.</section>")
	} else {
		for _, segment := range segments {
			body.WriteString(segment)
			body.WriteByte('\n')
		}
	}

	fontMarkup := renderFontLinks(fontAssets)
	contextAttrs := i18nNamespaceAttr(artefactNamespace) + GroupSeparatorAttr(docs, locale)
	// render-orientation is only added in build mode for PDF generation
	if mode == ModeBuild {
		if trimmed := strings.TrimSpace(renderOrientation); trimmed != "" {
			contextAttrs += fmt.Sprintf(" render-orientation='%s'", html.EscapeString(trimmed))
		}
	}
	headMarkup := fontMarkup + extraHeadMarkup
	markup := fmt.Sprintf(baseTemplate, html.EscapeString(locale), engineVersion, engineVersion, headMarkup, contextAttrs, html.EscapeString(locale), body.String())
	result := Result{HTML: []byte(markup), LocalAssets: localAssets, EmittedData: emitted, Warnings: renderWarnings, Sources: sources}
	if rc.facts != nil {
		result.Facts = &rc.facts.facts
	}
	return result, diags, nil
}

// GenerateFrameAndContext produces a two-phase render output for preview mode.
// The frame HTML loads quickly (template engine + placeholder), while the context
// HTML contains the full report content and is delivered asynchronously via SSE.
// This reduces perceived latency because the browser can start loading the template
// engine JS while the server is still rendering the report content.
// The engineVersion parameter specifies which template engine version to use (e.g., "v1.2.3").
// The allDocs parameter is the complete unfiltered document set, used to distinguish refs filtered by
// constraints from refs that don't exist at all. If nil, docs is used (treating all missing refs as errors).
// The artefactStyle parameter is the artefact-level ComponentStyle name inherited as a default by pages
// and their descendants (nearest ancestor wins). Empty means no artefact-level default.
// The artefactNamespace parameter is the artefact-level i18n namespace; it is written as the
// i18n-namespace attribute on <bn-context>, from which the engine resolves it at runtime for
// every component without a nearer provider.
// In ModeServe the context carries only the DataSets and DataSources that the
// rendered components bind, and no other DataSource is read (see
// datasource.CollectOptions.Bound); other modes keep every DataSet.
func GenerateFrameAndContext(ctx context.Context, docs []config.Document, datasetResults []dataset.Result, locale string, renderOrientation string, renderFormat string, mode Mode, existingDiags []datasource.Diagnostic, constraintCtx *spec.ConstraintContext, engineVersion string, allDocs []config.Document, pluginOpts *PluginOptions, artefactStyle string, artefactNamespace string) (FrameResult, []datasource.Diagnostic, error) {
	if locale == "" {
		locale = defaultLocale
	}
	targetFormat := strings.TrimSpace(renderFormat)

	var collectOpts *datasource.CollectOptions
	var extraHeadMarkup string
	var pluginRenderer PluginComponentRenderer
	var dataMode, dataBaseURL, basePath string
	if pluginOpts != nil {
		collectOpts = pluginOpts.CollectOptions
		extraHeadMarkup = pluginOpts.ExtraHeadMarkup
		pluginRenderer = pluginOpts.ComponentRenderer
		dataMode = pluginOpts.DataMode
		basePath = pluginOpts.BasePath
		dataBaseURL = cmp.Or(pluginOpts.DataBaseURL, basePath)
	}

	if mode == ModeServe {
		// A copy: all renders share the plugin options.
		var limited datasource.CollectOptions
		if collectOpts != nil {
			limited = *collectOpts
		}
		limited.QueryLimits = true
		collectOpts = &limited
	}

	diags := existingDiags
	var sources []datasource.Result
	collect := func(opts *datasource.CollectOptions) error {
		collected, collectDiags, err := datasource.Collect(ctx, docs, opts)
		diags = append(diags, collectDiags...)
		if err != nil {
			return fmt.Errorf("render: collect datasources: %w", err)
		}
		sources = collected
		return nil
	}
	if mode != ModeServe {
		if err := collect(collectOpts); err != nil {
			return FrameResult{}, diags, err
		}
	}

	internationalizations, err := collectInternationalizations(docs, locale)
	if err != nil {
		return FrameResult{}, diags, err
	}

	componentStyles, err := collectComponentStyles(docs)
	if err != nil {
		return FrameResult{}, diags, err
	}

	ruleSets, err := collectRuleSets(docs)
	if err != nil {
		return FrameResult{}, diags, err
	}

	fontAssets, assetComponents, localAssets, err := collectAssets(docs)
	if err != nil {
		return FrameResult{}, diags, err
	}

	for i := range assetComponents {
		assetComponents[i].value = AddBasePath(basePath, assetComponents[i].value)
	}

	scalingGroups, err := collectScalingGroups(docs)
	if err != nil {
		return FrameResult{}, diags, err
	}

	// Build context body segments (everything inside <bn-context>)
	segments := renderInternationalizations(internationalizations)
	if renderedStyles := renderComponentStyles(componentStyles); len(renderedStyles) > 0 {
		segments = append(segments, renderedStyles...)
	}
	if renderedRuleSets := renderRuleSets(ruleSets); len(renderedRuleSets) > 0 {
		segments = append(segments, renderedRuleSets...)
	}
	if renderedAssets := renderAssetComponents(assetComponents); len(renderedAssets) > 0 {
		segments = append(segments, renderedAssets...)
	}
	if sg := renderScalingGroups(scalingGroups); len(sg) > 0 {
		segments = append(segments, sg...)
	}

	// Build asset URL map for resolving asset: image references in markdown.
	assetURLMap := make(map[string]string, len(assetComponents))
	for _, ac := range assetComponents {
		assetURLMap[ac.name] = ac.value
	}

	// Create render context for layout children ref resolution.
	rc := newRenderCtx(ctx, docs, constraintCtx, allDocs, assetURLMap, pluginRenderer, "preview")
	rc.basePath = basePath
	rc.inheritedStyle = strings.TrimSpace(artefactStyle)
	rc.withDatasetResults(datasetResults)
	if mode == ModeServe {
		rc.dataRefs = map[string]bool{}
	}
	if err := rc.withAnnotations(docs, datasetResults, sources, mode, engineVersion); err != nil {
		return FrameResult{}, diags, err
	}
	if err := checkGridCellLayoutEngine(docs, engineVersion); err != nil {
		return FrameResult{}, diags, err
	}
	if err := checkSmallMultipleSpanEngine(docs, datasetResults, engineVersion); err != nil {
		return FrameResult{}, diags, err
	}
	if err := checkOperationSentimentEngine(docs, engineVersion); err != nil {
		return FrameResult{}, diags, err
	}
	if err := checkTableOrderMeasureEngine(docs, engineVersion); err != nil {
		return FrameResult{}, diags, err
	}
	if err := checkCategoryIntervalPositionEngine(docs, datasetResults, engineVersion); err != nil {
		return FrameResult{}, diags, err
	}
	if err := checkTableCalculationSchemeEngine(docs, datasetResults, engineVersion); err != nil {
		return FrameResult{}, diags, err
	}

	// Pages render before the data so serve knows which data they bind.
	var pages []string
	for _, doc := range docs {
		switch doc.Kind {
		case "LayoutPage":
			htmlContent, include, err := renderLayoutPage(doc.Raw, doc.Name, targetFormat, strings.TrimSpace(renderOrientation), rc.withSourceDoc(doc))
			if err != nil {
				return FrameResult{}, diags, fmt.Errorf("render: layout page %s: %w", doc.Name, err)
			}
			if !include {
				continue
			}
			pages = append(pages, htmlContent)
		default:
			// Root-renderable kinds are skipped silently here - they render
			// when referenced via ref in a LayoutPage. (embed.IsRootRenderable
			// is the shared authority with the build-side switch above.)
			continue
		}
	}

	sets := datasetResults
	hadData := false
	var dataErr error
	if rc.dataRefs != nil {
		before := len(diags)
		var opts datasource.CollectOptions
		if collectOpts != nil {
			opts = *collectOpts // all renders share them
		}
		opts.Bound = func(name string) bool { return rc.dataRefs["$"+name] }
		if err := collect(&opts); err != nil {
			return FrameResult{}, diags, err
		}
		for _, d := range diags[before:] {
			if rc.dataRefs["$"+d.Datasource] {
				dataErr = errors.Join(dataErr, fmt.Errorf("render: DataSource %w", d))
			}
		}
		hadData = len(datasetResults) > 0 || len(sources) > 0 || slices.ContainsFunc(docs, func(doc config.Document) bool {
			return doc.Kind == "DataSet" || doc.Kind == "DataSource"
		})
		sets, sources = keepBoundData(rc.dataRefs, datasetResults, sources)
	} else {
		// Filter datasources to only include those directly referenced by components via $ prefix.
		referencedSources := boundDatasources(ctx, docs, datasetResults, targetFormat, constraintCtx, allDocs)
		sources = filterDatasourcesByRefs(sources, referencedSources)
	}

	var emitted []EmittedData
	if ds, em := renderDatasources(sources, dataMode, dataBaseURL); len(ds) > 0 {
		segments = append(segments, ds...)
		emitted = append(emitted, em...)
	}
	if ds, em := renderDatasets(sets, dataMode, dataBaseURL); len(ds) > 0 {
		segments = append(segments, ds...)
		emitted = append(emitted, em...)
	}
	segments = append(segments, pages...)

	var body strings.Builder
	// A page-less serve context whose data is all unbound stays blank, without the placeholder.
	if len(segments) == 0 && !hadData {
		body.WriteString("<section class='empty-state'>Define a LayoutPage or Text manifest to see the preview.</section>")
	} else {
		for _, segment := range segments {
			body.WriteString(segment)
			body.WriteByte('\n')
		}
	}

	fontMarkup := renderFontLinks(fontAssets)

	// Frame: lightweight shell with template engine and loading placeholder
	frameHeadMarkup := fontMarkup + extraHeadMarkup
	frameMarkup := fmt.Sprintf(frameTemplate, html.EscapeString(locale), engineVersion, engineVersion, frameHeadMarkup, html.EscapeString(locale))

	// Context: standalone <bn-context> block for SSE delivery
	// No render-orientation in preview mode
	contextMarkup := fmt.Sprintf(contextTemplate, i18nNamespaceAttr(artefactNamespace)+GroupSeparatorAttr(docs, locale), html.EscapeString(locale), body.String())

	return FrameResult{
		FrameHTML:   []byte(frameMarkup),
		ContextHTML: []byte(contextMarkup),
		LocalAssets: localAssets,
		EmittedData: emitted,
		DataErr:     dataErr,
	}, diags, nil
}
