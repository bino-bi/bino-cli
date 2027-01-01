package lint

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/spec"
)

func refDoc(kind, name, specJSON string) Document {
	return Document{
		Kind: kind, Name: name, File: "/p/" + name + ".yaml", Position: 1,
		Raw: json.RawMessage(`{"kind":"` + kind + `","metadata":{"name":"` + name + `"},"spec":` + specJSON + `}`),
	}
}

func refPage(children string) Document {
	return refDoc("LayoutPage", "page", `{"children":[`+children+`]}`)
}

func TestDatasetReferenceUndefined(t *testing.T) {
	sales := refDoc("DataSet", "sales", `{"query":"SELECT 1"}`)
	src := refDoc("DataSource", "csv", `{"type":"csv"}`)
	onlyPreview := refDoc("DataSet", "draft", `{"query":"SELECT 1"}`)
	onlyPreview.Constraints = []*spec.Constraint{{}}
	plugin := refDoc("AcmeFeed", "feed", `{"dataset":"warehouse"}`)

	tests := []struct {
		name string
		docs []Document
		want []string // "path: part of the message"
	}{
		{"known names", []Document{refPage(`{"kind":"Table","spec":{"dataset":"sales"}},{"kind":"Text","spec":{"dataset":["sales","$csv"]}}`)}, nil},
		{"typo with the nearest name", []Document{refPage(`{"kind":"Table","spec":{"dataset":"slaes"}}`)},
			[]string{`spec.children.0.spec.dataset: DataSet "slaes" is not defined, so the component shows no data; did you mean "sales"?`}},
		{"names are case sensitive", []Document{refPage(`{"kind":"Table","spec":{"dataset":"Sales"}}`)}, []string{`did you mean "sales"`}},
		{"nothing near", []Document{refPage(`{"kind":"Table","spec":{"dataset":"something_else"}}`)}, []string{`DataSet "something_else" is not defined`}},
		{"typo in a source", []Document{refPage(`{"kind":"Table","spec":{"dataset":"$cvs"}}`)},
			[]string{`DataSource "cvs" is not defined, so the component shows no data; did you mean "$csv"?`}},
		{"a source without the dollar sign", []Document{refPage(`{"kind":"Table","spec":{"dataset":"csv"}}`)},
			[]string{`DataSet "csv" is not defined, so the component shows no data; did you mean "$csv"?`}},
		{"a source another component binds is there for all", []Document{refPage(`{"kind":"Table","spec":{"dataset":"csv"}},{"kind":"Table","spec":{"dataset":"$csv"}}`)}, nil},
		{"the dollar sign also finds a DataSet", []Document{refPage(`{"kind":"Table","spec":{"dataset":"$sales"}}`)}, nil},
		{"one of a list", []Document{refPage(`{"kind":"Text","spec":{"dataset":["sales","nope"]}}`)}, []string{`spec.children.0.spec.dataset.1: DataSet "nope"`}},
		{"parameter and inherited value", []Document{refPage(`{"kind":"Table","spec":{"dataset":"${DS}"}},{"kind":"Table","spec":{"dataset":"sales_${REGION}"}},{"kind":"Table","spec":{"dataset":"inherited-closest"}}`)}, nil},
		{"other constraint variant", []Document{onlyPreview, refPage(`{"kind":"Table","spec":{"dataset":"draft"}}`)}, nil},
		{"inline definitions", []Document{refPage(`{"kind":"Table","spec":{"dataset":{"query":"SELECT 1"}}},{"kind":"Table","spec":{"dataset":["sales",{"query":"SELECT 1"}]}},{"kind":"Table","spec":{"dataset":"_inline_dataset_0123"}}`)}, nil},
		{"a generated DataSet has the place of its page", []Document{
			{Kind: "DataSet", Name: "_inline_dataset_0123", File: "/p/page.yaml", Position: 1, Raw: json.RawMessage(`{"kind":"DataSet"}`)},
			refPage(`{"kind":"Table","spec":{"dataset":"nope"}}`),
		}, []string{`DataSet "nope"`}},
		{"sum and totals datasets", []Document{refPage(`{"kind":"ChartStructure","spec":{"dataset":"sales","sumDataset":"sumz"}},{"kind":"ChartTime","spec":{"dataset":"sales","totals":{"dataset":"totz"}}}`)},
			[]string{`spec.children.0.spec.sumDataset: DataSet "sumz" is not defined, so the total row has no values`, `spec.children.1.spec.totals.dataset: DataSet "totz" is not defined, so the totals have no values`}},
		{"card, grid and tree", []Document{refPage(`{"kind":"LayoutCard","spec":{"children":[{"kind":"Grid","spec":{"children":[{"kind":"Tree","spec":{"nodes":[{"id":"a","kind":"Label","spec":{"dataset":"nope"}}]}}]}}]}}`)},
			[]string{`spec.children.0.spec.children.0.spec.children.0.spec.nodes.0.spec.dataset: DataSet "nope"`}},
		{"small multiple", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"ChartTime","spec":{"dataset":"replaced","totals":{"dataset":"totz"}}},"panels":{"items":[{"label":"a","dataset":"panelz"}]}}}`)},
			[]string{`spec.children.0.spec.panels.items.0.dataset: DataSet "panelz" is not defined, so the panel shows no data`, `spec.children.0.spec.base.spec.totals.dataset: DataSet "totz"`}},
		{"text labels", []Document{refPage(`{"kind":"Text","spec":{"dataset":"nope","value":"${data.nope[0].x}"}}`)}, []string{`DataSet "nope"`}},
		{"plugin component", []Document{plugin, refPage(`{"kind":"AcmeChart","spec":{"dataset":"$feed"}},{"kind":"AcmeChart","spec":{"dataset":"nope"}}`)},
			[]string{`spec.children.1.spec.dataset: DataSet "nope"`}},
		{"plugin component by ref", []Document{refDoc("AcmeChart", "chart", `{"dataset":"nope"}`), refPage(`{"kind":"AcmeChart","ref":"chart"}`)},
			[]string{`spec.dataset: DataSet "nope"`}},
		{"plugin source is no component", []Document{plugin}, nil},
		{"a field of another type in a plugin spec", []Document{refPage(`{"kind":"AcmeChart","spec":{"dataset":7,"totals":true,"panels":[1]}}`)}, nil},
		{"a route has its own rule", []Document{refDoc("LiveReportArtefact", "live", `{"routes":{"/":{"queryParams":[{"name":"r","options":{"dataset":"nope"}}]}}}`)}, nil},
		{"standalone component", []Document{refDoc("Table", "t", `{"dataset":"nope"}`)}, []string{`spec.dataset: DataSet "nope"`}},
		{"every ref replaces the dataset", []Document{refDoc("Table", "t", `{"dataset":"nope"}`), refPage(`{"kind":"Table","ref":"t","spec":{"dataset":"sales"}}`)}, nil},
		{"one ref keeps the dataset", []Document{refDoc("Table", "t", `{"dataset":"nope"}`), refPage(`{"kind":"Table","ref":"t","spec":{"dataset":"sales"}},{"kind":"Table","ref":"t"}`)},
			[]string{`spec.dataset: DataSet "nope"`}},
		{"a small multiple replaces the dataset of its base", []Document{refDoc("ChartTime", "c", `{"dataset":"nope"}`), refPage(`{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"ChartTime","ref":"c"}}}`)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := datasetReferenceUndefined(nil).Check(context.Background(), append([]Document{sales, src}, tt.docs...))
			if len(findings) != len(tt.want) {
				t.Fatalf("findings = %+v, want %d", findings, len(tt.want))
			}
			for i, f := range findings {
				if got := f.Path + ": " + f.Message; !strings.Contains(got, tt.want[i]) {
					t.Errorf("finding %d = %q, want %q", i, got, tt.want[i])
				}
				if f.Severity != "error" || f.RuleID != "dataset-reference-undefined" {
					t.Errorf("finding = %+v", f)
				}
			}
		})
	}
}

// The consumer of a package gives its components their data.
func TestDatasetReferenceUndefined_Packages(t *testing.T) {
	table := refDoc("Table", "@acme/kpi", `{"dataset":"sales"}`)
	table.File = "/p/.bino/registry/acme/kpi/kpi.yml"
	check := func(docs ...Document) []Finding {
		return datasetReferenceUndefined(nil).Check(context.Background(), docs)
	}
	if f := check(table); len(f) != 0 {
		t.Errorf("an installed package that nothing uses = %+v", f)
	}
	if f := check(table, refDoc("DataSet", "mine", `{}`), refPage(`{"kind":"Table","ref":"@acme/kpi","spec":{"dataset":"mine"}}`)); len(f) != 0 {
		t.Errorf("a bound component = %+v", f)
	}
	f := check(table, refPage(`{"kind":"Table","ref":"@acme/kpi"}`))
	if len(f) != 1 || f[0].File != "/p/page.yaml" || f[0].Path != "spec.children.0.ref" ||
		!strings.Contains(f[0].Message, `Table "@acme/kpi" reads DataSet "sales"`) {
		t.Errorf("a component without data = %+v", f)
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bino.toml"), []byte("report-id = \"5f0c7c1e-0000-4000-8000-000000000001\"\n[package]\nname = \"@acme/kpi\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	table.File = filepath.Join(dir, "components", "kpi.yaml")
	mock := refPage(`{"kind":"Table","spec":{"dataset":"nope"}}`)
	mock.File = filepath.Join(dir, "mocks", "page.yaml")
	var got []Finding
	for _, f := range NewProjectRunner(dir).Run(context.Background(), []Document{table, mock}) {
		if f.RuleID == "dataset-reference-undefined" {
			got = append(got, f)
		}
	}
	if len(got) != 1 || got[0].File != mock.File {
		t.Errorf("the source of a package = %+v, want the mock page only", got)
	}
}

func TestDatasetReferenceUndefined_Line(t *testing.T) {
	file := filepath.Join(t.TempDir(), "page.yaml")
	text := "kind: DataSet\nmetadata: {name: sales}\nspec: {query: SELECT 1}\n---\nkind: LayoutPage\nmetadata: {name: page}\nspec:\n  children:\n    - kind: Table\n      spec:\n        dataset: slaes\n"
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	page := refPage(`{"kind":"Table","spec":{"dataset":"slaes"}}`)
	page.File, page.Position = file, 2
	f := datasetReferenceUndefined(nil).Check(context.Background(), []Document{page})
	if len(f) != 1 || f[0].Line != 11 || f[0].Column != 18 {
		t.Fatalf("findings = %+v, want line 11, column 18", f)
	}
}
