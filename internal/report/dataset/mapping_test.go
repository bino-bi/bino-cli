package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

const versionsCSV = `Region;Monat;Version;Umsatz;Konto;Menge
Nord;2026-01;Ist;100;0400;1
Nord;2026-01;Ist;20;0400;2
Nord;2026-01;Plan;110;400;3
Süd;2026-01;Plan;50;0500;
West;2026-01;Hochrechnung;70;;4
`

const versionsMapping = `  source: sales_csv
  mapping:
    category: { column: Region, order: [Süd, Nord] }
    date: Monat
    ac1: { column: Umsatz, where: { Version: Ist } }
    pl1: { column: Umsatz, where: { Version: Plan } }
`

// mappingProject writes sales.csv, the source sales_csv and the DataSet sales.
// extra is for more documents.
func mappingProject(t *testing.T, csv, spec string, extra ...string) (string, []config.Document) {
	t.Helper()
	workdir := t.TempDir()
	writeTestFile(t, workdir, "sales.csv", csv)
	writeTestFile(t, workdir, "source.yaml", salesSource)
	writeTestFile(t, workdir, "dataset.yaml", datasetYAML(spec))
	for i, doc := range extra {
		writeTestFile(t, workdir, fmt.Sprintf("extra%d.yaml", i), doc)
	}
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	return workdir, docs
}

// mapped runs the DataSet and returns the columns of each row, as they are in
// JSON, one line per row. TestMappingCheck_RowsInNoSlot and TestMappingCheck_Where
// have the warnings for rows that no slot takes and for a where that takes none,
// and TestMappingCheck_RangeOverTexts that for a text in a range of numbers.
func mapped(t *testing.T, csv, spec string, columns ...string) []string {
	t.Helper()
	workdir, docs := mappingProject(t, csv, spec)
	rows, warnings := executeRows(t, workdir, docs)
	for _, w := range warnings {
		if !strings.Contains(w.Message, " in no slot") && !strings.Contains(w.Message, "where: no row has ") && !strings.Contains(w.Message, "where keeps none ") {
			t.Errorf("warning %v", w)
		}
	}
	return rowLines(t, rows, columns...)
}

func rowLines(t *testing.T, rows []map[string]any, columns ...string) []string {
	t.Helper()
	lines := make([]string, len(rows))
	for i, row := range rows {
		cells := make([]string, len(columns))
		for j, column := range columns {
			value, ok := row[column]
			if !ok {
				t.Fatalf("no column %s in %v", column, row)
			}
			raw, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			cells[j] = strings.Trim(string(raw), `"`)
			if column == "date" && len(cells[j]) > 10 {
				cells[j] = cells[j][:10]
			}
		}
		lines[i] = strings.Join(cells, " ")
	}
	return lines
}

func wantLines(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got %s\nwant %s", what, strings.Join(got, "\n     "), strings.Join(want, "\n     "))
	}
}

func TestMapping_Example(t *testing.T) {
	columns := []string{"category", "categoryIndex", "date", "ac1", "pl1", "_spec_any_order"}
	wantLines(t, "mapping", mapped(t, versionsCSV, versionsMapping, columns...),
		"Nord 2 2026-01-01 120 110 categoryindex",
		"Süd 1 2026-01-01 null 50 categoryindex",
		"West 3 2026-01-01 null null categoryindex",
	)
	wantLines(t, "with where", mapped(t, versionsCSV, versionsMapping+"  where: { Version: [Ist, Plan] }\n", columns...),
		"Nord 2 2026-01-01 120 110 categoryindex",
		"Süd 1 2026-01-01 null 50 categoryindex",
	)
}

// One slot with each form of a where, over the numbers of the rows it takes.
func TestMapping_WhereForms(t *testing.T) {
	const csv = `n,Text,Zahl,Tag,Ja
1,0400,5,2026-01-31,true
2,400,40000,2026-02-01,false
4,4999,4999,2026-03-01,
8,,,,true
16,it's,-1,2025-12-31,false
`
	for where, want := range map[string]string{
		"Text: 0400":                                "1",
		"Text: 400":                                 "2",
		"Text: it's":                                "16",
		"Text: [0400, it's]":                        "17",
		"Text: [0400, null]":                        "9",
		"Text: null":                                "8",
		"Text: { not: 0400 }":                       "30",
		"Text: { not: [0400, it's] }":               "14",
		"Text: { not: [0400, ~] }":                  "22",
		"Text: { not: null }":                       "23",
		"Text: { from: 400 }":                       "7",
		"Text: { to: 400 }":                         "3",
		"Text: { from: 0400, to: z }":               "23",
		"Text: nobody":                              "null",
		"Zahl: 5.0":                                 "1",
		"Zahl: '40000'":                             "2",
		"Zahl: { from: 4999 }":                      "6",
		"Zahl: { from: -1, to: '5' }":               "17",
		"Zahl: { not: [5, -1] }":                    "14",
		"Zahl: null":                                "8",
		"Tag: 2026-01-31":                           "1",
		"Tag: [2026-01-31, null]":                   "9",
		"Tag: { from: 2026-01-31, to: 2026-02-01 }": "3",
		"Tag: { to: '2025-12-31' }":                 "16",
		"Tag: { not: 2026-01-31 }":                  "30",
		"Ja: true":                                  "9",
		"Ja: { not: true }":                         "22",
		"Ja: null":                                  "4",
		"Zahl: { from: 1 }, Ja: false":              "2",
	} {
		wantLines(t, where, mapped(t, csv, "  source: sales_csv\n  mapping: { ac1: { column: n, where: { "+where+" } } }\n", "ac1"), want)
		// Next to the mapping, the same condition takes the rows out.
		wantLines(t, where, mapped(t, csv, "  source: sales_csv\n  where: { "+where+" }\n  mapping: { ac1: n }\n", "ac1"), want)
	}
}

