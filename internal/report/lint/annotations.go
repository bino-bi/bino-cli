package lint

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"

	"bino.bi/bino/internal/report/annotation"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/ref"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

var annotationTargetMissing = Rule{
	ID:          "annotation-target-missing",
	Name:        "Annotation Target Missing",
	Description: "The target or to of an Annotation must be a component with a slot on a rendered page. A direct child of a Grid and a node of a Tree with a ref can be a target. A component in a card of a Grid or a Tree and an inline node of a Tree cannot. A panel must be a panel of the SmallMultiple.",
	Check: func(_ context.Context, docs []Document) []Finding {
		views := annotationViews(docs)
		var findings []Finding
		forEachAnnotation(docs, func(doc Document, a schema.AnnotationSpec) {
			for _, end := range annotationEnds(a) {
				key := annotation.Key(end.target.Kind, end.target.Name)
				included, onSlot, nested := false, false, false
				var multiples []smallMultipleLintSpec
				for _, view := range views {
					if _, ok := view.annotations[doc.Name]; !ok {
						continue
					}
					included = true
					for _, page := range view.pages {
						onSlot = onSlot || page.slots[key]
						nested = nested || page.nested[key]
						multiples = append(multiples, page.multiples[key]...)
					}
				}
				if onSlot && end.target.Panel != "" && !panelCanExist(multiples, end.target.Panel) {
					findings = append(findings, Finding{
						RuleID:   "annotation-target-missing",
						Message:  fmt.Sprintf("SmallMultiple %q has no panel %q", end.target.Name, end.target.Panel),
						File:     doc.File,
						DocIdx:   doc.Position,
						Path:     "spec." + end.field + ".panel",
						Severity: "error",
					})
				}
				if onSlot && end.target.Panel != "" && duplicateItemLabel(multiples, end.target.Panel) {
					findings = append(findings, ambiguousPanelFinding(doc, end))
				}
				if onSlot || !included {
					continue
				}
				message := fmt.Sprintf("%s %q is not on any rendered page", end.target.Kind, end.target.Name)
				if nested {
					message = fmt.Sprintf("%s %q sits inside a card of a Grid or a Tree, or is an inline node of a Tree: only a direct child of a Grid and a node of a Tree with a ref can be a target there", end.target.Kind, end.target.Name)
				}
				findings = append(findings, Finding{
					RuleID:   "annotation-target-missing",
					Message:  message,
					File:     doc.File,
					DocIdx:   doc.Position,
					Path:     "spec." + end.field + ".name",
					Severity: "error",
				})
			}
		})
		return findings
	},
}

var annotationArrowPages = Rule{
	ID:          "annotation-arrow-pages",
	Name:        "Annotation Arrow Pages",
	Description: "Both ends of an arrow must be on the same page.",
	Check: func(_ context.Context, docs []Document) []Finding {
		views := annotationViews(docs)
		var findings []Finding
		forEachAnnotation(docs, func(doc Document, a schema.AnnotationSpec) {
			if a.To == nil {
				return
			}
			from := annotation.Key(a.Target.Kind, a.Target.Name)
			to := annotation.Key(a.To.Kind, a.To.Name)
			fromFound, toFound, together := false, false, false
			for _, view := range views {
				if _, ok := view.annotations[doc.Name]; !ok {
					continue
				}
				for _, page := range view.pages {
					fromFound = fromFound || page.slots[from]
					toFound = toFound || page.slots[to]
					together = together || (page.slots[from] && page.slots[to])
				}
			}
			// One end on no page at all is annotation-target-missing.
			if fromFound && toFound && !together {
				findings = append(findings, Finding{
					RuleID:   "annotation-arrow-pages",
					Message:  fmt.Sprintf("the arrow goes from %s %q to %s %q, which are on different pages", a.Target.Kind, a.Target.Name, a.To.Kind, a.To.Name),
					File:     doc.File,
					DocIdx:   doc.Position,
					Path:     "spec.to",
					Severity: "error",
				})
			}
		})
		return findings
	},
}

var annotationListUnknown = Rule{
	ID:          "annotation-list-unknown",
	Name:        "Annotation List Unknown",
	Description: "An AnnotationList must only name annotations that exist after constraint filtering.",
	Check: func(_ context.Context, docs []Document) []Finding {
		return forEachListedName(docs, func(view annotationView, _ *annotationPageView, _ annotationListUse, name string) (string, string) {
			if _, ok := view.annotations[name]; ok {
				return "", ""
			}
			return "annotation-list-unknown", fmt.Sprintf("annotation %q does not exist for artefact %s", name, view.artefact)
		})
	},
}

