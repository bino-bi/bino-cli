---
name: bino-data-modeling
description:
  Mapping first - say in a DataSet which source column goes into which slot (ac/pp/fc/pl, category,
  rowGroup, date) with source and mapping, without SQL. Write a query only for ratios, averages,
  distinct counts, joins and the other listed cases. Also variances, previous year, year to date,
  rolling sums, grain and reporting period. Use before you write or change any DataSet, and when the
  bino-data autopilot phase models a source into datasets. Owns the honest
  "the data can't satisfy this" - populate unmet[] rather than fabricate a column.
---

# Modeling source data into a bino DataSet

Turn raw, probed source columns into the IBCS data model the report needs - and be honest when the
data can't answer the brief. Apply `bino-ibcs` for the scenario/variance meanings.

## Read the file right

Check the columns and sample rows of `introspect_source` before you model anything.

- **CSV**: `columns` (name to DuckDB type) finds a column by its name and never renames one. Columns
  you do not list keep the detected type. A file without a header row needs `header: false` and
  `columnNames` in the order of the file; add `columns` for the types. `columnNames` and `columns`
  together always need `header`: `false` for no header row, `true` to replace the names in it. Without
  `header`, the first row of a file with only text is taken for a header and is missing in the data.
  Set `delimiter` when columns run together or a text is cut at a comma; `columns` alone often finds it.
- `values` in the answer has all values of each column with at most 20 different ones, for a file. There you
  see that `Version` holds `Ist` and `Plan`, and how they are spelled.
- **German CSV** (`;`, `1.234,56`, `31.12.2025`): set `locale: de` (from Bino v0.141.0 on). It stands for
  `delimiter: ";"`, `thousands: "."`, `decimalSeparator: ","` and `dateFormat: "%d.%m.%Y"`, and a field
  you set yourself wins. Look at the sample rows first: `12.5` would become 125, and `31.12.25` the year
  25 without `dateFormat: "%d.%m.%y"`. A minus behind the number (`75,00-`), brackets or any other text
  keep the whole column as text, and are an error after row 20480: declare the column with
  `columns: { amount: VARCHAR }` and convert it with `bino_num` in a query.
- **Excel**: the options are `sheet`, `range`, `skipRows` and `header`. A title above the table needs
  `skipRows: n`, or a `range` that starts at the header row (`A4:D7`, `A4:D` with an open end). Never
  both. Blank rows are left out. A note or a total below the table is read as a row, so a total would
  count twice: end the `range` above it.
- The CSV options (`locale`, `delimiter`, `thousands`, `decimalSeparator`, `dateFormat`, `columns`,
  `columnNames`) do nothing on other types. A number or a day that is a text there needs a query with a cast.

## Mapping first

A DataSet says with `source` and `mapping` where each value comes from. This is the normal way. Bino sums the
amounts, puts the rows in groups and keeps an empty value empty. **Do not start with a query.**

1. Look at the columns and their values: `introspect_source` for a new file, `get_columns` and `profile_data`
   for a DataSource of the project.
2. Write one entry per target. Left is the target in Bino, right the column of the source:

```yaml
spec:
  source: sales_csv
  mapping:
    category: Region
    date: Month
    ac1: { column: Sales, where: { Version: Actual } } # only these rows
    pl1: { column: Sales, where: { Version: Plan } }
  where: { Country: Germany } # leaves rows out of the whole DataSet
```

3. `validate_draft(yaml)`, write it, then read the numbers and the **warnings** with `get_rows`. A warning
   such as `96 rows with Version = Budget are in no slot` is a question for the author or a line in `where`.

| To do | Write |
| --- | --- |
| Actual and plan in two columns | `ac1: Actual` and `pl1: Plan` |
| Actual and plan in one column, the name in another | `ac1: { column: Sales, where: { Version: Actual } }` |
| More than one value, or an empty cell | `where: { Version: [Budget, Plan] }`, `where: { Version: null }` |
| All but one value, or a span | `where: { Type: { not: Internal } }`, `where: { Account: { from: 4000, to: 4999 } }` |
| Number of rows | `ac1: { count: true }` |
| Turn the sign | `negate: true`, or only for some rows `negate: { Type: Cost }` |
| A fixed text | `rowGroup: { value: Sales }` |
| An own order of rows | `category: { column: Item, order: [Sales, Cost, Result] }` |
| A day that is a text | `date: { column: Day, format: "%d.%m.%Y" }` |
| Month and year in two columns, or a fixed year | `date: { column: Month, year: Year }`, `year: 2026` |
| Several days of one month in one row | `date: { column: Day, grain: month }` |
| A column for a filter or a text | `_country: Country` |

