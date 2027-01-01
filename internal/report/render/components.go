package render

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/ref"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

// Data delivery modes for renderDatasources / renderDatasets.
const (
	// DataModeInline embeds gzip+base64 payload bodies directly in the HTML.
	DataModeInline = "inline"
	// DataModeURL emits an HTTP URL, in src and in the body, that fetches the
	// JSON from httpserver.Server. The caller must register payloads on the server.
	DataModeURL = "url"

	// EmittedKindDatasource and EmittedKindDataset match the URL path segment
	// served by httpserver.Server (/__bino/data/{datasource|dataset}/…) and
	// the value used by httpserver.PutDatasource / PutDataset.
	EmittedKindDatasource = "datasource"
	EmittedKindDataset    = "dataset"
)

// PluginRenderRequest is what the host sends to a plugin to render one
// component. Pass it by value.
type PluginRenderRequest struct {
	Kind, Name string
	Spec       json.RawMessage
	RenderMode string
	// Datasets holds the rows of the DataSets named in spec.dataset, in spec
	// order. A name that is missing must be fetched with GetDatasetResult.
	Datasets []PluginDataset
	// InheritedStyle is the ComponentStyle name from the nearest artefact,
	// page, card, grid or tree; "" means none. It is never written into Spec.
	InheritedStyle string
}

// PluginDataset is the JSON rows of one executed DataSet.
type PluginDataset struct {
	Name string
	Rows json.RawMessage
}

// pluginRequestBudget caps spec plus rows in one plugin render request below
// the 4 MiB gRPC receive limit of plugins built with older SDKs.
const pluginRequestBudget = 3670016

// PluginComponentRenderer renders HTML for plugin-provided component kinds.
// Warnings are non-fatal messages for the user; only err fails the render.
type PluginComponentRenderer interface {
	RenderComponent(ctx context.Context, req PluginRenderRequest) (html string, warnings []string, err error)
}

// renderCtx holds context needed for rendering layout children with ref support.
type renderCtx struct {
	ctx context.Context
	// panelCard marks a LayoutCard that a SmallMultiple made around a panel:
	// its child is no document, so it gets no source attributes.
	panelCard bool
	// panelTarget is the annotation target id of that panel, "" without one.
	// It goes on the slot of the component inside the card.
	panelTarget   string
	docs          []config.Document
	constraintCtx *spec.ConstraintContext
	// docIndex maps kind+name to the document for ref resolution (from filtered docs).
	docIndex map[string]config.Document
	// globalIndex maps kind+name to the document from the unfiltered set.
	// Used to distinguish refs filtered by constraints from refs that don't exist at all.
	globalIndex map[string]config.Document
	// assetURLs maps asset name to resolved URL for asset: image references in markdown.
	assetURLs map[string]string
	// basePath is PluginOptions.BasePath.
	basePath string
	// pluginRenderer delegates rendering of plugin component kinds.
	pluginRenderer PluginComponentRenderer
	// renderMode is "build" or "preview".
	renderMode string
	// inheritedStyle is the ComponentStyle name inherited from the enclosing
	// artefact/page/card/grid/tree as a default for child components.
	// A component's own selectedStyle wins (nearest ancestor wins).
	// (i18nNamespace needs no such plumbing: the engine resolves the
	// i18n-namespace attribute from the nearest ancestor at runtime.)
	inheritedStyle string
	// datasetDefaults maps a dataset name to the defaults folded from its
	// rows' `_spec_` columns; a component's primary dataset fills the spec
	// fields its author left unset.
	datasetDefaults map[string]dataset.Defaults
	// datasetRows maps a dataset name to its JSON rows, for plugin components.
	datasetRows map[string]json.RawMessage
	// warnings collects render-time warnings for the build log; nil when the
	// caller has no use for them (they are always logged).
	warnings *[]string
	// dataRefs collects the spec.dataset names of every rendered component
	// ("$" marks a DataSource); nil means no recording. A map, so the copies
	// made by withInheritedStyle share it.
	dataRefs map[string]bool
	// uses collects what the pages use, see FindUses; nil in a render.
	uses *Uses
	// undecided has an error for each "Kind:Name" that stands for more than
	// one document, see dataset.UndecidedNames.
	undecided map[string]error
	// annotations are the Annotation documents in manifest order; empty when
	// the mode shows none.
	annotations []annotationDoc
	// annotationPage collects the marks of the page being rendered; nil
	// outside a page and on a page without annotations.
	annotationPage *annotationPage
	// panelPage is the annotation page while a SmallMultiple renders: its
	// panels can be targets, the components in them cannot.
	panelPage *annotationPage
	// gridPage is the annotation page while a Grid renders: a direct child of
	// the Grid can be a target.
	gridPage *annotationPage
	// pageTargets and gridTargets are true where a component can be an
	// annotation target, like annotationPage and gridPage but also on a page
	// without annotations: the target attributes are written on every page.
	pageTargets, gridTargets bool
	// annotationData finds the rows behind a component for the point check.
	annotationData *annotationData
	// srcLines finds component source lines; nil outside the preview.
	srcLines *sourceLines
	// srcDoc is the document whose YAML holds the children being rendered.
	srcDoc *config.Document
	// facts collects what is drawn, for the build fact sheet; nil means no
	// collection. factScope is the page and cards being rendered.
	facts     *factSink
	factScope factScope
}

// newRenderCtx creates a render context with a doc index for ref resolution.
// The allDocs parameter is the unfiltered document set used to distinguish constraint-filtered
// refs from genuinely missing refs. If nil, docs is used (treating all missing refs as errors).
// The assetURLs parameter maps asset names to resolved URLs for asset: image references in markdown.
func newRenderCtx(ctx context.Context, docs []config.Document, constraintCtx *spec.ConstraintContext, allDocs []config.Document, assetURLs map[string]string, pluginRenderer PluginComponentRenderer, renderMode string) *renderCtx {
	rc := &renderCtx{
		ctx:            ctx,
		docs:           docs,
		constraintCtx:  constraintCtx,
		docIndex:       make(map[string]config.Document, len(docs)),
		globalIndex:    make(map[string]config.Document),
		assetURLs:      assetURLs,
		pluginRenderer: pluginRenderer,
		renderMode:     renderMode,
		undecided:      dataset.UndecidedNames(docs, constraintCtx),
	}
	if renderMode == "preview" {
		rc.srcLines = newSourceLines()
	}
	for _, doc := range docs {
		if refIndexable(doc.Kind) {
			rc.docIndex[doc.Kind+":"+doc.Name] = doc
		}
	}
	// Build globalIndex from allDocs (or fall back to docs if allDocs is nil)
	globalDocs := allDocs
	if globalDocs == nil {
		globalDocs = docs
	}
	for _, doc := range globalDocs {
		if refIndexable(doc.Kind) {
			rc.globalIndex[doc.Kind+":"+doc.Name] = doc
		}
	}
	return rc
}

// refIndexable reports whether a layout child may reference documents of kind.
// Kinds the loader admits that are not built-in come from plugins; schema
// validation already limits child kinds to plugin component kinds.
func refIndexable(kind string) bool {
	switch kind {
	case "LayoutCard", "Text", "Table", "ChartStructure", "ChartTime", "ChartScatter", "ChartBubble", "ChartBullet", "Tree", "Grid", "SmallMultiple", "Image", "AnnotationList":
		return true
	}
	return !schema.IsBuiltinKind(kind)
}

// withInheritedStyle returns a render context whose children inherit the given
// style as their default selectedStyle. Returns rc unchanged when the style is
// already the inherited one, otherwise a shallow copy so sibling branches are
// unaffected.
func (rc *renderCtx) withInheritedStyle(style string) *renderCtx {
	if style == rc.inheritedStyle {
		return rc
	}
	c := *rc
	c.inheritedStyle = style
	return &c
}

// withDatasetResults indexes the rows and dataset defaults of the executed
// datasets.
func (rc *renderCtx) withDatasetResults(results []dataset.Result) {
	for _, r := range results {
		if len(r.Data) > 0 {
			if rc.datasetRows == nil {
				rc.datasetRows = map[string]json.RawMessage{}
			}
			rc.datasetRows[r.Name] = r.Data
		}
		if len(r.Defaults) == 0 {
			continue
		}
		if rc.datasetDefaults == nil {
			rc.datasetDefaults = map[string]dataset.Defaults{}
		}
		rc.datasetDefaults[r.Name] = r.Defaults
	}
}

// warn logs a render warning and keeps it for the build log when a sink is set.
func (rc *renderCtx) warn(msg string) {
	logx.FromContext(rc.ctx).Channel("render").Warnf("%s", msg)
	if rc.warnings != nil {
		*rc.warnings = append(*rc.warnings, msg)
	}
}

// renderPluginComponent hands a non-built-in kind to the plugin renderer and
// keeps its warnings. where names the container in the error for a missing
// renderer ("child", "tree node", "grid child").
func (rc *renderCtx) renderPluginComponent(kind, name string, specRaw json.RawMessage, where string) (string, error) {
	if rc.uses != nil {
		rc.uses.AnyData = true
		return "", nil
	}
	if rc.pluginRenderer == nil {
		return "", fmt.Errorf("unsupported %s kind %q", where, kind)
	}
	htmlOut, warnings, err := rc.pluginRenderer.RenderComponent(rc.ctx, PluginRenderRequest{
		Kind:           kind,
		Name:           name,
		Spec:           specRaw,
		RenderMode:     rc.renderMode,
		Datasets:       rc.pluginDatasets(specRaw),
		InheritedStyle: rc.inheritedStyle,
	})
	for _, w := range warnings {
		rc.warn(w)
	}
	if err != nil {
		return "", fmt.Errorf("plugin render %s: %w", kind, err)
	}
	return AddBasePathToHTML(rc.basePath, htmlOut), nil
}

