package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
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

// wantCreated lints the project in dir and runs the DataSet sales that a creator
// wrote. want has the lines "category categoryIndex ac1 pl1", and warnings the
// parts of the expected warnings.
func wantCreated(t *testing.T, dir string, want []string, warnings ...string) {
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
	i := slices.IndexFunc(results, func(r dataset.Result) bool { return r.Name == "sales" })
	if i < 0 {
		t.Fatal("no DataSet sales")
	}
	var rows []map[string]any
	if err := json.Unmarshal(results[i].Data, &rows); err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(rows))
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
	wantCreated(t, dir, []string{"Nord 1 1000.5 7"})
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
	wantCreated(t, dir, germanSalesRows, "Hochrechnung")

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
	wantCreated(t, dir, germanSalesRows, "Hochrechnung")
	scaffold("other_csv", map[string]any{"name": "other"})
	if !out.OK || len(out.Files) != 1 || !strings.Contains(out.Todo, "Version (Hochrechnung, Ist, Plan)") {
		t.Fatalf("result %+v", out)
	}
	// Next to a DataSource that is there, the path of the file is right too.
	if file := out.Files[0].Path; file != filepath.Join("datasources", "other_csv.yaml") {
		t.Errorf("file %s", file)
	} else if text := readCreated(t, dir, file); !strings.Contains(text, "path: ../sales.csv") {
		t.Errorf("DataSource\n%s", text)
	}
}

// A client can start the server in any folder. The files go into the project that
// it serves, also next to those that are there.
func TestCreators_OtherWorkingDirectory(t *testing.T) {
	for name, cwd := range map[string]func(dir string) string{
		"project": func(dir string) string { return dir },
		"parent":  filepath.Dir,
		"root":    func(dir string) string { return filepath.VolumeName(dir) + string(filepath.Separator) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := newGermanSales(t, nil)
			t.Chdir(cwd(dir))
			for _, source := range []string{"a", "b", "c"} {
				res := runScaffold(t, dir, `{"dataSource": {"name": "`+source+`", "type": "csv", "path": "sales.csv", "locale": "de"}, "dataSet": {"name": "set_`+source+`", "mapping": {"ac1": "Umsatz"}}}`)
				if want := []string{filepath.Join("datasources", source+".yaml"), filepath.Join("datasets", "set_"+source+".yaml")}; !res.OK || res.Files[0].Path != want[0] || res.Files[1].Path != want[1] {
					t.Fatalf("result %+v, want %v", res, want)
				}
				if text := readCreated(t, dir, res.Files[0].Path); !strings.Contains(text, "path: ../sales.csv") {
					t.Errorf("DataSource\n%s", text)
				}
			}
			author := newCLIAuthoring(dir, nil)
			res, err := author.CreateManifest(t.Context(), mcp.CreateManifestInput{Kind: "DataSet", Name: "sales", Spec: map[string]any{"source": "a", "mapping": map[string]any{"ac1": "Umsatz"}}})
			if want := filepath.Join("datasets", "sales.yaml"); err != nil || res.File != want {
				t.Errorf("file %s, error %v, want %s", res.File, err, want)
			}
			readCreated(t, dir, filepath.Join("datasets", "sales.yaml"))
			docs := []config.Document{{File: filepath.Join(dir, "notes", "n.yaml"), Kind: "Annotation", Name: "n"}}
			if file, want := author.annotationFile(docs, "m"), filepath.Join("notes", "m.yaml"); file != want {
				t.Errorf("annotation in %s, want %s", file, want)
			}
		})
	}
}

