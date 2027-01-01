package pipeline

import (
	"context"
	"slices"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datacheck"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/spec"
)

// LintFilters is the check of the filters that a build makes, for bino lint. It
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
		if _, both := loaded[doc.Name]; both { // which of the two the engine shows is not known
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
	return datacheck.CheckLoaded(ctx, lintPages(docs), datacheck.Loaded{Rows: rows}, nil, kinds, nil)
}

// lintPages returns docs with the LayoutPages as the ReportArtefacts draw them,
// one for each set of params. A page that no artefact selects has its defaults.
func lintPages(docs []config.Document) []config.Document {
	artefacts, err := config.CollectArtefacts(docs)
	if err != nil {
		return nil
	}
	var out []config.Document
	for _, doc := range docs {
		if doc.Kind != "LayoutPage" {
			out = append(out, doc)
		} else if !slices.ContainsFunc(artefacts, func(a config.Artifact) bool { return layoutPageListed(a.Spec.LayoutPages, doc.Name) }) {
			if page, err := expandLayoutPageWithParams(doc, nil); err == nil {
				out = append(out, page)
			}
		}
	}
	for _, a := range artefacts {
		if !drawsAll(docs, a) {
			continue
		}
		pages, err := selectLayoutPagesByRefs(docs, a.Spec.LayoutPages)
		if err != nil {
			continue
		}
		for _, page := range pages {
			if page.Kind == "LayoutPage" && !slices.ContainsFunc(out, func(o config.Document) bool { return o.Kind == page.Kind && o.Name == page.Name }) {
				out = append(out, page)
			}
		}
	}
	return out
}

// drawsAll reports whether the constraints keep all docs for the artefact, in a
// build or in serve. Else docs are the set of another artefact.
func drawsAll(docs []config.Document, artefact config.Artifact) bool {
	return slices.ContainsFunc([]spec.Mode{spec.ModeBuild, spec.ModeServe}, func(mode spec.Mode) bool {
		kept, err := filterDocsByConstraints(docs, artefact, mode)
		return err == nil && len(kept) == len(docs)
	})
}
