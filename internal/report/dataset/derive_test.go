package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/schema"
	"bino.bi/bino/pkg/duckdb"
)

// runningCSV ends in 2026-03 for the actuals and in 2026-05 for the plan. Full
// has 1, 2, 3 ... in every month. Gap has 10 and no row in 2026-02. Ended has
// 100 until 2025-06. New has 1000 from 2026-02.
func runningCSV() string {
	var b strings.Builder
	b.WriteString("region,date,ac1,pl1\n")
	for i := range 17 {
		date := monthEnd(2025, i).Format(time.DateOnly)
		if i < 15 {
			fmt.Fprintf(&b, "Full,%s,%d,5\n", date, i+1)
			if i != 13 {
				fmt.Fprintf(&b, "Gap,%s,10,\n", date)
			}
		} else {
			fmt.Fprintf(&b, "Full,%s,,5\n", date)
		}
		if i < 6 {
			fmt.Fprintf(&b, "Ended,%s,100,\n", date)
		}
		if i == 13 || i == 14 {
			fmt.Fprintf(&b, "New,%s,1000,\n", date)
		}
	}
	return b.String()
}

// monthEnd is the last day of the month i months after January of year.
func monthEnd(year, i int) time.Time {
	return time.Date(year, time.Month(i+2), 0, 0, 0, 0, 0, time.UTC)
}

const runningQuery = `  query: SELECT region, "date", ac1::DOUBLE AS ac1, pl1::DOUBLE AS pl1 FROM sales_csv
`

func runningProject(t *testing.T, csv, spec string) (string, []config.Document) {
	t.Helper()
	workdir := t.TempDir()
	writeTestFile(t, workdir, "sales.csv", csv)
	writeTestFile(t, workdir, "source.yaml", salesSource)
	writeTestFile(t, workdir, "dataset.yaml", datasetYAML(spec))
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	return workdir, docs
}

// slotValues returns slot by "region 2006-01". A row without a value is nil.
func slotValues(t *testing.T, rows []map[string]any, slot string) map[string]any {
	t.Helper()
	out := map[string]any{}
	for _, r := range rows {
		key := fmt.Sprintf("%v %s", r["region"], r["date"].(string)[:7])
		if _, ok := out[key]; ok {
			t.Errorf("two rows for %s", key)
		}
		v, ok := r[slot]
		if !ok {
			t.Fatalf("row %v has no %s", r, slot)
		}
		out[key] = v
	}
	return out
}

func checkValues(t *testing.T, rows []map[string]any, slot string, want map[string]any) {
	t.Helper()
	got := slotValues(t, rows, slot)
	for key, w := range want {
		if v, ok := got[key]; !ok || v != w {
			t.Errorf("%s of %s = %v (row %v), want %v", slot, key, v, ok, w)
		}
	}
}

func TestDerive_EachFormAlone(t *testing.T) {
	tests := []struct {
		name, derive, slot string
		want               map[string]any
	}{
		{"year", "ac2: { from: ac1, cumulate: year, grain: month }", "ac2", map[string]any{
			"Full 2025-01": 1.0, "Full 2025-12": 78.0, "Full 2026-01": 13.0, "Full 2026-03": 42.0,
			"Full 2026-04": nil, "Full 2026-05": nil, // only plan
			"Gap 2026-02": 10.0, "Gap 2026-03": 20.0, // a month without a row
			"Ended 2025-12": 600.0, "Ended 2026-01": nil, "Ended 2026-03": nil,
			"New 2026-02": 1000.0, "New 2026-03": 2000.0,
		}},
		{"quarter", "ac2: { from: ac1, cumulate: quarter, grain: month }", "ac2", map[string]any{
			"Full 2025-03": 6.0, "Full 2025-04": 4.0, "Full 2025-12": 33.0, "Full 2026-01": 13.0, "Ended 2025-07": nil, "Gap 2026-03": 20.0,
		}},
		{"month", "ac2: { from: ac1, cumulate: month, grain: month }", "ac2", map[string]any{
			"Full 2025-03": 3.0, "Full 2026-03": 15.0, "Gap 2026-02": nil,
		}},
		{"none", "ac2: { from: ac1, cumulate: none, grain: month }", "ac2", map[string]any{
			"Full 2025-12": 78.0, "Full 2026-03": 120.0, "Full 2026-04": nil, "Ended 2026-03": 600.0, "New 2026-03": 2000.0,
		}},
		{"rolling months", "ac3: { from: ac1, rolling: 12 months, grain: month }", "ac3", map[string]any{
			"Full 2025-11": nil, "Full 2025-12": 78.0, "Full 2026-03": 114.0, "Full 2026-04": nil,
			"Gap 2026-03": 110.0, "Ended 2026-03": 300.0, "New 2026-02": 1000.0, "New 2026-03": 2000.0,
		}},
		{"rolling year", "ac3: { from: ac1, rolling: 1 year, grain: month }", "ac3", map[string]any{"Full 2025-11": nil, "Full 2026-03": 114.0}},
		{"plan goes on", "pl2: { from: pl1, cumulate: year, grain: month }", "pl2", map[string]any{"Full 2026-03": 15.0, "Full 2026-05": 25.0, "Ended 2025-06": nil}},
		{"shift", "pp1: { from: ac1, shift: 1 year, grain: month }", "pp1", map[string]any{"Full 2026-03": 3.0, "Ended 2026-03": 100.0, "New 2026-03": nil, "Full 2026-04": 4.0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			workdir, docs := runningProject(t, runningCSV(), runningQuery+"  derive:\n    "+tt.derive+"\n")
			rows, warnings := executeRows(t, workdir, docs)
			if len(warnings) != 0 {
				t.Errorf("warnings %v", warnings)
			}
			checkValues(t, rows, tt.slot, tt.want)
		})
	}
}