func TestMapping_Date(t *testing.T) {
	for _, tt := range []struct{ csv, date, want string }{
		{"2026-01-31\n\n2026-02-28", "M", "2026-01-31|null|2026-02-28"},
		{"2026-01\n2026-02", "M", "2026-01-01|2026-02-01"},
		{"2026-01\n2026-02-28", "M", "2026-01-01|2026-02-28"},
		{"2026-01-31 23:30:00\n2026-02-01 00:00:00", "M", "2026-01-31|2026-02-01"},
		{"31-Jan-2026\n\n28-Feb-2026", "{ column: M, format: '%d-%b-%Y' }", "2026-01-31|null|2026-02-28"},
		{"20260131\n20260228", "{ column: M, format: '%Y%m%d' }", "2026-01-31|2026-02-28"},
		{"2026-01-31\n2026-05-31", "{ column: M, grain: quarter }", "2026-01-01|2026-04-01"},
		{"2026-01-31\n2026-05-31", "{ column: M, grain: week }", "2026-01-26|2026-05-25"},
		{"1\n02\n\n12", "{ column: M, year: 2026 }", "2026-01-01|2026-02-01|null|2026-12-01"},
		{"Januar\nMrz.\nDEC\nMai 26", "{ column: M, year: '2026' }", "2026-01-01|2026-03-01|2026-12-01|2026-05-01"},
		{"März;2025\n2;2026\n;2026\n3;", "{ column: M, year: J }", "2025-03-01|2026-02-01|null"},
		{"März;2025\n5;2026", "{ column: M, year: J, grain: year }", "2025-01-01|2026-01-01"},
	} {
		csv := "M\n" + tt.csv + "\n"
		if strings.Contains(tt.date, "J") {
			csv = "M;J\n" + tt.csv + "\n"
		}
		workdir, docs := mappingProject(t, strings.ReplaceAll(csv, "\n\n", "\n\"\"\n"), "  source: sales_csv\n  mapping: { date: "+tt.date+", _n: { value: x } }\n")
		rows, _ := executeRows(t, workdir, docs)
		wantLines(t, tt.csv+" "+tt.date, rowLines(t, rows, "date"), strings.Split(tt.want, "|")...)
	}
	for _, tt := range []struct{ cell, date string }{
		{"31.13.2026", "M"}, {"Januar", "M"}, {"2026", "M"}, {"2026-13", "M"}, {"2026-02-30", "M"},
		{"2026-01-31x", "{ column: M, format: '%Y-%m-%d' }"}, {"13", "{ column: M, year: 2026 }"}, {"1.5", "{ column: M, year: 2026 }"},
		{"Janvier", "{ column: M, year: 2026 }"}, {"Mai 25", "{ column: M, year: 2026 }"},
	} {
		workdir, docs := mappingProject(t, "M,n\n2026-01-31,1\n\"\",1\n"+tt.cell+",1\n", "  source: sales_csv\n  where: { M: "+yamlText(tt.cell)+" }\n  mapping: { date: "+tt.date+", ac1: n }\n")
		_, _, err := Execute(context.Background(), workdir, docs, nil)
		if err == nil || !strings.Contains(err.Error(), `the column "M" has a cell that is no date: "`+tt.cell+`"`) {
			t.Errorf("%s %s: error %v", tt.cell, tt.date, err)
		}
	}
}

