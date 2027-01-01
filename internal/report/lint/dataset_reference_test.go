package lint

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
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
		{"a panel takes no source", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"Table"},"panels":{"items":[{"label":"a","dataset":"csv"}]}}}`)},
			[]string{`DataSet "csv" is not defined, so the panel shows no data$`}},
		{"the nearest DataSet instead of the source", []Document{refDoc("DataSet", "csw1", `{}`), refPage(`{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"Table"},"panels":{"items":[{"label":"a","dataset":"csv"}]}}}`)},
			[]string{`; did you mean "csw1"?$`}},
		{"panels.by takes no source", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"csv","base":{"kind":"Table"},"panels":{"by":"category"}}}`)},
			[]string{`spec.children.0.spec.dataset: DataSet "csv" is not defined, so the component shows no data$`}},
		{"panels.by of the document takes no source", []Document{
			refDoc("SmallMultiple", "sm", `{"dataset":"sales","base":{"kind":"Table"},"panels":{"by":"category"}}`), refPage(`{"kind":"SmallMultiple","ref":"sm","spec":{"dataset":"csv"}}`),
		}, []string{`spec.children.0.spec.dataset: DataSet "csv" is not defined, so the component shows no data$`}},
		{"panels.items takes a source", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"csv","base":{"kind":"Table"},"panels":{"items":[{"label":"a"}]}}}`)},
			[]string{`; did you mean "$csv"?$`}},
		{"a total takes a source", []Document{refPage(`{"kind":"ChartStructure","spec":{"dataset":"sales","sumDataset":"csv"}},{"kind":"ChartTime","spec":{"dataset":"sales","totals":{"dataset":"csv"}}}`)},
			[]string{`; did you mean "$csv"?$`, `; did you mean "$csv"?$`}},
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
		{"every panel has its own dataset", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"nope","base":{"kind":"Table"},"panels":{"items":[{"dataset":"sales"},{"dataset":"$csv"}]}}}`)}, nil},
		{"one panel reads the shared dataset", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"nope","base":{"kind":"Table"},"panels":{"items":[{"dataset":"sales"},{"label":"b"}]}}}`)},
			[]string{`spec.children.0.spec.dataset: DataSet "nope"`}},
		{"panels.by reads the shared dataset", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"nope","base":{"kind":"Table"},"panels":{"by":"category","items":[{"dataset":"sales"}]}}}`)},
			[]string{`spec.children.0.spec.dataset: DataSet "nope"`}},
		{"the panels are in the document", []Document{
			refDoc("SmallMultiple", "sm", `{"dataset":"sales","base":{"kind":"Table"},"panels":{"items":[{"dataset":"sales"}]}}`), refPage(`{"kind":"SmallMultiple","ref":"sm","spec":{"dataset":"nope"}}`),
		}, nil},
		{"the ref gives the panels their datasets", []Document{
			refDoc("SmallMultiple", "sm", `{"dataset":"nope","base":{"kind":"Table"},"panels":{"items":[{"label":"a"}]}}`), refPage(`{"kind":"SmallMultiple","ref":"sm","spec":{"panels":{"items":[{"dataset":"sales"}]}}}`),
		}, nil},
		{"the ref replaces panels that had datasets", []Document{
			refDoc("SmallMultiple", "sm", `{"dataset":"nope","base":{"kind":"Table"},"panels":{"items":[{"dataset":"sales"}]}}`), refPage(`{"kind":"SmallMultiple","ref":"sm","spec":{"panels":{"items":[{"label":"a"}]}}}`),
		}, []string{`spec.dataset: DataSet "nope"`}},
		{"every panel has its own totals", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"ChartTime","spec":{"sumDataset":"nope","totals":{"dataset":"nope"}}},"panels":{"items":[{"spec":{"sumDataset":"sales","totals":{"dataset":"sales"}}}]}}}`)}, nil},
		{"a panel without its own totals", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"ChartTime","spec":{"totals":{"dataset":"nope"}}},"panels":{"items":[{"spec":{"totals":{"label":"x"}}}]}}}`)},
			[]string{`spec.children.0.spec.base.spec.totals.dataset: DataSet "nope"`}},
		{"wrong totals of a panel", []Document{refPage(`{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"ChartTime"},"panels":{"items":[{"spec":{"dataset":"unused","sumDataset":"slaes"}},{"spec":{"totals":{"dataset":"nope"}}}]}}}`)},
			[]string{`spec.children.0.spec.panels.items.0.spec.sumDataset: DataSet "slaes" is not defined, so the total row has no values; did you mean "sales"?`, `spec.children.0.spec.panels.items.1.spec.totals.dataset: DataSet "nope" is not defined, so the totals have no values`}},
		{"a ref keeps the dataset of the totals", []Document{refDoc("ChartTime", "c", `{"dataset":"sales","totals":{"dataset":"nope"}}`), refPage(`{"kind":"ChartTime","ref":"c","spec":{"totals":{"label":"x"}}}`)},
			[]string{`spec.totals.dataset: DataSet "nope"`}},
		{"a plugin component is no suggestion", []Document{refDoc("AcmeChart", "nopes", `{"dataset":"nope"}`), refPage(`{"kind":"AcmeChart","ref":"nopes"}`)},
			[]string{`DataSet "nope" is not defined, so the component shows no data$`}},
		{"a small multiple replaces the dataset of its base", []Document{refDoc("ChartTime", "c", `{"dataset":"nope"}`), refPage(`{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"ChartTime","ref":"c"}}}`)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := datasetReferenceUndefined(nil).Check(context.Background(), append([]Document{sales, src}, tt.docs...))
			if len(findings) != len(tt.want) {
				t.Fatalf("findings = %+v, want %d", findings, len(tt.want))
			}
			for i, f := range findings {
				if got := f.Path + ": " + f.Message + "$"; !strings.Contains(got, tt.want[i]) {
					t.Errorf("finding %d = %q, want %q", i, got, tt.want[i])
				}
				if f.Severity != "error" || f.RuleID != "dataset-reference-undefined" {
					t.Errorf("finding = %+v", f)
				}
			}
		})
	}
}

