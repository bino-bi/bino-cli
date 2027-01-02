package datacheck

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/lint"
)

const salesSource = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales_src
spec:
  type: inline
  content:
    - category: EU
      ac1: 10
      pp1: 8
`

const salesSet = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  query: |
    SELECT category,
           ac1,
           pp1
    FROM sales_src
`

// loadProject writes the files into a temp dir and loads them.
func loadProject(t *testing.T, files map[string]string) []config.Document {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bino.toml"), []byte("report-id = \"t\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDir(context.Background(), dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return docs
}

func run(t *testing.T, docs []config.Document) Result {
	t.Helper()
	res, err := Run(context.Background(), docs, nil)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return res
}

func byRule(findings []lint.Finding, rule string) []lint.Finding {
	var out []lint.Finding
	for _, f := range findings {
		if f.RuleID == rule {
			out = append(out, f)
		}
	}
	return out
}

// lineOf returns the 1-based line of the first line containing s.
func lineOf(t *testing.T, text, s string) int {
	t.Helper()
	for i, l := range strings.Split(text, "\n") {
		if strings.Contains(l, s) {
			return i + 1
		}
	}
	t.Fatalf("%q not in text", s)
	return 0
}

func TestDatasetSQLErrorOnQueryLine(t *testing.T) {
	set := strings.Replace(salesSet, "           pp1", "           pp1_typo", 1)
	docs := loadProject(t, map[string]string{"src.yaml": salesSource, "set.yaml": set})
	res := run(t, docs)

	got := byRule(res.Findings, lint.RuleDatasetSQL)
	if len(got) != 1 {
		t.Fatalf("dataset-sql findings = %+v", res.Findings)
	}
	f := got[0]
	if want := lineOf(t, set, "pp1_typo"); f.Line != want || f.Column != 12 {
		t.Errorf("finding at %d:%d, want %d:12", f.Line, f.Column, want)
	}
	if !strings.HasSuffix(f.File, "set.yaml") || f.Severity != "error" || !strings.Contains(f.Message, "pp1_typo") || !strings.Contains(f.Message, `DataSet "sales"`) {
		t.Errorf("unexpected finding %+v", f)
	}
	if len(res.FailedDataSets) != 1 || res.FailedDataSets[0] != "sales" {
		t.Errorf("FailedDataSets = %v", res.FailedDataSets)
	}
}

// An error of the SQL that Bino writes is on the mapping, and the columns of a
// mapping are known like those of a query.
func TestMappingColumns(t *testing.T) {
	set := `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  source: sales_src
  mapping:
    category: category
    ac1: ac1
`
	page := `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: p
spec:
  children:
    - kind: Table
      spec:
        dataset: sales
        scenarios: [ac1, pl1]
`
	res := run(t, loadProject(t, map[string]string{"src.yaml": salesSource, "set.yaml": set, "page.yaml": page}))
	if got := byRule(res.Findings, lint.RuleScenarioColumn); len(got) != 1 || !strings.Contains(got[0].Message, `"pl1"`) {
		t.Errorf("findings %+v, want one for pl1", res.Findings)
	}

	set = strings.Replace(set, "ac1: ac1", "ac1: Umsatz", 1)
	res = run(t, loadProject(t, map[string]string{"src.yaml": salesSource, "set.yaml": set}))
	got := byRule(res.Findings, lint.RuleDatasetSQL)
	if len(got) != 1 || got[0].Path != "spec.mapping.ac1.column" || got[0].Line != lineOf(t, set, "ac1:") || !strings.Contains(got[0].Message, "Umsatz") {
		t.Errorf("findings %+v, want one on the mapping", res.Findings)
	}
}

