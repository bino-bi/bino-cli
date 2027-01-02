package dataset

import (
	"context"
	"path/filepath"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

// typedRows writes the rows of query to a parquet or Excel file, runs the
// DataSet over it and returns the columns of each row.
func typedRows(t *testing.T, kind, query, spec string, columns ...string) []string {
	t.Helper()
	ctx := context.Background()
	workdir := t.TempDir()
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Skip("duckdb options:", err)
	}
	s, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		t.Skip("open session:", err)
	}
	defer s.Close()
	format, file := "(FORMAT parquet)", filepath.Join(workdir, "typed.parquet")
	if kind == "excel" {
		if err := s.InstallAndLoadExtensions(ctx, []string{"excel"}); err != nil {
			t.Skip("excel extension unavailable:", err)
		}
		format, file = "(FORMAT xlsx, HEADER true)", filepath.Join(workdir, "typed.xlsx")
	}
	if _, err := s.DB().ExecContext(ctx, "COPY ("+query+") TO "+sqlText(file)+" "+format); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, workdir, "source.yaml", "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: typed }\nspec: { type: "+kind+", path: ./"+filepath.Base(file)+" }\n")
	writeTestFile(t, workdir, "dataset.yaml", datasetYAML("  source: typed\n"+spec))
	docs, err := config.LoadDir(ctx, workdir)
	if err != nil {
		t.Fatal(err)
	}
	rows, warnings := executeRows(t, workdir, docs)
	for _, w := range warnings {
		t.Errorf("warning %v", w)
	}
	return rowLines(t, rows, columns...)
}

// A spreadsheet has only numbers with a fraction. The text of a number has no
// ".0" and no zeros at the end, also where order, format or a warning reads it.
func TestMapping_NumbersAsText(t *testing.T) {
	for _, kind := range []string{"excel", "parquet"} {
		t.Run(kind, func(t *testing.T) {
			const query = "SELECT * FROM (VALUES (2025::DOUBLE, 20260131::DOUBLE, '2.10', 5), (2026::DOUBLE, 20260228::DOUBLE, '4000.0', 7)) AS v(Jahr, Tag, Konto, N)"
			wantLines(t, "year", typedRows(t, kind, query, "  mapping: { category: { column: Jahr, order: [2026, 2025] }, setname: Jahr, rowGroup: Konto, date: { column: Tag, format: '%Y%m%d' }, ac1: N }\n",
				"category", "categoryIndex", "setname", "rowGroup", "date", "ac1"),
				"2025 2 2025 2.10 2026-01-31 5",
				"2026 1 2026 4000.0 2026-02-28 7",
			)
			wantLines(t, "month with a year", typedRows(t, kind, "SELECT 2026::DOUBLE AS Jahr, 'Feb 26' AS Monat, 5 AS N", "  mapping: { date: { column: Monat, year: Jahr }, ac1: N }\n", "date", "ac1"), "2026-02-01 5")
		})
	}
	const query = "SELECT * FROM (VALUES (2.1::DECIMAL(9,3), 1e16::DOUBLE, 1.5::FLOAT, 7::HUGEINT, 1), (-4000::DECIMAL(9,3), 1e15::DOUBLE, 0::FLOAT, NULL, 2)) AS v(a, b, c, d, n)"
	wantLines(t, "other types", typedRows(t, "parquet", query, "  mapping: { category: { column: a, order: [2.1] }, rowGroup: b, subCategory: c, columnGroup: d, _raw: a, ac1: n }\n",
		"category", "categoryIndex", "rowGroup", "subCategory", "columnGroup", "_raw", "ac1"),
		"2.1 1 1e+16 1.5 7 2.1 1",
		"-4000 2 1000000000000000 0 null -4000 2",
	)
}

// A day in a where is the whole day of a column with a time. A column with a
// time zone has its days in UTC, in each zone that the machine can have.
func TestMapping_WhereWithTimes(t *testing.T) {
	for kind, literal := range map[string]string{"TIMESTAMP": "", "TIMESTAMPTZ": "+00"} {
		query := "SELECT * FROM (VALUES (" + kind + " '2025-12-31 23:30:00" + literal + "', 1), (" + kind + " '2026-01-01 00:30:00" + literal + "', 2), (" +
			kind + " '2026-01-31 14:30:00" + literal + "', 4), (" + kind + " '2026-02-01 00:00:00" + literal + "', 8), (NULL, 16)) AS v(Tag, n)"
		for _, zone := range []string{"UTC", "Europe/Berlin", "America/New_York"} {
			t.Setenv("TZ", zone)
			for where, want := range map[string]string{
				"{ from: 2026-01-01, to: 2026-01-31 }": "6",
				"{ from: 2026-01-01 }":                 "14",
				"{ to: 2025-12-31 }":                   "1",
				"2026-01-31":                           "4",
				"[2025-12-31, 2026-02-01, null]":       "25",
				"{ not: 2026-01-31 }":                  "27",
				"{ not: [2026-01-31, null] }":          "11",
				"2026-01-31 14:30":                     "4",
				"{ from: '2026-01-01 00:30:00', to: '2026-01-31 14:29:59' }": "2",
				"{ from: '2025-12-31T23:30:00', to: 2026-01-01 }":            "3",
			} {
				wantLines(t, kind+" "+zone+" "+where, typedRows(t, "parquet", query, "  mapping: { ac1: n }\n  where: { Tag: "+where+" }\n", "ac1"), want)
			}
			if kind == "TIMESTAMPTZ" {
				wantLines(t, "text in "+zone, typedRows(t, "parquet", query, "  mapping: { category: Tag, ac1: n }\n  where: { Tag: 2026-01-31 }\n", "category"), "2026-01-31 14:30:00")
			}
		}
	}
}

// A FLOAT has fewer digits than a DOUBLE, so 2.1 is a little less there.
func TestMapping_RangeOverFloats(t *testing.T) {
	const query = "SELECT * FROM (VALUES (2.1::FLOAT, 1), (2.2::FLOAT, 2), (2.3::FLOAT, 4), (NULL, 8)) AS v(F, n)"
	for where, want := range map[string]string{
		"{ from: 2.1, to: 2.3 }": "7",
		"{ from: 2.1 }":          "7",
		"{ to: 2.2 }":            "3",
		"{ from: 2.3 }":          "4",
		"[2.1, 2.3]":             "5",
	} {
		wantLines(t, where, typedRows(t, "parquet", query, "  mapping: { ac1: n }\n  where: { F: "+where+" }\n", "ac1"), want)
	}
}
