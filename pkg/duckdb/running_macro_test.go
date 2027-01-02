package duckdb

import (
	"context"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"time"
)

// queryLines runs query and returns one line per row, values joined with "|"
// and NULL written as "-", sorted.
func queryLines(ctx context.Context, t *testing.T, s *Session, query string) []string {
	t.Helper()
	rows, err := s.DB().QueryContext(ctx, query)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatalf("columns: %v", err)
	}
	var lines []string
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatalf("scan: %v", err)
		}
		parts := make([]string, len(cols))
		for i, v := range vals {
			parts[i] = "-"
			if v != nil {
				parts[i] = fmt.Sprint(v)
			}
		}
		lines = append(lines, strings.Join(parts, "|"))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	slices.Sort(lines)
	return lines
}

func wantLines(ctx context.Context, t *testing.T, s *Session, query string, want ...string) {
	t.Helper()
	got := queryLines(ctx, t, s, query)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s\ngot:\n  %s\nwant:\n  %s", query, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func wantQueryError(ctx context.Context, t *testing.T, s *Session, query string, parts ...string) {
	t.Helper()
	rows, err := s.DB().QueryContext(ctx, query)
	if err == nil {
		for rows.Next() { //nolint:revive // the error can come with the rows
		}
		err = rows.Err()
		_ = rows.Close()
	}
	if err == nil {
		t.Errorf("%s: no error, want one with %q", query, parts)
		return
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("%s:\nerror %q\ndoes not contain %q", query, err, p)
		}
	}
}

// B has no row in February and ends in March, C starts in March. Plan goes on
// after the last actual.
const regionsWithGaps = `CREATE TABLE t AS SELECT * FROM (VALUES
	('A', 1, '2024-01-31', 10.5, 1),
	('A', 1, '2024-02-29', 20.0, 1),
	('A', 1, '2024-03-31', 30.0, 1),
	('A', 1, '2024-04-30', 40.0, 1),
	('A', 1, '2024-05-31', NULL, 1),
	('B', 2, '2024-01-31', 1.0, 1),
	('B', 2, '2024-03-31', 3.0, 1),
	('C', 3, '2024-03-31', 7.0, 1)) v(category, "categoryIndex", "date", ac1, pl1)`

func TestBinoCum_MissingMonthGetsARow(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, regionsWithGaps)
	wantLines(ctx, t, s, `SELECT * REPLACE (ac1::DOUBLE AS ac1) FROM bino_cum('t', 'ac1', 'year', 'month')`,
		"A|1|2024-01-31|10.5|1|10.5",
		"A|1|2024-02-29|20|1|30.5",
		"A|1|2024-03-31|30|1|60.5",
		"A|1|2024-04-30|40|1|100.5",
		"A|1|2024-05-31|-|1|-", // after the last actual
		"B|2|2024-01-31|1|1|1",
		"B|2|2024-02-29|-|-|1", // added
		"B|2|2024-03-31|3|1|4",
		"B|2|2024-04-30|-|-|4", // added
		"C|3|2024-03-31|7|1|7", // nothing before the first row
		"C|3|2024-04-30|-|-|7", // added
	)
}

func TestBinoRolling_MissingMonthGetsARow(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, regionsWithGaps)
	wantLines(ctx, t, s, `SELECT * REPLACE (ac1::DOUBLE AS ac1) FROM bino_rolling('t', 'ac1', '2 months', 'month')`,
		"A|1|2024-01-31|10.5|1|-", // the window is not full
		"A|1|2024-02-29|20|1|30.5",
		"A|1|2024-03-31|30|1|50",
		"A|1|2024-04-30|40|1|70",
		"A|1|2024-05-31|-|1|-", // after the last actual
		"B|2|2024-01-31|1|1|-",
		"B|2|2024-02-29|-|-|1", // added
		"B|2|2024-03-31|3|1|3",
		"B|2|2024-04-30|-|-|3", // added
		"C|3|2024-03-31|7|1|7",
		"C|3|2024-04-30|-|-|7", // added
	)
}

