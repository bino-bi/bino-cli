package dataset

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	reportspec "bino.bi/bino/internal/report/spec"
)

// faultOf runs the DataSet and returns its error and the field it is about.
func faultOf(t *testing.T, csv, spec string) (message, path string) {
	t.Helper()
	workdir, docs := mappingProject(t, csv, spec)
	_, _, err := Execute(context.Background(), workdir, docs, nil)
	if err == nil {
		t.Errorf("no error for %s", spec)
		return "", ""
	}
	var fault reportspec.MappingError
	if !errors.As(err, &fault) {
		t.Errorf("not a fault of the mapping: %v", err)
	}
	if strings.Contains(err.Error(), "_bino_") {
		t.Errorf("the error shows a name of the SQL: %v", err)
	}
	return err.Error(), fault.Path
}

func TestMappingCheck_Faults(t *testing.T) {
	const csv = `Region;Monat;Umsatz;Text;Zahl;Tag;Ja;Dezimal;J;Ärger;Tausender
Nord;2026-01;100;1;5;2026-01-31;true;1.25;2026;a;1.234.567
Süd;Januar;1.234,56;;7;2026-02-28;false;2.50;2026;a;
West;2026-03;x;3;9;2026-03-31;true;3.75;;a;
West;;;"";;;;;2026;a;
West;2026-05;y;3;9;2026-03-31;true;3.75;2026;a;1.000
`
	const derive = "\n  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }"
	for _, tt := range []struct{ mapping, path, want string }{
		// Names of columns.
		{"{ ac1: Umsaz }", "mapping.ac1.column", `the source "sales_csv" has no column "Umsaz", did you mean "Umsatz"?`},
		{"{ ac1: { column: Zahl, where: { region: Nord, Monatt: x } } }", "mapping.ac1.where.Monatt", `did you mean "Monat"?`},
		{"{ ac1: { column: Zahl, negate: { Txt: a } } }", "mapping.ac1.negate.Txt", `did you mean "Text"?`},
		{"{ ac1: Zahl, category: Kunde }", "mapping.category.column", `the source "sales_csv" has no column "Kunde". It has Region, Monat, Umsatz, Text, Zahl, Tag, Ja, Dezimal and 3 more`},
		{"{ ac1: Zahl, date: { column: Monat, year: Jahr } }", "mapping.date.year", `no column "Jahr"`},
		{"{ ac1: Zahl, category: ärger }", "mapping.category.column", `no column "ärger", did you mean "Ärger"?`},
		{"{ ac1: Zahl }\n  where: { Regio: Nord }", "where.Regio", `did you mean "Region"?`},
		// Cells that are no number.
		{"{ ac1: Umsatz }", "mapping.ac1.column", `the column "Umsatz" has a cell that is no number: "1.234,56" in data row 2, and 2 more. It looks like a German number: if "sales_csv" is a CSV file, set locale: de there`},
		{"{ ac1: { column: Umsatz, where: { Region: [Nord, West] } } }", "mapping.ac1.column", `is no number: "x" in data row 3, and 1 more`},
		{"{ ac1: Tausender }", "mapping.ac1.column", `is no number: "1.234.567" in data row 1. It looks like a German number`},
		{"{ ac1: Umsatz }\n  where: { Monat: 2026-05 }", "mapping.ac1.column", `is no number: "y" in data row 5`},
		{"{ ac1: Zahl, category: Region, categoryIndex: Text, rowGroup: Zahl, rowGroupIndex: Umsatz }", "mapping.rowGroupIndex.column", `is no number: "1.234,56"`},
		// Cells that are no date.
		{"{ ac1: Zahl, date: Monat }", "mapping.date.column", `the column "Monat" has a cell that is no date: "Januar" in data row 2. Write format when the cells have another form, or year when they are months`},
		{"{ ac1: Zahl, date: { column: Monat, format: '%d.%m.%Y' } }", "mapping.date.column", `is no date: "2026-01" in data row 1, and 3 more`},
		{"{ ac1: Zahl, date: { column: Monat, year: J } }", "mapping.date.column", `is no date: "2026-01" with the year "2026" in data row 1, and 1 more`},
		{"{ ac1: Zahl, date: { column: Monat, format: '%Q' } }", "mapping.date.format", `"%Q" is no date format`},
		// Values that no cell of the column can have.
		{"{ ac1: { column: Zahl, where: { Zahl: Ist } } }", "mapping.ac1.where.Zahl", `"Ist" does not fit the column "Zahl", which has the type BIGINT`},
		{"{ ac1: { column: Zahl, where: { Zahl: [5, 1.5] } } }", "mapping.ac1.where.Zahl", `"1.5" does not fit`},
		{"{ ac1: { column: Zahl, where: { Zahl: { not: '' } } } }", "mapping.ac1.where.Zahl", `"" does not fit the column "Zahl", which has the type BIGINT. Write null for an empty cell`},
		{"{ ac1: { column: Zahl, negate: { Ja: ja } } }", "mapping.ac1.negate.Ja", `"ja" does not fit the column "Ja", which has the type BOOLEAN`},
		{"{ ac1: Zahl }\n  where: { Tag: 31.01.2026 }", "where.Tag", `"31.01.2026" does not fit the column "Tag", which has the type DATE. Write a day as 2026-01-31`},
		{"{ ac1: Zahl }\n  where: { Tag: 2026 }", "where.Tag", `"2026" does not fit the column "Tag", which has the type DATE. Write { from: 2026-01-01, to: 2026-12-31 } for a year`},
		{"{ ac1: Zahl }\n  where: { Zahl: '> 100' }", "where.Zahl", `"> 100" does not fit the column "Zahl", which has the type BIGINT. A condition is no SQL: write { from: 100 } for 100 and more`},
		{"{ ac1: Zahl }\n  where: { Tag: '>= 2026-01-01' }", "where.Tag", `which has the type DATE. A condition is no SQL`},
		{"{ ac1: Zahl }\n  where: { Tag: { from: 2026-01-01, to: Ende } }", "where.Tag", `"Ende" does not fit`},
		{"{ ac1: Zahl }\n  where: { Tag: { from: 2026 } }", "where.Tag", `"2026" does not fit`},
		{"{ ac1: Zahl }\n  where: { Zahl: { from: a } }", "where.Zahl", `"a" does not fit`},
	} {
		for _, more := range []string{"", derive} {
			spec := "  source: sales_csv\n  mapping: " + tt.mapping + "\n"
			if more != "" {
				if strings.Contains(tt.mapping, "date:") {
					continue
				}
				spec = "  source: sales_csv\n  mapping: " + strings.Replace(tt.mapping, "{ ", "{ date: Tag, ", 1) + more + "\n"
			}
			message, path := faultOf(t, csv, spec)
			if !strings.Contains(message, tt.want) || !strings.HasPrefix(message, "dataset sales: dataset.yaml:") || !strings.Contains(message, ": check: "+strings.TrimSuffix(path, ".column")+": ") || path != tt.path {
				t.Errorf("%s\n got %s at %s\nwant %s at %s", spec, message, path, tt.want, tt.path)
			}
		}
	}
}