// The fields next to a mapping are written too, and one that is none of a DataSet
// is not dropped in silence.
func TestScaffold_OtherFields(t *testing.T) {
	scaffold := func(dataSet string) (lspScaffoldResult, string) {
		t.Helper()
		dir := newGermanSales(t, nil)
		payload := `{"dataSource": {"name": "sales_csv", "type": "csv", "path": "sales.csv", "locale": "de"}, "dataSet": {"name": "sales", ` + dataSet + `}}`
		res := runScaffold(t, dir, payload)
		if len(res.Files) < 2 {
			return res, ""
		}
		return res, readCreated(t, dir, res.Files[1].Path)
	}
	mapping := `"mapping": ` + germanSalesMapping
	res, text := scaffold(mapping + `, "derive": {"pp1": {"from": "ac1", "shift": "1 year", "grain": "month"}, "ac2": {"from": "ac1", "cumulate": "year", "grain": "month"}}, "period": "latest month", "constants": {"unit": "EUR"}`)
	for _, want := range []string{"shift: 1 year", "cumulate: year", "period: latest month", "unit: EUR"} {
		if !res.OK || !strings.Contains(text, want) {
			t.Errorf("%+v, file without %q:\n%s", res, want, text)
		}
	}
	if res, text = scaffold(mapping + `, "periods": {"now": "2026-01"}, "assert": {"pp1": {"from": "ac1", "shift": "1 year", "grain": "month"}}`); res.OK || !strings.Contains(res.Error, "assert") {
		t.Errorf("assert of a slot that is not in the mapping: %+v\n%s", res, text)
	}
	if res, text = scaffold(`"sql": "SELECT 1 AS ac1, DATE '2026-01-01' AS date", "period": 2026`); !res.OK || !strings.Contains(text, "period: 2026") {
		t.Errorf("%+v, file\n%s", res, text)
	}
	for dataSet, want := range map[string]string{
		mapping + `, "filter": "x"`: `"filter"`,
		mapping + `, "derive": {"pp1": {"from": "ac1", "shift": "1 year", "grain": "month", "by": "x"}}`: `"by"`,
		`"mapping": {"ac1": "Umsatz"}, "period": "latest month"`:                                         "date",
	} {
		if res, _ := scaffold(dataSet); res.OK || len(res.Files) > 0 || !strings.Contains(res.Error, want) {
			t.Errorf("%s: %+v, want an error with %s", dataSet, res, want)
		}
	}

	// A mapping without an entry says nothing.
	if res, _ = scaffold(`"mapping": {}`); !res.OK || len(res.Files) != 1 || !strings.Contains(res.Todo, "sales is not written") {
		t.Errorf("empty mapping: %+v", res)
	}
}