func TestMapping_Dimensions(t *testing.T) {
	const source = `
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: { name: rows }
spec:
  type: inline
  content:
    - { A: b, B: "", N: 3, I: 7 }
    - { A: a, B: x, N: 3, I: 5 }
    - { A: "", B: y, N: null, I: 6 }
    - { A: null, B: y, N: 1, I: 6 }
    - { A: b, B: x, N: 1, I: 7 }
`
	run := func(t *testing.T, mapping string, columns ...string) ([]map[string]any, []string) {
		t.Helper()
		workdir, docs := mappingProject(t, "a\n1\n", "  source: rows\n  mapping: { "+mapping+" }\n", source)
		rows, _ := executeRows(t, workdir, docs)
		return rows, rowLines(t, rows, columns...)
	}
	_, got := run(t, "category: A, ac1: N", "category", "categoryIndex", "ac1")
	wantLines(t, "first appearance", got, "b 1 4", "a 2 3", "null null 1")

	// One number per value over the whole DataSet, and not per group.
	_, got = run(t, "rowGroup: B, category: A, ac1: N", "rowGroup", "rowGroupIndex", "category", "categoryIndex", "ac1")
	wantLines(t, "two dimensions", got, "null null b 1 3", "x 1 a 2 3", "y 2 null null 1", "x 1 b 1 1")

	// c is not in the data and keeps its number.
	rows, got := run(t, "subCategory: { column: A, order: [c, a] }, ac1: N", "subCategory", "subCategoryIndex")
	wantLines(t, "order", got, "b 3", "a 2", "null null")
	if _, ok := rows[0][orderDefaultColumn]; ok {
		t.Error("only the order of category sorts the components")
	}

	_, got = run(t, "category: A, categoryIndex: I, ac1: N", "category", "categoryIndex", "ac1")
	wantLines(t, "index by hand", got, "b 7 4", "a 5 3", "null 6 1")

	rows, got = run(t, "setname: { column: A, order: [a, b] }, category: { value: Umsatz }, operation: { value: '-' }, _b: B, ac1: N", "setname", "setnameIndex", "category", "categoryIndex", "operation", "_b")
	wantLines(t, "setname", got, "b 2 Umsatz 1 - null", "a 1 Umsatz 1 - x", "null null Umsatz 1 - y", "b 2 Umsatz 1 - x")
	if len(rows[0]) != 7 {
		t.Errorf("columns %v", rows[0])
	}
	rows, _ = run(t, "setname: A, ac1: N", "setname")
	if _, ok := rows[0]["setnameIndex"]; ok {
		t.Error("setname has an index only with an order")
	}
}

// DuckDB does not tell A from a in the name of a column.
func TestMapping_UpperAndLowerCase(t *testing.T) {
	wantLines(t, "source", mapped(t, versionsCSV, "  source: sales_csv\n  mapping: { category: REGION, ac1: { column: umsatz, where: { region: Nord, Region: Nord } } }\n  where: { version: Ist }\n", "category", "ac1"), "Nord 120")

	workdir, docs := mappingProject(t, versionsCSV, "  source: sales_csv\n  mapping: { category: { column: Region, order: [Nord] }, _Spec_Any_Order: { value: category }, ac1: Umsatz }\n")
	rows, _ := executeRows(t, workdir, docs)
	if len(rows[0]) != 4 || rows[0]["_Spec_Any_Order"] != "category" {
		t.Errorf("row %v", rows[0])
	}
}

func TestMapping_Slots(t *testing.T) {
	const csv = `K,Typ,Betrag
a,Erlös,-100.5
a,Aufwand,40
b,,
b,Erlös,0
c,Aufwand,
`
	got := mapped(t, csv, `  source: sales_csv
  mapping:
    category: K
    ac1: Betrag
    ac2: { column: Betrag, negate: true }
    ac3: { column: Betrag, negate: { Typ: Erlös } }
    ac4: { column: Betrag, negate: { Typ: { not: Erlös } } }
    pl1: { count: true }
    pl2: { count: true, where: { Typ: Erlös } }
    pl3: { count: true, where: { Typ: null } }
`, "category", "ac1", "ac2", "ac3", "ac4", "pl1", "pl2", "pl3")
	wantLines(t, "slots", got,
		"a -60.5 60.5 140.5 -140.5 2 1 null",
		"b 0 0 0 0 2 1 1",
		"c null null null null 1 null null",
	)
	// 0.1 + 0.2 is 0.3 and not 0.30000000000000004.
	wantLines(t, "sum", mapped(t, "n\n0.1\n0.2\n", "  source: sales_csv\n  mapping: { ac1: n }\n", "ac1"), "0.3")

	workdir, docs := mappingProject(t, "K,Betrag\na,1\na,zwei\nb,x\n", "  source: sales_csv\n  mapping: { ac1: Betrag }\n")
	if _, _, err := Execute(context.Background(), workdir, docs, nil); err == nil || !strings.Contains(err.Error(), "zwei") {
		t.Errorf("text in a number column: %v", err)
	}
	// Only the rows that the slot takes must have a number.
	wantLines(t, "text in another row", mapped(t, "K,Betrag\na,1\nb,x\n", "  source: sales_csv\n  mapping: { ac1: { column: Betrag, where: { K: a } } }\n", "ac1"), "1")
}

