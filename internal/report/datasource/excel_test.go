package datasource

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// formatted is a cell that has a style and no value.
type formatted struct{}

// day is a cell with a date, as the day number of Excel.
type day int

// writeXLSX writes a workbook with one sheet per entry, in the order of names.
// A nil row is not in the file, a nil cell neither.
func writeXLSX(t *testing.T, path string, names []string, sheets ...[][]any) {
	t.Helper()
	const head = `<?xml version="1.0" encoding="UTF-8"?>`
	const rel = `http://schemas.openxmlformats.org/officeDocument/2006/relationships`
	const pkg = `http://schemas.openxmlformats.org/package/2006/`
	const main = `http://schemas.openxmlformats.org/spreadsheetml/2006/main`
	const ct = `application/vnd.openxmlformats-officedocument.spreadsheetml.`
	files := map[string]string{}
	var overrides, entries, rels strings.Builder
	for i, rows := range sheets {
		fmt.Fprintf(&overrides, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="%sworksheet+xml"/>`, i+1, ct)
		fmt.Fprintf(&entries, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, names[i], i+1, i+1)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="%s/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, rel, i+1)
		var b strings.Builder
		for r, row := range rows {
			if row == nil {
				continue
			}
			fmt.Fprintf(&b, `<row r="%d">`, r+1)
			for c, v := range row {
				ref := fmt.Sprintf("%s%d", excelColumn(c), r+1)
				switch v := v.(type) {
				case nil:
				case formatted:
					fmt.Fprintf(&b, `<c r="%s" s="0"/>`, ref)
				case day:
					fmt.Fprintf(&b, `<c r="%s" s="1"><v>%d</v></c>`, ref, v)
				case bool:
					n := 0
					if v {
						n = 1
					}
					fmt.Fprintf(&b, `<c r="%s" t="b"><v>%d</v></c>`, ref, n)
				case string:
					fmt.Fprintf(&b, `<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, ref, v)
				default:
					fmt.Fprintf(&b, `<c r="%s"><v>%v</v></c>`, ref, v)
				}
			}
			b.WriteString(`</row>`)
		}
		files[fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1)] = head + `<worksheet xmlns="` + main + `"><sheetData>` + b.String() + `</sheetData></worksheet>`
	}
	files["[Content_Types].xml"] = head + `<Types xmlns="` + pkg + `content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="` + ct + `sheet.main+xml"/>` + `<Override PartName="/xl/styles.xml" ContentType="` + ct + `styles+xml"/>` + overrides.String() + `</Types>`
	files["_rels/.rels"] = head + `<Relationships xmlns="` + pkg + `relationships"><Relationship Id="rId1" Type="` + rel + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`
	files["xl/workbook.xml"] = head + `<workbook xmlns="` + main + `" xmlns:r="` + rel + `"><sheets>` + entries.String() + `</sheets></workbook>`
	files["xl/styles.xml"] = head + `<styleSheet xmlns="` + main + `"><cellXfs count="2"><xf numFmtId="0"/><xf numFmtId="14" applyNumberFormat="1"/></cellXfs></styleSheet>`
	files["xl/_rels/workbook.xml.rels"] = head + `<Relationships xmlns="` + pkg + `relationships"><Relationship Id="styles" Type="` + rel + `/styles" Target="styles.xml"/>` + rels.String() + `</Relationships>`

	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	for name, body := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
}

func needExcel(t *testing.T) {
	t.Helper()
	if err := openTestSession(t, nil).InstallAndLoadExtensions(context.Background(), []string{"excel"}); err != nil {
		t.Skip("excel extension unavailable:", err)
	}
}

func TestExcelSource(t *testing.T) {
	needExcel(t)
	head := []any{"Filiale", "Plan", "Ist"}
	empty := []any{formatted{}, formatted{}, formatted{}}
	a, b := []any{"A", 10, 20}, []any{"B", 11, 21}
	const rowsAB = `[{"Filiale":"A","Ist":20,"Plan":10},{"Filiale":"B","Ist":21,"Plan":11}]`

	tests := []struct {
		name    string
		rows    [][]any
		spec    string
		want    string
		wantErr string
	}{
		{"blank row in the middle", [][]any{head, a, nil, b, empty, {"C", 12, 22}}, ``, strings.TrimSuffix(rowsAB, "]") + `,{"Filiale":"C","Ist":22,"Plan":12}]`, ""},
		{"blank rows at the end", [][]any{head, a, b, nil, empty, empty}, ``, rowsAB, ""},
		{"one empty cell stays", [][]any{head, a, {"B", nil, 21}}, ``, `[{"Filiale":"A","Ist":20,"Plan":10},{"Filiale":"B","Ist":21,"Plan":null}]`, ""},
		{"one filled cell stays", [][]any{head, a, {nil, nil, 0}}, ``, `[{"Filiale":"A","Ist":20,"Plan":10},{"Filiale":null,"Ist":0,"Plan":null}]`, ""},
		{"header only", [][]any{head, empty, empty}, ``, `null`, ""},
		{"title with skipRows", [][]any{{"Umsatz"}, nil, {"EUR"}, head, a, nil, b}, `, "skipRows": 3`, rowsAB, ""},
		{"blank row below the skipped rows", [][]any{{"Umsatz"}, nil, head, a, b}, `, "skipRows": 1`, rowsAB, ""},
		{"skipRows with the table away from column A", [][]any{{"Umsatz"}, append([]any{nil}, head...), append([]any{nil}, a...), append([]any{nil}, b...)}, `, "skipRows": 1`, rowsAB, ""},
		{"skipRows without a header", [][]any{{"Umsatz"}, a, b}, `, "skipRows": 1, "header": false`, `[{"A":"A","B":10,"C":20},{"A":"B","B":11,"C":21}]`, ""},
		{"skipRows past the end", [][]any{head, a}, `, "skipRows": 9`, "", "skipRows: no row with a value after row 9"},
		{"skipRows far above the table", append(make([][]any, 1200), head, a), `, "skipRows": 1`, "", "in the next 1000 rows of"},
		{"title with range", [][]any{{"Umsatz"}, nil, {"EUR"}, head, a, b, {"Summe", 21, 41}}, `, "range": "A4:C6"`, rowsAB, ""},
		{"range with an open end", [][]any{{"Umsatz"}, nil, {"EUR"}, head, a, nil, b}, `, "range": "A4:C"`, rowsAB, ""},
		{"range and skipRows", [][]any{head, a}, `, "range": "A1:C2", "skipRows": 1`, "", "range and skipRows"},
		// read_xlsx takes the types from the row below the header, and an empty
		// cell there is a number.
		{"blank row below the header", [][]any{head, empty, empty, a, b}, ``, rowsAB, ""},
		{"blank row below a header: true", [][]any{head, empty, a, b}, `, "header": true`, rowsAB, ""},
		{"blank row below a header of numbers", [][]any{{"Filiale", 2025}, empty, {"A", 1}}, `, "header": true`, `[{"2025":1,"Filiale":"A"}]`, ""},
		{"blank row below the header and skipRows", [][]any{{"Umsatz"}, nil, head, empty, nil, a, b}, `, "skipRows": 1`, rowsAB, ""},
		{"blank row below the header of a range", [][]any{{"Umsatz"}, nil, {"EUR"}, head, empty, a, b, {"Summe", 21, 41}}, `, "range": "A4:C7"`, rowsAB, ""},
		{"blank row below the header of an open range", [][]any{{"Umsatz"}, append([]any{nil}, head...), {nil, formatted{}, formatted{}}, append([]any{nil}, a...)}, `, "range": "B2:D"`, `[{"Filiale":"A","Ist":20,"Plan":10}]`, ""},
		{"blank rows above and below the header of a range", [][]any{nil, head, empty, a, b}, `, "range": "A1:C"`, rowsAB, ""},
		{"blank row at the start of a range without a header", [][]any{empty, a, b}, `, "range": "A1:C", "header": false`, `[{"A":"A","B":10,"C":20},{"A":"B","B":11,"C":21}]`, ""},
		{"blank row below the header, table away from column A", [][]any{append([]any{formatted{}}, head...), {formatted{}, formatted{}}, append([]any{nil}, a...)}, ``, `[{"Filiale":"A","Ist":20,"Plan":10}]`, ""},
		{"blank row below a header with a gap", [][]any{{"Filiale", formatted{}, "Ist"}, empty, a}, ``, `[{"C1":10,"Filiale":"A","Ist":20}]`, ""},
		{"blank row below the first row without a header", [][]any{a, empty, b}, `, "header": false`, `[{"A1":"A","B1":10,"C1":20},{"A1":"B","B1":11,"C1":21}]`, ""},
		{"types below the header", [][]any{{"d", "ok", "n", "t"}, {day(46053), true, 1.5, "x"}}, ``, `[{"d":"2026-01-31","n":1.5,"ok":true,"t":"x"}]`, ""},
		{"types below the header and a blank row", [][]any{{"d", "ok", "n", "t"}, {formatted{}, formatted{}}, {day(46053), true, 1.5, "x"}}, ``, `[{"d":"2026-01-31","n":1.5,"ok":true,"t":"x"}]`, ""},
		{"header false", [][]any{{"x", "y"}, {"z", "w"}}, `, "header": false`, `[{"A1":"x","B1":"y"},{"A1":"z","B1":"w"}]`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeXLSX(t, filepath.Join(dir, "book.xlsx"), []string{"S"}, tt.rows)
			got, err := querySource(context.Background(), t, dir, `{"type": "excel", "path": "book.xlsx"`+tt.spec+`}`)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("rows = %s, error = %v, want %q in the error", got, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("rows = %s\nwant   %s", got, tt.want)
			}
		})
	}
}

// The title is not the same height in every file, so each file has its own range.
func TestExcelSourceManyFiles(t *testing.T) {
	needExcel(t)
	dir := t.TempDir()
	head := []any{"Filiale", "Ist"}
	writeXLSX(t, filepath.Join(dir, "a.xlsx"), []string{"T", "S"}, [][]any{{"x"}}, [][]any{{"Umsatz"}, head, {"A", 20}, nil, {"B", 21}})
	writeXLSX(t, filepath.Join(dir, "b.xlsx"), []string{"T", "S"}, [][]any{{"x"}}, [][]any{{"Umsatz"}, nil, head, {"C", 22}})
	writeXLSX(t, filepath.Join(dir, "c.xlsx"), []string{"T", "S"}, [][]any{{"x"}}, [][]any{{"Umsatz"}, head, {formatted{}, formatted{}}, {"D", 23}})

	const want = `[{"Filiale":"A","Ist":20},{"Filiale":"B","Ist":21},{"Filiale":"C","Ist":22},{"Filiale":"D","Ist":23}]`
	for _, sample := range []string{``, `, "sample": {"size": "100%", "method": "bernoulli"}`} {
		got, err := querySource(context.Background(), t, dir, `{"type": "excel", "path": "*.xlsx", "sheet": "S", "skipRows": 1`+sample+`}`)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("rows%s = %s\nwant   %s", sample, got, want)
		}
	}
}

// The search for the header looks at 256 columns first. An empty cell in the last
// of them is not the end of the table.
func TestExcelSourceManyColumns(t *testing.T) {
	needExcel(t)
	dir := t.TempDir()
	head, row := make([]any, 300), make([]any, 300)
	for i := range head {
		head[i], row[i] = fmt.Sprintf("c%d", i), i
	}
	head[255] = nil
	writeXLSX(t, filepath.Join(dir, "book.xlsx"), []string{"S"}, [][]any{{"Umsatz"}, head, row})
	got, err := querySource(t.Context(), t, dir, `{"type": "excel", "path": "book.xlsx", "skipRows": 1, "header": true}`)
	if err != nil || !strings.Contains(got, `"c299":299`) {
		t.Errorf("%d bytes, %v, want the column c299", len(got), err)
	}
}

// A row count must count the rows of the source, not the blank ones.
func TestExcelSourceSample(t *testing.T) {
	needExcel(t)
	dir := t.TempDir()
	rows := make([][]any, 200)
	for i := range rows {
		rows[i] = []any{formatted{}}
	}
	rows[0], rows[1], rows[2] = []any{"n"}, []any{1}, []any{2}
	writeXLSX(t, filepath.Join(dir, "book.xlsx"), []string{"S"}, rows)
	got, err := querySource(context.Background(), t, dir, `{"type": "excel", "path": "book.xlsx", "sample": 2}`)
	if err != nil {
		t.Fatal(err)
	}
	if got != `[{"n":1},{"n":2}]` && got != `[{"n":2},{"n":1}]` {
		t.Errorf("rows = %s", got)
	}
}

func TestProbeExcelOptions(t *testing.T) {
	needExcel(t)
	ctx := context.Background()
	dir := t.TempDir()
	writeXLSX(t, filepath.Join(dir, "book.xlsx"), []string{"S"}, [][]any{{"Umsatz"}, {"Filiale", "Ist"}, {"A", 20}, nil, {"B", 21}})
	for _, option := range []string{`"skipRows": 1`, `"range": "A2:B5"`} {
		res, err := Probe(ctx, openProbeSession(ctx, t), ProbeRequest{
			SpecJSON: json.RawMessage(`{"type": "excel", "path": "book.xlsx", ` + option + `}`), BaseDir: dir,
		})
		if err != nil {
			t.Fatalf("%s: %v", option, err)
		}
		if len(res.Columns) != 2 || res.Columns[0].Name != "Filiale" || len(res.SampleRows) != 2 {
			t.Errorf("%s: columns = %v, rows = %v", option, res.Columns, res.SampleRows)
		}
	}
}

// TestExcelSourceURL reads a workbook over http. read_xlsx sends a request for a
// few bytes at a time, so the search for blank rows must not add to them.
func TestExcelSourceURL(t *testing.T) {
	needExcel(t)
	if err := openTestSession(t, nil).InstallAndLoadExtensions(t.Context(), []string{"httpfs"}); err != nil {
		t.Skip("httpfs extension unavailable:", err)
	}
	dir := t.TempDir()
	writeXLSX(t, filepath.Join(dir, "book.xlsx"), []string{"S"}, [][]any{{"Report"}, {"F", "AC1"}, nil, {"A", 10}})
	var requests atomic.Int64
	files := http.FileServer(http.Dir(dir))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		files.ServeHTTP(w, r)
	}))
	defer server.Close()
	url := server.URL + "/book.xlsx"

	got, err := readSource(t, `{"type": "excel", "path": "`+url+`", "skipRows": 1}`, nil)
	if want := `[{"AC1":10,"F":"A"}]`; err != nil || got != want {
		t.Errorf("rows = %s, error = %v, want %s", got, err, want)
	}

	db := openTestSession(t, nil).DB()
	requests.Store(0)
	source, err := buildExcelSourceSQL(t.Context(), db, sourceSpec{Type: sourceTypeExcel, Path: url, SkipRows: 1})
	if err != nil || !strings.Contains(source, "read_xlsx('"+url+"'") {
		t.Errorf("source = %s, error = %v, want it to read the URL", source, err)
	}
	if n := requests.Load(); n > 5 {
		t.Errorf("%d requests to find the table, want one read of the file", n)
	}

	_, err = buildExcelSourceSQL(t.Context(), db, sourceSpec{Type: sourceTypeExcel, Path: url, Sheet: "X"})
	if err == nil || !strings.Contains(err.Error(), url) {
		t.Errorf("error = %v, want the URL in it", err)
	}
	if _, err = buildExcelSourceSQL(t.Context(), db, sourceSpec{Type: sourceTypeExcel, Path: server.URL + "/none.xlsx"}); err == nil {
		t.Error("no error for a file that is not there")
	}
}
