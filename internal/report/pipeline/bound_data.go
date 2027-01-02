package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datacheck"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

// DataChecks configures the checks a build makes on the data that its drawn
// components bind. The preview and serve do not use them.
type DataChecks struct {
	// Lint finds the names that components bind and that stand for no data. The
	// render fails for those that are errors in its [lint] table. May be nil,
	// then the names are not checked.
	Lint *lint.Runner
	// OnFinding receives what does not fail the build: a scenario column that
	// the rows do not have, a filter that compares a day with a time, a running
	// total that is added up again, and a name or a DataSource error that is a
	// warning. May be nil, then the rows are not checked.
	OnFinding func(lint.Finding)
	// KindProvider supplies plugin kinds for the column check. May be nil.
	KindProvider config.KindProvider
}

// FindingError is a finding as an error that fails a build. Its text starts with
// the place of the finding, relative to root.
func FindingError(root string, f lint.Finding) error {
	return &config.SourceError{
		File: f.File, Position: f.DocIdx, Line: f.Line, Column: f.Column,
		Err: fmt.Errorf("%s:%d:%d: %s", pathutil.RelPath(root, f.File), f.Line, f.Column, f.Message),
	}
}

// drawnData is what a render drew and the data that it has for it.
type drawnData struct {
	// docs are the documents of the render, allDocs also those that constraints
	// leave out. drawn are the documents with the drawn components.
	docs, allDocs, drawn []config.Document
	// bound has the dataset names that the components read, as they write them.
	bound map[string]bool
	// given has, for a ScreenshotArtefact, the names of bound that do not need a
	// parameter without a value. Another wrong name is a warning there.
	given   map[string]bool
	results []dataset.Result
	sources []datasource.Result
	diags   []datasource.Diagnostic
}

// checkRows reports the scenario columns that the components of the pages in
// docs, and those in more, read and the loaded rows do not have, the filters that
// do not fit the dates in the rows, and the sums that they add up again. Rows that are missing say nothing about
// the columns.
func (c DataChecks) checkRows(ctx context.Context, d drawnData, docs []config.Document, constraintCtx *spec.ConstraintContext, more []datacheck.Component) {
	if c.OnFinding == nil {
		return
	}
	columns, rows := map[string][]string{}, map[string][]byte{}
	// A component can name both with and without the "$".
	bound := func(name string) bool { return d.bound[name] || d.bound["$"+name] }
	for _, r := range d.results {
		if bound(r.Name) {
			columns[r.Name], rows[r.Name] = rowColumns(r.Data, true), r.Data
		}
	}
	for _, r := range d.sources {
		if bound(r.Name) {
			columns["$"+r.Name], rows["$"+r.Name] = rowColumns(r.Data, false), r.Data
		}
	}
	for _, r := range d.results {
		if columns["$"+r.Name] != nil { // which of the two the engine shows is not known
			delete(columns, r.Name)
			delete(columns, "$"+r.Name)
			delete(rows, r.Name)
			delete(rows, "$"+r.Name)
		}
	}
	data := &datacheck.Loaded{Columns: columns, Rows: func(binding string) []byte { return rows[binding] }}
	for _, f := range datacheck.CheckLoaded(ctx, docs, data, constraintCtx, c.KindProvider, more) {
		c.OnFinding(f)
	}
}

// checkPages is checkRows for the drawn pages of a report.
func (c DataChecks) checkPages(ctx context.Context, d drawnData, facts *render.Facts, constraintCtx *spec.ConstraintContext) {
	docs := slices.DeleteFunc(slices.Clone(d.docs), func(doc config.Document) bool {
		return doc.Kind == "DocumentArtefact" || doc.Kind == "LayoutPage" && !slices.ContainsFunc(d.drawn, func(o config.Document) bool { return o.Kind == doc.Kind && o.Name == doc.Name })
	})
	var treeRefs []datacheck.Component
	if facts != nil {
		for _, f := range facts.Components {
			if f.Ref != "" && f.ID == "" {
				treeRefs = append(treeRefs, datacheck.Component{Kind: f.Kind, Ref: f.Ref, Spec: f.Spec, Datasets: f.Datasets, Containers: f.Containers})
			}
		}
	}
	c.checkRows(ctx, d, docs, constraintCtx, treeRefs)
}

// checkDocument makes the checks for a DocumentArtefact. Its Markdown draws the
// component documents in d.drawn as they are.
func (c DataChecks) checkDocument(ctx context.Context, root string, d drawnData, artefact config.Document, tolerant bool) error {
	components := d.drawn
	d.bound = map[string]bool{}
	for name := range lint.DatasetNames(lint.DocumentsFromConfig(d.allDocs), lint.DocumentsFromConfig(components)) {
		// The render loads a source that is named without "$" too.
		if slices.ContainsFunc(d.diags, func(diag datasource.Diagnostic) bool { return diag.Datasource == name }) &&
			!slices.ContainsFunc(d.docs, func(doc config.Document) bool { return doc.Kind == "DataSet" && doc.Name == name }) {
			name = "$" + name
		}
		d.bound[name] = true
	}
	var drawn []datacheck.Component
	for _, doc := range lint.DocumentsFromConfig(components) {
		var payload struct {
			Spec json.RawMessage `json:"spec"`
		}
		var bound struct {
			Dataset spec.DatasetList `json:"dataset"`
		}
		if json.Unmarshal(doc.Raw, &payload) == nil && json.Unmarshal(payload.Spec, &bound) == nil {
			drawn = append(drawn, datacheck.Component{Kind: doc.Kind, Ref: doc.Name, Spec: payload.Spec, Datasets: bound.Dataset.Strings()})
		}
	}
	d.drawn = append(slices.Clone(components), artefact) // the artefact has the refs
	if err := c.checkBound(root, d, tolerant); err != nil {
		return err
	}
	c.checkRows(ctx, d, components, nil, drawn)
	return nil
}