// Names of the source, of its columns and of the targets can be the names that
// the SQL has for its own steps.
func TestMapping_Names(t *testing.T) {
	row := map[string]any{
		"_bino_row": 1, "_BINO_ROW_category": 2, "_bino_s": "s", "_bino_t": "tt", "category": "wrong", "Category 2": "right",
		"date": "2026-01-31", "ac1": 5, `q"uo'te`: "x", "a;b--": "y", "2024": 7,
	}
	content, err := json.Marshal([]any{row})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"_bino_s", "_bino_t", "_bino_m", "_bino_g", "_bino_f", "category", "ac1", "rows"} {
		source := fmt.Sprintf("apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: %s }\nspec: { type: inline, content: %s }\n", name, content)
		workdir, docs := mappingProject(t, "a\n1\n", "  source: "+name+`
  where: { ac1: 5 }
  mapping:
    category: { column: "Category 2" }
    rowGroup: category
    date: date
    subCategory: _bino_s
    columnGroup: _bino_t
    _bino_row: _bino_row
    _bino_row_category: _BINO_ROW_category
    _q: "q\"uo'te"
    '_x"; --': a;b--
    ac1: { column: ac1, where: { _bino_row: 1, category: wrong } }
    ac2: 2024
`, source)
		rows, _ := executeRows(t, workdir, docs)
		wantLines(t, name, rowLines(t, rows, "category", "categoryIndex", "rowGroup", "date", "subCategory", "columnGroup", "_bino_row", "_bino_row_category", "_q", "_x\"; --", "ac1", "ac2"),
			"right 1 wrong 2026-01-31 s tt 1 2 x y 5 7")

		for _, missing := range []string{name + "x", "_bino_z"} {
			workdir, docs := mappingProject(t, "a\n1\n", "  source: "+name+"\n  mapping: { category: "+missing+" }\n", source)
			if _, _, err := Execute(context.Background(), workdir, docs, nil); err == nil || !strings.Contains(err.Error(), missing) {
				t.Errorf("%s: unknown column %s: %v", name, missing, err)
			}
		}
	}
	// A column that is missing is no reference to the whole row.
	workdir, docs := mappingProject(t, "a\n1\n", "  source: sales_csv\n  mapping: { category: sales_csv }\n")
	if _, _, err := Execute(context.Background(), workdir, docs, nil); err == nil {
		t.Error("the source has no column sales_csv")
	}
}

// twoYearsCSV has the months of 2025 and 2026 for B, A and C. Each value is
// 100 times the year since 2024, plus the month.
func twoYearsCSV(regions ...string) string {
	var b strings.Builder
	b.WriteString("Region,Monat,Version,Umsatz\n")
	for i := range 24 {
		for _, region := range regions {
			day, value := monthEnd(2025, i).Format(time.DateOnly), 100*(i/12+1)+i%12+1
			fmt.Fprintf(&b, "%s,%s,Ist,%d\n%s,%s,Plan,1\n", region, day, value, region, day)
		}
	}
	return b.String()
}

const twoYearsSpec = `  mapping:
    category: { column: Region, order: [A, X] }
    date: { column: Monat, grain: month }
    ac1: { column: Umsatz, where: { Version: Ist } }
    pl1: { column: Umsatz, where: { Version: Plan } }
`

func TestMapping_WithTheOtherSteps(t *testing.T) {
	csv := twoYearsCSV("B", "A", "C")
	const derive = "  derive:\n    pp1: { from: ac1, shift: 1 year, grain: month }\n    ac2: { from: ac1, cumulate: year, grain: month }\n"
	sorted := func(lines []string) []string { return slices.Sorted(slices.Values(lines)) } // derive changes the order
	wantLines(t, "derive, period and constants", sorted(mapped(t, csv, "  source: sales_csv\n"+twoYearsSpec+derive+"  period: latest month\n  constants: { unit: kEUR }\n",
		"category", "categoryIndex", "date", "ac1", "pp1", "ac2", "pl1", "_unit", "_spec_any_order")),
		"A 1 2026-12-01 212 112 2478 1 kEUR categoryindex",
		"B 3 2026-12-01 212 112 2478 1 kEUR categoryindex",
		"C 4 2026-12-01 212 112 2478 1 kEUR categoryindex",
	)
	wantLines(t, "periods", mapped(t, csv, "  source: sales_csv\n  where: { Region: A }\n"+twoYearsSpec+"  periods: { Q1: 2026-Q1, Dez: 2026-12 }\n", "setname", "date", "ac1"),
		"Dez 2026-12-01 212", "Q1 2026-01-01 201", "Q1 2026-02-01 202", "Q1 2026-03-01 203")

	// A constant wins over the order of the mapping, without a message.
	wantLines(t, "constant", mapped(t, csv, "  source: sales_csv\n  where: { Monat: 2026-12-31 }\n"+twoYearsSpec+"  constants: { spec: { any: { order: ac1 } } }\n", orderDefaultColumn), "ac1", "ac1", "ac1")
	wantLines(t, "default by hand", mapped(t, csv, "  source: sales_csv\n  where: { Monat: 2026-12-31 }\n"+twoYearsSpec+"    _spec_any_order: { value: ac1 }\n", orderDefaultColumn), "ac1", "ac1", "ac1")

	// The prior year of the file is right, and then not.
	prior := strings.ReplaceAll(csv, ",Umsatz\n", ",Umsatz,Vorjahr\n")
	lines := strings.Split(strings.TrimSpace(prior), "\n")
	for i, line := range lines[1:] {
		lines[i+1] = line + ","
		if strings.Contains(line, ",2026-") && strings.Contains(line, ",Ist,2") {
			lines[i+1] = line + "," + strings.Replace(line[strings.LastIndex(line, ",")+1:], "2", "1", 1)
		}
	}
	asserted := "  source: sales_csv\n" + twoYearsSpec + "    pp1: Vorjahr\n  assert:\n    pp1: { from: ac1, shift: 1 year, grain: month }\n  period: 2026-12\n"
	wantLines(t, "assert", mapped(t, strings.Join(lines, "\n")+"\n", asserted, "category", "ac1", "pp1"), "B 212 112", "A 212 112", "C 212 112")
	lines[len(lines)-2] = strings.Replace(lines[len(lines)-2], ",112", ",113", 1)
	workdir, docs := mappingProject(t, strings.Join(lines, "\n")+"\n", asserted)
	if _, _, err := Execute(context.Background(), workdir, docs, nil); err == nil || !strings.Contains(err.Error(), "assert pp1") {
		t.Errorf("assert: %v", err)
	}
}