// pluginDatasets returns the rows of the DataSets named in spec.dataset, in
// spec order. DataSources, unknown names and rows that would push the request
// over pluginRequestBudget are left out; the plugin fetches those itself.
func (rc *renderCtx) pluginDatasets(specRaw json.RawMessage) []PluginDataset {
	if len(rc.datasetRows) == 0 {
		return nil
	}
	var p struct {
		Dataset spec.DatasetList `json:"dataset"`
	}
	if json.Unmarshal(specRaw, &p) != nil {
		return nil
	}
	var out []PluginDataset
	seen := map[string]bool{}
	size := len(specRaw)
	for _, name := range p.Dataset.Strings() {
		rows, ok := rc.datasetRows[name]
		if strings.HasPrefix(name, "$") || !ok || seen[name] {
			continue
		}
		seen[name] = true
		if size+len(rows) > pluginRequestBudget {
			logx.FromContext(rc.ctx).Channel("render").Debugf("dataset %s (%d bytes) left out of the plugin render request: too large", name, len(rows))
			continue
		}
		size += len(rows)
		out = append(out, PluginDataset{Name: name, Rows: rows})
	}
	return out
}

// recordDataRefs notes the data a rendered component binds. It splits the
// joined list the way the engine splits the datasets attribute. A name that
// stands for more than one document is an error.
func (rc *renderCtx) recordDataRefs(kind string, specRaw json.RawMessage) error {
	if rc.dataRefs == nil {
		return nil
	}
	var p struct {
		Dataset spec.DatasetList `json:"dataset"`
		// the totals of a chart can come from a dataset of their own
		SumDataset string `json:"sumDataset"`
		Totals     struct {
			Dataset string `json:"dataset"`
		} `json:"totals"`
	}
	isPlugin := !schema.IsBuiltinKind(kind)
	if err := json.Unmarshal(specRaw, &p); err != nil && !isPlugin {
		return nil //nolint:nilerr // the kind's own parser reports a broken spec
	}
	var used []string
	names := append(strings.Split(p.Dataset.Join(","), ","), p.SumDataset, p.Totals.Dataset)
	read := map[string]bool{}
	if rc.uses != nil && (kind != "SmallMultiple" || panelsReadDataset(specRaw)) {
		read = rc.uses.Read
	}
	for i, name := range names {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		rc.dataRefs[name] = true
		if !isPlugin || i < len(names)-2 { // the totals of a plugin have a meaning of their own
			read[name] = true
		}
		source, isSource := strings.CutPrefix(name, "$")
		if isSource {
			used = append(used, "DataSource:"+source)
		}
		used = append(used, "DataSet:"+source) // see Uses.BindsDataSet
	}
	// A field of a plugin kind can have another type here.
	var look struct {
		SelectedStyle     string             `json:"selectedStyle"`
		Ruleset           string             `json:"ruleset"`
		UnitScaling       spec.StringOrFloat `json:"unitScaling"`
		PercentageScaling spec.StringOrFloat `json:"percentageScaling"`
	}
	if json.Unmarshal(specRaw, &look) == nil {
		used = append(used, "ComponentStyle:"+look.SelectedStyle, "RuleSet:"+look.Ruleset,
			"ScalingGroup:"+look.UnitScaling.String(), "ScalingGroup:"+look.PercentageScaling.String())
	}
	var bubble struct {
		Size struct {
			Group string `json:"group"`
		} `json:"size"`
	}
	if json.Unmarshal(specRaw, &bubble) == nil {
		used = append(used, "ScalingGroup:"+bubble.Size.Group)
	}
	switch kind {
	case "Table", "ChartStructure", "ChartTime", "ChartScatter", "ChartBubble", "ChartBullet":
		used = append(used, "RuleSet:_default") // a rule set of its own is merged on top
		var name struct {
			Dataset *string `json:"dataset"`
		}
		if json.Unmarshal(specRaw, &name) == nil && name.Dataset != nil && *name.Dataset == "" {
			read[""] = true
		}
	case "Text", "Image":
		var s struct {
			Source string `json:"source"`
			Value  string `json:"value"`
		}
		if json.Unmarshal(specRaw, &s) == nil {
			used = append(used, usedAssets(s.Source, s.Value)...)
		}
	}
	return rc.checkDecided(used...)
}

// usedAssets returns the "Asset:Name" of an image field and of the images in
// Markdown texts.
func usedAssets(image string, texts ...string) []string {
	used := []string{"Asset:" + strings.TrimPrefix(image, assetURLPrefix)}
	for _, text := range texts {
		for _, name := range CollectAssetRefs(text) {
			used = append(used, "Asset:"+name)
		}
	}
	return used
}

// checkDecidedTitle is checkDecided for what the title of a page or a card uses.
func (rc *renderCtx) checkDecidedTitle(image, businessUnit string, scenarios, variances spec.StringOrSlice) error {
	used := usedAssets(image, businessUnit)
	if len(scenarios)+len(variances) > 0 {
		used = append(used, "RuleSet:_default")
	}
	return rc.checkDecided(used...)
}

// checkDecided returns the error of the first "Kind:Name" that stands for more
// than one document.
func (rc *renderCtx) checkDecided(keys ...string) error {
	for _, key := range keys {
		if err := rc.undecided[key]; err != nil {
			return err
		}
	}
	return nil
}

// applyDatasetDefaults merges the dataset defaults of a component's primary
// dataset (the first entry of spec.dataset) as the base under everything the
// author wrote: kind-specific defaults over `any` defaults, both under the
// spec, so an author's value always wins. A `$` DataSource binding gets no
// defaults; a non-primary dataset carrying defaults is ignored with a warning.
func applyDatasetDefaults(specRaw json.RawMessage, kind, name string, rc *renderCtx) (json.RawMessage, error) {
	if len(rc.datasetDefaults) == 0 {
		return specRaw, nil
	}
	token := kindTokenOf(kind)
	if token == "" {
		return specRaw, nil
	}
	if len(specRaw) == 0 || string(specRaw) == "null" {
		return specRaw, nil
	}
	var payload struct {
		Dataset spec.DatasetList `json:"dataset"`
	}
	if err := json.Unmarshal(specRaw, &payload); err != nil {
		// The kind's own parser reports a broken spec; it gets no defaults.
		return specRaw, nil //nolint:nilerr // intentional: defaults are best-effort
	}
	entries := payload.Dataset.Entries()
	if len(entries) == 0 {
		return specRaw, nil
	}
	for _, entry := range entries[1:] {
		if entry.Ref != "" && len(rc.datasetDefaults[entry.Ref]) > 0 {
			rc.warn(fmt.Sprintf("%s %q: dataset %q carries _spec_ columns but is not its primary dataset; ignored", kind, name, entry.Ref))
		}
	}
	primary := entries[0]
	if primary.Ref == "" || strings.HasPrefix(primary.Ref, "$") {
		return specRaw, nil
	}
	defaults := rc.datasetDefaults[primary.Ref]
	base := map[string]json.RawMessage{}
	for field, v := range defaults[dataset.AnyToken] {
		if _, ok := dataset.SpecField(kind, field); ok {
			base[field] = v
		}
	}
	for field, v := range defaults[token] {
		base[field] = v
	}
	delete(base, "dataset")
	if len(base) == 0 {
		return specRaw, nil
	}
	baseJSON, err := json.Marshal(base)
	if err != nil {
		return nil, fmt.Errorf("marshal dataset defaults: %w", err)
	}
	// An explicit null in the spec would replace the default; unset means absent.
	var specMap map[string]json.RawMessage
	if err := json.Unmarshal(specRaw, &specMap); err != nil {
		return nil, fmt.Errorf("parse %s spec: %w", kind, err)
	}
	for k, v := range specMap {
		if string(v) == "null" {
			delete(specMap, k)
		}
	}
	stripped, err := json.Marshal(specMap)
	if err != nil {
		return nil, fmt.Errorf("marshal %s spec: %w", kind, err)
	}
	return ref.MergeSpec(baseJSON, stripped)
}

// kindTokenOf returns the dataset-defaults kind token of a manifest kind, or
// "" for kinds that bind no dataset.
func kindTokenOf(kind string) string {
	for token, k := range dataset.KindTokens {
		if k == kind {
			return token
		}
	}
	return ""
}

// applyInheritedStyle injects the inherited style as a default selectedStyle
// into a resolved component spec. The spec's own selectedStyle wins via
// mergeJSONObjects override semantics. A no-op when inherited is empty.
func applyInheritedStyle(specRaw json.RawMessage, inherited string) (json.RawMessage, error) {
	if inherited == "" {
		return specRaw, nil
	}
	base, err := json.Marshal(map[string]string{"selectedStyle": inherited})
	if err != nil {
		return nil, fmt.Errorf("marshal inherited style: %w", err)
	}
	if len(specRaw) == 0 || string(specRaw) == "null" {
		return base, nil
	}
	return ref.MergeSpec(base, specRaw)
}

// collectReferencedDatasources scans component documents for $-prefixed dataset
// references that point directly to datasources. Returns a set of datasource names
// (without the $ prefix) that are referenced by components.
// Both docs (filtered) and globalDocs (unfiltered) are scanned to capture all references.
func collectReferencedDatasources(docs []config.Document, globalDocs []config.Document) map[string]bool {
	refs := make(map[string]bool)
	for _, doc := range docs {
		collectDatasourceRefsFromDoc(doc, refs)
	}
	for _, doc := range globalDocs {
		collectDatasourceRefsFromDoc(doc, refs)
	}
	return refs
}