// A cell that fails the build fails lint too, with and without a derive, and
// also for a DataSet in a component.
func TestMappingCells(t *testing.T) {
	const head = "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: sales\nspec:\n  source: sales_src\n  mapping:\n"
	for _, tt := range []struct{ doc, path, line string }{
		{head + "    ac1: category\n", "spec.mapping.ac1.column", "ac1:"},
		{head + "    date: category\n    ac1: ac1\n  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n", "spec.mapping.date.column", "date:"},
		{"apiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata:\n  name: t\nspec:\n  dataset:\n    - source: sales_src\n      mapping:\n        ac1: category\n", "spec.dataset.0.mapping.ac1.column", "ac1:"},
	} {
		res := run(t, loadProject(t, map[string]string{"src.yaml": salesSource, "doc.yaml": tt.doc}))
		got := byRule(res.Findings, lint.RuleDatasetSQL)
		if len(got) != 1 || got[0].Path != tt.path || got[0].Line != lineOf(t, tt.doc, tt.line) || got[0].DocIdx != 1 || !strings.Contains(got[0].Message, `"EU" in data row 1`) {
			t.Errorf("findings %+v, want one at %s", res.Findings, tt.path)
		}
	}
}

// Both fail a build, so lint has an error on the field for them.
func TestMappingSourceErrors(t *testing.T) {
	csvSource := "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: days\nspec: { type: csv, path: ./days.csv }\n"
	head := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: sales\nspec:\n"
	for _, tt := range []struct{ doc, path, line, want string }{
		{head + "  source: dayz\n  mapping: { ac1: n }\n", "spec.source", "source:", `did you mean "days"?`},
		{head + "  source: days\n  mapping: { ac1: n }\n", "spec.mapping.ac1.column", "mapping:", `"n/a" in line 30002 of days.csv`},
	} {
		res := run(t, loadProject(t, map[string]string{"src.yaml": csvSource, "doc.yaml": tt.doc, "days.csv": "k;n\n" + strings.Repeat("a;1\n", 30000) + "a;n/a\n"}))
		got := byRule(res.Findings, lint.RuleDatasetSQL)
		if len(got) != 1 || got[0].Severity != "error" || got[0].Path != tt.path || got[0].Line != lineOf(t, tt.doc, tt.line) || !strings.Contains(got[0].Message, tt.want) {
			t.Errorf("findings %+v, want one at %s", res.Findings, tt.path)
		}
	}
}

func TestScenarioColumnMissingSlot(t *testing.T) {
	page := `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: p
spec:
  children:
    - kind: Table
      spec:
        dataset: sales
        scenarios: [ac1, pl1]
`
	docs := loadProject(t, map[string]string{"src.yaml": salesSource, "set.yaml": salesSet, "page.yaml": page})
	res := run(t, docs)

	got := byRule(res.Findings, lint.RuleScenarioColumn)
	if len(got) != 1 {
		t.Fatalf("scenario-column findings = %+v", res.Findings)
	}
	f := got[0]
	if want := lineOf(t, page, "scenarios:"); f.Line != want || f.Path != "spec.children.0.spec.scenarios.1" {
		t.Errorf("finding at line %d path %s, want line %d", f.Line, f.Path, want)
	}
	if !strings.Contains(f.Message, `"pl1"`) || !strings.Contains(f.Message, `DataSet "sales"`) {
		t.Errorf("message %q", f.Message)
	}
	if len(byRule(res.Findings, lint.RuleDatasetColumn)) != 0 {
		t.Errorf("pl1 reported twice: %+v", res.Findings)
	}
}

func TestScenarioColumnVarianceSlot(t *testing.T) {
	set := strings.Replace(salesSet, "           ac1,\n", "", 1)
	set = strings.Replace(set, "pp1", "pp1, 1 AS pl1", 1)
	chart := `apiVersion: bino.bi/v1alpha1
kind: ChartStructure
metadata:
  name: c
spec:
  dataset: sales
  level: category
  scenarios: [pl1]
  variances:
    - dac1_pl1_pos
`
	docs := loadProject(t, map[string]string{"src.yaml": salesSource, "set.yaml": set, "chart.yaml": chart})
	res := run(t, docs)

	got := byRule(res.Findings, lint.RuleScenarioColumn)
	if len(got) != 1 {
		t.Fatalf("scenario-column findings = %+v", res.Findings)
	}
	f := got[0]
	if !strings.Contains(f.Message, "dac1_pl1_pos") || !strings.Contains(f.Message, `"ac1"`) {
		t.Errorf("message %q should name the variance and ac1", f.Message)
	}
	if want := lineOf(t, chart, "dac1_pl1_pos"); f.Line != want {
		t.Errorf("line %d, want %d", f.Line, want)
	}
}