// The layers of derive read the rows of the mapping more than once. Each
// category keeps its number, also when the source gives another order each time.
func TestMapping_ReadsTheSourceOnce(t *testing.T) {
	ctx := context.Background()
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	path := filepath.Join(t.TempDir(), "a.csv")
	writeTestFile(t, filepath.Dir(path), "a.csv", twoYearsCSV("B", "A", "C", "D", "E", "F", "G", "H"))
	if _, err := s.DB().ExecContext(ctx, "CREATE VIEW shuffled AS SELECT * FROM read_csv("+sqlText(path)+") ORDER BY random()"); err != nil {
		t.Fatal(err)
	}
	mapping := map[string]any{
		"category": "Region", "date": "Monat",
		"ac1": map[string]any{"column": "Umsatz", "where": map[string]any{"Version": "Ist"}},
	}
	derive := map[string]any{
		"pp1": map[string]any{"from": "ac1", "shift": "1 year", "grain": "month"},
		"ac2": map[string]any{"from": "ac1", "cumulate": "year", "grain": "month"},
		"pp2": map[string]any{"from": "ac2", "shift": "1 year", "grain": "month"},
	}
	check := func(spec map[string]any, want int) {
		t.Helper()
		c := compileDoc(t, "sales", spec, "")
		if _, err := RunRowsSetup(ctx, s, &c); err != nil {
			t.Fatal(err)
		}
		if err := CheckDeclarations(ctx, s, c); err != nil {
			t.Fatal(err)
		}
		// Each read of the base view gives a category the same number.
		var differ int
		if err := s.DB().QueryRowContext(ctx, `SELECT count(*) FROM (FROM "_bino_ds_sales" EXCEPT FROM "_bino_ds_sales")`).Scan(&differ); err != nil {
			t.Fatal(err)
		}
		if differ != 0 {
			t.Errorf("%d rows are not in a second read", differ)
		}
		var rows, pairs, prior int
		if err := s.DB().QueryRowContext(ctx, "SELECT count(*), count(DISTINCT (category, categoryIndex)), count(pp1 + pp2) FROM ("+c.Query+") WHERE year(date) = 2026").Scan(&rows, &pairs, &prior); err != nil {
			t.Fatal(err)
		}
		if rows != 12*want || pairs != want || prior != 12*want {
			t.Errorf("%d rows, %d categories with a number, %d prior years, want %d categories", rows, pairs, prior, want)
		}
	}
	check(map[string]any{"source": "shuffled", "mapping": mapping, "derive": derive}, 8)
	// The setup runs again in the same session, with another DataSet of the name.
	check(map[string]any{"source": "shuffled", "mapping": mapping, "derive": derive, "where": map[string]any{"Region": []any{"A", "B"}}}, 2)
	check(map[string]any{"query": `SELECT Region AS category, 1 AS categoryIndex, Monat AS "date", Umsatz AS ac1 FROM shuffled WHERE Version = 'Ist'`, "derive": derive}, 8)
	check(map[string]any{"source": "shuffled", "mapping": mapping, "derive": derive}, 8)
}

// A session of serve or of the preview runs for long, and an inline DataSet has
// another name for each value of a request. So its rows must not stay.
func TestMapping_LeavesNoTable(t *testing.T) {
	ctx := context.Background()
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	for _, tt := range []struct{ steps, fault string }{
		{"  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n", ""},
		{"  period: latest month\n", ""},
		{"  period: 2031\n", "has no rows"},
		{"  assert: { pp2: { from: ac1, shift: 1 month, grain: month } }\n", "assert pp2"},
	} {
		workdir, docs := mappingProject(t, "M;N\n2026-01;1\n2026-02;2\n", "  source: sales_csv\n  mapping: { date: M, ac1: N, pp2: N }\n"+tt.steps)
		_, _, err := Execute(ctx, workdir, docs, &ExecuteOptions{Session: s, NoCache: true})
		if tt.fault == "" && err != nil || tt.fault != "" && (err == nil || !strings.Contains(err.Error(), tt.fault)) {
			t.Errorf("%serror %v, want %q", tt.steps, err, tt.fault)
		}
		var tables int
		if err := s.DB().QueryRowContext(ctx, "SELECT count(*) FROM duckdb_tables() WHERE starts_with(table_name, '"+ViewPrefix+"')").Scan(&tables); err != nil {
			t.Fatal(err)
		}
		if tables != 0 {
			t.Errorf("%s%d tables are left", tt.steps, tables)
		}
	}
}

