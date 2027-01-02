package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/lint"
)

// TestAddedSums draws pages with running totals and rolling sums of 40 months.
// The build and lint must find the same.
func TestAddedSums(t *testing.T) {
	const sums = `derive: {ac2: {from: ac1, cumulate: year, grain: month}, pp2: {from: ac2, shift: 1 year, grain: month}, ac3: {from: ac1, rolling: 3 months, grain: month}}`
	sets := map[string]string{}
	set := func(name, query, fields string) {
		sets[name] = "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: {name: " + name + "}\nspec: {query: \"" + query + "\", " + fields + "}\n---\n"
	}
	const all = `SELECT 'a' AS category, 1 AS categoryIndex, 'N' AS rowGroup, d::DATE AS date, 1 AS ac1 FROM range(DATE '2023-01-31', DATE '2026-05-01', INTERVAL 1 MONTH) t(d)`
	set("sales", all, sums)
	set("late", all+" WHERE d >= DATE '2026-01-01'", sums)
	set("latest", all, sums+`, period: latest month`)
	set("quarter", all, sums+`, period: 2026-Q1`)
	set("sets", all, sums+`, periods: {Month: latest month, Year: ytd}`)
	set("single", all, sums+`, periods: {Month: latest month, Year: latest month}`)
	set("shifts", all, "derive: {pp1: {from: ac1, shift: 1 year, grain: month}}")
	set("flows", all, "derive: {ac2: {from: ac1, cumulate: month, grain: month}, ac3: {from: ac1, rolling: 1 month, grain: month}, pp3: {from: ac3, shift: 1 year, grain: month}}")
	set("weeks", "SELECT 'a' AS category, d::DATE AS date, 1 AS ac1 FROM range(DATE '2026-01-05', DATE '2026-03-01', INTERVAL 7 DAY) t(d)", "derive: {ac2: {from: ac1, cumulate: month, grain: week}}")
	set("defaults", "SELECT *, 'ac1' AS _spec_any_scenarios, 'date = ''2026-04-30''' AS _spec_any_filter FROM ("+all+")", sums)
	set("negative", strings.Replace(all, "1 AS ac1", "-1 AS ac1", 1), sums)
	plan := strings.Replace(all, "1 AS ac1", "1 AS ac1, 1 AS pl1", 1)
	set("plan", plan, strings.TrimSuffix(sums, "}")+", pl2: {from: pl1, cumulate: year, grain: month}}")
	set("switch", strings.Replace(all, "1 AS ac1", "CASE WHEN d < DATE '2026-03-01' THEN 1 END AS ac1, CASE WHEN d > DATE '2026-03-01' THEN 1 END AS fc1", 1)+" WHERE d >= DATE '2026-01-01'",
		"derive: {fc2: {from: fc1, cumulate: year, grain: month}}")
	const tables = `apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: month, params: [{name: MONTH, type: date, default: 2026-01-31}]}
spec: {dataset: sales, scenarios: [ac2], filter: "date = '${MONTH}'"}
---
apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: both}
spec: {dataset: sales, scenarios: [ac2, pp2], variances: [dac2_pp2_pos]}
---
`
	page := func(params, children string) string {
		return "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata: {name: p" + params + "}\nspec: {children: [" + children + "]}\n---\n"
	}
	child := func(kind, spec string) string { return page("", "{kind: "+kind+", spec: {"+spec+"}}") }
	panels := func(spec string) string {
		return page("", `{kind: SmallMultiple, spec: {unitScaling: 1, scale: 1, `+spec+`}}`)
	}
	// totals is a ChartTime of months with total columns.
	totals := func(spec, totals string) string {
		return child("ChartTime", "dateInterval: month, unitScaling: 1, totals: {"+totals+"}, "+spec)
	}
	const (
		thisYear = `filter: "date >= '2026-01-01'"`
		last     = "; set 'aggregation: last' in 'totals'"
		running  = ", but these are running totals, so the result is wrong"
		rolling  = ", but these are rolling sums, so the result is wrong"
		period   = "; keep one month with 'period', for example 'period: latest month'"
		months   = ` adds up several months of ac2 from DataSet "sales"` + running
		table    = "scenarios.0 Table" + months + period
	)
	tests := []struct {
		name, pages string
		want        []string // path in the spec of the component, and the message
	}{
		{"a table", child("Table", "dataset: sales, scenarios: [ac2]"), []string{table}},
		{"a rolling sum", child("Table", "dataset: sales, scenarios: [ac1, ac3]"), []string{`scenarios.1 Table adds up several months of ac3 from DataSet "sales"` + rolling + period}},
		{"a plain slot", child("Table", "dataset: sales, scenarios: [ac1]"), nil},
		{"one month of each", child("Table", "dataset: latest, scenarios: [ac2, pp2, ac3]"), nil},
		{"a period of three months", child("Table", "dataset: quarter, scenarios: [ac2, pp2, ac3], variances: [dac2_pp2_pos]"), []string{`scenarios.0 Table adds up several months of ac2, pp2 and ac3 from DataSet "quarter", but these are running totals and rolling sums, so the result is wrong` + period}},
		{"only in a variance", child("Table", "dataset: sales, scenarios: [ac1], variances: [dac1_pp2_pos]"), []string{`variances.0 Table adds up several months of pp2 from DataSet "sales"` + running + period}},
		{"no scenarios", child("Table", "dataset: quarter"), []string{` Table adds up several months of ac2, ac3 and pp2 from DataSet "quarter", but these are running totals and rolling sums, so the result is wrong` + period}},
		{"only shifts", child("Table", "dataset: shifts"), nil},
		{"sums of one month", child("Table", "dataset: flows"), nil},
		{"weeks", child("Table", "dataset: weeks, scenarios: [ac2]"), []string{`scenarios.0 Table adds up several weeks of ac2 from DataSet "weeks"` + running + "; keep one week with a filter on the column date"}},
		{"no rows", child("Table", `dataset: sales, scenarios: [ac2], filter: "category = 'b'"`), nil},
		{"with a $", child("Table", "dataset: $sales, scenarios: [ac2]"), []string{table}},

		{"a filter on one month", child("Table", `dataset: sales, scenarios: [ac2], filter: "category = 'a' AND date = '2026-04-30'"`), nil},
		{"a filter on two months", child("Table", `dataset: sales, scenarios: [ac2], filter: "(category IN ('a', 'b')) AND [date] BETWEEN '2026-03-01' AND '2026-04-30' AND ac1 > 0"`), []string{table}},
		{"a filter that is not clear", child("Table", `dataset: sales, scenarios: [ac2], filter: "date = '2026-04-30' OR date = 'x'"`), nil},
		{"a filter with a function", child("Table", `dataset: sales, scenarios: [ac2], filter: "SUBSTRING(date, 1, 7) = '2026-04'"`), nil},
		{"a filter on a range of one month", child("Table", `dataset: sales, scenarios: [ac2], filter: "date > '2026-04-01' AND '2026-05-01' > date"`), nil},

		{"a filter on a param without a value", page(", params: [{name: FROM}]", `{kind: Table, spec: {dataset: sales, scenarios: [ac2], filter: "date >= '${FROM}'"}}`), nil},

		{"a table with an interval", child("Table", "dataset: sales, scenarios: [ac2], interval: month"), nil},
		{"a table with a longer interval", child("Table", "dataset: late, scenarios: [ac2], interval: quarter"), []string{`scenarios.0 Table adds up several months of ac2 from DataSet "late"` + running + period}},
		{"a table with columns of a group", child("Table", "dataset: late, scenarios: [ac2], interval: month, columnthereof: [{name: x, scenario: ac2}]"), []string{`scenarios.0 Table adds up several months of ac2 from DataSet "late"` + running + period}},
		{"a table with setname", child("Table", "dataset: sets, scenarios: [ac2], interval: setname"), []string{`scenarios.0 Table adds up several months of ac2 from DataSet "sets"` + running + "; keep one month in each entry of 'periods', for example 'latest month'"}},
		{"a table with one month in each set", child("Table", "dataset: single, scenarios: [ac2], interval: setname"), nil},

		{"a structure chart", child("ChartStructure", "dataset: sales, scenarios: [ac2]"), []string{"scenarios.0 ChartStructure" + months + period}},
		{"a structure chart of one month", child("ChartStructure", "dataset: latest, scenarios: [ac2]"), nil},
		{"a structure chart without scenarios", child("ChartStructure", "dataset: sales, scenarios: [], variances: [dac2_pp2_pos]"), []string{`variances.0 ChartStructure adds up several months of ac2 and pp2 from DataSet "sales"` + running + period}},
		{"a total from another dataset", child("ChartStructure", "dataset: latest, scenarios: [ac2], sums: total, sumDataset: late"), []string{`sumDataset ChartStructure adds up several months of ac2 and ac3 from DataSet "late", but these are running totals and rolling sums, so the result is wrong` + period}},
		{"no total", child("ChartStructure", "dataset: latest, scenarios: [ac2], sumDataset: late"), nil},
		{"a total of one month", child("ChartStructure", "dataset: latest, scenarios: [ac2], sums: total, sumDataset: latest"), nil},
		{"a scenario at the total", child("ChartStructure", "dataset: late, scenarios: [ac1], sums: all, sumScenarios: [ac2]"), []string{`sumScenarios.0 ChartStructure adds up several months of ac2 from DataSet "late"` + running + period}},

		{"a bullet chart", child("ChartBullet", "dataset: sales, actual: ac2, target: {measure: ac3}"), []string{`actual ChartBullet adds up several months of ac2 and ac3 from DataSet "sales", but these are running totals and rolling sums, so the result is wrong` + period}},
		{"a bullet chart of one month", child("ChartBullet", "dataset: latest, actual: ac2, target: pp2"), nil},
		{"a bullet chart without measures", child("ChartBullet", "dataset: sales"), nil},

		{"a time chart per month", child("ChartTime", "dataset: sales, scenarios: [ac2], dateInterval: month"), nil},
		{"a time chart per quarter", child("ChartTime", "dataset: sales, scenarios: [ac2], dateInterval: quarter"), []string{"scenarios.0 ChartTime" + months + "; set 'dateInterval: month'"}},
		{"a time chart that takes quarters", child("ChartTime", "dataset: sales, scenarios: [ac2]"), []string{"scenarios.0 ChartTime" + months + "; set 'dateInterval: month'"}},
		{"a time chart that takes months", child("ChartTime", "dataset: sales, scenarios: [ac2], dateInterval: auto, intervalSpanLimit: 50"), nil},
		{"a time chart of a few months", child("ChartTime", "dataset: late, scenarios: [ac2]"), nil},
		{"totals", child("ChartTime", "dataset: late, scenarios: [ac2], dateInterval: month, unitScaling: 1, totals: {by: all}"), []string{`totals ChartTime adds up several months of ac2 from DataSet "late"` + running + "; set 'aggregation: last' in 'totals'"}},
		{"totals of the last month", child("ChartTime", "dataset: late, scenarios: [ac2], dateInterval: month, unitScaling: 1, totals: {by: all, aggregation: last}"), nil},
		{"totals of a plain slot", child("ChartTime", "dataset: late, scenarios: [ac1], dateInterval: month, unitScaling: 1, totals: {by: all}"), nil},
		{"totals that are not drawn", child("ChartTime", "dataset: late, scenarios: [ac2], dateInterval: month, totals: {by: all}"), nil},
		{"totals that are negative", child("ChartTime", "dataset: negative, scenarios: [ac2], dateInterval: month, unitScaling: 1, totals: {by: all}"), nil},
		{"totals from a dataset", child("ChartTime", "dataset: late, scenarios: [ac2], dateInterval: month, unitScaling: 1, totals: {by: all, dataset: latest}"), nil},

		{"totals with the plan first", totals("dataset: plan, scenarios: [pl1, ac2], "+thisYear, "by: all"), []string{`totals ChartTime adds up several months of ac2 from DataSet "plan"` + running + last}},
		{"totals with an empty prior year first", totals("dataset: late, scenarios: [pp2, ac2]", "by: all"), []string{`totals ChartTime adds up several months of ac2 from DataSet "late"` + running + last}},
		{"totals without the third scenario", totals("dataset: plan, scenarios: [pp2, pl1, ac1], "+thisYear, "by: all"), nil},
		{"totals with a reference", totals("dataset: sales, scenarios: [ac1, pp2], "+thisYear, "by: all"), []string{`totals ChartTime adds up several months of pp2 from DataSet "sales"` + running + last}},
		{"totals with a reference that has a gap", totals("dataset: sales, scenarios: [ac1, pp2], intervalSpanLimit: 50", "by: all"), nil},
		{"totals of the years with a reference that has a gap", totals("dataset: sales, scenarios: [ac1, pp2]", "by: year"), []string{`totals ChartTime adds up several months of pp2 from DataSet "sales"` + running + last}},
		{"totals with a variance", totals("dataset: plan, scenarios: [ac1, pl1, pp2], variances: [dac1_pp2_pos], "+thisYear, "by: all"), []string{`totals ChartTime adds up several months of pp2 from DataSet "plan"` + running + last}},
		{"totals with a scenario of their own", totals("dataset: late, scenarios: [ac1]", "by: all, scenarios: [ac2]"), []string{`totals ChartTime adds up several months of ac2 from DataSet "late"` + running + last}},
		{"totals with a scenario that has a gap", totals("dataset: late, scenarios: [ac1]", "by: all, scenarios: [ac3]"), nil},
		{"totals with a scenario that follows", totals("dataset: switch, scenarios: [ac1, fc2], scenarioSwitch: true", "by: all"), []string{`totals ChartTime adds up several months of fc2 from DataSet "switch"` + running + last}},
		{"totals with a scenario that does not follow", totals("dataset: switch, scenarios: [ac1, fc2]", "by: all"), nil},
		{"totals of a running total in a dataset", totals("dataset: late, scenarios: [ac1]", "by: all, dataset: late"), []string{`totals ChartTime adds up several months of ac2 and ac3 from DataSet "late", but these are running totals and rolling sums, so the result is wrong` + period}},
		{"totals add up a dataset also for the last month", totals("dataset: late, scenarios: [ac2]", "by: all, dataset: late, scenarios: [ac2], aggregation: last"), []string{`totals ChartTime adds up several months of ac2 from DataSet "late"` + running + period}},
		{"totals of other slots of a dataset", totals("dataset: late, scenarios: [ac1]", "by: all, dataset: late, scenarios: [pp2]"), nil},
		{"totals of the quarters from a dataset with other years", totals("dataset: late, scenarios: [ac1]", "by: quarter, dataset: plan, scenarios: [pl2]"), []string{`totals ChartTime adds up several months of pl2 from DataSet "plan"` + running + period}},
		{"totals with a suffix", child("ChartTime", "dataset: late, scenarios: [ac2], dateInterval: month, unitScaling: '1 k', totals: {by: all}"), []string{`totals ChartTime adds up several months of ac2 from DataSet "late"` + running + last}},
		{"totals in a chart that is bars", totals("dataset: late, scenarios: [ac2], chartMode: auto", "by: all"), []string{`totals ChartTime adds up several months of ac2 from DataSet "late"` + running + last}},
		{"totals in a chart that is a line", totals("dataset: late, scenarios: [ac2], chartMode: auto, maxBars: 3", "by: all"), nil},
		{"totals with another order of the scenarios", totals("dataset: late, scenarios: [ac2]", "by: all") + "apiVersion: bino.bi/v1alpha1\nkind: RuleSet\nmetadata: {name: order}\nspec: {content: {scenarios: {pl: {sortIndex: 900}}}}\n---\n", nil},

		{"a variance that a chart does not draw", child("ChartStructure", "dataset: plan, scenarios: [pl1, ac1], variances: [dac2_pl1_pos]"), nil},
		{"a variance that a time chart does not draw", child("ChartTime", "dataset: sales, scenarios: [ac1], variances: [dac1_pp2_neg], dateInterval: quarter"), nil},
		{"a variance that a table draws", child("Table", "dataset: plan, scenarios: [pl1, ac1], variances: [dac2_pl1_pos]"), []string{`variances.0 Table adds up several months of ac2 from DataSet "plan"` + running + period}},
		{"a stack of the first scenario", child("ChartStructure", "dataset: sales, scenarios: [ac1, ac2], stack: {by: dimensions}"), nil},
		{"a stack of the first scenario over time", child("ChartTime", "dataset: sales, scenarios: [ac1, ac2], dateInterval: quarter, stack: {by: dimensions}"), nil},
		{"a stack of a running total", child("ChartStructure", "dataset: sales, scenarios: [ac2, ac1], stack: {by: dimensions}"), []string{"scenarios.0 ChartStructure" + months + period}},
		{"a stack of scenarios", child("ChartStructure", "dataset: sales, scenarios: [ac1, ac2], stack: {by: scenarios}"), []string{"scenarios.1 ChartStructure" + months + period}},

		{"a scatter chart", child("ChartScatter", "dataset: sales, x: ac2, y: ac3, level: category"), nil},
		{"a bubble chart", child("ChartBubble", "dataset: sales, x: ac2, y: ac3, size: ac2, level: category"), nil},

		{"a ref", page("", "{kind: Table, ref: both}"), []string{`spec.scenarios.0 Table "both" adds up several months of ac2 and pp2 from DataSet "sales"` + running + period}},
		{"a ref with a param", page("", "{kind: Table, ref: month}"), nil},
		{"the dataset is a param", page(`, params: [{name: DS, default: sales}]`, "{kind: Table, spec: {dataset: '${DS}', scenarios: [ac2]}}"), []string{table}},
		{"the dataset is a param, one month", page(`, params: [{name: DS, default: latest}]`, "{kind: Table, spec: {dataset: '${DS}', scenarios: [ac2]}}"), nil},
		{"an inline dataset", child("Table", `dataset: {query: "`+all+`", dependencies: [], derive: {ac2: {from: ac1, cumulate: year, grain: month}}}, scenarios: [ac2]`), []string{"scenarios.0 Table adds up several months of ac2 from the inline DataSet" + running + period}},
		{"scenarios of the page", "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata: {name: p}\nspec: {titleScenarios: [ac2], children: [{kind: Table, spec: {dataset: sales, scenarios: inherited-closest}}]}\n---\n", []string{"scenarios Table" + months + period}},
		{"in a grid in a card", page("", `{kind: LayoutCard, spec: {children: [{kind: Grid, spec: {rowHeaders: [r], columnHeaders: [c], children: [{row: r, column: c, kind: Table, ref: both}]}}]}}`), []string{`spec.scenarios.0 Table "both" adds up several months of ac2 and pp2 from DataSet "sales"` + running + period}},
		{"a tree node", page("", `{kind: Tree, spec: {edges: [], nodes: [{id: a, kind: Table, spec: {dataset: sales, scenarios: [ac2]}}]}}`), []string{"nodes.0.spec.scenarios.0 Table" + months + period}},
		{"scenarios and filter of the dataset", child("Table", "dataset: defaults"), nil},
		{"only the filter of the dataset", child("Table", "dataset: defaults, scenarios: [ac2]"), nil},
		{"a filter in its place", child("Table", `dataset: defaults, scenarios: [ac2], filter: "category = 'a'"`), []string{`scenarios.0 Table adds up several months of ac2 from DataSet "defaults"` + running + period}},

		{"panels", panels("dataset: sales, base: {kind: Table, spec: {scenarios: [ac2]}}, panels: {by: category}"), []string{"base.spec.scenarios.0 Table" + months + period}},
		{"panels of one month", panels(`dataset: sales, filter: "date = '2026-04-30'", base: {kind: Table, spec: {scenarios: [ac2]}}, panels: {by: category}`), nil},
		{"a panel per month", panels("dataset: late, base: {kind: Table, spec: {scenarios: [ac2]}}, panels: {by: date}"), nil},
		{"the filter of the base", panels("dataset: sales, base: {kind: Table, ref: month}, panels: {by: category}"), nil},
		{"the filter of the items", panels(`dataset: sales, base: {kind: Table, spec: {scenarios: [ac2]}}, panels: {items: [{label: a, filter: "date = '2026-04-30'"}, {label: b, dataset: latest}]}`), nil},
		{"an item without a filter", panels(`dataset: latest, base: {kind: Table, spec: {scenarios: [ac1]}}, panels: {items: [{label: a}, {label: b, dataset: sales, spec: {scenarios: [ac2]}}]}`), []string{"panels.items.1.spec.scenarios.0 Table" + months + period}},
		{"panels do not take the filter of the dataset", panels("dataset: defaults, base: {kind: Table, spec: {scenarios: [ac2]}}, panels: {by: category}"), []string{`base.spec.scenarios.0 Table adds up several months of ac2 from DataSet "defaults"` + running + period}},
		{"panels with the label in the filter", panels(`dataset: sales, base: {kind: Table, spec: {scenarios: [ac2], filter: "category = '${panel.label}'"}}, panels: {by: category}`), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			text := tables + tt.pages + "apiVersion: bino.bi/v1alpha1\nkind: ReportArtefact\nmetadata: {name: r}\nspec: {filename: r.pdf, title: R}\n"
			for name, manifest := range sets {
				if strings.Contains(text, name) {
					text += "---\n" + strings.TrimSuffix(manifest, "---\n")
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "main.yaml"), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			docs, err := config.LoadDir(context.Background(), dir)
			if err != nil {
				t.Fatal(err)
			}
			arts, err := config.CollectArtefacts(docs)
			if err != nil {
				t.Fatal(err)
			}
			results, _, err := dataset.Execute(context.Background(), dir, docs, nil)
			if err != nil {
				t.Fatal(err)
			}
			var build []lint.Finding
			b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", DataChecks: DataChecks{OnFinding: func(f lint.Finding) { build = append(build, f) }}}
			if _, err := b.RenderArtefactHTML(context.Background(), docs, arts[0]); err != nil {
				t.Fatal(err)
			}
			for check, findings := range map[string][]lint.Finding{"build": build, "lint": LintFilters(context.Background(), docs, results, nil)} {
				var got []string
				for _, f := range findings {
					if f.RuleID != lint.RuleSumAddedUp {
						continue
					}
					if f.Severity != "warning" || f.Line < 1 {
						t.Errorf("%s: finding = %+v", check, f)
					}
					path := strings.TrimPrefix(f.Path, "spec.children.0")
					got = append(got, strings.TrimPrefix(strings.TrimPrefix(path, "."), "spec.")+" "+f.Message)
				}
				want := make([]string, 0, len(tt.want))
				for _, w := range tt.want {
					want = append(want, strings.TrimPrefix(w, "spec."))
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s: findings = %s, want %s", check, fmt.Sprintf("%q", got), fmt.Sprintf("%q", want))
				}
			}
		})
	}
}