// A path of a file that comes later counts from the project root, as for a file
// that is there.
func TestScaffold_LaterFile(t *testing.T) {
	dir := newGermanSales(t, nil)
	for path, want := range map[string]string{
		"data/later.csv":    "../data/later.csv",
		"../data/other.csv": "../data/other.csv",
		// The value can be an absolute path.
		"${DATA_DIR}/sales.csv":         "${DATA_DIR}/sales.csv",
		"${DATA_DIR:/mnt/data}/all.csv": "${DATA_DIR:/mnt/data}/all.csv",
		"https://example.com/all.csv":   "https://example.com/all.csv",
	} {
		res := runScaffold(t, dir, `{"dataSource": {"name": "s`+fmt.Sprint(len(path))+`", "type": "csv", "path": "`+path+`"}}`)
		if text := readCreated(t, dir, res.Files[0].Path); !strings.Contains(text, "path: "+want) && !strings.Contains(text, `path: "`+want) {
			t.Errorf("%s\n%s", path, text)
		}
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
	wantCreated(t, dir, germanSalesRows[:2])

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
	if text := fmt.Sprint(preview(`{}`)["error"]); !strings.Contains(text, "mapping has no entry") {
		t.Errorf("error of an empty mapping %s", text)
	}
}

func runAddDataSet(t *testing.T, dir string, args ...string) (output string, err error) {
	t.Helper()
	t.Chdir(dir)
	cmd := newAddDataSetCommand()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err = cmd.ExecuteContext(t.Context())
	return out.String(), err
}

func TestAddDataSet_MapFlags(t *testing.T) {
	dir := newGermanSales(t, map[string]string{"source.yaml": germanSalesSource})
	add := func(args ...string) (string, error) {
		_ = os.Remove(filepath.Join(dir, "sales.yaml"))
		return runAddDataSet(t, dir, append([]string{"sales", "--output", "sales.yaml", "--no-prompt"}, args...)...)
	}
	for _, tc := range []struct {
		want string
		args []string
	}{
		{"--map needs --source", []string{"--map", "category: Region"}},
		{"--where needs --map", []string{"--source", "sales_csv", "--where", "Version: Ist"}},
		{"category=Region", []string{"--source", "sales_csv", "--map", "category=Region"}},
		{"ac1", []string{"--source", "sales_csv", "--map", "ac1: Umsatz", "--map", "ac1: Umsatz"}},
		{`no column "Umsätze". It has Region`, []string{"--source", "sales_csv", "--map", "ac1: Umsätze"}},
		{"only one of --sql", []string{"--source", "sales_csv", "--map", "ac1: Umsatz", "--sql", "SELECT 1"}},
	} {
		if _, err := add(tc.args...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: error = %v, want %q", tc.args, err, tc.want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "sales.yaml")); err == nil {
		t.Fatal("a file of a wrong mapping")
	}

	args := []string{"--source", "sales_csv", "--map", "category: Region", "--map", "date: Monat",
		"--map", "ac1: { column: Umsatz, where: { Version: Ist } }", "--map", "pl1: { column: Umsatz, where: { Version: Plan } }"}
	out, err := add(args...)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Hochrechnung is in no slot") {
		t.Errorf("output %s", out)
	}
	wantCreated(t, dir, germanSalesRows, "Hochrechnung")
	if out, err = add(append(args, "--where", "Version: [Ist, Plan]")...); err != nil || strings.Contains(out, "Hochrechnung") {
		t.Errorf("error %v, output %s", err, out)
	}
	wantCreated(t, dir, germanSalesRows[:2])

	// The source can come later.
	if out, err = add("--source", "later", "--map", "ac1: Umsatz"); err != nil || !strings.Contains(out, "not checked with the data") {
		t.Errorf("error %v, output %s", err, out)
	}
}

// The value in the file is the one of the flag, also when YAML reads another number.
func TestAddDataSet_MapFlagTexts(t *testing.T) {
	dir := newGermanSales(t, map[string]string{"source.yaml": strings.Replace(germanSalesSource, "locale: de", "locale: de, columns: { Region: VARCHAR, Konto: VARCHAR, Umsatz: DOUBLE }", 1),
		"sales.csv": "Region;Konto;Umsatz\nNord;0400;1.000,50\nNord;1.10;7\nNord;True;8\n"})
	if out, err := runAddDataSet(t, dir, "sales", "--output", "sales.yaml", "--no-prompt", "--source", "sales_csv", "--where", "Konto: [0400, 1.10]",
		"--map", "category: Region", "--map", "ac1: { column: Umsatz, where: { Konto: 0400 } }", "--map", "pl1: { column: Umsatz, where: { Konto: 1.10 }, negate: true }"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	wantCreated(t, dir, []string{"Nord 1 1000.5 -7"})
	if text := readCreated(t, dir, "sales.yaml"); !strings.Contains(text, `["0400", "1.10"]`) {
		t.Errorf("file\n%s", text)
	}
}

func TestAddDataSet_MapWizard(t *testing.T) {
	dir := newGermanSales(t, map[string]string{"source.yaml": germanSalesSource})
	data := DataSetManifestData{Name: "sales"}
	answers := [][2]string{ // part of the question, start of the answer
		{"category", "No category"}, {"date", "No date"}, {"fill", "ac1"}, {"numbers of ac1", "Region"}, {"rows count for ac1", "All"}, {"fill", "Done"},
		{"What next", "Answer again"},
		{"category", "Region"}, {"date", "Monat"}, {"cells of Monat", "2026-01-31"},
		{"fill", "ac1"}, {"numbers of ac1", "Umsatz"}, {"rows count for ac1", "Only"}, {"Which column", "Version"}, {"Version of ac1", "Ist"},
		{"fill", "pl1"}, {"numbers of pl1", "Umsatz"}, {"rows count for pl1", "Only"}, {"Which column", "Version"}, {"Version of pl1", "Plan"},
		{"fill", "Done"},
	}
	offered := answerMapping(t, answers)

	var out bytes.Buffer
	warnings, err := promptMapping(t.Context(), &out, dir, "sales_csv", &data)
	if err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), `"Nord"`) {
		t.Errorf("the output does not say why Region has no numbers: %s", out.String())
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "Hochrechnung") {
		t.Errorf("warnings %q", warnings)
	}
	if !slices.Contains(*offered, "Hochrechnung") {
		t.Errorf("the values of the source are not offered: %q", *offered)
	}
	if err := WriteSchemaDocument(buildDataSetDocument(data), dir, "sales.yaml", false, &out); err != nil {
		t.Fatal(err)
	}
	wantCreated(t, dir, germanSalesRows, "Hochrechnung")
}