// The rows of a file are in the order of the file, so the first appearance is
// the same in each read.
func TestMapping_FileSources(t *testing.T) {
	// More rows than one thread reads, each region twice per month.
	regions := make([]string, 700)
	for i := range regions {
		regions[i] = fmt.Sprintf("R%d", i*7919%700)
	}
	csv := twoYearsCSV(regions...)
	lines := strings.SplitAfter(csv, "\n")
	spec := "  source: rows\n  mapping:\n    category: Region\n    date: Monat\n    ac1: { column: Umsatz, where: { Version: Ist } }\n" +
		"  derive:\n    pp1: { from: ac1, shift: 1 year, grain: month }\n  period: latest month\n"
	source := "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: rows }\nspec: "
	check := func(t *testing.T, workdir string) {
		t.Helper()
		writeTestFile(t, workdir, "dataset.yaml", datasetYAML(spec))
		docs, err := config.LoadDir(context.Background(), workdir)
		if err != nil {
			t.Fatal(err)
		}
		rows, _ := executeRows(t, workdir, docs)
		if len(rows) != len(regions) {
			t.Fatalf("%d rows, want %d", len(rows), len(regions))
		}
		for _, row := range rows {
			if i, _ := row["categoryIndex"].(float64); i < 1 || row["category"] != regions[int(i)-1] || row["ac1"] != 212.0 || row["pp1"] != 112.0 {
				t.Fatalf("row %v, want the number of its first appearance", row)
			}
		}
	}
	t.Run("folder", func(t *testing.T) {
		workdir := t.TempDir()
		if err := os.Mkdir(filepath.Join(workdir, "data"), 0o755); err != nil {
			t.Fatal(err)
		}
		for i := range 6 {
			part := lines[1+i*(len(lines)-1)/6 : 1+(i+1)*(len(lines)-1)/6]
			writeTestFile(t, filepath.Join(workdir, "data"), fmt.Sprintf("%d.csv", i), lines[0]+strings.Join(part, ""))
		}
		writeTestFile(t, workdir, "source.yaml", source+"{ type: csv, path: ./data }\n")
		check(t, workdir)
	})
	t.Run("inline", func(t *testing.T) {
		workdir := t.TempDir()
		content := make([]map[string]any, 0, len(lines))
		for _, line := range lines[1 : len(lines)-1] {
			cells := strings.Split(strings.TrimSpace(line), ",")
			content = append(content, map[string]any{"Region": cells[0], "Monat": cells[1], "Version": cells[2], "Umsatz": cells[3]})
		}
		raw, err := json.Marshal(content)
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, workdir, "source.yaml", source+"{ type: inline, content: "+string(raw)+" }\n")
		check(t, workdir)
	})
	t.Run("excel", func(t *testing.T) {
		workdir := t.TempDir()
		writeTestFile(t, workdir, "all.csv", csv)
		opts, err := duckdb.DefaultOptions()
		if err != nil {
			t.Skip("duckdb options:", err)
		}
		s, err := duckdb.OpenSession(context.Background(), opts)
		if err != nil {
			t.Skip("open session:", err)
		}
		defer s.Close()
		if err := s.InstallAndLoadExtensions(context.Background(), []string{"excel"}); err != nil {
			t.Skip("excel extension unavailable:", err)
		}
		if _, err := s.DB().ExecContext(context.Background(), "COPY (FROM read_csv("+sqlText(filepath.Join(workdir, "all.csv"))+")) TO "+sqlText(filepath.Join(workdir, "all.xlsx"))+" (FORMAT xlsx, HEADER true)"); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, workdir, "source.yaml", source+"{ type: excel, path: ./all.xlsx }\n")
		check(t, workdir)
	})
}

