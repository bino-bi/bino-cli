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
	"bino.bi/bino/internal/report/datacheck"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/spec"
)

// TestFilterDays draws pages whose filters compare a day with the dates in the
// rows. The build and lint must find the same, and the build runs no query for it.
func TestFilterDays(t *testing.T) {
	const data = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: times}
spec: {query: "SELECT 'a' AS category, date_trunc('month', d) AS date, 1 AS ac1 FROM (VALUES (DATE '2026-01-05'), (DATE '2026-02-05'), (NULL)) t(d)"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: days}
spec: {query: "SELECT 'a' AS category, date_trunc('month', d)::DATE AS date, 1 AS ac1 FROM (VALUES (DATE '2026-01-05'), (DATE '2026-02-05'), (NULL)) t(d)"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: texts}
spec: {query: "SELECT 'a' AS category, date, 1 AS ac1 FROM (VALUES ('2026-01-31T00:00:00Z'), ('n/a')) t(date)"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: slots}
spec: {query: "SELECT 'a' AS category, '2026-01-31 08:00-12:00' AS date, 1 AS ac1"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: empty}
spec: {query: "SELECT 'a' AS category, now() AS date, 1 AS ac1 WHERE false"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: unknown}
spec: {query: "SELECT 'a' AS category, NULL::TIMESTAMP AS date, 1 AS ac1"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: src}
spec: {type: inline, content: [{category: a, date: "2026-01-31T00:00:00Z", ac1: 1}]}
---
apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: month, params: [{name: MONTH, type: date, default: 2026-01-01}]}
spec: {dataset: times, scenarios: [ac1], filter: "date = '${MONTH}'"}
---
`
	page := func(params, child string) string {
		return "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata: {name: p" + params + "}\nspec: {children: [" + child + "]}\n---\n"
	}
	table := func(dataset, filter string) string {
		return page("", `{kind: Table, spec: {dataset: `+dataset+`, scenarios: [ac1], filter: "`+filter+`"}}`)
	}
	param := func(typ, value string) string {
		return ", params: [{name: MONTH, type: " + typ + ", default: " + value + "}]"
	}
	panels := func(dataset, panels string) string {
		return page("", `{kind: SmallMultiple, spec: {dataset: `+dataset+`, unitScaling: 1, scale: 1, base: {kind: Table, ref: month}, panels: `+panels+`}}`)
	}
	const (
		filterOf = `{kind: Table, spec: {dataset: times, scenarios: [ac1], filter: "date = '${MONTH}'"}}`
		time     = `filter compares column "date" as text with a plain day, but DataSet "times" has days with a time, like 2026-01-31T00:00:00Z: `
		day      = `filter compares column "date" as text with a day and a time, but DataSet "days" has plain days, like 2026-01-31: `
		cast     = "; cast the column with ::DATE in the SQL"
		plain    = "; write the plain day in the filter"
		none     = "no row is equal"
		later    = "the rows of that day count as later"
		earlier  = "the rows of that day count as earlier"
	)
	timeEqual, timeOrder := "44:82: "+time+none+cast, "44:82: "+time+later+cast
	dayEqual, dayOrder := "44:81: "+day+none+plain, "44:81: "+day+earlier+plain
	tests := []struct {
		name, pages, art string
		want             []string // line:column: message
	}{
		{"day and time, =", table("times", "date = '2026-01-01'"), "", []string{timeEqual}},
		{"day and time, <>", table("times", "date <> '2026-01-01'"), "", []string{timeEqual}},
		{"day and time, IN", table("times", "category = 'a' AND date IN ('2026-01-01')"), "", []string{timeEqual}},
		{"day and time, <=", table("times", "date <= '2026-01-01'"), "", []string{timeOrder}},
		{"day and time, >", table("times", "date > '2026-01-01'"), "", []string{timeOrder}},
		{"day and time, BETWEEN", table("times", "date BETWEEN '2026-01-01' AND '2026-02-01'"), "", []string{timeOrder}},
		{"day and time, the right ones", table("times", "date >= '2026-01-01' AND date < '2026-02-01' AND '2026-01-01' <= date"), "", nil},
		{"day and time, equal as text", table("times", "date = '2026-01-01T00:00:00Z'"), "", nil},
		{"day and time, only the day", table("times", "SUBSTRING(date, 1, 10) = '2026-01-01' OR date LIKE '2026-01-01%'"), "", nil},
		{"several in one filter", table("times", "date = '2026-01-01' OR date <= '2026-01-01'"), "", []string{timeEqual}},
		{"plain day, =", table("days", "date = '2026-01-01T00:00:00Z'"), "", []string{dayEqual}},
		{"plain day, = at noon", table("days", "date = '2026-01-01T12:00:00Z'"), "", []string{dayEqual}},
		{"plain day, >=", table("days", "date >= '2026-01-01T00:00:00Z'"), "", []string{dayOrder}},
		{"plain day, <", table("days", "date < '2026-02-01T00:00:00Z'"), "", []string{dayOrder}},
		{"plain day, BETWEEN", table("days", "date BETWEEN '2026-01-01T00:00:00Z' AND '2026-02-01T00:00:00Z'"), "", []string{dayOrder}},
		{"plain day, the right ones", table("days", "date <= '2026-01-01T00:00:00Z' OR date > '2026-02-01T00:00:00Z' OR date >= '2026-01-01T12:00:00Z'"), "", nil},
		{"plain day, not noon", table("days", "date <> '2026-01-01T12:00:00Z' AND date NOT IN ('2026-01-01T12:00:00Z')"), "", nil},
		{"both forms, IN", table("times", "date IN ('2026-01-01', '2026-01-01T00:00:00Z')"), "", nil},
		{"both forms, OR", table("days", "date = '2026-01-01' OR date = '2026-01-01T00:00:00Z'"), "", nil},
		{"both forms, NOT IN", table("days", "date NOT IN ('2026-01-01', '2026-01-01T00:00:00Z')"), "", nil},
		{"both forms, <= and LIKE", table("times", "date <= '2026-01-01' OR date LIKE '2026-01-01%'"), "", nil},
		{"both forms of another day", table("times", "date IN ('2026-01-01', '2026-02-01T00:00:00Z')"), "", []string{timeEqual}},
		{"a range in both forms", table("times", "date >= '2026-01-01T00:00:00Z' AND date <= '2026-01-01'"), "", []string{timeOrder}},
		{"in a comment", table("times", "ac1 > 0 /* AND date = '2026-01-01' AND category = 'a' */"), "", nil},
		{"a text that starts with a time", table("slots", "date = '2026-01-31'"), "", nil},
		{"plain day, a day", table("days", "date = '2026-01-01'"), "", nil},
		{"a text that is sometimes a date", table("texts", "date = '2026-01-31'"), "", nil},
		{"no rows", table("empty", "date = '2026-01-31'"), "", nil},
		{"no date in the rows", table("unknown", "date = '2026-01-31'"), "", nil},
		{"no such column", table("times", "day = '2026-01-31'"), "", nil},
		{"a source", table("$src", "date = '2026-01-31'"), "", []string{"44:81: " + strings.Replace(time, `DataSet "times"`, `DataSource "src"`, 1) + none + cast}},
		{"a param with a default", page(param("date", "2026-01-01"), filterOf), "", []string{"44:82: " + time + none + cast}},
		{"a param that is a text with a time", page(param("string", `"2026-01-01T00:00:00Z"`), filterOf), "", nil},
		{"a param without a value", page(", params: [{name: MONTH}]", filterOf), "", nil},
		{"a date_time param", page(param("date_time", "2026-01-01"), strings.Replace(filterOf, "times", "days", 1)), "", []string{dayEqual}},
		{"two values of a param are one warning", page(param("date", "2026-01-01"), filterOf), ", layoutPages: [{page: p, params: {MONTH: 2026-02-01}}, {page: p, params: {MONTH: 2026-01-01}}]", []string{timeEqual}},
		{"the artefact has the param", page(param("string", "x"), filterOf), ", layoutPages: [{page: p, params: {MONTH: 2026-02-01}}]", []string{timeEqual}},
		{"the default of a ref", page("", "{kind: Table, ref: month}"), "", []string{"39:50: " + time + none + cast}},
		{"the param of a ref", page("", `{kind: Table, ref: month, params: {MONTH: "2026-02-01"}}`), "", []string{"39:50: " + time + none + cast}},
		{"the ref has another filter", page("", `{kind: Table, ref: month, spec: {filter: "ac1 > 0"}}`), "", nil},
		{"the ref has another dataset", page("", `{kind: Table, ref: month, spec: {dataset: days}}`), "", nil},
		{"in a grid in a card", page("", `{kind: LayoutCard, spec: {children: [{kind: Grid, spec: {rowHeaders: [r], columnHeaders: [c], children: [{row: r, column: c, kind: Table, ref: month}]}}]}}`), "", []string{"39:50: " + time + none + cast}},
		{"a tree node", page("", `{kind: Tree, spec: {edges: [], nodes: [{id: a, kind: Table, spec: {dataset: times, scenarios: [ac1], filter: "date = '2026-01-01'"}}]}}`), "", []string{"44:128: " + time + none + cast}},
		{"the base of panels", panels("times", "{by: category}"), "", []string{"39:50: " + time + none + cast}},
		{"the filter of an item", panels("days", `{items: [{label: a, filter: "date = '2026-01-01'"}, {label: b, dataset: times, filter: "date = '2026-01-01T00:00:00Z'"}]}`), "", []string{"39:50: " + time + none + cast}},
		{"the item has the wrong filter", panels("days", `{items: [{label: a, filter: "date = '2026-01-01T00:00:00Z'"}]}`), "", []string{"44:158: " + day + none + plain}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			text := data + tt.pages + "apiVersion: bino.bi/v1alpha1\nkind: ReportArtefact\nmetadata: {name: r}\nspec: {filename: r.pdf, title: R" + tt.art + "}\n"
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
			var queries int
			var build []lint.Finding
			b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", QueryLogger: func(string) { queries++ }}
			if _, err := b.RenderArtefactHTML(context.Background(), docs, arts[0]); err != nil {
				t.Fatal(err)
			}
			without := queries
			b.DataChecks.OnFinding = func(f lint.Finding) { build = append(build, f) }
			if _, err := b.RenderArtefactHTML(context.Background(), docs, arts[0]); err != nil {
				t.Fatal(err)
			}
			if queries != 2*without {
				t.Errorf("the check ran %d queries", queries-2*without)
			}
			for check, findings := range map[string][]lint.Finding{"build": build, "lint": LintFilters(context.Background(), docs, results, nil)} {
				var got []string
				for _, f := range findings {
					if f.RuleID != lint.RuleFilterDayTime || f.Severity != "warning" || f.File != filepath.Join(dir, "main.yaml") {
						t.Errorf("%s: finding = %+v", check, f)
					}
					got = append(got, fmt.Sprintf("%d:%d: %s", f.Line, f.Column, f.Message))
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("%s: findings = %q, want %q", check, got, tt.want)
				}
			}
		})
	}
}

// TestFilterDays_TreeRef draws two tree nodes of one document. Lint does not
// check them.
func TestFilterDays_TreeRef(t *testing.T) {
	docs := []config.Document{
		usesDoc("DataSet", "times", `{"query": "SELECT 'a' AS category, TIMESTAMP '2026-01-31' AS date, 1 AS ac1"}`),
		usesDoc("Table", "t", `{"dataset": "times", "filter": "date = '2026-01-31'"}`),
		usesDoc("LayoutPage", "p", `{"children": [{"kind": "Tree", "spec": {"edges": [], "nodes": [
			{"id": "a", "kind": "Table", "ref": "t", "spec": {"filter": "date >= '2026-01-31'"}},
			{"id": "b", "kind": "Table", "ref": "t"},
			{"id": "c", "kind": "Table", "ref": "t", "spec": {"filter": "date <= '2026-01-31'\n"}}]}}]}`),
	}
	var got []string
	b := &Builder{Workdir: t.TempDir(), EngineVersion: "v1.0.0", DataChecks: DataChecks{OnFinding: func(f lint.Finding) {
		got = append(got, f.Path)
	}}}
	if _, err := b.RenderArtefactHTML(context.Background(), docs, config.Artifact{Document: usesDoc("ReportArtefact", "r", `{}`)}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"spec.filter", "spec.children.0.spec.nodes.2.spec.filter"}; !slices.Equal(got, want) {
		t.Errorf("findings = %q, want %q", got, want)
	}
}

// TestFilterDays_Markdown checks the components that the Markdown of a
// DocumentArtefact draws. The build of a report does not check them.
func TestFilterDays_Markdown(t *testing.T) {
	dir := t.TempDir()
	const table = "apiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata: {name: %s}\nspec: {dataset: times, scenarios: [ac1], filter: \"date = '2026-01-31'\"}\n---\n"
	manifest := `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: times}
