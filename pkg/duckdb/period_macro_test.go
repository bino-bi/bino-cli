package duckdb

import "testing"

// The last actual is in November 2026, the last date in March 2027.
const periodRows = `CREATE TABLE t AS
	SELECT strftime(d, '%Y-%m-%d') AS "date", year(d) * 100 + month(d) AS month,
	       CASE WHEN d < DATE '2026-12-01' THEN 1 END AS ac1, 2 AS pl1
	FROM (SELECT last_day(unnest(generate_series(DATE '2025-01-01', DATE '2027-03-01', INTERVAL 1 MONTH))::DATE) AS d)`

func TestPeriodMacro(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, periodRows)

	for period, want := range map[string]string{
		"2026":              "202601|202612|12",
		"2026-Q4":           "202610|202612|3",
		"2026-q4":           "202610|202612|3",
		"2026-09":           "202609|202609|1",
		"2027":              "202701|202703|3",
		"latest month":      "202611|202611|1",
		"latest quarter":    "202610|202612|3",
		"latest year":       "202601|202612|12",
		"latest 1 month":    "202611|202611|1",
		"latest 3 months":   "202609|202611|3",
		"latest 2 years":    "202501|202612|24",
		"latest 9999 years": "202501|202612|24",
		"ytd":               "202601|202611|11",
		"ytd 2025-03":       "202501|202503|3",
	} {
		wantLines(ctx, t, s, "SELECT min(month), max(month), count(*) FROM bino_period('t', '"+period+"')", want)
	}
	wantLines(ctx, t, s, "SELECT count(*) FROM bino_period('t', 2026)", "12")
	wantLines(ctx, t, s, "SELECT * FROM bino_period('t', 'latest month')", "2026-11-30|202611|1|2")
	// A filter on the result does not look like a period without rows.
	wantLines(ctx, t, s, "SELECT count(*) FROM bino_period('t', '2026') WHERE month = 202701", "0")
	wantLines(ctx, t, s, "WITH c AS (SELECT * FROM t WHERE month < 202603) SELECT max(month) FROM bino_period('c', 'latest month')", "202602")
}

func TestPeriodMacro_Errors(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, periodRows)
	mustExec(ctx, t, s, "CREATE TABLE noac1 AS SELECT * EXCLUDE (ac1) FROM t")
	mustExec(ctx, t, s, "CREATE TABLE nullac1 AS SELECT * REPLACE (NULL::DOUBLE AS ac1) FROM t")
	mustExec(ctx, t, s, "CREATE TABLE empty AS SELECT * FROM t WHERE false")
	mustExec(ctx, t, s, "CREATE TABLE nodate AS SELECT * EXCLUDE (\"date\") FROM t")
	mustExec(ctx, t, s, "CREATE TABLE nodate_empty AS SELECT * FROM nodate WHERE false")

	for _, period := range []string{"'latest months'", "'latest 0 months'", "'ytd 2026'", "'ytd 2026-Q3'", "'2026-09-01'", "'2026-13'", "''", "'Q4-2026'",
		"'from 2026-01'", "'2026 '", "DATE '2026-09-01'"} {
		wantQueryError(ctx, t, s, "SELECT * FROM bino_period('t', "+period+")", "bino_period: cannot read '", "2026-Q3, 2026-09, latest month")
	}
	wantQueryError(ctx, t, s, "SELECT * FROM bino_period('t', NULL)", "bino_period: cannot read NULL")
	wantQueryError(ctx, t, s, "SELECT * FROM bino_period('empty', 'x')", "bino_period: cannot read 'x'")
	for _, src := range []string{"noac1", "nullac1", "empty"} {
		for _, period := range []string{"ytd", "latest 2 quarters"} {
			wantQueryError(ctx, t, s, "SELECT * FROM bino_period('"+src+"', '"+period+"')", "bino_period: "+period+" needs a row with a date and an ac1 value", "fixed period, such as 2026-09")
		}
	}
	wantQueryError(ctx, t, s, "SELECT * FROM bino_period('t', '2031')", "bino_period: 2031 has no rows", "from 2025-01-31 to 2027-03-31")
	wantQueryError(ctx, t, s, "SELECT count(*) FROM bino_period('empty', '2026')", "bino_period: 2026 has no rows", "no row with a date")
	for _, src := range []string{"nodate", "nodate_empty"} {
		wantQueryError(ctx, t, s, "SELECT * FROM bino_period('"+src+"', '2026')", "bino_period: '"+src+"' has no column date")
	}
	// A fixed period does not need actuals.
	wantLines(ctx, t, s, "SELECT count(*) FROM bino_period('noac1', '2026')", "12")
	wantLines(ctx, t, s, "SELECT count(*) FROM bino_period('nullac1', 'ytd 2026-02')", "2")
}