func TestBinoCum_ResetOverTwoYears(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS
		SELECT strftime(last_day(d), '%Y-%m-%d') AS "date", 1 AS ac1
		FROM range(DATE '2023-10-01', DATE '2024-06-01', INTERVAL 1 MONTH) r(d)`)
	for reset, want := range map[string][]string{
		"none":    {"1", "2", "3", "4", "5", "6", "7", "8"},
		"year":    {"1", "2", "3", "1", "2", "3", "4", "5"},
		"quarter": {"1", "2", "3", "1", "2", "3", "1", "2"},
		"month":   {"1", "1", "1", "1", "1", "1", "1", "1"},
	} {
		lines := []string{"2023-10", "2023-11", "2023-12", "2024-01", "2024-02", "2024-03", "2024-04", "2024-05"}
		for i := range lines {
			lines[i] += "|" + want[i]
		}
		wantLines(ctx, t, s, fmt.Sprintf(`SELECT left("date", 7), cum FROM bino_cum('t', 'ac1', '%s', 'month')`, reset), lines...)
	}
}

// A week that starts in December and has its date in January belongs to the
// year of that date.
func TestBinoCum_WeekOverNewYear(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS SELECT * FROM (VALUES
		('2024-12-22', 1), ('2024-12-29', 2), ('2025-01-05', 4), ('2025-01-12', 8)) v("date", ac1)`)
	wantLines(ctx, t, s, `SELECT "date", cum FROM bino_cum('t', 'ac1', 'year', 'week')`,
		"2024-12-22|1", "2024-12-29|3", "2025-01-05|4", "2025-01-12|12")
}

func TestRunningMacros_NoDimensionColumns(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS SELECT * FROM (VALUES
		('2024-01-31', 1), ('2024-02-29', 2), ('2024-03-31', 4)) v("date", ac1)`)
	wantLines(ctx, t, s, `SELECT * FROM bino_cum('t', 'ac1', 'year', 'month')`,
		"2024-01-31|1|1", "2024-02-29|2|3", "2024-03-31|4|7")
	wantLines(ctx, t, s, `SELECT * FROM bino_rolling('t', 'ac1', '2 months', 'month')`,
		"2024-01-31|1|-", "2024-02-29|2|3", "2024-03-31|4|6")
	for call, want := range map[string]string{
		"bino_cum('t', 'ac1', 'year', 'month')":        "date,ac1,cum",
		"bino_rolling('t', 'ac1', '1 month', 'month')": "date,ac1,rolled",
	} {
		rows, err := s.DB().QueryContext(ctx, "SELECT * FROM "+call)
		if err != nil {
			t.Fatalf("%s: %v", call, err)
		}
		cols, _ := rows.Columns()
		_ = rows.Close()
		if got := strings.Join(cols, ","); got != want {
			t.Errorf("%s: columns = %s, want %s", call, got, want)
		}
	}
}

// An empty value is not 0: no total before the first value since the restart,
// and none at all for a slot without values.
func TestRunningMacros_EmptyIsNotZero(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS SELECT * FROM (VALUES
		('2024-01-31', NULL, NULL::INT), ('2024-02-29', 0, NULL), ('2024-03-31', NULL, NULL),
		('2025-01-31', NULL, NULL), ('2025-02-28', 5, NULL)) v("date", ac1, pl1)`)
	wantLines(ctx, t, s, `SELECT "date", cum FROM bino_cum('t', 'ac1', 'year', 'month')`,
		"2024-01-31|-", "2024-02-29|0", "2024-03-31|0", "2025-01-31|-", "2025-02-28|5")
	wantLines(ctx, t, s, `SELECT count(*), count(cum) FROM bino_cum('t', 'pl1', 'year', 'month')`, "5|0")
	wantLines(ctx, t, s, `SELECT count(*), count(rolled) FROM bino_rolling('t', 'pl1', '1 month', 'month')`, "5|0")
}

