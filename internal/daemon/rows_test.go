package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func writeDerivedProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"sales.csv": "category,date,ac1\nA,2019-01-31,10\nA,2019-02-28,20\nA,2020-01-31,110\nA,2020-02-29,120\n",
		"source.yaml": `
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales_csv
spec:
  type: csv
  path: ./sales.csv
`,
		"dataset.yaml": `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  query: SELECT category, "date", "ac1"::DOUBLE AS ac1 FROM sales_csv
  derive:
    pp2: { from: ac1, shift: 1 year, grain: month }
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales_prql
spec:
  prql: |
    from sales_csv
    select {category, date, ac1}
  derive:
    pp2: { from: ac1, shift: 1 year, grain: month }
`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func getJSON(t *testing.T, handler http.HandlerFunc, target string) map[string]any {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	w := httptest.NewRecorder()
	handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%s: status %d: %s", target, w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s: decode: %v", target, err)
	}
	return body
}

func columnNames(t *testing.T, body map[string]any) []string {
	t.Helper()
	raw, _ := body["columns"].([]any)
	names := make([]string, 0, len(raw))
	for _, c := range raw {
		names = append(names, c.(string))
	}
	return names
}

func TestRowsAndColumns_DerivedDataset(t *testing.T) {
	root := writeDerivedProject(t)
	srv := newWizardTestServer(t, root)
	if err := srv.state.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	cols := getJSON(t, srv.handleColumns, "/columns?name=sales")
	if cols["error"] != nil && cols["error"] != "" {
		t.Fatalf("columns error: %v", cols["error"])
	}
	if names := columnNames(t, cols); len(names) != 4 || names[3] != "pp2" {
		t.Errorf("columns = %v, want [category date ac1 pp2]", names)
	}

	rows := getJSON(t, srv.handleRows, "/rows?name=sales&limit=10")
	if rows["error"] != nil && rows["error"] != "" {
		t.Fatalf("rows error: %v", rows["error"])
	}
	if names := columnNames(t, rows); len(names) != 4 || names[3] != "pp2" {
		t.Errorf("row columns = %v", names)
	}
	data, _ := rows["rows"].([]any)
	if len(data) != 4 {
		t.Fatalf("rows = %d, want 4", len(data))
	}
	seen := false
	for _, r := range data {
		row := r.(map[string]any)
		if row["ac1"] == 120.0 {
			seen = true
			if row["pp2"] != 20.0 {
				t.Errorf("pp2 for 2020-02 = %v, want 20", row["pp2"])
			}
			if row["date"] != "2020-02-29" {
				t.Errorf("date = %v, want 2020-02-29, the text a component gets", row["date"])
			}
		}
	}
	if !seen {
		t.Error("row for 2020-02 missing")
	}

	// The same for a PRQL dataset when the extension is available.
	prql := getJSON(t, srv.handleColumns, "/columns?name=sales_prql")
	if e, _ := prql["error"].(string); e != "" {
		t.Skipf("prql dataset unavailable: %s", e)
	}
	if names := columnNames(t, prql); len(names) != 4 || names[3] != "pp2" {
		t.Errorf("prql columns = %v", names)
	}
	prqlRows := getJSON(t, srv.handleRows, "/rows?name=sales_prql&limit=10")
	if e, _ := prqlRows["error"].(string); e != "" {
		t.Fatalf("prql rows error: %s", e)
	}
	if data, _ := prqlRows["rows"].([]any); len(data) != 4 {
		t.Errorf("prql rows = %d", len(data))
	}
}

