package dataset

import (
	"context"
	"encoding/json"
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
		message = `: the column "Tag" has a cell that is no date: "05.01.26" in data row 2, and 3 more. Set dateFormat in the DataSource to the form of the days, for example "%d.%m.%Y", and columns: { Tag: DATE }`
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
		{"two columns", "A;B;N\n2026-01-01;x;1\n2025-01-01;y;2\n", "", "  where: { A: { from: 2026-01-01 }, B: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n", `where.B: the column "B" has a cell that is no date: "x" in data row 1.`},
		{"year with two digits", "A;N\n05-01-26;1\n", ", columns: { A: VARCHAR }", "  where: { A: { from: 2026-01-01 } }\n  mapping: { ac1: N }\n", `is no date: "05-01-26" in data row 1.`},
		{"date of a year with two digits", "A;N\n05-01-26;1\n", ", columns: { A: VARCHAR }", "  mapping: { date: A, ac1: N }\n", `mapping.date: the column "A" has a cell that is no date: "05-01-26" in data row 1. Write format`},
		{"date without format", csv, text, "  where: { Tag: { from: 2026-01-01 } }\n  mapping: { date: Tag, ac1: N }\n", `Write format in mapping.date, or set dateFormat in the DataSource`},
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
		way  = ` in data row 1, and 1 more. Set dateFormat in the DataSource to the form of the days, for example "%d.%m.%Y", and columns: { Tag: DATE }`
		hint = `no row has Tag = 2026-01-05, and the column has a cell that is no date: "05.01.26"` + way
		some = `Tag = 2026-01-05 does not match a cell that is no date: "05.01.26"` + way
	)
	for _, tt := range []struct{ csv, spec, want string }{
		{csv, "  where: { Tag: { not: 2026-01-05 } }\n  mapping: { ac1: N }\n", "where: " + hint},
		{csv, "  where: { Tag: [2026-01-05, 15.02.26] }\n  mapping: { ac1: N }\n", "where: " + hint},
		{csv, "  mapping: { ac1: { column: N, where: { Tag: { not: [2026-01-05] } } } }\n", "mapping.ac1.where: " + hint},
		{csv, "  mapping: { ac1: { column: N, negate: { Tag: { not: 2026-01-05 } } } }\n", "mapping.ac1.negate: " + hint},
		{csv, "  where: { Tag: { not: nobody } }\n  mapping: { ac1: N }\n", ""},
		{csv + "2026-01-05;5\n", "  where: { Tag: { not: 2026-01-05 } }\n  mapping: { ac1: N }\n", "where: " + some},
		{csv + "2026-01-05;5\n", "  where: { Tag: 2026-01-05 }\n  mapping: { ac1: N }\n", "where: " + some},
		{csv + "2026-01-05;5\n", "  mapping: { ac1: { column: N, negate: { Tag: [2026-01-05, 05.01.26] } } }\n", "mapping.ac1.negate: " + some},
		{csv + "2026-01-05;5\n2026-01-06;5\n", "  mapping: { ac1: { column: N, where: { Tag: { not: [2026-01-05, 2026-01-06] } } }, pl1: N }\n", "mapping.ac1.where: " + some},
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
			if _, err := CheckMapping(ctx, s, c); err == nil || !strings.Contains(err.Error(), `has a cell that is no date: "x" in data row 4. Write the days there as 2026-01-31, or read the column with date: { column: Tag, format: '%d.%m.%Y' }`) {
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
