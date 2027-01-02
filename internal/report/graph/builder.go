package graph

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/cover"
	"bino.bi/bino/internal/report/mdscan"
	componentref "bino.bi/bino/internal/report/ref"
)

// componentKinds are the manifest kinds the builder registers as
// NodeComponent nodes (standalone components). NodeByManifest derives its
// lookup set from this list, so the two never drift.
var componentKinds = []string{"Text", "Table", "ChartStructure", "ChartTime", "ChartScatter", "ChartBubble", "ChartBullet", "Image", "Asset", "Tree", "Grid", "SmallMultiple"}

// componentKindSet is the membership view of componentKinds.
var componentKindSet = func() map[string]struct{} {
	s := make(map[string]struct{}, len(componentKinds))
	for _, k := range componentKinds {
		s[k] = struct{}{}
	}
	return s
}()

type builder struct {
	ctx  context.Context
	docs []config.Document
	opts BuildOptions

	nodes map[string]*Node

	dataSourceDocs       []config.Document
	dataSetDocs          []config.Document
	layoutPageDocs       []config.Document
	layoutCardDocs       []config.Document
	componentDocs        map[string][]config.Document
	artefactDocs         []config.Document
	documentArtefactDocs []config.Document

	dataSourceIndex map[string]string
	dataSetIndex    map[string]string

	// rootKind is the kind of the layout whose children are built. childIDPrefix
	// is part of the IDs of these children.
	rootKind      NodeKind
	childIDPrefix string

	// docIndex maps kind+name to the document for ref resolution.
	// Key format: "Kind:Name" (e.g., "ChartTime:sampleTimeChart").
	docIndex map[string]config.Document

	layoutRootIDs          []string
	standaloneComponentIDs []string
	artefactIDs            []string
	documentArtefactIDs    []string
}

func newBuilder(ctx context.Context, docs []config.Document, opts BuildOptions) *builder {
	return &builder{
		ctx:                    ctx,
		docs:                   docs,
		opts:                   opts,
		nodes:                  make(map[string]*Node),
		componentDocs:          make(map[string][]config.Document),
		dataSourceIndex:        make(map[string]string),
		dataSetIndex:           make(map[string]string),
		docIndex:               make(map[string]config.Document),
		layoutRootIDs:          nil,
		artefactIDs:            nil,
		standaloneComponentIDs: nil,
	}
}

// Build constructs the dependency graph from the loaded documents.
func (b *builder) Build() (*Graph, error) {
	b.categorize()

	if err := b.buildDataSources(); err != nil {
		return nil, err
	}
	if err := b.buildDataSets(); err != nil {
		return nil, err
	}
	if err := b.buildStandaloneComponents(); err != nil {
		return nil, err
	}
	if err := b.buildLayouts(NodeLayoutPage, b.layoutPageDocs); err != nil {
		return nil, err
	}
	if err := b.buildLayouts(NodeLayoutCard, b.layoutCardDocs); err != nil {
		return nil, err
	}
	if err := b.buildReportArtefacts(); err != nil {
		return nil, err
	}
	if err := b.buildDocumentArtefacts(); err != nil {
		return nil, err
	}
	if err := b.computeHashes(); err != nil {
		return nil, err
	}

	graph := &Graph{
		Nodes:                 b.nodes,
		ReportArtefacts:       make([]*Node, 0, len(b.artefactIDs)),
		DocumentArtefacts:     make([]*Node, 0, len(b.documentArtefactIDs)),
		artefactIndex:         make(map[string]*Node),
		documentArtefactIndex: make(map[string]*Node),
	}
	for _, id := range b.artefactIDs {
		node, ok := b.nodes[id]
		if !ok {
			continue
		}
		graph.ReportArtefacts = append(graph.ReportArtefacts, node)
		graph.artefactIndex[node.Name] = node
	}
	sort.Slice(graph.ReportArtefacts, func(i, j int) bool {
		return graph.ReportArtefacts[i].Name < graph.ReportArtefacts[j].Name
	})
	for _, id := range b.documentArtefactIDs {
		node, ok := b.nodes[id]
		if !ok {
			continue
		}
		graph.DocumentArtefacts = append(graph.DocumentArtefacts, node)
		graph.documentArtefactIndex[node.Name] = node
	}
	sort.Slice(graph.DocumentArtefacts, func(i, j int) bool {
		return graph.DocumentArtefacts[i].Name < graph.DocumentArtefacts[j].Name
	})
	return graph, nil
}

