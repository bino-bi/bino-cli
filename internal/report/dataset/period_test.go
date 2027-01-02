package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/period"
	"bino.bi/bino/internal/schema"
	"bino.bi/bino/internal/schema/schematest"
	"bino.bi/bino/pkg/duckdb"
)

// The last actual is in November 2026, the plan goes on to March 2027. The
// date is a text.
const periodQuery = `SELECT strftime(d, '%Y-%m-%d') AS "date", CASE WHEN d < DATE '2026-12-01' THEN year(d) * 100 + month(d) END AS ac1, 7 AS pl1
    FROM (SELECT last_day(unnest(generate_series(DATE '2025-01-01', DATE '2027-03-01', INTERVAL 1 MONTH))::DATE) AS d) ORDER BY d`

func periodProject(t *testing.T, spec string) (string, []config.Document) {
	t.Helper()
	return writeProject(t, datasetYAML("  query: |\n    "+periodQuery+"\n"+spec))
}

func executeRows(t *testing.T, workdir string, docs []config.Document) ([]map[string]any, []Warning) {
	t.Helper()
	results, warnings, err := Execute(context.Background(), workdir, docs, nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, warnings %v", len(results), warnings)
	}
	var rows []map[string]any
	if err := json.Unmarshal(results[0].Data, &rows); err != nil {
		t.Fatal(err)
	}
	return rows, warnings
}

// months returns "first last count" of the rows.
func months(rows []map[string]any) string {
	all := make([]string, 0, len(rows))
	for _, r := range rows {
		all = append(all, r["date"].(string)[:7])
	}
	if len(all) == 0 {
		return "none"
	}
	return fmt.Sprintf("%s %s %d", slices.Min(all), slices.Max(all), len(all))
}

// periodForms has every form of a period. The field, the schema and the SQL
// function must agree on each of them.
var periodForms = []struct {
	yaml string
	// call is the period for the SQL function, empty when it has no such form.
	call string
	want string
}{
	{"2026", "2026", "2026-01 2026-12 12"},
	{`"2026"`, "2026", "2026-01 2026-12 12"},
	{"2026-Q4", "2026-Q4", "2026-10 2026-12 3"},
	{"2026-q4", "2026-q4", "2026-10 2026-12 3"},
	{"2026-09", "2026-09", "2026-09 2026-09 1"},
	{"2027", "2027", "2027-01 2027-03 3"},
	{"latest month", "latest month", "2026-11 2026-11 1"},
	{"latest quarter", "latest quarter", "2026-10 2026-12 3"},
	{"latest year", "latest year", "2026-01 2026-12 12"},
	{"latest 1 month", "latest 1 month", "2026-11 2026-11 1"},
	{"latest 3 months", "latest 3 months", "2026-09 2026-11 3"},
	{"latest 2 quarters", "latest 2 quarters", "2026-07 2026-12 6"},
	{"latest 2 years", "latest 2 years", "2025-01 2026-12 24"},
	{"ytd", "ytd", "2026-01 2026-11 11"},
	{"ytd 2025-09", "ytd 2025-09", "2025-01 2025-09 9"},
	{"{ ytd: 2025-09 }", "ytd 2025-09", "2025-01 2025-09 9"},
	{"{ from: 2025-11, to: 2026-02 }", "", "2025-11 2026-02 4"},
	{"{ from: 2025-Q4, to: 2026 }", "", "2025-10 2026-12 15"},
	{"{ from: 2026-12 }", "", "2026-12 2027-03 4"},
	{"{ to: 2025-Q1 }", "", "2025-01 2025-03 3"},
	{"[2025-01, 2026-Q1, latest month]", "", "2025-01 2026-11 5"},
	// A row that is in two periods of a list comes once.
	{"[ytd, latest month, { from: 2027 }]", "", "2026-01 2027-03 14"},
}

var refusedPeriods = []string{
	"2026-09-01", "2026-09-01T10:00:00Z", "26", "12026", "2026.5", "true", "null", `""`, "2026-13", "2026-9", "2026-Q5", "Q4-2026",
	"latest", "latest months", "latest 0 months", "latest 12345 months", "latest week", "Latest month", "ytd 2026", "ytd 2026-Q3",
	`"from 2026-01"`, `"2026'); DROP TABLE t; --"`, "[]", "{}", "[[2026]]", "[2026, Q1]", "{ ytd: 2026 }", "{ ytd: 2026-09, to: 2026-10 }",
	"{ from: latest month }", "{ from: 2026-09-01 }", "{ until: 2026 }",
}

