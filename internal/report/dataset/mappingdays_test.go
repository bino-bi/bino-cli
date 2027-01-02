package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

// fromCSV runs a DataSet over a CSV file with the options of its source, twice
// so that the second run reads the cache. It returns the values of columns, or
// the error, and the warnings without their place.
func fromCSV(t *testing.T, csv, options, spec string, columns ...string) (got, warned string) {
	t.Helper()
	workdir := t.TempDir()
	writeTestFile(t, workdir, "days.csv", csv)
	writeTestFile(t, workdir, "source.yaml", "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: days }\nspec: { type: csv, path: ./days.csv"+options+" }\n")
	writeTestFile(t, workdir, "dataset.yaml", datasetYAML("  source: days\n"+spec))
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	for _, cached := range []bool{false, true} {
		results, warnings, err := Execute(context.Background(), workdir, docs, nil)
		if err != nil {
			if strings.Contains(err.Error(), "_bino_") {
				t.Errorf("the error shows a name of the SQL: %v", err)
			}
			return err.Error(), ""
		}
		var rows []map[string]any
		if err := json.Unmarshal(results[0].Data, &rows); err != nil {
			t.Fatal(err)
		}
		texts := make([]string, len(warnings))
		for i, w := range warnings {
			_, texts[i], _ = strings.Cut(w.Message, ": ")
		}
		got, warned = strings.Join(rowLines(t, rows, columns...), "|"), strings.Join(texts, "|")
		if results[0].Cached != cached {
			t.Errorf("%s: cached %v", spec, results[0].Cached)
		}
	}
	return got, warned
}

// A day in from or to never compares as a text. A text column is read like the
// column of date: with its format, or as an ISO day.
func TestMapping_DaysInText(t *testing.T) {
	const (
		short = "Tag;N\n05.01.26;1\n15.02.26;2\n25.02.26;4\n30.12.25;8\n;16\n"
		iso   = "Tag;N\n2026-01-05;1\n2026-02;2\n2026-02-25 10:30:00;4\n2025-12-30;8\n;16\n"
		names = "Tag;J;N\nJanuar;2026;1\n2;2026;2\nFeb;2026;4\nDez;2025;8\n;2026;16\n"
		text  = ", columns: { Tag: VARCHAR }"
	)
	for _, tt := range []struct{ csv, options, date, where, want string }{
		{short, text, "{ column: Tag, format: '%d.%m.%y' }", "{ from: 2026-01-01 }", "7"},
		{short, text, "{ column: tag, format: '%d.%m.%y' }", "{ to: 2025-12-31 }", "8"},
		{short, text, "{ column: Tag, format: '%d.%m.%y', grain: year }", "{ from: 2026-01-05, to: 2026-02-15 }", "3"},
		{short, text, "{ column: Tag, format: '%d.%m.%y' }", "{ from: '2026-01-05 00:00', to: 2026-02-15 }", "3"},
		{short, text, "{ column: Tag, format: '%d.%m.%y' }", "2026-02-15", "2"},
		{short, text, "{ column: Tag, format: '%d.%m.%y' }", "15.02.26", "2"},
		{short, text, "{ column: Tag, format: '%d.%m.%y' }", "[2026-02-15, 25.02.26, null]", "22"},
		{short, text, "{ column: Tag, format: '%d.%m.%y' }", "{ not: 2026-02-15 }", "29"},
		{short, text, "{ column: Tag, format: '%d.%m.%y' }", "{ not: [2026-02-15, null] }", "13"},
		{short, text, "{ column: Tag, format: '%d.%m.%y' }", "{ from: 1, to: 2 }", "null"},
		{iso, text, "", "{ from: 2026-01-01, to: 2026-02-25 }", "7"},
		{iso, text, "Tag", "{ to: 2026-01-31 }", "9"},
		{iso, text, "", "{ from: '2026-02-25 10:30', to: '2026-02-25T10:30:00' }", "4"},
		{iso, text, "", "{ from: '2026-02-25 10:30:01' }", "null"},
		{iso, text, "", "2026-02-25", "4"},
		{iso, text, "", "{ not: [2026-02-25, 2026-02-01] }", "25"},
		{names, "", "{ column: Tag, year: J }", "{ from: 2026-01-01, to: 2026-01-31 }", "1"},
		{names, "", "{ column: Tag, year: J }", "{ from: 2026-02-01 }", "6"},
		// A text range stays one of texts.
		{"Tag;N\na2026;1\nb;2\n", "", "", "{ from: a, to: b }", "3"},
	} {
		date := ""
		if tt.date != "" {
			date = "_x: Tag, date: " + tt.date + ", "
		}
		where := "{ Tag: " + tt.where + " }"
		for place, spec := range map[string]string{
			"where": "  where: " + where + "\n  mapping: { " + date + "ac1: N }\n",
			"slot":  "  mapping: { " + date + "ac1: { column: N, where: " + where + " } }\n",
		} {
			// The sum over all rows, with and without date.
			got, _ := fromCSV(t, tt.csv, tt.options, spec, "ac1")
			if sum := sumOf(got); sum != tt.want {
				t.Errorf("%s in %s with date %s: %s is %s, want %s", tt.where, place, tt.date, got, sum, tt.want)
			}
		}
		got, _ := fromCSV(t, tt.csv, tt.options, "  mapping: { "+date+"ac1: N, ac2: { column: N, negate: "+where+" } }\n", "ac1", "ac2")
		negated := 0.0
		for _, line := range strings.Split(got, "|") {
			all, turned, _ := strings.Cut(line, " ")
			negated += (plainFloat(all) - plainFloat(turned)) / 2
		}
		if want := strings.Replace(tt.want, "null", "0", 1); negated != plainFloat(want) {
			t.Errorf("%s in negate with date %s: %s is %v, want %s", tt.where, tt.date, got, negated, want)
		}
	}
}