func (b *builder) categorize() {
	for _, doc := range b.docs {
		// Build docIndex for ref resolution (all kinds except DataSource/DataSet/ReportArtefact).
		if _, isComponent := componentKindSet[doc.Kind]; isComponent || doc.Kind == "LayoutPage" || doc.Kind == "LayoutCard" {
			key := doc.Kind + ":" + doc.Name
			b.docIndex[key] = doc
		} else if config.IsPluginComponentKind(doc.Kind, b.opts.KindProvider) {
			b.docIndex[doc.Kind+":"+doc.Name] = doc
		}

		switch doc.Kind {
		case "DataSource":
			b.dataSourceDocs = append(b.dataSourceDocs, doc)
		case "DataSet":
			b.dataSetDocs = append(b.dataSetDocs, doc)
		case "LayoutPage":
			b.layoutPageDocs = append(b.layoutPageDocs, doc)
		case "LayoutCard":
			b.layoutCardDocs = append(b.layoutCardDocs, doc)
		case "ReportArtefact":
			b.artefactDocs = append(b.artefactDocs, doc)
		case "DocumentArtefact":
			b.documentArtefactDocs = append(b.documentArtefactDocs, doc)
		default:
			if _, isComponent := componentKindSet[doc.Kind]; isComponent || config.IsPluginComponentKind(doc.Kind, b.opts.KindProvider) {
				b.componentDocs[doc.Kind] = append(b.componentDocs[doc.Kind], doc)
			}
			// Config/resource kinds (ScalingGroup, ComponentStyle, RuleSet,
			// Annotation, Internationalization, ConnectionSecret, SigningProfile) get no
			// graph node - they are collected during rendering.
		}
	}
}

func (b *builder) buildDataSources() error {
	for _, doc := range b.dataSourceDocs {
		if err := b.ctx.Err(); err != nil {
			return err
		}
		spec, err := parseDataSourceSpec(doc.Raw)
		if err != nil {
			return fmt.Errorf("datasource %s: %w", doc.Name, err)
		}
		digest, attrs, err := b.hashDataSource(doc, spec)
		if err != nil {
			return fmt.Errorf("datasource %s: %w", doc.Name, err)
		}
		// Mark inline-generated nodes with special attributes for visualization.
		addInlineAttributes(doc, attrs)

		id := makeNodeID(NodeDataSource, doc.Name)
		node := &Node{
			ID:         id,
			Kind:       NodeDataSource,
			Name:       doc.Name,
			Label:      doc.Name,
			File:       doc.File,
			DependsOn:  nil,
			Attributes: attrs,
			baseDigest: digest,
		}
		b.nodes[id] = node
		b.dataSourceIndex[doc.Name] = id
	}
	return nil
}

func (b *builder) buildDataSets() error {
	for _, doc := range b.dataSetDocs {
		if err := b.ctx.Err(); err != nil {
			return err
		}
		spec, err := parseDataSetSpec(doc.Raw)
		if err != nil {
			return fmt.Errorf("dataset %s: %w", doc.Name, err)
		}
		digest, attrs, deps, err := b.hashDataSet(doc, spec)
		if err != nil {
			return fmt.Errorf("dataset %s: %w", doc.Name, err)
		}
		// Mark inline-generated nodes with special attributes for visualization.
		addInlineAttributes(doc, attrs)

		// Mark datasets that use source pass-through (alias to DataSource)
		// and depend on the aliased source, so edits to it propagate to the
		// artefacts using this dataset.
		if spec.Source != "" {
			attrs["source"] = spec.Source
			if spec.Mapping == nil {
				attrs["edgeType"] = "alias"
			}
			if srcID, ok := b.dataSourceIndex[spec.Source]; ok {
				deps = uniqueStrings(append(deps, srcID))
			}
		}

		id := makeNodeID(NodeDataSet, doc.Name)
		node := &Node{
			ID:         id,
			Kind:       NodeDataSet,
			Name:       doc.Name,
			Label:      doc.Name,
			File:       doc.File,
			DependsOn:  deps,
			Attributes: attrs,
			baseDigest: digest,
		}
		b.nodes[id] = node
		b.dataSetIndex[doc.Name] = id
	}
	return nil
}

func (b *builder) buildStandaloneComponents() error {
	// Built-in kinds in fixed order, then plugin kinds sorted.
	kinds := append([]string(nil), componentKinds...)
	var pluginKinds []string
	for kind := range b.componentDocs {
		if _, builtin := componentKindSet[kind]; !builtin {
			pluginKinds = append(pluginKinds, kind)
		}
	}
	sort.Strings(pluginKinds)
	for _, kind := range append(kinds, pluginKinds...) {
		docs := b.componentDocs[kind]
		for _, doc := range docs {
			if err := b.ctx.Err(); err != nil {
				return err
			}
			node, err := b.buildComponentNode(kind, doc.Raw, doc.File, doc.Name, doc.Name, ancestors{})
			if err != nil {
				return fmt.Errorf("component %s (%s): %w", doc.Name, kind, err)
			}
			b.nodes[node.ID] = node
			b.standaloneComponentIDs = append(b.standaloneComponentIDs, node.ID)
		}
	}
	return nil
}