// collectDatasourceRefsFromDoc extracts $-prefixed dataset references from a single document.
func collectDatasourceRefsFromDoc(doc config.Document, refs map[string]bool) {
	switch doc.Kind {
	case "Text", "Table", "ChartStructure", "ChartTime", "ChartScatter", "ChartBubble", "ChartBullet", "Image", "SmallMultiple":
		addSpecDatasetRefs(doc.Raw, refs)
	case "Tree":
		var p struct {
			Spec struct {
				Nodes []struct {
					Spec json.RawMessage `json:"spec"`
				} `json:"nodes"`
			} `json:"spec"`
		}
		if json.Unmarshal(doc.Raw, &p) == nil {
			for _, node := range p.Spec.Nodes {
				extractDatasetFromSpec(node.Spec, refs)
			}
		}
	case "Grid":
		var p struct {
			Spec struct {
				Children []struct {
					Spec json.RawMessage `json:"spec"`
				} `json:"children"`
			} `json:"spec"`
		}
		if json.Unmarshal(doc.Raw, &p) == nil {
			for _, child := range p.Spec.Children {
				extractDatasetFromSpec(child.Spec, refs)
			}
		}
	case "LayoutPage", "LayoutCard":
		var p struct {
			Spec struct {
				Children []json.RawMessage `json:"children"`
			} `json:"spec"`
		}
		if json.Unmarshal(doc.Raw, &p) == nil {
			for _, childRaw := range p.Spec.Children {
				collectDatasourceRefsFromLayoutChild(childRaw, refs)
			}
		}
	default:
		// Plugin component documents can be used by ref.
		if !schema.IsBuiltinKind(doc.Kind) {
			addSpecDatasetRefs(doc.Raw, refs)
		}
	}
}

// addSpecDatasetRefs adds the $-prefixed refs in the spec of a component document.
func addSpecDatasetRefs(raw json.RawMessage, refs map[string]bool) {
	var p struct {
		Spec json.RawMessage `json:"spec"`
	}
	if json.Unmarshal(raw, &p) == nil {
		extractDatasetFromSpec(p.Spec, refs)
	}
}

// collectDatasourceRefsFromLayoutChild extracts $-prefixed dataset refs from a layout child's spec.
// Handles nested Tree nodes, Grid children, and LayoutCard children recursively.
func collectDatasourceRefsFromLayoutChild(raw json.RawMessage, refs map[string]bool) {
	var child struct {
		Kind string          `json:"kind"`
		Spec json.RawMessage `json:"spec"`
	}
	if json.Unmarshal(raw, &child) != nil || child.Spec == nil {
		return
	}

	switch child.Kind {
	case "Tree":
		var ts struct {
			Nodes []struct {
				Spec json.RawMessage `json:"spec"`
			} `json:"nodes"`
		}
		if json.Unmarshal(child.Spec, &ts) == nil {
			for _, node := range ts.Nodes {
				extractDatasetFromSpec(node.Spec, refs)
			}
		}
	case "Grid":
		var gs struct {
			Children []struct {
				Kind string          `json:"kind"`
				Spec json.RawMessage `json:"spec"`
			} `json:"children"`
		}
		if json.Unmarshal(child.Spec, &gs) == nil {
			for _, gc := range gs.Children {
				extractDatasetFromSpec(gc.Spec, refs)
				if gc.Kind == "Tree" && gc.Spec != nil {
					var ts struct {
						Nodes []struct {
							Spec json.RawMessage `json:"spec"`
						} `json:"nodes"`
					}
					if json.Unmarshal(gc.Spec, &ts) == nil {
						for _, node := range ts.Nodes {
							extractDatasetFromSpec(node.Spec, refs)
						}
					}
				}
			}
		}
	case "LayoutCard":
		var cs struct {
			Children []json.RawMessage `json:"children"`
		}
		if json.Unmarshal(child.Spec, &cs) == nil {
			for _, grandchild := range cs.Children {
				collectDatasourceRefsFromLayoutChild(grandchild, refs)
			}
		}
	default:
		extractDatasetFromSpec(child.Spec, refs)
	}
}

// extractDatasetFromSpec parses a component spec JSON and adds any $-prefixed dataset refs,
// also those of totals and of the components in a SmallMultiple.
func extractDatasetFromSpec(raw json.RawMessage, refs map[string]bool) {
	if raw == nil {
		return
	}
	var p struct {
		Dataset    spec.DatasetList `json:"dataset"`
		SumDataset spec.DatasetList `json:"sumDataset"`
		Totals     struct {
			Dataset spec.DatasetList `json:"dataset"`
		} `json:"totals"`
		Base struct {
			Spec json.RawMessage `json:"spec"`
		} `json:"base"`
		Panels struct {
			Items []struct {
				Spec json.RawMessage `json:"spec"`
			} `json:"items"`
		} `json:"panels"`
	}
	_ = json.Unmarshal(raw, &p) //nolint:errcheck // a field of a plugin kind can have another type, the others count
	for _, list := range []spec.DatasetList{p.Dataset, p.SumDataset, p.Totals.Dataset} {
		addDatasourceRefs(list, refs)
	}
	extractDatasetFromSpec(p.Base.Spec, refs)
	for _, item := range p.Panels.Items {
		extractDatasetFromSpec(item.Spec, refs)
	}
}

// addDatasourceRefs extracts $-prefixed dataset references from a DatasetList
// and adds them (without the $ prefix) to the refs map.
func addDatasourceRefs(dl spec.DatasetList, refs map[string]bool) {
	for _, s := range dl.Strings() {
		if strings.HasPrefix(s, "$") {
			refs[s[1:]] = true
		}
	}
}

// filterDatasourcesByRefs returns only datasource results whose names appear in the referenced set.
// If referenced is empty, returns nil (no datasources needed).
func filterDatasourcesByRefs(results []datasource.Result, referenced map[string]bool) []datasource.Result {
	if len(referenced) == 0 {
		return nil
	}
	var filtered []datasource.Result
	for _, res := range results {
		if referenced[res.Name] {
			filtered = append(filtered, res)
		}
	}
	return filtered
}

// keepBoundData returns the results the rendered components bind.
func keepBoundData(refs map[string]bool, sets []dataset.Result, sources []datasource.Result) (keptSets []dataset.Result, keptSources []datasource.Result) {
	for _, r := range sets {
		if (Uses{Data: refs}).BindsDataSet(r.Name) {
			keptSets = append(keptSets, r)
		}
	}
	for _, r := range sources {
		if refs["$"+r.Name] {
			keptSources = append(keptSources, r)
		}
	}
	return keptSets, keptSources
}

// renderDatasources generates bn-datasource elements for collected data.
//
// In DataModeInline, payload bodies are gzip+base64 inlined into the element
// (raw="false" indicates compressed content).
//
// In DataModeURL, src and the body are a URL pointing at httpserver.Server (absolute
// when dataBaseURL is non-empty, otherwise a same-origin path starting with
// "/__bino/data/…"). The returned EmittedData entries must be registered on
// the server with PutDatasource(name, hash, body) before the HTML is served.
//
// dataMode "" is treated as DataModeInline.
//
// Duplicate names (which can happen when manifests define multiple
// constraint-gated variants and the caller didn't filter them) collapse to a
// single element - last definition wins, matching DuckDB cache write order.
// In url mode the duplicate would otherwise race in the browser:
// disconnectedCallback on one instance drops the AlaSQL table and aborts the
// in-flight fetch of the other.
func renderDatasources(results []datasource.Result, dataMode, dataBaseURL string) ([]string, []EmittedData) {
	if len(results) == 0 {
		return nil, nil
	}
	results = dedupeDatasourceResultsByName(results)
	useURL := dataMode == DataModeURL
	segments := make([]string, 0, len(results))
	var emitted []EmittedData
	if useURL {
		emitted = make([]EmittedData, 0, len(results))
	}
	for _, res := range results {
		var b strings.Builder
		b.WriteString("<bn-datasource")
		writeAttr(&b, "name", res.Name)
		if useURL {
			hash := ContentHash(res.Data)
			dataURL := buildDataURL(dataBaseURL, EmittedKindDatasource, res.Name, hash)
			writeAttr(&b, "src", dataURL)
			b.WriteString(">")
			// Engines before v1.0.0-next.28 fetch the body, later ones read src and ignore it.
			// Drop the body copy when the supported engine range starts at next.28 or later.
			b.WriteString(html.EscapeString(dataURL))
			b.WriteString("</bn-datasource>")
			emitted = append(emitted, EmittedData{
				Kind: EmittedKindDatasource,
				Name: res.Name,
				Hash: hash,
				Body: res.Data,
			})
		} else {
			writeAttr(&b, "raw", "false")
			b.WriteString(">")
			compressed, err := CompressContent(res.Data)
			if err != nil {
				// Fall back to plain JSON on compression failure.
				b.WriteString(html.EscapeString(string(res.Data)))
			} else {
				b.WriteString(compressed)
			}
			b.WriteString("</bn-datasource>")
		}
		segments = append(segments, b.String())
	}
	return segments, emitted
}