func TestRowsAndColumns_ConstantColumns(t *testing.T) {
	root := writeDerivedProject(t)
	if err := os.WriteFile(filepath.Join(root, "constants.yaml"), []byte(`
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales_const
spec:
  query: SELECT category, "ac1"::DOUBLE AS ac1 FROM sales_csv
  constants:
    unit: kEUR
    spec:
      table:
        barColumns: [ac1, pl1]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := newWizardTestServer(t, root)
	if err := srv.state.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	cols := getJSON(t, srv.handleColumns, "/columns?name=sales_const")
	if e, _ := cols["error"].(string); e != "" {
		t.Fatalf("columns error: %s", e)
	}
	want := []string{"category", "ac1", "_spec_table_barColumns", "_unit"}
	if names := columnNames(t, cols); len(names) != 4 || names[2] != want[2] || names[3] != want[3] {
		t.Errorf("columns = %v, want %v", names, want)
	}

	rows := getJSON(t, srv.handleRows, "/rows?name=sales_const&limit=10")
	if e, _ := rows["error"].(string); e != "" {
		t.Fatalf("rows error: %s", e)
	}
	if names := columnNames(t, rows); len(names) != 4 || names[3] != "_unit" {
		t.Errorf("row columns = %v", names)
	}
	if types, _ := rows["types"].([]any); len(types) != 4 || types[0] != "VARCHAR" || types[1] != "DOUBLE" || types[3] != "" {
		t.Errorf("types = %v, want [VARCHAR DOUBLE  ] (constants have none)", rows["types"])
	}
	data, _ := rows["rows"].([]any)
	if len(data) != 4 {
		t.Fatalf("rows = %d, want 4", len(data))
	}
	for _, r := range data {
		row := r.(map[string]any)
		if row["_unit"] != "kEUR" || row["_spec_table_barColumns"] != "ac1,pl1" {
			t.Errorf("row not stamped: %v", row)
		}
	}
}

// The editor sees the rows of the period, not all rows of the query.
func TestRowsAndColumns_Period(t *testing.T) {
	root := writeDerivedProject(t)
	if err := os.WriteFile(filepath.Join(root, "period.yaml"), []byte(`
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: latest
spec:
  source: sales_csv
  derive:
    pp2: { from: ac1, shift: 1 year, grain: month }
  period: latest month
`), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := newWizardTestServer(t, root)
	if err := srv.state.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	if names := columnNames(t, getJSON(t, srv.handleColumns, "/columns?name=latest")); len(names) != 4 || names[3] != "pp2" {
		t.Errorf("columns = %v, want [category date ac1 pp2]", names)
	}
	rows := getJSON(t, srv.handleRows, "/rows?name=latest&limit=10")
	data, _ := rows["rows"].([]any)
	if len(data) != 1 {
		t.Fatalf("rows = %v, want the one of 2020-02", rows)
	}
	if row := data[0].(map[string]any); row["date"] != "2020-02-29" || row["ac1"] != 120.0 || row["pp2"] != 20.0 {
		t.Errorf("row = %v", row)
	}
}

// The rows of a mapping are in a table of the session that lives on, so a
// changed mapping must replace it.
func TestRowsAndColumns_Mapping(t *testing.T) {
	root := writeDerivedProject(t)
	srv := newWizardTestServer(t, root)
	for column, want := range map[string]float64{"ac1": 120, "{ column: ac1, negate: true }": -120} {
		doc := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: mapped }\nspec:\n  source: sales_csv\n" +
			"  mapping: { category: category, date: date, ac1: " + column + " }\n" +
			"  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n  period: latest month\n"
		if err := os.WriteFile(filepath.Join(root, "mapped.yaml"), []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := srv.state.Refresh(context.Background()); err != nil {
			t.Fatalf("Refresh: %v", err)
		}
		if names := columnNames(t, getJSON(t, srv.handleColumns, "/columns?name=mapped")); strings.Join(names, " ") != "category categoryIndex date ac1 pp1" {
			t.Errorf("columns = %v", names)
		}
		rows := getJSON(t, srv.handleRows, "/rows?name=mapped&limit=10")
		data, _ := rows["rows"].([]any)
		if len(data) != 1 {
			t.Fatalf("rows = %v, want the one of 2020-02", rows)
		}
		if row := data[0].(map[string]any); row["ac1"] != want || row["pp1"] != want/6 || row["categoryIndex"] != 1.0 {
			t.Errorf("%s: row = %v", column, row)
		}
	}
}

// Handlers share the session. Each question reads its own table of the rows, and
// none stays.
func TestRows_MappingAtTheSameTime(t *testing.T) {
	root := writeDerivedProject(t)
	if err := os.WriteFile(filepath.Join(root, "mapped.yaml"), []byte("apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: mapped }\nspec: { source: sales_csv, mapping: { category: category, ac1: ac1 } }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := newWizardTestServer(t, root)
	if err := srv.state.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			_, rows, _, _, err := srv.state.QueryRows(context.Background(), "mapped", 10)
			if err != nil || len(rows) != 1 || rows[0]["ac1"] != 260.0 {
				t.Errorf("rows %v, %v", rows, err)
			}
		})
	}
	wg.Wait()
	var tables int
	if err := srv.state.Session().DB().QueryRowContext(context.Background(), "SELECT count(*) FROM duckdb_tables() WHERE starts_with(table_name, '_bino_ds_')").Scan(&tables); err != nil || tables != 0 {
		t.Errorf("%d tables are left, %v", tables, err)
	}
}

func TestRows_RefuseTheCellsThatTheBuildRefuses(t *testing.T) {
	root := writeDerivedProject(t)
	head := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: mapped }\nspec:\n  source: sales_csv\n  mapping: { category: category, date: date, ac1: "
	for doc, want := range map[string]string{
		"category }\n": `check: mapping.ac1: the column "category" has a cell that is no number`,
		"category }\n  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n": `check: mapping.ac1: the column "category" has a cell that is no number`,
		"categry }\n": `did you mean "category"?`,
	} {
		if err := os.WriteFile(filepath.Join(root, "mapped.yaml"), []byte(head+doc), 0o644); err != nil {
			t.Fatal(err)
		}
		srv := newWizardTestServer(t, root)
		if err := srv.state.Refresh(context.Background()); err != nil {
			t.Fatalf("Refresh: %v", err)
		}
		rows := getJSON(t, srv.handleRows, "/rows?name=mapped&limit=10")
		if e, _ := rows["error"].(string); !strings.Contains(e, want) {
			t.Errorf("error = %q, want %s", e, want)
		}
		// A question about the columns reads no cell, but it knows the names.
		columns := getJSON(t, srv.handleColumns, "/columns?name=mapped")
		if e, _ := columns["error"].(string); strings.Contains(doc, "categry") != strings.Contains(e, "did you mean") {
			t.Errorf("columns = %v", columns)
		}
	}
}

// The preview names the rows that a mapping leaves out, as the build does.
func TestRows_MappingWarnings(t *testing.T) {
	root := writeDerivedProject(t)
	const head = "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: mapped }\nspec:\n  source: sales_csv\n"
	for doc, want := range map[string]string{
		"  mapping: { ac1: { column: ac1, where: { category: nobody } } }\n":                                                                            "in no slot. Give them a slot",
		"  mapping: { date: date, ac1: { column: ac1, where: { category: nobody } } }\n  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n": "in no slot. Give them a slot",
		"  where: { category: nobody }\n  mapping: { ac1: ac1 }\n":                                                                                      "where keeps none of the",
		"  mapping: { ac1: ac1 }\n": "",
	} {
		if err := os.WriteFile(filepath.Join(root, "mapped.yaml"), []byte(head+doc), 0o644); err != nil {
			t.Fatal(err)
		}
		srv := newWizardTestServer(t, root)
		if err := srv.state.Refresh(context.Background()); err != nil {
			t.Fatalf("Refresh: %v", err)
		}
		rows := getJSON(t, srv.handleRows, "/rows?name=mapped&limit=10")
		if got := fmt.Sprint(rows["warnings"]); (want == "") != (rows["warnings"] == nil) || !strings.Contains(got, want) || rows["error"] != nil {
			t.Errorf("%s: warnings %s, error %v, want %q", doc, got, rows["error"], want)
		}
	}
}

func TestRows_RefuseWhatTheBuildRefuses(t *testing.T) {
	root := writeDerivedProject(t)
	doc := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: hidden }\nspec:\n  query: SELECT *, 7 AS cum FROM sales_csv\n  derive: { ac2: { from: ac1, cumulate: year, grain: month } }\n"
	if err := os.WriteFile(filepath.Join(root, "hidden.yaml"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := newWizardTestServer(t, root)
	if err := srv.state.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	rows := getJSON(t, srv.handleRows, "/rows?name=hidden&limit=10")
	if e, _ := rows["error"].(string); !strings.Contains(e, "check: column cum is in the query result") {
		t.Errorf("error = %q, rows = %v", e, rows["rows"])
	}
}
