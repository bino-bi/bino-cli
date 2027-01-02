package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

const rowsPreviewCSV = `category,date,ac1
A,2019-01-31,10
A,2019-02-28,20
A,2020-01-31,110
A,2020-02-29,120
`

func writeRowsPreviewProject(t *testing.T, datasetYAML string, extra map[string]string) []config.Document {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"sales.csv": rowsPreviewCSV,
		"source.yaml": `
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales_csv
spec:
  type: csv
  path: ./sales.csv
`,
		"dataset.yaml": datasetYAML,
	}
	for k, v := range extra {
		files[k] = v
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDir(context.Background(), dir)
	if err != nil {
		t.Fatalf("load docs: %v", err)
	}
	return docs
}

func findDoc(t *testing.T, docs []config.Document, name string) *config.Document {
	t.Helper()
	for i := range docs {
		if docs[i].Kind == "DataSet" && docs[i].Name == name {
			return &docs[i]
		}
	}
	t.Fatalf("dataset %s not found", name)
	return nil
}

func TestExecuteRowsPreview_DerivedSlot(t *testing.T) {
	docs := writeRowsPreviewProject(t, `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  query: SELECT category, "date", "ac1"::DOUBLE AS ac1 FROM sales_csv
  derive:
    pp2: { from: ac1, shift: 1 year, grain: month }
`, nil)
	cols, rows, truncated, err := executeRowsPreview(context.Background(), findDoc(t, docs, "sales"), docs, 10)
	if err != nil {
		t.Fatalf("executeRowsPreview: %v", err)
	}
	if truncated || len(rows) != 4 {
		t.Fatalf("rows = %d, truncated = %v", len(rows), truncated)
	}
	if len(cols) != 4 || cols[3] != "pp2" {
		t.Errorf("columns = %v, want [... pp2]", cols)
	}
	seen := false
	for _, r := range rows {
		if r["ac1"] == 120.0 {
			seen = true
			if r["pp2"] != 20.0 {
				t.Errorf("pp2 for 2020-02 = %v, want 20", r["pp2"])
			}
		}
	}
	if !seen {
		t.Error("row for 2020-02 missing")
	}
}

func TestExecuteRowsPreview_Periods(t *testing.T) {
	docs := writeRowsPreviewProject(t, `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  source: sales_csv
  derive:
    pp2: { from: ac1, shift: 1 year, grain: month }
  periods: { Month: latest month, YTD: ytd }
`, nil)
	cols, rows, _, err := executeRowsPreview(context.Background(), findDoc(t, docs, "sales"), docs, 10)
	if err != nil {
		t.Fatalf("executeRowsPreview: %v", err)
	}
	if !slices.Contains(cols, "setname") {
		t.Errorf("columns = %v, want setname", cols)
	}
	sum := map[any]int64{}
	for _, r := range rows {
		sum[r["setname"]] += r["pp2"].(int64)
	}
	if len(rows) != 3 || sum["Month"] != 20 || sum["YTD"] != 30 {
		t.Errorf("rows = %v, want February once as Month and January and February as YTD", rows)
	}
}

func TestExecuteRowsPreview_FileQueryAndSource(t *testing.T) {
	docs := writeRowsPreviewProject(t, `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  query: { $file: ./q.sql }
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: passthrough
spec:
  source: sales_csv
`, map[string]string{"q.sql": "SELECT category FROM sales_csv;"})
	cols, rows, _, err := executeRowsPreview(context.Background(), findDoc(t, docs, "sales"), docs, 2)
	if err != nil {
		t.Fatalf("$file dataset: %v", err)
	}
	if len(cols) != 1 || len(rows) != 2 {
		t.Errorf("$file dataset: cols %v rows %d", cols, len(rows))
	}
	cols, _, truncated, err := executeRowsPreview(context.Background(), findDoc(t, docs, "passthrough"), docs, 3)
	if err != nil {
		t.Fatalf("source dataset: %v", err)
	}
	if len(cols) != 3 || !truncated {
		t.Errorf("source dataset: cols %v truncated %v", cols, truncated)
	}
}