// The line of the field goes with the error, also for a DataSet in a component.
func TestMappingCheck_Line(t *testing.T) {
	place := func(workdir string, docs []config.Document) (string, int, int) {
		t.Helper()
		_, _, err := Execute(context.Background(), workdir, docs, nil)
		var at, next *config.SourceError
		for errors.As(err, &next) { // the last one is the field
			at, err = next, next.Err
		}
		if at == nil {
			t.Fatal("no place")
		}
		return filepath.Base(at.File), at.Line, at.Column
	}
	workdir, docs := mappingProject(t, versionsCSV, "  source: sales_csv\n  mapping:\n    category: Region\n    ac1:\n      column: Umsatz\n      where: { Menge: Ist }\n")
	dataset, err := os.ReadFile(filepath.Join(workdir, "dataset.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	before, _, _ := strings.Cut(string(dataset), "Menge")
	wantLine := strings.Count(before, "\n") + 1
	if file, line, col := place(workdir, docs); file != "dataset.yaml" || line != wantLine || col != 23 {
		t.Errorf("at %s:%d:%d, want line %d", file, line, col, wantLine)
	}

	workdir = t.TempDir()
	writeTestFile(t, workdir, "sales.csv", versionsCSV)
	writeTestFile(t, workdir, "source.yaml", salesSource)
	writeTestFile(t, workdir, "table.yaml", `apiVersion: bino.bi/v1alpha1
kind: Table
metadata: { name: t }
spec:
  dataset:
    source: sales_csv
    mapping:
      category: Region
      ac1: Umsaz
`)
	docs, err = config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	if file, line, col := place(workdir, docs); file != "table.yaml" || line != 9 || col != 7 {
		t.Errorf("at %s:%d:%d, want table.yaml:9:7", file, line, col)
	}
}

// wantPlace is the place of the first target in the DataSet of mappingProject.
func wantPlace(spec string) string {
	lines := strings.Split(datasetYAML(spec), "\n")
	i := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, "  mapping:") })
	if rest := strings.TrimPrefix(lines[i], "  mapping: "); rest != lines[i] {
		return fmt.Sprintf("%d:12", i+1)
	}
	return fmt.Sprintf("%d:5", i+2)
}