// The window is full when it starts at the first period with a value in the
// slot. Rows of an earlier plan do not fill a window of actuals.
func TestBinoRolling_WindowStartsAtFirstValueOfTheSlot(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS SELECT * FROM (VALUES
		('2024-01-31', NULL, 1), ('2024-02-29', NULL, 1), ('2024-03-31', 3, 1), ('2024-04-30', 4, 1), ('2024-05-31', 5, 1)) v("date", ac1, pl1)`)
	wantLines(ctx, t, s, `SELECT "date", rolled FROM bino_rolling('t', 'ac1', '1 quarter', 'month')`,
		"2024-01-31|-", "2024-02-29|-", "2024-03-31|-", "2024-04-30|-", "2024-05-31|12")
}

// Each of several rows of one identity in one period has the whole total.
func TestRunningMacros_SeveralRowsInOnePeriod(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS SELECT * FROM (VALUES
		('2024-01-10', 1), ('2024-01-20', 2), ('2024-02-10', 4), ('2024-02-20', 8)) v("date", ac1)`)
	wantLines(ctx, t, s, `SELECT "date", ac1, cum FROM bino_cum('t', 'ac1', 'year', 'month')`,
		"2024-01-10|1|3", "2024-01-20|2|3", "2024-02-10|4|15", "2024-02-20|8|15")
	wantLines(ctx, t, s, `SELECT "date", ac1, rolled FROM bino_rolling('t', 'ac1', '1 month', 'month')`,
		"2024-01-10|1|3", "2024-01-20|2|3", "2024-02-10|4|12", "2024-02-20|8|12")
}

func TestRunningMacros_ReadACTE(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, regionsWithGaps)
	// The names are the ones the macros could use inside.
	for _, name := range []string{"actuals", "base", "keyed", "periods", "cur", "lim"} {
		with := `WITH ` + name + ` AS (SELECT * FROM t WHERE category = 'B') `
		wantLines(ctx, t, s, with+`SELECT "date", cum FROM bino_cum('`+name+`', 'ac1', 'year', 'month')`,
			"2024-01-31|1", "2024-03-31|4")
		wantLines(ctx, t, s, with+`SELECT "date", rolled FROM bino_rolling('`+name+`', 'ac1', '1 month', 'month')`,
			"2024-01-31|1", "2024-03-31|3")
	}
}