func TestExecuteRowsPreview_PrqlDerivedSlot(t *testing.T) {
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Skip(err)
	}
	s, err := duckdb.OpenSession(context.Background(), opts)
	if err != nil {
		t.Skip(err)
	}
	if err := s.InstallAndLoadCommunityExtensions(context.Background(), []string{"prql"}); err != nil {
		_ = s.Close()
		t.Skip("prql extension unavailable:", err)
	}
	_ = s.Close()

	docs := writeRowsPreviewProject(t, `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  prql: |
    from sales_csv
    select {category, date, ac1}
  derive:
    pp2: { from: ac1, shift: 1 year, grain: month }
`, nil)
	cols, rows, _, err := executeRowsPreview(context.Background(), findDoc(t, docs, "sales"), docs, 10)
	if err != nil {
		t.Fatalf("executeRowsPreview: %v", err)
	}
	if len(cols) != 4 || cols[3] != "pp2" || len(rows) != 4 {
		t.Errorf("columns = %v, rows = %d", cols, len(rows))
	}
}

func TestExecuteRowsPreview_ConstantColumns(t *testing.T) {
	docs := writeRowsPreviewProject(t, `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  query: SELECT category FROM sales_csv
  constants:
    unit: kEUR
`, nil)
	cols, rows, _, err := executeRowsPreview(context.Background(), findDoc(t, docs, "sales"), docs, 10)
	if err != nil {
		t.Fatalf("executeRowsPreview: %v", err)
	}
	if len(cols) != 2 || cols[1] != "_unit" {
		t.Errorf("columns = %v, want [category _unit]", cols)
	}
	for _, r := range rows {
		if r["_unit"] != "kEUR" {
			t.Errorf("row not stamped: %v", r)
		}
	}
}

func TestLSPRowsInfiniteDatesAndTimestamps(t *testing.T) {
	dir := writeLSPFixtureBundle(t, map[string]string{"dataset.yaml": `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: bounds
spec:
  query: |
    SELECT * FROM (VALUES
      (1, 'infinity'::DATE, 'infinity'::TIMESTAMP, 'infinity'::TIMESTAMPTZ),
      (2, '-infinity'::DATE, '-infinity'::TIMESTAMP, '-infinity'::TIMESTAMPTZ),
      (3, '2024-01-15'::DATE, '2024-01-15 08:30:00'::TIMESTAMP, '2024-01-15 08:30:00+00'::TIMESTAMPTZ),
      (4, NULL, NULL, NULL)
    ) AS t(id, d, ts, tstz) ORDER BY id
`})
	var out bytes.Buffer
	if err := runLSPRows(context.Background(), dir, "bounds", 10, &out); err != nil {
		t.Fatalf("runLSPRows: %v", err)
	}
	var result LSPRowsResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("decode output: %v\n%s", err, out.String())
	}
	if result.Error != "" {
		t.Fatalf("error: %s", result.Error)
	}
	got, err := json.Marshal(result.Rows)
	if err != nil {
		t.Fatalf("marshal rows: %v", err)
	}
	want := `[` +
		`{"d":"infinity","id":1,"ts":"infinity","tstz":"infinity"},` +
		`{"d":"-infinity","id":2,"ts":"-infinity","tstz":"-infinity"},` +
		`{"d":"2024-01-15","id":3,"ts":"2024-01-15T08:30:00Z","tstz":"2024-01-15T08:30:00Z"},` +
		`{"d":null,"id":4,"ts":null,"tstz":null}]`
	if string(got) != want {
		t.Errorf("rows =\n%s\nwant\n%s", got, want)
	}
}

func TestExecuteRowsPreview_RefusesTheCellsThatTheBuildRefuses(t *testing.T) {
	docs := writeRowsPreviewProject(t, `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  source: sales_csv
  mapping: { ac1: category }
`, nil)
	_, rows, _, err := executeRowsPreview(context.Background(), findDoc(t, docs, "sales"), docs, 10)
	if err == nil || !strings.Contains(err.Error(), `check: mapping.ac1: the column "category" has a cell that is no number`) {
		t.Errorf("err = %v, rows = %v", err, rows)
	}
}

func TestExecuteRowsPreview_RefusesWhatTheBuildRefuses(t *testing.T) {
	docs := writeRowsPreviewProject(t, `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  query: SELECT category, "date", "ac1"::DOUBLE AS ac1, 7 AS ac2 FROM sales_csv
  derive:
    ac2: { from: ac1, cumulate: year, grain: month }
`, nil)
	_, rows, _, err := executeRowsPreview(context.Background(), findDoc(t, docs, "sales"), docs, 10)
	if err == nil || !strings.Contains(err.Error(), "check: slot ac2 is already in the query result") {
		t.Errorf("err = %v, rows = %v", err, rows)
	}
}
