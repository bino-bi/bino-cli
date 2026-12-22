package lint

import (
	"context"
	"strings"

	"bino.bi/bino/internal/report/render"
)

// severalDatasets reports a component that draws one dataset but lists several.
// The render stops with the same message.
var severalDatasets = Rule{
	ID:          "several-datasets",
	Name:        "Several Datasets",
	Description: "Table, ChartStructure, ChartTime, ChartScatter, ChartBubble, ChartBullet, and SmallMultiple draw one dataset, so 'dataset' must not list several.",
	Check: func(_ context.Context, docs []Document) []Finding {
		var findings []Finding
		for _, kind := range render.OneDatasetKinds {
			for _, site := range kindSites(docs, kind, true) {
				if strings.HasSuffix(site.path, ".base.spec") {
					continue // small-multiple-base-dataset: this dataset is never used
				}
				problem := render.SeveralDatasetsProblem(kind, site.raw)
				if problem == "" {
					continue
				}
				findings = append(findings, Finding{
					RuleID:   "several-datasets",
					Message:  problem,
					File:     site.doc.File,
					DocIdx:   site.doc.Position,
					Path:     joinLintPath(site.path, "dataset"),
					Severity: "error",
				})
			}
		}
		return findings
	},
}