// renderDatasets generates bn-dataset elements for evaluated DataSet results.
// Each dataset is rendered with static="true" indicating pre-computed data.
// Mode semantics match renderDatasources, including duplicate-name dedup.
func renderDatasets(results []dataset.Result, dataMode, dataBaseURL string) ([]string, []EmittedData) {
	if len(results) == 0 {
		return nil, nil
	}
	results = dedupeDatasetResultsByName(results)
	useURL := dataMode == DataModeURL
	segments := make([]string, 0, len(results))
	var emitted []EmittedData
	if useURL {
		emitted = make([]EmittedData, 0, len(results))
	}
	for _, res := range results {
		var b strings.Builder
		b.WriteString("<bn-dataset")
		writeAttr(&b, "name", res.Name)
		writeAttr(&b, "static", "true")
		if useURL {
			hash := ContentHash(res.Data)
			dataURL := buildDataURL(dataBaseURL, EmittedKindDataset, res.Name, hash)
			writeAttr(&b, "src", dataURL)
			b.WriteString(">")
			// Engines before v1.0.0-next.28 fetch the body, later ones read src and ignore it.
			// Drop the body copy when the supported engine range starts at next.28 or later.
			b.WriteString(html.EscapeString(dataURL))
			b.WriteString("</bn-dataset>")
			emitted = append(emitted, EmittedData{
				Kind: EmittedKindDataset,
				Name: res.Name,
				Hash: hash,
				Body: res.Data,
			})
		} else {
			writeAttr(&b, "raw", "false")
			b.WriteString(">")
			compressed, err := CompressContent(res.Data)
			if err != nil {
				b.WriteString(html.EscapeString(string(res.Data)))
			} else {
				b.WriteString(compressed)
			}
			b.WriteString("</bn-dataset>")
		}
		segments = append(segments, b.String())
	}
	return segments, emitted
}

// buildDataURL composes the URL the template engine will fetch in url mode.
// When baseURL is empty, returns a same-origin path; otherwise an absolute URL.
// Path segments are escaped to allow names with spaces or special characters.
func buildDataURL(baseURL, kind, name, hash string) string {
	base := strings.TrimRight(baseURL, "/")
	return fmt.Sprintf("%s/__bino/data/%s/%s?hash=%s",
		base, kind, url.PathEscape(name), url.QueryEscape(hash))
}

// dedupeDatasetResultsByName collapses duplicate-name entries to the last
// occurrence, preserving the original ordering of unique names. Same-name
// duplicates can arise when a manifest defines multiple constraint-gated
// DataSet variants and the caller hasn't filtered them - every variant
// reaches dataset.Execute and every result reaches the renderer.
func dedupeDatasetResultsByName(results []dataset.Result) []dataset.Result {
	if len(results) <= 1 {
		return results
	}
	seen := make(map[string]int, len(results))
	out := make([]dataset.Result, 0, len(results))
	for _, r := range results {
		if idx, ok := seen[r.Name]; ok {
			out[idx] = r
			continue
		}
		seen[r.Name] = len(out)
		out = append(out, r)
	}
	return out
}

// dedupeDatasourceResultsByName mirrors dedupeDatasetResultsByName for
// datasource.Result.
func dedupeDatasourceResultsByName(results []datasource.Result) []datasource.Result {
	if len(results) <= 1 {
		return results
	}
	seen := make(map[string]int, len(results))
	out := make([]datasource.Result, 0, len(results))
	for _, r := range results {
		if idx, ok := seen[r.Name]; ok {
			out[idx] = r
			continue
		}
		seen[r.Name] = len(out)
		out = append(out, r)
	}
	return out
}

// renderInternationalizations generates bn-internationalization elements.
func renderInternationalizations(entries []internationalization) []string {
	if len(entries) == 0 {
		return nil
	}
	segments := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.value == "" {
			continue
		}
		var b strings.Builder
		b.WriteString("<bn-internationalization")
		writeAttr(&b, "code", entry.code)
		writeAttr(&b, "namespace", entry.namespace)
		b.WriteString(">")
		b.WriteString(html.EscapeString(entry.value))
		b.WriteString("</bn-internationalization>")
		segments = append(segments, b.String())
	}
	return segments
}

// renderComponentStyles generates bn-component-style elements.
func renderComponentStyles(styles []componentStyle) []string {
	if len(styles) == 0 {
		return nil
	}
	segments := make([]string, 0, len(styles))
	for _, style := range styles {
		if style.value == "" {
			continue
		}
		var b strings.Builder
		b.WriteString("<bn-component-style")
		writeAttr(&b, "name", style.name)
		b.WriteString(">")
		b.WriteString(html.EscapeString(style.value))
		b.WriteString("</bn-component-style>")
		segments = append(segments, b.String())
	}
	return segments
}

// renderRuleSets generates bn-ruleset elements.
func renderRuleSets(sets []ruleSet) []string {
	if len(sets) == 0 {
		return nil
	}
	segments := make([]string, 0, len(sets))
	for _, set := range sets {
		if set.value == "" {
			continue
		}
		var b strings.Builder
		b.WriteString("<bn-ruleset")
		writeAttr(&b, "name", set.name)
		b.WriteString(">")
		b.WriteString(html.EscapeString(set.value))
		b.WriteString("</bn-ruleset>")
		segments = append(segments, b.String())
	}
	return segments
}

// renderScalingGroups generates bn-scaling-group elements.
func renderScalingGroups(groups []scalingGroup) []string {
	if len(groups) == 0 {
		return nil
	}
	segments := make([]string, 0, len(groups))
	for _, group := range groups {
		var b strings.Builder
		b.WriteString("<bn-scaling-group")
		writeAttr(&b, "name", group.name)
		writeAttr(&b, "value", fmt.Sprintf("%g", group.value))
		b.WriteString("></bn-scaling-group>")
		segments = append(segments, b.String())
	}
	return segments
}

// renderAssetComponents generates bn-asset elements for file assets.
func renderAssetComponents(assets []assetComponent) []string {
	if len(assets) == 0 {
		return nil
	}
	segments := make([]string, 0, len(assets))
	for _, asset := range assets {
		if asset.value == "" {
			continue
		}
		var b strings.Builder
		b.WriteString("<bn-asset")
		writeAttr(&b, "name", asset.name)
		b.WriteString(">")
		b.WriteString(html.EscapeString(asset.value))
		b.WriteString("</bn-asset>")
		segments = append(segments, b.String())
	}
	return segments
}

// renderFontLinks generates <link> elements for font assets.
func renderFontLinks(fonts []fontAsset) string {
	if len(fonts) == 0 {
		return ""
	}
	var b strings.Builder
	for _, font := range fonts {
		b.WriteString("  <link rel='stylesheet'")
		writeAttr(&b, "href", font.href)
		if font.mediaType != "" {
			writeAttr(&b, "type", font.mediaType)
		}
		b.WriteString(">")
		b.WriteByte('\n')
	}
	return b.String()
}