func TestMappingCheck_RowsInNoSlot(t *testing.T) {
	for _, tt := range []struct{ csv, spec, want string }{
		{versionsCSV, versionsMapping, "1 row with Version = Hochrechnung is in no slot. Give it a slot, or leave it out with where next to mapping"},
		{versionsCSV, versionsMapping + "  where: { Version: [Ist, Plan] }\n", ""},
		{"V;N\na;1\nb;2\nb;3\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: a } } }\n", "2 rows with V = b are in no slot. Give them a slot, or leave them out with where next to mapping"},
		{"V;N\n1.0;1\n8400.0;2\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: 1 } } }\n", "1 row with V = 8400 is in no slot. Give it a slot, or leave it out with where next to mapping"},
		// A slot without a where takes every row.
		{"V;N\na;1\nb;2\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: a } }, pl1: N }\n", ""},
		{"V;N\na;1\nb;2\n", "  source: sales_csv\n  mapping: { category: V }\n", ""},
		{"V;A;N\na;x;1\n;x;2\nb;;3\na;y;4\nb;;5\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: a, A: x } } }\n",
			"4 rows are in no slot: 2 with A empty and V = b, 1 with A = x and V empty, 1 with A = y and V = a. Give them a slot, or leave them out with where next to mapping"},
		{"V;N\na;1\na;1\na;1\nb;2\nb;2\nc;1\nd;1\ne;1\nf;1\ng;1\n", "  source: sales_csv\n  mapping: { ac1: { count: true, where: { V: x } } }\n",
			"10 rows are in no slot: 3 with V = a, 2 with V = b, 1 with V = c, 1 with V = d, 1 with V = e, and 2 with 2 other values. Give them a slot, or leave them out with where next to mapping"},
		// The sign rule takes no row.
		{"V;K;N\na;x;1\nb;y;2\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: a }, negate: { K: y } } }\n", "1 row with V = b is in no slot. Give it a slot, or leave it out with where next to mapping"},
	} {
		workdir, docs := mappingProject(t, tt.csv, tt.spec)
		// The second run reads the rows from the cache.
		for _, cached := range []bool{false, true} {
			results, warnings, err := Execute(context.Background(), workdir, docs, nil)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, w := range warnings {
				text, ok := strings.CutPrefix(w.Message, "dataset.yaml:"+wantPlace(tt.spec)+": ")
				if !ok {
					t.Errorf("no place in %s", w.Message)
				}
				got = append(got, text)
			}
			if results[0].Cached != cached || strings.Join(got, "|") != tt.want {
				t.Errorf("%scached %v: warnings %q, want %q", tt.spec, results[0].Cached, got, tt.want)
			}
		}
	}
}