// A :ref in the Markdown of a DocumentArtefact draws the component as it is,
// also when every page replaces its dataset.
func TestDatasetReferenceUndefined_MarkdownRef(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"doc.md": "Hi\n\n:ref[Table:t]\n", "other.md": ":ref[Table:u]\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	docs := func(sources string) []Document {
		artefact := refDoc("DocumentArtefact", "doc", `{"sources":`+sources+`}`)
		artefact.File = filepath.Join(dir, "doc.yaml")
		return []Document{
			refDoc("DataSet", "sales", `{"query":"SELECT 1"}`), refDoc("Table", "t", `{"dataset":"nope"}`),
			refPage(`{"kind":"Table","ref":"t","spec":{"dataset":"sales"}}`), artefact,
		}
	}
	for sources, want := range map[string]int{
		`["doc.md"]`:              1,
		`["missing.md","doc.md"]`: 1,
		`["o*.md"]`:               0,
		`[7]`:                     0,
	} {
		f := datasetReferenceUndefined(nil).Check(context.Background(), docs(sources))
		if len(f) != want || want == 1 && (f[0].File != "/p/t.yaml" || f[0].Path != "spec.dataset") {
			t.Errorf("sources %s: findings = %+v, want %d", sources, f, want)
		}
	}
}

// The build of a DocumentArtefact loads a source that a component names without
// "$". The render of a page does not.
func TestDatasetReferenceUndefined_MarkdownSource(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doc.md"), []byte(":ref[ChartStructure:c]\n\n:ref[AcmeChart:a]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	artefact := refDoc("DocumentArtefact", "doc", `{"sources":["doc.md"]}`)
	artefact.File = filepath.Join(dir, "doc.yaml")
	base := []Document{refDoc("DataSet", "sales", `{}`), refDoc("DataSource", "csv", `{}`), refDoc("DataSource", "sums", `{}`)}
	chart := refDoc("ChartStructure", "c", `{"dataset":"csv","sumDataset":"sums"}`)
	child := func(overrides string) Document {
		return refPage(`{"kind":"ChartStructure","ref":"c","spec":` + overrides + `}`)
	}
	for _, tt := range []struct {
		name string
		docs []Document
		want []string // path of each finding
	}{
		{"only in Markdown", []Document{chart, artefact}, nil},
		{"a page replaces the names", []Document{chart, artefact, child(`{"dataset":"sales","sumDataset":"sales"}`)}, nil},
		{"a page keeps one", []Document{chart, artefact, child(`{"dataset":"sales"}`)}, []string{"spec.sumDataset"}},
		{"a page keeps both", []Document{chart, artefact, child(`{}`)}, []string{"spec.dataset", "spec.sumDataset"}},
		{"nothing draws it", []Document{chart}, []string{"spec.dataset", "spec.sumDataset"}},
		{"a typo", []Document{refDoc("ChartStructure", "c", `{"dataset":"cvs"}`), artefact}, []string{"spec.dataset"}},
		{"the sources of a plugin component are not loaded", []Document{refDoc("AcmeChart", "a", `{"dataset":"csv"}`), artefact}, []string{"spec.dataset"}},
	} {
		docs := append(slices.Clone(base), tt.docs...)
		var got []string
		for _, f := range datasetReferenceUndefined(nil).Check(context.Background(), docs) {
			got = append(got, f.Path)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: findings at %q, want %q", tt.name, got, tt.want)
		}
	}
	// A render that has no rows for the name still says where it is.
	if f := NewDefaultRunner().UndefinedDatasets(append([]Document{chart, artefact}, base...), []Document{chart, artefact}, []string{"csv"}); len(f) != 1 || f[0].Path != "spec.dataset" {
		t.Errorf("after a render = %+v", f)
	}
}

