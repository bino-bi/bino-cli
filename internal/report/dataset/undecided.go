package dataset

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/spec"
)

// UndecidedNames returns an error for each "Kind:Name" that several of docs
// have, when ctx kept one of them only because it cannot evaluate a constraint.
// Nothing says then which document counts. A DataSet that reads such a
// DataSource is in the result too. docs are the documents that ctx leaves in.
func UndecidedNames(docs []config.Document, ctx *spec.ConstraintContext) map[string]error {
	if ctx == nil || !ctx.KeepUnknown {
		return nil
	}
	strict := *ctx
	strict.KeepUnknown = false

	byName := map[string][]config.Document{}
	unknown := map[string]bool{}
	for _, doc := range docs {
		if doc.Name == "" {
			continue
		}
		key := doc.Kind + ":" + doc.Name
		byName[key] = append(byName[key], doc)
		if _, err := spec.EvaluateParsedConstraints(doc.Constraints, &strict); err != nil {
			unknown[key] = true
		}
	}

	undecided := map[string]error{}
	var sources []string
	for key := range unknown {
		same := byName[key]
		if len(same) < 2 {
			continue
		}
		a, b := same[0], same[1]
		undecided[key] = fmt.Errorf("%s %q is defined in %s #%d and %s #%d, and the LiveReportArtefact does not have the labels or spec fields that their constraints check",
			a.Kind, a.Name, a.File, a.Position, b.File, b.Position)
		if a.Kind == "DataSource" {
			sources = append(sources, a.Name)
		}
	}
	slices.Sort(sources)
	for _, doc := range docs {
		key := doc.Kind + ":" + doc.Name
		if doc.Kind != "DataSet" || undecided[key] != nil {
			continue
		}
		if i := slices.IndexFunc(sources, func(name string) bool { return ReadsSource(doc, name) }); i >= 0 {
			undecided[key] = fmt.Errorf("DataSet %q: %w", doc.Name, undecided["DataSource:"+sources[i]])
		}
	}
	return undecided
}

// WithoutUndecidedSecrets returns docs without the ConnectionSecrets in
// undecided and logs why. A source that needs one then fails. With both of
// them it would read with the credentials of either.
func WithoutUndecidedSecrets(ctx context.Context, docs []config.Document, undecided map[string]error) []config.Document {
	logged := map[string]bool{}
	return slices.DeleteFunc(slices.Clone(docs), func(doc config.Document) bool {
		err := undecided[doc.Kind+":"+doc.Name]
		if doc.Kind != "ConnectionSecret" || err == nil {
			return false
		}
		if !logged[doc.Name] {
			logged[doc.Name] = true
			logx.FromContext(ctx).Warnf("ConnectionSecret left out: %v", err)
		}
		return true
	})
}

// ReadsSource reports whether a DataSet names the DataSource as its source or
// dependency, or reads it in its query.
func ReadsSource(doc config.Document, name string) bool {
	s, err := parseDataSetSpec(doc.Raw)
	if err != nil {
		return false // running the DataSet reports it
	}
	if slices.Contains(s.effectiveDependencies(), name) {
		return true
	}
	prql := !s.Prql.IsEmpty()
	query := s.Query
	if prql {
		query = s.Prql
	}
	text, err := query.ResolveQuery(filepath.Dir(doc.File))
	return err == nil && spec.ReadsTable(text, name, prql)
}