// renderLayoutPage renders a LayoutPage document as HTML.
// docName is the metadata.name of the LayoutPage document, used to add a
// data-bino-page attribute for preview identification.
// targetFormat and targetOrientation are the artifact-level defaults used when
// the LayoutPage does not explicitly set pageFormat or pageOrientation.
func renderLayoutPage(raw json.RawMessage, docName string, targetFormat string, targetOrientation string, rc *renderCtx) (htmlOut string, matched bool, err error) {
	var payload struct {
		Spec layoutPageSpec `json:"spec"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", false, err
	}

	if !layoutPageMatchesFormat(payload.Spec.PageFormat, targetFormat) {
		rc.recordSkippedPage(docName, SkipFormatMismatch)
		return "", false, nil
	}

	// Apply artifact-level defaults so the HTML attributes are always present.
	// The template engine CSS requires both page-format and page-orientation
	// to apply correct sizing and @page rules.
	if payload.Spec.PageFormat == "" {
		if targetFormat != "" && isPageLayoutFormat(targetFormat) {
			payload.Spec.PageFormat = targetFormat
		} else {
			payload.Spec.PageFormat = defaultLayoutPageFormat
		}
	}
	if payload.Spec.PageOrientation == "" {
		if targetOrientation != "" {
			payload.Spec.PageOrientation = targetOrientation
		} else {
			payload.Spec.PageOrientation = "landscape"
		}
	}
	// Inherit the artefact-level style when the page doesn't set its own.
	if payload.Spec.SelectedStyle == "" {
		payload.Spec.SelectedStyle = rc.inheritedStyle
	}
	// Every style is merged on top of _default, so each page uses it.
	used := append(usedAssets(payload.Spec.MessageImage, payload.Spec.MessageText),
		"ComponentStyle:_default", "ComponentStyle:"+payload.Spec.SelectedStyle, "RuleSet:"+payload.Spec.Ruleset)
	if err := rc.checkDecided(used...); err != nil {
		return "", false, err
	}
	if err := rc.checkDecidedTitle("", payload.Spec.TitleBusinessUnit, payload.Spec.TitleScenarios, payload.Spec.TitleVariances); err != nil {
		return "", false, err
	}
	if rc.facts != nil {
		c := *rc
		c.factScope = rc.recordPage(docName, raw, payload.Spec)
		rc = &c
	}

	htmlOut, err = renderLayoutContainer("bn-layout-page", payload.Spec, docName, rc)
	if err != nil {
		return "", false, err
	}
	return htmlOut, true, nil
}

// renderLayoutContainer renders a layout container (page or card) as HTML.
// docName is written as data-bino-page attribute when non-empty (for preview page identification).
func renderLayoutContainer(tag string, pageSpec layoutPageSpec, docName string, rc *renderCtx) (string, error) {
	var b strings.Builder
	b.WriteString("<")
	b.WriteString(tag)
	if docName != "" {
		writeAttr(&b, "data-bino-page", docName)
	}
	pageSpec.writeAttrs(&b, rc.assetURLs, rc.basePath)
	b.WriteString(">\n")

	// Filter children by constraints
	filteredChildren, err := filterChildrenByConstraints(pageSpec.Children, rc)
	if err != nil {
		return "", err
	}

	// Children inherit the page's effective style as their default.
	childRC := rc.withInheritedStyle(pageSpec.SelectedStyle)
	childRC = childRC.withAnnotationPage()

	slotIdx := 0
	for _, child := range filteredChildren {
		childHTML, skip, err := renderLayoutChild(child, childRC)
		if err != nil {
			return "", err
		}
		if skip {
			continue
		}
		// Build slot div with source location attributes for click-to-source in preview
		fmt.Fprintf(&b, "  <div slot='slot-%d' style='flex: 1 1 0%%; height: 100%%;'", slotIdx)
		writeSourceAttrs(&b, child)
		childRC.writeSourceLocationAttrs(&b, child)
		childRC.writeAnnotationTarget(&b, child)
		b.WriteString(">\n")
		b.WriteString(childHTML)
		b.WriteString("\n  </div>\n")
		slotIdx++
	}
	out, err := childRC.finishAnnotationPage(&b, pageSpec.SelectedStyle)
	if err != nil {
		return "", err
	}
	out += "</" + tag + ">"
	return out, nil
}

// renderLayoutCardContainer renders a LayoutCard container as HTML.
func renderLayoutCardContainer(cardSpec layoutCardSpec, rc *renderCtx) (string, error) {
	if err := rc.checkDecidedTitle(cardSpec.TitleImage, cardSpec.TitleBusinessUnit, cardSpec.TitleScenarios, cardSpec.TitleVariances); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("<bn-layout-card")
	cardSpec.writeAttrs(&b, rc.assetURLs, rc.basePath)
	b.WriteString(">\n")

	// Filter children by constraints
	filteredChildren, err := filterChildrenByConstraints(cardSpec.Children, rc)
	if err != nil {
		return "", err
	}

	// Children inherit the card's effective style as their default.
	childRC := rc.withInheritedStyle(cardSpec.SelectedStyle)
	panelCard, panelTarget := rc.panelCard, rc.panelTarget
	if panelCard {
		c := *childRC
		c.panelCard, c.panelTarget = false, ""
		childRC = &c
	}

	slotIdx := 0
	for _, child := range filteredChildren {
		childHTML, skip, err := renderLayoutChild(child, childRC)
		if err != nil {
			return "", err
		}
		if skip {
			continue
		}
		// Build slot div with source location attributes for click-to-source in preview
		fmt.Fprintf(&b, "  <div slot='card-slot-%d' style='flex: 1 1 0%%; height: 100%%;'", slotIdx)
		if !panelCard {
			writeSourceAttrs(&b, child)
			childRC.writeSourceLocationAttrs(&b, child)
			childRC.writeAnnotationTarget(&b, child)
		} else {
			writeAttr(&b, "data-bino-annotation-target", panelTarget)
		}
		b.WriteString(">\n")
		b.WriteString(childHTML)
		b.WriteString("\n  </div>\n")
		slotIdx++
	}
	b.WriteString("</bn-layout-card>")
	return b.String(), nil
}

// filterChildrenByConstraints filters layout children based on their metadata.constraints.
func filterChildrenByConstraints(children []layoutChild, rc *renderCtx) ([]layoutChild, error) {
	if rc == nil || rc.constraintCtx == nil {
		return children, nil
	}

	result := make([]layoutChild, 0, len(children))
	for _, child := range children {
		match, err := childPassesConstraints(child.Kind, child.Metadata, rc)
		if err != nil {
			return nil, err
		}
		if match {
			result = append(result, child)
		}
	}

	return result, nil
}

// childPassesConstraints reports whether a page, card or Grid child's own
// metadata.constraints match. Without a constraint context every child passes.
func childPassesConstraints(kind string, meta layoutChildMeta, rc *renderCtx) (bool, error) {
	if rc == nil || rc.constraintCtx == nil || len(meta.Constraints) == 0 {
		return true, nil
	}
	// Parse constraints (supports both string and structured formats)
	constraints, err := spec.ParseMixedConstraints(meta.Constraints)
	if err != nil && rc.constraintCtx.KeepUnknown {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("invalid constraint in child %q: %w", meta.Name, err)
	}
	return spec.EvaluateParsedConstraintsWithContext(constraints, rc.constraintCtx, kind, meta.Name)
}

// builtinLayoutChildKinds lists the child kinds rendered by renderLayoutChild
// itself (as opposed to plugin kinds), which all support selectedStyle.
var builtinLayoutChildKinds = map[string]bool{
	"Text": true, "Table": true, "ChartStructure": true, "ChartTime": true,
	"ChartScatter": true, "ChartBubble": true, "ChartBullet": true,
	"Tree": true, "LayoutCard": true, "Grid": true, "SmallMultiple": true, "Image": true,
	"AnnotationList": true,
}

// renderLayoutChild renders a child component within a layout.
// Returns (html, skip, error) where skip=true means the child should be skipped (missing ref).
func renderLayoutChild(child layoutChild, rc *renderCtx) (htmlOut string, skip bool, err error) {
	defer func() { err = rc.skipBroken(err) }()
	// A list needs no spec: without one it shows all annotations of the page.
	if child.Kind == "AnnotationList" && child.Ref == "" && len(child.Spec) == 0 {
		child.Spec = json.RawMessage("{}")
	}
	// Resolve ref to get effective spec (base from referenced doc + overrides).
	effectiveSpec, err := resolveChildSpec(child, rc)
	if err != nil {
		return "", false, err
	}
	// If ref resolution returned nil (missing ref), skip this child.
	if effectiveSpec == nil {
		return "", true, nil
	}

	// Inject the inherited style as a default; plugin kinds are excluded because
	// their specs are validated by the plugin and may reject unknown fields.
	if builtinLayoutChildKinds[child.Kind] {
		effectiveSpec, err = applyInheritedStyle(effectiveSpec, rc.inheritedStyle)
		if err != nil {
			return "", false, fmt.Errorf("apply inherited style to %s child: %w", child.Kind, err)
		}
		effectiveSpec, err = applyDatasetDefaults(effectiveSpec, child.Kind, child.Metadata.Name, rc)
		if err != nil {
			return "", false, fmt.Errorf("apply dataset defaults to %s child: %w", child.Kind, err)
		}
	}
	if err := CheckOneDataset(child.Kind, cmp.Or(child.Ref, child.Metadata.Name), effectiveSpec); err != nil {
		return "", false, err
	}
	if err := rc.recordDataRefs(child.Kind, effectiveSpec); err != nil {
		return "", false, err
	}
	rc.recordComponent(child.Kind, child.Ref, child.Metadata.Name, effectiveSpec, placeChild)
	rc.noteAnnotationSpec(child, effectiveSpec)
	rc = rc.withRefSourceDoc(child)

	var component string
	switch child.Kind {
	case "AnnotationList":
		var s schema.AnnotationListSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render annotation list child: %w", err)
		}
		component = rc.annotationListPlaceholder(s)
	case "Text":
		var s textSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render text child: %w", err)
		}
		component = renderTextComponent(s, rc.assetURLs, rc.basePath)
	case "Table":
		var s tableSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render table child: %w", err)
		}
		rc.checkCategoryIntervalPosition(child.Metadata.Name, s)
		component = renderTableComponent(s)
	case "ChartStructure":
		var s chartStructureSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render chart structure child: %w", err)
		}
		component = renderChartStructureComponent(s)
	case "ChartTime":
		var s chartTimeSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render chart time child: %w", err)
		}
		component = renderChartTimeComponent(s)
	case "ChartScatter":
		var s chartScatterSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render chart scatter child: %w", err)
		}
		component = renderChartScatterComponent(s)
	case "ChartBubble":
		var s chartBubbleSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render chart bubble child: %w", err)
		}
		component = renderChartBubbleComponent(s)
	case "ChartBullet":
		var s chartBulletSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render chart bullet child: %w", err)
		}
		component = renderChartBulletComponent(s)
	case "Tree":
		var s treeSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render tree child: %w", err)
		}
		htmlOut, err := renderTreeComponent(s, rc.forGrid())
		if err != nil {
			return "", false, fmt.Errorf("render tree child: %w", err)
		}
		component = htmlOut
	case "LayoutCard":
		var s layoutCardSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render layout card child: %w", err)
		}
		htmlOut, err := renderLayoutCardContainer(s, rc.withFactContainer(effectiveSpec))
		if err != nil {
			return "", false, err
		}
		component = htmlOut
	case "Grid":
		var s gridSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render grid child: %w", err)
		}
		htmlOut, err := renderGridComponent(s, rc.forGrid())
		if err != nil {
			return "", false, fmt.Errorf("render grid child: %w", err)
		}
		component = htmlOut
	case "SmallMultiple":
		var s smallMultipleSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render small multiple child: %w", err)
		}
		name := child.Ref
		if name == "" {
			name = child.Metadata.Name
		}
		htmlOut, err := renderSmallMultipleComponent(s, name, rc.forSmallMultiple().withoutFacts())
		if err != nil {
			return "", false, fmt.Errorf("render small multiple child: %w", err)
		}
		component = htmlOut
	case "Image":
		var s imageSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", false, fmt.Errorf("render image child: %w", err)
		}
		component = renderImageComponent(s, rc.basePath)
	default:
		name := child.Ref
		if name == "" {
			name = child.Metadata.Name
		}
		htmlOut, err := rc.renderPluginComponent(child.Kind, name, effectiveSpec, "child")
		if err != nil {
			return "", false, err
		}
		component = htmlOut
	}

	return indentBlock(component, 4), false, nil
}

// resolveChildSpec resolves a layout child's effective spec via the shared
// ref package. Skips (constraint-filtered or optional-and-missing) return
// (nil, nil).
func resolveChildSpec(child layoutChild, rc *renderCtx) (json.RawMessage, error) {
	if child.Ref == "" {
		return child.Spec, nil
	}
	if rc == nil {
		return nil, fmt.Errorf("ref %q cannot be resolved without render context", child.Ref)
	}
	res, err := ref.Resolve(ref.Ref{
		Kind:     child.Kind,
		Name:     child.Ref,
		Spec:     child.Spec,
		Optional: child.Optional,
		Params:   child.Params,
	}, rc.refOptions())
	if err != nil || res.Skipped {
		return nil, err
	}
	return res.Spec, nil
}

// refOptions builds the shared resolution context for this render.
func (rc *renderCtx) refOptions() ref.Options {
	opt := ref.Options{
		Index:       rc.docIndex,
		GlobalIndex: rc.globalIndex,
		Undecided:   rc.undecided,
		IsPage:      rc.isLayoutPage,
		Log:         logx.FromContext(rc.ctx).Channel("render"),
	}
	if rc.uses != nil {
		opt.Found = func(doc config.Document) { rc.uses.Docs = append(rc.uses.Docs, doc) }
	}
	return opt
}

// isLayoutPage reports whether name identifies a LayoutPage document -
// referencing one as a child is explicitly disallowed.
func (rc *renderCtx) isLayoutPage(name string) bool {
	for _, doc := range rc.docs {
		if doc.Kind == "LayoutPage" && doc.Name == name {
			return true
		}
	}
	return false
}

// renderTextComponent renders a Text component as HTML.
func renderTextComponent(s textSpec, assetURLs map[string]string, basePath string) string {
	var b strings.Builder
	b.WriteString("<bn-text")
	writeAttr(&b, "value", AddBasePathToHTML(basePath, renderMarkdown(s.Value, assetURLs)))
	if value := s.Dataset.Join(","); value != "" {
		writeAttr(&b, "datasets", value)
	}
	writeAttr(&b, "scale", s.Scale.String())
	writeAttr(&b, "i18n-namespace", s.I18nNamespace)
	writeAttr(&b, "selected-style", s.SelectedStyle)
	b.WriteString("></bn-text>")
	return b.String()
}

// renderMarkdown converts a Markdown string to HTML.
// If the input contains no Markdown syntax, the output is the text
// wrapped in a <p> tag by goldmark.
// When assetURLs is non-nil, asset: image references are resolved.
func renderMarkdown(s string, assetURLs map[string]string) string {
	if s == "" {
		return ""
	}
	opts := []goldmark.Option{
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(goldmarkhtml.WithUnsafe()),
	}
	if len(assetURLs) > 0 {
		opts = append(opts, goldmark.WithExtensions(NewAssetExtension(assetURLs)))
	}
	md := goldmark.New(opts...)
	var buf bytes.Buffer
	if err := md.Convert([]byte(s), &buf); err != nil {
		return s
	}
	return strings.TrimSpace(buf.String())
}

// Markdown converts a text that stands outside of a report page like the value
// of a Text.
func Markdown(s string, assetURLs map[string]string) string {
	return renderMarkdown(s, assetURLs)
}

// renderInlineMarkdown converts a short Markdown string (the page message, the
// title business unit) to HTML.
//
// Unlike renderMarkdown it recognizes inline constructs only: emphasis, code
// spans, links, raw inline HTML such as <br />, and strikethrough. Block
// constructs stay literal, because these fields hold values like
// "1. Quartal 2024" or "# 1 Vertrieb" that must not turn into a list or a
// heading. A single paragraph is unwrapped so the result stays inline; a value
// without any markup therefore comes back unchanged.
func renderInlineMarkdown(s string, assetURLs map[string]string) string {
	if s == "" {
		return ""
	}
	opts := []goldmark.Option{
		goldmark.WithParser(newInlineParser()),
		goldmark.WithExtensions(extension.Strikethrough),
		goldmark.WithRendererOptions(goldmarkhtml.WithUnsafe()),
	}
	if len(assetURLs) > 0 {
		opts = append(opts, goldmark.WithExtensions(NewAssetExtension(assetURLs)))
	}
	md := goldmark.New(opts...)

	source := []byte(s)
	doc := md.Parser().Parse(text.NewReader(source))
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, source, doc); err != nil {
		return s
	}
	out := strings.TrimSpace(buf.String())

	// A lone paragraph carries no meaning of its own here, and unwrapping it
	// keeps plain values byte-identical.
	if doc.ChildCount() == 1 && doc.FirstChild().Kind() == ast.KindParagraph {
		out = strings.TrimSuffix(strings.TrimPrefix(out, "<p>"), "</p>")
	}
	return out
}

// newInlineParser builds a goldmark parser whose only block parser is the
// paragraph parser, which makes headings, lists, tables, block quotes,
// thematic breaks and code blocks unrepresentable.
func newInlineParser() parser.Parser {
	return parser.NewParser(
		parser.WithBlockParsers(util.Prioritized(parser.NewParagraphParser(), 1000)),
		parser.WithInlineParsers(
			util.Prioritized(parser.NewCodeSpanParser(), 100),
			util.Prioritized(parser.NewLinkParser(), 200),
			util.Prioritized(parser.NewAutoLinkParser(), 300),
			util.Prioritized(parser.NewRawHTMLParser(), 400),
			util.Prioritized(parser.NewEmphasisParser(), 500),
		),
		parser.WithParagraphTransformers(),
	)
}

// renderChartStructureComponent renders a ChartStructure component as HTML.
func renderChartStructureComponent(s chartStructureSpec) string {
	var b strings.Builder
	b.WriteString("<bn-chart-structure")
	s.writeAttrs(&b)
	b.WriteString("></bn-chart-structure>")
	return b.String()
}

// renderChartTimeComponent renders a ChartTime component as HTML.
func renderChartTimeComponent(s chartTimeSpec) string {
	var b strings.Builder
	b.WriteString("<bn-chart-time")
	s.writeAttrs(&b)
	b.WriteString("></bn-chart-time>")
	return b.String()
}

// renderChartScatterComponent renders a ChartScatter component as HTML.
func renderChartScatterComponent(s chartScatterSpec) string {
	var b strings.Builder
	b.WriteString("<bn-chart-scatter")
	s.writeAttrs(&b)
	b.WriteString("></bn-chart-scatter>")
	return b.String()
}

// renderChartBubbleComponent renders a ChartBubble component as HTML.
func renderChartBubbleComponent(s chartBubbleSpec) string {
	var b strings.Builder
	b.WriteString("<bn-chart-bubble")
	s.writeAttrs(&b)
	b.WriteString("></bn-chart-bubble>")
	return b.String()
}

// renderChartBulletComponent renders a ChartBullet component as HTML.
func renderChartBulletComponent(s chartBulletSpec) string {
	var b strings.Builder
	b.WriteString("<bn-chart-bullet")
	s.writeAttrs(&b)
	b.WriteString("></bn-chart-bullet>")
	return b.String()
}

// renderTreeComponent renders a Tree component as HTML.
// Tree charts use slotted content for nodes, so we render node slots inside the element.
// Each node can contain a Label, Table, ChartStructure, ChartTime, ChartScatter, ChartBubble, ChartBullet, Image, LayoutCard or plugin component.
func renderTreeComponent(s treeSpec, rc *renderCtx) (string, error) {
	var b strings.Builder
	b.WriteString("<bn-tree")
	s.writeAttrs(&b)
	b.WriteString(">")

	// Nodes inherit the tree's effective style as their default.
	nodeRC := rc.withInheritedStyle(s.SelectedStyle)

	// Render node content as slotted elements
	for _, node := range s.Nodes {
		nodeContent, err := renderTreeNode(node, nodeRC)
		if err != nil {
			return "", fmt.Errorf("render tree node %q: %w", node.ID, err)
		}
		if nodeContent == "" {
			continue // Skip nodes that couldn't be rendered (e.g., filtered refs)
		}
		b.WriteString("\n  <div slot='")
		b.WriteString(html.EscapeString(node.ID))
		b.WriteString("'")
		writeComponentID(&b, node.Kind, node.Ref, "")
		writeAttr(&b, "data-bino-annotation-target", rc.treeAnnotationTarget(node))
		if rc.gridTargets && treeNodeTargetKey(node) != "" {
			writeTargetAttrs(&b, node.Kind, node.Ref)
		}
		b.WriteString(">")
		b.WriteString(nodeContent)
		b.WriteString("</div>")
	}
	if len(s.Nodes) > 0 {
		b.WriteString("\n")
	}
	b.WriteString("</bn-tree>")
	return b.String(), nil
}

// renderTreeNode renders a single node in a tree chart.
// It handles Label, Table, ChartStructure, ChartTime, ChartScatter, ChartBubble, ChartBullet, Image, LayoutCard and plugin component kinds with ref or inline spec.
func renderTreeNode(node treeNode, rc *renderCtx) (htmlOut string, err error) {
	defer func() { err = rc.skipBroken(err) }()
	// Resolve spec (handle ref if present)
	effectiveSpec, err := resolveTreeNodeSpec(node, rc)
	if err != nil {
		return "", err
	}
	if effectiveSpec == nil {
		return "", nil // Ref was filtered, skip this node
	}

	// Inject the inherited style as a default; the node's own selectedStyle wins.
	// Plugin kinds are excluded: their specs may reject unknown fields.
	if node.Kind == "Label" || builtinLayoutChildKinds[node.Kind] {
		effectiveSpec, err = applyInheritedStyle(effectiveSpec, rc.inheritedStyle)
		if err != nil {
			return "", fmt.Errorf("apply inherited style to %s node: %w", node.Kind, err)
		}
	}
	effectiveSpec, err = applyDatasetDefaults(effectiveSpec, node.Kind, node.ID, rc)
	if err != nil {
		return "", fmt.Errorf("apply dataset defaults to %s node: %w", node.Kind, err)
	}
	if err := CheckOneDataset(node.Kind, node.ID, effectiveSpec); err != nil {
		return "", err
	}
	if err := rc.recordDataRefs(node.Kind, effectiveSpec); err != nil {
		return "", err
	}
	rc.recordComponent(node.Kind, node.Ref, node.ID, effectiveSpec, placeTree)
	rc.noteTreeAnnotationSpec(node, effectiveSpec)

	switch node.Kind {
	case "Label":
		var s treeLabelSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal label spec: %w", err)
		}
		return renderTreeLabelComponent(s, rc.basePath), nil
	case "Table":
		var s tableSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal table spec: %w", err)
		}
		rc.checkCategoryIntervalPosition(node.ID, s)
		return renderTableComponent(s), nil
	case "ChartStructure":
		var s chartStructureSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart structure spec: %w", err)
		}
		return renderChartStructureComponent(s), nil
	case "ChartTime":
		var s chartTimeSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart time spec: %w", err)
		}
		return renderChartTimeComponent(s), nil
	case "ChartScatter":
		var s chartScatterSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart scatter spec: %w", err)
		}
		return renderChartScatterComponent(s), nil
	case "ChartBubble":
		var s chartBubbleSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart bubble spec: %w", err)
		}
		return renderChartBubbleComponent(s), nil
	case "ChartBullet":
		var s chartBulletSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart bullet spec: %w", err)
		}
		return renderChartBulletComponent(s), nil
	case "Image":
		var s imageSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal image spec: %w", err)
		}
		return renderImageComponent(s, rc.basePath), nil
	case "LayoutCard":
		var s layoutCardSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal layout card spec: %w", err)
		}
		return renderLayoutCardContainer(s, rc.withoutAnnotationPage().withFactContainer(effectiveSpec))
	default:
		// Tree nodes have no metadata; the id is a slot id, not a name.
		return rc.renderPluginComponent(node.Kind, node.Ref, effectiveSpec, "tree node")
	}
}

// resolveTreeNodeSpec resolves the effective spec for a tree node via the
// shared ref package. Label nodes are inline-only and pass through.
func resolveTreeNodeSpec(node treeNode, rc *renderCtx) (json.RawMessage, error) {
	// Label kind doesn't support refs (inline only)
	if node.Kind == "Label" {
		return node.Spec, nil
	}
	if node.Ref == "" {
		return node.Spec, nil
	}
	if rc == nil {
		return nil, fmt.Errorf("ref %q cannot be resolved without render context", node.Ref)
	}
	res, err := ref.Resolve(ref.Ref{
		Kind:     node.Kind,
		Name:     node.Ref,
		Spec:     node.Spec,
		Optional: node.Optional,
		Params:   node.Params,
	}, rc.refOptions())
	if err != nil || res.Skipped {
		return nil, err
	}
	return res.Spec, nil
}

// renderTreeLabelComponent renders a Label component for tree nodes.
func renderTreeLabelComponent(s treeLabelSpec, basePath string) string {
	var b strings.Builder
	b.WriteString("<bn-text")
	writeAttr(&b, "value", AddBasePathToHTML(basePath, s.Value))
	if value := s.Dataset.Join(","); value != "" {
		writeAttr(&b, "datasets", value)
	}
	writeAttr(&b, "scale", s.Scale.String())
	writeAttr(&b, "selected-style", s.SelectedStyle)
	b.WriteString("></bn-text>")
	return b.String()
}

// renderTableComponent renders a Table component as HTML.
func renderTableComponent(s tableSpec) string {
	var b strings.Builder
	b.WriteString("<bn-table")
	s.writeAttrs(&b)
	b.WriteString("></bn-table>")
	return b.String()
}

// renderImageComponent renders an Image component as HTML.
func renderImageComponent(s imageSpec, basePath string) string {
	s.Source = AddBasePath(basePath, s.Source)
	var b strings.Builder
	b.WriteString("<bn-image")
	s.writeAttrs(&b)
	b.WriteString("></bn-image>")
	return b.String()
}

// renderGridComponent renders a Grid component as HTML.
// Grid uses slotted content for children, with slot names following the pattern "{row-id}-{column-id}".
func renderGridComponent(s gridSpec, rc *renderCtx) (string, error) {
	// Cells inherit the grid's effective style as their default.
	childRC := rc.withInheritedStyle(s.SelectedStyle)

	// Render the children first: a child that renders nothing (its own
	// constraints, a missing optional ref, a ref that constraints filter out) takes no position, so
	// its span must not hide another child.
	rendered := make([]gridChild, 0, len(s.Children))
	contents := make([]string, 0, len(s.Children))
	// factSpans are the recorded components of each rendered child.
	factSpans := make([][2]int, 0, len(s.Children))
	for _, child := range s.Children {
		match, err := childPassesConstraints(child.Kind, child.Metadata, rc)
		if err != nil {
			return "", err
		}
		if !match {
			continue
		}
		mark := rc.factMark()
		childContent, err := renderGridChild(child, childRC)
		if err != nil {
			return "", fmt.Errorf("render grid child %s-%s: %w", child.Row, child.Column, err)
		}
		if childContent == "" {
			continue // Skip children that couldn't be rendered (e.g., filtered refs)
		}
		rendered = append(rendered, child)
		contents = append(contents, childContent)
		factSpans = append(factSpans, [2]int{mark, rc.factMark()})
	}
	placed := s
	placed.Children = rendered
	covered, _ := gridSpanLayout(placed)
	for i := len(rendered) - 1; i >= 0; i-- {
		if _, ok := covered[i]; ok {
			rc.dropComponents(factSpans[i][0], factSpans[i][1])
		}
	}

	var cells strings.Builder
	shown := make([]gridChild, 0, len(rendered))
	for i, child := range rendered {
		if by, ok := covered[i]; ok {
			// bn-grid draws no cell there; lint reports it as grid-cell-span
			rc.warn(fmt.Sprintf("Grid: the child in row %s, column %s is not shown: the span of the child in row %s, column %s covers its position",
				child.Row, child.Column, rendered[by].Row, rendered[by].Column))
			continue
		}
		shown = append(shown, child)
		cells.WriteString("\n  <div slot='")
		cells.WriteString(html.EscapeString(gridSlotName(child)))
		cells.WriteString("'")
		child.writeCellAttrs(&cells)
		writeAttr(&cells, "data-bino-panel", child.panel)
		if child.panel == "" {
			writeComponentID(&cells, child.Kind, child.Ref, child.Metadata.Name)
		}
		if child.Kind != "LayoutCard" {
			target := child.annotationTarget
			if target == "" {
				target = rc.gridAnnotationTarget(child)
			}
			writeAttr(&cells, "data-bino-annotation-target", target)
			if childRC.gridTargets {
				name := child.Ref
				if name == "" {
					name = child.Metadata.Name
				}
				writeTargetAttrs(&cells, child.Kind, name)
			}
		}
		cells.WriteString(">")
		cells.WriteString(contents[i])
		cells.WriteString("</div>")
	}

	var b strings.Builder
	b.WriteString("<bn-grid")
	attrs := s
	attrs.Children = shown // a skipped cell gets no caption
	attrs.writeAttrs(&b)
	b.WriteString(">")
	b.WriteString(cells.String())
	if len(s.Children) > 0 {
		b.WriteString("\n")
	}
	b.WriteString("</bn-grid>")
	return b.String(), nil
}

// renderGridChild renders a single child (cell) in a grid.
// It handles Text, Table, ChartStructure, ChartTime, ChartScatter, ChartBubble, ChartBullet, Tree, Image and plugin component kinds with ref or inline spec.
func renderGridChild(child gridChild, rc *renderCtx) (htmlOut string, err error) {
	defer func() { err = rc.skipBroken(err) }()
	// Resolve spec (handle ref if present)
	effectiveSpec, err := resolveGridChildSpec(child, rc)
	if err != nil {
		return "", err
	}
	if effectiveSpec == nil {
		return "", nil // Ref was filtered or optional ref missing, skip this child
	}

	// Inject the inherited style as a default; the child's own selectedStyle wins.
	// Plugin kinds are excluded: their specs may reject unknown fields.
	if builtinLayoutChildKinds[child.Kind] {
		effectiveSpec, err = applyInheritedStyle(effectiveSpec, rc.inheritedStyle)
		if err != nil {
			return "", fmt.Errorf("apply inherited style to %s grid child: %w", child.Kind, err)
		}
	}
	effectiveSpec, err = applyDatasetDefaults(effectiveSpec, child.Kind, child.Metadata.Name, rc)
	if err != nil {
		return "", fmt.Errorf("apply dataset defaults to %s grid child: %w", child.Kind, err)
	}
	if err := CheckOneDataset(child.Kind, cmp.Or(child.Ref, child.Metadata.Name), effectiveSpec); err != nil {
		return "", err
	}
	if err := rc.recordDataRefs(child.Kind, effectiveSpec); err != nil {
		return "", err
	}
	rc.recordComponent(child.Kind, child.Ref, child.Metadata.Name, effectiveSpec, placeGrid)
	rc.noteGridAnnotationSpec(child, effectiveSpec)

	switch child.Kind {
	case "Text":
		var s textSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal text spec: %w", err)
		}
		return renderTextComponent(s, rc.assetURLs, rc.basePath), nil
	case "Table":
		var s tableSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal table spec: %w", err)
		}
		rc.checkCategoryIntervalPosition(child.Metadata.Name, s)
		return renderTableComponent(s), nil
	case "ChartStructure":
		var s chartStructureSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart structure spec: %w", err)
		}
		return renderChartStructureComponent(s), nil
	case "ChartTime":
		var s chartTimeSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart time spec: %w", err)
		}
		return renderChartTimeComponent(s), nil
	case "ChartScatter":
		var s chartScatterSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart scatter spec: %w", err)
		}
		return renderChartScatterComponent(s), nil
	case "ChartBubble":
		var s chartBubbleSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart bubble spec: %w", err)
		}
		return renderChartBubbleComponent(s), nil
	case "ChartBullet":
		var s chartBulletSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal chart bullet spec: %w", err)
		}
		return renderChartBulletComponent(s), nil
	case "Tree":
		var s treeSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal tree spec: %w", err)
		}
		return renderTreeComponent(s, rc)
	case "Image":
		var s imageSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal image spec: %w", err)
		}
		return renderImageComponent(s, rc.basePath), nil
	case "LayoutCard": // only from a SmallMultiple with a card; the Grid schema has no LayoutCard cell
		var s layoutCardSpec
		if err := json.Unmarshal(effectiveSpec, &s); err != nil {
			return "", fmt.Errorf("unmarshal layout card spec: %w", err)
		}
		panelRC := *rc
		panelRC.panelCard = true
		panelRC.panelTarget = child.annotationTarget
		return renderLayoutCardContainer(s, &panelRC)
	default:
		name := child.Ref
		if name == "" {
			name = child.Metadata.Name
		}
		return rc.renderPluginComponent(child.Kind, name, effectiveSpec, "grid child")
	}
}

// resolveGridChildSpec resolves the effective spec for a grid child.
// For inline children (no ref), returns child.Spec directly.
// For ref children, looks up the referenced document and merges any spec overrides.
func resolveGridChildSpec(child gridChild, rc *renderCtx) (json.RawMessage, error) {
	if child.Ref == "" {
		return child.Spec, nil
	}
	if rc == nil {
		return nil, fmt.Errorf("ref %q cannot be resolved without render context", child.Ref)
	}
	res, err := ref.Resolve(ref.Ref{
		Kind:     child.Kind,
		Name:     child.Ref,
		Spec:     child.Spec,
		Optional: child.Optional,
		Params:   child.Params,
	}, rc.refOptions())
	if err != nil || res.Skipped {
		return nil, err
	}
	return res.Spec, nil
}

// writeAttr writes an HTML attribute if the value is non-empty.
func writeAttr(b *strings.Builder, name, value string) {
	if value == "" {
		return
	}
	b.WriteByte(' ')
	b.WriteString(name)
	b.WriteString("='")
	b.WriteString(html.EscapeString(value))
	b.WriteString("'")
}

// writeTargetAttrs writes what an annotation names a Grid child or a Tree
// node with: target.kind and target.name.
func writeTargetAttrs(b *strings.Builder, kind, name string) {
	if name == "" {
		return
	}
	writeAttr(b, "data-bino-target-kind", kind)
	writeAttr(b, "data-bino-target-name", name)
}

// writeSourceAttrs writes data attributes for click-to-source functionality in preview.
// These attributes allow the VS Code extension to navigate to the YAML source when
// the user clicks on a component in the preview.
// It also writes an id attribute for screenshot targeting via ScreenshotArtefact.
func writeSourceAttrs(b *strings.Builder, child layoutChild) {
	writeAttr(b, "data-bino-kind", child.Kind)
	// For ref children, use the ref as the name (points to standalone document).
	// For inline children, use the metadata name.
	writeAttr(b, "data-bino-ref", child.Ref)
	writeAttr(b, "data-bino-name", child.Metadata.Name)
	writeComponentID(b, child.Kind, child.Ref, child.Metadata.Name)
}

// writeComponentID writes the id a screenshot ref finds a page child by:
// bino-<kind>-<ref>, or bino-<kind>-<metadata.name> for a child without a ref.
func writeComponentID(b *strings.Builder, kind, refName, name string) {
	if refName != "" {
		name = refName
	}
	if name != "" {
		writeAttr(b, "id", "bino-"+strings.ToLower(kind)+"-"+name)
	}
}

// indentBlock indents each line of a string by the specified number of spaces.
func indentBlock(s string, spaces int) string {
	if s == "" {
		return s
	}
	prefix := strings.Repeat(" ", spaces)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line == "" {
			lines[i] = prefix
			continue
		}
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

// knownPageFormats lists the page layout formats supported by the template engine.
// Values like "pdf" are output formats, not page layout formats, and must not
// be used to filter or default LayoutPage page-format attributes.
var knownPageFormats = map[string]bool{
	"xga": true, "hd": true, "full-hd": true, "4k": true, "4k2k": true,
	"a4": true, "a3": true, "a2": true, "a1": true, "a0": true,
	"letter": true, "legal": true,
}

// isPageLayoutFormat reports whether format is a recognized page layout format.
func isPageLayoutFormat(format string) bool {
	return knownPageFormats[strings.ToLower(strings.TrimSpace(format))]
}

// layoutPageMatchesFormat checks if a page format matches the target format.
// If targetFormat is not a recognized page layout format (e.g. "pdf"), the
// page is always included because non-layout formats cannot meaningfully
// filter pages.
func layoutPageMatchesFormat(pageFormat, targetFormat string) bool {
	target := strings.TrimSpace(targetFormat)
	if target == "" || !isPageLayoutFormat(target) {
		return true
	}
	format := strings.TrimSpace(pageFormat)
	if format == "" {
		format = defaultLayoutPageFormat
	}
	return strings.EqualFold(format, target)
}

// ComponentFromSpec renders a component HTML from its kind and spec JSON.
// This is an exported function that can be used by other packages (e.g., markdown)
// to render components consistently without duplicating spec types.
// Supported kinds: Text, Table, ChartStructure, ChartTime, ChartScatter, ChartBubble, ChartBullet, Image.
// The assetURLs parameter is optional and used to resolve asset: image references in Text markdown.
func ComponentFromSpec(kind string, specRaw json.RawMessage, assetURLs map[string]string) (string, error) {
	switch kind {
	case "Text":
		var s textSpec
		if err := json.Unmarshal(specRaw, &s); err != nil {
			return "", fmt.Errorf("parse text spec: %w", err)
		}
		return renderTextComponent(s, assetURLs, ""), nil
	case "Table":
		var s tableSpec
		if err := json.Unmarshal(specRaw, &s); err != nil {
			return "", fmt.Errorf("parse table spec: %w", err)
		}
		return renderTableComponent(s), nil
	case "ChartStructure":
		var s chartStructureSpec
		if err := json.Unmarshal(specRaw, &s); err != nil {
			return "", fmt.Errorf("parse chart structure spec: %w", err)
		}
		return renderChartStructureComponent(s), nil
	case "ChartTime":
		var s chartTimeSpec
		if err := json.Unmarshal(specRaw, &s); err != nil {
			return "", fmt.Errorf("parse chart time spec: %w", err)
		}
		return renderChartTimeComponent(s), nil
	case "ChartScatter":
		var s chartScatterSpec
		if err := json.Unmarshal(specRaw, &s); err != nil {
			return "", fmt.Errorf("parse chart scatter spec: %w", err)
		}
		return renderChartScatterComponent(s), nil
	case "ChartBubble":
		var s chartBubbleSpec
		if err := json.Unmarshal(specRaw, &s); err != nil {
			return "", fmt.Errorf("parse chart bubble spec: %w", err)
		}
		return renderChartBubbleComponent(s), nil
	case "ChartBullet":
		var s chartBulletSpec
		if err := json.Unmarshal(specRaw, &s); err != nil {
			return "", fmt.Errorf("parse chart bullet spec: %w", err)
		}
		return renderChartBulletComponent(s), nil
	case "Image":
		var s imageSpec
		if err := json.Unmarshal(specRaw, &s); err != nil {
			return "", fmt.Errorf("parse image spec: %w", err)
		}
		return renderImageComponent(s, ""), nil
	default:
		return "", fmt.Errorf("unsupported component kind %q for inline rendering", kind)
	}
}

// renderStandaloneComponentDoc renders a component document's spec directly as a
// component element, with no wrapping LayoutPage. Only the leaf component kinds
// supported by ComponentFromSpec apply; container kinds (Tree, Grid, LayoutCard)
// need child ref resolution and must be rendered inside a LayoutPage.
// The context's inherited style is injected as the default selectedStyle and
// its dataset defaults below that; the document's own spec wins.
func renderStandaloneComponentDoc(doc config.Document, rc *renderCtx) (string, error) {
	var payload struct {
		Spec json.RawMessage `json:"spec"`
	}
	if err := json.Unmarshal(doc.Raw, &payload); err != nil {
		return "", fmt.Errorf("parse %s %q: %w", doc.Kind, doc.Name, err)
	}
	effectiveSpec, err := applyInheritedStyle(payload.Spec, rc.inheritedStyle)
	if err != nil {
		return "", fmt.Errorf("apply inherited style to %s %q: %w", doc.Kind, doc.Name, err)
	}
	effectiveSpec, err = applyDatasetDefaults(effectiveSpec, doc.Kind, doc.Name, rc)
	if err != nil {
		return "", fmt.Errorf("apply dataset defaults to %s %q: %w", doc.Kind, doc.Name, err)
	}
	if err := CheckOneDataset(doc.Kind, doc.Name, effectiveSpec); err != nil {
		return "", err
	}
	if doc.Kind == "Table" {
		var s tableSpec
		// ComponentFromSpec reports a spec that does not parse.
		if json.Unmarshal(effectiveSpec, &s) == nil {
			rc.checkCategoryIntervalPosition(doc.Name, s)
		}
	}
	return ComponentFromSpec(doc.Kind, effectiveSpec, rc.assetURLs)
}