func TestDerive_Chain(t *testing.T) {
	workdir, docs := runningProject(t, runningCSV(), runningQuery+`  derive:
    ac2: { from: ac1, cumulate: year, grain: month }
    ac3: { from: ac1, rolling: 12 months, grain: month }
    pp2: { from: ac2, shift: 1 year, grain: month }
  period: latest month
`)
	rows, _ := executeRows(t, workdir, docs)
	if len(rows) != 4 {
		t.Errorf("%d rows, want one for each region", len(rows))
	}
	checkValues(t, rows, "ac1", map[string]any{"Full 2026-03": 15.0, "Gap 2026-03": 10.0, "Ended 2026-03": nil, "New 2026-03": 1000.0})
	checkValues(t, rows, "ac2", map[string]any{"Full 2026-03": 42.0, "Gap 2026-03": 20.0, "Ended 2026-03": nil, "New 2026-03": 2000.0})
	checkValues(t, rows, "ac3", map[string]any{"Full 2026-03": 114.0, "Gap 2026-03": 110.0, "Ended 2026-03": 300.0, "New 2026-03": 2000.0})
	checkValues(t, rows, "pp2", map[string]any{"Full 2026-03": 6.0, "Gap 2026-03": 30.0, "Ended 2026-03": 300.0, "New 2026-03": nil})
}

// A slot can read one with a later name.
func TestDerive_OrderFollowsFrom(t *testing.T) {
	workdir, docs := runningProject(t, runningCSV(), runningQuery+`  derive:
    ac2: { from: ac4, cumulate: year, grain: month }
    ac4: { from: ac1, rolling: 2 months, grain: month }
    pp1: { from: pp3, shift: 1 year, grain: month }
    pp3: { from: ac1, shift: 1 month, grain: month }
`)
	rows, _ := executeRows(t, workdir, docs)
	// ac4 in 2026 is 12+13, 13+14, 14+15.
	checkValues(t, rows, "ac2", map[string]any{"Full 2026-03": 81.0, "Full 2026-01": 25.0})
	checkValues(t, rows, "pp1", map[string]any{"Full 2026-03": 2.0, "Full 2026-01": nil})
}

func TestDerive_InlineDataSet(t *testing.T) {
	workdir := t.TempDir()
	writeTestFile(t, workdir, "sales.csv", runningCSV())
	writeTestFile(t, workdir, "source.yaml", salesSource)
	writeTestFile(t, workdir, "page.yaml", `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: { name: page }
spec:
  children:
    - kind: Table
      spec:
        dataset:
        `+runningQuery+`          dependencies: [sales_csv]
          derive:
            pp2: { from: ac2, shift: 1 year, grain: month }
            ac2: { from: ac1, cumulate: year, grain: month }
            ac3: { from: ac1, rolling: 12 months, grain: month }
          period: latest month
`)
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := executeRows(t, workdir, docs)
	checkValues(t, rows, "ac2", map[string]any{"Full 2026-03": 42.0})
	checkValues(t, rows, "ac3", map[string]any{"Full 2026-03": 114.0})
	checkValues(t, rows, "pp2", map[string]any{"Full 2026-03": 6.0})
}

