package datasource

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/pkg/duckdb"
)

func openProbeSession(ctx context.Context, t *testing.T) *duckdb.Session {
	t.Helper()
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Fatalf("duckdb options: %v", err)
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		t.Fatalf("open session: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func TestProbeCSV(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "data.csv")
	if err := os.WriteFile(csvPath, []byte("id,Full Name,amount\n1,Ada,42.5\n2,Nik,37.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	session := openProbeSession(ctx, t)
	res, err := Probe(ctx, session, ProbeRequest{
		SpecJSON: json.RawMessage(`{"type":"csv","path":"data.csv"}`),
		BaseDir:  dir,
		Limit:    1,
	})
	if err != nil {
		t.Fatalf("probe: %v", err)
	}

	wantCols := []string{"id", "Full Name", "amount"}
	if len(res.Columns) != len(wantCols) {
		t.Fatalf("columns = %+v, want %v", res.Columns, wantCols)
	}
	for i, c := range res.Columns {
		if c.Name != wantCols[i] {
			t.Errorf("column[%d].Name = %q, want %q", i, c.Name, wantCols[i])
		}
		if c.Type == "" {
			t.Errorf("column[%d] %q has empty type", i, c.Name)
		}
	}

	if len(res.SampleRows) != 1 {
		t.Errorf("sample rows = %d, want 1 (limit)", len(res.SampleRows))
	}
	if !res.Truncated {
		t.Error("expected truncated = true with limit 1 over 2 rows")
	}
	if res.DetectedCSV == nil || res.DetectedCSV.Delimiter != "," {
		t.Errorf("detectedCsv = %+v, want delimiter ','", res.DetectedCSV)
	}
	if res.DetectedCSV.HasHeader == nil || !*res.DetectedCSV.HasHeader {
		t.Errorf("detectedCsv.HasHeader = %v, want true", res.DetectedCSV.HasHeader)
	}
}

// An author picks the scenario by these values, so they come from the whole file
// and not only from the sample rows.
func TestProbeValues(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	var body strings.Builder
	body.WriteString("Version;Year;Customer;Sales;Empty\n")
	for i := range 50 {
		fmt.Fprintf(&body, "Ist;2026;C%d;1,5;\n", i)
	}
	body.WriteString("Plan;2025;C1;1,5;\n;2026;C1;1,5;\n")
	if err := os.WriteFile(filepath.Join(dir, "data.csv"), []byte(body.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Probe(ctx, openProbeSession(ctx, t), ProbeRequest{
		SpecJSON: json.RawMessage(`{"type":"csv","path":"data.csv","locale":"de"}`), BaseDir: dir, Limit: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(res.Values), "map[Version:[Ist Plan] Year:[2025 2026]]"; got != want {
		t.Errorf("values %s, want %s", got, want)
	}
}

func TestProbeCSVDelimiterFromColumns(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	body := "Adresse;Umsatz\nHauptstr. 1, 10115 Berlin, Deutschland;10\nNebenstr. 2, 20095 Hamburg, Deutschland;20\n"
	if err := os.WriteFile(filepath.Join(dir, "data.csv"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Probe(ctx, openProbeSession(ctx, t), ProbeRequest{
		SpecJSON: json.RawMessage(`{"type":"csv","path":"data.csv","columns":{"Adresse":"VARCHAR","Umsatz":"DOUBLE"}}`),
		BaseDir:  dir,
	})
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if len(res.Columns) != 2 || len(res.SampleRows) != 2 || res.DetectedCSV == nil || res.DetectedCSV.Delimiter != ";" {
		t.Errorf("result = %+v, detected %+v, want two columns, two rows and the delimiter ;", res, res.DetectedCSV)
	}
}

func TestProbeParquet(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "data.csv")
	parquetPath := filepath.Join(dir, "data.parquet")
	if err := os.WriteFile(csvPath, []byte("id,city\n1,Berlin\n2,Oslo\n3,Zurich\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	session := openProbeSession(ctx, t)
	copySQL := fmt.Sprintf("COPY (SELECT * FROM read_csv_auto('%s')) TO '%s' (FORMAT parquet)",
		escapeSQLString(csvPath), escapeSQLString(parquetPath))
	if _, err := session.DB().ExecContext(ctx, copySQL); err != nil {
		t.Fatalf("write parquet: %v", err)
	}

	res, err := Probe(ctx, session, ProbeRequest{
		SpecJSON: json.RawMessage(`{"type":"parquet","path":"data.parquet"}`),
		BaseDir:  dir,
		Limit:    100,
	})
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if len(res.Columns) != 2 || res.Columns[0].Name != "id" || res.Columns[1].Name != "city" {
		t.Fatalf("columns = %+v, want [id city]", res.Columns)
	}
	if len(res.SampleRows) != 3 {
		t.Errorf("sample rows = %d, want 3", len(res.SampleRows))
	}
	if res.Truncated {
		t.Error("expected truncated = false")
	}
}

func TestProbeInlineRejected(t *testing.T) {
	ctx := context.Background()
	session := openProbeSession(ctx, t)
	_, err := Probe(ctx, session, ProbeRequest{
		SpecJSON: json.RawMessage(`{"type":"inline","content":[]}`),
	})
	if err == nil {
		t.Fatal("expected error for inline source")
	}
}

func TestSheetNames(t *testing.T) {
	dir := t.TempDir()
	xlsxPath := filepath.Join(dir, "book.xlsx")
	writeMinimalXLSX(t, xlsxPath, []string{"Q1", "Q2", "Summary"})

	got, err := sheetNames(xlsxPath)
	if err != nil {
		t.Fatalf("sheetNames: %v", err)
	}
	want := []string{"Q1", "Q2", "Summary"}
	if len(got) != len(want) {
		t.Fatalf("sheets = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("sheet[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestExcelSheetParamSQL(t *testing.T) {
	needExcel(t)
	path := filepath.Join(t.TempDir(), "book.xlsx")
	writeXLSX(t, path, []string{"Q1", "Q2"}, [][]any{{"x"}}, [][]any{{"Filiale", "Ist"}, {"A", 20}})
	session := openTestSession(t, nil)
	if err := session.InstallAndLoadExtensions(context.Background(), []string{"excel"}); err != nil {
		t.Fatal(err)
	}
	spec := sourceSpec{Type: sourceTypeExcel, Path: path, Sheet: "Q2"}
	got, err := buildViewSourceSQL(context.Background(), session.DB(), spec)
	if err != nil {
		t.Fatalf("buildViewSourceSQL: %v", err)
	}
	want := "SELECT * FROM (SELECT * FROM read_xlsx('" + path + "', stop_at_empty = false, sheet = 'Q2') WHERE concat_ws('|', '', *COLUMNS(*)) <> '')"
	if got != want {
		t.Errorf("got:  %s\nwant: %s", got, want)
	}
}

// writeMinimalXLSX writes a zip with just xl/workbook.xml - enough for sheetNames.
func writeMinimalXLSX(t *testing.T, path string, sheets []string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	w, err := zw.Create("xl/workbook.xml")
	if err != nil {
		t.Fatal(err)
	}
	xml := `<?xml version="1.0" encoding="UTF-8"?><workbook><sheets>`
	for i, name := range sheets {
		xml += fmt.Sprintf(`<sheet name="%s" sheetId="%d"/>`, name, i+1)
	}
	xml += `</sheets></workbook>`
	if _, err := w.Write([]byte(xml)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}
