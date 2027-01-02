package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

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
