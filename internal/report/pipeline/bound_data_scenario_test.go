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
	"bino.bi/bino/internal/report/lint"
)

// TestBuild_ScenarioColumns draws pages whose components ask for columns that
// the loaded rows do and do not have. Nothing here fails the build.
func TestBuild_ScenarioColumns(t *testing.T) {
	const data = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: sales}
spec: {query: "SELECT 'a' AS category, 1 AS ac1, CAST(NULL AS INTEGER) AS fc1, 2 AS pp9"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: empty}
spec: {query: "SELECT 1 AS ac1 WHERE false"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: derived}
spec:
  query: "SELECT 'a' AS category, make_date(y, 1, 1) AS date, y AS ac1, y AS pp2 FROM (VALUES (2024), (2025)) t(y)"
  derive: {pp1: {from: ac1, shift: 1 year, grain: year}}
  constants: {note: x}
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: src}
spec: {type: inline, content: [{category: a, ac1: 1}, {category: b, pp1: 2}]}
---
apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: table}
spec: {dataset: sales, scenarios: [ac1, pp7]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutCard
metadata: {name: card}
spec:
  children:
    - {kind: Table, spec: {dataset: sales, scenarios: [ac1, pp8]}}
---
`
	page := func(name, body string) string {
		return "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata:\n  name: " + name + body + "\n---\n"
	}
	const tableParam = `apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: per_panel, params: [{name: S, default: pl1}]}