- Rows come in groups by all targets that are not a slot. Two rows with the same targets are added up, so map every
  column that the report shows, and no other.
- The numbers for the order (`categoryIndex`, `rowGroupIndex`, ...) come by themselves, in the order of the file.
  A database or a gateway has no order of rows: write `order` there. Map an index only to take the number from a
  column of the source.
- A slot without a matching row is empty and not 0. Never fill it.
- **Signs, for example in a profit and loss statement.** Revenue and negative costs in one file: map them as they
  are, without `negate` and `operation`. The total is right, and no query is needed. Positive costs in the file:
  `negate: { Type: Cost }` on each slot, and the total is right too. A DataSet with only costs: `negate: true` shows
  them as positive numbers.
- Only a Table with `type: opt` or `optnototal` can show a positive cost with a minus in front and subtract it. This
  needs `negate` with a condition and `operation` from a column with `+` and `-`. A chart or a Table of another
  type then shows the cost as a negative number.
- A value needs quotes when YAML changes it: `"0400"`, `"1.10"`. In a registry package it must have them.
- In a live artefact a request value can only be a value in `where` or `negate`, never a column:
  `where: { Region: "${REGION}" }`.
- The steps are `source`, `where`, `mapping`, `derive`, `period`, `constants`. So `derive` and `period` below
  work with a mapping as they do with a query.

When `outline_kind("DataSet")` shows no `mapping`, the Bino is older than v0.144.0: write a query.

## Map raw columns → scenarios

From the brief's `scenario_setup`, decide which raw column, or which value of a column, carries each
scenario slot:

- A realized/actuals column → `ac1` (a second, _distinct_ actuals measure → `ac2`, …; the numbered
  slots are different scenarios of the same type - IBCS WG1 "more scenarios per type").
- A prior-period / last-year column → `pp1` (alias `py`). No such column, but the source has rows
  for the prior period at the grain → declare `derive:` and `period:` on the DataSet instead (see below).
- A budget / target / plan column → `pl1` (alias `bu`).
- A forecast column → `fc1`.

bino applies IBCS notation by these codes, in a mapping and in the result of a query.

**When it is not clear which column or value is the plan or the previous year, ask.** Names such as `Budget`,
`Vorjahr`, `Hochrechnung`, `Version 2` or `Ziel` are a hint and no answer. If the request names the column or the
value, or the values leave only one reading (`Actual` and `Plan` for "actual against plan"), map it and say what
you took. Otherwise show what is there and ask one short question per slot:

> The column `Version` has the values `Ist`, `Budget` and `Hochrechnung`. Which one is the plan? Shall the
> others be left out, or do they get a slot of their own?

In the autopilot put the question into `unmet[]` of the data plan, leave the slot out and return **blocked**. A
missing column is better than a wrong one.

## Derive variances

Only the variances the **primary message** needs (`d_` absolute, `dr_` relative), with the favorable
direction the brief specified:

```
{type}{base}_{delta}_{direction}    e.g.  dac1_pl1_pos   drac1_pp1_neg
```

The component computes them from the slots of each row: list them in its `variances`, and follow the
schema (`outline_kind`). They need no column in the DataSet.

The `direction` (`pos`/`neg`/`neu`) is the measure's **polarity** (UN 4.1): is "more" favorable
(revenue) or unfavorable (cost)? It drives the variance colour (green/red/blue), so it encodes
_impact_, not sign - a cost decrease is `pos`. If the favorable sign is genuinely ambiguous, it's an
`open_question` for the human, not a guess.

## When a mapping is not enough - SQL

Write `query` in place of `source` and `mapping` only for:

- an average, a smallest or a largest value
- a ratio, a share or any calculation between columns (`price * quantity`)
- a distinct count, such as the number of customers
- a join of two sources, or two files one below the other
- months as columns (`Jan`, `Feb`, ...), which must become rows
- a number or a day that is a text and that the DataSource cannot read, with `bino_num` or a cast
- a closing balance, a currency rate or another step between the source and the slots
- positive costs with a minus in front in a Table with `type: opt`, when the source has no column with `+` and `-`.
  Do this only when the author asks for it

No reason for a query, because a mapping and the components can do it:

- A profit and loss statement with revenue and costs: see the signs above.
- Leave out the months after the last actual: `period: ytd`, or a range for more years.
- Compare only the months that have an actual: `filter: "ac1 IS NOT NULL"` on the Table or chart. A month without an
  actual in the middle is a gap in the data. Keep it in the DataSet, and say it to the author and in the report.
- Actual against plan per region and month: a ChartTime per region with the variance, or a Table of the regions with
  `interval: month`, in parts of a few months when it is too wide. Do not write a query only to get month names such as
  `Jan` as the rows of a Table. Do that only when the author asks for a Table with the months as rows.
- One region per chart: a `filter` on the component, or a `SmallMultiple`.

One average in a report is no reason to write the other DataSets of the report in SQL. When a mapping is almost
enough, `bino dataset sql <name>` prints its SQL: put it in `query`, and the source in `dependencies`, and go on
from there.

Rules for a query:

1. `get_columns("<source>")` to get the **real** raw column names before writing any SQL.
2. Write typed SQL that outputs the slots and the grain dimension(s).
   Cast a day column to `DATE`: a component gets it as `2026-01-31`, so its `filter` can say
   `date <= '2026-01-31'`. A `TIMESTAMP` keeps its time (`2026-01-31T00:00:00Z`) and does not match.
   The result of `date_trunc` is a `TIMESTAMP` too: `date_trunc('month', d)::DATE`. A filter that does
   not fit gives the warning `filter-day-time` in `bino build` and `bino lint --with-data`.
   An unquoted date in a manifest (param default, constant, inline row) is the plain day as well.

## Check the DataSet

1. `validate_draft(yaml)` before writing the manifest; fix every diagnostic.
2. After the data manifests exist, run the **single** `validate_project(execute_queries:true)` pass
   for the run (this executes the SQL - see the safety rules in `bino-orchestration`). Read its
   data-validation warnings: a null scenario fill or a missing column is a **blocker**, not a nuance.
   The `derive:`/`assert:` checks are hard errors even under `--data-validation warn`: a duplicate
   identity in a period, an `assert` mismatch, a slot both supplied and derived, a missing `from` or
   `date` column. A derived slot that is NULL on every row is a warning: the DataSet has no prior
   period, or less data than the window of `rolling` - widen the data or drop the slot.
   The warning `sum-added-up` means that a component adds up a year to date over several months, and the
   number is wrong: set `period: latest month`.

## Previous period - derive, don't fabricate

A `pp` slot is a declaration, not a column you have to find. When the source has **history at the
declared grain** (rows for the prior period exist for the same identities), do not look for a
prior-year column and do not hand-write a self-join; declare the slot on the DataSet:

```yaml
spec:
  source: sales
  mapping: # no pp column here
    category: region
    date: month
    ac1: revenue
  derive:
    pp1: { from: ac1, shift: 1 month, grain: month }
    pp2: { from: ac1, shift: 1 year, grain: month }
  period: latest month # next to derive
```

bino matches rows of the same identity (every column except `date` and the scenario slots) one shift
earlier and fills the slot; rows without a prior period get NULL. Record it in the DATA PLAN's
`datasets[].derived` as "derived, not supplied" with its `shift` and `grain`. If the source already
carries the column, map it (or keep it in the query) and declare the same shape under `assert:` so the build
checks it. The caption follows the shift: a year shift keeps `PY` for `pp1` and `PY2` for
`pp2`, anything else is captioned `PP`. When slots read each other, the first shift counts.

One trap in a query: the index twins (`categoryIndex`, `rowGroupIndex`, …) are part of the identity, so compute
them from a stable attribute, never as a per-period rank. A mapping does this right. An identity that exists only in the prior
period is kept: `derive` adds its row with an empty actual and the slot filled, so the drop stays
visible.

## Year to date and rolling sums - `derive`, not SQL

From Bino v0.143.0 on, `derive` also adds up a slot over time. Use this first, and never a window function:

```yaml
spec:
  source: sales
  mapping:
    category: region
    date: { column: day, grain: month } # one row per month
    ac1: revenue
  derive:
    pp1: { from: ac1, shift: 1 year, grain: month } # the month one year ago
    ac2: { from: ac1, cumulate: year, grain: month } # year to date
    pp2: { from: ac2, shift: 1 year, grain: month } # year to date one year ago
    ac3: { from: ac1, rolling: 12 months, grain: month } # the last 12 months
  period: latest month
```