// Columns of the user must not meet the names inside the macros, and a date or
// slot column in another case is no dimension.
func TestRunningMacros_ColumnNames(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS SELECT * FROM (VALUES
		('x', 'y', 'z', 1, 'r', '2024-01-31', 1, 5), ('x', 'y', 'z', 1, 'r', '2024-02-29', 2, 6)) v(c, src, source, grain, reset, "Date", ac1, "PL1")`)
	wantLines(ctx, t, s, `SELECT * FROM bino_cum('t', 'ac1', 'year', 'month')`,
		"x|y|z|1|r|2024-01-31|1|5|1", "x|y|z|1|r|2024-02-29|2|6|3")
	wantLines(ctx, t, s, `SELECT * FROM bino_rolling('t', 'ac1', '2 months', 'month')`,
		"x|y|z|1|r|2024-01-31|1|5|-", "x|y|z|1|r|2024-02-29|2|6|3")
}

func TestRunningMacros_ArgumentErrors(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, regionsWithGaps)
	mustExec(ctx, t, s, `CREATE TABLE empty AS SELECT * FROM t WHERE false`)
	const slots = "ac1, ac2, ac3, ac4, pp1, pp2, pp3, pp4, fc1, fc2, fc3, fc4, pl1, pl2, pl3, pl4"
	const grains = "day, week, month, quarter, year"
	tests := []struct {
		args string
		want []string
	}{
		{"bino_cum('%s', 'ac9', 'year', 'month')", []string{"bino_cum: source 'ac9'", slots}},
		{"bino_cum('%s', 'ac', 'year', 'month')", []string{"bino_cum: source 'ac'", slots}},
		{"bino_cum('%s', 'AC1', 'year', 'month')", []string{"bino_cum: source 'AC1'", slots}},
		{"bino_cum('%s', 'category', 'year', 'month')", []string{"bino_cum: source 'category'", slots}},
		{"bino_cum('%s', NULL, 'year', 'month')", []string{"bino_cum: source NULL", slots}},
		{"bino_cum('%s', 'ac2', 'year', 'month')", []string{"bino_cum: '%s' has no column ac2"}},
		{"bino_cum('%s', 'ac1', 'week', 'month')", []string{"bino_cum: reset 'week'", "year, quarter, month, none"}},
		{"bino_cum('%s', 'ac1', NULL, 'month')", []string{"bino_cum: reset NULL", "year, quarter, month, none"}},
		{"bino_cum('%s', 'ac1', 'year', 'hour')", []string{"bino_cum: grain 'hour'", grains}},
		{"bino_cum('%s', 'ac1', 'year', 'monat')", []string{"bino_cum: grain 'monat'", grains}},
		{"bino_cum('%s', 'ac1', 'year', NULL)", []string{"bino_cum: grain NULL", grains}},
		{"bino_rolling('%s', 'ac9', '12 months', 'month')", []string{"bino_rolling: source 'ac9'", slots}},
		{"bino_rolling('%s', 'ac2', '12 months', 'month')", []string{"bino_rolling: '%s' has no column ac2"}},
		{"bino_rolling('%s', 'ac1', '12 months', 'monat')", []string{"bino_rolling: grain 'monat'", grains}},
		{"bino_rolling('%s', 'ac1', '0 months', 'month')", []string{"bino_rolling: span '0 months'", "'12 months'", grains}},
		{"bino_rolling('%s', 'ac1', '-1 month', 'month')", []string{"bino_rolling: span '-1 month'", grains}},
		{"bino_rolling('%s', 'ac1', '12', 'month')", []string{"bino_rolling: span '12'", grains}},
		{"bino_rolling('%s', 'ac1', 'a year', 'month')", []string{"bino_rolling: span 'a year'", grains}},
		{"bino_rolling('%s', 'ac1', '1 month 3 days', 'day')", []string{"bino_rolling: span '1 month 3 days'", grains}},
		{"bino_rolling('%s', 'ac1', '99999999999 years', 'month')", []string{"bino_rolling: span '99999999999 years'", grains}},
		{"bino_rolling('%s', 'ac1', NULL, 'month')", []string{"bino_rolling: span NULL", grains}},
		// A window that does not end at a period border would read one period
		// too much or too little.
		{"bino_rolling('%s', 'ac1', '30 days', 'month')", []string{"bino_rolling: span '30 days'", "grain 'month'"}},
		{"bino_rolling('%s', 'ac1', '4 weeks', 'month')", []string{"bino_rolling: span '4 weeks'", "grain 'month'"}},
		{"bino_rolling('%s', 'ac1', '5 months', 'quarter')", []string{"bino_rolling: span '5 months'", "grain 'quarter'"}},
		{"bino_rolling('%s', 'ac1', '6 months', 'year')", []string{"bino_rolling: span '6 months'", "grain 'year'"}},
		{"bino_rolling('%s', 'ac1', '10 days', 'week')", []string{"bino_rolling: span '10 days'", "grain 'week'"}},
		{"bino_rolling('%s', 'ac1', '1 year', 'week')", []string{"bino_rolling: span '1 year'", "grain 'week'"}},
	}
	for _, tt := range tests {
		for _, table := range []string{"t", "empty"} {
			var want []string
			for _, w := range tt.want {
				want = append(want, strings.ReplaceAll(w, "%s", table))
			}
			wantQueryError(ctx, t, s, "SELECT * FROM "+fmt.Sprintf(tt.args, table), want...)
		}
	}
	for _, ok := range []string{"'1 day', 'day'", "'1 year', 'day'", "'14 days', 'week'", "'52 weeks', 'week'", "'1 quarter', 'month'", "'2 years', 'month'", "'6 months', 'quarter'", "'1 year', 'quarter'", "'24 months', 'year'", "'4 quarters', 'year'"} {
		if got := rowCount(ctx, t, s, "SELECT count(*) FROM bino_rolling('empty', 'ac1', "+ok+")"); got != 0 {
			t.Errorf("%s: %d rows from an empty table", ok, got)
		}
	}
}

// Documents the DuckDB 2.0 limit that SlotShiftMacro describes: the same table
// macro cannot read a view that was built with it.
func TestRunningMacros_SameMacroOverItsOwnViewFails(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, regionsWithGaps)
	mustExec(ctx, t, s, `CREATE VIEW c AS SELECT * EXCLUDE (cum), cum AS ac2 FROM bino_cum('t', 'ac1', 'year', 'month')`)
	mustExec(ctx, t, s, `CREATE VIEW r AS SELECT * EXCLUDE (rolled), rolled AS ac2 FROM bino_rolling('t', 'ac1', '2 months', 'month')`)
	wantQueryError(ctx, t, s, `SELECT * FROM bino_cum('c', 'pl1', 'year', 'month')`, "infinite recursion")
	wantQueryError(ctx, t, s, `SELECT * FROM bino_rolling('r', 'pl1', '2 months', 'month')`, "infinite recursion")
	// Different macros can read each other.
	wantLines(ctx, t, s, `SELECT category, rolled FROM bino_rolling('c', 'ac2', '1 month', 'month') WHERE "date" = '2024-02-29'`, "A|30.5", "B|1")
	wantLines(ctx, t, s, `SELECT category, shifted FROM bino_shift('c', 'ac2', '1 month', 'month') WHERE "date" = '2024-03-31'`, "A|30.5", "B|1", "C|-")
}

// A copy under another name works over a view of the public macro and still
// names the public function in its errors.
func TestRunningMacros_CopyUnderAnotherName(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, regionsWithGaps)
	mustExec(ctx, t, s, cumMacroSQL("_bino_cum_copy"))
	mustExec(ctx, t, s, rollingMacroSQL("_bino_rolling_copy"))
	mustExec(ctx, t, s, `CREATE VIEW c AS SELECT * EXCLUDE (cum), cum AS ac2 FROM bino_cum('t', 'ac1', 'month', 'month')`)
	mustExec(ctx, t, s, `CREATE VIEW r AS SELECT * EXCLUDE (rolled), rolled AS ac2 FROM bino_rolling('t', 'ac1', '1 month', 'month')`)
	wantLines(ctx, t, s, `SELECT cum FROM _bino_cum_copy('c', 'ac2', 'year', 'month') WHERE category = 'B'`, "1", "1", "4", "4")
	wantLines(ctx, t, s, `SELECT rolled FROM _bino_rolling_copy('r', 'ac2', '2 months', 'month') WHERE category = 'B'`, "-", "1", "3", "3")
	wantQueryError(ctx, t, s, `SELECT * FROM _bino_cum_copy('t', 'ac1', 'x', 'month')`, "bino_cum: reset 'x'")
	wantQueryError(ctx, t, s, `SELECT * FROM _bino_rolling_copy('t', 'ac1', 'x', 'month')`, "bino_rolling: span 'x'")
}

// runRow is a row of the random data. Values are in hundredths.
type runRow struct {
	region string // "" is NULL
	kind   string
	date   time.Time
	ac1    *int64
	pl1    *int64
}

func (r runRow) identity() string { return r.region + "|" + r.kind }

// randomRows has identities that start late, end early and miss periods, more
// than one row per month, empty values, and plan after the last actual.
func randomRows(rnd *rand.Rand) []runRow {
	value := func(empty float64) *int64 {
		if rnd.Float64() < empty {
			return nil
		}
		v := rnd.Int63n(2_000_001) - 500_000
		return &v
	}
	var rows []runRow
	for i, region := range []string{"", "North", "South", "East", "West", "Mid", "Ö'st"} {
		for _, kind := range []string{"a", "b"} {
			from, to := 0, 42
			if i%3 == 1 {
				from = rnd.Intn(15)
			}
			if i%3 == 2 {
				to -= rnd.Intn(20)
			}
			for m := from; m < to; m++ {
				// 2022-05 is missing in all identities.
				if rnd.Float64() < 0.2 || m == 16 {
					continue
				}
				for n := 1 + rnd.Intn(2)*rnd.Intn(2); n > 0; n-- {
					r := runRow{region: region, kind: kind, date: time.Date(2021, time.Month(1+m), 1+rnd.Intn(28), 0, 0, 0, 0, time.UTC), pl1: value(0.1)}
					if m >= 2 && m < 38 {
						r.ac1 = value(0.1)
					}
					rows = append(rows, r)
				}
			}
		}
	}
	return rows
}

func truncDate(d time.Time, unit string) time.Time {
	switch unit {
	case "year":
		return time.Date(d.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	case "quarter":
		return time.Date(d.Year(), (d.Month()-1)/3*3+1, 1, 0, 0, 0, 0, time.UTC)
	case "month":
		return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
	case "week":
		return d.AddDate(0, 0, -(int(d.Weekday())+6)%7)
	case "none":
		return time.Time{}
	}
	return d
}

// stepBack goes n periods of the grain back.
func stepBack(p time.Time, n int, grain string) time.Time {
	switch grain {
	case "year":
		return p.AddDate(-n, 0, 0)
	case "quarter":
		return p.AddDate(0, -3*n, 0)
	case "month":
		return p.AddDate(0, -n, 0)
	case "week":
		return p.AddDate(0, 0, -7*n)
	}
	return p.AddDate(0, 0, -n)
}

// withAddedRows adds the rows that the macros add for the grain, with a plain
// loop over identities and periods. last is the last period with an actual,
// first the first one.
func withAddedRows(rows []runRow, grain string) (out []runRow, first, last time.Time) {
	dates := map[time.Time]time.Time{}
	starts := map[string]time.Time{}
	has := map[string]bool{}
	ident := map[string]runRow{}
	for _, r := range rows {
		p := truncDate(r.date, grain)
		if d, ok := dates[p]; !ok || r.date.Before(d) {
			dates[p] = r.date
		}
		if s, ok := starts[r.identity()]; !ok || p.Before(s) {
			starts[r.identity()] = p
		}
		has[r.identity()+p.String()] = true
		ident[r.identity()] = runRow{region: r.region, kind: r.kind}
		if r.ac1 != nil && (first.IsZero() || p.Before(first)) {
			first = p
		}
		if r.ac1 != nil && p.After(last) {
			last = p
		}
	}
	out = slices.Clone(rows)
	for id, r := range ident {
		for p, d := range dates {
			if !p.Before(starts[id]) && !p.After(last) && !has[id+p.String()] {
				r.date = d
				out = append(out, r)
			}
		}
	}
	return out, first, last
}

// total adds the actuals of the rows that keep says; nil when there is none.
func total(rows []runRow, keep func(runRow) bool) *int64 {
	var sum *int64
	for _, r := range rows {
		if r.ac1 != nil && keep(r) {
			if sum == nil {
				sum = new(int64)
			}
			*sum += *r.ac1
		}
	}
	return sum
}

func TestRunningMacros_MatchIndependentCalculation(t *testing.T) {
	ctx, s := openTestSession(t)
	rows := randomRows(rand.New(rand.NewSource(7)))
	if len(rows) < 500 {
		t.Fatalf("only %d rows", len(rows))
	}

	lit := func(v *int64) string {
		if v == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *v)
	}
	values := make([]string, 0, len(rows))
	for _, r := range rows {
		region := "NULL"
		if r.region != "" {
			region = "'" + strings.ReplaceAll(r.region, "'", "''") + "'"
		}
		values = append(values, fmt.Sprintf("(%s, '%s', '%s', %s, %s)", region, r.kind, r.date.Format(time.DateOnly), lit(r.ac1), lit(r.pl1)))
	}
	mustExec(ctx, t, s, `CREATE TABLE raw AS SELECT * FROM (VALUES `+strings.Join(values, ",")+`) v(region, kind, "date", ac1, pl1)`)

	// The value type only changes with the date type: each pair once.
	types := []struct {
		date, value string
		scale       float64
	}{
		{"VARCHAR", "DECIMAL(12,2)", 100},
		{"DATE", "DOUBLE", 100},
		{"TIMESTAMP", "HUGEINT", 1},
		{"VARCHAR", "INTEGER", 1},
	}
	for i, ty := range types {
		mustExec(ctx, t, s, fmt.Sprintf(`CREATE TABLE t%d AS SELECT region, kind, "date"::%s AS "date", (ac1 / %v)::%s AS ac1, (pl1 / %v)::%s AS pl1 FROM raw`,
			i, ty.date, ty.scale, ty.value, ty.scale, ty.value))
	}

	check := func(call, column, grain string, want func(own []runRow, r runRow, first, last time.Time) *int64) {
		t.Helper()
		all, first, last := withAddedRows(rows, grain)
		own := map[string][]runRow{}
		for _, r := range rows {
			own[r.identity()] = append(own[r.identity()], r)
		}
		results := make([]*int64, len(all))
		for j, r := range all {
			results[j] = want(own[r.identity()], r, first, last)
		}
		for i, ty := range types {
			format := map[string]string{"VARCHAR": time.DateOnly, "DATE": time.DateOnly, "TIMESTAMP": time.DateTime}[ty.date]
			show := func(v *int64) string {
				if v == nil {
					return "-"
				}
				return fmt.Sprint(float64(*v) / ty.scale)
			}
			lines := make([]string, 0, len(all))
			for j, r := range all {
				region := r.region
				if region == "" {
					region = "-"
				}
				lines = append(lines, strings.Join([]string{region, r.kind, r.date.Format(format), ty.date, show(r.ac1), show(r.pl1), show(results[j])}, "|"))
			}
			slices.Sort(lines)
			query := fmt.Sprintf(`SELECT region, kind, "date"::VARCHAR, typeof("date"), ac1::DOUBLE, pl1::DOUBLE, %s FROM %s`, column, fmt.Sprintf(call, i))
			got := queryLines(ctx, t, s, query)
			if slices.Equal(got, lines) {
				continue
			}
			t.Errorf("%s (%s, %s): %d rows, want %d", fmt.Sprintf(call, i), ty.date, ty.value, len(got), len(lines))
			for j := range min(len(got), len(lines)) {
				if got[j] != lines[j] {
					t.Errorf("first difference: got %s, want %s", got[j], lines[j])
					break
				}
			}
		}
	}

	for _, grain := range []string{"day", "week", "month", "quarter", "year"} {
		for _, reset := range []string{"year", "quarter", "month", "none"} {
			check(fmt.Sprintf("bino_cum('t%%d', 'ac1', '%s', '%s')", reset, grain), "cum", grain, func(own []runRow, r runRow, _, last time.Time) *int64 {
				p := truncDate(r.date, grain)
				if p.After(last) {
					return nil
				}
				return total(own, func(o runRow) bool {
					return !truncDate(o.date, grain).After(p) && truncDate(o.date, reset).Equal(truncDate(r.date, reset))
				})
			})
		}
	}
	for _, tt := range []struct {
		grain, span string
		periods     int
	}{
		{"day", "1 day", 1},
		{"day", "90 days", 90},
		{"day", "3 weeks", 21},
		{"week", "4 weeks", 4},
		{"week", "14 days", 2},
		{"month", "1 month", 1},
		{"month", "3 months", 3},
		{"month", "12 months", 12},
		{"month", "1 year", 12},
		{"month", "2 quarters", 6},
		{"quarter", "1 year", 4},
		{"quarter", "6 months", 2},
		{"year", "24 months", 2},
	} {
		check(fmt.Sprintf("bino_rolling('t%%d', 'ac1', '%s', '%s')", tt.span, tt.grain), "rolled", tt.grain, func(own []runRow, r runRow, first, last time.Time) *int64 {
			p := truncDate(r.date, tt.grain)
			start := stepBack(p, tt.periods-1, tt.grain)
			if p.After(last) || start.Before(first) {
				return nil
			}
			return total(own, func(o runRow) bool {
				q := truncDate(o.date, tt.grain)
				return !q.Before(start) && !q.After(p)
			})
		})
	}
}

// A month back from March 30 and 31 starts on March 1, as the date arithmetic
// of DuckDB has it.
func TestBinoRolling_MonthsUnderDayGrain(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS SELECT d::DATE AS "date", 1 AS ac1
		FROM range(DATE '2024-02-01', DATE '2024-04-01', INTERVAL 1 DAY) r(d)`)
	wantLines(ctx, t, s, `SELECT "date"::VARCHAR, rolled FROM bino_rolling('t', 'ac1', '1 month', 'day')
		WHERE "date" IN ('2024-02-29', '2024-03-01', '2024-03-15', '2024-03-31')`,
		"2024-02-29|-", "2024-03-01|29", "2024-03-15|29", "2024-03-31|31")
}

