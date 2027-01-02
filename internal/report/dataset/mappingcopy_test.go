package dataset

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/pkg/duckdb"
)

func mappingSession(t *testing.T, setup ...string) *duckdb.Session {
	t.Helper()
	s, err := duckdb.OpenSession(context.Background(), duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	for _, stmt := range setup {
		if _, err := s.DB().ExecContext(context.Background(), stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	return s
}

// queryLines returns the rows of a query in their order.
func queryLines(t *testing.T, s *duckdb.Session, query string) []string {
	t.Helper()
	rows, err := s.DB().QueryContext(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	scanned, columns, _, err := scanRows(rows, 0)
	if err != nil {
		t.Fatal(err)
	}
	return rowLines(t, scanned, columns...)
}

func wantNoTables(t *testing.T, s *duckdb.Session, what string) {
	t.Helper()
	if left := queryLines(t, s, "SELECT table_name FROM duckdb_tables() WHERE starts_with(table_name, '"+ViewPrefix+"')"); len(left) > 0 {
		t.Errorf("%s: tables %v are left", what, left)
	}
}

// The SQL that an author can paste reads the source, and a run reads a copy of it.
// Both give the same rows in the same order, also when several threads read.
func TestMappingCopy_SameRowsAsThePrintedSQL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.csv")
	s := mappingSession(t, "SET threads = 8",
		// A new region comes all over the file, and not in the order of its number.
		`COPY (SELECT 'R' || (i // 150 * 7919 % 4001) AS Region, 'K' || (i * 31 % 13) AS Konto, DATE '2024-01-01' + (i % 700)::INTEGER AS Tag,
			CASE i % 3 WHEN 0 THEN 'Ist' WHEN 1 THEN 'Plan' ELSE 'Hochrechnung' END AS Version,
			CASE WHEN i % 50 = 0 THEN NULL ELSE (i % 1000) / 8 END AS Umsatz, CASE WHEN i % 7 = 0 THEN '' ELSE ' ' || i || ' ' END AS Text
			FROM range(600000) AS r(i)) TO `+sqlText(path)+" (HEADER true, DELIMITER ';')",
		"CREATE VIEW big AS SELECT * FROM read_csv("+sqlText(path)+", delim = ';', types = {'Text': 'VARCHAR'})")
	for name, spec := range map[string]map[string]any{
		"plain": {"category": "Region", "date": map[string]any{"column": "Tag", "grain": "month"}, "ac1": "Umsatz", "pl1": "Text"},
		"order": {"category": map[string]any{"column": "Region", "order": []any{"R9", "none", "R1"}}, "rowGroup": "Konto",
			"ac1": map[string]any{"column": "Umsatz", "where": map[string]any{"Version": "Ist"}, "negate": map[string]any{"Konto": "K3"}},
			"pl1": map[string]any{"count": true, "where": map[string]any{"Tag": map[string]any{"from": "2024-05-01"}}}},
	} {
		for _, where := range []map[string]any{nil, {"Konto": map[string]any{"not": "K5"}, "Version": []any{"Ist", "Plan"}}} {
			c := compileDoc(t, "sales", map[string]any{"source": "big", "mapping": spec, "where": where}, "")
			printed := c.Query
			if _, err := RunRowsSetup(context.Background(), s, &c); err != nil {
				t.Fatal(err)
			}
			if c.Query == printed || !strings.Contains(printed, `row_number() OVER () AS _bino_row FROM "big"`) {
				t.Errorf("%s: the run reads %s, and the printed SQL is %s", name, c.Query, printed)
			}
			got, want := queryLines(t, s, c.Query), queryLines(t, s, printed)
			if len(want) < 4000 || !slices.Equal(got, want) {
				t.Errorf("%s: %d rows, want the %d of the printed SQL in their order", name, len(got), len(want))
			}
			if err := c.DropRows(context.Background(), s); err != nil {
				t.Error(err)
			}
			wantNoTables(t, s, name)
		}
	}
}

// Each row of the source is read once for the checks, their messages and the
// result. A question about the columns reads none.
func TestMappingCopy_ReadsEachRowOnce(t *testing.T) {
	ctx := context.Background()
	s := mappingSession(t, "CREATE SEQUENCE reads", "CREATE VIEW counted AS SELECT 'R' || i AS Region, CASE WHEN i = 7 THEN 'x' ELSE i::VARCHAR END AS Text, DATE '2026-01-01' AS Tag, nextval('reads') AS N FROM range(10) AS r(i)")
	var before int64
	reads := func() int64 {
		var now int64
		if err := s.DB().QueryRowContext(ctx, "SELECT nextval('reads')").Scan(&now); err != nil {
			t.Fatal(err)
		}
		defer func() { before = now }()
		return now - before - 1
	}
	reads()
	slot := func(column, region string) map[string]any {
		return map[string]any{"column": column, "where": map[string]any{"Region": region}}
	}
	derive := map[string]any{"pp1": map[string]any{"from": "ac1", "shift": "1 year", "grain": "month"}}
	for name, tt := range map[string]struct {
		spec    map[string]any
		columns int64 // rows that a question about the columns reads
		want    string
	}{
		"in no slot":    {map[string]any{"mapping": map[string]any{"ac1": slot("N", "R1")}}, 0, "in no slot"},
		"missing value": {map[string]any{"mapping": map[string]any{"ac1": "N"}, "where": map[string]any{"Region": []any{"R1", "R22"}}}, 0, "no row has Region = R22"},
		"bad cell":      {map[string]any{"mapping": map[string]any{"ac1": "Text", "pl1": "N"}}, 0, `"x" in data row 8`},
		"derive":        {map[string]any{"mapping": map[string]any{"ac1": "N", "date": "Tag", "category": "Region"}, "derive": derive}, 10, ""},
	} {
		tt.spec["source"] = "counted"
		c := compileDoc(t, "sales", tt.spec, "")
		if err := RunSetup(ctx, s, c); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if n := reads(); n != tt.columns {
			t.Errorf("%s: a question about the columns reads %d rows, want %d", name, n, tt.columns)
		}
		warnings, err := RunRowsSetup(ctx, s, &c)
		if err != nil {
			warnings = append(warnings, err.Error())
		} else {
			queryLines(t, s, c.Query)
		}
		if n := reads(); n != 10 {
			t.Errorf("%s: %d rows are read, want each of the 10 once", name, n)
		}
		if !strings.Contains(strings.Join(warnings, "\n"), tt.want) {
			t.Errorf("%s: %q, want %q", name, warnings, tt.want)
		}
	}
}

// No table stays, whatever ends the run.
func TestMappingCopy_LeavesNoTable(t *testing.T) {
	s := mappingSession(t)
	for spec, fault := range map[string]string{
		"{ ac1: N }": "", "{ ac1: N, category: K }": "", "{ ac1: K }": "no number", "{ date: K }": "no date", "{ ac1: M }": "has no column",
	} {
		workdir, docs := mappingProject(t, "K;N\na;1\nb;2\n", "  source: sales_csv\n  mapping: "+spec+"\n")
		_, _, err := Execute(context.Background(), workdir, docs, &ExecuteOptions{Session: s, NoCache: true})
		if fault == "" && err != nil || fault != "" && (err == nil || !strings.Contains(err.Error(), fault)) {
			t.Errorf("%s: error %v, want %q", spec, err, fault)
		}
		wantNoTables(t, s, spec)
	}

	// The time is over while DuckDB makes the copy.
	if _, err := s.DB().ExecContext(context.Background(), "CREATE VIEW endless AS SELECT i AS N FROM range(1000000000000) AS r(i)"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	c := compileDoc(t, "sales", map[string]any{"source": "endless", "mapping": map[string]any{"ac1": "N"}}, "")
	if _, err := RunRowsSetup(ctx, s, &c); err == nil || ctx.Err() == nil {
		t.Errorf("error %v, and the context has %v", err, ctx.Err())
	}
	wantNoTables(t, s, "cancelled")
}

// DuckDB numbers the rows of a table in rowid. A source can have a column with
// this name, two names that differ only in case can be one column, and a mapping
// that counts needs no column.
func TestMappingCopy_Columns(t *testing.T) {
	const csv = "rowid;c1;N\n9;b;1\n9;a;2\n3;b;4\n"
	wantLines(t, "rowid", mapped(t, csv, "  source: sales_csv\n  mapping: { category: rowid, rowGroup: C1, subCategory: c1, ac1: N }\n", "category", "categoryIndex", "rowGroup", "subCategory", "ac1"),
		"9 1 b b 1", "9 1 a a 2", "3 2 b b 4")
	wantLines(t, "count", mapped(t, csv, "  source: sales_csv\n  mapping: { category: { value: all }, ac1: { count: true } }\n", "category", "ac1"), "all 3")
	message, _ := faultOf(t, "RowID;N\n9;1\n9;x\n", "  source: sales_csv\n  mapping: { category: RowID, ac1: N }\n")
	if !strings.Contains(message, `"x" in data row 2`) {
		t.Errorf("error %s", message)
	}
}

// A copy must have room in the memory. A bigger file is read as the printed SQL
// does it, and so is a Parquet file, which DuckDB reads fast.
func TestMappingCopy_OnlyWhereItHelps(t *testing.T) {
	ctx := context.Background()
	s := mappingSession(t)
	workdir, docs := mappingProject(t, "", "  source: sales_csv\n  mapping: { category: K, ac1: N }\n",
		"apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: packed }\nspec: { type: csv, path: sales.csv.gz, delimiter: \";\" }\n",
		"apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: columnar }\nspec: { type: parquet, path: sales.parquet }\n")
	file := sqlText(filepath.Join(workdir, "sales.csv"))
	setup := func(stmt string) {
		t.Helper()
		if _, err := s.DB().ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	setup("COPY (SELECT CASE i % 2 WHEN 0 THEN 'a' ELSE 'b' END AS K, i % 2 + 1 AS N, DATE '2026-01-01' AS D, md5(i::VARCHAR) AS Code FROM range(500000) AS r(i)) TO " + file + " (DELIMITER ';')")
	setup("COPY (FROM read_csv(" + file + ", delim = ';')) TO " + sqlText(filepath.Join(workdir, "sales.parquet")))
	setup("COPY (FROM read_csv(" + file + ", delim = ';')) TO " + sqlText(filepath.Join(workdir, "sales.csv.gz")) + " (DELIMITER ';')")
	if diags, err := datasource.RegisterViews(ctx, s, docs, nil); err != nil || len(diags) > 0 {
		t.Fatal(diags, err)
	}
	for _, tt := range []struct {
		source, memory string
		copies         bool
	}{
		{"sales_csv", "1GB", true}, {"sales_csv", "50MB", false}, {"SALES_CSV", "50MB", false}, {"packed", "1GB", true}, {"packed", "200MB", false}, {"columnar", "1GB", false},
	} {
		setup("SET memory_limit = '" + tt.memory + "'")
		for name, derive := range map[string]any{"plain": nil, "derive": map[string]any{"pp1": map[string]any{"from": "ac1", "shift": "1 year", "grain": "month"}}} {
			spec := map[string]any{"source": tt.source, "mapping": map[string]any{"category": "K", "ac1": "N", "date": "D"}}
			if derive != nil {
				spec["derive"] = derive
			}
			c := compileDoc(t, "sales", spec, "")
			before := len(c.Setup) + len(c.Query)
			if _, err := RunRowsSetup(ctx, s, &c); err != nil {
				t.Fatal(err)
			}
			if copies := len(c.Setup)+len(c.Query) != before; copies != tt.copies {
				t.Errorf("%s of %s with %s: copied %v, want %v", name, tt.source, tt.memory, copies, tt.copies)
			}
			if got := queryLines(t, s, "SELECT category, ac1 FROM ("+c.Query+")"); !slices.Equal(got, []string{"a 250000", "b 500000"}) {
				t.Errorf("%s of %s with %s: rows %v", name, tt.source, tt.memory, got)
			}
			if err := c.DropRows(ctx, s); err != nil {
				t.Error(err)
			}
		}
	}
}

// Nobody knows the size of a table in a database before it is read. Without room
// for its copy, the mapping reads the source.
func TestMappingCopy_NoRoom(t *testing.T) {
	ctx := context.Background()
	s := mappingSession(t, "SET memory_limit = '60MB'", "SET max_temp_directory_size = '20MB'", "SET threads = 2",
		"CREATE VIEW numbers AS SELECT 'a text that is longer ' || i % 100 AS K, i AS N, CASE i % 2 WHEN 0 THEN 'Ist' ELSE 'Plan' END AS V FROM range(5000000) AS r(i)")
	c := compileDoc(t, "sales", map[string]any{"source": "numbers", "mapping": map[string]any{"category": "K", "ac1": map[string]any{"column": "N", "where": map[string]any{"V": "Ist"}}}}, "")
	warnings, err := RunRowsSetup(ctx, s, &c)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "in no slot") {
		t.Errorf("warnings %q", warnings)
	}
	wantNoTables(t, s, "no room")
	if rows := queryLines(t, s, c.Query); len(rows) != 100 {
		t.Errorf("%d rows, want 100", len(rows))
	}
}

// Questions at the same time share the memory, so their copies wait for each
// other. A mapping without a copy does not wait.
func TestMappingCopy_WaitsForTheOthers(t *testing.T) {
	s := mappingSession(t, "CREATE VIEW numbers AS SELECT i AS N FROM range(10) AS r(i)")
	for range cap(copySlots) {
		copySlots <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	spec := map[string]any{"source": "numbers", "mapping": map[string]any{"ac1": "N"}}
	c := compileDoc(t, "sales", spec, "")
	if _, err := RunRowsSetup(ctx, s, &c); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v, want that the time is over", err)
	}
	for range cap(copySlots) {
		<-copySlots
	}
	c = compileDoc(t, "sales", spec, "")
	if _, err := RunRowsSetup(context.Background(), s, &c); err != nil {
		t.Error(err)
	}
	if len(copySlots) != 0 {
		t.Error("the slot is not free after the copy")
	}
}

// A preview also shows rows for a name that the schema refuses.
func TestMappingCopy_NameWithQuotes(t *testing.T) {
	ctx := context.Background()
	s := mappingSession(t, "CREATE VIEW numbers AS SELECT 'a' AS K, i AS N FROM range(10) AS r(i)")
	for _, name := range []string{`q"uo`, `a\b`, "it's"} {
		c := compileDoc(t, name, map[string]any{"source": "numbers", "mapping": map[string]any{"category": "K", "ac1": "N"}}, "")
		if _, err := RunRowsSetup(ctx, s, &c); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		wantLines(t, name, queryLines(t, s, c.Query), "a 1 45")
		if err := c.DropRows(ctx, s); err != nil {
			t.Error(err)
		}
		wantNoTables(t, s, name)
	}
}