var annotationListOffPage = Rule{
	ID:          "annotation-list-off-page",
	Name:        "Annotation List Off Page",
	Description: "An AnnotationList must only name annotations whose target is on its page.",
	Check: func(_ context.Context, docs []Document) []Finding {
		return forEachListedName(docs, func(view annotationView, page *annotationPageView, _ annotationListUse, name string) (string, string) {
			doc, ok := view.annotations[name]
			if !ok {
				return "", ""
			}
			a, err := annotation.Parse(doc.Raw)
			if err != nil || page.slots[annotation.Key(a.Target.Kind, a.Target.Name)] {
				return "", ""
			}
			return "annotation-list-off-page", fmt.Sprintf("the target of annotation %q is not on page %q", name, page.doc.Name)
		})
	},
}

var annotationUnlisted = Rule{
	ID:          "annotation-unlisted",
	Name:        "Annotation Unlisted",
	Description: "An annotation with a title or a text should be shown by an AnnotationList on its page.",
	Check: func(_ context.Context, docs []Document) []Finding {
		views := annotationViews(docs)
		seen := map[string]bool{}
		var findings []Finding
		for _, view := range views {
			for _, page := range view.pages {
				forEachAnnotation(docs, func(doc Document, a schema.AnnotationSpec) {
					if _, ok := view.annotations[doc.Name]; !ok || !annotation.HasContent(a) || !page.slots[annotation.Key(a.Target.Kind, a.Target.Name)] {
						return
					}
					if page.lists.show(doc.Name) || seen[doc.Name+"\x00"+page.doc.Name] {
						return
					}
					seen[doc.Name+"\x00"+page.doc.Name] = true
					findings = append(findings, Finding{
						RuleID:   "annotation-unlisted",
						Message:  fmt.Sprintf("page %q has no AnnotationList that shows this text", page.doc.Name),
						File:     doc.File,
						DocIdx:   doc.Position,
						Path:     "spec",
						Severity: "info",
					})
				})
			}
		}
		return findings
	},
}

var annotationListInLive = Rule{
	ID:          "annotation-list-in-live",
	Name:        "Annotation List In Live",
	Description: "A page with an AnnotationList that a LiveReportArtefact serves has an empty slot there: live artefacts show no annotations.",
	Check: func(_ context.Context, docs []Document) []Finding {
		seen := map[string]bool{}
		var findings []Finding
		for _, route := range liveRoutes(docs) {
			for _, page := range walkAnnotationPages(docs, route.ctx, route.selected) {
				for _, list := range page.lists {
					key := fmt.Sprintf("%s\x00%d\x00%s", list.file, list.docIdx, list.path)
					if seen[key] {
						continue
					}
					seen[key] = true
					findings = append(findings, Finding{
						RuleID:   "annotation-list-in-live",
						Message:  fmt.Sprintf("LiveReportArtefact %q serves page %q, this slot stays empty there", route.artefact, page.doc.Name),
						File:     list.file,
						DocIdx:   list.docIdx,
						Path:     list.path,
						Severity: "warning",
					})
				}
			}
		}
		return findings
	},
}

// AnnotationPointFindings checks the points of the annotations against the data.
// rows returns the rows of a binding ("$name" for a DataSource), nil when they
// are not known.
func AnnotationPointFindings(docs []Document, rows func(binding string) annotation.Rows) []Finding {
	return AnnotationPointFindingsWithDefaults(docs, rows, nil)
}

