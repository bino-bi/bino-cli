package render

import (
	"encoding/json"
	"slices"
	"strings"

	"bino.bi/bino/internal/report/spec"
)

// Facts lists what one render drew: the pages, the pages it left out, every
// component after constraint filtering and ref resolution, and the resources
// they use. The build fact sheet is made from it.
type Facts struct {
	Pages        []PageFact
	SkippedPages []SkippedPageFact
	Components   []ComponentFact
	Resources    []ResourceFact
}

// PageFact is one rendered LayoutPage.
type PageFact struct {
	// Index is the 1-based position among the rendered pages. It is not the
	// physical PDF page.
	Index int
	// Name is the page document name; for a page with params it carries the
	// "#KEY=value" suffix. Page is metadata.name without it.
	Name, Page string
	// Params are the effective param values of a page with params.
	Params        map[string]string
	Format        string
	Orientation   string
	RuleSet       string
	SelectedStyle string
}

// SkippedPageFact is a LayoutPage of the artefact that was not rendered.
type SkippedPageFact struct {
	Name string
	// Reason is SkipFormatMismatch or SkipConstraint.
	Reason string
}

// Reasons a page is skipped.
const (
	SkipFormatMismatch = "format_mismatch"
	SkipConstraint     = "constraint"
)

// ComponentFact is one rendered component.
type ComponentFact struct {
	PageIndex int
	Page      string
	// ID is the id the renderer writes for the component, "" when it has none.
	ID   string
	Kind string
	// Name is metadata.name of an inline child, Ref the document a ref child
	// points to. A tree node has neither; its Name is the node id.
	Name, Ref string
	// Datasets are the spec.dataset bindings as written.
	Datasets []string
	// Spec is the effective spec after ref resolution. It holds substituted
	// values: never write it out.
	Spec json.RawMessage
	// Containers are the specs of the page and the cards around the
	// component, outermost first, for title inheritance.
	Containers []json.RawMessage
	// Nested is true for a Grid cell or a Tree node: the layout capture
	// reports those under their container.
	Nested bool
}

// Where a component is rendered.
const (
	placeChild = iota // a page or card child
	placeGrid         // a Grid cell
	placeTree         // a Tree node
)

// ResourceFact is one use of a style, rule set, namespace, asset or scaling
// group.
type ResourceFact struct {
	Kind, Name string
	// UsedBy is "<Kind>/<name>" of the page or component that uses it.
	UsedBy string
}

// factScope is the page and the cards a component is rendered in.
type factScope struct {
	pageIndex  int
	page       string
	containers []json.RawMessage
}

// within returns the scope of the children of a container with spec raw.
func (s factScope) within(raw json.RawMessage) factScope {
	c := make([]json.RawMessage, len(s.containers), len(s.containers)+1)
	copy(c, s.containers)
	c = append(c, raw)
	s.containers = c
	return s
}

// factSink collects facts during one render; nil means no collection.
type factSink struct {
	facts          Facts
	scalingGroups  map[string]bool
	seenResources  map[ResourceFact]bool
	nextPageNumber int
	// pageParams are the params of the page about to be rendered.
	pageParams map[string]string
}

func newFactSink(scalingGroups []scalingGroup) *factSink {
	s := &factSink{scalingGroups: map[string]bool{}, seenResources: map[ResourceFact]bool{}}
	for _, g := range scalingGroups {
		s.scalingGroups[g.name] = true
	}
	return s
}

// recordPage notes a rendered page and returns the scope for its children.
func (rc *renderCtx) recordPage(docName string, raw json.RawMessage, s layoutPageSpec) factScope {
	if rc.facts == nil {
		return factScope{}
	}
	rc.facts.nextPageNumber++
	idx := rc.facts.nextPageNumber
	page, _, _ := strings.Cut(docName, "#")
	rc.facts.facts.Pages = append(rc.facts.facts.Pages, PageFact{
		Index:         idx,
		Name:          docName,
		Page:          page,
		Params:        rc.facts.pageParams,
		Format:        s.PageFormat,
		Orientation:   s.PageOrientation,
		RuleSet:       s.Ruleset,
		SelectedStyle: s.SelectedStyle,
	})
	// The page without the #KEY=value suffix: a param value can be a secret.
	rc.recordResources("LayoutPage/"+page, raw)
	rc.facts.pageParams = nil
	return factScope{pageIndex: idx, page: docName}.within(raw)
}