func (b *builder) buildLayouts(kind NodeKind, docs []config.Document) error {
	for _, doc := range docs {
		if err := b.ctx.Err(); err != nil {
			return err
		}
		var payload struct {
			Spec layoutSpec `json:"spec"`
		}
		if err := json.Unmarshal(doc.Raw, &payload); err != nil {
			return fmt.Errorf("%s %s: %w", doc.Kind, doc.Name, err)
		}
		id := makeNodeID(kind, doc.Name)
		node := &Node{
			ID:         id,
			Kind:       kind,
			Name:       doc.Name,
			Label:      doc.Name,
			File:       doc.File,
			Attributes: map[string]string{"componentKind": string(kind)},
			baseDigest: hashBytes(doc.Raw),
		}
		b.rootKind, b.childIDPrefix = kind, ""
		if _, shared := b.docIndex["LayoutPage:"+doc.Name]; shared && kind == NodeLayoutCard {
			b.childIDPrefix = "LayoutCard:" // the children of the page have the same names
		}
		t := parseTitles(doc.Raw)
		anc := ancestors{closest: &t}
		if kind == NodeLayoutPage {
			anc.page = &t
		}
		children, err := b.buildLayoutChildren(doc.Name, doc.File, payload.Spec.Children, nil, anc)
		if err != nil {
			return err
		}
		node.DependsOn = append(node.DependsOn, children...)
		b.nodes[id] = node
		b.layoutRootIDs = append(b.layoutRootIDs, id)
	}
	return nil
}

func (b *builder) buildLayoutChildren(parentName, file string, children []layoutChild, indexPath []int, anc ancestors) ([]string, error) {
	if len(children) == 0 {
		return nil, nil
	}
	deps := make([]string, 0, len(children))
	for idx, child := range children {
		childPath := append(append([]int(nil), indexPath...), idx)
		id, err := b.buildLayoutChild(parentName, file, child, childPath, anc)
		if err != nil {
			return nil, err
		}
		if id != "" {
			deps = append(deps, id)
		}
	}
	return deps, nil
}

// anc are the enclosing page and card, whose title fields the child can inherit.
func (b *builder) buildLayoutChild(parentName, file string, child layoutChild, indexPath []int, anc ancestors) (string, error) {
	// A list reads no data: like its Annotation documents it has no graph node.
	if child.Kind == "AnnotationList" {
		return "", nil
	}
	// Resolve ref to get the effective spec (base from referenced doc + overrides from child).
	effectiveSpec, effectiveFile, err := b.resolveChildSpec(parentName, child)
	if err != nil {
		return "", err
	}
	// If ref resolution returned nil (missing ref), skip this child.
	if effectiveSpec == nil {
		return "", nil
	}
	// Use resolved file if available, otherwise fall back to parent file.
	if effectiveFile == "" {
		effectiveFile = file
	}

	switch child.Kind {
	case "LayoutCard":
		var spec layoutSpec
		if err := json.Unmarshal(effectiveSpec, &spec); err != nil {
			var wrapper struct {
				Spec layoutSpec `json:"spec"`
			}
			if errWrap := json.Unmarshal(effectiveSpec, &wrapper); errWrap != nil {
				return "", fmt.Errorf("layout card child: %w", err)
			}
			spec = wrapper.Spec
		}
		name := fmt.Sprintf("%s#%s", parentName, pathKey(indexPath))
		id := makeNodeID(NodeLayoutCard, b.childIDPrefix+name)
		node := &Node{
			ID:         id,
			Kind:       NodeLayoutCard,
			Name:       name,
			Label:      fmt.Sprintf("LayoutCard %s", name),
			File:       effectiveFile,
			Attributes: map[string]string{"parent": parentName, "parentKind": string(b.rootKind)},
			baseDigest: hashBytes(effectiveSpec),
		}
		cardTitles := anc.resolve(parseTitles(effectiveSpec))
		children, err := b.buildLayoutChildren(parentName, effectiveFile, spec.Children, indexPath, ancestors{closest: &cardTitles, page: anc.page})
		if err != nil {
			return "", err
		}
		node.DependsOn = append(node.DependsOn, children...)
		b.nodes[id] = node
		return id, nil
	case "Text", "Table", "ChartStructure", "ChartTime", "ChartScatter", "ChartBubble", "ChartBullet", "Tree", "Image":
		return b.buildChildComponent(parentName, child.Kind, effectiveSpec, effectiveFile, indexPath, anc)
	case "Grid":
		label := fmt.Sprintf("Grid %s#%s", parentName, pathKey(indexPath))
		nodeName := fmt.Sprintf("%s#%s", parentName, pathKey(indexPath))
		node, err := b.buildComponentNode("Grid", effectiveSpec, effectiveFile, label, nodeName, anc)
		if err != nil {
			return "", err
		}
		node.Attributes["parent"], node.Attributes["parentKind"] = parentName, string(b.rootKind)

		// Parse grid children and resolve their dataset dependencies.
		var gridPayload struct {
			Children []gridChildSpec `json:"children"`
		}
		if err := json.Unmarshal(effectiveSpec, &gridPayload); err != nil {
			var wrapper struct {
				Spec struct {
					Children []gridChildSpec `json:"children"`
				} `json:"spec"`
			}
			if errWrap := json.Unmarshal(effectiveSpec, &wrapper); errWrap == nil {
				gridPayload.Children = wrapper.Spec.Children
			}
		}
		for i, gc := range gridPayload.Children {
			childPath := append(append([]int(nil), indexPath...), i)
			lc := layoutChild{
				Kind:     gc.Kind,
				Ref:      gc.Ref,
				Optional: gc.Optional,
				Params:   gc.Params,
				Spec:     gc.Spec,
			}
			childID, err := b.buildLayoutChild(parentName, effectiveFile, lc, childPath, anc)
			if err != nil {
				return "", err
			}
			if childID != "" {
				node.DependsOn = append(node.DependsOn, childID)
			}
		}

		b.nodes[node.ID] = node
		return node.ID, nil
	case "SmallMultiple":
		return b.buildSmallMultiple(parentName, effectiveSpec, effectiveFile, indexPath, anc)
	default:
		if config.IsPluginComponentKind(child.Kind, b.opts.KindProvider) {
			return b.buildChildComponent(parentName, child.Kind, effectiveSpec, effectiveFile, indexPath, anc)
		}
		return "", fmt.Errorf("unsupported child kind %q", child.Kind)
	}
}