spec: {dataset: sales, scenarios: ["${S}", pl3], variances: ["dac1_${S}_pos"]}
---
`
	child := func(c string) string { return "\nspec:\n  children:\n    - " + c }
	tests := []struct {
		name, pages, art string
		want             []string // line: column
	}{
		{"missing", page("p", child("{kind: Table, spec: {dataset: sales, scenarios: [ac1, pl1]}}")), "", []string{`42: scenarios reads column "pl1", which DataSet "sales" does not have`}},
		{"variance", page("p", child("{kind: Table, spec: {dataset: sales, scenarios: [ac1], variances: [dpp1_ac1_pos]}}")), "", []string{`42: variance dpp1_ac1_pos needs column "pp1", which DataSet "sales" does not have`}},
		{"a column of empty cells is there", page("p", child("{kind: Table, spec: {dataset: sales, scenarios: [ac1, fc1]}}")), "", nil},
		{"no rows", page("p", child("{kind: Table, spec: {dataset: empty, scenarios: [pl1]}}")), "", nil},
		{"derived", page("p", child("{kind: Table, spec: {dataset: derived, scenarios: [ac1, pp1]}}")), "", nil},
		{"rows of a source differ", page("p", child("{kind: Table, spec: {dataset: $src, scenarios: [ac1, pp1]}}")), "", nil},
		{"missing in a source", page("p", child("{kind: Table, spec: {dataset: $src, scenarios: [ac1, pl1]}}")), "", []string{`42: scenarios reads column "pl1", which DataSource "src" does not have`}},
		{"a DataSet with the sign of a source", page("p", child("{kind: Table, spec: {dataset: $sales, scenarios: [ac1, pl1]}}")), "", []string{`42: scenarios reads column "pl1", which DataSet "sales" does not have`}},
		{"a source without its sign", page("p", child("{kind: Table, spec: {dataset: $src}}")+"\n    - {kind: Table, spec: {dataset: src, scenarios: [pl1]}}"), "", []string{`43: scenarios reads column "pl1", which DataSource "src" does not have`}},
		{"a card that is not drawn has the name of the page", page("card", child("{kind: Table, spec: {dataset: sales, scenarios: [ac1]}}")), "", nil},
		{"a page has the name of a card", page("card", child("{kind: Table, spec: {dataset: sales, scenarios: [pl1]}}")), "", []string{`42: scenarios reads column "pl1", which DataSet "sales" does not have`}},
		{"a page draws the card of its name", page("card", child("{kind: LayoutCard, ref: card}")), "", []string{`34: scenarios reads column "pp8", which DataSet "sales" does not have`}},
		{"by ref", page("p", child("{kind: Table, ref: table}")), "", []string{`27: scenarios reads column "pp7", which DataSet "sales" does not have`}},
		{"the ref replaces the scenarios", page("p", child("{kind: Table, ref: table, spec: {scenarios: [ac1]}}")), "", nil},
		{"in a card", page("p", child("{kind: LayoutCard, ref: card}")), "", []string{`34: scenarios reads column "pp8", which DataSet "sales" does not have`}},
		{"tree node by ref", page("p", child("{kind: Tree, spec: {edges: [], nodes: [{id: a, kind: Table, ref: table}]}}")), "", []string{`27: scenarios reads column "pp7", which DataSet "sales" does not have`}},
		{"tree node by ref, in a grid", page("p", child("{kind: Grid, spec: {rowHeaders: [r], columnHeaders: [c], children: [{row: r, column: c, kind: Tree, spec: {edges: [], nodes: [{id: a, kind: Table, ref: table}]}}]}}")), "", []string{`27: scenarios reads column "pp7", which DataSet "sales" does not have`}},
		{"the tree node replaces the scenarios", page("p", child("{kind: Tree, spec: {edges: [], nodes: [{id: a, kind: Table, ref: table, spec: {scenarios: [ac1]}}]}}")), "", nil},
		{"the tree node has the wrong scenario", page("p", child("{kind: Tree, spec: {edges: [], nodes: [{id: a, kind: Table, ref: table, spec: {scenarios: [pl1]}}]}}")), "", []string{`42: scenarios reads column "pl1", which DataSet "sales" does not have`}},
		{"the tree node replaces the dataset", page("p", child("{kind: Tree, spec: {edges: [], nodes: [{id: a, kind: Table, ref: table, spec: {dataset: derived}}]}}")), "", []string{`27: scenarios reads column "pp7", which DataSet "derived" does not have`}},
		{"not drawn", page("p", child("{kind: Table, spec: {dataset: sales, scenarios: [ac1]}}")) + page("q", child("{kind: Table, spec: {dataset: sales, scenarios: [pl1]}}")), ", layoutPages: [p]", nil},
		{"preview only", page("p", child(`{kind: Table, metadata: {constraints: ["mode==preview"]}, spec: {dataset: sales, scenarios: [pl1]}}`)), "", nil},
		{"inline DataSet", page("p", child("{kind: Table, spec: {dataset: {query: \"SELECT 1 AS ac1\"}, scenarios: [ac1, pl1]}}")), "", []string{`42: scenarios reads column "pl1", which the inline DataSet does not have`}},
		{"the parameter of the panels", tableParam + page("p", child("{kind: SmallMultiple, spec: {dataset: sales, unitScaling: 1, scale: 1, base: {kind: Table, ref: per_panel}, panels: {by: category, param: S}}}")), "", []string{`39: scenarios reads column "pl3", which DataSet "sales" does not have`}},
		{"the parameter of panels with items", tableParam + page("p", child("{kind: SmallMultiple, spec: {dataset: sales, unitScaling: 1, scale: 1, base: {kind: Table, ref: per_panel}, panels: {param: S, items: [{label: ac1}]}}}")), "", []string{`39: scenarios reads column "pl3", which DataSet "sales" does not have`}},
		{"with parameters", page("p", "\n  params: [{name: S}]"+child("{kind: Table, spec: {dataset: sales, scenarios: [ac1, \"${S}\"]}}")), ", layoutPages: [{page: p, params: {S: pl1}}, {page: p, params: {S: fc1}}]",
			[]string{`43: scenarios reads column "pl1", which DataSet "sales" does not have`}},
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
			var queries int
			var got []string
			b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", QueryLogger: func(string) { queries++ }}
			if _, err := b.RenderArtefactHTML(context.Background(), docs, arts[0]); err != nil {
				t.Fatal(err)
			}
			without := queries
			b.DataChecks.OnFinding = func(f lint.Finding) {
				if f.RuleID != lint.RuleScenarioColumn || f.Severity != "warning" || f.File != filepath.Join(dir, "main.yaml") {
					t.Errorf("finding = %+v", f)
				}
				got = append(got, fmt.Sprintf("%d: %s", f.Line, f.Message))
			}
			if _, err := b.RenderArtefactHTML(context.Background(), docs, arts[0]); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("findings = %q, want %q", got, tt.want)
			}
			if queries != without { // the second render has its rows from the cache
				t.Errorf("the check ran %d queries", queries-without)
			}
		})
	}
}

// TestBuild_MeasureColumns draws charts whose measures ask for columns that the
// rows do not have. Only a scenario slot is a finding of the build.
func TestBuild_MeasureColumns(t *testing.T) {
	for _, tt := range []struct {
		name, kind, spec string
		want             []string
	}{
		{"scatter", "ChartScatter", `{"dataset": "sales", "x": "fc1", "y": {"measure": "fc2"}, "level": "category"}`, []string{`x reads column "fc1"`, `y reads column "fc2"`}},
		{"bubble", "ChartBubble", `{"dataset": "sales", "x": "ac1", "y": "ac1", "size": "pl1", "level": "category"}`, []string{`size reads column "pl1"`}},
		{"bullet", "ChartBullet", `{"dataset": "sales", "actual": "ac1", "target": "pl1", "level": "category"}`, []string{`target reads column "pl1"`}},
		{"present", "ChartScatter", `{"dataset": "sales", "x": "ac1", "y": "ac1", "level": "category"}`, nil},
		{"other columns", "ChartScatter", `{"dataset": "sales", "x": "ac1", "y": "price", "level": "subCategory", "filter": "[nope] = 1"}`, nil},
	} {
		docs := []config.Document{
			usesDoc("DataSet", "sales", `{"query": "SELECT 'a' AS category, 1 AS ac1"}`),
			usesDoc("LayoutPage", "p", `{"children": [{"kind": "`+tt.kind+`", "spec": `+tt.spec+`}]}`),
		}
		var got []string
		b := &Builder{Workdir: t.TempDir(), EngineVersion: "v1.0.0", DataChecks: DataChecks{OnFinding: func(f lint.Finding) {
			if f.RuleID != lint.RuleDatasetColumn || f.Severity != "warning" {
				t.Errorf("%s: finding = %+v", tt.name, f)
			}
			text, _, _ := strings.Cut(f.Message, ",")
			got = append(got, text)
		}}}
		if _, err := b.RenderArtefactHTML(context.Background(), docs, config.Artifact{Document: usesDoc("ReportArtefact", "r", `{}`)}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: findings = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// Both are in the page under one name, and the engine shows one of them.
func TestBuild_ScenarioColumns_SourceAndDataSetOfOneName(t *testing.T) {
	docs := []config.Document{
		usesDoc("DataSource", "x", `{"type": "inline", "content": [{"category": "a", "ac1": 1}]}`),
		usesDoc("DataSet", "x", `{"query": "SELECT category, 1 AS fc1 FROM x"}`),
		usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "spec": {"dataset": "$x", "scenarios": ["ac1"]}}, {"kind": "Table", "spec": {"dataset": "x", "scenarios": ["ac1"]}}]}`),
	}
	b := &Builder{Workdir: t.TempDir(), EngineVersion: "v1.0.0", DataChecks: DataChecks{OnFinding: func(f lint.Finding) { t.Errorf("finding = %+v", f) }}}
	if _, err := b.RenderArtefactHTML(context.Background(), docs, config.Artifact{Document: usesDoc("ReportArtefact", "r", `{}`)}); err != nil {
		t.Fatal(err)
	}
}