// sumOf adds the numbers of lines with one value, or returns null.
func sumOf(lines string) string {
	sum, has := 0.0, false
	for _, line := range strings.Split(lines, "|") {
		if line != "null" && line != "" {
			sum, has = sum+plainFloat(line), true
		}
	}
	if !has {
		return "null"
	}
	raw, err := json.Marshal(sum)
	if err != nil {
		return lines
	}
	return string(raw)
}

// A filled cell that is no day stops a range of days, as it stops date. It is
// not left out, and the way out of the message works.
func TestMapping_CellsThatAreNoDay(t *testing.T) {
	const (
		csv     = "Region;Tag;N\nNord;;5\nNord;05.01.26;10\nNord;15.02.26;20\nSüd;25.02.26;40\nSüd;30.12.25;1000\n"
		text    = ", columns: { Tag: VARCHAR }"
		typed   = `, dateFormat: "%d.%m.%y", columns: { Tag: DATE }`
		message = `: the column "Tag" has a cell that is no date: "05.01.26" in data row 2, and 3 more. Set dateFormat: "%d.%m.%y" and columns: { Tag: DATE } in the DataSource`
	)
	for _, tt := range []struct{ spec, path, typed string }{
		{"  where: { Tag: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n", "where.Tag", "70"},
		{"  where: { Region: { from: A, to: Z }, Tag: { from: 2026-01-01, to: 2026-02-20 } }\n  mapping: { ac1: N }\n", "where.Tag", "30"},
		{"  where: { Tag: { to: '2025-12-31 12:00' } }\n  mapping: { ac1: N }\n", "where.Tag", "1000"},
		{"  mapping: { ac1: { column: N, where: { Tag: { from: 2026-01-01 } } }, pp1: { column: N, where: { Tag: { to: 2025-12-31 } } } }\n", "mapping.ac1.where.Tag", "70"},
		{"  mapping: { ac1: { column: N, negate: { Tag: { to: 2025-12-31 } } } }\n", "mapping.ac1.negate.Tag", "-925"},
		{"  mapping: { ac1: { count: true, where: { Tag: { from: 2026-01-01 } } } }\n  constants: { unit: EUR }\n", "mapping.ac1.where.Tag", "3"},
	} {
		if got, _ := fromCSV(t, csv, text, tt.spec, "ac1"); !strings.Contains(got, tt.path+message) {
			t.Errorf("%s got %s\nwant %s", tt.spec, got, tt.path+message)
		}
		if got, _ := fromCSV(t, csv, typed, tt.spec, "ac1"); got != tt.typed {
			t.Errorf("%swith dateFormat: %s, want %s", tt.spec, got, tt.typed)
		}
	}
	for _, tt := range []struct{ name, csv, options, spec, want string }{
		// Only the rows that the other conditions keep must have a day.
		{"another row", csv, text, "  where: { Region: West, Tag: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n", "null"},
		{"another slot row", csv, text, "  mapping: { ac1: { column: N, where: { Region: West, Tag: { from: 2026-01-01 } } } }\n", "null"},
		{"row without the slot", csv, text, "  mapping: { ac1: { column: N, where: { Region: West }, negate: { Tag: { from: 2026-01-01 } } } }\n", "null"},
		{"row out of the DataSet", csv, text, "  where: { Region: West }\n  mapping: { ac1: { column: N, where: { Tag: { from: 2026-01-01 } } } }\n", "null"},
		{"two columns", "A;B;N\n2026-01-01;x;1\n2025-01-01;y;2\n", "", "  where: { A: { from: 2026-01-01 }, B: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n", `where.B: the column "B" has a cell that is no date: "x" in data row 1. Only days`},
		{"year with two digits", "A;N\n05-01-26;1\n", ", columns: { A: VARCHAR }", "  where: { A: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n", `is no date: "05-01-26" in data row 1.`},
		{"date of a year with two digits", "A;N\n05-01-26;1\n", ", columns: { A: VARCHAR }", "  mapping: { date: A, ac1: N }\n", `mapping.date: the column "A" has a cell that is no date: "05-01-26" in data row 1. Write format: "%d-%m-%y" or "%y-%m-%d"`},
		{"date without format", csv, text, "  where: { Tag: { from: 2026-01-01 } }\n  mapping: { date: Tag, ac1: N }\n", `Write format: "%d.%m.%y" in mapping.date, or set dateFormat: "%d.%m.%y" and columns: { Tag: DATE } in the DataSource`},
		{"no derive", csv, text, "  mapping: { date: { column: Tag, format: '%d.%m.%y' }, ac1: { column: N, where: { Region: { from: 2026-01-01 } } } }\n  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n", `mapping.ac1.where.Region: the column "Region" has a cell that is no date: "Nord" in data row 1, and 4 more`},
		// Both sides are days.
		{"day and year", csv, text, "  where: { Tag: { from: 2026-01-01, to: 2026 } }\n  mapping: { ac1: N }\n", `where.Tag: "2026" is no day, and the other side of the range is one. Write { from: 2026-01-01, to: 2026-12-31 } for a year`},
		{"day and text", csv, text, "  where: { Tag: { from: x, to: 2026-01-01 } }\n  mapping: { ac1: N }\n", `where.Tag: "x" is no day, and the other side of the range is one. Write a day as 2026-01-31`},
		{"no such day", csv, text, "  where: { Tag: { from: 2026-02-30 } }\n  mapping: { ac1: N }\n", `where.Tag: "2026-02-30" is no day. Write a day as 2026-01-31`},
	} {
		if got, _ := fromCSV(t, tt.csv, tt.options, tt.spec, "ac1"); got != tt.want && (tt.want == "" || !strings.Contains(got, tt.want)) {
			t.Errorf("%s: got %s\nwant %s", tt.name, got, tt.want)
		}
	}
}