// A row without a date stays and has no total.
func TestRunningMacros_RowWithoutDate(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, `CREATE TABLE t AS SELECT * FROM (VALUES
		('A', '2024-01-31', 1), ('A', NULL, 2), ('B', NULL, 4)) v(category, "date", ac1)`)
	wantLines(ctx, t, s, `SELECT * FROM bino_cum('t', 'ac1', 'year', 'month')`, "A|2024-01-31|1|1", "A|-|2|-", "B|-|4|-")
	wantLines(ctx, t, s, `SELECT * FROM bino_rolling('t', 'ac1', '1 month', 'month')`, "A|2024-01-31|1|1", "A|-|2|-", "B|-|4|-")
}

// The rows go out with their time in UTC, so the month and the year of a row are
// those in UTC too, whatever the time zone of the machine is.
func TestRunningMacros_TimeZone(t *testing.T) {
	for _, zone := range []string{"UTC", "Europe/Berlin", "America/New_York"} {
		ctx, s := openTestSession(t)
		s.DB().SetMaxOpenConns(1) // the zone is set on one connection
		mustExec(ctx, t, s, "SET TimeZone = '"+zone+"'")
		for kind, date := range map[string]string{
			"first moment": "(d || ' 00:00:00+00')::TIMESTAMPTZ",
			"last moment":  "(last_day(d::DATE) || ' 23:59:59+00')::TIMESTAMPTZ",
			"date in UTC":  "d::DATE AT TIME ZONE 'UTC'",
		} {
			mustExec(ctx, t, s, "CREATE OR REPLACE TABLE t AS SELECT "+date+" AS date, region, ac1 FROM (VALUES"+
				" ('2025-12-01', 'N', 5), ('2026-01-01', 'N', 1), ('2026-02-01', 'N', 2), ('2025-12-01', 'S', 7), ('2026-02-01', 'S', 3)) v(d, region, ac1)")
			month := "strftime(date::TIMESTAMPTZ AT TIME ZONE 'UTC', '%Y-%m')"
			wantLines(ctx, t, s, "SELECT region, "+month+", cum FROM bino_cum('t', 'ac1', 'year', 'month')",
				"N|2025-12|5", "N|2026-01|1", "N|2026-02|3", "S|2025-12|7", "S|2026-01|-", "S|2026-02|3")
			wantLines(ctx, t, s, "SELECT region, "+month+", rolled FROM bino_rolling('t', 'ac1', '2 months', 'month')",
				"N|2025-12|-", "N|2026-01|6", "N|2026-02|3", "S|2025-12|-", "S|2026-01|7", "S|2026-02|3")
			if t.Failed() {
				t.Fatalf("zone %s, %s", zone, kind)
			}
		}
	}
}