// TestAddedSums_TreeRef draws two tree nodes of one document. Only the build
// knows them.
func TestAddedSums_TreeRef(t *testing.T) {
	docs := []config.Document{
		usesDoc("DataSet", "sales", `{"query": "SELECT 'a' AS category, d::DATE AS date, 1 AS ac1 FROM range(DATE '2026-01-01', DATE '2026-04-01', INTERVAL 1 MONTH) t(d)",
			"derive": {"ac2": {"from": "ac1", "cumulate": "year", "grain": "month"}}}`),
		usesDoc("Table", "t", `{"dataset": "sales", "scenarios": ["ac2"]}`),
		usesDoc("LayoutPage", "p", `{"children": [{"kind": "Tree", "spec": {"edges": [], "nodes": [
			{"id": "a", "kind": "Table", "ref": "t"},
			{"id": "b", "kind": "Table", "ref": "t", "spec": {"filter": "date = '2026-03-01'"}}]}}]}`),
	}
	var got []string
	b := &Builder{Workdir: t.TempDir(), EngineVersion: "v1.0.0", DataChecks: DataChecks{OnFinding: func(f lint.Finding) {
		got = append(got, f.RuleID+" "+f.Path)
	}}}
	if _, err := b.RenderArtefactHTML(context.Background(), docs, config.Artifact{Document: usesDoc("ReportArtefact", "r", `{}`)}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"sum-added-up spec.scenarios.0"}; !slices.Equal(got, want) {
		t.Errorf("findings = %q, want %q", got, want)
	}
}