// AnnotationPointFindingsWithDefaults is AnnotationPointFindings for a caller
// that knows the dataset defaults. defaults returns the ChartStructure fields
// that a dataset sets, nil for a binding without any: a default can turn on the
// sum rows of a chart, and a sum row is a point.
func AnnotationPointFindingsWithDefaults(docs []Document, rows func(binding string) annotation.Rows, defaults func(binding string) map[string]json.RawMessage) []Finding {
	if defaults == nil {
		defaults = func(string) map[string]json.RawMessage { return nil }
	}
	views := annotationViews(docs)
	var findings []Finding
	forEachAnnotation(docs, func(doc Document, a schema.AnnotationSpec) {
		for _, end := range annotationEnds(a) {
			key := annotation.Key(end.target.Kind, end.target.Name)
			reason := ""
			panelMissing, panelAmbiguous := false, false
			for _, view := range views {
				if _, ok := view.annotations[doc.Name]; !ok {
					continue
				}
				for _, page := range view.pages {
					if end.target.Panel != "" {
						missing, ambiguous, r := panelPointProblem(end.target, page.multiples[key], rows, defaults)
						if r != "" && reason == "" {
							reason = page.doc.Name + ": " + r
						}
						panelMissing = panelMissing || missing
						panelAmbiguous = panelAmbiguous || ambiguous
						continue
					}
					if r := pointProblem(end.target, page.bindings[key], page.specs[key], rows, defaults); r != "" && reason == "" {
						reason = page.doc.Name + ": " + r
					}
				}
			}
			if panelAmbiguous {
				findings = append(findings, ambiguousPanelFinding(doc, end))
			}
			if panelMissing {
				findings = append(findings, Finding{
					RuleID:   "annotation-target-missing",
					Message:  fmt.Sprintf("SmallMultiple %q has no panel %q in the data", end.target.Name, end.target.Panel),
					File:     doc.File,
					DocIdx:   doc.Position,
					Path:     "spec." + end.field + ".panel",
					Severity: "error",
				})
				continue
			}
			// Not on a page is annotation-target-missing, and no place means no problem here.
			if reason != "" {
				findings = append(findings, Finding{
					RuleID:   "annotation-point-missing",
					Message:  fmt.Sprintf("%s %q on page %s", end.target.Kind, end.target.Name, reason),
					File:     doc.File,
					DocIdx:   doc.Position,
					Path:     "spec." + end.field + ".point",
					Severity: "warning",
				})
			}
		}
	})
	return findings
}

// pointProblem judges one page as the renderer does: the mark stays when the
// point can exist in one place of the component there.
func pointProblem(target schema.AnnotationTarget, bindings []string, specs []json.RawMessage, rows func(string) annotation.Rows, defaults func(string) map[string]json.RawMessage) string {
	reason := ""
	for i, binding := range bindings {
		var data annotation.Rows
		if binding != "" {
			data = rows(binding)
		}
		if i < len(specs) && target.Kind == schema.KindChartStructure {
			data = annotation.SumsOf(specs[i], defaults(binding)).Rows(data)
		}
		if reason = annotation.CheckPoint(target.Kind, target.Point, data); reason == "" {
			return ""
		}
	}
	return reason
}

// ambiguousPanelFinding reports a panel label that more than one panel of the
// SmallMultiple has: the mark goes on each of them.
func ambiguousPanelFinding(doc Document, end annotationEnd) Finding {
	return Finding{
		RuleID:   "annotation-panel-ambiguous",
		Message:  fmt.Sprintf("SmallMultiple %q has more than one panel with the label %q: the mark goes on each of them", end.target.Name, end.target.Panel),
		File:     doc.File,
		DocIdx:   doc.Position,
		Path:     "spec." + end.field + ".panel",
		Severity: "warning",
	}
}

// panelCanExist reports whether a panel can be one of a SmallMultiple in one
// of its places: an item with that label, or any value of panels.by, which
// only the data knows.
func panelCanExist(multiples []smallMultipleLintSpec, label string) bool {
	for _, m := range multiples {
		if m.Panels.By != "" {
			return true
		}
		for _, item := range m.Panels.Items {
			if item.Label == label {
				return true
			}
		}
	}
	return false
}

// panelPlace is one panel with the label an annotation names.
type panelPlace struct {
	binding string
	// by is the panels.by column of a by panel, "" for an item.
	by string
	// spec is the spec of an item, which goes on top of the base spec.
	spec json.RawMessage
}

// panelPlaces lists the panels of one SmallMultiple that have the label, as
// the renderer builds them: the by panels after order and limit, then the
// items. known is false when the rows of panels.by are not known, so a by
// panel with the label may or may not exist.
func panelPlaces(m smallMultipleLintSpec, label string, rows func(string) annotation.Rows) (places []panelPlace, known bool) {
	primary := ""
	if entries := m.Dataset.Entries(); len(entries) > 0 && entries[0].IsRef() {
		primary = entries[0].Ref
	}
	known = true
	if m.Panels.By != "" {
		var data annotation.Rows
		if primary != "" {
			data = rows(primary)
		}
		if data == nil {
			known = false
		} else if raw, err := json.Marshal(data); err == nil {
			labels, _ := render.SmallMultiplePanelLabels(raw, m.Panels.By, m.Panels.Order, m.Panels.Limit)
			if slices.Contains(labels, label) {
				places = append(places, panelPlace{binding: primary, by: m.Panels.By})
			}
		}
	}
	for _, item := range m.Panels.Items {
		if item.Label != label {
			continue
		}
		binding := primary
		if item.Dataset != "" {
			binding = item.Dataset
		}
		places = append(places, panelPlace{binding: binding, spec: item.Spec})
	}
	return places, known
}