// Two DataSets fill the same slot in one session, and run there twice.
func TestDerive_SameSlotInTwoDataSets(t *testing.T) {
	ctx := context.Background()
	workdir, _ := runningProject(t, runningCSV(), runningQuery+"  derive: { ac2: { from: ac1, cumulate: year, grain: month } }\n  period: 2026-03\n")
	writeTestFile(t, workdir, "other.yaml", strings.Replace(datasetYAML(runningQuery+"  derive: { ac2: { from: ac1, cumulate: none, grain: month }, ac3: { from: ac2, cumulate: none, grain: month } }\n  period: 2026-03\n"), "name: sales", "name: other", 1))
	docs, err := config.LoadDir(ctx, workdir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for range 2 {
		results, warnings, err := Execute(ctx, workdir, docs, &ExecuteOptions{Session: s, NoCache: true})
		if err != nil || len(results) != 2 {
			t.Fatalf("results %d, warnings %v, error %v", len(results), warnings, err)
		}
		for _, r := range results {
			want := map[string]string{"sales": `"ac2":42`, "other": `"ac2":120`}[r.Name]
			if !strings.Contains(string(r.Data), want) {
				t.Errorf("%s: no %s in %s", r.Name, want, r.Data)
			}
		}
	}
}

// zoneQuery has dates with a time zone near the end of a month. A is in April
// for a machine in Berlin and in March in UTC, which is what counts for a sum.
const zoneQuery = `  query: |
    SELECT * FROM (VALUES
      ('A', TIMESTAMPTZ '2025-03-31 23:00:00+00', 10.0), ('B', TIMESTAMPTZ '2025-04-10 00:00:00+00', 1.0),
      ('A', TIMESTAMPTZ '2025-04-30 23:00:00+00', 30.0),
      ('A', TIMESTAMPTZ '2026-04-10 00:00:00+00', 20.0), ('B', TIMESTAMPTZ '2026-04-10 00:00:00+00', 2.0)) t(region, "date", ac1)
`

func TestDerive_TimeZone(t *testing.T) {
	ctx := context.Background()
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tt := range []struct {
		name, spec string
		want       map[string]map[string]any
	}{
		{"a shift of a sum", "derive: { ac2: { from: ac1, cumulate: year, grain: month }, pp2: { from: ac2, shift: 1 year, grain: month } }",
			map[string]map[string]any{"ac2": {"A 2026-04": 20.0, "B 2026-04": 2.0}, "pp2": {"A 2026-04": 40.0, "B 2026-04": 1.0}}},
		{"a shift next to a sum", "derive: { ac2: { from: ac1, rolling: 1 month, grain: month }, pp1: { from: ac1, shift: 1 year, grain: month } }",
			map[string]map[string]any{"ac2": {"A 2026-04": 20.0}, "pp1": {"A 2026-04": 30.0, "B 2026-04": 1.0}}},
		{"an assert next to a sum", "derive: { ac2: { from: ac1, cumulate: year, grain: month } }\n  assert: { pp1: { from: ac1, shift: 1 year, grain: month } }",
			map[string]map[string]any{"ac2": {"A 2026-04": 20.0}}},
	} {
		query := zoneQuery
		if strings.Contains(tt.spec, "assert") {
			query = strings.Replace(query, "SELECT *", "SELECT *, CASE ac1 WHEN 20 THEN 30.0 WHEN 2 THEN 1.0 END AS pp1", 1)
		}
		workdir, docs := runningProject(t, runningCSV(), query+"  "+tt.spec+"\n  period: 2026-04\n")
		for _, zone := range []string{"UTC", "Europe/Berlin", "America/New_York"} {
			if _, err := s.DB().ExecContext(ctx, "SET TimeZone = '"+zone+"'"); err != nil {
				t.Fatal(err)
			}
			results, _, err := Execute(ctx, workdir, docs, &ExecuteOptions{Session: s, NoCache: true})
			if err != nil {
				t.Errorf("%s, %s: %v", tt.name, zone, err)
				continue
			}
			var rows []map[string]any
			if err := json.Unmarshal(results[0].Data, &rows); err != nil {
				t.Fatal(err)
			}
			if len(rows) != 2 {
				t.Errorf("%s, %s: %d rows, want 2: %v", tt.name, zone, len(rows), rows)
			}
			for slot, want := range tt.want {
				checkValues(t, rows, slot, want)
			}
		}
	}
}

// A shift next to a sum has its own macro. The DataSet without a sum keeps the
// one that cuts the months in the zone of the machine.
func TestDerive_ShiftWithAndWithoutSum(t *testing.T) {
	ctx := context.Background()
	query := strings.Replace(zoneQuery, "2025-04-30 23:00:00+00", "2025-05-30 00:00:00+00", 1)
	workdir, _ := runningProject(t, runningCSV(), query+"  derive: { ac2: { from: ac1, cumulate: year, grain: month }, pp1: { from: ac1, shift: 1 year, grain: month } }\n  period: 2026-04\n")
	writeTestFile(t, workdir, "other.yaml", strings.Replace(datasetYAML(query+"  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n  period: 2026-04\n"), "name: sales", "name: other", 1))
	docs, err := config.LoadDir(ctx, workdir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.DB().ExecContext(ctx, "SET TimeZone = 'Europe/Berlin'"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		results, _, err := Execute(ctx, workdir, docs, &ExecuteOptions{Session: s, NoCache: true})
		if err != nil || len(results) != 2 {
			t.Fatalf("results %d, error %v", len(results), err)
		}
		for _, r := range results {
			var rows []map[string]any
			if err := json.Unmarshal(r.Data, &rows); err != nil {
				t.Fatal(err)
			}
			checkValues(t, rows, "pp1", map[string]any{"A 2026-04": map[string]any{"sales": nil, "other": 10.0}[r.Name], "B 2026-04": 1.0})
		}
	}
}

func TestDerive_ProbeColumns(t *testing.T) {
	_, docs := runningProject(t, runningCSV(), runningQuery+"  derive: { ac2: { from: ac1, cumulate: year, grain: month }, pp2: { from: ac2, shift: 1 year, grain: month } }\n")
	cols, err := IntrospectColumns(context.Background(), docs, "sales")
	if want := []string{"region", "date", "ac1", "pl1", "ac2", "pp2"}; err != nil || !slices.Equal(cols, want) {
		t.Errorf("columns %v, error %v, want %v", cols, err, want)
	}
}

func TestDerive_Refused(t *testing.T) {
	tests := []struct{ derive, want string }{
		{"ac2: { from: ac1, grain: month }", "derive ac2: needs one of shift, cumulate and rolling"},
		{"ac2: { from: ac1, cumulate: year, rolling: 1 year, grain: month }", "derive ac2: has cumulate and rolling, use only one of them"},
		{"pp2: { from: ac1, shift: 1 year, cumulate: year, grain: month }", "derive pp2: has shift and cumulate, use only one of them"},
		{"ac2: { from: ac1, shift: 1 year, grain: month }", `derive: "ac2" is not a previous-period slot (pp1..pp4)`},
		{"pl2: { from: ac1, cumulate: year, grain: month }", "derive pl2: a sum of ac1 is an actual and not a plan, use one of the slots ac1 to ac4"},
		{"ac2: { from: pl1, rolling: 1 year, grain: month }", "derive ac2: a sum of pl1 is a plan and not an actual, use one of the slots pl1 to pl4"},
		{"fc2: { from: pp1, rolling: 1 year, grain: month }", "derive fc2: a sum of pp1 is a previous period and not a forecast, use one of the slots pp1 to pp4"},
		{"ac5: { from: ac1, cumulate: year, grain: month }", `derive: "ac5" is not a scenario slot`},
		{"ac2: { from: revenue, cumulate: year, grain: month }", `derive ac2: from "revenue" is not a scenario slot`},
		{"ac2: { from: ac1, cumulate: week, grain: month }", `derive ac2: cumulate "week" must be one of year, quarter, month, none`},
		{"ac2: { from: ac1, rolling: twelve months, grain: month }", `derive ac2: rolling "twelve months" must be a number from 1 to 9999 and one of day, week, month, quarter, year, for example '12 months'`},
		{"ac2: { from: ac1, rolling: 1 week, grain: month }", `derive ac2: rolling "1 week" does not fit grain month, use months, quarters or years`},
		{"ac2: { from: ac1, cumulate: year, grain: fortnight }", `derive ac2: grain "fortnight" must be one of day, week, month, quarter, year`},
		{"ac2: { from: ac2, cumulate: year, grain: month }", "derive ac2: from is the slot itself"},
		{"ac2: { from: ac3, cumulate: year, grain: month }, ac3: { from: ac2, cumulate: year, grain: month }", "derive: these slots read each other in a circle: ac2 from ac3, ac3 from ac2"},
		{"ac2: { from: ac4, cumulate: year, grain: month }, ac3: { from: ac2, cumulate: year, grain: month }, ac4: { from: ac3, cumulate: year, grain: month }, pp1: { from: ac2, shift: 1 year, grain: month }",
			"derive: these slots read each other in a circle: ac2 from ac4, ac4 from ac3, ac3 from ac2"},
		{"ac2: { from: ac1, cumulate: year, grain: day }, pp2: { from: ac2, shift: 1 year, grain: month }",
			"derive pp2: has the grain month, but ac2 has the grain day. All entries need the same grain when one of them adds up a slot or reads another derived one"},
		{"ac2: { from: ac1, cumulate: year, grain: day }, pp1: { from: ac1, shift: 1 year, grain: month }", "derive pp1: has the grain month, but ac2 has the grain day"},
		{"pp1: { from: ac1, shift: 1 year, grain: day }, pp2: { from: pp1, shift: 1 year, grain: month }", "derive pp2: has the grain month, but pp1 has the grain day"},
	}
	for _, tt := range tests {
		doc := uncheckedDoc(t, runningQuery+"  derive: { "+tt.derive+" }\n")
		if _, err := Compile(doc); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s:\n got %v\nwant %s", tt.derive, err, tt.want)
		}
	}
}

// uncheckedDoc returns the DataSet without the check of the schema.
func uncheckedDoc(t *testing.T, spec string) config.Document {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(datasetYAML(spec)), &doc); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return config.Document{Kind: "DataSet", Name: "sales", Raw: raw}
}

