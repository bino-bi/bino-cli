package lint

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"bino.bi/bino/internal/report/graph"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// reservedNamePrefixes are prefixes of DataSource/DataSet names the CLI keeps
// for itself: bino_ for session functions and macros (bino_shift), _bino_ for
// the views it creates while executing a dataset.
var reservedNamePrefixes = []string{"bino_", "_bino_"}

// datasetDeriveConflict ensures a previous-period slot is declared in either
// 'derive' or 'assert', never both.
var datasetDeriveConflict = Rule{
	ID:          "dataset-derive-conflict",
	Name:        "DataSet Derive Conflict",
	Description: "A previous-period slot may be declared in 'derive' or 'assert', not both.",
	Check: func(_ context.Context, docs []Document) []Finding {
		var findings []Finding

		for _, doc := range docs {
			if doc.Kind != "DataSet" {
				continue
			}

			var payload struct {
				Spec struct {
					Derive map[string]json.RawMessage `json:"derive"`
					Assert map[string]json.RawMessage `json:"assert"`
				} `json:"spec"`
			}
			if err := json.Unmarshal(doc.Raw, &payload); err != nil {
				continue
			}

			var both []string
			for slot := range payload.Spec.Derive {
				if _, ok := payload.Spec.Assert[slot]; ok {
					both = append(both, slot)
				}
			}
			sort.Strings(both)
			for _, slot := range both {
				findings = append(findings, Finding{
					RuleID:  "dataset-derive-conflict",
					Message: fmt.Sprintf("slot %s is declared in both 'derive' and 'assert'; derive it or assert it, not both", slot),
					File:    doc.File,
					DocIdx:  doc.Position,
					Path:    "spec.assert." + slot,
				})
			}
		}

		return findings
	},
}

// RuleDeriveWithoutPeriod is the ID of the hint for a derive without a period.
const RuleDeriveWithoutPeriod = "dataset-derive-without-period"

// dateFilterPattern finds the column date in the filter of a component.
var dateFilterPattern = regexp.MustCompile(`(?i)\bdate\b`)

// datasetDeriveWithoutPeriod hints that the components get the prior period too,
// unless one of them has a filter on the date. Both periods can be wanted, in a
// ChartTime say, so this is a hint (see IsHint).
var datasetDeriveWithoutPeriod = Rule{
	ID:          RuleDeriveWithoutPeriod,
	Name:        "DataSet Derive Without Period",
	Description: "'derive' reads the prior period from the data and leaves its rows in the result. 'period' takes them out.",
	Check: func(_ context.Context, docs []Document) []Finding {
		var findings []Finding
		var bound, filtered map[string]bool
		for _, doc := range docs {
			if doc.Kind != "DataSet" {
				continue
			}
			var payload struct {
				Spec struct {
					Derive  map[string]spec.DeriveDeclaration `json:"derive"`
					Period  json.RawMessage                   `json:"period"`
					Periods json.RawMessage                   `json:"periods"`
				} `json:"spec"`
			}
			if json.Unmarshal(doc.Raw, &payload) != nil || len(payload.Spec.Derive) == 0 || payload.Spec.Period != nil || payload.Spec.Periods != nil {
				continue
			}
			if bound == nil {
				bound, filtered = DatasetNames(docs, docs), datasetsFilteredByDate(docs)
			}
			if !bound[doc.Name] || filtered[doc.Name] {
				continue
			}
			message := "the rows of the prior period stay in the result of 'derive', and a table adds them to those of the current one; take them out with 'period', for example 'period: latest month'"
			for _, d := range payload.Spec.Derive {
				if d.Cumulate != "" || d.Rolling != "" {
					message = "the rows of the earlier periods stay in the result of 'derive', and a table adds up the sums of all periods; take them out with 'period', for example 'period: latest month'"
				}
			}
			findings = append(findings, Finding{
				RuleID:   RuleDeriveWithoutPeriod,
				Message:  message,
				File:     doc.File,
				DocIdx:   doc.Position,
				Path:     "spec.derive",
				Severity: "info",
			})
		}
		locate(findings)
		return findings
	},
}

// datasetsFilteredByDate returns the DataSets that a component with a filter on
// the date reads.
func datasetsFilteredByDate(docs []Document) map[string]bool {
	names := map[string]bool{}
	for _, kind := range []string{"Table", "ChartStructure", "ChartTime", "ChartScatter", "ChartBubble", "ChartBullet", "SmallMultiple"} {
		for _, site := range kindSites(docs, kind, true) {
			for _, f := range graph.Filters(kind, site.raw) {
				if dateFilterPattern.MatchString(f.Text) {
					names[f.Dataset] = true
				}
			}
		}
	}
	return names
}

// reservedNamePrefix ensures DataSource and DataSet names stay clear of the
// prefixes the CLI reserves for its own session objects.
var reservedNamePrefix = Rule{
	ID:          "reserved-name-prefix",
	Name:        "Reserved Name Prefix",
	Description: "DataSource and DataSet names must not start with 'bino_' or '_bino_' (reserved for the CLI's session functions and views) or with '<plugin>_' of a plugin that registers DuckDB macros.",
	Check: func(_ context.Context, docs []Document) []Finding {
		var findings []Finding

		var macroPlugins []string
		for _, m := range duckdb.PluginMacros() {
			if !slices.Contains(macroPlugins, m.Plugin) {
				macroPlugins = append(macroPlugins, m.Plugin)
			}
		}
		sort.Strings(macroPlugins)

		for _, doc := range docs {
			if doc.Kind != "DataSource" && doc.Kind != "DataSet" {
				continue
			}
			if doc.Labels["bino.bi/generated"] == "true" {
				continue
			}
			for _, prefix := range reservedNamePrefixes {
				if !strings.HasPrefix(doc.Name, prefix) {
					continue
				}
				findings = append(findings, Finding{
					RuleID:  "reserved-name-prefix",
					Message: fmt.Sprintf("%s name %q starts with the reserved prefix %q; choose another name", doc.Kind, doc.Name, prefix),
					File:    doc.File,
					DocIdx:  doc.Position,
					Path:    "metadata.name",
				})
				break
			}
			// A plugin that registers DuckDB macros owns "<plugin>_" in the
			// same catalog, so a view with such a name could hide a macro.
			for _, pluginName := range macroPlugins {
				prefix := pluginName + "_"
				if !strings.HasPrefix(doc.Name, prefix) {
					continue
				}
				findings = append(findings, Finding{
					RuleID:  "reserved-name-prefix",
					Message: fmt.Sprintf("%s name %q starts with %q, which is reserved for the DuckDB macros of plugin %q; choose another name", doc.Kind, doc.Name, prefix, pluginName),
					File:    doc.File,
					DocIdx:  doc.Position,
					Path:    "metadata.name",
				})
				break
			}
		}

		return findings
	},
}