spec: {query: "SELECT 'a' AS category, TIMESTAMP '2026-01-31' AS date, 1 AS ac1"}
---
` + fmt.Sprintf(table, "drawn") + fmt.Sprintf(table, "unused") + `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: p}
spec: {children: [{kind: Table, spec: {dataset: times, scenarios: [ac1]}}]}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: r}
spec: {filename: r.pdf, title: R}
---
apiVersion: bino.bi/v1alpha1
kind: DocumentArtefact
metadata: {name: doc}
spec: {format: a4, filename: doc.pdf, title: D, sources: [doc.md]}
`
	for name, text := range map[string]string{"main.yaml": manifest, "doc.md": ":ref[Table:drawn]\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	reports, err := config.CollectArtefacts(docs)
	if err != nil {
		t.Fatal(err)
	}
	documents, err := config.CollectDocumentArtefacts(docs)
	if err != nil {
		t.Fatal(err)
	}
	results, _, err := dataset.Execute(context.Background(), dir, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []lint.Finding
	b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", DataChecks: DataChecks{OnFinding: func(f lint.Finding) { got = append(got, f) }}}
	if _, err := b.RenderArtefactHTML(context.Background(), docs, reports[0]); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("report: findings = %+v", got)
	}
	if _, err := b.RenderDocumentHTML(context.Background(), docs, documents[0], DocumentArtefactRenderOptions{}); err != nil {
		t.Fatal(err)
	}
	for check, findings := range map[string][]lint.Finding{"build": got, "lint": LintFilters(context.Background(), docs, results, nil)} {
		if len(findings) != 1 || findings[0].RuleID != lint.RuleFilterDayTime || findings[0].Line != 9 {
			t.Errorf("%s: findings = %+v", check, findings)
		}
	}
}

// TestLintFilters_Variants has a DataSet and a page for each of two artefacts.
func TestLintFilters_Variants(t *testing.T) {
	set := func(only, query string) config.Document {
		doc := usesDoc("DataSet", "sales", `{"query": "SELECT 1 AS ac1, `+query+` AS date"}`)
		constraint, err := spec.ParseMixedConstraints([]any{"labels.only==" + only})
		if err != nil {
			t.Fatal(err)
		}
		doc.Constraints = constraint
		return doc
	}
	report := func(name string) config.Document {
		doc := usesDoc("ReportArtefact", name, `{"filename": "r.pdf", "title": "R", "layoutPages": ["`+name+`"]}`)
		doc.Labels = map[string]string{"only": name}
		return doc
	}
	page := func(name, filter string) config.Document {
		return usesDoc("LayoutPage", name, `{"children": [{"kind": "Table", "spec": {"dataset": "sales", "filter": "`+filter+`"}}]}`)
	}
	docs := []config.Document{
		set("day", "DATE '2026-01-31'"), set("time", "TIMESTAMP '2026-01-31'"), report("day"), report("time"),
		page("day", "date = '2026-01-31'"), page("time", "date = '2026-01-31T00:00:00Z'"),
	}
	sets, _ := datacheck.Variants(docs)
	if len(sets) != 2 {
		t.Fatalf("%d sets", len(sets))
	}
	for _, set := range sets {
		results, _, err := dataset.Execute(context.Background(), t.TempDir(), set, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := LintFilters(context.Background(), set, results, nil); len(got) != 0 {
			t.Errorf("findings = %+v", got)
		}
	}
}

// TestLintFilters_Drawn checks each page as its artefacts and routes draw it.
func TestLintFilters_Drawn(t *testing.T) {
	times := usesDoc("DataSet", "times", `{"query": "SELECT TIMESTAMP '2026-01-31' AS date, 1 AS ac1"}`)
	page := func(name, constraint string) config.Document {
		doc := usesDoc("LayoutPage", name, `{"children": [{"kind": "Table", "metadata": {"constraints": [`+constraint+`]}, "spec": {"dataset": "times", "filter": "date = '${D}'"}}]}`)
		day := "2026-01-31"
		doc.Params = []config.LayoutPageParamSpec{{Name: "D", Type: "string", Default: &day}}
		return doc
	}
	report := usesDoc("ReportArtefact", "r", `{"filename": "r.pdf", "title": "R", "layoutPages": ["in*"]}`)
	live := func(route string) config.Document {
		return usesDoc("LiveReportArtefact", "l", `{"title": "L", "routes": {"/": `+route+`}}`)
	}
	constrained := func(kind, name, raw string) config.Document {
		doc := usesDoc(kind, name, raw)
		constraint, err := spec.ParseMixedConstraints([]any{"artefactKind==screenshot"})
		if err != nil {
			t.Fatal(err)
		}
		doc.Constraints = constraint
		return doc
	}
	for _, tt := range []struct {
		name string
		docs []config.Document
		want int
	}{
		{"the report", []config.Document{page("in", ""), report}, 1},
		{"a child for the build", []config.Document{page("in", `"mode==build"`), report}, 1},
		{"a child for serve without a route", []config.Document{page("in", `"mode==serve"`), report}, 0},
		{"a child for serve", []config.Document{page("in", `"mode==serve"`), report, live(`{"artefact": "r"}`)}, 1},
		{"a route with the default", []config.Document{page("other", ""), report, live(`{"layoutPages": ["other"]}`)}, 1},
		{"a route with a right value", []config.Document{page("other", ""), report, live(`{"layoutPages": [{"page": "other", "params": {"D": "2026-01-31T00:00:00Z"}}]}`)}, 0},
		{"a route with a wrong value", []config.Document{page("other", ""), report, live(`{"layoutPages": [{"page": "other", "params": {"D": "2026-02-28"}}]}`)}, 1},
		{"a route with a value of the request", []config.Document{page("other", ""), report, live(`{"layoutPages": [{"page": "other", "params": {"D": "${DAY}"}}], "queryParams": [{"name": "DAY", "default": "2026-01-31"}]}`)}, 0},
		{"no artefact", []config.Document{page("other", ""), report}, 1},
		{"a source with the name of the dataset", []config.Document{page("in", ""), report, usesDoc("DataSource", "times", `{"type": "inline", "content": [{"ac1": 1}]}`)}, 1},
		{"a source with that name that is bound", []config.Document{page("in", ""), report, usesDoc("DataSource", "times", `{"type": "inline", "content": [{"ac1": 1}]}`), usesDoc("Table", "t", `{"dataset": "$times"}`)}, 0},
		{"two reports", []config.Document{page("in", ""), report, usesDoc("ReportArtefact", "r2", `{"filename": "r2.pdf", "title": "R", "layoutPages": [{"page": "in", "params": {"D": "2026-01-31T00:00:00Z"}}]}`)}, 1},
		{"two reports, the second is wrong", []config.Document{page("in", ""), usesDoc("ReportArtefact", "r2", `{"filename": "r2.pdf", "title": "R", "layoutPages": [{"page": "in", "params": {"D": "2026-01-31T00:00:00Z"}}]}`), report}, 1},
		{"no artefact, a child for a label", []config.Document{page("other", `"labels.a==b"`), report}, 0},
		{"a screenshot with constraints", []config.Document{page("in", ""), report, constrained("ScreenshotArtefact", "s", `{"filename": "s.png", "refs": []}`)}, 1},
		{"a document with constraints", []config.Document{page("in", ""), report, constrained("DocumentArtefact", "d", `{"filename": "d.pdf", "sources": []}`)}, 1},
		{"no artefact, and constraints", []config.Document{page("other", ""), report, constrained("DataSet", "x", `{"query": "SELECT 1 AS ac1"}`)}, 0},
	} {
		docs := append([]config.Document{times}, tt.docs...)
		results, _, err := dataset.Execute(context.Background(), t.TempDir(), docs, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := LintFilters(context.Background(), docs, results, nil); len(got) != tt.want {
			t.Errorf("%s: findings = %+v, want %d", tt.name, got, tt.want)
		}
	}
}