// panelPointProblem judges a panel target on one page as the renderer does. A
// by panel only has the rows with its value; the filter of an item is not
// looked at. missing means the data has no such panel in any place. ambiguous
// means a by panel and another panel share the label: only the data shows
// that, two items with one label are found without it.
func panelPointProblem(target schema.AnnotationTarget, multiples []smallMultipleLintSpec, rows func(string) annotation.Rows, defaults func(string) map[string]json.RawMessage) (missing, ambiguous bool, reason string) {
	fine := false
	for _, m := range multiples {
		places, known := panelPlaces(m, target.Panel, rows)
		if len(places) == 0 {
			if known {
				missing = true
				continue
			}
			// the by panels are not known: judge the fields of the point only
			places = []panelPlace{{}}
		}
		if len(places) > 1 && places[0].by != "" {
			ambiguous = true
		}
		for _, place := range places {
			// The spec of the panel as the build has it: the base, the item on
			// top, and the label of the panel filled in.
			cell := render.SmallMultiplePanelSpec(overlaySpec(m.Base.Spec, place.spec), target.Panel)
			binding := place.binding
			if binding == "" {
				binding = annotation.Binding(cell) // the dataset can come from the base alone
			}
			var data annotation.Rows
			if binding != "" {
				data = rows(binding)
			}
			// Each panel is a chart of its own, with its own sum rows, and its
			// level comes from the whole dataset. A base document that is not
			// there, or a sum field with a param that only the build fills in:
			// the spec is not known, so only the fields of the point are judged.
			isStructure := m.Base.Kind == schema.KindChartStructure
			unknown := m.baseUnknown || (isStructure && sumFieldsOpen(cell))
			var sums annotation.Sums
			if isStructure && !unknown {
				sums = annotation.SumsOf(cell, defaults(binding)).WithLevelOf(data)
			}
			if place.by != "" {
				data = annotation.PanelRows(data, place.by, target.Panel)
			}
			data = sums.Rows(data)
			if unknown {
				data = nil
			}
			if r := annotation.CheckPoint(m.Base.Kind, target.Point, data); r == "" {
				fine = true
			} else if reason == "" {
				reason = r
			}
		}
	}
	if fine {
		return false, ambiguous, ""
	}
	return missing && reason == "", ambiguous, reason
}

// duplicateItemLabel reports whether two panels.items entries of a
// SmallMultiple have the label.
func duplicateItemLabel(multiples []smallMultipleLintSpec, label string) bool {
	for _, m := range multiples {
		count := 0
		for _, item := range m.Panels.Items {
			if item.Label == label {
				count++
			}
		}
		if count > 1 {
			return true
		}
	}
	return false
}

type annotationEnd struct {
	field  string
	target schema.AnnotationTarget
}

func annotationEnds(a schema.AnnotationSpec) []annotationEnd {
	ends := []annotationEnd{{"target", a.Target}}
	if a.To != nil {
		ends = append(ends, annotationEnd{"to", *a.To})
	}
	return ends
}

func forEachAnnotation(docs []Document, fn func(Document, schema.AnnotationSpec)) {
	for _, doc := range docs {
		if doc.Kind != schema.KindAnnotation {
			continue
		}
		if a, err := annotation.Parse(doc.Raw); err == nil {
			fn(doc, a)
		}
	}
}

// forEachListedName runs check over every name in every list and reports each
// list and name once, however many artefacts show the page.
func forEachListedName(docs []Document, check func(annotationView, *annotationPageView, annotationListUse, string) (ruleID, message string)) []Finding {
	seen := map[string]bool{}
	var findings []Finding
	for _, view := range annotationViews(docs) {
		for _, page := range view.pages {
			for _, list := range page.lists {
				for i, name := range list.spec.Annotations {
					ruleID, message := check(view, page, list, name)
					key := fmt.Sprintf("%s\x00%d\x00%s\x00%s", list.file, list.docIdx, list.path, name)
					if ruleID == "" || seen[key] {
						continue
					}
					seen[key] = true
					findings = append(findings, Finding{
						RuleID:   ruleID,
						Message:  message,
						File:     list.file,
						DocIdx:   list.docIdx,
						Path:     fmt.Sprintf("%s.annotations[%d]", list.path, i),
						Severity: "error",
					})
				}
			}
		}
	}
	return findings
}