- **One month and its year to date next to each other** is this `derive` with **one** `period: latest month`.
  One row has both, so the Table takes `scenarios: [ac1, pp1, ac2, pp2]` and
  `variances: [dac1_pp1_pos, dac2_pp2_pos]`. Two Tables, one with `ac1` and one with `ac2`, read the same
  DataSet. Do not use `periods` or two DataSets for it.
- An entry has `from`, `grain` and exactly one of `shift`, `cumulate` and `rolling`. `cumulate` is `year`,
  `quarter`, `month` or `none` (never starts again). `shift` fills only `pp1` to `pp4`.
- A sum stays in the family of `from`: a sum of `ac1` goes to `ac2`, a sum of `pl1` to `pl2`.
- `from` can be another derived slot, and the order of the entries does not matter.
- Only for amounts. A ratio, a share, a headcount or a closing balance must not be added up.
- **Never add up a `cumulate` or `rolling` slot over months.** A Table, a ChartStructure and a ChartBullet need
  `period: latest month`, not `ytd` and not `latest year`. A ChartTime of the year to date per month needs its own
  DataSet with `period: latest year` and `dateInterval: month`.
- A region without a row in a month gets one when any other row has this month, and its total goes on. Do not
  fill the month with 0. A rolling sum is empty until the data fills the window, so bring at least 12 months, and
  24 for a comparison with last year.
- `ac2` has the caption `AC2` and `pp2` the caption `PY2`. To name them, write an Internationalization document
  with `code` (the language of the report) and `content: { global.ac2: "_AC", global.pp2: "_PY" }`. `_` is the
  sign for a year to date. A caption is no reason for a second DataSet.
- `titleDateLink: ytd` or `mat` on a page or card writes only the sign in the title (`_Nov 2026`, `~Nov 2026`).
  The numbers come from `derive`. `ytd` takes the month of `titleDateEnd`, `mat` that of `titleDateStart`: set it,
  or the title has the current month.

When `outline_kind` shows no `cumulate` at `derive`, the Bino is older: use `bino_cum` and `bino_rolling` below.

## Reporting period - `period`, not a filter

From Bino v0.142.0 on, `period` on the DataSet keeps only the rows of the reporting period. It runs after
`derive`, so the prior period is still there for the comparison.

- **Set `period` whenever the DataSet has `derive`.** Without it, the rows of the prior period stay in the
  result, and a Table adds both years. `bino lint` and `validate_project` give the hint
  `dataset-derive-without-period`.
- **Leave `period` out only for a chart that shows both periods on purpose**, such as a ChartTime over two
  years. The hint stays then, and that is fine: the project is valid with it. Give a Table for the same
  numbers its own DataSet with a `period`.
- **Do not write a condition on the date for it**, not in `where` and not as a `WHERE` in a query, and no date
  `filter` on the components. It takes away the rows that `derive` needs, and the `pp` slot is then empty. A query that reads one
  month and has no `date` in its result can keep its `WHERE`.
- Forms: `2026`, `2026-Q3`, `2026-09`, `latest month`, `latest quarter`, `latest year`, `latest 3 months`,
  `ytd`, `{ ytd: 2026-09 }`, `{ from: 2026-01, to: 2026-09 }` or a list like `[2025, 2026-Q1]`. A day is
  refused.
- "This year against last year" is `period: ytd`: both years then have the same months. `latest year` also has
  the months after the last actual when the data has a plan for them, and the total compares 9 months with 12.
- `latest` and `ytd` count from the last row with a value in `ac1`, never from today. Without an `ac1`
  value, use a fixed period.
- `period: ytd` keeps one row per month, and a Table adds them to one total: for only the year to date, without
  the month next to it, `period: ytd` and `pp1` are enough. With a `cumulate` slot use `latest month`, otherwise
  the total counts months twice.
- One DataSet has one period: a Table of the month and a ChartTime of the year need two DataSets.
- `periods` is for a Table with one block of columns per period and a name over each block, such as
  `periods: { Q1: 2026-Q1, Q2: 2026-Q2 }` with `interval: setname` on the Table. It fills the column `setname`,
  so the mapping or the query must not have it. A month next to its year to date needs no `periods`, see above.