// A day as a value leaves a cell that is no day as it is, and not turns this
// around. The cell can be this day in another form, so there is a warning.
func TestMapping_DayThatNoCellHas(t *testing.T) {
	const (
		csv  = "Tag;N\n05.01.26;10\n15.02.26;20\n"
		text = ", columns: { Tag: VARCHAR }"
		set  = `. Set dateFormat: "%d.%m.%y" and columns: { Tag: DATE } in the DataSource`
		mix  = `. Write all days of this column in the same form in the source, for example 2026-01-31`
		way  = ` in data row 1, and 1 more`
		hint = `no row has Tag = 2026-01-05, and the column has a cell that is no date: "05.01.26"`
		some = `Tag = 2026-01-05 does not match a cell that is no date: "05.01.26"`
	)
	for _, tt := range []struct{ csv, spec, want string }{
		{csv, "  where: { Tag: { not: 2026-01-05 } }\n  mapping: { ac1: N }\n", "where: " + hint + way + set},
		// The author knows the cells that are a value of the condition.
		{csv, "  where: { Tag: [2026-01-05, 15.02.26] }\n  mapping: { ac1: N }\n", "where: " + hint + " in data row 1" + set},
		{csv, "  mapping: { ac1: { column: N, where: { Tag: { not: [2026-01-05] } } } }\n", "mapping.ac1.where: " + hint + way + set},
		{csv, "  mapping: { ac1: { column: N, negate: { Tag: { not: 2026-01-05 } } } }\n", "mapping.ac1.negate: " + hint + way + set},
		{csv, "  where: { Tag: { not: nobody } }\n  mapping: { ac1: N }\n", ""},
		{csv + "2026-01-05;5\n", "  where: { Tag: { not: 2026-01-05 } }\n  mapping: { ac1: N }\n", "where: " + some + way + mix},
		{csv + "2026-01-05;5\n", "  where: { Tag: 2026-01-05 }\n  mapping: { ac1: N }\n", "where: " + some + way + mix},
		{csv + "2026-01-05;5\n", "  mapping: { ac1: { column: N, negate: { Tag: [2026-01-05, 05.01.26, 15.02.26] } } }\n", ""},
		{csv + "2026-01-05;5\n2026-01-06;5\n", "  mapping: { ac1: { column: N, where: { Tag: { not: [2026-01-05, 2026-01-06] } } }, pl1: N }\n", "mapping.ac1.where: " + some + way + mix},
		// A cell that is no day at all is no other form of one.
		{"Tag;N\n2026-01-05;5\noffen;6\n2025-10-13;7\n", "  where: { Tag: [2026-01-05, offen] }\n  mapping: { ac1: N }\n", ""},
		{"Tag;N\n2026-01-05;5\noffen;6\n", "  where: { Tag: 2026-01-05 }\n  mapping: { ac1: N }\n", ""},
		{"Tag;N\n2026-01-05;5\n;6\n", "  where: { Tag: { not: 2026-01-05 } }\n  mapping: { ac1: N }\n", ""},
		{"Tag;N\n2026-01-06;5\n", "  where: { Tag: { not: 2026-01-05 } }\n  mapping: { ac1: N }\n", ""},
	} {
		if got, warned := fromCSV(t, tt.csv, text, tt.spec, "ac1"); warned != tt.want {
			t.Errorf("%s rows %s, warnings %s\nwant %s", tt.spec, got, warned, tt.want)
		}
	}
}