// annotationView is what one ReportArtefact renders.
type annotationView struct {
	artefact    string
	annotations map[string]Document
	pages       []*annotationPageView
}

// annotationPageView is what one page holds.
type annotationPageView struct {
	doc Document
	// slots holds the components with a slot, the only possible targets.
	slots map[string]bool
	// nested holds the children of a Grid or a Tree.
	nested map[string]bool
	// bindings maps a component to the dataset of each place it sits, "" when
	// that place binds none or several.
	bindings map[string][]string
	// specs maps a component to its spec in each place it sits, like bindings.
	specs map[string][]json.RawMessage
	// multiples maps a SmallMultiple to its spec in each place it sits.
	multiples map[string][]smallMultipleLintSpec
	lists     annotationListUses
}

type annotationListUse struct {
	file   string
	docIdx int
	path   string
	spec   schema.AnnotationListSpec
}

type annotationListUses []annotationListUse

// show reports whether a list on the page shows the annotation.
func (l annotationListUses) show(name string) bool {
	for _, list := range l {
		if len(list.spec.Annotations) == 0 {
			return true
		}
		for _, listed := range list.spec.Annotations {
			if listed == name {
				return true
			}
		}
	}
	return false
}

// annotationViews builds one view per ReportArtefact, after constraint and page
// filtering, or one view over everything when the project has none.
func annotationViews(docs []Document) []annotationView {
	var views []annotationView
	for _, doc := range docs {
		if doc.Kind != "ReportArtefact" {
			continue
		}
		ctx := artefactConstraintContext(doc)
		if ctx == nil {
			continue
		}
		var payload struct {
			Spec struct {
				LayoutPages config.LayoutPagesOrRefs `json:"layoutPages"`
			} `json:"spec"`
		}
		if json.Unmarshal(doc.Raw, &payload) != nil {
			continue
		}
		format := getArtefactFormat(doc.Raw)
		selected := func(page Document) bool {
			return layoutPageMatchesFormat(getPageFormat(page.Raw), format) && pageSelected(payload.Spec.LayoutPages, page.Name)
		}
		views = append(views, annotationViewFor(doc.Name, docs, ctx, selected))
	}
	if len(views) == 0 {
		views = append(views, annotationViewFor("", docs, nil, nil))
	}
	return views
}

func artefactConstraintContext(doc Document) *spec.ConstraintContext {
	specMap, err := spec.ToMap(doc.Raw)
	if err != nil {
		return nil
	}
	return &spec.ConstraintContext{Labels: doc.Labels, Spec: specMap, Mode: spec.ModeBuild, ArtefactKind: "report"}
}

func annotationViewFor(artefact string, docs []Document, ctx *spec.ConstraintContext, selected func(Document) bool) annotationView {
	view := annotationView{artefact: artefact, annotations: map[string]Document{}}
	for _, doc := range docs {
		if doc.Kind == schema.KindAnnotation && docIncluded(doc, ctx) {
			view.annotations[doc.Name] = doc
		}
	}
	view.pages = walkAnnotationPages(docs, ctx, selected)
	return view
}

func docIncluded(doc Document, ctx *spec.ConstraintContext) bool {
	if ctx == nil || len(doc.Constraints) == 0 {
		return true
	}
	match, err := spec.EvaluateParsedConstraintsWithContext(doc.Constraints, ctx, doc.Kind, doc.Name)
	return err == nil && match
}

// walkAnnotationPages collects what each rendered page holds. A nil ctx keeps
// everything.
func walkAnnotationPages(docs []Document, ctx *spec.ConstraintContext, selected func(Document) bool) []*annotationPageView {
	refs := map[string]Document{}
	for _, doc := range docs {
		if docIncluded(doc, ctx) {
			refs[annotation.Key(doc.Kind, doc.Name)] = doc
		}
	}
	var pages []*annotationPageView
	for _, doc := range docs {
		if doc.Kind != "LayoutPage" || !docIncluded(doc, ctx) || (selected != nil && !selected(doc)) {
			continue
		}
		var payload struct {
			Spec struct {
				Children []layoutChildSpec `json:"children"`
			} `json:"spec"`
		}
		if json.Unmarshal(doc.Raw, &payload) != nil {
			continue
		}
		page := &annotationPageView{doc: doc, slots: map[string]bool{}, nested: map[string]bool{}, bindings: map[string][]string{}, specs: map[string][]json.RawMessage{}, multiples: map[string][]smallMultipleLintSpec{}}
		page.walk(payload.Spec.Children, doc, "spec.children", ctx, refs, map[string]bool{})
		pages = append(pages, page)
	}
	return pages
}