// The date can have every type and every spelling, and comes back as it was.
func TestPeriodMacro_Columns(t *testing.T) {
	ctx, s := openTestSession(t)
	for _, date := range []string{"DATE '2026-09-30'", "TIMESTAMP '2026-09-30 23:59:59'", "'2026-09-30'", "'2026-9-30'", "TIMESTAMPTZ '2026-09-15 12:00:00+00'"} {
		mustExec(ctx, t, s, "CREATE OR REPLACE TABLE t AS SELECT "+date+" AS \"Date\", 1 AS ac1, 7 AS lo, 8 AS hi, 9 AS period, 1 AS named, 'x' AS setname UNION ALL SELECT NULL, 5, 0, 0, 0, 0, 'x'")
		for _, period := range []string{"latest month", "2026-09"} {
			wantLines(ctx, t, s, "SELECT p.\"Date\" = t.\"Date\", typeof(p.\"Date\") = typeof(t.\"Date\") FROM bino_period('t', '"+period+"') p, t WHERE t.lo = 7", "true|true")
			wantLines(ctx, t, s, "SELECT * EXCLUDE (\"Date\") FROM bino_period('t', '"+period+"')", "1|7|8|9|1|x")
		}
	}
	// The names of the macro's own parts are free for a source.
	mustExec(ctx, t, s, "CREATE TABLE base AS SELECT * FROM t")
	wantLines(ctx, t, s, "SELECT count(*) FROM bino_period('base', 'ytd')", "1")
	// AC1 is no slot.
	mustExec(ctx, t, s, `CREATE TABLE upper AS SELECT '2026-09-30' AS "date", 1 AS "AC1"`)
	wantQueryError(ctx, t, s, "SELECT * FROM bino_period('upper', 'ytd')", "needs a row with a date and an ac1 value")
}

