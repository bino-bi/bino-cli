package dataquery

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

	duckdbdrv "github.com/duckdb/duckdb-go/v2"

	"bino.bi/bino/internal/report/config"
)

// writeProject writes a project with a monthly CSV that misses 2024-03, a
// DataSet with derive setup views and an inline DataSource, and returns its
// documents resolved for introspection.
func writeProject(t *testing.T) (string, []config.Document, config.Ambiguities) {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"data/sales.csv":  "region,date,ac1,code\nNorth,2024-01-01,10.0,1\nSouth,2024-01-01,20.0,2\nNorth,2024-02-01,30.0,3\nNorth,2024-04-01,40.0,4\nSouth,2024-05-01,50.5,5\n",
		"secret.txt":      "do not read\n",
		"data/secret.csv": "token,v\nhunter2,1\n",
		"sources.yaml": `
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales_csv
spec:
  type: csv
  path: ./data/sales.csv
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: regions
spec:
  type: inline
  inline:
    content:
      - { region: North, manager: Ann }
      - { region: South, manager: Bob }
`,
		"datasets.yaml": `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: monthly
spec:
  query: SELECT region AS category, "date", ac1, CAST(code AS VARCHAR) AS code FROM sales_csv
  derive:
    pp1: { from: ac1, shift: 1 month, grain: month }
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: direct
spec:
  query: SELECT * FROM read_csv('ROOT/data/secret.csv')
`,
	}
	for name, content := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		content = strings.ReplaceAll(content, "ROOT", filepath.ToSlash(root))
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDirWithOptions(context.Background(), root, config.LoadOptions{Lenient: true})
	if err != nil {
		t.Fatal(err)
	}
	docs, amb := config.ResolveForIntrospection(docs)
	return root, docs, amb
}