// Whatever a request sends into a condition, it is one value.
func TestMapping_ValuesAreNoSQL(t *testing.T) {
	ctx := context.Background()
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	attacks := []string{`x' OR '1'='1`, `x'; DROP TABLE t; --`, `x"; DROP TABLE t; --`, "x */ OR true /*", `x\' OR true --`, "x\n--", "$1", "?", "{X}", "x'||error('no')||'"}
	if _, err := s.DB().ExecContext(ctx, "CREATE TABLE t AS SELECT 'x' AS k, 1 AS n"); err != nil {
		t.Fatal(err)
	}
	for _, attack := range attacks {
		if _, err := s.DB().ExecContext(ctx, "INSERT INTO t VALUES ($1, 100)", attack); err != nil {
			t.Fatal(err)
		}
		for form, want := range map[string]struct {
			condition any
			hits      bool
		}{
			"value":       {attack, true},
			"list":        {[]any{"nobody", attack}, true},
			"range":       {map[string]any{"from": attack, "to": attack}, true},
			"not":         {map[string]any{"not": attack}, false},
			"not in list": {map[string]any{"not": []any{attack, nil}}, false},
		} {
			for place, spec := range map[string]map[string]any{
				"slot":   {"source": "t", "mapping": map[string]any{"ac1": map[string]any{"column": "n", "where": map[string]any{"k": want.condition}}}},
				"where":  {"source": "t", "mapping": map[string]any{"ac1": "n"}, "where": map[string]any{"k": want.condition}},
				"negate": {"source": "t", "mapping": map[string]any{"ac1": map[string]any{"column": "n", "negate": map[string]any{"k": want.condition}}}},
			} {
				c := compileDoc(t, "sales", spec, "")
				if _, err := CheckMapping(ctx, s, c); err != nil {
					t.Errorf("%s as %s in %s: check: %v", attack, form, place, err)
				}
				var got float64
				if err := s.DB().QueryRowContext(ctx, c.Query).Scan(&got); err != nil {
					t.Fatalf("%s as %s in %s: %v", attack, form, place, err)
				}
				expect := map[bool]float64{true: 100, false: 1}[want.hits]
				if place == "negate" {
					expect = 101 - 2*expect
				}
				if got != expect {
					t.Errorf("%s as %s in %s: %v, want %v", attack, form, place, got, expect)
				}
			}
		}
		if _, err := s.DB().ExecContext(ctx, "DELETE FROM t WHERE n = 100"); err != nil {
			t.Fatal(err)
		}
	}
	for name, spec := range map[string]map[string]any{
		"column": {"source": "t", "mapping": map[string]any{"ac1": `n" FROM t; DROP TABLE t; --`}},
		"format": {"source": "t", "mapping": map[string]any{"date": map[string]any{"column": "k", "format": "%Y'); DROP TABLE t; --"}}},
	} {
		c := compileDoc(t, "sales", spec, "")
		if _, err := CheckMapping(ctx, s, c); err == nil {
			t.Errorf("%s: the check has no error", name)
		}
		if _, err := s.DB().ExecContext(ctx, c.Query); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	var n int
	if err := s.DB().QueryRowContext(ctx, "SELECT count(*) FROM t").Scan(&n); err != nil || n != 1 {
		t.Errorf("the table has %d rows, %v", n, err)
	}
	if err := compileErr(t, map[string]any{"source": "t", "mapping": map[string]any{"ac1": "n"}, "where": map[string]any{"k": "a\x00b"}}); !strings.Contains(err.Error(), "NUL") {
		t.Errorf("NUL character: %v", err)
	}
}

// The queries that look for the reason of an error quote the names too.
func TestMapping_NamesInChecksAreNoSQL(t *testing.T) {
	ctx := context.Background()
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := s.DB().ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE TABLE victim AS SELECT 1 AS n")
	for _, attack := range []string{
		`x" FROM victim; DROP TABLE victim; --`, `x") AS t; DROP TABLE victim; --`, `x'); DROP TABLE victim; --`,
		`x' || error('run') || '`, `x" || error('run') || "`, "$1", "%[2]s %d", "x */ --", "x\n--",
	} {
		exec("CREATE OR REPLACE TABLE " + quoteIdent(attack) + " (" + quoteIdent(attack) + " VARCHAR, n INTEGER)")
		exec("INSERT INTO "+quoteIdent(attack)+" VALUES ('05.01.2026', 1), ('no day', 2), ($1, 3)", attack)
		for spec, want := range map[string]struct {
			mapping map[string]any
			message string
		}{
			"no number":   {map[string]any{"ac1": attack}, "no number"},
			"no day":      {map[string]any{"date": attack, "ac1": "n"}, "no date"},
			"wrong form":  {map[string]any{"date": map[string]any{"column": attack, "format": "%Y/%m/%d"}, "ac1": "n"}, "no date"},
			"no column":   {map[string]any{"ac1": attack + "y"}, "has no column"},
			"no value":    {map[string]any{"ac1": map[string]any{"column": "n", "where": map[string]any{attack: attack + "y"}}}, ""},
			"no slot":     {map[string]any{"ac1": map[string]any{"column": "n", "where": map[string]any{attack: attack}}}, ""},
			"right order": {map[string]any{"category": map[string]any{"column": attack, "order": []any{attack}}, "ac1": "n"}, ""},
		} {
			notes, err := CheckMapping(ctx, s, compileDoc(t, "sales", map[string]any{"source": attack, "mapping": want.mapping}, ""))
			text := fmt.Sprint(err, notes)
			if (err != nil) != (want.message != "") || !strings.Contains(text, want.message) || strings.Contains(text, "Error: run") || strings.Contains(text, "Parser Error") {
				t.Errorf("%s with %s: %s", spec, attack, text)
			}
		}
		var n int
		if err := s.DB().QueryRowContext(ctx, "SELECT count(*) FROM victim").Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: victim has %d rows, %v", attack, n, err)
		}
	}
}

