package render

import (
	"context"
	"strings"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/spec"
)

// Uses is what the LayoutPages of a set of documents use.
type Uses struct {
	// Data has the names that the components bind, "$x" for a DataSource.
	Data map[string]bool
	// Read is Data without the names that no drawn component reads: the dataset
	// of a SmallMultiple can be one of them. It has "" when a table or a chart got
	// an empty name, as from a parameter without a value.
	Read map[string]bool
	// AnyData is true when a plugin draws a component. It can read every
	// DataSet, and nothing says which.
	AnyData bool
	// Docs are the pages and the documents that a ref names.
	Docs []config.Document
}

// FindUses walks the LayoutPages of docs as GenerateFrameAndContext does, but
// calls no plugin and logs nothing. It skips what cannot be rendered, the
// render reports it. results are the DataSets that ran so far: their rows can
// bind more data.
func FindUses(ctx context.Context, docs []config.Document, results []dataset.Result, renderFormat string, constraintCtx *spec.ConstraintContext, allDocs []config.Document) Uses {
	rc := newRenderCtx(logx.WithLogger(ctx, logx.Nop()), docs, constraintCtx, allDocs, nil, nil, "")
	rc.withDatasetResults(results)
	rc.dataRefs = map[string]bool{}
	rc.uses = &Uses{Data: rc.dataRefs, Read: map[string]bool{}}
	for _, doc := range docs {
		if doc.Kind != "LayoutPage" {
			continue
		}
		if _, matched, err := renderLayoutPage(doc.Raw, doc.Name, renderFormat, "", rc); matched || err != nil {
			rc.uses.Docs = append(rc.uses.Docs, doc)
		}
	}
	return *rc.uses
}

// boundDatasources is collectReferencedDatasources with the names that only a
// render knows: the value of a parameter, and a card in a Tree node.
func boundDatasources(ctx context.Context, docs []config.Document, results []dataset.Result, renderFormat string, constraintCtx *spec.ConstraintContext, allDocs []config.Document) map[string]bool {
	refs := collectReferencedDatasources(docs, allDocs)
	for name := range FindUses(ctx, docs, results, renderFormat, constraintCtx, allDocs).Data {
		if source, isSource := strings.CutPrefix(name, "$"); isSource {
			refs[source] = true
		}
	}
	return refs
}

// BindsDataSet reports whether a component binds the DataSet name. The engine
// reads "$x" and "x" from one table namespace, so "$x" also binds a DataSet x.
func (u Uses) BindsDataSet(name string) bool { return u.Data[name] || u.Data["$"+name] }

// skipBroken drops the error of a child while FindUses runs, so the rest of the
// page counts.
func (rc *renderCtx) skipBroken(err error) error {
	if rc != nil && rc.uses != nil {
		return nil
	}
	return err
}