// What the query returns decides about these.
func TestDerive_ColumnErrors(t *testing.T) {
	tests := []struct{ name, query, derive, want string }{
		{"slot in the result", "ac1, ac1 AS ac2", "ac2: { from: ac1, cumulate: year, grain: month }", "slot ac2 is already in the query result; take it out of the query, or fill another slot"},
		{"pp slot in the result", "ac1, ac1 AS pp2", "pp2: { from: ac1, shift: 1 year, grain: month }", "slot pp2 is already in the query result; use assert: for a supplied slot"},
		{"summed pp slot in the result", "ac1 AS pp1, ac1 AS pp2", "pp2: { from: pp1, cumulate: year, grain: month }", "slot pp2 is already in the query result; take it out of the query, or fill another slot"},
		{"no from", "ac1", "pl2: { from: pl1, cumulate: year, grain: month }", "slot pl1 (from of pl2) is missing from the query result"},
		{"no from in a chain", "ac1", "pl2: { from: pl3, cumulate: year, grain: month }, pl3: { from: pl1, cumulate: year, grain: month }", "slot pl1 (from of pl3) is missing from the query result"},
		{"column with the name of the sum", "ac1, 1 AS cum", "ac2: { from: ac1, cumulate: year, grain: month }", "column cum is in the query result; cumulate needs the name cum, so give the column another one"},
		{"column with the name of the sum in capitals", "ac1, 1 AS Cum", "ac2: { from: ac1, cumulate: year, grain: month }", "column Cum is in the query result; cumulate needs the name cum, so give the column another one"},
		{"column with the name of the rolling sum", "ac1, 1 AS \"Rolled\"", "ac2: { from: ac1, rolling: 1 month, grain: month }", "column Rolled is in the query result; rolling needs the name rolled, so give the column another one"},
		{"column with the name of the shifted value", "ac1, 1 AS shifted", "pp1: { from: ac1, shift: 1 year, grain: month }", "column shifted is in the query result; shift needs the name shifted, so give the column another one"},
		{"slot in the result in capitals", "ac1, ac1 AS AC2", "ac2: { from: ac1, cumulate: year, grain: month }", "slot AC2 is already in the query result; take it out of the query, or fill another slot"},
		{"two rows in a period", "ac1, 1 AS n FROM sales_csv UNION ALL SELECT region, date, 1, 1 FROM sales_csv", "ac2: { from: ac1, rolling: 1 year, grain: month }", "duplicate rows for identity {n=1, region=Ended} in period 2025-01-01 (grain month)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workdir, docs := runningProject(t, runningCSV(), `  query: SELECT region, "date", `+tt.query+" "+map[bool]string{true: "", false: "FROM sales_csv"}[strings.Contains(tt.query, "FROM")]+"\n  derive: { "+tt.derive+" }\n")
			if _, _, err := Execute(context.Background(), workdir, docs, warnOpts(false)); err == nil || !strings.Contains(err.Error(), "check: "+tt.want) {
				t.Errorf("got %v\nwant %s", err, tt.want)
			}
		})
	}
}