func TestDatasetColumnFilter(t *testing.T) {
	chart := `apiVersion: bino.bi/v1alpha1
kind: ChartStructure
metadata:
  name: c
spec:
  dataset: sales
  level: category
  scenarios: [ac1]
  filter: "Category = 'EU'"
`
	docs := loadProject(t, map[string]string{"src.yaml": salesSource, "set.yaml": salesSet, "chart.yaml": chart})
	res := run(t, docs)
	got := byRule(res.Findings, lint.RuleDatasetColumn)
	if len(got) != 1 || !strings.Contains(got[0].Message, `"Category"`) || !strings.Contains(got[0].Message, "case sensitive") {
		t.Fatalf("dataset-column findings = %+v", res.Findings)
	}
	if want := lineOf(t, chart, "filter:"); got[0].Line != want {
		t.Errorf("line %d, want %d", got[0].Line, want)
	}
}

func TestCSVFormatNoHeader(t *testing.T) {
	src := `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: raw
spec:
  type: csv
  path: raw.csv
`
	docs := loadProject(t, map[string]string{"raw.yaml": src, "raw.csv": "1,EU,10.5\n2,US,12.0\n3,DE,9.0\n"})
	res := run(t, docs)
	got := byRule(res.Findings, lint.RuleCSVFormat)
	if len(got) != 1 || got[0].Severity != "warning" || !strings.Contains(got[0].Message, "no header row") {
		t.Fatalf("csv-format findings = %+v", res.Findings)
	}
	if want := lineOf(t, src, "path:"); got[0].Line != want {
		t.Errorf("line %d, want %d", got[0].Line, want)
	}
}

// A problem with a value of the locale points at the locale, and the field that
// is set by hand counts.
func TestCSVFormatLocale(t *testing.T) {
	src := `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: raw
spec:
  type: csv
  path: raw.csv
  locale: de
`
	tests := []struct {
		name, src, csv, want, line string
	}{
		{"fits", src, "id;ac1;date\n1;1.234,56;31.12.2025\n", "", ""},
		{"other delimiter", src, "id,date\n1,31.12.2025\n2,01.12.2025\n", "delimited by", "locale:"},
		{"other dates", src, "id;date\n1;2025-12-31\n", "does not parse", "locale:"},
		{"own delimiter", src + "  delimiter: \"|\"\n", "id;date\n1;31.12.2025\n2;01.12.2025\n", "delimited by", "delimiter:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := byRule(run(t, loadProject(t, map[string]string{"raw.yaml": tt.src, "raw.csv": tt.csv})).Findings, lint.RuleCSVFormat)
			if tt.want == "" {
				if len(got) != 0 {
					t.Errorf("findings = %+v", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0].Message, tt.want) {
				t.Fatalf("findings = %+v, want %q", got, tt.want)
			}
			if want := lineOf(t, tt.src, tt.line); got[0].Line != want {
				t.Errorf("line %d, want %d", got[0].Line, want)
			}
		})
	}
}

func TestRunStopsAtDeadline(t *testing.T) {
	docs := loadProject(t, map[string]string{"src.yaml": salesSource, "set.yaml": salesSet})
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	<-ctx.Done()
	res, err := Run(ctx, docs, nil)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Unchecked) != 1 || res.Unchecked[0] != "sales" || len(res.Findings) != 0 {
		t.Errorf("Unchecked = %v, want [sales]", res.Unchecked)
	}
}