// answerMapping answers the questions of the wizard. An answer is a part of the
// question and the start of the option. It returns the labels that were offered.
func answerMapping(t *testing.T, answers [][2]string) *[]string {
	t.Helper()
	answer := func(title string) string {
		t.Helper()
		if len(answers) == 0 || !strings.Contains(title, answers[0][0]) {
			t.Fatalf("question %q, want one with %q", title, answers)
		}
		text := answers[0][1]
		answers = answers[1:]
		return text
	}
	offered := &[]string{}
	old := mappingPrompts
	t.Cleanup(func() { mappingPrompts = old })
	mappingPrompts.choose = func(title string, options []SelectOption) (int, error) {
		want := answer(title)
		for _, option := range options {
			*offered = append(*offered, option.Label)
		}
		i := slices.IndexFunc(options, func(o SelectOption) bool { return strings.HasPrefix(o.Label, want) })
		if i < 0 {
			t.Fatalf("%q does not offer %q: %v", title, want, options)
		}
		return i, nil
	}
	mappingPrompts.text = func(title string) (string, error) { return answer(title), nil }
	return offered
}

// Dates that are no dates for DuckDB have a question for their form or their year.
func TestAddDataSet_MapWizardDates(t *testing.T) {
	for _, tt := range []struct {
		csv     string
		dates   [][2]string
		mapping any
	}{
		{"Tag;N\n202601;1\n202602;2\n", [][2]string{{"cells of Tag", "Another"}, {"Form", " %Y%m "}}, map[string]any{"column": "Tag", "format": "%Y%m"}},
		{"Tag;Jahr;N\nJanuar;2026;1\nFebruar;2026;2\n", [][2]string{{"cells of Tag", "Only months"}, {"year", "Jahr"}}, map[string]any{"column": "Tag", "year": "Jahr"}},
		{"Tag;N\n1;1\n2;2\n", [][2]string{{"cells of Tag", "Only months"}, {"year", "The same year"}, {"Year", "2026"}}, map[string]any{"column": "Tag", "year": "2026"}},
		{"Tag;N\n2026-01-01;1\n2026-02-01;2\n", nil, "Tag"},
		{"Tag;N\n2026-01;1\n2026-02;2\n", [][2]string{{"cells of Tag", "Another"}, {"Form", ""}}, "Tag"},
	} {
		dir := newGermanSales(t, map[string]string{
			"s.csv": tt.csv, "source.yaml": strings.ReplaceAll(strings.ReplaceAll(germanSalesSource, "sales_csv", "s"), "sales.csv", "s.csv"),
		})
		answers := append([][2]string{{"category", "No category"}, {"date", "Tag"}}, tt.dates...)
		answerMapping(t, append(answers, [][2]string{{"fill", "ac1"}, {"numbers of ac1", "N"}, {"rows count for ac1", "All"}, {"fill", "Done"}}...))
		data, out := DataSetManifestData{Name: "x"}, &bytes.Buffer{}
		if warnings, err := promptMapping(t.Context(), out, dir, "s", &data); err != nil || len(warnings) > 0 {
			t.Fatalf("%q: %v %q\n%s", tt.csv, err, warnings, out)
		}
		if !reflect.DeepEqual(data.Mapping["date"], tt.mapping) {
			t.Errorf("%q: date %v, want %v", tt.csv, data.Mapping["date"], tt.mapping)
		}
	}
}