// rollingSpans are the lengths of a window for each grain. The schema, the
// field and the SQL function must agree on each of them.
var rollingSpans = []struct {
	grain     string
	fit, miss []string
}{
	{"day", []string{"1 day", "30 days", "2 weeks", "1 month", "1 quarter", "1 year", "9999 days"}, nil},
	{"week", []string{"1 week", "52 weeks", "14 days", "7 day"}, []string{"10 days", "1 month", "1 quarter", "1 year"}},
	{"month", []string{"1 month", "12 months", "4 quarters", "2 years"}, []string{"30 days", "4 weeks"}},
	{"quarter", []string{"1 quarter", "12 months", "1 year"}, []string{"1 month", "10 months", "90 days", "13 weeks"}},
	{"year", []string{"1 year", "24 months", "4 quarters"}, []string{"6 months", "3 quarters", "365 days", "52 weeks"}},
}

func TestDerive_RollingAgreesWithTheFunction(t *testing.T) {
	ctx := context.Background()
	s, err := duckdb.OpenSession(ctx, duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.DB().ExecContext(ctx, `CREATE TABLE t AS SELECT DATE '2026-01-31' AS "date", 1 AS ac1`); err != nil {
		t.Fatal(err)
	}
	// check returns the errors of the field, of the schema and of the function.
	check := func(span, grain string) (field, inSchema, function error) {
		doc := uncheckedDoc(t, runningQuery+"  derive: { ac2: { from: ac1, rolling: "+span+", grain: "+grain+" } }\n")
		_, field = Compile(doc)
		_, function = s.DB().ExecContext(ctx, "SELECT * FROM bino_rolling('t', 'ac1', '"+span+"', '"+grain+"')")
		return field, schema.ValidateJSON(doc.Raw), function
	}
	for _, tt := range rollingSpans {
		for _, span := range tt.fit {
			if field, doc, function := check(span, tt.grain); field != nil || doc != nil || function != nil {
				t.Errorf("%s, %s: field %v, schema %v, function %v", span, tt.grain, field, doc, function)
			}
		}
		for _, span := range tt.miss {
			field, doc, function := check(span, tt.grain)
			if field == nil || doc != nil || function == nil {
				t.Errorf("%s, %s: field %v, schema %v, function %v", span, tt.grain, field, doc, function)
				continue
			}
			_, use, _ := strings.Cut(field.Error(), "use ")
			if !strings.Contains(function.Error(), ", use "+use) {
				t.Errorf("%s, %s: field %v, function %v", span, tt.grain, field, function)
			}
		}
	}
	for _, span := range []string{"12", "0 months", "-1 month", "1.5 years", "10000 days", "1 Month", "1  month", "months", "12 monthss", "1 year 2 months", "1 year'); DROP TABLE t; --"} {
		if field, doc, function := check(`"`+span+`"`, "month"); field == nil || doc == nil || function == nil {
			t.Errorf("%s: field %v, schema %v, function %v", span, field, doc, function)
		}
	}
}

func TestDerive_EmptySlotWarnings(t *testing.T) {
	tests := []struct{ name, where, derive, want string }{
		{"short data for a rolling sum", "date >= '2025-12-01'", "ac3: { from: ac1, rolling: 12 months, grain: month }",
			"ac3 derived from ac1 is null on every row - the query does not go back far enough to fill the window of 12 months"},
		{"early rows for a rolling sum", "true", "ac3: { from: ac1, rolling: 12 months, grain: month } }\n  period: { from: 2025-01, to: 2025-09",
			"ac3 derived from ac1 is null on every row - the query does not go back far enough to fill the window of 12 months"},
		{"a shift of a rolling sum", "true", "ac3: { from: ac1, rolling: 12 months, grain: month }, pp2: { from: ac3, shift: 1 year, grain: month }",
			"pp2 derived from ac3 is null on every row - the query does not go back far enough to fill the window of 12 months in the earlier period"},
		{"a shift that reads a rolling sum through a year to date", "true", "ac3: { from: ac1, rolling: 12 months, grain: month }, ac2: { from: ac3, cumulate: year, grain: month }, pp2: { from: ac2, shift: 1 year, grain: month }",
			"pp2 derived from ac2 is null on every row - the query does not go back far enough to fill the window of 12 months in the earlier period"},
		{"nothing to add up", "region = 'New' AND date < '2026-01-01' OR region = 'Full' AND date >= '2026-04-01'", "ac2: { from: ac1, cumulate: year, grain: month }",
			"ac2 derived from ac1 is null on every row - there is no ac1 value to add up, or these rows come after the last one"},
		{"no value for a rolling sum", "region = 'Full' AND date >= '2026-04-01'", "ac2: { from: ac1, rolling: 1 month, grain: month }",
			"ac2 derived from ac1 is null on every row - there is no ac1 value to add up, or these rows come after the last one"},
		{"one window too short for the shift", "date >= '2026-01-01'", "ac2: { from: ac1, cumulate: year, grain: month }, pp2: { from: ac2, shift: 1 year, grain: month }",
			"pp2 derived from ac2 is null on every row - the query window has no prior period"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workdir, docs := runningProject(t, runningCSV(), `  query: SELECT region, "date", ac1::DOUBLE AS ac1 FROM sales_csv WHERE `+tt.where+"\n  derive: { "+tt.derive+" }\n")
			for _, run := range []string{"fresh", "cached"} {
				_, warnings := executeRows(t, workdir, docs)
				if len(warnings) != 1 || warnings[0].Message != tt.want {
					t.Errorf("%s: warnings %v\nwant %s", run, warnings, tt.want)
				}
			}
		})
	}
}

