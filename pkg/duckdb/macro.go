package duckdb

import (
	"fmt"
	"strings"
)

// ShiftMacroName is the name of the session table macro that shifts a scenario
// slot back in time.
const ShiftMacroName = "bino_shift"

// SlotShiftMacro returns the copy of bino_shift that bino's own derive and
// assert calls for slot use. DuckDB 2.0 rejects a table macro that reads a view
// built with the same macro ("infinite recursion detected"), so each step of a
// derive chain, and a derive over a query that calls bino_shift itself, must
// use a different macro name. Slot names are unique along a chain.
func SlotShiftMacro(slot string) string {
	return "_bino_shift_" + slot
}

// SlotUTCShiftMacro is SlotShiftMacro for a DataSet that also adds up a slot,
// with the statement that creates the copy. It cuts the periods in UTC, as
// bino_cum and bino_rolling do: a row that they add must be in the same period
// for the shift.
func SlotUTCShiftMacro(slot string) (name, create string) {
	name = "_bino_utc_shift_" + slot
	return name, shiftMacroSQL(name, UTCDaySQL(`"date"`))
}

// SlotCumMacro returns the copy of bino_cum that a DataSet uses to derive slot,
// for the reason that SlotShiftMacro has, and the statement that creates it. A
// session has only the copies that its DataSets create: each of them costs time
// at the start.
func SlotCumMacro(slot string) (name, create string) {
	name = "_bino_cum_" + slot
	return name, cumMacroSQL(name)
}

// SlotRollingMacro is SlotCumMacro for bino_rolling.
func SlotRollingMacro(slot string) (name, create string) {
	name = "_bino_rolling_" + slot
	return name, rollingMacroSQL(name)
}

// shiftMacroNames are the names the shift macro is registered under.
var shiftMacroNames = []string{
	ShiftMacroName, SlotShiftMacro("pp1"), SlotShiftMacro("pp2"), SlotShiftMacro("pp3"), SlotShiftMacro("pp4"),
}

// ShiftMacroRevision is bumped whenever the semantics of the bino_shift macro
// change. Dataset results that depend on the macro include it in their cache
// digest, so a macro fix invalidates derived results and nothing else.
const ShiftMacroRevision = 2

// IdentityColumnPattern matches the columns that are NOT part of a row's
// identity: the date column and the sixteen scenario slots. Every other
// column of a dataset (dimensions, their index twins, operation, setname, …)
// identifies the row across periods.
const IdentityColumnPattern = `^(date|(ac|pp|fc|pl)[1-4])$`

// IdentityHelperColumn is a constant column added before the identity key is
// built, so a dataset with no dimension columns still has a (constant) key.
const IdentityHelperColumn = "_bino_one"

// localDaySQL is the day of a row in the zone of the machine.
const localDaySQL = `"date"::DATE`