// A derive layer and the query of a DataSet can use the public macro, and a
// view built with it can be read by the copy for the field, also more than once.
func TestPeriodMacro_FieldCopy(t *testing.T) {
	ctx, s := openTestSession(t)
	mustExec(ctx, t, s, periodRows)
	mustExec(ctx, t, s, "CREATE VIEW v AS SELECT * FROM bino_period('t', '2026')")
	one := "SELECT * FROM " + PeriodFieldMacroName + "('v', ['', ''], ['latest month', ''], ['latest month', '2026-02'], '')"
	wantLines(ctx, t, s, "SELECT month FROM (SELECT * FROM ("+one+") LIMIT 10)", "202601", "202602", "202611")
	wantLines(ctx, t, s, "SELECT month FROM "+PeriodFieldMacroName+"('v', [''], ['2026-11'], [''], '')", "202611", "202612")
	// A row that is in two periods of one call comes once.
	wantLines(ctx, t, s, "SELECT count(*) FROM "+PeriodFieldMacroName+"('v', ['', ''], ['ytd', 'latest month'], ['ytd', 'latest month'], '')", "11")

	named := "SELECT *, 'M' AS setname FROM " + PeriodFieldMacroName + "('v', ['M', 'Y'], ['latest month', 'ytd'], ['latest month', 'ytd'], 'M') UNION ALL BY NAME SELECT *, 'Y' AS setname FROM " + PeriodFieldMacroName + "('v', ['M', 'Y'], ['latest month', 'ytd'], ['latest month', 'ytd'], 'Y')"
	wantLines(ctx, t, s, "SELECT setname, count(*) FROM (SELECT * FROM ("+named+") LIMIT 100) GROUP BY 1", "M|1", "Y|11")

	// The names of the arguments are free for the columns of a source.
	mustExec(ctx, t, s, "CREATE VIEW w AS SELECT '2026-01-31' AS date, 1 AS ac1, 'n' AS name, 'm' AS names, 's' AS starts, 'e' AS ends")
	wantLines(ctx, t, s, "SELECT * FROM "+PeriodFieldMacroName+"('w', ['A', 'B'], ['ytd', '2026'], ['ytd', '2026'], 'B')", "2026-01-31|1|n|m|s|e")

	mustExec(ctx, t, s, "CREATE OR REPLACE VIEW v AS SELECT *, 'a' AS \"SetName\" FROM t")
	wantQueryError(ctx, t, s, named, "already has a column setname")
	wantQueryError(ctx, t, s, "SELECT * FROM "+PeriodFieldMacroName+"('v', ['', ''], ['2030', '2031'], ['2030', '2031'], '')", "period 2030 has no rows")
	wantQueryError(ctx, t, s, "SELECT * FROM "+PeriodFieldMacroName+"('v', ['', '', ''], ['2030', '2031', ''], ['2030-02', '', '2024'], '')", "period from 2030 to 2030-02 has no rows")
}

// The rows go out with their time in UTC, so a day is a day in UTC too, whatever
// the time zone of the machine is. Every other type has no zone to look at.
func TestPeriodMacro_TimeZone(t *testing.T) {
	for _, zone := range []string{"UTC", "Europe/Berlin", "America/New_York"} {
		ctx, s := openTestSession(t)
		s.DB().SetMaxOpenConns(1) // the zone is set on one connection
		mustExec(ctx, t, s, "SET TimeZone = '"+zone+"'")
		for _, tt := range []struct{ kind, last, first string }{
			{"TIMESTAMPTZ", "'2026-08-31 23:59:59+00'", "'2026-09-01 00:00:00+00'"},
			{"TIMESTAMPTZ", "'2026-10-31 23:59:59+00'", "'2026-11-01 00:00:00+00'"},
			{"TIMESTAMPTZ_NS", "'2026-08-31 23:59:59+00'", "'2026-09-01 00:00:00+00'"}, // of a DATE with AT TIME ZONE
			{"TIMESTAMP", "'2026-08-31 23:59:59'", "'2026-09-01 00:00:00'"},
			{"DATE", "'2026-08-31'", "'2026-09-01'"},
			{"VARCHAR", "'2026-08-31T23:59:59Z'", "'2026-09-01T00:00:00Z'"},
			{"VARCHAR", "'2026-08-31T23:59:59-05:00'", "'2026-09-01T00:00:00+02:00'"},
		} {
			month, next := tt.last[1:8], tt.first[1:8]
			mustExec(ctx, t, s, "CREATE OR REPLACE TABLE t AS SELECT "+tt.last+"::"+tt.kind+" AS date, 1 AS ac1 UNION ALL SELECT "+tt.first+"::"+tt.kind+", 2")
			for period, want := range map[string]string{month: "1", next: "2", "latest month": "2"} {
				wantLines(ctx, t, s, "SELECT ac1 FROM bino_period('t', '"+period+"')", want)
			}
			wantQueryError(ctx, t, s, "SELECT * FROM bino_period('t', '2031')", "from "+tt.last[1:11]+" to "+tt.first[1:11])
		}
	}
}