// buildSmallMultiple adds a SmallMultiple node. It depends on its dataset, on
// the datasets of its items, and on its base component, which reads the
// SmallMultiple's dataset in every panel.
func (b *builder) buildSmallMultiple(parentName string, effectiveSpec json.RawMessage, file string, indexPath []int, anc ancestors) (string, error) {
	nodeName := fmt.Sprintf("%s#%s", parentName, pathKey(indexPath))
	node, err := b.buildComponentNode("SmallMultiple", effectiveSpec, file, "SmallMultiple "+nodeName, nodeName, anc)
	if err != nil {
		return "", err
	}
	node.Attributes["parent"], node.Attributes["parentKind"] = parentName, string(b.rootKind)

	var sm struct {
		Dataset json.RawMessage `json:"dataset"`
		Base    gridChildSpec   `json:"base"`
		Panels  struct {
			By    string `json:"by"`
			Param string `json:"param"`
			Items []struct {
				Dataset string          `json:"dataset"`
				Spec    json.RawMessage `json:"spec"`
			} `json:"items"`
		} `json:"panels"`
	}
	if err := json.Unmarshal(effectiveSpec, &sm); err != nil {
		return "", fmt.Errorf("small multiple child: %w", err)
	}
	for _, item := range sm.Panels.Items {
		if id, _, ok := b.resolveDataBinding(item.Dataset); ok {
			node.DependsOn = append(node.DependsOn, id)
		}
	}
	if sm.Base.Kind != "" {
		baseSpec := sm.Base.Spec
		if len(sm.Dataset) > 0 {
			override := json.RawMessage(`{"dataset":` + string(sm.Dataset) + `}`)
			if len(baseSpec) == 0 {
				baseSpec = override
			} else if baseSpec, err = componentref.MergeSpec(baseSpec, override); err != nil {
				return "", fmt.Errorf("small multiple base: %w", err)
			}
		}
		params := map[string]string{}
		maps.Copy(params, sm.Base.Params)
		if sm.Panels.Param != "" {
			params[sm.Panels.Param] = "${panel.label}" // no panel uses the default, see the render
		}
		base := layoutChild{Kind: sm.Base.Kind, Ref: sm.Base.Ref, Params: params, Spec: baseSpec}
		childPath := append(append([]int(nil), indexPath...), 0)
		baseID, err := b.buildLayoutChild(parentName, file, base, childPath, anc)
		if err != nil {
			return "", err
		}
		if baseID != "" {
			node.DependsOn = append(node.DependsOn, baseID)
		}
		if baseNode := b.nodes[baseID]; baseNode != nil {
			baseNode.Filters = baseFilters(effectiveSpec, baseNode.Filters)
			if baseNode.Draws, err = panelDraws(effectiveSpec, baseNode.Draws, anc); err != nil {
				return "", fmt.Errorf("small multiple panels: %w", err)
			}
		}
		if baseNode := b.nodes[baseID]; baseNode != nil && len(sm.Panels.Items) > 0 {
			baseSpec, _, err := b.resolveChildSpec(parentName, base)
			if err != nil {
				return "", err
			}
			shared, err := extractDatasets(effectiveSpec)
			if err != nil {
				return "", err
			}
			if sm.Panels.By != "" {
				baseNode.Panels = append(baseNode.Panels, Panel{Item: -1, Columns: baseNode.Columns})
			}
			for i, item := range sm.Panels.Items {
				panelSpec := baseSpec
				if len(item.Spec) > 0 {
					if panelSpec, err = componentref.MergeSpec(baseSpec, item.Spec); err != nil {
						return "", fmt.Errorf("small multiple panel %d: %w", i, err)
					}
				}
				datasets := shared
				if item.Dataset != "" {
					datasets = []string{item.Dataset}
				}
				baseNode.Panels = append(baseNode.Panels, Panel{Item: i, Columns: columnRefs(base.Kind, panelSpec, datasets, anc)})
			}
		}
	}
	node.DependsOn = uniqueStrings(node.DependsOn)
	b.nodes[node.ID] = node
	return node.ID, nil
}