// shiftMacroSQL is the definition of bino_shift(src, source, shift, grain, fill).
// day is the SQL for the day of a row.
//
//	src    VARCHAR  name of a view or table in the session (read via query_table)
//	source VARCHAR  the slot to read, e.g. 'ac1'
//	shift  VARCHAR  castable to INTERVAL, e.g. '1 year', '2 month'
//	grain  VARCHAR  a date_trunc specifier: day | week | month | quarter | year
//	fill   BOOLEAN  default true: add a row for an identity that exists one
//	                shift earlier but has no row in a period the data covers
//
// It returns every row and column of src plus one column, shifted: the value
// of source on the row with the same identity whose period equals this row's
// period minus shift, or NULL when there is none. The caller aliases shifted
// to the target slot. Periods are keyed on date_trunc(grain, "date"::DATE) on
// both sides, so month ends line up; the shift must also round-trip, so a
// month shift under grain day leaves the 31st empty instead of matching a
// clamped day. Identity is a struct of every non-slot, non-date column, so no
// per-column partitioning is needed and no user text is interpolated.
//
// With fill, an identity that has a row one shift earlier but none in the
// target period gets a row there: identity columns from the earlier row,
// every slot NULL, date the smallest date string the data uses in that
// period (so only periods present in the data are ever created), and
// shifted filled from the earlier row. assert passes fill := false, because
// it compares supplied rows only.
func shiftMacroSQL(name, day string) string {
	return fmt.Sprintf(`CREATE OR REPLACE MACRO %[1]s(src, source, shift, grain, fill := true) AS TABLE
WITH base AS (
  SELECT *, 1 AS %[2]s FROM query_table(src)
), keyed AS (
  SELECT *,
         row(*COLUMNS(lambda c: NOT regexp_matches(c, '%[3]s'))) AS _bino_key,
         date_trunc(grain, %[4]s) AS _bino_period
  FROM base
), periods AS (
  SELECT _bino_period, min("date") AS _bino_date FROM keyed GROUP BY 1
), ident AS (
  SELECT COLUMNS(lambda c: NOT regexp_matches(c, '%[3]s')) FROM keyed
), filled AS (
  SELECT _bino_i.* EXCLUDE (_bino_period), _bino_per._bino_date AS "date", _bino_per._bino_period
  FROM ident _bino_i
  JOIN periods _bino_per
    ON _bino_per._bino_period = (_bino_i._bino_period + shift::INTERVAL)::DATE
   AND (_bino_per._bino_period - shift::INTERVAL)::DATE = _bino_i._bino_period
  WHERE fill
    AND NOT EXISTS (
      SELECT 1 FROM keyed _bino_cur
      WHERE _bino_cur._bino_key = _bino_i._bino_key AND _bino_cur._bino_period = _bino_per._bino_period
    )
), current AS (
  SELECT * FROM keyed UNION ALL BY NAME SELECT * FROM filled
), prior AS (
  SELECT _bino_key, _bino_period, coalesce(*COLUMNS(lambda c: c = source)) AS shifted FROM keyed
)
SELECT _bino_a.* EXCLUDE (%[2]s, _bino_key, _bino_period), _bino_p.shifted
FROM current _bino_a
LEFT JOIN prior _bino_p
  ON _bino_p._bino_key = _bino_a._bino_key
 AND _bino_p._bino_period = (_bino_a._bino_period - shift::INTERVAL)::DATE
 AND (_bino_p._bino_period + shift::INTERVAL)::DATE = _bino_a._bino_period`,
		name, IdentityHelperColumn, IdentityColumnPattern, day)
}

const (
	// CumMacroName is the name of the session table macro for running totals.
	CumMacroName = "bino_cum"
	// RollingMacroName is the name of the session table macro for rolling sums.
	RollingMacroName = "bino_rolling"
	// NumMacroName is the name of the macro that reads a number in German
	// notation.
	NumMacroName = "bino_num"
	// MonthMacroName is the name of the macro that reads a month name.
	MonthMacroName = "bino_month"
	// PeriodMacroName is the name of the session table macro for the rows of
	// one reporting period.
	PeriodMacroName = "bino_period"
	// PeriodFieldMacroName is the copy of bino_period for the period and periods
	// fields of a DataSet. It has its own name for the reason that
	// SlotShiftMacro has.
	PeriodFieldMacroName = "_bino_period"
)

// MacroRevisions has the revision of every macro that a query can call. Bump
// one when the results of the macro change: a DataSet that calls it includes
// the revision in its cache digest.
var MacroRevisions = map[string]int{
	ShiftMacroName:   ShiftMacroRevision,
	CumMacroName:     2,
	RollingMacroName: 2,
	NumMacroName:     1,
	MonthMacroName:   1,
	PeriodMacroName:  2,
}