// A where of the DataSet takes rows out, and that is what it is for. But one that
// takes nothing, or has a value that is nowhere, is a mistake most of the time.
func TestMappingCheck_Where(t *testing.T) {
	for _, tt := range []struct{ where, want string }{
		{"{ Version: [Ist, Plan, Hochrechnung] }", ""},
		{"{ Version: ist }", `where keeps none of the 5 rows|where: no row has Version = ist, did you mean "Ist"?`},
		{"{ Version: [Ist, plan, Hochrechnung] }", `where: no row has Version = plan, did you mean "Plan"?`},
		{"{ Version: '!= Plan' }", "where keeps none of the 5 rows|where: no row has Version = != Plan. A condition is no SQL: write { from: 100 } for 100 and more, { to: 100 } for 100 and less, and { not: Plan } for all but Plan"},
		{"{ Region: 'N%' }", "where keeps none of the 5 rows|where: no row has Region = N%"},
		{"{ Region: Nord, Version: Hochrechnung }", "where keeps none of the 5 rows"},
		{"{ Umsatz: { from: 1000 } }", "where keeps none of the 5 rows"},
		{"{ Umsatz: 101 }", "where keeps none of the 5 rows|where: no row has Umsatz = 101"},
		{"{ Version: { not: nobody } }", ""},
		{"{ Version: [Ist, k1, k2, k3, k4, k5, k6, k7] }", "where: no row has Version = k1|where: no row has Version = k2|where: no row has Version = k3|where: no row has Version = k4|where: no row has Version = k5|where: no row has 2 other values"},
		{"{ Konto: null }", ""},
	} {
		workdir, docs := mappingProject(t, versionsCSV, "  source: sales_csv\n  mapping: { ac1: Umsatz }\n  where: "+tt.where+"\n")
		for _, cached := range []bool{false, true} {
			results, warnings, err := Execute(context.Background(), workdir, docs, nil)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, w := range warnings {
				place, text, ok := strings.Cut(w.Message, ": ")
				if !ok || !strings.HasPrefix(place, "dataset.yaml:8:") {
					t.Errorf("no place in %s", w.Message)
				}
				got = append(got, text)
			}
			if results[0].Cached != cached || strings.Join(got, "|") != tt.want {
				t.Errorf("%s, cached %v:\n got %q\nwant %q", tt.where, results[0].Cached, got, tt.want)
			}
		}
	}
	if got := mapped(t, "Version;Umsatz\n", "  source: sales_csv\n  mapping: { category: Version, ac1: Umsatz }\n  where: { Version: Ist }\n", "ac1"); len(got) != 0 {
		t.Errorf("rows %v of an empty file", got)
	}
}

// A range of numbers does not match a text. Such a cell can be right there, as an
// account A1, or a number in another form.
func TestMappingCheck_RangeOverTexts(t *testing.T) {
	const (
		csv    = "Region;Umsatz;Konto\nNord;1.500,00;4000\nNord;50,50;A1\nSüd;200;4999\n;;\n"
		german = ` in data row 1. It looks like a German number: if "days" is a CSV file, set locale: de there`
	)
	for _, tt := range []struct{ options, spec, want, warning string }{
		{"", "  where: { Umsatz: { from: 100 } }\n  mapping: { ac1: Umsatz }\n", "200", `where: the range of Umsatz does not match a cell that is no number: "1.500,00" in data row 1, and 1 more. It looks like a German number: if "days" is a CSV file, set locale: de there`},
		{", locale: de", "  where: { Umsatz: { from: 100 } }\n  mapping: { ac1: Umsatz }\n", "1700", ""},
		{"", "  where: { Konto: { from: 4000, to: 4999 } }\n  mapping: { ac1: { count: true } }\n", "2", ""},
		{"", "  mapping: { ac1: { count: true, where: { Umsatz: { from: 1000 } } }, ac2: { count: true } }\n", "null", "mapping.ac1.where: the range of Umsatz does not match a cell that is no number: \"1.500,00\" in data row 1, and 1 more."},
		{"", "  mapping: { ac1: { count: true, negate: { Umsatz: { to: 1000 } } } }\n", "2", "mapping.ac1.negate: the range of Umsatz does not match a cell that is no number: \"1.500,00\" in data row 1, and 1 more."},
		// Only the rows that the other conditions keep.
		{"", "  where: { Umsatz: { from: 100 }, Region: Nord, Konto: 4000 }\n  mapping: { ac1: { count: true } }\n", "null", "where keeps none of the 4 rows|where: the range of Umsatz does not match a cell that is no number: \"1.500,00\"" + german},
		{"", "  where: { Umsatz: { from: 100 }, Region: Süd }\n  mapping: { ac1: { count: true } }\n", "1", ""},
		{"", "  where: { Region: Süd }\n  mapping: { ac1: { count: true, where: { Umsatz: { from: 100 } } } }\n", "1", ""},
		{"", "  where: { Konto: { from: 4000 }, Umsatz: { from: 100 } }\n  mapping: { ac1: { count: true } }\n", "1", "where: the range of Umsatz does not match a cell that is no number: \"1.500,00\"" + german},
		// A range of texts compares texts.
		{"", "  where: { Konto: { from: A, to: B } }\n  mapping: { ac1: { count: true } }\n", "1", ""},
	} {
		got, warning := fromCSV(t, csv, tt.options, tt.spec, "ac1")
		if got != tt.want || warning != tt.warning && (!strings.HasSuffix(tt.warning, "more.") || !strings.HasPrefix(warning, tt.warning)) {
			t.Errorf("%s%s: %s, warnings %s\nwant %s, %s", tt.spec, tt.options, got, warning, tt.want, tt.warning)
		}
	}
}