// TestRunner_UndefinedDatasets has the names that a render binds.
func TestRunner_UndefinedDatasets(t *testing.T) {
	sales := refDoc("DataSet", "sales", `{"query":"SELECT 1"}`)
	csv := refDoc("DataSource", "csv", `{"type":"csv"}`)
	table := refDoc("Table", "t", `{"dataset":"nope"}`)
	kpi := refDoc("Table", "@acme/kpi", `{"dataset":"rows"}`)
	kpi.File = "/p/.bino/registry/acme/kpi/kpi.yml"
	synthetic := refPage(`{"kind":"Table","ref":"t"}`)
	synthetic.File = ""
	docs := []Document{sales, csv, table, kpi}
	withParam := refDoc("Table", "p", `{"dataset":"${DS}"}`)
	withParam.Params = []config.LayoutPageParamSpec{{Name: "DS"}}
	withDefault := refPage(`{"kind":"Table","spec":{"dataset":"${DS}"}}`)
	withDefault.Params = []config.LayoutPageParamSpec{{Name: "DS", Default: &sales.Name}}

	tests := []struct {
		name  string
		drawn []Document
		names []string
		want  []string // "file path: message"
	}{
		{"defined", []Document{refPage(`{"kind":"Table","spec":{"dataset":["sales","$csv"]}}`)}, []string{"sales", "$csv", "inherited-closest", "_inline_dataset_1"}, nil},
		{"on the page", []Document{refPage(`{"kind":"Table","spec":{"dataset":"typo"}},{"kind":"Table","spec":{"dataset":"other"}}`)}, []string{"typo"},
			[]string{`/p/page.yaml spec.children.0.spec.dataset: DataSet "typo" is not defined, so the component shows no data`}},
		{"a component alone", []Document{table}, []string{"nope"}, []string{`/p/t.yaml spec.dataset: DataSet "nope" is not defined`}},
		{"a screenshot of a component", []Document{synthetic, table}, []string{"nope"}, []string{`/p/t.yaml spec.dataset: DataSet "nope" is not defined`}},
		{"the page replaces it", []Document{refPage(`{"kind":"Table","ref":"t","spec":{"dataset":"nope"}}`), table}, []string{"nope"}, []string{`/p/page.yaml spec.children.0.spec.dataset: DataSet "nope"`}},
		{"from a package", []Document{refPage(`{"kind":"Table","ref":"@acme/kpi"}`), kpi}, []string{"rows"}, []string{`/p/page.yaml spec.children.0.ref: Table "@acme/kpi" reads DataSet "rows", which is not defined; set spec.dataset here`}},
		{"from a package without a ref", []Document{kpi}, []string{"rows"}, []string{`/p/.bino/registry/acme/kpi/kpi.yml spec.dataset: DataSet "rows" is not defined`}},
		{"a source that only another page binds", []Document{refPage(`{"kind":"Table","spec":{"dataset":"csv"}}`)}, []string{"csv"}, []string{`did you mean "$csv"?`}},
		{"a parameter without a value", []Document{refPage(`{"kind":"Table","ref":"p"}`), withParam}, []string{""},
			[]string{`/p/p.yaml spec.dataset: DataSet "${DS}" has no value for the parameter "DS", so the component shows no data`}},
		{"a total per panel next to it", []Document{refPage(`{"kind":"Table","ref":"p"},{"kind":"SmallMultiple","spec":{"dataset":"sales","base":{"kind":"ChartStructure","spec":{"sumDataset":"sum_${panel.label}"}},"panels":{"by":"category"}}}`), withParam}, []string{""},
			[]string{`/p/p.yaml spec.dataset: DataSet "${DS}" has no value for the parameter "DS", so the component shows no data`}},
		{"a parameter with a value from each ref", []Document{refPage(`{"kind":"Table","ref":"p","params":{"DS":""}}`), withParam}, []string{""}, nil},
		{"a page parameter in a screenshot", []Document{withDefault}, []string{"${DS}"},
			[]string{`/p/page.yaml spec.children.0.spec.dataset: DataSet "${DS}" has no value for the parameter "DS", so the component shows no data; a ScreenshotArtefact sets no page parameter, also not to its default`}},
		{"a name that no component writes", []Document{synthetic, refPage(`{"kind":"Table","spec":{}}`)}, []string{"typo"}, []string{`/p/page.yaml : DataSet "typo" is not defined, so the component shows no data`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := NewDefaultRunner().UndefinedDatasets(docs, tt.drawn, tt.names)
			if len(findings) != len(tt.want) {
				t.Fatalf("findings = %+v, want %d", findings, len(tt.want))
			}
			for i, f := range findings {
				if got := f.File + " " + f.Path + ": " + f.Message; !strings.Contains(got, tt.want[i]) || f.Severity != "error" {
					t.Errorf("finding %d = %q %q, want %q", i, got, f.Severity, tt.want[i])
				}
			}
		})
	}

	r := NewDefaultRunner()
	r.disabled = map[string]struct{}{RuleDatasetReference: {}}
	if f := r.UndefinedDatasets(docs, []Document{table}, []string{"nope"}); len(f) != 0 {
		t.Errorf("with the rule off: %+v", f)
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