// The SQL itself stops at a cell that is no day, for an author who takes it into
// query. It stops only for a row that the other conditions keep.
func TestMapping_DaysInTheSQL(t *testing.T) {
	ctx := context.Background()
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	days := map[string]any{"from": "2026-01-01", "to": "2026-12-31"}
	for name, tt := range map[string]struct {
		spec map[string]any
		want string // of the rows a, and those of b have no day
	}{
		"where": {map[string]any{"where": map[string]any{"Tag": days, "Typ": "a"}, "mapping": map[string]any{"ac1": "n"}}, "3"},
		"slot":  {map[string]any{"mapping": map[string]any{"ac1": map[string]any{"column": "n", "where": map[string]any{"Tag": days, "Typ": "a"}}}}, "3"},
		"negate": {map[string]any{"mapping": map[string]any{"ac1": map[string]any{
			"column": "n", "where": map[string]any{"Typ": "a"}, "negate": map[string]any{"Tag": days},
		}}}, "5"},
		"two ranges": {map[string]any{"where": map[string]any{"Typ": "a", "Tag": days, "Zeit": map[string]any{"to": "2026-01-31 12:00"}}, "mapping": map[string]any{"ac1": "n"}}, "1"},
	} {
		tt.spec["source"] = "t"
		for _, kind := range []string{"VARCHAR", "ENUM('2026-01-31', '2026-02-28', '2025-12-31', 'x')", "DATE"} {
			other := "x"
			if kind == "DATE" {
				other = "2025-12-31"
			}
			if _, err := s.DB().ExecContext(ctx, "CREATE OR REPLACE TABLE t AS SELECT Typ, Tag::"+kind+" AS Tag, Zeit, n FROM (VALUES ('a', '2026-01-31', '2026-01-31', 1), ('a', '2026-02-28', '2026-02-01', 2), ('a', '2025-12-31', 'x', 8), ('b', '"+other+"', 'x', 16)) AS v(Typ, Tag, Zeit, n)"); err != nil {
				t.Fatal(err)
			}
			c := compileDoc(t, "sales", tt.spec, "")
			if _, err := CheckMapping(ctx, s, c); err != nil {
				t.Errorf("%s %s: %v", name, kind, err)
			}
			var got float64
			if err := s.DB().QueryRowContext(ctx, c.Query).Scan(&got); err != nil || got != plainFloat(tt.want) {
				t.Errorf("%s %s: %v, %v, want %s", name, kind, got, err, tt.want)
			}
			if kind == "DATE" {
				continue
			}
			if _, err := s.DB().ExecContext(ctx, "UPDATE t SET Typ = 'a'"); err != nil {
				t.Fatal(err)
			}
			if _, err := CheckMapping(ctx, s, c); err == nil || !strings.Contains(err.Error(), `has a cell that is no date: "x" in data row 4. Only days and empty cells go with from and to`) {
				t.Errorf("%s %s: check %v", name, kind, err)
			}
			if err := s.DB().QueryRowContext(ctx, c.Query).Scan(&got); err == nil || !strings.Contains(err.Error(), `mapping: the column "Tag" has a cell that is no date: "x"`) {
				t.Errorf("%s %s: query %v, %v", name, kind, got, err)
			}
		}
	}
}

// A source without dateFormat has the days as texts too. The format of date is
// the way out.
func TestMapping_DaysInTextOfExcel(t *testing.T) {
	const query = "SELECT * FROM (VALUES ('05.01.26', 1), ('30.12.25', 2)) AS v(Tag, n)"
	wantLines(t, "excel", typedRows(t, "excel", query, "  where: { Tag: { from: 2026-01-01 } }\n  mapping: { date: { column: Tag, format: '%d.%m.%y' }, ac1: n }\n", "date", "ac1"), "2026-01-05 1")
}