func (p *annotationPageView) walk(children []layoutChildSpec, owner Document, basePath string, ctx *spec.ConstraintContext, refs map[string]Document, cards map[string]bool) {
	for i, child := range children {
		if !childIncluded(child, ctx) {
			continue
		}
		childPath := fmt.Sprintf("%s[%d]", basePath, i)
		name := child.Ref
		if name == "" {
			name = child.Metadata.Name
		}
		key := annotation.Key(child.Kind, name)
		referenced, isRef := refs[key]
		if child.Ref != "" && !isRef {
			continue // missing or filtered: the child does not render
		}

		effective := child.Spec
		if child.Ref != "" {
			effective = mergedSpec(referenced, child.Spec)
		}

		switch child.Kind {
		case schema.KindAnnotationList:
			p.addList(child, owner, childPath, referenced, effective)
			continue
		case schema.KindLayoutCard:
			p.walkCard(child, owner, childPath, referenced, effective, ctx, refs, cards)
			continue
		}
		if name != "" {
			p.slots[key] = true
			p.bindings[key] = append(p.bindings[key], annotation.Binding(effective))
			p.specs[key] = append(p.specs[key], effective)
			var multiple smallMultipleLintSpec
			if child.Kind == schema.KindSmallMultiple && json.Unmarshal(effective, &multiple) == nil {
				// the panels draw the document base.ref names, with base.spec on top
				if multiple.Base.Ref != "" {
					if base, ok := refs[annotation.Key(multiple.Base.Kind, multiple.Base.Ref)]; ok {
						multiple.Base.Spec = mergedSpec(base, multiple.Base.Spec)
					} else {
						multiple.baseUnknown = true
					}
				}
				p.multiples[key] = append(p.multiples[key], multiple)
			}
		}
		if child.Kind == schema.KindGrid || child.Kind == schema.KindTree || child.Kind == schema.KindSmallMultiple {
			p.addNested(effective)
		}
		if child.Kind == schema.KindGrid {
			p.addGridChildren(effective, ctx, refs)
		}
		if child.Kind == schema.KindTree {
			p.addTreeNodes(effective, refs)
		}
	}
}

func childIncluded(child layoutChildSpec, ctx *spec.ConstraintContext) bool {
	if ctx == nil || len(child.Metadata.Constraints) == 0 {
		return true
	}
	constraints, err := spec.ParseMixedConstraints(child.Metadata.Constraints)
	if err != nil {
		return ctx.KeepUnknown
	}
	match, err := spec.EvaluateParsedConstraintsWithContext(constraints, ctx, child.Kind, child.Metadata.Name)
	return err == nil && match
}

func (p *annotationPageView) addList(child layoutChildSpec, owner Document, childPath string, referenced Document, effective json.RawMessage) {
	use := annotationListUse{file: owner.File, docIdx: owner.Position, path: childPath + ".spec"}
	if child.Ref != "" && !overrides(child.Spec, "annotations") {
		use = annotationListUse{file: referenced.File, docIdx: referenced.Position, path: "spec"}
	}
	if len(effective) > 0 && json.Unmarshal(effective, &use.spec) != nil {
		use.spec = schema.AnnotationListSpec{}
	}
	p.lists = append(p.lists, use)
}

func (p *annotationPageView) walkCard(child layoutChildSpec, owner Document, childPath string, referenced Document, effective json.RawMessage, ctx *spec.ConstraintContext, refs map[string]Document, cards map[string]bool) {
	basePath := childPath + ".spec.children"
	if child.Ref != "" {
		if cards[child.Ref] {
			return
		}
		cards[child.Ref] = true
		defer delete(cards, child.Ref)
		if !overrides(child.Spec, "children") {
			owner, basePath = referenced, "spec.children"
		}
	}
	var card struct {
		Children []layoutChildSpec `json:"children"`
	}
	if json.Unmarshal(effective, &card) == nil {
		p.walk(card.Children, owner, basePath, ctx, refs, cards)
	}
}