// recordSkippedPage notes a page that was left out.
func (rc *renderCtx) recordSkippedPage(name, reason string) {
	if rc.facts == nil {
		return
	}
	rc.facts.pageParams = nil
	// The name without the #KEY=value suffix: a param value can be a secret.
	page, _, _ := strings.Cut(name, "#")
	rc.facts.facts.SkippedPages = append(rc.facts.facts.SkippedPages, SkippedPageFact{Name: page, Reason: reason})
}

// recordComponent notes a component that is about to be drawn.
func (rc *renderCtx) recordComponent(kind, ref, name string, specRaw json.RawMessage, place int) {
	if rc.facts == nil {
		return
	}
	id := ""
	if label := firstNonEmpty(ref, name); label != "" && place != placeTree {
		id = "bino-" + strings.ToLower(kind) + "-" + label
	}
	var p struct {
		Dataset spec.DatasetList `json:"dataset"`
	}
	_ = json.Unmarshal(specRaw, &p) //nolint:errcheck // a spec without a readable dataset binds none
	rc.facts.facts.Components = append(rc.facts.facts.Components, ComponentFact{
		PageIndex:  rc.factScope.pageIndex,
		Page:       rc.factScope.page,
		ID:         id,
		Kind:       kind,
		Name:       name,
		Ref:        ref,
		Datasets:   p.Dataset.Strings(),
		Spec:       specRaw,
		Containers: rc.factScope.containers,
		Nested:     place != placeChild,
	})
	rc.recordResources(kind+"/"+firstNonEmpty(ref, name), specRaw)
}

// factMark is the number of components recorded so far.
func (rc *renderCtx) factMark() int {
	if rc.facts == nil {
		return 0
	}
	return len(rc.facts.facts.Components)
}

// dropComponents removes the components recorded in [from, to): a Grid cell
// that another cell's span covers is not drawn.
func (rc *renderCtx) dropComponents(from, to int) {
	if rc.facts == nil || from >= to {
		return
	}
	rc.facts.facts.Components = slices.Delete(rc.facts.facts.Components, from, to)
}

// withFactContainer returns a context whose children are rendered inside the
// card with spec raw.
func (rc *renderCtx) withFactContainer(raw json.RawMessage) *renderCtx {
	if rc.facts == nil {
		return rc
	}
	c := *rc
	c.factScope = rc.factScope.within(raw)
	return &c
}

// withoutFacts returns a context that records nothing: the panels of a
// SmallMultiple are one component, not one per panel.
func (rc *renderCtx) withoutFacts() *renderCtx {
	if rc.facts == nil {
		return rc
	}
	c := *rc
	c.facts = nil
	return &c
}

// recordResources notes the styles, rule sets, namespaces, assets and scaling
// groups a page or component spec names. Children are left out: they are
// recorded as components of their own.
func (rc *renderCtx) recordResources(usedBy string, raw json.RawMessage) {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return
	}
	if m, ok := v.(map[string]any); ok {
		if inner, isDoc := m["spec"]; isDoc {
			if _, hasMeta := m["metadata"]; hasMeta {
				v = inner
			}
		}
	}
	add := func(kind, name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		r := ResourceFact{Kind: kind, Name: name, UsedBy: usedBy}
		if rc.facts.seenResources[r] {
			return
		}
		rc.facts.seenResources[r] = true
		rc.facts.facts.Resources = append(rc.facts.facts.Resources, r)
	}
	var walk func(key string, v any)
	walk = func(key string, v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, child := range x {
				switch k {
				case "children", "nodes":
					continue
				}
				walk(k, child)
			}
		case []any:
			for _, child := range x {
				walk(key, child)
			}
		case string:
			switch key {
			case "selectedStyle":
				add("ComponentStyle", x)
			case "ruleset":
				add("RuleSet", x)
			case "i18nNamespace":
				add("Internationalization", x)
			}
			if rc.facts.scalingGroups[x] {
				add("ScalingGroup", x)
			}
			if name, ok := strings.CutPrefix(x, assetURLPrefix); ok {
				add("Asset", name)
			} else {
				for _, name := range CollectAssetRefs(x) {
					add("Asset", name)
				}
			}
		}
	}
	walk("", v)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
