---
name: bino-ibcs
description:
  The IBCS rubric for bino reports - the semantics the schema can't carry. The SUCCESS
  rules (SAY · UNIFY · CONDENSE · CHECK · EXPRESS · SIMPLIFY · STRUCTURE), scenarios (ac/pp/fc/pl),
  variances (d_/dr_ … pos/neg/neu/op/opinv), analysis notations (_ ~ Ø ..), choosing between Table / ChartTime /
  ChartStructure / Tree, and data-aware narrative Text. Use when modeling a report's scenarios and
  variances, picking a visualization, writing commentary, or auditing IBCS compliance.
---

# IBCS semantics for bino

bino renders reports to the [IBCS](https://www.ibcs.com/) notation standard. IBCS is a _meaning_
layer the JSON Schema can't express: which column is an actual vs a plan, how a variance is named and
coloured, which component fits the question. This skill is that rubric. It teaches semantics, not
structure - for the exact fields of any kind, always `describe_kind` (see `bino-authoring`).

> Source of truth (cite, don't copy): the bundled `references/data-model.md` (the engine's row
> shape, stamped with the engine commit it was copied from) and https://cli.bino.bi/concepts/data-model/.
> For the full IBCS standard (the SUCCESS rules, the rationale, the concepts bino doesn't yet model),
> read `references/ibcs-standard.md`.

## SUCCESS at a glance

IBCS is the **SUCCESS** framework - seven rule families. bino renders IBCS _by construction_, so some
families are the engine's job and some are yours:

|       | Family        | What it means                                            | Who owns it in bino                |
| ----- | ------------- | -------------------------------------------------------- | ---------------------------------- |
| **S** | **SAY**       | a message as a full sentence, said first, in the title   | **you** (author)                   |
| **U** | **UNIFY**     | semantic notation - scenarios, variances, units, terms   | **you** (codes) + engine (drawing) |
| **C** | CONDENSE      | high density; everything on one page                     | you (layout) + engine              |
| **C** | CHECK         | visual integrity - no truncated axes, one scale per unit | engine + `ScalingGroup`            |
| **E** | **EXPRESS**   | the right component for the question                     | **you** (component choice)         |
| **S** | SIMPLIFY      | no clutter; colour only for meaning                      | engine + you (no decoration)       |
| **S** | **STRUCTURE** | MECE - non-overlapping and exhaustive                    | **you** (author)                   |

Your levers are **SAY, UNIFY, EXPRESS, STRUCTURE**. CHECK / CONDENSE / SIMPLIFY are mostly guaranteed
by bino's IBCS-native components - flag only authoring-level slips (decorative colour, a non-MECE
breakdown), not things bino can't do wrong (it has no pie chart, no truncatable axis).

## Scenarios - the four data families

Every measure column belongs to a **scenario**. There are four families, each with up to four slots
(`ac1`…`ac4`):

| Code | Scenario        | Meaning                 | IBCS encoding      |
| ---- | --------------- | ----------------------- | ------------------ |
| `ac` | Actual          | realized values         | solid dark fill    |
| `pp` | Previous Period | prior-period comparison | light-grey fill    |
| `fc` | Forecast        | projected values        | hatched fill       |
| `pl` | Plan            | target / budget         | outlined (no fill) |

Aliases: `bu` (budget) → `pl`, `py` (prior year) → `pp`.

What a `pp` slot compares against is declared on the DataSet (`derive:` or `assert:` with `shift`
and `grain`), and its caption follows the shift: a year shift is captioned `PY`, anything else `PP`.
`derive:` can also fill a slot with a year to date or a rolling sum of another one.

**Column display order** follows IBCS: `pp` < `pl` < `fc` < `ac`. When you model a dataset, name the
measure columns with these prefixes so bino applies the right notation automatically.

The numbered slots are **distinct scenarios of the same type** (IBCS WG1 "more scenarios per
type"): `ac1` and `ac2` are two different actuals (e.g. two collection dates), not a typo. Keep it to
**3-4 scenarios per visualization** for clarity, and let the title carry what each slot means.

## Variances - comparing two scenarios

A variance column compares two scenarios. The naming convention is:

```
{type}{base}_{delta}_{direction}
```

| Part        | Values                | Meaning                                         |
| ----------- | --------------------- | ----------------------------------------------- |
| `type`      | `d` / `dr`            | `d` = absolute delta; `dr` = relative (%) delta |
| `base`      | `ac1`…`pl4`           | the value subtracted **from** (minuend)         |
| `delta`     | `ac1`…`pl4`           | the value subtracted (subtrahend)               |
| `direction` | `pos` / `neg` / `neu` | which sign is _good_                            |

`direction` sets the colour: `pos` = favorable (teal/green), `neg` = unfavorable (red), `neu` =
neutral (grey). `op` follows the contribution to the result: in a Table with `type: opt` or
`optnototal`, rows with operation `+` and sum rows act like `pos`, rows with operation `-` act like
`neg` (a rising cost on a `-` row is red; thereof rows use their parent's operation). Everywhere else
(other tables, ChartTime, ChartStructure) the values already carry the sign, so `op` acts like
`pos`. `opinv` is the full inverse of `op`, for reports whose main measure is a cost. `op`/`opinv`
need template engine v1.0.0-next.34 or newer.

Examples:

- `dac1_pl1_pos` - `ac1 − pl1`, absolute, favorable when positive (actual beat plan).
- `drac1_pp1_neg` - `(ac1 − pp1) / pp1`, relative %, unfavorable when positive (e.g. cost growth).
- `dac1_fc1_neu` - `ac1 − fc1`, absolute, neutral colour.
- `dac1_pl1_op` - `ac1 − pl1` in an income statement (`type: opt`): green when a row helps the
  result, so revenue above plan is green and cost above plan is red.

**Direction encodes good/bad _impact_, not the raw sign.** A cost _decrease_ is favorable (`pos`,
teal) even though the number is negative - so you must know each measure's **polarity**: is "more"
better (revenue) or worse (cost)? This is a business decision: if the favorable sign is ambiguous,
ask - don't assume. (And these are _impact_ colours, **not** traffic lights - IBCS bans those.)

## Analysis notations (time & structure)

When the question is a _derived_ time view - year-to-date, year-to-go, a moving total, an average -
bino renders the IBCS analysis notation on the period label, with `titleDateLink` (`ytd`, `ytg`, `mat`, `avg`)
of a page or card. This is only the sign and calculates nothing. The numbers of a year to date or a moving total
come from `derive:` of the DataSet with `cumulate: year` or `rolling: 12 months` (from Bino v0.143.0 on, see
`bino-data-modeling`). Use both together:

| Analysis            | Notation               | Example                |
| ------------------- | ---------------------- | ---------------------- |
| YTD accumulation    | `_` **prefix**         | `_Jun 2021`            |
| Year-to-go (YTG)    | `_` **suffix**         | `Jun 2021_`            |
| Moving annual total | `~` **prefix**         | `~Jun 2021`            |
| Average             | `Ø`                    | `ØJun 2021`, `ØEurope` |
| Span / interval     | `..`                   | `Jan..Mar`             |
| First / last day    | leading / trailing `.` | `.2021` / `2021.`      |

Reach for these when the brief asks for an accumulated, projected, or smoothed view rather than the
raw period. Confirm the component's support with `outline_kind` before authoring.

## Choosing a component

Pick by the _question_, not by habit:

| Use                | When                                                                                                                                                          |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Table**          | Detailed comparison across a categorical dimension, drill-down (thereof / partof), and explicit variance columns. The IBCS default for "show me the numbers." |
| **ChartTime**      | A **time** dimension (a date field): trends across year / quarter / month / week / day. Bars by default; lines for many points.                               |
| **ChartStructure** | A categorical / structural breakdown **without** time (e.g. by region, product) - a bar chart over a set.                                                     |

Confirm the exact kind names and fields with `list_kinds` / `outline_kind` - this list is the
guidance, the schema is the contract.

## Narrative - data-aware Text

`Text` (the `bn-text` component) renders commentary with live data interpolation, so the prose stays
true to the numbers:

```
${data.<dataset>[<index>].<field>}      e.g.  Revenue reached ${data.kpi[0].ac1}
${t('<i18n-key>')}                       e.g.  ${t('report.title')}
```

- Nothing is evaluated: a placeholder is a lookup, not JavaScript. Any other `${...}` (arithmetic,
  method calls, conditions) is printed as written, so compute such values in the `query` of a DataSet.
- A safe subset of HTML is allowed (`b`, `i`, `strong`, `em`, `span`, `p`, `br`, `table`, `ul`, `h1`-`h6`,
  `a`, `img`, …) with `class`/`href`/`src`/… attributes; `style` is kept only when it is exactly
  `text-align: left`, `center` or `right`. An element that is not allowed is removed together with its
  content.
- **Ground every claim in the data.** Before writing a number into narrative, confirm it with
  `get_rows(<dataset>)`. Don't state a takeaway the data doesn't support.

## Pointing at a number - Annotation

IBCS pages point at the number that matters. An `Annotation` draws a numbered marker on a bar or cell,
a frame around a value, or an arrow along a trend. An `AnnotationList` child prints the numbered
comments next to it.

```yaml
kind: Annotation
metadata: { name: plan_software_2024 }
spec:
  target: { kind: ChartTime, name: net_sales, point: { date: "2024-01-01", scenario: pl1 } }
  title: 2024 Plan Software
  text: Software increases by 9.1 kEUR compared to 2023.
```

- Use it when the page has a message about one value: the variance that matters, the trend to act on.
  Marks are for the reader's eye, so use few of them. Blue is the highlight color, `negative` and
  `positive` follow the variance colors.
- `point` holds **raw dataset values**, so confirm them with `get_rows` before writing them. A
  `ChartTime` point has only `date` (the first day of the period) and `scenario`.
- Numbers come from the CLI, never write them yourself. Live artefacts never show annotations.

## Putting it together

When you model a report: map raw columns onto the scenario codes (`ac/pp/fc/pl`), derive the
variances the message needs (`d_`/`dr_` with the right direction), choose the component that answers
the question, and tie any narrative back to the report's primary message - with each number verified
against the dataset.

## IBCS self-audit (the author-owned checks)

Before calling a report IBCS-compliant, run the items you actually own (CHECK/CONDENSE/SIMPLIFY are
engine-enforced - see `references/ibcs-standard.md` §10 for the full list):

- **SAY** - the primary message is a _full sentence_ in the title/headline, said first; every number
  in the narrative is grounded with `get_rows`.
- **STRUCTURE** - the breakdown is **MECE** (categories don't overlap and together cover the whole).
- **UNIFY** - scenario codes correct (`ac/pp/fc/pl`); variance `direction` = impact not sign, polarity
  respected; analysis notations (`_`/`~`/`Ø`/`..`) used where the question calls for them.
- **EXPRESS** - the component fits the question (Table / ChartTime / ChartStructure / Tree).
- **SIMPLIFY** - colour is used only for semantics, never decoration.