// TestBuildDocument_ScenarioColumns checks the components that the Markdown of a
// DocumentArtefact draws.
func TestBuildDocument_ScenarioColumns(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: sales}
spec: {query: "SELECT 'a' AS category, 1 AS ac1"}
---
apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: drawn}
spec: {dataset: sales, scenarios: [ac1, pp1]}
---
apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: fine}
spec: {dataset: sales, scenarios: [ac1]}
---
apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: unused}
spec: {dataset: sales, scenarios: [pp2]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: p}
spec:
  children:
    - {kind: Table, ref: fine, spec: {scenarios: [pp3]}}
---
apiVersion: bino.bi/v1alpha1
kind: DocumentArtefact
metadata: {name: doc}
spec: {format: a4, filename: doc.pdf, title: D, sources: [doc.md]}
`
	dir := t.TempDir()
	for name, text := range map[string]string{"main.yaml": manifest, "doc.md": ":ref[Table:drawn]\n\n:ref[Table:fine]\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	arts, err := config.CollectDocumentArtefacts(docs)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", DataChecks: DataChecks{OnFinding: func(f lint.Finding) {
		got = append(got, fmt.Sprintf("%s:%d: %s (%s)", filepath.Base(f.File), f.Line, f.Message, f.Severity))
	}}}
	for _, opts := range []DocumentArtefactRenderOptions{{}, {TOCOnly: true}, {RenderMode: "preview"}} {
		if _, err := b.RenderDocumentHTML(context.Background(), docs, arts[0], opts); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{`main.yaml:9: scenarios reads column "pp1", which DataSet "sales" does not have (warning)`}
	if !slices.Equal(got, want) {
		t.Errorf("findings = %q, want %q", got, want)
	}
}