// A cell that a range of numbers leaves out gives a warning when it looks like a
// number, and none when it is an account or a day.
func TestMappingCheck_NumbersInAnotherForm(t *testing.T) {
	const spec = "  where: { K: { from: -100, to: 9999 } }\n  mapping: { ac1: N }\n"
	for _, cell := range []string{"(75,00)", "(1.500,00 €)", "(75) EUR", "4'500", "4’500.50", "CHF 4500", "CHF 4'500.50", "4500 CHF", "EUR4500", "€ -75", "-€75", "4 500 EUR", "4\u00a0500,00\u00a0€", "4.500,00 €", "12,5 %", "75,00-", "- 75,00"} {
		want := fmt.Sprintf("where: the range of K does not match a cell that is no number: %q in data row 2", cell)
		if got, warning := fromCSV(t, "K;N\n4500;1\n"+cell+";2\n", ", delimiter: ';'", spec, "ac1"); got != "1" || !strings.HasPrefix(warning, want) {
			t.Errorf("%s: %s, warnings %s", cell, got, warning)
		}
	}
	others := "A1;KST100;AB 12;4000-10;05.01.26;2026-01-05;4711/2;(A1);Summe;'75;(;EUR;1 2 3"
	if got, warning := fromCSV(t, "K;N\n4500;1\n"+strings.ReplaceAll(others, ";", ";2\n")+";2\n", ", columns: { K: VARCHAR }", spec, "ac1"); got != "1" || warning != "" {
		t.Errorf("others: %s, warnings %s", got, warning)
	}
}

// A value in negate that no row has leaves the sign as it is.
func TestMappingCheck_NegateOfNothing(t *testing.T) {
	const csv = "Region;Typ;Umsatz;Nr\nNord;Erlös;5;1\nNord;Kosten;3;2\nSüd;Erlös;2;3\n"
	const miss = "mapping.ac1.negate: no row has Typ = "
	for spec, want := range map[string]string{
		"{ ac1: { column: Umsatz, negate: { Typ: erlös } } }":                                             miss + `erlös, did you mean "Erlös"?`,
		"{ ac1: { column: Umsatz, negate: { Typ: [Erlös, kosten] } } }":                                   miss + `kosten, did you mean "Kosten"?`,
		"{ ac1: { column: Umsatz, negate: { Nr: 7 } } }":                                                  "mapping.ac1.negate: no row has Nr = 7",
		"{ ac1: { column: Umsatz, negate: { Typ: '!= Kosten' } } }":                                       miss + "!= Kosten. A condition is no SQL: write { from: 100 } for 100 and more, { to: 100 } for 100 and less, and { not: Plan } for all but Plan",
		"{ ac1: { column: Umsatz, negate: { Typ: Erlös } } }":                                             "",
		"{ ac1: { column: Umsatz, negate: { Typ: { not: erlös } } } }":                                    "",
		"{ ac1: { column: Umsatz, negate: { Typ: null } } }":                                              "",
		"{ ac1: { column: Umsatz, negate: { Typ: x } }, pl1: { column: Umsatz, negate: { Region: y } } }": miss + "x|mapping.pl1.negate: no row has Region = y",
		"{ ac1: { column: Umsatz, negate: { Typ: [k1, k2, k3, k4, k5, k6, k7] } } }\n  where: { Region: [Nord, v] }": "where: no row has Region = v|" +
			miss + "k1|" + miss + "k2|" + miss + "k3|" + miss + "k4|" + miss + "k5|mapping.ac1.negate: no row has 2 other values",
	} {
		if got, warned := fromCSV(t, csv, "", "  mapping: "+spec+"\n", "ac1"); warned != want {
			t.Errorf("%s: %s, warnings %s\nwant %s", spec, got, warned, want)
		}
	}
}