// buildChildComponent adds the component node for a layout child.
func (b *builder) buildChildComponent(parentName, kind string, effectiveSpec json.RawMessage, file string, indexPath []int, anc ancestors) (string, error) {
	label := fmt.Sprintf("%s %s#%s", kind, parentName, pathKey(indexPath))
	node, err := b.buildComponentNode(kind, effectiveSpec, file, label, fmt.Sprintf("%s#%s", parentName, pathKey(indexPath)), anc)
	if err != nil {
		return "", err
	}
	node.Attributes["parent"], node.Attributes["parentKind"] = parentName, string(b.rootKind)
	b.nodes[node.ID] = node
	return node.ID, nil
}

// resolveChildSpec resolves a layout child's effective spec.
// For inline children (no ref), it returns child.Spec directly.
// For ref children, it looks up the referenced document and merges any spec overrides.
// Returns (nil, "", nil) if optional=true and ref is missing (skip gracefully).
// Returns an error if a required ref is missing or points to LayoutPage (disallowed).
func (b *builder) resolveChildSpec(parentName string, child layoutChild) (spec json.RawMessage, file string, err error) {
	if child.Ref == "" {
		return child.Spec, "", nil
	}
	res, err := componentref.Resolve(componentref.Ref{
		Kind:     child.Kind,
		Name:     child.Ref,
		Spec:     child.Spec,
		Optional: child.Optional,
		Params:   child.Params,
	}, componentref.Options{
		Index: b.docIndex,
		// The builder receives the unfiltered document set, so the global
		// index equals the primary one and constraint-filtered skips can
		// never fire here - matching the renderer's semantics.
		GlobalIndex: b.docIndex,
		IsPage: func(name string) bool {
			_, ok := b.docIndex["LayoutPage:"+name]
			return ok
		},
		Log:   logx.FromContext(b.ctx).Channel("graph"),
		Where: fmt.Sprintf("layout child in %q", parentName),
	})
	if err != nil || res.Skipped {
		return nil, "", err
	}
	return res.Spec, res.Doc.File, nil
}

func (b *builder) buildComponentNode(kind string, raw json.RawMessage, file, label, name string, anc ancestors) (*Node, error) {
	var datasets []string
	if config.IsPluginComponentKind(kind, b.opts.KindProvider) {
		datasets = extractPluginDatasets(raw)
	} else {
		var err error
		if datasets, err = extractDatasets(raw); err != nil {
			return nil, err
		}
	}
	id := makeNodeID(NodeComponent, b.childIDPrefix+name)
	node := &Node{
		ID:    id,
		Kind:  NodeComponent,
		Name:  name,
		Label: label,
		File:  file,
		Attributes: map[string]string{
			"componentKind": kind,
		},
		baseDigest: hashBytes(raw),
		Columns:    columnRefs(kind, raw, datasets, anc),
		Filters:    Filters(kind, raw),
		Draws:      draws(kind, raw, anc),
	}
	if len(datasets) > 0 {
		node.Attributes["dataset"] = strings.Join(datasets, ",")
		var (
			depIDs  []string
			kinds   []string
			missing bool
		)
		for _, dataset := range datasets {
			if targetID, targetKind, ok := b.resolveDataBinding(dataset); ok {
				depIDs = append(depIDs, targetID)
				kinds = append(kinds, string(targetKind))
			} else {
				missing = true
			}
		}
		if len(depIDs) > 0 {
			node.DependsOn = append(node.DependsOn, uniqueStrings(depIDs)...)
		}
		if len(kinds) > 0 {
			node.Attributes["datasetKind"] = strings.Join(uniqueStrings(kinds), ",")
		}
		if missing {
			node.Attributes["datasetMissing"] = "true"
		}
	}
	return node, nil
}