// runningMacroCTEs are the common table expressions that bino_cum and
// bino_rolling share. fn is the public name for the error messages. _bino_cur
// has the rows of src and the added ones, with four more columns:
//
//	_bino_one  a constant, as in bino_shift. It is NULL here, so it also
//	           stands in for a slot that src does not have.
//	_bino_k    the identity: every column except date and the slots. The
//	           columns are matched in any case, so "Date" is no dimension.
//	_bino_p    the period of the row
//	_bino_v    the value of the slot
//
// An identity gets a row, with the smallest date of the period and every slot
// NULL, in each period of the data that it has no row in, from its first period
// to _bino_last. _bino_first and _bino_last are the first and the last period
// with a value in the slot, over all identities.
//
// _bino_cols counts the columns that COLUMNS finds: 1 when src does not have
// the slot, also when src has no rows. _bino_error is the message for the
// arguments that both macros have. DuckDB looks at the grain of date_trunc
// before any row, so an unknown one is replaced there and reported later.
func runningMacroCTEs(fn string) string {
	return fmt.Sprintf(`
WITH _bino_base AS (
  SELECT *, NULL AS %[2]s FROM query_table(src)
), _bino_keyed AS (
  SELECT *,
         row(*COLUMNS(lambda c: NOT regexp_matches(c, '%[3]s', 'i'))) AS _bino_k,
         date_trunc(CASE WHEN grain IN (%[4]s) THEN grain ELSE 'day' END, %[10]s)::DATE AS _bino_p,
         coalesce(*COLUMNS(lambda c: c IN (source, '%[2]s'))) AS _bino_v
  FROM _bino_base
), _bino_periods AS (
  SELECT _bino_p, min("date") AS _bino_d FROM _bino_keyed GROUP BY 1
), _bino_lim AS (
  SELECT min(_bino_p) AS _bino_first, max(_bino_p) AS _bino_last FROM _bino_keyed WHERE _bino_v IS NOT NULL
), _bino_ident AS (
  SELECT COLUMNS(lambda c: NOT regexp_matches(c, '%[3]s', 'i')) FROM _bino_keyed
  QUALIFY row_number() OVER (PARTITION BY _bino_k ORDER BY _bino_p) = 1
), _bino_cur AS (
  SELECT * FROM _bino_keyed
  UNION ALL BY NAME
  SELECT _bino_i.* EXCLUDE (_bino_p, _bino_v), _bino_per._bino_d AS "date", _bino_per._bino_p
  FROM _bino_ident _bino_i
  JOIN _bino_periods _bino_per ON _bino_per._bino_p > _bino_i._bino_p
  JOIN _bino_lim ON _bino_per._bino_p <= _bino_last
  WHERE NOT EXISTS (
    SELECT 1 FROM _bino_keyed _bino_has
    WHERE _bino_has._bino_k = _bino_i._bino_k AND _bino_has._bino_p = _bino_per._bino_p
  )
), _bino_cols AS (
  SELECT len([*COLUMNS(lambda c: c IN (source, '%[2]s'))]) AS _bino_n
  FROM (SELECT 1) LEFT JOIN _bino_base ON true LIMIT 1
), _bino_common AS (
  SELECT CASE
    WHEN NOT coalesce(source IN (%[5]s), false) THEN '%[1]s: source ' || %[6]s || ' must be one of %[7]s'
    WHEN _bino_n < 2 THEN '%[1]s: ''' || src || ''' has no column ' || source
    WHEN NOT coalesce(grain IN (%[4]s), false) THEN '%[1]s: grain ' || %[8]s || ' must be one of %[9]s'
  END AS _bino_error
  FROM _bino_cols
)`, fn, IdentityHelperColumn, IdentityColumnPattern,
		sqlTexts(macroGrains), sqlTexts(scenarioSlots), quotedArg("source"), strings.Join(scenarioSlots, ", "),
		quotedArg("grain"), strings.Join(macroGrains, ", "), UTCDaySQL(`"date"`))
}

// UTCDaySQL is the day of a date. For a date with a time zone it is the day in
// UTC, because the rows go out in UTC. A plain cast takes the zone of the
// machine. The cast through VARCHAR is there because this branch must also bind
// for the other types.
func UTCDaySQL(date string) string {
	return fmt.Sprintf(`CASE WHEN typeof(%[1]s) IN ('TIMESTAMP WITH TIME ZONE', 'TIMESTAMPTZ_NS')
              THEN (%[1]s::VARCHAR::TIMESTAMPTZ AT TIME ZONE 'UTC')::DATE ELSE %[1]s::DATE END`, date)
}

var (
	macroGrains   = []string{"day", "week", "month", "quarter", "year"}
	scenarioSlots = []string{"ac1", "ac2", "ac3", "ac4", "pp1", "pp2", "pp3", "pp4", "fc1", "fc2", "fc3", "fc4", "pl1", "pl2", "pl3", "pl4"}
)

// sqlTexts writes names as a list of SQL texts. The names are the constants of
// this file.
func sqlTexts(names []string) string { return "'" + strings.Join(names, "', '") + "'" }

// quotedArg is the SQL for the value of a macro argument in an error message.
func quotedArg(arg string) string { return "coalesce('''' || " + arg + " || '''', 'NULL')" }