func TestPeriod_FieldAndFunctionAgree(t *testing.T) {
	for _, tt := range periodForms {
		t.Run(tt.yaml, func(t *testing.T) {
			workdir, docs := periodProject(t, "  period: "+tt.yaml+"\n")
			field, _ := executeRows(t, workdir, docs)
			if got := months(field); got != tt.want {
				t.Errorf("field: %s, want %s", got, tt.want)
			}
			if tt.call == "" {
				return
			}
			workdir, docs = writeProject(t, datasetYAML("  query: |\n    WITH p AS ("+periodQuery+")\n    SELECT * FROM bino_period('p', '"+tt.call+"')\n"))
			if call, _ := executeRows(t, workdir, docs); !reflect.DeepEqual(call, field) {
				t.Errorf("bino_period gives %v, the field %v", call, field)
			}
		})
	}
}

// What the grammar refuses, the schema and the SQL function refuse too.
func TestPeriod_RefusedEverywhere(t *testing.T) {
	ctx := context.Background()
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.DB().ExecContext(ctx, "CREATE TABLE t AS "+periodQuery); err != nil {
		t.Fatal(err)
	}
	for _, value := range refusedPeriods {
		for _, spec := range []string{"  period: " + value, "  periods: { A: " + value + " }"} {
			if err := schema.Validate([]byte(datasetYAML("  query: SELECT 1\n" + spec + "\n"))); err == nil {
				t.Errorf("the schema accepts %s", spec)
			}
		}
		var doc struct{ V any }
		if err := json.Unmarshal(yamlToJSON(t, "V: "+value), &doc); err != nil {
			t.Fatal(err)
		}
		if p, err := period.Parse(doc.V); err == nil {
			t.Errorf("the grammar accepts %s as %v", value, p)
		}
		text, ok := doc.V.(string)
		if !ok {
			continue
		}
		rows, err := s.DB().QueryContext(ctx, "SELECT * FROM bino_period('t', ?)", text)
		if err == nil {
			rows.Next()
			err = rows.Err()
			_ = rows.Close()
		}
		if err == nil || !strings.Contains(err.Error(), "cannot read") {
			t.Errorf("bino_period with %s: %v", value, err)
		}
	}
}

func yamlToJSON(t *testing.T, text string) []byte {
	t.Helper()
	dir := t.TempDir()
	writeTestFile(t, dir, "d.yaml", "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: d }\nspec: { query: x, constants: { c: { "+strings.Replace(text, "V:", "v:", 1)+" } } }\n")
	docs, err := config.LoadDir(context.Background(), dir)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	var doc struct {
		Spec struct {
			Constants struct{ C json.RawMessage }
		}
	}
	if err := json.Unmarshal(docs[0].Raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Spec.Constants.C
}

func TestPeriod_Errors(t *testing.T) {
	for name, tt := range map[string]struct {
		query, spec string
		want        []string
	}{
		"no rows":          {periodQuery, "period: 2031", []string{"period 2031 has no rows", "from 2025-01-31 to 2027-03-31"}},
		"one of a list":    {periodQuery, "period: [2026, 2024-Q1]", []string{"period 2024-Q1 has no rows"}},
		"no rows in range": {periodQuery, "period: { from: 2027-Q2 }", []string{"period from 2027-Q2 has no rows"}},
		"one of periods":   {periodQuery, "periods: { A: 2026, B: 2031-02 }", []string{"periods.B: period 2031-02 has no rows"}},
		"no ac1, periods":  {"SELECT '2026-01-31' AS date, 1 AS pl1", "periods: { \"It's\": ytd }", []string{"periods.It's: period ytd needs a row with a date and an ac1 value"}},
		"no ac1 column":    {"SELECT '2026-01-31' AS date, 1 AS pl1", "period: latest month", []string{"period latest month needs a row with a date and an ac1 value", "such as 2026-09"}},
		"no ac1 value":     {"SELECT '2026-01-31' AS date, NULL::DOUBLE AS ac1", "period: ytd", []string{"period ytd needs a row with a date and an ac1 value"}},
		"no data":          {"SELECT * FROM sales_csv WHERE ac1 < 0", "period: 2026", []string{"period 2026 has no rows, the data has no row with a date"}},
		"no date":          {"SELECT 1 AS ac1", "period: 2026", []string{"period: the dataset has no column date"}},
		"setname exists":   {"SELECT '2026-01-31' AS date, 1 AS ac1, 'x' AS setname", "periods: { A: 2026 }", []string{"already has a column setname"}},
	} {
		t.Run(name, func(t *testing.T) {
			workdir, docs := writeProject(t, datasetYAML("  query: |\n    "+tt.query+"\n  "+tt.spec+"\n"))
			_, _, err := Execute(context.Background(), workdir, docs, nil)
			if err == nil {
				t.Fatal("no error")
			}
			for _, w := range append(tt.want, "dataset sales") {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%q does not contain %q", err, w)
				}
			}
			_, warnings, err := Execute(context.Background(), workdir, docs, warnOpts(true))
			if err != nil || len(warnings) != 1 || !strings.Contains(warnings[0].Message, tt.want[0]) {
				t.Errorf("with ContinueOnQueryError: warnings %v, error %v", warnings, err)
			}
		})
	}
}