// A comma before three digits is for the thousands or for the decimals. The
// message names both, and both ways out work in a file with commas.
func TestMappingCheck_CommaBeforeThreeDigits(t *testing.T) {
	const (
		mapping = "  mapping: { ac1: N }\n"
		hint    = `no number: "1,234" in data row 2. If "days" is a CSV file, set thousands: "," there when the comma is for the thousands, and decimalSeparator: "," when it is for the decimals`
	)
	for _, tt := range []struct{ csv, options, spec, want string }{
		{"Region,N\nNord,1000\nNord,\"1,234\"\n", "", mapping, hint},
		{"Region,N\nNord,1000\nNord,\"1,234\"\n", `, thousands: ","`, mapping, "2234"},
		{"Region,N\nNord,1000\nNord,\"1,234\"\n", `, decimalSeparator: ","`, mapping, "1001.234"},
		{"Region;N\nNord;1000\nNord;1.234,5\n", "", mapping, `no number: "1.234,5" in data row 2. It looks like a German number: if "days" is a CSV file, set locale: de there`},
		{"Region;N\nNord;1000\nNord;1234,567\n", "", mapping, "It looks like a German number"},
		{"Region;N\nNord;1000\nNord;1,5\n", "", mapping, "It looks like a German number"},
		{"Region;N\nNord;1000\nNord;0,125\n", "", mapping, "It looks like a German number"},
		{"Region;N\n" + strings.Repeat("Nord;5\n", 30000) + "Nord;-1,234\n", "", mapping, `has "-1,234" in line 30002 of days.csv, and the rows before have the type BIGINT. Set thousands: "," in the DataSource when the comma is for the thousands, and decimalSeparator: "," when it is for the decimals`},
	} {
		if got, _ := fromCSV(t, tt.csv, tt.options, tt.spec, "ac1"); !strings.Contains(got, tt.want) {
			t.Errorf("%s: got %s\nwant %s", tt.options, got, tt.want)
		}
	}
}

// A source that is not there is named with its line, and not with SQL.
func TestMappingCheck_NoSource(t *testing.T) {
	const mapping = "\n  mapping: { ac1: Umsatz }\n"
	for source, want := range map[string]string{
		"sales_csw":  `source: the DataSource "sales_csw" is missing or cannot be read, did you mean "sales_csv"?`,
		"$sales_csv": `source: the DataSource "$sales_csv" is missing or cannot be read, did you mean "sales_csv"?`,
		"Kunden":     `source: the DataSource "Kunden" is missing or cannot be read`,
		"gone":       `source: the DataSource "gone" is missing or cannot be read` + "\n  datasource gone: ",
	} {
		workdir, docs := mappingProject(t, versionsCSV, "  source: "+source+mapping, "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: gone }\nspec: { type: csv, path: ./gone.csv }\n")
		_, _, err := Execute(context.Background(), workdir, docs, nil)
		if err == nil || !strings.Contains(err.Error(), "dataset sales: dataset.yaml:6:11: check: "+want) || strings.Contains(err.Error(), "_bino_") {
			t.Errorf("%s: %v, want %s", source, err, want)
		}
	}
}

// DuckDB takes the type of a column from the first rows of a CSV file. The
// message for another cell further down has the field and no option of DuckDB.
func TestMappingCheck_CellFarDown(t *testing.T) {
	rows := "Konto;Umsatz;Tag\n" + strings.Repeat("400;5;2026-01-31\n", 30000)
	for _, tt := range []struct{ last, mapping, path, want string }{
		{"400;n/a;2026-01-31\n", "{ ac1: Umsatz }", "mapping.ac1.column", `mapping.ac1: the column "Umsatz" has "n/a" in line 30002 of sales.csv, and the rows before have the type BIGINT. To read the column as text, set columns: { Umsatz: VARCHAR } in the DataSource`},
		{"400;1.234,50;2026-01-31\n", "{ category: Konto, ac1: Umsatz }", "mapping.ac1.column", "It looks like a German number: set locale: de in the DataSource"},
		{"K1;5;2026-01-31\n", "{ rowGroup: Konto, ac1: { column: Umsatz, where: { Tag: 2026-01-31 } } }", "mapping.rowGroup.column", `the column "Konto" has "K1" in line 30002`},
		{"400;5;morgen\n", "{ date: Tag, ac1: Umsatz }", "mapping.date.column", `"morgen" in line 30002 of sales.csv, and the rows before have the type DATE`},
		{"400;5;morgen\n", "{ ac1: Umsatz }\n  where: { Tag: { not: 2026-02-01 } }", "where.Tag", `"morgen" in line 30002`},
	} {
		message, path := faultOf(t, rows+tt.last, "  source: sales_csv\n  mapping: "+tt.mapping+"\n")
		if path != tt.path || !strings.Contains(message, tt.want) || strings.Contains(message, "sample_size") {
			t.Errorf("%s:\n got %s at %s\nwant %s at %s", tt.mapping, message, path, tt.want, tt.path)
		}
	}
}