// rowColumns returns the keys of a JSON array of rows. The rows of a DataSet
// all have the same keys, so the first one is enough.
func rowColumns(data []byte, uniform bool) []string {
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return nil
	}
	keys := map[string]bool{}
	for dec.More() {
		var row map[string]json.RawMessage
		if dec.Decode(&row) != nil {
			return nil
		}
		for key := range row {
			keys[key] = true
		}
		if uniform {
			break
		}
	}
	return slices.Collect(maps.Keys(keys))
}

// withMarkedParams returns docs with the value "?" for every parameter that a
// ScreenshotArtefact leaves without one: those of a page, also with a default,
// and those of a component without a default.
func withMarkedParams(docs []config.Document) []config.Document {
	mark := "?"
	out := slices.Clone(docs)
	for i, doc := range out {
		marks := map[string]string{}
		out[i].Params = slices.Clone(doc.Params)
		for j, p := range doc.Params {
			marks[p.Name] = mark
			if _, inEnv := config.EnvLookup()(p.Name); p.Default == nil && !inEnv {
				out[i].Params[j].Default = &mark
			}
		}
		if doc.Kind == "LayoutPage" {
			out[i].Raw, _ = config.ExpandDocParams(doc.Raw, doc.Params, marks)
		}
	}
	return out
}

// withUnsetParams returns drawn with "${NAME}" in the pages where a parameter has
// no value. The render draws an empty text there. all has the pages as written.
func withUnsetParams(drawn, all []config.Document) []config.Document {
	out := slices.Clone(drawn)
	for i, page := range out {
		written := slices.IndexFunc(all, func(doc config.Document) bool {
			return doc.Kind == page.Kind && doc.File == page.File && doc.Position == page.Position
		})
		if page.Kind != "LayoutPage" || written < 0 || len(page.PageParams) == len(page.Params) {
			continue
		}
		raw, _ := config.ExpandVars(string(all[written].Raw), func(name string) (string, bool) {
			if value, ok := page.PageParams[name]; ok {
				return value, true
			}
			if slices.ContainsFunc(page.Params, func(p config.LayoutPageParamSpec) bool { return p.Name == name }) {
				return "${" + name + "}", true
			}
			return config.EnvLookup()(name)
		})
		out[i].Raw = json.RawMessage(raw)
	}
	return out
}

// checkBound returns the errors of the data that the drawn components bind: a
// name that stands for nothing, and a DataSource that could not be read. With
// tolerant the second is a finding.
func (c DataChecks) checkBound(root string, d drawnData, tolerant bool) error {
	hasRows := func(name string) bool {
		return slices.ContainsFunc(d.results, func(r dataset.Result) bool { return r.Name == name }) ||
			slices.ContainsFunc(d.sources, func(r datasource.Result) bool { return r.Name == name })
	}
	var errs []error
	var empty []string
	for _, name := range slices.Sorted(maps.Keys(d.bound)) {
		if !hasRows(strings.TrimPrefix(name, "$")) {
			empty = append(empty, name)
		}
	}
	if c.Lint != nil && len(empty) > 0 {
		drawn := d.drawn
		if d.bound[""] {
			drawn = withUnsetParams(drawn, d.allDocs)
		}
		for _, f := range c.Lint.UndefinedDatasets(lint.DocumentsFromConfig(d.allDocs), lint.DocumentsFromConfig(drawn), empty) {
			if f.Severity == "error" && d.given != nil && !d.given[f.Dataset] {
				f.Severity = "warning"
			}
			if f.Severity == "error" {
				f.Message += " (" + f.RuleID + ")"
				errs = append(errs, FindingError(root, f))
			} else if c.OnFinding != nil {
				c.OnFinding(f)
			}
		}
	}
	failed := map[string]bool{}
	for _, diag := range d.diags {
		if diag.Stage == "dataset" || !d.bound["$"+diag.Datasource] || hasRows(diag.Datasource) || failed[diag.Datasource] {
			continue
		}
		failed[diag.Datasource] = true // the first error is the reason of the others
		i := slices.IndexFunc(d.docs, func(doc config.Document) bool {
			return doc.Name == diag.Datasource && (doc.Kind == "DataSource" || !schema.IsBuiltinKind(doc.Kind))
		})
		if i < 0 {
			continue
		}
		f := datacheck.SourceErrorFinding(d.docs[i], diag.Err)
		if !tolerant {
			errs = append(errs, FindingError(root, f))
		} else if c.OnFinding != nil {
			// The log line has the reason. It can hold resolved secrets, and the
			// fact sheet must not.
			f.Severity = "warning"
			f.Message, _, _ = strings.Cut(f.Message, ": ")
			c.OnFinding(f)
		}
	}
	return errors.Join(errs...)
}