- For a report that runs on a schedule, write `period: ${REPORT_PERIOD:latest month}`.
- A period without rows fails the build, and the message names the first and last date of the data.
- In a query, `bino_period(src, period)` gives the rows of one period, with the period as a text like
  `'ytd 2026-09'`. Use it only when a later step of the same query needs them.

When `outline_kind` shows no `period` on the DataSet, the Bino is older and refuses the key. Then give
every Table and chart a `filter: "date >= '2024-01-01'"` instead.

## SQL functions, when `derive` is not enough

**Do not write a running or rolling sum with a window function by hand.** `SUM(...) OVER (... ORDER BY
date)` misses an identity without a row in a period, and `ROWS BETWEEN 11 PRECEDING` counts rows, not
months. The numbers are then wrong without a message. Take `cumulate` or `rolling` in `derive`. Only when a later
step of the same query needs the sum, use the SQL functions of Bino (from v0.141.0 on):

- `bino_cum(src, source, reset, grain)`: running total in the column `cum`. `reset` is `'year'` (year to
  date), `'quarter'`, `'month'` or `'none'`.
- `bino_rolling(src, source, span, grain)`: rolling sum in the column `rolled`, for example over
  `'12 months'`. It is empty until the window is full.
- `bino_num(text)`: number from a German text such as `'1.234,56-'`, and `bino_month(text)`: 1 to 12 from
  a month name such as `'Mrz'` or `'Oct'`. What they cannot read is NULL. Look for NULL in the rows of the DataSet.
  `bino_num` does not change a number: a CSV column with only `1.200` and `1.150` is already 1.2 and 1.15
  without `locale: de` or `columns: { amount: VARCHAR }`.

`bino_cum`, `bino_rolling` and `bino_period` work only in the query of a DataSet. `query_data` refuses
them, so write the DataSet and read it with `get_rows`. Do not go back to a window function.

`src` is the name of a DataSource or of a CTE, in quotes. Bring the CTE to one row per identity and period
first, with the column `date` and a scenario slot:

```sql
WITH monthly AS (
  SELECT region AS category, regionIndex AS categoryIndex, date, sum(revenue) AS ac1
  FROM sales GROUP BY ALL
)
SELECT * EXCLUDE (cum) REPLACE (cum AS ac1)
FROM bino_cum('monthly', 'ac1', 'year', 'month')
```

- Every column except `date` and the slots is part of the identity. Leave out what you do not need, and give
  a result the name of a slot before the next function reads it.
- A region without a row in a month gets one, when any other row of `src` has that month. So filter to one
  region after the function and not in the CTE. Do not fill a missing month with 0.
- For the same value one year earlier add `derive: { pp1: { from: ac1, shift: 1 year, grain: month } }`.
- Never add up a year-to-date or rolling value over months: set `period: latest month` for a Table, and use
  `dateInterval: month` in a ChartTime.

Examples for these and for own order, pivots, closing balances, currency rates, ratios, shares and a
calendar without gaps: https://cli.bino.bi/recipes/common-calculations/

## Honest failure - unmet[] over fabrication

If the brief asks for a measure or comparison the source **cannot** provide (no plan column, no rows
for the prior period at the declared grain, wrong grain), **do not invent it**. Record it:

```json
{
  "question_or_measure": "plan vs actual by month",
  "reason": "source has no plan/budget column"
}
```

in the DATA PLAN's `unmet[]`, and stop rather than guess. An aspirational brief that the data can't
satisfy is a human decision (reduce scope / find more data), never a fabricated column. A missing
prior period goes to `unmet[]` only when the source has **no prior rows**; if it has them, `derive:`
is the answer.

## Grain and shift

- **Grain** is the period one row stands for: `day`, `week`, `month`, `quarter` or `year`. Pick it
  from the brief's `granularity`. Bring the rows to it with `date: { column: ..., grain: month }` in the
  mapping, or in the query; don't emit a finer grain than the report
  uses (it inflates rows and risks the row-count limit). A `derive:`/`assert:` declaration names its
  `grain` explicitly - it is never inferred from the data - and it must be the dataset's grain.
- **Shift** is how far back a previous-period slot looks: `"<n> <unit>"`, e.g. `1 month`, `1 year`,
  `2 week`. Rows are keyed on the date truncated to the grain, so month ends line up.

> Cite, don't copy: `bino-ibcs/references/data-model.md` (the engine's row shape) and
> https://cli.bino.bi/concepts/data-model/. For the scenario/variance semantics, see `bino-ibcs` and
> its `references/ibcs-standard.md`.