// cumMacroSQL is the definition of bino_cum(src, source, reset, grain).
//
//	src    VARCHAR  name of a view, table or CTE (read via query_table)
//	source VARCHAR  the slot to add up, e.g. 'ac1'
//	reset  VARCHAR  where the total starts again: year | quarter | month | none
//	grain  VARCHAR  day | week | month | quarter | year
//
// It returns every row and column of src, the rows that runningMacroCTEs adds,
// and one column, cum: the total of source over the rows of the same identity
// since the restart, up to and with the period of the row. cum is NULL after
// the last period with a value in the slot, and before the first value since
// the restart. Several rows of one identity in one period all have the total of
// the whole period. The restart goes by the date of the row, so a week that
// starts in December and has its date in January counts for January, and a reset
// shorter than the grain also restarts inside a period.
func cumMacroSQL(name string) string {
	return fmt.Sprintf(`CREATE OR REPLACE MACRO %[1]s(src, source, reset, grain) AS TABLE%[2]s, _bino_args AS (
  SELECT CASE
    WHEN _bino_error IS NOT NULL THEN error(_bino_error)
    WHEN NOT coalesce(reset IN ('year', 'quarter', 'month', 'none'), false)
      THEN error('%[3]s: reset ' || %[4]s || ' must be one of year, quarter, month, none')
    ELSE true
  END AS _bino_ok
  FROM _bino_common
)
SELECT _bino_c.* EXCLUDE (%[5]s, _bino_k, _bino_p, _bino_v),
       CASE WHEN _bino_p <= _bino_last THEN
         sum(_bino_v::DECIMAL(38,6)) OVER (
           PARTITION BY _bino_k, CASE WHEN reset IN ('year', 'quarter', 'month')
             THEN date_trunc(CASE WHEN reset IN ('year', 'quarter', 'month') THEN reset ELSE 'year' END, %[6]s) END
           ORDER BY _bino_p)::DOUBLE
       END AS cum
FROM _bino_cur _bino_c, _bino_lim, _bino_args
WHERE _bino_ok`, name, runningMacroCTEs(CumMacroName), CumMacroName, quotedArg("reset"), IdentityHelperColumn, UTCDaySQL(`"date"`))
}

// rollingMacroSQL is the definition of bino_rolling(src, source, span, grain).
// src, source, grain and the added rows are those of bino_cum.
//
//	span  VARCHAR  length of the window, e.g. '12 months' or '1 year'. It is a
//	               whole number of periods of the grain, because a window that
//	               ends inside a period reads one period too much or too little.
//
// The extra column is rolled: the sum of source over the rows of the same
// identity in the window that ends with the period of the row. rolled is NULL
// until the window is full, that is until it starts at or after the first
// period with a value in the slot, and after the last period with one.
func rollingMacroSQL(name string) string {
	return fmt.Sprintf(`CREATE OR REPLACE MACRO %[1]s(src, source, span, grain) AS TABLE%[2]s, _bino_args AS (
  SELECT CASE
    WHEN _bino_error IS NOT NULL THEN error(_bino_error)
    WHEN NOT coalesce(regexp_full_match(span, '[1-9][0-9]{0,3} (day|week|month|quarter|year)s?'), false)
      THEN error('%[3]s: span ' || %[4]s || ' must be a number from 1 to 9999 and one of %[5]s, for example ''12 months''')
    WHEN NOT CASE grain
        WHEN 'day' THEN true
        WHEN 'week' THEN regexp_matches(span, 'day|week') AND date_part('day', span::INTERVAL) %% 7 = 0
        WHEN 'month' THEN regexp_matches(span, 'month|quarter|year')
        WHEN 'quarter' THEN regexp_matches(span, 'month|quarter|year') AND date_part('month', span::INTERVAL) %% 3 = 0
        ELSE regexp_matches(span, 'month|quarter|year') AND date_part('month', span::INTERVAL) = 0
      END
      THEN error('%[3]s: span ''' || span || ''' does not fit grain ''' || grain || ''', use ' || CASE grain
        WHEN 'week' THEN 'weeks, or days in steps of 7'
        WHEN 'month' THEN 'months, quarters or years'
        WHEN 'quarter' THEN 'quarters, years, or months in steps of 3'
        ELSE 'years, quarters in steps of 4, or months in steps of 12' END)
    ELSE span::INTERVAL - ('1 ' || grain)::INTERVAL
  END AS _bino_back
  FROM _bino_common
)
SELECT _bino_c.* EXCLUDE (%[6]s, _bino_k, _bino_p, _bino_v),
       CASE WHEN _bino_p <= _bino_last AND (_bino_p - _bino_back)::DATE >= _bino_first THEN
         sum(_bino_v::DECIMAL(38,6)) OVER (
           PARTITION BY _bino_k ORDER BY _bino_p RANGE BETWEEN _bino_back PRECEDING AND CURRENT ROW)::DOUBLE
       END AS rolled
FROM _bino_cur _bino_c, _bino_lim, _bino_args
WHERE _bino_back IS NOT NULL`, name, runningMacroCTEs(RollingMacroName), RollingMacroName, quotedArg("span"),
		strings.Join(macroGrains, ", "), IdentityHelperColumn)
}