// Two variants of a DataSource and a DataSet, picked by the artefact
// language, must each be checked with their own partner only.
func TestConstraintVariantsCheckedPerArtefact(t *testing.T) {
	artefact := func(name, lang string) string {
		return `apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata:
  name: ` + name + `
spec:
  format: a4
  orientation: portrait
  language: ` + lang + `
  filename: ` + name + `.pdf
  title: T
  layoutPages: [p]
`
	}
	variant := func(lang, col string) string {
		return `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: src
  constraints: [spec.language==` + lang + `]
spec:
  type: inline
  content:
    - ` + col + `: 1
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
  constraints: [spec.language==` + lang + `]
spec:
  query: SELECT ` + col + ` AS ac1 FROM src
`
	}
	docs := loadProject(t, map[string]string{
		"de.yaml": artefact("r_de", "de"), "en.yaml": artefact("r_en", "en"),
		"v_de.yaml": variant("de", "umsatz"), "v_en.yaml": variant("en", "revenue"),
	})
	res := run(t, docs)
	if got := byRule(res.Findings, lint.RuleDatasetSQL); len(got) != 0 {
		t.Errorf("each artefact builds, got %+v", got)
	}

	// A real error in one variant is still found, once.
	docs = loadProject(t, map[string]string{
		"de.yaml": artefact("r_de", "de"), "en.yaml": artefact("r_en", "en"),
		"v_de.yaml": variant("de", "umsatz"), "v_en.yaml": strings.Replace(variant("en", "revenue"), "SELECT revenue", "SELECT revnue", 1),
	})
	res = run(t, docs)
	got := byRule(res.Findings, lint.RuleDatasetSQL)
	if len(got) != 1 || !strings.HasSuffix(got[0].File, "v_en.yaml") {
		t.Errorf("want one dataset-sql finding in v_en.yaml, got %+v", got)
	}
}

func TestVariantsCoverOtherArtefactKinds(t *testing.T) {
	shot := `apiVersion: bino.bi/v1alpha1
kind: ScreenshotArtefact
metadata:
  name: shot
  labels:
    target: shot
spec:
  filenamePrefix: shot
  refs:
    - kind: ChartStructure
      name: c
`
	set := strings.Replace(salesSet, "  name: sales\n", "  name: sales\n  constraints: [labels.target==shot]\n", 1)
	orphan := `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: orphan
  constraints: [mode==preview]
spec:
  query: SELECT 1 AS ac1
`
	docs := loadProject(t, map[string]string{"shot.yaml": shot, "src.yaml": salesSource, "set.yaml": set, "orphan.yaml": orphan})
	sets, uncovered := Variants(docs)
	if len(sets) != 1 || len(uncovered) != 1 || uncovered[0] != "orphan" {
		t.Fatalf("sets %d, uncovered %v; want 1 set and [orphan]", len(sets), uncovered)
	}
	found := false
	for _, d := range sets[0] {
		if d.Kind == "DataSet" && d.Name == "sales" {
			found = true
		}
	}
	if !found {
		t.Error("the DataSet only a ScreenshotArtefact selects is not checked")
	}
}