// An inline DataSet of a component can have a mapping, and an inline source too.
func TestMapping_InlineDataSet(t *testing.T) {
	workdir := t.TempDir()
	writeTestFile(t, workdir, "sales.csv", versionsCSV)
	writeTestFile(t, workdir, "table.yaml", `apiVersion: bino.bi/v1alpha1
kind: Table
metadata: { name: t }
spec:
  dataset:
    source: { type: csv, path: ./sales.csv, delimiter: ";", columns: { Konto: VARCHAR } }
    where: { Konto: [0400, 0500] }
    mapping:
      category: { column: Region, order: [Süd, Nord] }
      ac1: { column: Umsatz, where: { Version: Ist } }
      pl1: { column: Umsatz, where: { Version: Plan } }
`)
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	rows, warnings := executeRows(t, workdir, docs)
	if len(warnings) > 0 {
		t.Errorf("warnings %v", warnings)
	}
	// The Plan row of Nord has the account 400, which is another text.
	wantLines(t, "inline", rowLines(t, rows, "category", "categoryIndex", "ac1", "pl1"), "Nord 2 120 null", "Süd 1 null 50")
}

// The sample data of a new project gives the same rows with a mapping and with
// SQL.
func TestMapping_AsTheSelectOfTheSampleProject(t *testing.T) {
	csv, err := os.ReadFile(filepath.Join("..", "..", "template", "builtin", "standard", "template", "resources", "data", "new_cities.csv"))
	if err != nil {
		t.Fatal(err)
	}
	columns := []string{"category", "categoryIndex", "operation", "pp1", "ac1", "pl1"}
	run := func(spec string) []string {
		lines := mapped(t, string(csv), spec, columns...)
		slices.Sort(lines)
		return lines
	}
	byHand := run(`  query: |
    SELECT category, categoryIndex, operation, SUM(pp1) AS pp1, SUM(ac1) AS ac1,
      SUM(pl1) FILTER (WHERE rowGroup = 'Spain') AS pl1
    FROM sales_csv
    WHERE date = (SELECT max(date) FROM sales_csv)
    GROUP BY category, categoryIndex, operation
  dependencies: [sales_csv]
`)
	if len(byHand) < 5 {
		t.Fatalf("the sample has only %d rows", len(byHand))
	}
	wantLines(t, "sample", run(`  source: sales_csv
  where: { date: "2026-10-31T00:00:00+01:00" }
  mapping:
    category: category
    categoryIndex: categoryIndex
    operation: operation
    pp1: pp1
    ac1: ac1
    pl1: { column: pl1, where: { rowGroup: Spain } }
`), byHand...)
}

// Every column that Bino knows can be a target.
func TestMapping_AllColumns(t *testing.T) {
	mapping := map[string]any{}
	for _, c := range StandardColumns() {
		mapping[c.Name] = "x"
	}
	c := compileDoc(t, "sales", map[string]any{"source": "t", "mapping": mapping}, "")
	for _, column := range StandardColumns() {
		if !strings.Contains(c.Query, ` AS "`+column.Name+`"`) {
			t.Errorf("%s is not in the SQL", column.Name)
		}
	}
}

// A mapping reads its source, and no name that only is a value in it.
func TestMapping_ReadsSource(t *testing.T) {
	raw := json.RawMessage(`{"spec": {"source": "sales_csv", "mapping": {"ac1": {"column": "N", "where": {"K": "plan_csv"}}}}}`)
	doc := config.Document{Kind: "DataSet", Name: "sales", File: "ds.yaml", Raw: raw}
	if !ReadsSource(doc, "sales_csv") || ReadsSource(doc, "plan_csv") {
		t.Errorf("reads sales_csv %v, plan_csv %v", ReadsSource(doc, "sales_csv"), ReadsSource(doc, "plan_csv"))
	}
}

// A changed mapping, a changed where and a changed source each run the DataSet
// again. The same DataSet comes from the cache.
func TestMapping_Cache(t *testing.T) {
	workdir := t.TempDir()
	writeTestFile(t, workdir, "source.yaml", salesSource)
	run := func(csv, spec string, wantCached bool, want string) {
		t.Helper()
		writeTestFile(t, workdir, "sales.csv", csv)
		writeTestFile(t, workdir, "dataset.yaml", datasetYAML(spec))
		docs, err := config.LoadDir(context.Background(), workdir)
		if err != nil {
			t.Fatal(err)
		}
		results, _, err := Execute(context.Background(), workdir, docs, nil)
		if err != nil {
			t.Fatal(err)
		}
		if results[0].Cached != wantCached || string(results[0].Data) != want {
			t.Errorf("%s: cached %v, rows %s, want %v and %s", spec, results[0].Cached, results[0].Data, wantCached, want)
		}
	}
	const csv = "K;N\na;1\nb;2\n"
	run(csv, "  source: sales_csv\n  mapping: { ac1: N }\n", false, `[{"ac1":3}]`)
	run(csv, "  source: sales_csv\n  mapping: { ac1: N }\n", true, `[{"ac1":3}]`)
	run(csv, "  source: sales_csv\n  where: { K: b }\n  mapping: { ac1: N }\n", false, `[{"ac1":2}]`)
	run(csv, "  source: sales_csv\n  mapping: { ac1: { column: N, negate: true } }\n", false, `[{"ac1":-3}]`)
	run(csv+"c;4\n", "  source: sales_csv\n  mapping: { ac1: N }\n", false, `[{"ac1":7}]`)
}