const periodMonthPattern = `[1-9]\d{3}-(0[1-9]|1[012])`

// periodPattern matches every text that bino_period reads.
const periodPattern = `[1-9]\d{3}(-[Qq][1-4]|-(0[1-9]|1[012]))?` +
	`|latest (month|quarter|year)|latest [1-9]\d{0,3} (month|quarter|year)s?|ytd( ` + periodMonthPattern + `)?`

// periodMacroSQL is the definition of bino_period(src, period).
//
//	src     VARCHAR  name of a view, table or CTE (read via query_table)
//	period  VARCHAR  a text that periodPattern matches, or a year as a number
//
// It returns the rows of src with a date in the period, and every column as it
// is. "latest" and "ytd" count from the last row with a value in ac1, never
// from the last date of src. A period without rows is an error.
func periodMacroSQL() string {
	return fmt.Sprintf(`CREATE OR REPLACE MACRO %[1]s(src, period) AS TABLE%[2]s`, PeriodMacroName, periodMacroBody("'"+PeriodMacroName+": '",
		fmt.Sprintf("'' AS _bino_name, CASE WHEN regexp_full_match(period::VARCHAR, '%s') THEN period::VARCHAR END AS _bino_from, _bino_from AS _bino_to, 1 AS _bino_ord", periodPattern),
		"''", quotedArg("period::VARCHAR"), "'"+PeriodMacroName+": ''' || src || ''' has no column date'"))
}

// periodFieldMacroSQL is the definition of _bino_period(src, names, starts, ends, name).
//
//	names   VARCHAR[]  the name of each period in the field periods, or an empty
//	                   one for the field period
//	starts  VARCHAR[]  the text that each period starts with. An empty one
//	                   leaves the start open.
//	ends    VARCHAR[]  the text that each period ends with, or an empty one
//	name    VARCHAR    the rows of the periods with this name come back. The
//	                   caller adds it as the column setname, so src must not have
//	                   one, unless the name is empty.
//
// A row that is in several periods comes once. The caller has checked the texts.
// The check for rows looks at all periods and not only at those with this name:
// the copies are branches of one UNION ALL that run side by side, and the error
// is then the same one whichever comes first.
func periodFieldMacroSQL() string {
	return fmt.Sprintf(`CREATE OR REPLACE MACRO %[1]s(src, names, starts, ends, name) AS TABLE%[2]s`, PeriodFieldMacroName,
		periodMacroBody("coalesce('periods.' || nullif(_bino_name, '') || ': ', '') || 'period '",
			"unnest(names) AS _bino_name, unnest(starts) AS _bino_from, unnest(ends) AS _bino_to, unnest(range(len(starts))) AS _bino_ord",
			"name", "''", "'period: the dataset has no column date'"))
}