func (b *builder) resolveDataBinding(ref string) (string, NodeKind, bool) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return "", "", false
	}
	if strings.HasPrefix(trimmed, "$") {
		name := strings.TrimPrefix(trimmed, "$")
		target, ok := b.dataSourceIndex[name]
		return target, NodeDataSource, ok
	}
	target, ok := b.dataSetIndex[trimmed]
	return target, NodeDataSet, ok
}

func (b *builder) buildReportArtefacts() error {
	// Build a map of layout page names to their node IDs
	layoutPageIndex := make(map[string]string)
	for _, id := range b.layoutRootIDs {
		node := b.nodes[id]
		if node != nil && node.Kind == NodeLayoutPage {
			layoutPageIndex[node.Name] = id
		}
	}

	for _, doc := range b.artefactDocs {
		if err := b.ctx.Err(); err != nil {
			return err
		}

		// Parse the artifact spec to get layoutPages
		spec, err := parseReportArtefactSpec(doc.Raw)
		if err != nil {
			// Fall back to old behavior if parsing fails
			spec = reportArtefactSpec{}
		}

		// Build dependencies from layoutPages
		var deps []string
		if len(spec.LayoutPages) == 0 {
			// Default: depend on all layout pages
			deps = append(deps, b.layoutRootIDs...)
		} else {
			// Select specific layout pages
			for _, ref := range spec.LayoutPages {
				if ref.Page == "" {
					continue
				}

				// Check for glob patterns - if glob, add all matching
				if strings.ContainsAny(ref.Page, "*?[") {
					for name, nodeID := range layoutPageIndex {
						matched, _ := matchGlob(ref.Page, name) //nolint:errcheck // an invalid pattern counts as no match
						if matched {
							deps = append(deps, nodeID)
						}
					}
				} else {
					// Explicit page name
					if len(ref.Params) > 0 {
						// Create a parameterized page node
						paramNodeID := makeLayoutPageNodeID(ref.Page, ref.Params)
						paramNodeLabel := makeLayoutPageNodeLabel(ref.Page, ref.Params)

						// Create a new node for this parameterized instance if it doesn't exist
						if _, exists := b.nodes[paramNodeID]; !exists {
							// Find the base layout page node
							baseNodeID, hasBase := layoutPageIndex[ref.Page]
							var baseDigest []byte
							var baseDeps []string
							var file string
							if hasBase {
								baseNode := b.nodes[baseNodeID]
								if baseNode != nil {
									baseDigest = baseNode.baseDigest
									baseDeps = baseNode.DependsOn
									file = baseNode.File
								}
							}

							// Create parameterized node
							b.nodes[paramNodeID] = &Node{
								ID:         paramNodeID,
								Kind:       NodeLayoutPage,
								Name:       ref.Page,
								Label:      paramNodeLabel,
								File:       file,
								DependsOn:  baseDeps,
								Attributes: buildParamAttributes(ref.Params),
								baseDigest: baseDigest,
							}
						}
						deps = append(deps, paramNodeID)
					} else {
						// No params - use the base page node
						if nodeID, ok := layoutPageIndex[ref.Page]; ok {
							deps = append(deps, nodeID)
						}
					}
				}
			}
		}

		// Add standalone components as dependencies
		deps = append(deps, b.standaloneComponentIDs...)
		deps = uniqueStrings(deps)
		sort.Strings(deps)

		id := makeNodeID(NodeReportArtefact, doc.Name)
		node := &Node{
			ID:         id,
			Kind:       NodeReportArtefact,
			Name:       doc.Name,
			Label:      doc.Name,
			File:       doc.File,
			DependsOn:  deps,
			Attributes: map[string]string{},
			baseDigest: hashBytes(doc.Raw),
		}
		b.nodes[id] = node
		b.artefactIDs = append(b.artefactIDs, id)
	}
	return nil
}

// makeLayoutPageNodeID creates a unique node ID for a parameterized layout page.
// Format: "LayoutPage:pageName#PARAM1=value1,PARAM2=value2"
func makeLayoutPageNodeID(pageName string, params map[string]string) string {
	if len(params) == 0 {
		return makeNodeID(NodeLayoutPage, pageName)
	}
	// Sort keys for deterministic ID
	keys := sortedKeys(params)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + "=" + params[k]
	}
	return makeNodeID(NodeLayoutPage, pageName+"#"+strings.Join(parts, ","))
}

// makeLayoutPageNodeLabel creates a human-readable label for a parameterized layout page.
// Format: "pageName (PARAM1: value1, PARAM2: value2)"
func makeLayoutPageNodeLabel(pageName string, params map[string]string) string {
	if len(params) == 0 {
		return pageName
	}
	keys := sortedKeys(params)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + ": " + params[k]
	}
	return fmt.Sprintf("%s (%s)", pageName, strings.Join(parts, ", "))
}