// Several periods fail, and the message is always the one of the first name.
func TestPeriods_SameErrorEachTime(t *testing.T) {
	workdir, docs := writeProject(t, datasetYAML("  query: SELECT '2026-01-31' AS date, NULL::DOUBLE AS ac1\n  periods: { A: 2026, B: [2026, 2031, 2032], C: ytd, D: 2033, E: latest month, F: 2034 }\n"))
	for range 20 {
		_, _, err := Execute(context.Background(), workdir, docs, nil)
		if err == nil || !strings.Contains(err.Error(), "periods.B: period 2031 has no rows") {
			t.Fatalf("error %v", err)
		}
	}
}

func TestCompile_PeriodAndPeriods(t *testing.T) {
	err := compileErr(t, map[string]any{"query": "SELECT 1", "period": 2026, "periods": map[string]any{"A": 2026}})
	if !strings.Contains(err.Error(), "period and periods cannot be used together") {
		t.Error(err)
	}
	// A project with such a range does not load. This is for a spec from elsewhere.
	after := map[string]any{"from": "2026-09", "to": "2026-01"}
	if err := compileErr(t, map[string]any{"query": "SELECT 1", "periods": map[string]any{"A": after}}); !strings.Contains(err.Error(), "periods.A: from 2026-09 is after to 2026-01") {
		t.Error(err)
	}
}

// The prior year is read before the period takes it out.
func TestPeriod_AfterDerive(t *testing.T) {
	workdir, docs := periodProject(t, `  derive:
    pp1: { from: ac1, shift: 1 year, grain: month }
    pp2: { from: ac1, shift: 1 month, grain: month }
  period: latest month
`)
	rows, warnings := executeRows(t, workdir, docs)
	want := []map[string]any{{"date": "2026-11-30", "ac1": 202611.0, "pl1": 7.0, "pp1": 202511.0, "pp2": 202610.0}}
	if !reflect.DeepEqual(rows, want) || len(warnings) != 0 {
		t.Errorf("rows %v, warnings %v, want %v", rows, warnings, want)
	}
}

// assert fails for a row outside the period.
func TestPeriod_AssertSeesEveryRow(t *testing.T) {
	spec := `  query: |
    SELECT '2025-01-31' AS date, 1 AS ac1, NULL AS pp1 UNION ALL SELECT '2026-01-31', 2, %d UNION ALL SELECT '2026-02-28', 3, NULL
  assert:
    pp1: { from: ac1, shift: 1 year, grain: month }
  period: latest month
`
	workdir, docs := writeProject(t, datasetYAML(fmt.Sprintf(spec, 5)))
	if _, _, err := Execute(context.Background(), workdir, docs, nil); err == nil || !strings.Contains(err.Error(), "assert pp1: 1 row(s) differ") {
		t.Errorf("error %v", err)
	}
	workdir, docs = writeProject(t, datasetYAML(fmt.Sprintf(spec, 1)))
	if rows, _ := executeRows(t, workdir, docs); months(rows) != "2026-02 2026-02 1" {
		t.Errorf("rows %v", rows)
	}
}

func TestPeriods_OneCopyPerName(t *testing.T) {
	workdir, docs := periodProject(t, `  derive:
    pp1: { from: ac1, shift: 1 year, grain: month }
  periods:
    "It's YTD": ytd
    Month: latest month
  constants: { unit: kEUR }
`)
	rows, _ := executeRows(t, workdir, docs)
	byName := map[string][]map[string]any{}
	for _, r := range rows {
		if r["_unit"] != "kEUR" || r["pp1"] == nil {
			t.Errorf("row %v", r)
		}
		byName[r["setname"].(string)] = append(byName[r["setname"].(string)], r)
	}
	if len(byName) != 2 || months(byName["Month"]) != "2026-11 2026-11 1" || months(byName["It's YTD"]) != "2026-01 2026-11 11" {
		t.Errorf("rows %v", rows)
	}
}