// periodMacroBody is the query of both macros. ask has the columns of each
// period: _bino_name, the two texts _bino_from and _bino_to, and _bino_ord, its
// place in the list. The others are SQL too: prefix starts each error message
// about one period, name is the one of the wanted periods, and bad is a period
// that cannot be read, which has NULL as its text. noDate is the message for a
// src without a date.
//
// NULL AS _bino_one stands in for a column that src does not have, and
// _bino_cols counts the columns that were found, as in runningMacroCTEs.
func periodMacroBody(prefix, ask, name, bad, noDate string) string {
	return fmt.Sprintf(`
WITH _bino_base AS (
  SELECT *, NULL AS %[1]s FROM query_table(src)
), _bino_rows AS (
  SELECT *,
         coalesce(*COLUMNS(lambda c: lower(c) IN ('date', '%[1]s'))) AS _bino_date,
         %[11]s AS _bino_d,
         coalesce(*COLUMNS(lambda c: c IN ('ac1', '%[1]s'))) AS _bino_v
  FROM _bino_base
), _bino_lim AS (
  SELECT min(_bino_d) AS _bino_min, max(_bino_d) AS _bino_max, max(_bino_d) FILTER (WHERE _bino_v IS NOT NULL) AS _bino_last FROM _bino_rows
), _bino_cols AS (
  SELECT len([*COLUMNS(lambda c: lower(c) IN ('date', '%[1]s'))]) AS _bino_dates,
         len([*COLUMNS(lambda c: lower(c) IN ('setname', '%[1]s'))]) AS _bino_sets
  FROM (SELECT 1) LEFT JOIN _bino_base ON true LIMIT 1
), _bino_ask AS (
  SELECT %[2]s
), _bino_span AS (
  SELECT *,
         CASE WHEN _bino_from = _bino_to THEN _bino_from
              ELSE concat_ws(' ', 'from ' || nullif(_bino_from, ''), 'to ' || nullif(_bino_to, '')) END AS _bino_t,
         %[3]s AS _bino_lo,
         %[4]s AS _bino_hi
  FROM _bino_ask, _bino_lim
), _bino_checked AS (
  SELECT *, CASE
    WHEN _bino_dates < 2 THEN %[8]s
    WHEN %[6]s <> '' AND _bino_sets > 1 THEN 'periods fills the column setname, and the dataset already has a column setname'
    WHEN _bino_from IS NULL
      THEN %[5]s || 'cannot read ' || %[7]s || ', use 2026, 2026-Q3, 2026-09, latest month, latest 3 months, ytd or ytd 2026-09'
    WHEN _bino_lo IS NULL
      THEN %[5]s || _bino_t || '%[10]sand there is none. Use a fixed period, such as 2026-09'
    WHEN NOT EXISTS (SELECT 1 FROM _bino_rows WHERE _bino_d >= _bino_lo AND _bino_d < _bino_hi)
      THEN %[5]s || _bino_t || '%[9]s' || coalesce('the dates of the data go from ' || _bino_min || ' to ' || _bino_max, 'the data has no row with a date')
  END AS _bino_error
  FROM _bino_span, _bino_cols
), _bino_args AS (
  SELECT CASE WHEN count(_bino_error) > 0 THEN error(arg_min(_bino_error, _bino_ord))
              ELSE list({'lo': _bino_lo, 'hi': _bino_hi}) FILTER (WHERE _bino_name = %[6]s) END AS _bino_spans
  FROM _bino_checked
)
SELECT COLUMNS(lambda c: c NOT IN ('%[1]s', '_bino_date', '_bino_d', '_bino_v', '_bino_spans') AND NOT (%[6]s <> '' AND lower(c) = 'setname'))
FROM _bino_rows, _bino_args
WHERE len(list_filter(_bino_spans, lambda s: _bino_d >= s.lo AND _bino_d < s.hi)) > 0`,
		IdentityHelperColumn, ask, periodStartSQL("_bino_from"), periodEndSQL("_bino_to"), prefix, name, bad, noDate, periodEmpty, periodNoActual, UTCDaySQL("_bino_date"))
}

const (
	periodEmpty    = " has no rows, "
	periodNoActual = " needs a row with a date and an ac1 value, "
)

// IsEmptyPeriod reports whether err is the one of a period without rows, or of
// a latest period without an actual. Another period can help then.
func IsEmptyPeriod(err error) bool {
	return strings.Contains(err.Error(), periodEmpty) || strings.Contains(err.Error(), periodNoActual)
}

// periodStartSQL is the first day of the period that the text t names. It is
// NULL when the text needs a last actual and there is none.
func periodStartSQL(t string) string {
	return fmt.Sprintf(`CASE
           WHEN %[1]s = '' THEN '-infinity'::DATE
           WHEN %[1]s = 'ytd' THEN date_trunc('year', _bino_last)::DATE
           WHEN %[1]s LIKE 'latest%%' THEN (date_trunc(%[2]s, _bino_last)
             - ((coalesce(nullif(regexp_extract(%[1]s, '[0-9]+'), ''), '1')::INT - 1) || ' ' || %[2]s)::INTERVAL)::DATE
           WHEN %[1]s LIKE 'ytd%%' OR len(%[1]s) = 4 THEN make_date(regexp_extract(%[1]s, '[0-9]{4}')::INT, 1, 1)
           ELSE %[3]s
         END`, t, periodUnitSQL(t), periodFirstSQL(t))
}