// sumRow is a row of the random data, with the values in hundredths.
type sumRow struct {
	date  time.Time
	slots map[string]*int64
}

// sumData has the rows by region and month, counted from year 0.
type sumData map[string]map[int]sumRow

// dates returns the smallest date of each month.
func (data sumData) dates() map[int]time.Time {
	out := map[int]time.Time{}
	for _, byMonth := range data {
		for m, r := range byMonth {
			if d, ok := out[m]; !ok || r.date.Before(d) {
				out[m] = r.date
			}
		}
	}
	return out
}

func (data sumData) copyWith(add func(region string, rows map[int]sumRow, dates map[int]time.Time)) sumData {
	out := sumData{}
	dates := data.dates()
	for region, byMonth := range data {
		rows := map[int]sumRow{}
		for m, r := range byMonth {
			rows[m] = sumRow{r.date, maps.Clone(r.slots)}
		}
		add(region, rows, dates)
		out[region] = rows
	}
	return out
}

// shifted is the model of shift: the value n months before, and a row in every
// month of the data n months after a row.
func (data sumData) shifted(slot, from string, n int) sumData {
	return data.copyWith(func(region string, rows map[int]sumRow, dates map[int]time.Time) {
		for m := range data[region] {
			if _, ok := rows[m+n]; !ok && !dates[m+n].IsZero() {
				rows[m+n] = sumRow{dates[m+n], map[string]*int64{}}
			}
		}
		for m, r := range rows {
			r.slots[slot] = data[region][m-n].slots[from]
		}
	})
}