// The query can call bino_period and bino_shift itself, and a source and PRQL
// work as well.
func TestPeriod_EveryKindOfQuery(t *testing.T) {
	workdir, docs := writeProject(t, datasetYAML(`  query: |
    WITH p AS (`+periodQuery+`) SELECT * FROM bino_period('p', '2026')
  derive: { pp1: { from: ac1, shift: 1 month, grain: month } }
  periods: { M: latest month, Q: latest quarter }
`))
	if rows, _ := executeRows(t, workdir, docs); months(rows) != "2026-10 2026-12 4" {
		t.Errorf("bino_period in the query: %v", rows)
	}

	workdir, docs = writeProject(t, datasetYAML("  source: sales_csv\n  period: 2020-Q3\n"))
	rows, _ := executeRows(t, workdir, docs)
	if want := []map[string]any{{"category": "A", "date": "2020-07-31", "ac1": 170.0, "pl1": 1700.0}}; !reflect.DeepEqual(rows, want) {
		t.Errorf("source: %v, want %v", rows, want)
	}

	requirePrql(t)
	workdir, docs = writeProject(t, datasetYAML("  prql: from sales_csv\n  period: ytd\n"))
	if rows, _ := executeRows(t, workdir, docs); months(rows) != "2020-01 2020-07 9" {
		t.Errorf("prql: %v", rows)
	}
}

// A query that ends with a semicolon or a comment works as without a period. The
// white space of a query without one stays, so its view does not change.
func TestPeriod_QueryWithSemicolon(t *testing.T) {
	for _, spec := range []string{"  period: 2020-07\n", "  derive: { pp1: { from: ac1, shift: 1 month, grain: month } }\n",
		"  derive: { ac2: { from: ac1, cumulate: year, grain: month }, ac3: { from: ac2, rolling: 1 month, grain: month } }\n"} {
		for _, end := range []string{";", " ; ", ";;\n\n", " -- all", "\n-- all;"} {
			workdir, docs := writeProject(t, datasetYAML("  query: { $file: q.sql }\n"+spec))
			writeTestFile(t, workdir, "q.sql", "SELECT date, sum(ac1) AS ac1 FROM sales_csv GROUP BY ALL"+end)
			if rows, _ := executeRows(t, workdir, docs); len(rows) == 0 {
				t.Errorf("%q: no rows", end)
			}
		}
	}
	c := compileDoc(t, "sales", map[string]any{"query": "SELECT 1 \n", "period": 2026}, "")
	if want := `CREATE OR REPLACE VIEW "_bino_ds_sales" AS (SELECT 1 ` + "\n)"; c.Setup[0] != want {
		t.Errorf("view %q, want %q", c.Setup[0], want)
	}
}

// The line and the warnings are the same for rows from the cache.
func TestPeriod_LogsWhatLatestIs(t *testing.T) {
	for name, tt := range map[string]struct{ spec, log, warning string }{
		"month":     {"  period: latest month\n", "DataSet sales: period latest month is 2026-11", ""},
		"months":    {"  period: latest 3 months\n", "DataSet sales: period latest 3 months is 2026-09 to 2026-11", ""},
		"year":      {"  period: latest year\n", "DataSet sales: period latest year is 2026", ""},
		"ytd":       {"  period: ytd\n", "DataSet sales: period ytd is 2026-01 to 2026-11", ""},
		"quarter":   {"  period: latest quarter\n", "DataSet sales: period latest quarter is 2026-Q4", "period latest quarter is 2026-Q4, which has actuals for 2 of its 3 months"},
		"periods":   {"  periods: { B: ytd, A: latest 2 quarters, C: 2026, D: ytd }\n", "DataSet sales: period latest 2 quarters is 2026-Q3 to 2026-Q4, ytd is 2026-01 to 2026-11", "period latest 2 quarters is 2026-Q3 to 2026-Q4, and 2026-Q4 has actuals for 2 of its 3 months"},
		"fixed":     {"  period: 2026-Q4\n", "", ""},
		"quarterly": {"  derive: { pp1: { from: ac1, shift: 1 quarter, grain: quarter } }\n  period: latest quarter\n", "DataSet sales: period latest quarter is 2026-Q2", ""},
	} {
		t.Run(name, func(t *testing.T) {
			workdir, docs := periodProject(t, tt.spec)
			if name == "quarterly" {
				workdir, docs = writeProject(t, datasetYAML("  query: SELECT unnest(['2026-01-01', '2026-04-01'])::DATE AS date, 1 AS ac1\n"+tt.spec))
			}
			for _, cached := range []bool{false, true} {
				ctx, buf := captureLogs()
				ctx = WithPeriodLog(WithPeriodLog(ctx))
				var warnings []Warning
				for range 2 { // one line, also for several artefacts
					results, w, err := Execute(ctx, workdir, docs, nil)
					if err != nil || len(results) != 1 {
						t.Fatalf("results %v, error %v", results, err)
					}
					warnings = w
				}
				var want []Warning
				if tt.warning != "" {
					want = []Warning{{DataSet: "sales", Message: tt.warning}}
				}
				if !slices.Equal(warnings, want) {
					t.Errorf("cached %v: warnings %v, want %v", cached, warnings, want)
				}
				if got := buf.String(); strings.Count(got, "DataSet sales") != min(1, len(tt.log)) || !strings.Contains(got, tt.log) {
					t.Errorf("cached %v: log %q, want %q once", cached, got, tt.log)
				}
			}
		})
	}
}