// periodEndSQL is the day after the period, in the same way.
func periodEndSQL(t string) string {
	return fmt.Sprintf(`CASE
           WHEN %[1]s = '' THEN 'infinity'::DATE
           WHEN %[1]s = 'ytd' THEN (date_trunc('month', _bino_last) + INTERVAL 1 MONTH)::DATE
           WHEN %[1]s LIKE 'latest%%' THEN (date_trunc(%[2]s, _bino_last) + ('1 ' || %[2]s)::INTERVAL)::DATE
           WHEN len(%[1]s) = 4 THEN make_date(%[1]s::INT + 1, 1, 1)
           ELSE (%[3]s + CASE WHEN regexp_matches(%[1]s, '[Qq][1-4]$') THEN INTERVAL 3 MONTH ELSE INTERVAL 1 MONTH END)::DATE
         END`, t, periodUnitSQL(t), periodFirstSQL(t))
}

func periodUnitSQL(t string) string {
	return fmt.Sprintf("coalesce(nullif(regexp_extract(%s, 'month|quarter|year'), ''), 'month')", t)
}

// periodFirstSQL is the first day of the quarter or the month at the end of t.
func periodFirstSQL(t string) string {
	return fmt.Sprintf(`make_date(regexp_extract(%[1]s, '[0-9]{4}')::INT,
             CASE WHEN regexp_matches(%[1]s, '[Qq][1-4]$') THEN right(%[1]s, 1)::INT * 3 - 2 ELSE right(%[1]s, 2)::INT END, 1)`, t)
}

// numMacroSQL is the definition of bino_num(t): a text in German notation as a
// DOUBLE, such as '1.234,56', '1.234,56-' or '(1.234,56)'. Every other text is
// NULL, also '12.5' and '0.123', where the dot cannot be a thousands separator,
// a text with two signs, and one with a line break. A value that is a number already stays as it is:
// as a text, 1.234 would read as 1234.
//
// The minus is left out of a zero, because -0.0 is a DOUBLE of its own.
func numMacroSQL() string {
	const digits = `([1-9]\d{0,2}(\.\d{3})+|\d+)(,\d+)?`
	return fmt.Sprintf(`CREATE OR REPLACE MACRO %[1]s(t) AS (CASE
  WHEN regexp_matches(typeof(t), '^(DECIMAL|DOUBLE|FLOAT|[A-Z]*INT)') THEN TRY_CAST(t::VARCHAR AS DOUBLE)
  WHEN regexp_full_match(trim(t::VARCHAR), '[-+]? *%[2]s|%[2]s *-|\( *%[2]s *\)')
    THEN CASE WHEN regexp_matches(t::VARCHAR, '[-(].*[1-9]|[1-9].*-') THEN -1 ELSE 1 END
      * TRY_CAST(replace(regexp_replace(t::VARCHAR, '[^0-9,]', '', 'g'), ',', '.') AS DOUBLE)
END)`, NumMacroName, digits)
}

// monthMacroNames are the German and English names and short forms of the
// months, in lower case.
var monthMacroNames = [12][]string{
	{"jan", "januar", "january", "jän", "jänner"},
	{"feb", "februar", "february"},
	{"mar", "mär", "mrz", "mae", "märz", "maerz", "march"},
	{"apr", "april"},
	{"mai", "may"},
	{"jun", "juni", "june"},
	{"jul", "juli", "july"},
	{"aug", "august"},
	{"sep", "sept", "september"},
	{"okt", "oct", "oktober", "october"},
	{"nov", "november"},
	{"dez", "dec", "dezember", "december"},
}

// monthMacroSQL is the definition of bino_month(t): the number of the month
// that a text names, in German or English, in any case. A dot after the name and
// a year of two or four digits behind it are allowed, as in 'Mrz. 26'. Every
// other text is NULL.
func monthMacroSQL() string {
	var b strings.Builder
	fmt.Fprintf(&b, `CREATE OR REPLACE MACRO %s(t) AS (CASE regexp_extract(lower(trim(t::VARCHAR)), '^([a-zä]+)\.?([ -](\d{2}|\d{4}))?$', 1)`, MonthMacroName)
	for i, names := range monthMacroNames {
		for _, name := range names {
			fmt.Fprintf(&b, " WHEN '%s' THEN %d", name, i+1)
		}
	}
	b.WriteString(" END)")
	return b.String()
}
