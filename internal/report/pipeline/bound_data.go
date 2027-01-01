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
	// Undefined has an error for each dataset name that stands for nothing, as
	// a component writes it. The render fails with it when it draws such a
	// component.
	Undefined map[string]error
	// OnFinding receives what does not fail the build: a scenario column that
	// the rows do not have, and a DataSource error that was made a warning. May
	// be nil, then the columns are not checked.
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

// checkScenarios reports the scenario columns that the components of the drawn
// pages read and the loaded rows do not have. Rows that are missing say nothing
// about the columns.
func (c DataChecks) checkScenarios(ctx context.Context, docs []config.Document, uses render.Uses, results []dataset.Result, sources []datasource.Result, constraintCtx *spec.ConstraintContext) {
	if c.OnFinding == nil {
		return
	}
	columns := map[string][]string{}
	for _, r := range results {
		if uses.Data[r.Name] {
			columns[r.Name] = rowColumns(r.Data, true)
		}
	}
	for _, r := range sources {
		if uses.Data["$"+r.Name] {
			columns["$"+r.Name] = rowColumns(r.Data, false)
		}
	}
	checked := slices.DeleteFunc(slices.Clone(docs), func(doc config.Document) bool {
		return doc.Kind == "LayoutPage" && !slices.ContainsFunc(uses.Docs, func(d config.Document) bool { return d.Kind == doc.Kind && d.Name == doc.Name })
	})
	for _, f := range datacheck.ScenarioColumns(ctx, checked, columns, constraintCtx, c.KindProvider) {
		c.OnFinding(f)
	}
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

// checkBound returns the errors of the data in bound, the names that the drawn
// components bind: a name that stands for nothing, and a DataSource that could
// not be read. With tolerant the second is a finding.
func (c DataChecks) checkBound(root string, bound map[string]bool, docs []config.Document, results []dataset.Result, sources []datasource.Result, diags []datasource.Diagnostic, tolerant bool) error {
	hasRows := func(name string) bool {
		return slices.ContainsFunc(results, func(r dataset.Result) bool { return r.Name == name }) ||
			slices.ContainsFunc(sources, func(r datasource.Result) bool { return r.Name == name })
	}
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(c.Undefined)) {
		if bound[name] && !hasRows(strings.TrimPrefix(name, "$")) {
			errs = append(errs, c.Undefined[name])
		}
	}
	failed := map[string]bool{}
	for _, d := range diags {
		if d.Stage == "dataset" || !bound["$"+d.Datasource] || hasRows(d.Datasource) || failed[d.Datasource] {
			continue
		}
		failed[d.Datasource] = true // the first error is the reason of the others
		i := slices.IndexFunc(docs, func(doc config.Document) bool {
			return doc.Name == d.Datasource && (doc.Kind == "DataSource" || !schema.IsBuiltinKind(doc.Kind))
		})
		if i < 0 {
			continue
		}
		f := datacheck.SourceErrorFinding(docs[i], d.Err)
		if !tolerant {
			errs = append(errs, FindingError(root, f))
		} else if c.OnFinding != nil {
			// The log line has the reason. It can hold resolved secrets, and the
			// fact sheet must not.
			f.Severity = "warning"
			f.Message = fmt.Sprintf("DataSource %q cannot be read, so the components that bind it show no data", d.Datasource)
			c.OnFinding(f)
		}
	}
	return errors.Join(errs...)
}