// Cached rows without their warnings are run again, and a DataSet without a
// mapping has no such file.
func TestMappingCheck_WarningsFile(t *testing.T) {
	workdir, docs := mappingProject(t, versionsCSV, versionsMapping)
	files := func() (names []string) {
		names, err := filepath.Glob(filepath.Join(workdir, ".bino", "cache", "datasets", "sales-*"))
		if err != nil {
			t.Fatal(err)
		}
		return names
	}
	executeRows(t, workdir, docs)
	if got := files(); len(got) != 2 || !strings.HasSuffix(got[1], ".warnings") {
		t.Fatalf("cache files %v", got)
	}
	if err := os.Remove(files()[1]); err != nil {
		t.Fatal(err)
	}
	results, warnings, err := Execute(context.Background(), workdir, docs, nil)
	if err != nil || results[0].Cached || len(warnings) != 1 {
		t.Errorf("cached %v, warnings %v, %v", results[0].Cached, warnings, err)
	}

	workdir, docs = mappingProject(t, versionsCSV, "  source: sales_csv\n")
	executeRows(t, workdir, docs)
	if got := files(); len(got) != 1 {
		t.Errorf("cache files %v", got)
	}
}

// DuckDB reads the dates of a CSV file on its own, before the format of the
// mapping. When it has read them in another way, the days are wrong.
func TestMappingCheck_DatesAlreadyRead(t *testing.T) {
	const source = "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: days }\nspec: "
	const csv = "{ type: csv, path: ./days.csv"
	short, us := []string{"31.01.26", "28.02.26"}, []string{"01/01/2026", "02/01/2026"}
	for _, tt := range []struct {
		name, source, format string
		cells                []string
		want                 string // the error, or the days
	}{
		{"year with two digits", csv + " }", "%d.%m.%y", short, `mapping.date.format: the source "days" has read the column "Tag" as dates already, with the format "%y.%m.%d" and not "%d.%m.%y". Set dateFormat: "%d.%m.%y" in the DataSource, or keep the text there with columns: { Tag: VARCHAR }`},
		{"locale", csv + ", locale: de }", "%d.%m.%y", short, `with the format "%d.%m.%Y" and not "%d.%m.%y"`},
		{"month first", csv + " }", "%m/%d/%Y", us, `with the format "%d/%m/%Y" and not "%m/%d/%Y"`},
		{"day first", csv + " }", "%Y-%d-%m", []string{"2026-02-01", "2026-03-01"}, `with the format "%Y-%m-%d" and not "%Y-%d-%m"`},
		{"declared", csv + ", dateFormat: '%d.%m.%y' }", "%m.%d.%y", short, `with the format "%d.%m.%y" and not "%m.%d.%y"`},
		{"no format", csv + " }", "dd.MM.yyyy", us, `"dd.MM.yyyy" is no date format. Write one like '%d.%m.%Y'`},
		{"inline", "{ type: inline, content: [{ Tag: 01/01/2026 }, { Tag: 02/01/2026 }] }", "%m/%d/%Y", nil, `and not "%m/%d/%Y". Write the days there as 2026-01-31`},
		{"same format", csv + " }", "%d.%m.%Y", []string{"31.01.2026", "01.02.2026"}, "2026-01-31 2026-02-01"},
		{"same without zeros", csv + " }", "%-d.%-m.%Y", []string{"31.1.2026", "1.2.2026"}, "2026-01-31 2026-02-01"},
		{"way out with dateFormat", csv + ", dateFormat: '%d.%m.%y' }", "%d.%m.%y", short, "2026-01-31 2026-02-28"},
		{"way out with locale and dateFormat", csv + ", locale: de, dateFormat: '%d.%m.%y' }", "%d.%m.%y", short, "2026-01-31 2026-02-28"},
		{"way out with columns", csv + ", columns: { Tag: VARCHAR } }", "%m/%d/%Y", us, "2026-01-01 2026-02-01"},
		{"still a text", csv + " }", "%d. %B %Y", []string{"1. January 2026", "31. March 2026"}, "2026-01-01 2026-03-31"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			workdir := t.TempDir()
			writeTestFile(t, workdir, "days.csv", "Tag;N\n"+strings.Join(tt.cells, ";1\n")+";1\n")
			writeTestFile(t, workdir, "source.yaml", source+tt.source+"\n")
			writeTestFile(t, workdir, "dataset.yaml", datasetYAML("  source: days\n  mapping: { date: { column: Tag, format: '"+tt.format+"' }, ac1: { count: true } }\n"))
			docs, err := config.LoadDir(context.Background(), workdir)
			if err != nil {
				t.Fatal(err)
			}
			results, _, err := Execute(context.Background(), workdir, docs, nil)
			var got string
			if err != nil {
				got = err.Error()
			} else {
				var rows []map[string]any
				if err := json.Unmarshal(results[0].Data, &rows); err != nil {
					t.Fatal(err)
				}
				got = strings.Join(rowLines(t, rows, "date"), " ")
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("got %s\nwant %s", got, tt.want)
			}
		})
	}
}

