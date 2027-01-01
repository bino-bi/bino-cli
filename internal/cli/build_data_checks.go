package cli

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/pipeline"
)

// dataFindings collects what the renders of a build find in the data.
type dataFindings struct {
	runner *lint.Runner
	known  []lint.Finding // what lint found before the renders
	mu     sync.Mutex
	list   []lint.Finding
}

// dataChecks returns the checks for the builder. known are the findings of the
// lint run. Without lint there is no check.
func (d *dataFindings) dataChecks(known []lint.Finding, kinds config.KindProvider) pipeline.DataChecks {
	if d.runner == nil {
		return pipeline.DataChecks{}
	}
	d.known = known
	return pipeline.DataChecks{Lint: d.runner, OnFinding: d.add, KindProvider: kinds}
}

// add keeps a finding once: two artefacts can draw the same page, and lint can
// know it.
func (d *dataFindings) add(f lint.Finding) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, f := range d.runner.Apply([]lint.Finding{f}) {
		if !slices.Contains(d.list, f) && !slices.Contains(d.known, f) {
			d.list = append(d.list, f)
		}
	}
}

// report shows the findings of the renders and returns the warnings for the
// build log. Those include the dataset names that lint found and that did not
// fail the build.
func (d *dataFindings) report(out *Output, logger logx.Logger, root string, overlay *buildOverlay, lintFindings []lint.Finding) []string {
	found := overlay.projectFindings(d.list)
	if jl, ok := logger.(*logx.JSONLogger); ok {
		for _, f := range found {
			jl.Record("warn", f.Message, map[string]any{"rule": f.RuleID, "file": f.File, "line": f.Line, "column": f.Column})
		}
	} else {
		for _, w := range findingWarnings(root, found) {
			out.Warning(w)
		}
	}
	var undefined []lint.Finding
	for _, f := range overlay.projectFindings(lintFindings) {
		if f.RuleID == lint.RuleDatasetReference {
			undefined = append(undefined, f)
		}
	}
	return findingWarnings(root, append(undefined, found...))
}

// findingWarnings returns the findings as warnings for the build log.
func findingWarnings(root string, findings []lint.Finding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, fmt.Sprintf("%s:%d:%d: %s (%s)", pathutil.RelPath(root, f.File), f.Line, f.Column, f.Message, f.RuleID))
	}
	return out
}

// warnUndefinedDatasets logs the dataset names that nothing defines. serve goes
// on without them.
func warnUndefinedDatasets(ctx context.Context, logger logx.Logger, root string, docs []config.Document) {
	findings := lint.NewProjectRunner(root).RunRule(ctx, lint.RuleDatasetReference, lint.DocumentsFromConfig(docs))
	for _, w := range findingWarnings(root, findings) {
		logger.Warnf("%s", w)
	}
}