// The way out in a message has the form of the cells and works as it is written.
func TestMapping_FormOfTheDays(t *testing.T) {
	const text = ", columns: { Tag: VARCHAR }"
	option := regexp.MustCompile(`dateFormat: "[^"]+" and columns: \{ Tag: DATE \}`)
	for _, tt := range []struct{ cells, options, want string }{
		{"05.01.26 25.02.26 13.10.25", text, "50 100"},
		{"5.1.26 25.2.26 13.10.25", text, "50 100"},
		{"05.01.2026 25.02.2026 13.10.2025", text, "50 100"},
		{"01/05/2026 02/25/2026 10/13/2025", text, "50 100"},
		{"01/05/26 02/25/26 10/13/25", text, "50 100"},
		{"25/02/26 05/01/26 13/10/25", text, "50 100"},
		{"2026/01/05 2026/02/25 2025/10/13", text + ", delimiter: ';'", "50 100"},
		{"20260105 20260225 20251013", text, "50 100"},
		{"01.2026 02.2026 10.2025", text, "50 100"},
		{"01/2026 02/2026 10/2025", text, "50 100"},
		{"5_Jan_2026 25_Feb_2026 13_Oct_2025", text, "50 100"},
		{"5_January_2026 25_February_2026 13_October_2025", text, "50 100"},
		{"05.01.2026T10:30 25.02.2026T23:59 13.10.2025T00:00", text, "50 100"},
		{"05.01.2026T10:30:00 25.02.2026T23:59:59 13.10.2025T00:00:00", text, "50 100"},
	} {
		cells := strings.Fields(tt.cells)
		for i := range cells {
			cells[i] = strings.NewReplacer("T", " ", "_", " ").Replace(cells[i])
		}
		csv := "Tag;N\n" + cells[0] + ";10\n" + cells[1] + ";40\n" + cells[2] + ";100\n"
		const spec = "  mapping: { ac1: { column: N, where: { Tag: { from: 2026-01-01 } } }, pp1: { column: N, where: { Tag: { to: 2025-12-31 } } } }\n"
		got, _ := fromCSV(t, csv, tt.options, spec, "ac1", "pp1")
		way := option.FindString(got)
		if way == "" {
			if got != tt.want { // 2026/01/05 is a day for DuckDB already
				t.Errorf("%s: no way out in %s", tt.cells, got)
			}
			continue
		}
		got, warned := fromCSV(t, csv, ", "+strings.Replace(way, " and", ",", 1), spec, "ac1", "pp1")
		if got != tt.want || warned != "" {
			t.Errorf("%s with %s: %s, want %s; warnings %s", tt.cells, way, got, tt.want, warned)
		}
	}
	for _, tt := range []struct{ name, csv, options, spec, want string }{
		{"a word", "Tag;N\n2026-01-05;1\noffen;2\n2025-10-13;4\n", "", "  where: { Tag: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n",
			`where.Tag: the column "Tag" has a cell that is no date: "offen" in data row 2. Only days and empty cells go with from and to. Change the cell in the source, leave its row out with a condition on another column, or write a query`},
		{"two forms", "Tag;N\n05.01.26;1\n2026-01-05;2\n", text, "  where: { Tag: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n",
			`"05.01.26" in data row 1. Write all days of this column in the same form in the source, for example 2026-01-31`},
		{"day or month", "Tag;N\n01/02/2026;1\n", text, "  where: { Tag: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n",
			`Set dateFormat: "%d/%m/%Y" or "%m/%d/%Y" and columns: { Tag: DATE } in the DataSource`},
		{"four digits in format", "Tag;N\n05.01.26;1\n", text, "  mapping: { date: { column: Tag, format: '%d.%m.%Y' }, ac1: N }\n",
			`mapping.date: the column "Tag" has a cell that is no date: "05.01.26" in data row 1. Write format: "%d.%m.%y"`},
		{"four digits in format and a range", "Tag;N\n05.01.26;1\n", text, "  where: { Tag: { from: 2026-01-01 } }\n  mapping: { date: { column: Tag, format: '%d.%m.%Y' }, ac1: N }\n",
			`where.Tag: the column "Tag" has a cell that is no date: "05.01.26" in data row 1. Write format: "%d.%m.%y" in mapping.date`},
		{"month as a number", "Tag;N\n202601;1\n202602;2\n", "", "  mapping: { date: Tag, ac1: N }\n", `Write format: "%Y%m"`},
	} {
		if got, _ := fromCSV(t, tt.csv, tt.options, tt.spec, "ac1"); !strings.Contains(got, tt.want) {
			t.Errorf("%s: %s\nwant %s", tt.name, got, tt.want)
		}
	}
}