// summed is the model of cumulate and rolling. since returns the first month
// of the sum for month m. A full window starts at or after the first value.
func (data sumData) summed(slot, from string, full bool, since func(m int) int) sumData {
	first, last := 1<<30, -1
	for _, byMonth := range data {
		for m, r := range byMonth {
			if r.slots[from] != nil {
				first, last = min(first, m), max(last, m)
			}
		}
	}
	return data.copyWith(func(region string, rows map[int]sumRow, dates map[int]time.Time) {
		start := slices.Min(slices.Collect(maps.Keys(rows)))
		for m, d := range dates {
			if _, ok := rows[m]; !ok && m > start && m <= last {
				rows[m] = sumRow{d, map[string]*int64{}}
			}
		}
		for m, r := range rows {
			r.slots[slot] = nil
			if m > last || full && since(m) < first {
				continue
			}
			for o, other := range data[region] {
				if v := other.slots[from]; v != nil && o >= since(m) && o <= m {
					total := *v
					if r.slots[slot] != nil {
						total += *r.slots[slot]
					}
					r.slots[slot] = &total
				}
			}
		}
	})
}

// A chain of every form on random data with missing months, regions that ended
// and that are new, empty values, and plan after the last actual.
func TestDerive_MatchesIndependentCalculation(t *testing.T) {
	var spec = runningQuery + `  derive:
    ac2: { from: ac1, cumulate: year, grain: month }
    ac3: { from: ac1, rolling: 12 months, grain: month }
    ac4: { from: ac3, cumulate: quarter, grain: month }
    pl4: { from: pl1, cumulate: none, grain: month }
    pl2: { from: pl4, rolling: 1 quarter, grain: month }
    pp4: { from: ac2, shift: 1 year, grain: month }
    pp1: { from: pp4, shift: 1 month, grain: month }
    pp2: { from: pp1, cumulate: year, grain: month }
    pp3: { from: ac3, shift: 1 quarter, grain: month }
`
	for seed := range int64(4) {
		rnd := rand.New(rand.NewSource(seed)) //nolint:gosec // test data
		data := sumData{}
		var b strings.Builder
		b.WriteString("region,date,ac1,pl1\n")
		count := 0
		start := 2022 * 12
		for region := range 30 {
			name := fmt.Sprintf("R%02d", region)
			from, to := 0, 48
			if region%3 == 0 {
				from = rnd.Intn(40)
			}
			if region%4 == 0 {
				to = from + 1 + rnd.Intn(48-from)
			}
			for i := from; i < to; i++ {
				if rnd.Float64() < 0.15 || i == 20 && seed%2 == 1 { // no region has a row in this month
					continue
				}
				r := sumRow{monthEnd(2022, i).AddDate(0, 0, -rnd.Intn(3)), map[string]*int64{}}
				text := map[string]string{}
				for slot, until := range map[string]int{"ac1": 40, "pl1": 48} {
					if i < until && rnd.Float64() > 0.1 {
						v := rnd.Int63n(2_000_00) - 50_000
						r.slots[slot], text[slot] = &v, fmt.Sprintf("%.2f", float64(v)/100)
					}
				}
				fmt.Fprintf(&b, "%s,%s,%s,%s\n", name, r.date.Format(time.DateOnly), text["ac1"], text["pl1"])
				if data[name] == nil {
					data[name] = map[int]sumRow{}
				}
				data[name][start+i] = r
				count++
			}
		}
		if count < 500 {
			t.Fatalf("only %d rows", count)
		}

		back := func(n int) func(int) int { return func(m int) int { return m - n + 1 } }
		restart := func(n int) func(int) int { return func(m int) int { return m - m%n } }
		want := data.
			summed("ac2", "ac1", false, restart(12)).
			summed("ac3", "ac1", true, back(12)).
			summed("ac4", "ac3", false, restart(3)).
			summed("pl4", "pl1", false, func(int) int { return 0 }).
			summed("pl2", "pl4", true, back(3)).
			shifted("pp4", "ac2", 12).
			shifted("pp1", "pp4", 1).
			summed("pp2", "pp1", false, restart(12)).
			shifted("pp3", "ac3", 3)

		workdir, docs := runningProject(t, b.String(), spec)
		rows, warnings := executeRows(t, workdir, docs)
		if len(warnings) != 0 {
			t.Errorf("warnings %v", warnings)
		}
		got := map[string]map[string]any{}
		for _, r := range rows {
			key := r["region"].(string) + " " + r["date"].(string)[:7]
			if got[key] != nil {
				t.Errorf("seed %d: two rows for %s", seed, key)
			}
			got[key] = r
		}
		expected, values := 0, 0
		for region, byMonth := range want {
			for m, w := range byMonth {
				expected++
				key := fmt.Sprintf("%s %04d-%02d", region, m/12, m%12+1)
				row, ok := got[key]
				if !ok {
					t.Errorf("seed %d: no row for %s", seed, key)
					continue
				}
				for _, slot := range []string{"ac1", "pl1", "ac2", "ac3", "ac4", "pl2", "pl4", "pp1", "pp2", "pp3", "pp4"} {
					v := w.slots[slot]
					g, has := row[slot].(float64)
					if v != nil {
						values++
					}
					if has != (v != nil) || has && int64(roundHalf(g*100)) != *v {
						t.Errorf("seed %d: %s of %s = %v, want %v", seed, slot, key, row[slot], deref(v))
					}
				}
			}
		}
		if len(rows) != expected || values < 2000 {
			t.Errorf("seed %d: %d rows, want %d; %d values", seed, len(rows), expected, values)
		}
		if t.Failed() {
			return
		}
	}
}

func roundHalf(f float64) float64 {
	if f < 0 {
		return float64(int64(f - 0.5))
	}
	return float64(int64(f + 0.5))
}

func deref(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

// The copies of the macros are no text of the author. A source with the name of
// a word in them would be fetched for nothing.
func TestCompiled_TextsHaveNoMacro(t *testing.T) {
	c := compileDoc(t, "sales", map[string]any{"query": "SELECT * FROM sales_csv", "derive": map[string]any{
		"ac2": map[string]any{"from": "ac1", "cumulate": "year", "grain": "month"},
		"ac3": map[string]any{"from": "ac1", "rolling": "12 months", "grain": "month"},
	}}, filepath.Join(t.TempDir(), "ds.yaml"))
	texts := strings.Join(c.Texts(), "\n")
	if !strings.Contains(texts, "sales_csv") || regexp.MustCompile(`(?i)\b(macro|span|source)\b`).MatchString(texts) {
		t.Errorf("texts %s", texts)
	}
	macros := 0
	for _, stmt := range c.Setup {
		if strings.HasPrefix(stmt, "CREATE OR REPLACE MACRO _bino_") {
			macros++
		}
	}
	if macros != 2 {
		t.Errorf("%d macros in %q, want 2", macros, c.Setup)
	}
}