// overrides reports whether the spec of a ref child sets a field, so that a
// finding about it belongs where the child is written.
func overrides(childSpec json.RawMessage, field string) bool {
	var fields map[string]json.RawMessage
	if len(childSpec) == 0 || json.Unmarshal(childSpec, &fields) != nil {
		return false
	}
	_, ok := fields[field]
	return ok
}

// addGridChildren records the direct children of a Grid as slots: each of them
// can be a target. A card in a cell and what sits in it stay nested.
func (p *annotationPageView) addGridChildren(raw json.RawMessage, ctx *spec.ConstraintContext, refs map[string]Document) {
	var grid struct {
		Children []layoutChildSpec `json:"children"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &grid) != nil {
		return
	}
	for _, child := range grid.Children {
		if child.Kind == schema.KindLayoutCard || !childIncluded(child, ctx) {
			continue
		}
		name := child.Ref
		if name == "" {
			name = child.Metadata.Name
		}
		if name == "" {
			continue
		}
		key := annotation.Key(child.Kind, name)
		referenced, isRef := refs[key]
		if child.Ref != "" && !isRef {
			continue
		}
		effective := child.Spec
		if child.Ref != "" {
			effective = mergedSpec(referenced, child.Spec)
		}
		p.slots[key] = true
		p.bindings[key] = append(p.bindings[key], annotation.Binding(effective))
		p.specs[key] = append(p.specs[key], effective)
		if child.Kind == schema.KindGrid {
			p.addGridChildren(effective, ctx, refs)
		}
		if child.Kind == schema.KindTree {
			p.addTreeNodes(effective, refs)
		}
	}
}

// addTreeNodes records the nodes of a Tree that render a document by ref:
// each of them can be a target, like a direct child of a Grid. A card and
// what sits in it cannot.
func (p *annotationPageView) addTreeNodes(raw json.RawMessage, refs map[string]Document) {
	var tree struct {
		Nodes []struct {
			Kind string          `json:"kind"`
			Ref  string          `json:"ref"`
			Spec json.RawMessage `json:"spec"`
		} `json:"nodes"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &tree) != nil {
		return
	}
	for _, node := range tree.Nodes {
		if node.Ref == "" || node.Kind == schema.KindLayoutCard {
			continue
		}
		key := annotation.Key(node.Kind, node.Ref)
		referenced, ok := refs[key]
		if !ok {
			continue
		}
		effective := mergedSpec(referenced, node.Spec)
		p.slots[key] = true
		p.bindings[key] = append(p.bindings[key], annotation.Binding(effective))
		p.specs[key] = append(p.specs[key], effective)
	}
}

// addNested records every component named below a Grid or a Tree.
func (p *annotationPageView) addNested(raw json.RawMessage) {
	var v any
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return
	}
	var visit func(any)
	visit = func(node any) {
		switch t := node.(type) {
		case []any:
			for _, e := range t {
				visit(e)
			}
		case map[string]any:
			if kind, ok := t["kind"].(string); ok {
				if ref, _ := t["ref"].(string); ref != "" {
					p.nested[annotation.Key(kind, ref)] = true
				} else if meta, ok := t["metadata"].(map[string]any); ok {
					if name, _ := meta["name"].(string); name != "" {
						p.nested[annotation.Key(kind, name)] = true
					}
				}
			}
			for _, e := range t {
				visit(e)
			}
		}
	}
	visit(v)
}

// mergedSpec is the spec a ref child renders with, as in the renderer.
func mergedSpec(doc Document, override json.RawMessage) json.RawMessage {
	base := specOf(doc)
	if len(override) == 0 {
		return base
	}
	merged, err := ref.MergeSpec(base, override)
	if err != nil {
		return base
	}
	return merged
}

// sumFieldsOpen reports a spec whose sums, sumTitle or level still has a
// ${...} placeholder: a param of a referenced document or the index of a panel.
func sumFieldsOpen(cell json.RawMessage) bool {
	var p struct {
		Sums     json.RawMessage `json:"sums"`
		SumTitle json.RawMessage `json:"sumTitle"`
		Level    json.RawMessage `json:"level"`
	}
	if json.Unmarshal(cell, &p) != nil {
		return false
	}
	for _, field := range []json.RawMessage{p.Sums, p.SumTitle, p.Level} {
		if bytes.Contains(field, []byte("${")) {
			return true
		}
	}
	return false
}