// In a column with times the format of the way out has the time too, also when
// the format of the mapping has only the day.
func TestMappingCheck_TimesAlreadyRead(t *testing.T) {
	const (
		us, iso = "Tag;N\n01/02/2026 10:00:00;1\n02/02/2026 11:00:00;2\n", "Tag;N\n2026-02-01 10:00;1\n2026-03-01 11:00;2\n"
		hint    = `and not "%m/%d/%Y". Set dateFormat: "%m/%d/%Y %H:%M:%S" in the DataSource, or keep the text there with columns: { Tag: VARCHAR } and write this format here`
	)
	spec := func(format string) string {
		return "  mapping: { date: { column: Tag, format: '" + format + "' }, ac1: N }\n"
	}
	for _, tt := range []struct{ csv, options, format, want string }{
		{us, "", "%m/%d/%Y", hint},
		{us, `, dateFormat: "%m/%d/%Y"`, "%m/%d/%Y", hint},
		{us, "", "%m/%d/%Y %H:%M:%S", `and not "%m/%d/%Y %H:%M:%S". Set dateFormat: "%m/%d/%Y %H:%M:%S" in the DataSource`},
		{us, `, dateFormat: "%m/%d/%Y %H:%M:%S"`, "%m/%d/%Y", "2026-01-02|2026-02-02"},
		{us, `, dateFormat: "%m/%d/%Y %H:%M:%S"`, "%m/%d/%Y %H:%M:%S", "2026-01-02|2026-02-02"},
		{us, ", columns: { Tag: VARCHAR }", "%m/%d/%Y %H:%M:%S", "2026-01-02|2026-02-02"},
		{strings.ReplaceAll(us, ":00;", ":00 AM;"), "", "%d/%m/%Y", `Set dateFormat: "%d/%m/%Y %I:%M:%S %p" in the DataSource`},
		{iso, "", "%Y-%d-%m", `with the format "%Y-%m-%d" and not "%Y-%d-%m". Keep the text there with columns: { Tag: VARCHAR }, and write a format with the time here, such as "%Y-%d-%m %H:%M:%S" for 10:30:00`},
		{strings.ReplaceAll(iso, ":00;", ":00:00;"), ", columns: { Tag: VARCHAR }", "%Y-%d-%m %H:%M:%S", "2026-01-02|2026-01-03"},
	} {
		if got, _ := fromCSV(t, tt.csv, tt.options, spec(tt.format), "date"); !strings.Contains(got, tt.want) {
			t.Errorf("%s with %s: got %s\nwant %s", tt.format, tt.options, got, tt.want)
		}
	}
}

// The first file of a folder says how all are read.
func TestMappingCheck_DatesOfAFolder(t *testing.T) {
	workdir := t.TempDir()
	if err := os.Mkdir(filepath.Join(workdir, "days"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(workdir, "days"), "a.csv", "Tag,N\n01/01/2026,1\n")
	writeTestFile(t, filepath.Join(workdir, "days"), "b.csv", "Tag,N\n02/01/2026,1\n")
	for _, options := range []string{"", ", columns: { N: DOUBLE }"} {
		writeTestFile(t, workdir, "source.yaml", "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: days }\nspec: { type: csv, path: ./days"+options+" }\n")
		for format, want := range map[string]string{"%m/%d/%Y": `has read the column "Tag" as dates already, with the format "%d/%m/%Y"`, "%d/%m/%Y": "<nil>"} {
			writeTestFile(t, workdir, "dataset.yaml", datasetYAML("  source: days\n  mapping: { date: { column: Tag, format: '"+format+"' }, ac1: N }\n"))
			docs, err := config.LoadDir(context.Background(), workdir)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := Execute(context.Background(), workdir, docs, nil); !strings.Contains(fmt.Sprint(err), want) {
				t.Errorf("%s%s: %v, want %s", format, options, err, want)
			}
		}
	}
}