// A DATE column has no times, so it is no way out when a condition on the column
// has one. The ways that the message names give the right numbers.
func TestMapping_FormOfTheTimes(t *testing.T) {
	const csv = "Tag;N\n05.01.2026 10:30;10\n31.01.2026 23:00;20\n06.02.2026 11:00;40\n"
	const noon, late = "{ Tag: { to: '2026-01-31 12:00' } }", "{ Tag: { from: '2026-01-31 23:30' } }"
	iso := strings.NewReplacer("05.01.2026", "2026-01-05", "31.01.2026", "2026-01-31", "06.02.2026", "2026-02-06", ":30;", ":30:00;", ":00;", ":00:00;").Replace(csv)
	way := regexp.MustCompile(`date: \{ column: Tag, format: "[^"]+" \}`)
	for _, tt := range []struct{ name, spec, want string }{
		{"where", "  where: " + noon + "\n  mapping: { ac1: N, pl1: { count: true } }\n", "10 1"},
		{"slots", "  mapping: { ac1: { column: N, where: " + noon + " }, pl1: { column: N, where: " + late + " } }\n", "10 40"},
		// The message comes for the slot with whole days.
		{"days and a time", "  mapping: { ac1: { column: N, where: { Tag: { to: 2026-01-31 } } }, pl1: { column: N, where: " + late + " } }\n", "30 40"},
		{"negate", "  mapping: { ac1: { column: N, where: { Tag: { to: 2026-01-31 } } }, pl1: { column: N, negate: " + late + " } }\n", "30 -10"},
		{"value", "  mapping: { ac1: { column: N, where: { Tag: { from: 2026-01-01 } } }, pl1: { column: N, where: { Tag: '2026-01-31 23:00' } } }\n", "70 20"},
	} {
		got, _ := fromCSV(t, csv, "", tt.spec)
		if want := `is no date: "05.01.2026 10:30" in data row 1`; !strings.Contains(got, want) || strings.Contains(got, "dateFormat") || !strings.Contains(got, "Write the days in the source as 2026-01-31 10:30:00, or ") {
			t.Errorf("%s: %s", tt.name, got)
		}
		total := func(csv, spec string) string {
			rows, warned := fromCSV(t, csv, "", spec, "ac1", "pl1")
			lines := strings.Split(rows, "|")
			ac1, pl1 := make([]string, len(lines)), make([]string, len(lines))
			for i, line := range lines {
				ac1[i], pl1[i], _ = strings.Cut(line, " ")
			}
			if warned != "" && !strings.Contains(warned, "is in no slot") {
				t.Errorf("%s: warnings %s", tt.name, warned)
			}
			return sumOf(strings.Join(ac1, "|")) + " " + sumOf(strings.Join(pl1, "|"))
		}
		if date := way.FindString(got); date == "" {
			t.Errorf("%s: no way out in %s", tt.name, got)
		} else if sum := total(csv, strings.Replace(tt.spec, "mapping: {", "mapping: { "+date+",", 1)); sum != tt.want {
			t.Errorf("%s with %s: %s, want %s", tt.name, date, sum, tt.want)
		}
		if sum := total(iso, tt.spec); sum != tt.want {
			t.Errorf("%s with times as in the message: %s, want %s", tt.name, sum, tt.want)
		}
	}
	for _, tt := range []struct{ name, csv, options, spec, want string }{
		{"another date", "D;" + strings.ReplaceAll(strings.TrimSuffix(csv, "\n"), "\n", "\n2026-01-01;") + "\n", "", "  where: " + noon + "\n  mapping: { date: D, ac1: N }\n", `row 1, and 2 more. Write the days in the source as 2026-01-31 10:30:00`},
		{"its date", csv, "", "  where: " + noon + "\n  mapping: { date: Tag, ac1: N }\n", `row 1, and 2 more. Write format: "%d.%m.%Y %H:%M" in mapping.date, or write the days in the source as 2026-01-31 10:30:00`},
		{"two forms", csv + "2026-02-07 08:00;1\n", "", "  where: " + noon + "\n  mapping: { ac1: N }\n", `row 1, and 2 more. Write all days of this column in the same form in the source, for example 2026-01-31 or 2026-01-31 10:30:00`},
		{"no times in the cells", "Tag;N\n05.01.2026;1\n", "", "  where: " + noon + "\n  mapping: { ac1: N }\n", `row 1. Set dateFormat: "%d.%m.%Y" and columns: { Tag: DATE } in the DataSource`},
	} {
		if got, _ := fromCSV(t, tt.csv, ", columns: { Tag: VARCHAR }", tt.spec); !strings.HasSuffix(got, tt.want) {
			t.Errorf("%s: %s\nwant %s", tt.name, got, tt.want)
		}
	}
}

// With a dateFormat that has a time, DuckDB reads dates and cuts off the time. So
// the messages for a column with times do not name it for a condition with a time.
func TestMapping_TimesThatDuckDBHasRead(t *testing.T) {
	const (
		us     = "Tag;N\n01/02/2026 10:30:00;10\n02/01/2026 23:00:00;20\n03/01/2026 11:00:00;40\n"
		short  = "Tag;N\n05.01.26 10:30:00;10\n11.01.26 23:00:00;20\n06.02.26 11:00:00;40\n"
		text   = ", columns: { Tag: VARCHAR }"
		ranges = "  where: { Tag: { to: '2026-02-01 12:00' } }\n  mapping: { date: { column: Tag, format: '%s' }, ac1: N }\n"
		keep   = `Keep the text there with columns: { Tag: VARCHAR }`
	)
	day, full := fmt.Sprintf(ranges, "%m/%d/%Y"), fmt.Sprintf(ranges, "%m/%d/%Y %H:%M:%S")
	for _, tt := range []struct{ name, spec, want string }{
		{"format with a day", day, `and not "%m/%d/%Y". ` + keep + `, and write format: "%m/%d/%Y %H:%M:%S" here`},
		{"format with a time", full, `and not "%m/%d/%Y %H:%M:%S". ` + keep},
	} {
		if got, _ := fromCSV(t, us, "", tt.spec); !strings.HasSuffix(got, tt.want) {
			t.Errorf("%s: %s\nwant %s", tt.name, got, tt.want)
		}
	}
	if got, warned := fromCSV(t, us, text, full, "date", "ac1"); got != "2026-01-02 10" || warned != "" {
		t.Errorf("text with the format: %s, warnings %s", got, warned)
	}
	workdir := t.TempDir()
	writeTestFile(t, workdir, "source.yaml", "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: days }\nspec: { type: inline, content: [{ Tag: '01/02/2026 10:30:00', N: 10 }, { Tag: '02/01/2026 23:00:00', N: 20 }] }\n")
	writeTestFile(t, workdir, "dataset.yaml", datasetYAML("  source: days\n"+day))
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Execute(context.Background(), workdir, docs, nil); err == nil || !strings.HasSuffix(err.Error(), "Write the days there as 2026-01-31 10:30:00") {
		t.Errorf("inline: %v", err)
	}
	const noon = "  where: { Tag: { to: '2026-01-11 12:00' } }\n  mapping: { ac1: N }\n"
	const typed = `, dateFormat: "%d.%m.%Y %H:%M:%S", columns: { Tag: DATE }`
	if _, warned := fromCSV(t, short, typed, noon); !strings.HasSuffix(warned, `"0026-01-05" in data row 1, and 2 more. Keep the text with columns: { Tag: VARCHAR } in the DataSource`) {
		t.Errorf("first years: %s", warned)
	}
	if _, warned := fromCSV(t, short, "", noon); !strings.HasSuffix(warned, "so the days can be wrong. Keep the text with columns: { Tag: VARCHAR } in the DataSource") {
		t.Errorf("years: %s", warned)
	}
	if got, _ := fromCSV(t, short, text, noon); !strings.HasSuffix(got, `or read the column with date: { column: Tag, format: "%d.%m.%y %H:%M:%S" }`) {
		t.Errorf("years as text: %s", got)
	}
}