// A mapping needs the columns of a DataSource. Without one the wizard says so and
// asks for another way.
func TestAddDataSet_MapWizardWithoutSource(t *testing.T) {
	answerMapping(t, [][2]string{{"define your data", "Mapping"}, {"define your data", "Pass-through"}, {"DataSource name", "later"}})
	data, out := DataSetManifestData{Name: "x"}, &bytes.Buffer{}
	if _, err := promptQueryType(t.Context(), nil, out, t.TempDir(), nil, &data); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "A mapping needs a DataSource that exists") || data.Source != "later" || data.Mapping != nil {
		t.Errorf("data %+v, output %s", data, out)
	}
}

// An agent or an author fills the open parts of the scaffold and keeps the rest.
func TestScaffoldKind_Mapping(t *testing.T) {
	cs, _ := newAuthoringClient(t)
	var out struct {
		YAML string `json:"yaml"`
	}
	res := callTool(t, cs, "scaffold_kind", map[string]any{"kind": "DataSet"})
	if err := json.Unmarshal([]byte(res.Content[0].(*mcpsdk.TextContent).Text), &out); err != nil {
		t.Fatal(err)
	}
	filled := strings.NewReplacer("name: name", "name: sales", "source: \n", "source: sales_csv\n", "category: \n", "category: Region\n", "date: \n", "date: Monat\n",
		"ac1: \n", "ac1: { column: Umsatz, where: { Version: Ist } }\n", "# pl1: { column: Sales, where", "pl1: { column: Umsatz, where").Replace(out.YAML)
	dir := newGermanSales(t, map[string]string{"source.yaml": germanSalesSource, "sales.yaml": filled})
	wantCreated(t, dir, germanSalesRows, "Hochrechnung")
}

// The DataSet of the standard template gives the numbers of the SQL next to it.
func TestStandardTemplate_Mapping(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "report")
	if out, err := runInitIn(t, "", "standard", "--yes", "--directory", dir); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runLintCommand(t, dir, "--fail-on-warnings"); err != nil {
		t.Errorf("lint: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "datasets", "by_hand.yaml"), []byte(`apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: { name: by_hand }
spec: { query: { $file: ../resources/sql/example.sql }, dependencies: [new_cities] }
`), 0o600); err != nil {
		t.Fatal(err)
	}
	docs, err := config.LoadDir(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	results, warnings, err := dataset.Execute(t.Context(), dir, docs, nil)
	if err != nil || len(warnings) > 0 {
		t.Fatalf("error %v, warnings %v", err, warnings)
	}
	rows := map[string][]string{}
	for _, result := range results {
		var list []map[string]any
		if err := json.Unmarshal(result.Data, &list); err != nil {
			t.Fatal(err)
		}
		for _, row := range list {
			rows[result.Name] = append(rows[result.Name], fmt.Sprint(row["category"], row["operation"], row["ac1"], row["pp1"]))
		}
	}
	got, want := rows["revenue_by_city"], rows["by_hand"]
	slices.Sort(got)
	slices.Sort(want)
	if len(want) != 10 || !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
}