// overlaySpec is base with the fields of over on top. One of them can be empty.
func overlaySpec(base, over json.RawMessage) json.RawMessage {
	if len(over) == 0 {
		return base
	}
	if len(base) == 0 {
		return over
	}
	merged, err := ref.MergeSpec(base, over)
	if err != nil {
		return base
	}
	return merged
}

func specOf(doc Document) json.RawMessage {
	var payload struct {
		Spec json.RawMessage `json:"spec"`
	}
	if json.Unmarshal(doc.Raw, &payload) != nil {
		return nil
	}
	return payload.Spec
}

// pageSelected applies the layoutPages of an artefact or a live route. No
// entry selects every page, as in the pipeline.
func pageSelected(refs config.LayoutPagesOrRefs, name string) bool {
	if len(refs) == 0 {
		return true
	}
	for _, ref := range refs {
		if ok, err := path.Match(ref.Page, name); ref.Page == name || (err == nil && ok) {
			return true
		}
	}
	return false
}

// liveRoute is one route of a LiveReportArtefact: the context it renders in and
// the pages it serves.
type liveRoute struct {
	artefact string
	ctx      *spec.ConstraintContext
	selected func(Document) bool
}

func liveRoutes(docs []Document) []liveRoute {
	reports := map[string]Document{}
	for _, doc := range docs {
		if doc.Kind == "ReportArtefact" {
			reports[doc.Name] = doc
		}
	}
	var out []liveRoute
	for _, doc := range docs {
		if doc.Kind != "LiveReportArtefact" {
			continue
		}
		var payload struct {
			Spec config.LiveReportArtefactSpec `json:"spec"`
		}
		if json.Unmarshal(doc.Raw, &payload) != nil {
			continue
		}
		// Sorted: the first route to show a list words its finding.
		for _, path := range slices.Sorted(maps.Keys(payload.Spec.Routes)) {
			r := payload.Spec.Routes[path]
			route := liveRoute{artefact: doc.Name}
			refs := r.LayoutPages
			if r.Artifact != "" {
				report, ok := reports[r.Artifact]
				if !ok {
					continue
				}
				if route.ctx = artefactConstraintContext(report); route.ctx == nil {
					continue
				}
				var artefact struct {
					Spec struct {
						LayoutPages config.LayoutPagesOrRefs `json:"layoutPages"`
					} `json:"spec"`
				}
				if json.Unmarshal(report.Raw, &artefact) != nil {
					continue
				}
				refs = artefact.Spec.LayoutPages
			} else {
				// Without an artefact the LiveReportArtefact counts, and what it
				// cannot decide stays in.
				if route.ctx = artefactConstraintContext(doc); route.ctx == nil || len(refs) == 0 {
					continue
				}
				route.ctx.KeepUnknown = true
			}
			route.ctx.Mode = spec.ModeServe
			route.selected = func(page Document) bool { return pageSelected(refs, page.Name) }
			out = append(out, route)
		}
	}
	return out
}

// AnnotationFindings runs the checks of one Annotation that need no data: both
// ends are on a page, and its text has a list.
func AnnotationFindings(docs []Document, name string) []Finding {
	own := map[string]bool{}
	key := func(file string, position int) string { return fmt.Sprintf("%s\x00%d", file, position) }
	for _, d := range docs {
		if d.Kind == schema.KindAnnotation && d.Name == name {
			own[key(d.File, d.Position)] = true
		}
	}
	var out []Finding
	for _, rule := range []Rule{annotationTargetMissing, annotationArrowPages, annotationUnlisted} {
		for _, f := range rule.Check(context.Background(), docs) {
			if own[key(f.File, f.DocIdx)] {
				out = append(out, f)
			}
		}
	}
	return out
}

// ListsNaming returns the pages with an AnnotationList that names an
// annotation, once each.
func ListsNaming(docs []Document, name string) []string {
	var pages []string
	forEachListedName(docs, func(_ annotationView, page *annotationPageView, _ annotationListUse, listed string) (string, string) {
		if listed == name && !slices.Contains(pages, page.doc.Name) {
			pages = append(pages, page.doc.Name)
		}
		return "", ""
	})
	return pages
}

// LiveArtefactsWith returns the LiveReportArtefacts that show a component.
func LiveArtefactsWith(docs []Document, kind, name string) []string {
	var out []string
	for _, route := range liveRoutes(docs) {
		for _, page := range walkAnnotationPages(docs, route.ctx, route.selected) {
			if page.slots[annotation.Key(kind, name)] && !slices.Contains(out, route.artefact) {
				out = append(out, route.artefact)
			}
		}
	}
	return out
}