// A day without a time is its midnight, in a text and in a DATE column. So the
// ways out of a message give the same numbers.
func TestMapping_TimesOverDays(t *testing.T) {
	const german, iso = "Tag;N\n05.01.2026;10\n31.01.2026;20\n06.02.2026;40\n", "Tag;N\n2026-01-05;10\n2026-01-31;20\n2026-02-06;40\n"
	const spec = "  mapping: { %sac1: { column: N, where: { Tag: { to: '2026-01-31 12:00' } } }, pp1: { column: N, where: { Tag: { from: '2026-01-31 12:01' } } }, " +
		"pl1: { column: N, where: { Tag: { not: '2026-01-31 12:00' } } }, fc1: { column: N, where: { Tag: '2026-01-31 00:00' } } }\n"
	for _, tt := range []struct{ csv, options, date string }{
		{iso, "", ""},
		{iso, ", columns: { Tag: VARCHAR }", ""},
		{iso, ", columns: { Tag: TIMESTAMP }", ""},
		{german, "", ""},
		{german, `, dateFormat: "%d.%m.%Y", columns: { Tag: DATE }`, ""},
		{german, ", columns: { Tag: VARCHAR }", "date: { column: Tag, format: '%d.%m.%Y', grain: year }, "},
	} {
		if got, _ := fromCSV(t, tt.csv, tt.options, fmt.Sprintf(spec, tt.date), "ac1", "pp1", "pl1", "fc1"); got != "30 40 70 20" {
			t.Errorf("%s%s%s: %s", tt.csv, tt.options, tt.date, got)
		}
	}
}

// One cell that is no day keeps all others from being days. The message names it,
// also when its row is left out or comes after days in another form.
func TestMapping_OneCellIsNoDay(t *testing.T) {
	const (
		days = "where: { Typ: a, Tag: { from: 2026-01-01, to: 2026-01-31 } }"
		csv  = "Typ;Tag;N\na;05.01.2026;10\nb;%s;40\na;06.02.2026;80\n"
		want = `where.Tag: the column "Tag" has a cell that is no date: "05.01.2026" in data row 1, and 1 more. %q in data row 2 is no day in a form that Bino knows. Change this cell in the source to a day in the form of the others or leave it empty, or write a query`
	)
	for _, cell := range []string{"offen", "31.02.2026", "5. Mai 2026", "Q1 2026"} {
		for _, options := range []string{"", ", columns: { Tag: VARCHAR }"} {
			if got, _ := fromCSV(t, fmt.Sprintf(csv, cell), options, "  "+days+"\n  mapping: { ac1: N }\n"); !strings.HasSuffix(got, fmt.Sprintf(want, cell)) {
				t.Errorf("%s: %s", cell, got)
			}
		}
	}
	for _, cell := range []string{"", "07.01.2026"} {
		if got, warned := fromCSV(t, fmt.Sprintf(csv, cell), "", "  "+days+"\n  mapping: { ac1: N }\n", "ac1"); got != "10" || warned != "" {
			t.Errorf("%q in place of the cell: %s, warnings %s", cell, got, warned)
		}
	}
	// The format of date reads the other cells.
	got, _ := fromCSV(t, "Tag;N\nDay 5 of 01/2026;1\n05.01.2026;2\noffen;4\n", "", "  where: { Tag: { from: 2026-01-01 } }\n  mapping: { date: { column: Tag, format: 'Day %d of %m/%Y' }, ac1: N }\n")
	if want := `"05.01.2026" in data row 2, and 1 more. "offen" in data row 3 is no day`; !strings.Contains(got, want) {
		t.Errorf("with a format: %s", got)
	}
}

