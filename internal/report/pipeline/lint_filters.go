package pipeline

import (
	"bytes"
	"context"
	"maps"
	"slices"
	"strings"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datacheck"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/spec"
)

// LintFilters is the check of the filters, and of the sums that are added up
// again, that a build makes, for bino lint. It
// reads the rows of results, and those of a DataSource only when a filter on it
// can be wrong. docs is one set of datacheck.Variants.
func LintFilters(ctx context.Context, docs []config.Document, results []dataset.Result, kinds config.KindProvider) []lint.Finding {
	loaded := map[string][]byte{}
	for _, r := range results {
		loaded[r.Name] = r.Data
	}
	for _, doc := range docs {
		if doc.Kind != "DataSource" {
			continue
		}
		// With rows of both, which of the two the engine shows is not known. The
		// build loads those of the DataSource only when something binds them.
		bound := func(d config.Document) bool { return bytes.Contains(d.Raw, []byte(`"$`+doc.Name+`"`)) }
		if _, both := loaded[doc.Name]; both && slices.ContainsFunc(docs, bound) {
			loaded[doc.Name], loaded["$"+doc.Name] = nil, nil
		}
	}
	rows := func(binding string) []byte {
		data, ok := loaded[binding]
		if !ok && binding != "" && binding[0] == '$' {
			sources, _, _ := datasource.Collect(ctx, docs, &datasource.CollectOptions{Bound: func(name string) bool { return "$"+name == binding }}) //nolint:errcheck // the other checks report a source that cannot be read
			for _, r := range sources {
				data = r.Data
			}
			loaded[binding] = data
		}
		return data
	}
	data := &datacheck.Loaded{Rows: rows}
	views := lintViews(docs)
	findings := make([]lint.Finding, 0, len(views))
	for _, v := range views {
		findings = append(findings, datacheck.CheckLoaded(ctx, v.docs, data, v.constraintCtx, kinds, nil)...)
	}
	return datacheck.Dedupe(findings)
}

// lintView is what one artefact or route draws.
type lintView struct {
	docs          []config.Document
	constraintCtx *spec.ConstraintContext
}

// lintViews returns docs with the LayoutPages as each ReportArtefact draws them
// in a build or on a route, and as the layoutPages of a route select them. The
// last view has the pages that none of them selects, with their defaults, and
// what the Markdown of the DocumentArtefacts draws. Constraints can give these
// other documents than docs, so then there is no such view.
func lintViews(docs []config.Document) []lintView {
	artefacts, err := config.CollectArtefacts(docs)
	if err != nil {
		return nil
	}
	lives, err := config.CollectLiveArtefacts(docs)
	if err != nil {
		return nil
	}
	isPage := func(d config.Document) bool { return d.Kind == "LayoutPage" }
	// Constraints on an artefact do not count, as in datacheck.Variants.
	content := slices.DeleteFunc(slices.Clone(docs), func(d config.Document) bool { return strings.HasSuffix(d.Kind, "Artefact") })
	parts := slices.DeleteFunc(slices.Clone(content), isPage)
	// Without constraints on a child, a page is the same in each view.
	once := !slices.ContainsFunc(docs, func(d config.Document) bool { return bytes.Contains(d.Raw, []byte(`"constraints"`)) })
	seen := map[string]bool{}
	var views []lintView
	var selected []config.LayoutPagesOrRefs
	add := func(constraintCtx *spec.ConstraintContext, err error, refs config.LayoutPagesOrRefs) {
		selected = append(selected, refs)
		if err != nil {
			return
		}
		// A context that leaves out a document has another set of documents.
		kept, err := filterDocsByConstraintsWithContext(content, constraintCtx)
		if err != nil || len(kept) != len(content) {
			return
		}
		pages, err := selectLayoutPagesByRefs(slices.DeleteFunc(kept, func(d config.Document) bool { return !isPage(d) }), refs)
		if once {
			pages = slices.DeleteFunc(pages, func(d config.Document) bool { return seen[d.Name] })
			for _, page := range pages {
				seen[page.Name] = true
			}
		}
		if err == nil && len(pages) > 0 {
			views = append(views, lintView{append(slices.Clone(parts), pages...), constraintCtx})
		}
	}
	for _, a := range artefacts {
		constraintCtx, err := buildConstraintContext(a, spec.ModeBuild)
		add(constraintCtx, err, a.Spec.LayoutPages)
	}
	for _, live := range lives {
		for _, path := range slices.Sorted(maps.Keys(live.Spec.Routes)) {
			route := live.Spec.Routes[path]
			if len(route.LayoutPages) > 0 {
				constraintCtx, err := config.ServeConstraintContext(live.Document)
				add(constraintCtx, err, route.LayoutPages)
				continue
			}
			for _, a := range artefacts {
				if a.Document.Name == route.Artifact {
					constraintCtx, err := buildConstraintContext(a, spec.ModeServe)
					add(constraintCtx, err, a.Spec.LayoutPages)
				}
			}
		}
	}
	if slices.ContainsFunc(content, func(d config.Document) bool { return len(d.Constraints) > 0 }) {
		return views
	}
	// Only a ScreenshotArtefact can draw such a page. What its labels decide is
	// not known here, so these children are left out.
	rest := lintView{parts, &spec.ConstraintContext{Mode: spec.ModeBuild, ArtefactKind: "screenshot"}}
	for _, doc := range docs {
		switch {
		case doc.Kind == "DocumentArtefact":
			rest.docs = append(rest.docs, doc)
		case isPage(doc) && !slices.ContainsFunc(selected, func(refs config.LayoutPagesOrRefs) bool { return layoutPageListed(refs, doc.Name) }):
			if page, err := expandLayoutPageWithParams(doc, nil); err == nil {
				rest.docs = append(rest.docs, page)
			}
		}
	}
	return append(views, rest)
}
