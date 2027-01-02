package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/mcp"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
)

// germanSales is a small file with German numbers. Its column Version says which
// scenario a row is.
const germanSales = "Region;Monat;Version;Umsatz\nNord;2026-01;Ist;1.000,50\nNord;2026-01;Ist;20\nNord;2026-01;Plan;1.100\n" +
	"Süd;2026-01;Plan;50,25\nWest;2026-01;Hochrechnung;70\n"

const germanSalesSource = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: { name: sales_csv }
spec: { type: csv, path: ./sales.csv, locale: de }
`

const germanSalesReport = `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: { name: page }
spec: { children: [{ kind: Table, spec: { dataset: sales } }] }
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: { name: report }
spec: { filename: report.pdf, title: Sales }
`

// newGermanSales writes a project with the report of a DataSet sales that is
// still missing, and the files.
func newGermanSales(t *testing.T, files map[string]string) (dir string) {
	t.Helper()
	all := map[string]string{"sales.csv": germanSales, "report.yaml": germanSalesReport}
	maps.Copy(all, files)
	return writeLintProject(t, "report-id = \"t\"\n", all)
}

// wantCreated lints the project in dir and runs the DataSet name that a creator
// wrote. want has the lines "category categoryIndex ac1 pl1", and warnings the
// parts of the expected warnings.
func wantCreated(t *testing.T, dir, name string, want []string, warnings ...string) {
	t.Helper()
	if out, err := runLintCommand(t, dir, "--fail-on-warnings"); err != nil {
		t.Errorf("lint: %v\n%s", err, out)
	}
	docs, err := config.LoadDir(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	results, notes, err := dataset.Execute(t.Context(), dir, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, note := range notes {
		if !slices.ContainsFunc(warnings, func(part string) bool { return strings.Contains(note.Message, part) }) {
			t.Errorf("warning %v", note)
		}
	}
	if len(notes) != len(warnings) {
		t.Errorf("warnings %v, want %v", notes, warnings)
	}
	i := slices.IndexFunc(results, func(r dataset.Result) bool { return r.Name == name })
	if i < 0 {
		t.Fatalf("no DataSet %s", name)
	}
	var rows []map[string]any
	if err := json.Unmarshal(results[i].Data, &rows); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, row := range rows {
		got = append(got, fmt.Sprint(row["category"], " ", row["categoryIndex"], " ", row["ac1"], " ", row["pl1"]))
	}
	if !slices.Equal(got, want) {
		t.Errorf("rows\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

var germanSalesRows = []string{"Nord 1 1020.5 1100", "Süd 2 <nil> 50.25", "West 3 <nil> <nil>"}

func readCreated(t *testing.T, dir, file string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// JSON has the account 4000000 as a number. It must not become 4e+06 in the file.
func TestCreateManifest_Mapping(t *testing.T) {
	dir := newGermanSales(t, map[string]string{"source.yaml": germanSalesSource,
		"sales.csv": "Region;Konto;Umsatz\nNord;4000000;1.000,50\nNord;0400;7\n"})
	create := func(spec string) (mcp.WriteResult, error) {
		in := mcp.CreateManifestInput{Kind: "DataSet", Name: "sales"}
		if err := json.Unmarshal([]byte(spec), &in.Spec); err != nil {
			t.Fatal(err)
		}
		return newCLIAuthoring(dir, nil).CreateManifest(t.Context(), in)
	}
	if _, err := create(`{"source": "sales_csv", "mapping": {"ac1": "Umsatz", "pp1": "Umsatz"}, "derive": {"pp1": {"from": "ac1", "shift": "1 year", "grain": "month"}}}`); err == nil || !strings.Contains(err.Error(), "pp1 is in mapping and in derive") {
		t.Errorf("error = %v", err)
	}
	res, err := create(`{"source": "sales_csv", "mapping": {"category": "Region", "pl1": {"column": "Umsatz", "where": {"Konto": "0400"}}, "ac1": {"column": "Umsatz", "where": {"Konto": 4000000}}}}`)
	if err != nil {
		t.Fatal(err)
	}
	if text := readCreated(t, dir, res.File); !strings.Contains(text, `where: {Konto: "4000000"}`) || !strings.Contains(text, "# Left is a column of Bino") {
		t.Errorf("file\n%s", text)
	}
	wantCreated(t, dir, "sales", []string{"Nord 1 1000.5 7"})
}

func runScaffold(t *testing.T, dir, payload string) lspScaffoldResult {
	t.Helper()
	var buf bytes.Buffer
	if err := runLSPScaffold(t.Context(), dir, []byte(payload), &buf); err != nil {
		t.Fatal(err)
	}
	var res lspScaffoldResult
	if err := json.Unmarshal(buf.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	return res
}

const germanSalesMapping = `{"category": "Region", "date": "Monat", "ac1": {"column": "Umsatz", "where": {"Version": "Ist"}}, "pl1": {"column": "Umsatz", "where": {"Version": "Plan"}}}`

func TestScaffold_Mapping(t *testing.T) {
	payload := func(dataSet string) string {
		return `{"dataSource": {"name": "sales_csv", "type": "csv", "path": "sales.csv", "locale": "de"}, "dataSet": ` + dataSet + `}`
	}
	dir := newGermanSales(t, nil)
	res := runScaffold(t, dir, payload(`{"name": "sales", "mapping": `+germanSalesMapping+`}`))
	if !res.OK || len(res.Files) != 2 || res.Todo != "" {
		t.Fatalf("result %+v", res)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "1 row with Version = Hochrechnung is in no slot") {
		t.Errorf("warnings %q", res.Warnings)
	}
	if text := readCreated(t, dir, res.Files[1].Path); !strings.Contains(text, "ac1: {column: Umsatz, where: {Version: Ist}}") || strings.Contains(text, "SELECT") {
		t.Errorf("file\n%s", text)
	}
	wantCreated(t, dir, "sales", germanSalesRows, "Hochrechnung")

	// Nothing is written when the mapping cannot work.
	dir = newGermanSales(t, nil)
	for dataSet, want := range map[string]string{
		`{"name": "sales", "mapping": {"ac1": "Umsätze"}}`:                   `no column "Umsätze". It has Region`,
		`{"name": "sales", "mapping": {"ac1": "Region"}}`:                    `"Nord"`,
		`{"name": "sales", "mapping": {"actual": "Umsatz"}}`:                 "actual",
		`{"name": "sales", "mapping": {"ac1": "Umsatz"}, "sql": "SELECT 1"}`: "mapping or sql",
		`{"name": "sales", "where": {"Version": "Ist"}}`:                     "'mapping'",
		`{"name": "no name", "mapping": {"ac1": "Umsatz"}}`:                  "name",
	} {
		if res := runScaffold(t, dir, payload(dataSet)); res.OK || !strings.Contains(res.Error, want) || len(res.Files) > 0 {
			t.Errorf("%s: %+v", dataSet, res)
		}
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "data*")); len(files) > 0 {
		t.Errorf("files %v", files)
	}

	// A source that cannot be read now does not stop the author.
	res = runScaffold(t, dir, strings.Replace(payload(`{"name": "sales", "mapping": {"ac1": "Umsatz"}}`), `"sales.csv"`, `"later.csv"`, 1))
	if !res.OK || len(res.Files) != 2 || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "not checked with the data") {
		t.Errorf("result %+v", res)
	}
}

// Which column and which value is the plan is a question to the author, so the
// DataSet stays open and the answer has what the author picks from.
func TestScaffold_WithoutMapping(t *testing.T) {
	dir := newGermanSales(t, nil)
	res := runScaffold(t, dir, `{"dataSource": {"name": "sales_csv", "type": "csv", "path": "sales.csv", "locale": "de"}, "dataSet": {"name": "sales"}}`)
	if !res.OK || len(res.Files) != 1 {
		t.Fatalf("result %+v", res)
	}
	for _, want := range []string{"sales is not written", "Region (Nord, Süd, West)", "Version (Hochrechnung, Ist, Plan)", "Umsatz", "Ask the author", "create_manifest"} {
		if !strings.Contains(res.Todo, want) {
			t.Errorf("the answer does not say %q: %s", want, res.Todo)
		}
	}
}

func TestScaffoldSource_Mapping(t *testing.T) {
	cs, dir := newAuthoringClient(t)
	for name, text := range map[string]string{"bino.toml": "report-id = \"t\"\n", "sales.csv": germanSales, "report.yaml": germanSalesReport} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out mcp.ScaffoldResult
	scaffold := func(source string, dataSet map[string]any) {
		t.Helper()
		out = mcp.ScaffoldResult{}
		res := callTool(t, cs, "scaffold_source", map[string]any{
			"dataSource": map[string]any{"name": source, "type": "csv", "path": "sales.csv", "locale": "de"}, "dataSet": dataSet})
		if err := json.Unmarshal([]byte(res.Content[0].(*mcpsdk.TextContent).Text), &out); err != nil {
			t.Fatal(err)
		}
	}
	var mapping map[string]any
	if err := json.Unmarshal([]byte(germanSalesMapping), &mapping); err != nil {
		t.Fatal(err)
	}
	scaffold("sales_csv", map[string]any{"name": "sales", "mapping": mapping})
	if !out.OK || len(out.Files) != 2 || len(out.Warnings) != 1 || out.Todo != "" {
		t.Fatalf("result %+v", out)
	}
	wantCreated(t, dir, "sales", germanSalesRows, "Hochrechnung")
	scaffold("other_csv", map[string]any{"name": "other"})
	if !out.OK || len(out.Files) != 1 || !strings.Contains(out.Todo, "Version (Hochrechnung, Ist, Plan)") {
		t.Errorf("result %+v", out)
	}
}

// The form of the editor shows this text, so it is the text that scaffold writes.
func TestWizardHelpers_Mapping(t *testing.T) {
	dir := newGermanSales(t, nil)
	run := func(payload string, args ...string) (out map[string]any) {
		t.Helper()
		cmd := newLSPCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetIn(strings.NewReader(payload))
		cmd.SetArgs(args)
		if err := cmd.ExecuteContext(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if out := run("", "dataset-schema"); out["mapping"] != true {
		t.Errorf("dataset-schema %v", out)
	}
	yamlText, _ := run(`{"source": "sales_csv", "where": {"Region": ["Nord", "Süd"]}, "mapping": `+germanSalesMapping+`}`, "typed-select")["yaml"].(string)
	res := runScaffold(t, dir, `{"dataSource": {"name": "sales_csv", "type": "csv", "path": "sales.csv", "locale": "de"}, "dataSet": {"name": "sales", "where": {"Region": ["Nord", "Süd"]}, "mapping": `+germanSalesMapping+`}}`)
	if !res.OK {
		t.Fatalf("result %+v", res)
	}
	written := strings.ReplaceAll(readCreated(t, dir, res.Files[1].Path), "\n    ", "\n")
	if yamlText == "" || !strings.HasSuffix(written, "spec:\n"+yamlText) && !strings.HasSuffix(written, yamlText) {
		t.Errorf("text\n%s\nfile\n%s", yamlText, written)
	}
	wantCreated(t, dir, "sales", germanSalesRows[:2])

	preview := func(mapping string) map[string]any {
		t.Helper()
		return run(`{"spec": {"type": "csv", "path": "sales.csv", "locale": "de"}, "sourceName": "draft", "mapping": `+mapping+`}`, "preview-dataset", dir)
	}
	out := preview(germanSalesMapping)
	rows, _ := out["rows"].([]any)
	if len(rows) != 3 || rows[0].(map[string]any)["ac1"] != 1020.5 {
		t.Errorf("preview %v", out)
	}
	if text := fmt.Sprint(out["warnings"]); !strings.Contains(text, "Hochrechnung") {
		t.Errorf("warnings %s", text)
	}
	if text := fmt.Sprint(preview(`{"ac1": "Umsätze"}`)["error"]); !strings.Contains(text, `no column "Umsätze"`) {
		t.Errorf("error %s", text)
	}
}