// sortedKeys returns the keys of a map in sorted order.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// buildParamAttributes creates node attributes from params.
func buildParamAttributes(params map[string]string) map[string]string {
	attrs := make(map[string]string)
	attrs["parameterized"] = "true"
	for k, v := range params {
		attrs["param."+k] = v
	}
	return attrs
}

// matchGlob matches a pattern against a string using path.Match semantics.
func matchGlob(pattern, name string) (bool, error) {
	return path.Match(pattern, name)
}

func (b *builder) buildDocumentArtefacts() error {
	for _, doc := range b.documentArtefactDocs {
		if err := b.ctx.Err(); err != nil {
			return err
		}

		// Parse the document spec to extract source files
		spec, err := parseDocumentArtefactSpec(doc.Raw)
		if err != nil {
			return fmt.Errorf("document artefact %s: %w", doc.Name, err)
		}

		// Resolve each source to concrete markdown files so node File values
		// match the absolute paths the watcher reports - that exact match is
		// what makes selective refresh work for markdown edits. Resolution
		// failures (missing file, glob with zero matches) degrade to an
		// unresolved pattern node, never a Build error: a failed Build would
		// disable selective refresh for the whole bundle.
		manifestDir := filepath.Dir(doc.File)
		var deps []string
		for _, src := range spec.Sources {
			files, rerr := mdscan.ResolveSourceFiles(manifestDir, []string{src})
			if rerr != nil {
				deps = append(deps, b.addUnresolvedMarkdownNode(manifestDir, src))
				continue
			}
			for _, f := range files {
				deps = append(deps, b.addMarkdownFileNode(manifestDir, f))
			}
		}
		for _, name := range cover.AssetNames(spec.Cover) {
			if depID := makeNodeID(NodeComponent, name); b.nodes[depID] != nil {
				deps = append(deps, depID)
			}
		}
		deps = uniqueStrings(deps)

		id := makeNodeID(NodeDocumentArtefact, doc.Name)
		attrs := map[string]string{
			"sources": fmt.Sprintf("%d patterns", len(spec.Sources)),
		}
		if spec.Format != "" {
			attrs["format"] = spec.Format
		}

		node := &Node{
			ID:         id,
			Kind:       NodeDocumentArtefact,
			Name:       doc.Name,
			Label:      doc.Name,
			File:       doc.File,
			DependsOn:  deps,
			Attributes: attrs,
			baseDigest: hashBytes(doc.Raw),
		}
		b.nodes[id] = node
		b.documentArtefactIDs = append(b.documentArtefactIDs, id)
	}
	return nil
}

// addMarkdownFileNode registers (or reuses) the node for a resolved markdown
// file and returns its ID. The file content is hashed into the node digest
// and scanned for :ref[Kind:name] component references, which become
// dependencies - so edits to an embedded component (or its data) propagate
// to every document embedding it. Two artefacts sharing a file share the node.
func (b *builder) addMarkdownFileNode(manifestDir, file string) string {
	id := makeNodeID(NodeMarkdownFile, file)
	if _, exists := b.nodes[id]; exists {
		return id
	}
	label := file
	if rel, err := filepath.Rel(manifestDir, file); err == nil {
		label = rel
	}
	node := &Node{
		ID:         id,
		Kind:       NodeMarkdownFile,
		Name:       file,
		Label:      label,
		File:       file,
		Attributes: map[string]string{},
	}
	content, err := os.ReadFile(file)
	if err != nil {
		// File vanished between glob and read; keep a path-hashed node with
		// no ref edges - the next refresh rebuilds the graph anyway.
		node.baseDigest = hashBytes([]byte(file))
		b.nodes[id] = node
		return id
	}
	node.baseDigest = hashBytes(content)
	for _, ref := range mdscan.ScanRefs(content) {
		// Require the exact kind+name to exist as a manifest: Component node
		// IDs are name-only, so without this check a ref of one kind could
		// link a same-named component of another kind.
		if _, ok := b.docIndex[ref.Kind+":"+ref.Name]; !ok {
			continue
		}
		var depID string
		switch ref.Kind {
		case "LayoutCard":
			depID = makeNodeID(NodeLayoutCard, ref.Name)
		default:
			if _, isComponent := componentKindSet[ref.Kind]; !isComponent && !config.IsPluginComponentKind(ref.Kind, b.opts.KindProvider) {
				continue // not a graph-linkable kind (e.g. LayoutPage)
			}
			depID = makeNodeID(NodeComponent, ref.Name)
		}
		if _, ok := b.nodes[depID]; ok {
			node.DependsOn = append(node.DependsOn, depID)
		}
	}
	node.DependsOn = uniqueStrings(node.DependsOn)
	b.nodes[id] = node
	return id
}