func TestPeriod_LogNeedsAScope(t *testing.T) {
	workdir, docs := periodProject(t, "  period: latest month\n")
	ctx, buf := captureLogs()
	if _, _, err := Execute(ctx, workdir, docs, nil); err != nil || buf.Len() > 0 {
		t.Errorf("log %q, error %v", buf, err)
	}
	var out strings.Builder
	ctx = logx.WithLogger(context.Background(), logx.NewJSON(&out, &out, false))
	if _, _, err := Execute(WithPeriodLog(ctx), workdir, docs, nil); err != nil {
		t.Fatal(err)
	}
	var line struct{ Level, Msg string }
	if err := json.Unmarshal([]byte(out.String()), &line); err != nil || line.Level != "info" || line.Msg != "DataSet sales: period latest month is 2026-11" {
		t.Errorf("JSON log %q: %v", out.String(), err)
	}
}

// A variable with the period works without a value, with a text and with a year.
func TestPeriod_Variable(t *testing.T) {
	for value, want := range map[string]string{"-": "2026-11 2026-11 1", "2025-Q1": "2025-01 2025-03 3", "2025": "2025-01 2025-12 12", "ytd 2026-02": "2026-01 2026-02 2"} {
		t.Setenv("TEST_REPORT_PERIOD", value)
		if value == "-" {
			os.Unsetenv("TEST_REPORT_PERIOD")
		}
		workdir, docs := periodProject(t, "  period: ${TEST_REPORT_PERIOD:latest month}\n")
		if rows, _ := executeRows(t, workdir, docs); months(rows) != want {
			t.Errorf("%s: %s, want %s", value, months(rows), want)
		}
	}
}

// An inline DataSet keeps its period.
func TestPeriod_InlineDataSet(t *testing.T) {
	workdir := t.TempDir()
	writeTestFile(t, workdir, "page.yaml", `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: { name: page }
spec:
  children:
    - kind: Table
      spec:
        dataset:
          query: |
            `+strings.ReplaceAll(periodQuery, "\n", " ")+`
          periods: { M: latest month, Y: { ytd: 2026-02 } }
    - kind: Table
      spec:
        dataset:
          query: |
            `+strings.ReplaceAll(periodQuery, "\n", " ")+`
          period: 2025
`)
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	results, _, err := Execute(context.Background(), workdir, docs, nil)
	if err != nil || len(results) != 2 {
		t.Fatalf("results %v, error %v", results, err)
	}
	got := make([]string, 0, len(results))
	for _, r := range results {
		var rows []map[string]any
		if err := json.Unmarshal(r.Data, &rows); err != nil {
			t.Fatal(err)
		}
		got = append(got, months(rows))
	}
	slices.Sort(got)
	if want := []string{"2025-01 2025-12 12", "2026-01 2026-11 3"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Columns are found without rows, and no period fails for that.
func TestPeriod_ProbeColumns(t *testing.T) {
	_, docs := periodProject(t, "  periods: { A: 2031, B: 2032 }\n  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n")
	cols, err := IntrospectColumns(context.Background(), docs, "sales")
	if want := []string{"date", "ac1", "pl1", "pp1", "setname"}; err != nil || !slices.Equal(cols, want) {
		t.Errorf("columns %v, error %v, want %v", cols, err, want)
	}
}

func TestDataSetSpec_HasEveryField(t *testing.T) {
	schematest.CheckFields(t, "dataSetSpec", dataSetSpec{})
}
