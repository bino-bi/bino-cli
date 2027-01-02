package dataset

import (
	"context"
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
	const csv = `Region;Monat;Umsatz;Text;Zahl;Tag;Ja;Dezimal;J;Ärger
Nord;2026-01;100;1;5;2026-01-31;true;1.25;2026;a
Süd;Januar;1.234,56;;7;2026-02-28;false;2.50;2026;a
West;2026-03;x;3;9;2026-03-31;true;3.75;;a
West;;;"";;;;;2026;a
West;2026-05;y;3;9;2026-03-31;true;3.75;2026;a
`
	const derive = "\n  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }"
	for _, tt := range []struct{ mapping, path, want string }{
		// Names of columns.
		{"{ ac1: Umsaz }", "mapping.ac1.column", `the source "sales_csv" has no column "Umsaz", did you mean "Umsatz"?`},
		{"{ ac1: { column: Zahl, where: { region: Nord, Monatt: x } } }", "mapping.ac1.where.Monatt", `did you mean "Monat"?`},
		{"{ ac1: { column: Zahl, negate: { Txt: a } } }", "mapping.ac1.negate.Txt", `did you mean "Text"?`},
		{"{ ac1: Zahl, category: Kunde }", "mapping.category.column", `the source "sales_csv" has no column "Kunde". It has Region, Monat, Umsatz, Text, Zahl, Tag, Ja, Dezimal and 2 more`},
		{"{ ac1: Zahl, date: { column: Monat, year: Jahr } }", "mapping.date.year", `no column "Jahr"`},
		{"{ ac1: Zahl, category: ärger }", "mapping.category.column", `no column "ärger", did you mean "Ärger"?`},
		{"{ ac1: Zahl }\n  where: { Regio: Nord }", "where.Regio", `did you mean "Region"?`},
		// Cells that are no number.
		{"{ ac1: Umsatz }", "mapping.ac1.column", `the column "Umsatz" has a cell that is no number: "1.234,56" in data row 2, and 2 more. It looks like a German number: if "sales_csv" is a CSV file, set locale: de there`},
		{"{ ac1: { column: Umsatz, where: { Region: [Nord, West] } } }", "mapping.ac1.column", `is no number: "x" in data row 3, and 1 more`},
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
		{"{ ac1: Zahl }\n  where: { Tag: 31.01.2026 }", "where.Tag", `"31.01.2026" does not fit the column "Tag", which has the type DATE`},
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
		{versionsCSV, versionsMapping, "1 row with Version = Hochrechnung is in no slot"},
		{versionsCSV, versionsMapping + "  where: { Version: [Ist, Plan] }\n", ""},
		{"V;N\na;1\nb;2\nb;3\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: a } } }\n", "2 rows with V = b are in no slot"},
		{"V;N\n1.0;1\n8400.0;2\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: 1 } } }\n", "1 row with V = 8400 is in no slot"},
		// A slot without a where takes every row.
		{"V;N\na;1\nb;2\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: a } }, pl1: N }\n", ""},
		{"V;N\na;1\nb;2\n", "  source: sales_csv\n  mapping: { category: V }\n", ""},
		{"V;A;N\na;x;1\n;x;2\nb;;3\na;y;4\nb;;5\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: a, A: x } } }\n",
			"4 rows are in no slot: 2 with A empty and V = b, 1 with A = x and V empty, 1 with A = y and V = a"},
		{"V;N\na;1\na;1\na;1\nb;2\nb;2\nc;1\nd;1\ne;1\nf;1\ng;1\n", "  source: sales_csv\n  mapping: { ac1: { count: true, where: { V: x } } }\n",
			"10 rows are in no slot: 3 with V = a, 2 with V = b, 1 with V = c, 1 with V = d, 1 with V = e, and 2 with 2 other values"},
		// The sign rule takes no row.
		{"V;K;N\na;x;1\nb;y;2\n", "  source: sales_csv\n  mapping: { ac1: { column: N, where: { V: a }, negate: { K: y } } }\n", "1 row with V = b is in no slot"},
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