// addUnresolvedMarkdownNode registers the fallback node for a source entry
// that could not be resolved to files. Keyed on the manifest-dir-joined path
// so identical source strings in different directories stay distinct. Its
// File value never matches a watcher path, so edits under an unresolved
// pattern keep falling back to a full rebuild - today's safe behavior.
func (b *builder) addUnresolvedMarkdownNode(manifestDir, src string) string {
	pattern := src
	if !filepath.IsAbs(pattern) {
		pattern = filepath.Join(manifestDir, pattern)
	}
	id := makeNodeID(NodeMarkdownFile, pattern)
	if _, exists := b.nodes[id]; exists {
		return id
	}
	b.nodes[id] = &Node{
		ID:         id,
		Kind:       NodeMarkdownFile,
		Name:       src,
		Label:      src,
		File:       pattern,
		Attributes: map[string]string{"unresolved": "true"},
		baseDigest: hashBytes([]byte(pattern)),
	}
	return id
}

type documentArtefactSpec struct {
	Sources []string          `json:"sources"`
	Format  string            `json:"format"`
	Cover   *config.CoverSpec `json:"cover"`
}

// documentArtefactSpecLegacy supports the legacy object format for sources.
type documentArtefactSpecLegacy struct {
	Sources []struct {
		File string `json:"file"`
	} `json:"sources"`
	Format string            `json:"format"`
	Cover  *config.CoverSpec `json:"cover"`
}

func parseDocumentArtefactSpec(raw json.RawMessage) (*documentArtefactSpec, error) {
	// Try new format first (string array)
	var payload struct {
		Spec documentArtefactSpec `json:"spec"`
	}
	if err := json.Unmarshal(raw, &payload); err == nil && len(payload.Spec.Sources) > 0 {
		// Check if first element looks like a string (not empty)
		return &payload.Spec, nil
	}

	// Try legacy format (object array)
	var legacyPayload struct {
		Spec documentArtefactSpecLegacy `json:"spec"`
	}
	if err := json.Unmarshal(raw, &legacyPayload); err != nil {
		return nil, err
	}

	// Convert legacy format to new format
	spec := &documentArtefactSpec{
		Format: legacyPayload.Spec.Format,
		Cover:  legacyPayload.Spec.Cover,
	}
	for _, src := range legacyPayload.Spec.Sources {
		spec.Sources = append(spec.Sources, src.File)
	}
	return spec, nil
}

func (b *builder) computeHashes() error {
	visited := make(map[string]bool)
	stack := make(map[string]bool)
	for id := range b.nodes {
		if _, err := b.resolveHash(id, visited, stack); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) resolveHash(id string, visited, stack map[string]bool) (string, error) {
	node := b.nodes[id]
	if node == nil {
		return "", fmt.Errorf("graph node %s not found", id)
	}
	if node.Hash != "" {
		return node.Hash, nil
	}
	if stack[id] {
		return "", fmt.Errorf("cycle detected at %s", id)
	}
	stack[id] = true
	childHashes := make([]string, 0, len(node.DependsOn))
	for _, dep := range node.DependsOn {
		depHash, err := b.resolveHash(dep, visited, stack)
		if err != nil {
			return "", err
		}
		childHashes = append(childHashes, depHash)
	}
	sort.Strings(childHashes)
	h := sha256.New()
	h.Write(node.baseDigest)
	for _, depHash := range childHashes {
		h.Write([]byte(depHash))
	}
	node.Hash = hex.EncodeToString(h.Sum(nil))
	stack[id] = false
	visited[id] = true
	return node.Hash, nil
}

func makeNodeID(kind NodeKind, name string) string {
	return fmt.Sprintf("%s:%s", kind, name)
}

func uniqueStrings(values []string) []string {
	if len(values) == 0 {
		return values
	}
	seen := make(map[string]struct{}, len(values))
	var result []string
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}
	return result
}

func pathKey(parts []int) string {
	if len(parts) == 0 {
		return "root"
	}
	sections := make([]string, len(parts))
	for i, p := range parts {
		sections[i] = fmt.Sprintf("%d", p)
	}
	return strings.Join(sections, ".")
}

// addInlineAttributes marks nodes generated from inline definitions with
// special attributes for visualization. These nodes have the labels:
// - "bino.bi/generated": "true" - indicates a synthetic document
// - "bino.bi/inline": "true" - indicates it was materialized from an inline definition
func addInlineAttributes(doc config.Document, attrs map[string]string) {
	if doc.Labels == nil {
		return
	}
	if doc.Labels["bino.bi/generated"] == "true" {
		attrs["generated"] = "true"
	}
	if doc.Labels["bino.bi/inline"] == "true" {
		attrs["inline"] = "true"
	}
}