// DuckDB takes a year with two digits for the year 26, or for a day when it finds
// the form on its own. The column has dates then, so this is a warning.
func TestMapping_YearsWithTwoDigits(t *testing.T) {
	const (
		short = "Region;Tag;N\nNord;05.01.26;10\nNord;25.02.26;40\nNord;13.10.25;100\n"
		split = "  mapping: { ac1: { column: N, where: { Tag: { from: 2026-01-01 } } }, pp1: { column: N, where: { Tag: { to: 2025-12-31 } } } }\n"
		early = `source: the column "Tag" has a day in the year 26: "0026-01-05" in data row 1, and 2 more. Write the years with four digits in the file, or set dateFormat: "%d.%m.%y" in the DataSource when all of them have two`
		found = `source: the column "Tag" has dates that DuckDB has read with the format "%y.%m.%d", which it has found on its own. The year has two digits, so the days can be wrong. Set dateFormat in the DataSource, for example "%d.%m.%y"`
	)
	for _, tt := range []struct{ name, csv, options, spec, rows, warned string }{
		{"typed", short, `, dateFormat: "%d.%m.%Y", columns: { Tag: DATE }`, split, "null 150", early},
		{"locale", short, ", locale: de", split, "null 150", early},
		{"locale as date", short, ", locale: de", "  mapping: { date: Tag, ac1: N, pp1: N }\n", "10 10|40 40|100 100", early},
		{"found", short, "", split, "null 150", found},
		{"found as date", short, "", "  mapping: { date: Tag, ac1: N, pp1: N }\n", "10 10|40 40|100 100", found},
		{"one value", short, "", "  where: { Tag: 2005-01-26 }\n  mapping: { ac1: N, pp1: N }\n", "10 10", found},
		{"right", short, `, dateFormat: "%d.%m.%y"`, split, "50 100", ""},
		{"mixed", "Region;Tag;N\nNord;05.01.2026;10\nNord;25.02.26;40\n", "", split, "10 40", strings.NewReplacer("0026-01-05", "0026-02-25", "data row 1, and 2 more", "data row 2").Replace(early)},
		{"not read as a day", short, "", "  mapping: { category: Tag, ac1: N, pp1: N }\n", "10 10|40 40|100 100", ""},
		// The first day of the year 1 stands for no day in many databases.
		{"no day", "Region;Tag;N\nNord;0001-01-01;1\nNord;2026-01-05;2\n", "", split, "2 1", ""},
	} {
		if got, warned := fromCSV(t, tt.csv, tt.options, tt.spec, "ac1", "pp1"); got != tt.rows || warned != tt.warned {
			t.Errorf("%s: %s, want %s\nwarnings %s\nwant %s", tt.name, got, tt.rows, warned, tt.warned)
		}
	}
}

// A time zone counts as UTC, also when it is in a text, with and without a colon.
// The zone of the machine does not matter.
func TestMapping_ZoneInText(t *testing.T) {
	t.Setenv("TZ", "America/New_York")
	const colon = "Tag;N\n2026-02-01T00:30:00+01:00;1\n2026-02-01T02:30:00+01:00;2\n2026-01-31T23:59:00+00:00;4\n"
	for _, csv := range []string{colon, strings.ReplaceAll(colon, ":00;", "00;"), strings.ReplaceAll(colon, ":00;", ";"), strings.NewReplacer("+", " +", ":00;", "00;").Replace(colon)} {
		format := "'%Y-%m-%dT%H:%M:%S%z'"
		if strings.Contains(csv, " +") {
			format = strings.Replace(format, "%z", " %z", 1)
		}
		for _, tt := range []struct{ options, date, where, want string }{
			{"", "Tag", "{ to: 2026-01-31 }", "5"},
			{", columns: { Tag: VARCHAR }", "Tag", "{ to: 2026-01-31 }", "5"},
			{", columns: { Tag: VARCHAR }", "Tag", "{ to: '2026-01-31 23:45' }", "1"},
			{", columns: { Tag: VARCHAR }", "Tag", "2026-01-31", "5"},
			{", columns: { Tag: VARCHAR }", "{ column: Tag, format: " + format + " }", "{ to: 2026-01-31 }", "5"},
		} {
			if got, _ := fromCSV(t, csv, tt.options, "  where: { Tag: "+tt.where+" }\n  mapping: { ac1: N }\n", "ac1"); tt.date == "Tag" && got != tt.want {
				t.Errorf("%s%s %s: %s, want %s", csv, tt.options, tt.where, got, tt.want)
			}
			if got, _ := fromCSV(t, csv, tt.options, "  where: { Tag: "+tt.where+" }\n  mapping: { date: "+tt.date+", ac1: N }\n", "date", "ac1"); got != "2026-01-31T00:00:00Z "+tt.want && got != "2026-01-31 "+tt.want {
				t.Errorf("%s%s %s as date: %s, want %s", csv, tt.options, tt.where, got, tt.want)
			}
		}
	}
}

// derive needs one row per month. The message says how daily rows become one.
func TestMapping_DeriveOverDays(t *testing.T) {
	const (
		csv  = "Region;Tag;N\nNord;2025-01-03;50\nNord;2025-01-09;100\nNord;2026-01-03;70\nNord;2026-01-20;90\n"
		more = "  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n  period: latest month\n"
		want = "dataset.yaml:7:38: check: mapping.date: duplicate rows for identity {category=Nord, categoryIndex=1} in period 2025-01-01 (grain month). Add grain: month, for example date: { column: Tag, grain: month }, so that they become one row"
	)
	if got, _ := fromCSV(t, csv, "", "  mapping: { category: Region, date: Tag, ac1: N }\n"+more); !strings.HasSuffix(got, want) {
		t.Errorf("got %s\nwant %s", got, want)
	}
	if got, _ := fromCSV(t, csv, "", "  mapping: { category: Region, date: { column: Tag, grain: month }, ac1: N }\n"+more, "ac1", "pp1"); got != "160 150" {
		t.Errorf("with grain: %s", got)
	}
}