func TestQueryGroupByReturnsTypes(t *testing.T) {
	_, docs, amb := writeProject(t)
	res, err := Query(context.Background(), docs, amb, "SELECT region, sum(ac1) AS total, count(*) AS n FROM sales_csv GROUP BY region ORDER BY region", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Limit != DefaultLimit || res.Truncated {
		t.Fatalf("limit=%d truncated=%v", res.Limit, res.Truncated)
	}
	want := []string{"region VARCHAR", "total DOUBLE", "n BIGINT"}
	for i, c := range res.Columns {
		if got := c.Name + " " + c.Type; got != want[i] {
			t.Errorf("column %d = %q, want %q", i, got, want[i])
		}
	}
	if len(res.Rows) != 2 || res.Rows[0][0] != "North" || res.Rows[0][1] != 80.0 {
		t.Fatalf("rows = %v", res.Rows)
	}
}

func TestQueryDataSetAndInlineByName(t *testing.T) {
	_, docs, amb := writeProject(t)
	res, err := Query(context.Background(), docs, amb, `SELECT m.category, r.manager, sum(m.ac1), sum(m.pp1) FROM monthly m JOIN regions r ON r.region = m.category WHERE m."date" = DATE '2024-02-01' GROUP BY ALL ORDER BY 1`, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 2 || res.Rows[0][1] != "Ann" || res.Rows[0][2] != 30.0 || res.Rows[0][3] != 10.0 {
		t.Fatalf("rows = %v", res.Rows)
	}
}

func TestQueryDataSetWithPeriod(t *testing.T) {
	root, _, _ := writeProject(t)
	if err := os.WriteFile(filepath.Join(root, "period.yaml"), []byte("apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: last }\nspec: { source: sales_csv, period: latest month }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, err := config.LoadDirWithOptions(context.Background(), root, config.LoadOptions{Lenient: true})
	if err != nil {
		t.Fatal(err)
	}
	docs, amb := config.ResolveForIntrospection(docs)
	res, err := Query(context.Background(), docs, amb, `SELECT region, ac1 FROM last`, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || res.Rows[0][0] != "South" || res.Rows[0][1] != 50.5 {
		t.Fatalf("rows = %v", res.Rows)
	}
}

func TestQueryDataSetWithMapping(t *testing.T) {
	root, _, _ := writeProject(t)
	const head = "---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: "
	if err := os.WriteFile(filepath.Join(root, "mapping.yaml"), []byte(
		head+"plain }\nspec: { source: sales_csv, where: { code: [1, 3] }, mapping: { category: region, ac1: ac1 } }\n"+
			head+"prior }\nspec: { source: regions, mapping: { category: region, ac1: { count: true } }, constants: { unit: n } }\n"+
			head+"derived }\nspec: { source: sales_csv, mapping: { category: region, date: date, ac1: ac1 }, derive: { pp1: { from: ac1, shift: 1 month, grain: month } } }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, err := config.LoadDirWithOptions(context.Background(), root, config.LoadOptions{Lenient: true})
	if err != nil {
		t.Fatal(err)
	}
	docs, amb := config.ResolveForIntrospection(docs)
	for query, want := range map[string]string{
		"SELECT category, categoryIndex, ac1 FROM plain":                                  "[[North 1 40]]",
		"SELECT category, ac1 FROM prior ORDER BY 1":                                      "[[North 1] [South 1]]",
		"SELECT category, ac1, pp1 FROM derived WHERE \"date\" = '2024-02-01' ORDER BY 1": "[[North 30 10] [South <nil> 20]]",
	} {
		res, err := Query(context.Background(), docs, amb, query, 10)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		if got := fmt.Sprint(res.Rows); got != want {
			t.Errorf("%s: %s, want %s", query, got, want)
		}
	}
}

// A copy of a big source can go to the disk before the session is locked. DuckDB
// does not change the place for that later.
func TestLockAfterASpill(t *testing.T) {
	ctx := context.Background()
	docs := []config.Document{{Kind: "DataSet", Name: "big", Raw: []byte(`{"spec": {"source": "numbers", "mapping": {"category": "K", "ac1": "N"}}}`)}}
	s, err := openSession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, stmt := range []string{"SET GLOBAL memory_limit = '60MB'", "SET GLOBAL threads = 2", "CREATE VIEW numbers AS SELECT 'a text that is longer ' || i % 100 AS K, i AS N FROM range(5000000) AS r(i)"} {
		if _, err := s.conn.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	queries, err := s.prepare(ctx, docs, nil, []*config.Document{&docs[0]})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.lock(ctx); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM ("+queries["big"]+")").Scan(&rows); err != nil || rows != 100 {
		t.Errorf("%d rows, %v", rows, err)
	}
}

// The limits hold for the copy too. A mapping whose source has no room for one
// still gives its rows.
func TestCopyOverTheLimits(t *testing.T) {
	ctx := context.Background()
	docs := []config.Document{{Kind: "DataSet", Name: "big", Raw: []byte(`{"spec": {"source": "numbers", "mapping": {"category": "K", "ac1": "N"}}}`)}}
	s, err := openSession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var disk string
	if err := s.conn.QueryRowContext(ctx, "SELECT current_setting('max_temp_directory_size')").Scan(&disk); err != nil || disk != "953.6 MiB" {
		t.Errorf("the copy can use %s of the disk, %v", disk, err)
	}
	for _, stmt := range []string{"SET GLOBAL memory_limit = '60MB'", "SET GLOBAL max_temp_directory_size = '20MB'", "SET GLOBAL threads = 2", "CREATE VIEW numbers AS SELECT 'a text that is longer ' || i % 100 AS K, i AS N FROM range(5000000) AS r(i)"} {
		if _, err := s.conn.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	queries, err := s.prepare(ctx, docs, nil, []*config.Document{&docs[0]})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.lock(ctx); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM ("+queries["big"]+")").Scan(&rows); err != nil || rows != 100 {
		t.Errorf("%d rows, %v", rows, err)
	}
	var tables int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM duckdb_tables()").Scan(&tables); err != nil || tables != 0 {
		t.Errorf("%d tables are left, %v", tables, err)
	}
}

func TestMappingWarnings(t *testing.T) {
	root, _, _ := writeProject(t)
	if err := os.WriteFile(filepath.Join(root, "mapping.yaml"), []byte("apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: mapped }\nspec: { source: sales_csv, mapping: { ac1: { column: ac1, where: { region: North } } } }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, err := config.LoadDirWithOptions(context.Background(), root, config.LoadOptions{Lenient: true})
	if err != nil {
		t.Fatal(err)
	}
	docs, amb := config.ResolveForIntrospection(docs)
	const want = "with region = South are in no slot"
	res, err := Query(context.Background(), docs, amb, "SELECT m.ac1 FROM mapped AS m, sales_csv", 10)
	if err != nil || len(res.Notes) != 1 || !strings.HasPrefix(res.Notes[0], "DataSet mapped: ") || !strings.Contains(res.Notes[0], want) {
		t.Errorf("notes %q, %v", res.Notes, err)
	}
	for _, name := range []string{"mapped", "sales_csv"} {
		i := slices.IndexFunc(docs, func(d config.Document) bool { return d.Name == name })
		p, err := ProfileData(context.Background(), docs, amb, &docs[i], 0)
		has := slices.ContainsFunc(p.Warnings, func(w string) bool { return strings.Contains(w, want) })
		if err != nil || has != (name == "mapped") {
			t.Errorf("%s: warnings %q, %v", name, p.Warnings, err)
		}
	}
}

func TestQueryTruncates(t *testing.T) {
	_, docs, amb := writeProject(t)
	res, err := Query(context.Background(), docs, amb, "SELECT * FROM sales_csv ORDER BY ac1;", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 2 || !res.Truncated {
		t.Fatalf("rows=%d truncated=%v", len(res.Rows), res.Truncated)
	}
}

func TestQueryLimitAboveMaximum(t *testing.T) {
	_, docs, amb := writeProject(t)
	_, err := Query(context.Background(), docs, amb, "SELECT 1", MaxLimit+1)
	if err == nil || !strings.Contains(err.Error(), "above the maximum of 1000") {
		t.Fatalf("err = %v", err)
	}
}

func TestQueryBinderErrorVerbatim(t *testing.T) {
	_, docs, amb := writeProject(t)
	_, err := Query(context.Background(), docs, amb, "SELECT no_such_column FROM sales_csv", 0)
	if err == nil || !strings.HasPrefix(err.Error(), "Binder Error: Referenced column \"no_such_column\" not found") {
		t.Fatalf("err = %v", err)
	}
}

func TestQueryRefusals(t *testing.T) {
	root, docs, amb := writeProject(t)
	secret := filepath.ToSlash(filepath.Join(root, "secret.txt"))
	out := filepath.ToSlash(filepath.Join(root, "data", "out.csv"))
	cases := []struct {
		sql, want string
	}{
		{"INSERT INTO sales_csv VALUES ('x', DATE '2024-01-01', 1, '1')", "only one SELECT statement"},
		{"COPY (SELECT * FROM sales_csv) TO '" + out + "'", "only one SELECT statement"},
		{"ATTACH '" + filepath.ToSlash(filepath.Join(root, "data", "x.db")) + "' AS x", "only one SELECT statement"},
		{"CREATE TABLE t AS SELECT 1", "only one SELECT statement"},
		{"SET enable_external_access = true", "only one SELECT statement"},
		{"SELECT 1; SELECT 2", "2 statements found"},
		{"SELECT 1; COPY (SELECT 1) TO '" + out + "'", "only one SELECT statement"},
		{"SELECT * FROM read_csv('/etc/passwd')", "table function read_csv() is not allowed"},
		{"SELECT * FROM read_text('" + secret + "')", "table function read_text() is not allowed"},
		{"SELECT count(*) FROM glob('" + filepath.ToSlash(root) + "/*')", "table function glob() is not allowed"},
		{"SELECT * FROM duckdb_secrets()", "table function duckdb_secrets() is not allowed"},
		{"SELECT region FROM sales_csv WHERE region IN (SELECT content FROM read_text('" + secret + "'))", "table function read_text() is not allowed"},
		{"SELECT * FROM '" + secret + "'", "unknown table"},
		{"SELECT * FROM memory.main.sales_csv", "qualified table name"},
		{"SELECT * FROM duckdb_settings", "unknown table"},
		{"WITH duckdb_databases AS (SELECT * FROM duckdb_databases) SELECT * FROM duckdb_databases", "unknown table"},
		{"DESCRIBE sales_csv", "DESCRIBE, SUMMARIZE and SHOW are not allowed"},
		{"SELEC 1", "Parser Error: syntax error"},
		{`WITH RECURSIVE "` + filepath.ToSlash(root) + `/data/secret.csv"(token, v) AS (SELECT * FROM "` + filepath.ToSlash(root) + `/data/secret.csv" UNION ALL SELECT token, v FROM "` + filepath.ToSlash(root) + `/data/secret.csv" WHERE false) SELECT * FROM "` + filepath.ToSlash(root) + `/data/secret.csv", sales_csv`, "CTE name"},
		{"WITH RECURSIVE duckdb_constraints(x) AS (SELECT 1 FROM duckdb_constraints UNION ALL SELECT 1 FROM duckdb_constraints WHERE false) SELECT * FROM duckdb_constraints", `unknown table "duckdb_constraints"`},
		{"WITH RECURSIVE t(x) AS (SELECT table_name FROM information_schema.tables UNION ALL SELECT x FROM t WHERE false) SELECT * FROM t", "qualified table name"},
	}
	for _, c := range cases {
		_, err := Query(context.Background(), docs, amb, c.sql, 0)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.sql, err, c.want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "data", "out.csv")); !os.IsNotExist(err) {
		t.Errorf("a refused COPY wrote a file: %v", err)
	}
}

func TestQueryCTEAndRecursiveCTE(t *testing.T) {
	_, docs, amb := writeProject(t)
	res, err := Query(context.Background(), docs, amb, "WITH t AS (SELECT region FROM sales_csv), r(n) AS (SELECT 1) SELECT count(*) FROM t, r", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Rows[0][0] != int64(5) {
		t.Fatalf("rows = %v", res.Rows)
	}
	if _, err := Query(context.Background(), docs, amb, "WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM c WHERE n < 3) SELECT * FROM c", 0); err != nil {
		t.Fatal(err)
	}
}

// TestLockedSessionBlocksFiles checks the session gate on its own, without
// the SQL check in front of it: outside the data directory nothing reads,
// and the configuration cannot be changed back.
func TestLockedSessionBlocksFiles(t *testing.T) {
	root, docs, amb := writeProject(t)
	ctx := context.Background()
	s, err := openSession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	target := newCatalog(docs).entries["sales_csv"].doc
	if _, err := s.prepare(ctx, docs, amb, []*config.Document{target}); err != nil {
		t.Fatal(err)
	}
	if err := s.lock(ctx); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM sales_csv").Scan(&n); err != nil || n != 5 {
		t.Fatalf("view: n=%d err=%v", n, err)
	}
	secret := filepath.ToSlash(filepath.Join(root, "secret.txt"))
	sibling := filepath.ToSlash(filepath.Join(root, "data", "secret.csv"))
	for _, q := range []string{
		"SELECT * FROM read_text('" + secret + "')",
		"SELECT * FROM read_csv('" + sibling + "')",
		"SELECT * FROM '" + sibling + "'",
		"SELECT * FROM read_csv('/etc/passwd')",
		"SELECT * FROM glob('/etc/*')",
		"SET GLOBAL enable_external_access = true",
		"SET GLOBAL allowed_directories = ['/']",
		"LOAD spatial",
	} {
		if _, err := s.conn.ExecContext(ctx, q); err == nil {
			t.Errorf("%s: no error on the locked session", q)
		}
	}
	for setting, want := range map[string]string{"threads": "2", "max_temp_directory_size": "953.6 MiB", "enable_external_access": "false", "lock_configuration": "true"} {
		var got string
		if err := s.conn.QueryRowContext(ctx, "SELECT CAST(current_setting('"+setting+"') AS VARCHAR)").Scan(&got); err != nil || !strings.Contains(got, want) {
			t.Errorf("%s = %q (%v), want %q", setting, got, err, want)
		}
	}
	// The plan check on its own refuses a scan the targets do not make.
	err = checkPlan(ctx, s.conn, "SELECT * FROM duckdb_constraints", []*config.Document{target}, map[string]string{"sales_csv": "SELECT * FROM sales_csv"})
	if err == nil || !strings.Contains(err.Error(), "duckdb_constraints") {
		t.Errorf("checkPlan: %v", err)
	}
	if err := checkPlan(ctx, s.conn, "SELECT region FROM sales_csv", []*config.Document{target}, map[string]string{"sales_csv": "SELECT * FROM sales_csv"}); err != nil {
		t.Errorf("checkPlan of a view: %v", err)
	}
}

func TestQueryDataSetReadingAFileDirectly(t *testing.T) {
	_, docs, amb := writeProject(t)
	_, err := Query(context.Background(), docs, amb, "SELECT * FROM direct", 0)
	if err == nil || !strings.Contains(err.Error(), "Permission Error") || !strings.Contains(err.Error(), "only through DataSources") {
		t.Fatalf("err = %v", err)
	}
}

func TestAcquireRespectsContext(t *testing.T) {
	releases := make([]func(), 0, maxConcurrent)
	for range maxConcurrent {
		r, err := acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, r)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := acquire(ctx); err == nil {
		t.Fatal("acquire succeeded with every slot taken")
	}
	for _, r := range releases {
		r()
	}
	r, err := acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r()
}

func TestNormalizeTimes(t *testing.T) {
	inf := time.Date(5881580, time.July, 11, 0, 0, 0, 0, time.UTC)
	got, err := json.Marshal([]any{normalize(inf), normalize([]any{inf}), normalizeTyped(inf, "DATE")})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != `["infinity",["infinity"],"infinity"]` {
		t.Errorf("infinity = %s", got)
	}
	var m duckdbdrv.OrderedMap
	m.Set(inf, inf)
	got, err = json.Marshal(normalize(duckdbdrv.Union{Value: m, Tag: "m"}))
	if err != nil {
		t.Fatalf("marshal map: %v", err)
	}
	if string(got) != `{"infinity":"infinity"}` {
		t.Errorf("map = %s", got)
	}
	d := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	if got := normalizeTyped(d, "DATE"); got != "2024-03-01" {
		t.Errorf("DATE = %v", got)
	}
	if got := normalizeTyped(time.Date(1, 1, 1, 10, 11, 12, 500_000_000, time.UTC), "TIME"); got != "10:11:12.5" {
		t.Errorf("TIME = %v", got)
	}
	if got := normalizeTyped(d.Add(90*time.Minute), "TIMESTAMP"); got != "2024-03-01T01:30:00Z" {
		t.Errorf("TIMESTAMP = %v", got)
	}
}

func TestQueryCapsCellsAndResultSize(t *testing.T) {
	_, docs, amb := writeProject(t)
	ctx := context.Background()
	res, err := Query(ctx, docs, amb, "SELECT '"+strings.Repeat("x", 10000)+"' AS s, ['"+strings.Repeat("y", 5000)+"'] AS l", 0)
	if err != nil {
		t.Fatal(err)
	}
	for i, cell := range res.Rows[0] {
		str, _ := cell.(string)
		enc, _ := json.Marshal(str)
		if len(enc) > maxCellBytes+len(cutMark) || len(enc) < maxCellBytes-8 || !strings.HasSuffix(str, cutMark) {
			t.Errorf("cell %d: %d encoded bytes, want it cut to %d", i, len(enc), maxCellBytes)
		}
	}
	if len(res.Notes) != 1 || !strings.Contains(res.Notes[0], "2 cells") {
		t.Errorf("notes = %v", res.Notes)
	}

	res, err = Query(ctx, docs, amb, "WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM c WHERE n < 1000) SELECT n, '"+strings.Repeat("x", 4000)+"' FROM c", MaxLimit)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated || len(res.Rows) >= 1000 || len(res.Rows) < 400 || len(res.Notes) == 0 {
		t.Fatalf("rows=%d truncated=%v notes=%v", len(res.Rows), res.Truncated, res.Notes)
	}
}

func TestQueryInterruptedAtTimeout(t *testing.T) {
	_, docs, amb := writeProject(t)
	old := queryCallTimeout
	queryCallTimeout = time.Second
	t.Cleanup(func() { queryCallTimeout = old })
	from := "sales_csv a"
	for i := range 13 {
		from += fmt.Sprintf(", sales_csv t%d", i)
	}
	start := time.Now()
	_, err := Query(context.Background(), docs, amb, "SELECT count(*) FROM "+from, 0)
	if took := time.Since(start); err == nil || took > 4*time.Second {
		t.Fatalf("err=%v after %v", err, took)
	}
}

// TestQueryRefusesSizeBuilders covers every bypass the earlier size checks
// let through: the functions are refused whatever their arguments.
func TestQueryRefusesSizeBuilders(t *testing.T) {
	_, docs, amb := writeProject(t)
	for q, want := range map[string]string{
		"SELECT count(*) FROM (SELECT unnest(generate_series(1, 3000000000)) x)": "generate_series is not allowed",
		"SELECT len(range(0, 10000000 * 100))":                                   "range is not allowed",
		"SELECT len(range(0, 10000000000::BIGINT))":                              "range is not allowed",
		"SELECT len(range(3))":                                                   "range is not allowed",
		"SELECT length(repeat(repeat('x', 1000), 200000))":                       "repeat is not allowed",
		"SELECT repeat(region, 2) FROM sales_csv":                                "repeat is not allowed",
		"SELECT length(lpad('x', 2000000, ' '))":                                 "lpad is not allowed",
		"SELECT length(rpad('x', 5, ' '))":                                       "rpad is not allowed",
		"SELECT len(list_resize([1], 20000000))":                                 "list_resize is not allowed",
		"SELECT len(array_resize([1], n)) FROM (SELECT 5 AS n)":                  "array_resize is not allowed",
		"SELECT length(printf('%100000000d', 1))":                                "printf is not allowed",
		"SELECT length(format('{:>100000000}', 'x'))":                            "format is not allowed",
		"SELECT len(list_transform([1, 2], x -> x + 1))":                         "list_transform is not allowed",
		"SELECT len(list_filter([1, 2], lambda x: x > 1))":                       "list_filter is not allowed",
		"SELECT list_reduce([1, 2], (a, b) -> a + b)":                            "list_reduce is not allowed",
		"SELECT len([x * 2 FOR x IN [1, 2] IF x > 1])":                           "is not allowed in query_data",
		"SELECT len([[y FOR y IN [1, 2]] FOR x IN [1, 2]])":                      "is not allowed in query_data",
		"SELECT list_sort([1, 2], x -> -x)":                                      "lambda functions",
	} {
		if _, err := Query(context.Background(), docs, amb, q, 0); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", q, err, want)
		}
	}
}

func TestQueryOrdinarySQLStillWorks(t *testing.T) {
	_, docs, amb := writeProject(t)
	q := `SELECT region,
	date_trunc('quarter', "date") AS q,
	strftime("date", '%Y-%m') AS ym,
	upper(region) || '-' || lower(substr(region, 1, 2)) AS label,
	CASE WHEN ac1 > 20 THEN 'big' ELSE 'small' END AS size,
	sum(ac1) OVER (PARTITION BY region ORDER BY "date") AS running,
	count(*) FILTER (WHERE ac1 > 20) OVER () AS big_rows,
	string_split('a,b', ',') AS parts
FROM sales_csv ORDER BY region, "date"`
	res, err := Query(context.Background(), docs, amb, q, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 5 || res.Rows[0][2] != "2024-01" || res.Rows[0][3] != "NORTH-no" || res.Rows[2][5] != 80.0 {
		t.Fatalf("rows = %v", res.Rows)
	}
}

func TestCutJSONMatchesEncoding(t *testing.T) {
	inputs := []string{
		strings.Repeat("<", 5000),
		strings.Repeat("ä€ \"\\\n\x01", 900),
		strings.Repeat("ok\xff\xfe", 3000),
		"short <&>",
	}
	for _, in := range inputs {
		head, size, cut := cutJSON(in, maxCellBytes)
		enc, _ := json.Marshal(head)
		if len(enc) != size || size > maxCellBytes || (cut && size < maxCellBytes-6) {
			t.Errorf("cutJSON: encoded %d, reported %d, cut %v", len(enc), size, cut)
		}
		out, n, _ := capCell(in)
		enc, _ = json.Marshal(out)
		if len(enc) != n || n > maxCellBytes+len(cutMark) {
			t.Errorf("capCell: encoded %d, reported %d", len(enc), n)
		}
	}
}

func TestQueryBudgetInsideAWideRow(t *testing.T) {
	_, docs, amb := writeProject(t)
	old := maxResultBytes
	maxResultBytes = 10 << 10
	t.Cleanup(func() { maxResultBytes = old })
	cols := make([]string, 10)
	for i := range cols {
		cols[i] = fmt.Sprintf("'%s' AS c%d", strings.Repeat("<", 4000), i)
	}
	res, err := Query(context.Background(), docs, amb, "SELECT "+strings.Join(cols, ", ")+" FROM sales_csv", 0)
	if err != nil {
		t.Fatal(err)
	}
	enc, _ := json.Marshal(res.Rows)
	if !res.Truncated || len(res.Rows) != 1 || len(enc) > maxResultBytes+maxCellBytes+len(cutMark)*10 || res.Rows[0][9] != cutMark {
		t.Fatalf("rows=%d truncated=%v bytes=%d notes=%v", len(res.Rows), res.Truncated, len(enc), res.Notes)
	}
}

func TestQueryCapsColumns(t *testing.T) {
	_, docs, amb := writeProject(t)
	cols := make([]string, maxColumns+50)
	for i := range cols {
		cols[i] = fmt.Sprintf("%d AS c%d", i, i)
	}
	res, err := Query(context.Background(), docs, amb, "SELECT "+strings.Join(cols, ", "), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Columns) != maxColumns || len(res.Rows[0]) != maxColumns || len(res.Notes) == 0 {
		t.Fatalf("columns=%d cells=%d notes=%v", len(res.Columns), len(res.Rows[0]), res.Notes)
	}
}

func TestQueryRefusesTheCellsThatTheBuildRefuses(t *testing.T) {
	root, _, _ := writeProject(t)
	head := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: mapped }\nspec:\n  source: sales_csv\n  mapping: { date: date, ac1: region }\n"
	for _, more := range []string{"", "  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n"} {
		if err := os.WriteFile(filepath.Join(root, "mapped.yaml"), []byte(head+more), 0o644); err != nil {
			t.Fatal(err)
		}
		docs, err := config.LoadDirWithOptions(context.Background(), root, config.LoadOptions{Lenient: true})
		if err != nil {
			t.Fatal(err)
		}
		docs, amb := config.ResolveForIntrospection(docs)
		const want = `DataSet mapped: check: mapping.ac1: the column "region" has a cell that is no number`
		if res, err := Query(context.Background(), docs, amb, `SELECT count(*) FROM mapped`, 10); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("query: err = %v, result = %v", err, res)
		}
		i := slices.IndexFunc(docs, func(d config.Document) bool { return d.Name == "mapped" })
		if res, err := ProfileData(context.Background(), docs, amb, &docs[i], 0); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("profile: err = %v, result = %v", err, res)
		}
	}
}

func TestQueryRefusesWhatTheBuildRefuses(t *testing.T) {
	root, _, _ := writeProject(t)
	doc := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: twice }\nspec:\n  query: SELECT region, \"date\", ac1 FROM sales_csv UNION ALL SELECT region, \"date\", ac1 FROM sales_csv\n  derive: { ac2: { from: ac1, cumulate: year, grain: month } }\n"
	if err := os.WriteFile(filepath.Join(root, "twice.yaml"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, err := config.LoadDirWithOptions(context.Background(), root, config.LoadOptions{Lenient: true})
	if err != nil {
		t.Fatal(err)
	}
	docs, amb := config.ResolveForIntrospection(docs)
	res, err := Query(context.Background(), docs, amb, `SELECT sum(ac2) FROM twice`, 10)
	if err == nil || !strings.Contains(err.Error(), "DataSet twice: check: duplicate rows for identity") {
		t.Errorf("err = %v, result = %v", err, res)
	}
}