// A DataSource that cannot be read is a finding only when a component binds it
// and no dataset-sql finding names it.
func TestDataSourceUnreadable(t *testing.T) {
	const src = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: raw
spec:
  type: csv
  path: missing.csv
`
	table := func(dataset string) string {
		return "apiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata: {name: t}\nspec: {dataset: " + dataset + "}\n"
	}
	tests := []struct {
		name  string
		files map[string]string
		want  int
	}{
		{"bound", map[string]string{"table.yaml": table("$raw")}, 1},
		{"bound without the dollar sign", map[string]string{"table.yaml": table("raw")}, 1},
		{"a DataSet has the name", map[string]string{"table.yaml": table("raw"), "set.yaml": strings.Replace(salesSet, "name: sales", "name: raw", 1), "src.yaml": salesSource}, 0},
		{"no panel reads it", map[string]string{"sales.yaml": salesSource + "---\n" + salesSet, "sm.yaml": "apiVersion: bino.bi/v1alpha1\nkind: SmallMultiple\nmetadata: {name: sm}\nspec: {dataset: $raw, unitScaling: 1, scale: 1, base: {kind: Table, spec: {}}, panels: {items: [{label: a, dataset: sales}]}}\n"}, 0},
		{"not used", map[string]string{"table.yaml": table("sales"), "sales.yaml": salesSource + "---\n" + salesSet}, 0},
		{"read by a DataSet", map[string]string{"table.yaml": table("$raw"), "set.yaml": strings.Replace(salesSet, "sales_src", "raw", 1)}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.files["raw.yaml"] = src
			res := run(t, loadProject(t, tt.files))
			got := byRule(res.Findings, lint.RuleSourceUnreadable)
			if len(got) != tt.want {
				t.Fatalf("findings = %+v", res.Findings)
			}
			if tt.want == 0 {
				return
			}
			if f := got[0]; f.Severity != "error" || f.Line != 7 || filepath.Base(f.File) != "raw.yaml" || !strings.Contains(f.Message, `DataSource "raw" cannot be read`) {
				t.Errorf("finding = %+v", f)
			}
			if csv := byRule(res.Findings, lint.RuleCSVFormat); len(csv) != 0 {
				t.Errorf("the file is reported twice: %+v", csv)
			}
			if !slices.Contains(res.FailedSources, "raw") {
				t.Errorf("FailedSources = %v", res.FailedSources)
			}
		})
	}
}

// A panel of a SmallMultiple reads its own dataset and can replace fields of
// the base.
func TestScenarioColumnPanels(t *testing.T) {
	const head = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: sales}
spec: {query: "SELECT 'a' AS category, 1 AS ac1"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: plan}
spec: {query: "SELECT 'a' AS category, 1 AS ac1, 2 AS pl1"}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: p}
spec:
  children:
    - {kind: Table, spec: {dataset: sales, scenarios: [ac1]}}
    - kind: SmallMultiple
      spec:
        unitScaling: 1
        scale: 1
`
	const both = "        base: {kind: Table, spec: {scenarios: [ac1, pl1]}}\n"
	const one = "        base: {kind: Table, spec: {scenarios: [ac1]}}\n"
	missing := func(set string) string {
		return `scenarios reads column "pl1", which DataSet "` + set + `" does not have`
	}
	for _, tt := range []struct {
		name, spec string
		want       []string // path: message
	}{
		{"every panel has its own", both + "        dataset: sales\n        panels: {items: [{label: a, dataset: plan}]}\n", nil},
		{"one has the dataset of all", both + "        dataset: sales\n        panels: {items: [{label: a, dataset: plan}, {label: b}]}\n", []string{"spec.children.1.spec.base.spec.scenarios.1: " + missing("sales")}},
		{"by panels have it", both + "        dataset: sales\n        panels: {by: category, items: [{label: a, dataset: plan}]}\n", []string{"spec.children.1.spec.base.spec.scenarios.1: " + missing("sales")}},
		{"its own lacks the column", both + "        dataset: plan\n        panels: {items: [{label: a}, {label: b, dataset: sales}]}\n", []string{"spec.children.1.spec.base.spec.scenarios.1: " + missing("sales")}},
		{"the panel reads less", both + "        dataset: plan\n        panels: {items: [{label: a, dataset: sales, spec: {scenarios: [ac1]}}]}\n", nil},
		{"the panel reads more", one + "        dataset: plan\n        panels: {items: [{label: a}, {label: b, dataset: sales, spec: {scenarios: [ac1, pl1]}}]}\n", []string{"spec.children.1.spec.panels.items.1.spec.scenarios.1: " + missing("sales")}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			docs := loadProject(t, map[string]string{"main.yaml": head + tt.spec})
			columns := map[string][]string{"sales": {"category", "ac1"}, "plan": {"category", "ac1", "pl1"}}
			for check, findings := range map[string][]lint.Finding{
				"lint":  byRule(run(t, docs).Findings, lint.RuleScenarioColumn),
				"build": CheckLoaded(context.Background(), docs, &Loaded{Columns: columns}, nil, nil, nil),
			} {
				got := make([]string, 0, len(findings))
				for _, f := range findings {
					got = append(got, f.Path+": "+f.Message)
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("%s: findings = %q, want %q", check, got, tt.want)
				}
			}
		})
	}
}
