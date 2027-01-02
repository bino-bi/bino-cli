---
name: bino-concepts
description:
  bino's mental model in one read - the manifest envelope, the DataSource → DataSet →
  LayoutPage → artefact pipeline, the mapping of a DataSet, why metadata.name is the SQL table name, dependencies, the standard
  dataset columns, ref vs inline children, LayoutPage params, constraints, inline datasets, ${VAR}
  substitution, bino.toml, and what validate_draft / validate_project / build each catch. Read before
  authoring any bino manifest, and whenever a diagnostic or a brief mentions dependencies, a scenario
  column, ref, params, a constraint, an inline dataset, an unresolved variable, a registry package, or bino.toml.
---

# How bino thinks

bino is **Report-as-Code**: a report is a directory of YAML manifests, rendered by the `bino`
CLI to an IBCS-style PDF. This skill names the concepts; `bino-authoring` is the loop that uses them,
`bino-ibcs` says what the scenario and variance columns _mean_.

## The envelope

Every manifest is one YAML document with four top-level keys: `apiVersion: bino.bi/v1alpha1`, `kind`,
`metadata` and `spec`. `metadata` carries `name` (the identity), optional `description` and `labels`,
and - where relevant - `constraints` and `params`. `spec` is what `kind` decides. One file may hold
many documents separated by `---`; that is normal, not a smell.
Docs: https://cli.bino.bi/concepts/workdir-and-manifests/

## The pipeline

Four stages, each a kind, each referencing the previous one by name:

1. **DataSource** - raw input: `csv`, `excel`, `parquet`, `inline`, `postgres_query`, `mysql_query`,
   `gateway` (a SQL query sent to a named data gateway; its URL and token live in the environment
   or `bino.toml [data]`, never in the manifest).
2. **DataSet** - a typed table computed from sources, never from another DataSet. It starts in one of
   these ways, and the first is the normal one:
   - `spec.source` with `spec.mapping` (from Bino v0.144.0 on): which column of one DataSource goes into which
     column of Bino. Bino sums, groups and orders the rows. `spec.where` leaves rows out.
   - `spec.query`: DuckDB 2.0 SQL (lambdas are `lambda x: ...`, not `x -> ...`), for what a mapping cannot do:
     ratios, averages, distinct counts, arithmetic between columns, joins, months as columns, two sources.
   - `spec.source` alone: the rows of a DataSource that already has the columns of Bino.
   - `spec.prql`: works only in `bino build` at the moment, not in preview or serve, so do not write it.
3. **LayoutPage** - `spec.children` arranges the visual components: `Table`, `Text`, `ChartTime`,
   `ChartStructure`, `ChartScatter`, `ChartBubble`, `ChartBullet`, `Tree`, `Grid`, `SmallMultiple`,
   `LayoutCard`, `Image`. `LayoutCard` and `Grid` nest further children. `SmallMultiple` draws one
   chart or table per value of a dataset column (`panels.by`), all on one dataset and one scale; it
   needs a fixed `scale` and, for ChartTime, ChartStructure and Table, a fixed `unitScaling`.
4. **Artefact** - `ReportArtefact` (PDF from pages), `LiveReportArtefact` (interactive web app for
   `bino serve`; each route shows a `ReportArtefact` or some LayoutPages), `DocumentArtefact`
   (PDF from Markdown), `ScreenshotArtefact` (PNG/JPEG of single components).

Wire it leaves-first so every reference resolves when you write it.
Docs: https://cli.bino.bi/getting-started/key-ideas/

## metadata.name is the table name

`metadata.name` is how documents reference each other. For `DataSource` it is also the DuckDB table
(view) name the query engine registers, so it must be a SQL identifier: snake*case matching
`^[a-z*][a-z0-9_]\*$`. SQL always references these names - `FROM sales*csv`- never a file path or
a file name. A`DataSet`result is not a queryable table in a build. Do not start a name with`\_inline*`; bino reserves that prefix.
Docs: https://cli.bino.bi/concepts/data-model/

## dependencies

A `DataSet` lists in `spec.dependencies` every DataSource its SQL reads. Every DataSource is
registered as a view and queryable in every query, so a forgotten entry is not an error - but the
dataset cache then misses changes to that source and serves stale results. `bino lint` and
`validate_project` report it as `dataset-dependency-undeclared`. With `spec.source`, also with a mapping, the dependency is
implied. `dataset-dependency-unused` is informational: remove an entry only after confirming the
query does not read that source (e.g. through `bino_shift`). `graph_deps` shows the resolved graph.
Docs: https://cli.bino.bi/reference/dataset/

## The standard dataset columns

Components expect a DataSet with these column names (this section says what they are _called_;
`bino-ibcs` says what they mean and how to choose them):

- **Scenarios**, four families with four slots each: `ac1`..`ac4` (actual), `pp1`..`pp4` (previous
  period), `fc1`..`fc4` (forecast), `pl1`..`pl4` (plan). Numeric, nullable.
- **Grouping**: `rowGroup`, `category`, `subCategory`, `columnGroup` - each with a matching
  `rowGroupIndex`, `categoryIndex`, `subCategoryIndex`, `columnGroupIndex` that fixes the order. A mapping
  fills the index by itself, a query must return it.
- **`date`** - ISO-8601 string; `ChartTime` requires it.
- **`operation`** - `'+'` (default) or `'-'`; the sign a row contributes in aggregations.
- **Variance tokens** in component specs follow `d<B>_<A>_[pos|neg|neu|op|opinv]` for absolute and `dr<B>_<A>_…`
  for relative differences, e.g. `dac1_pl1_pos`, `drac1_pp1_neg`.

A variance is always base minus delta of the values in its own row, also in sum rows, and variances are
never added up (Tables from template engine v0.50.3 on). A row where one side has no value at all has no
variance, and empty is not 0: write 0 in the data when you mean "no sales".

Docs: https://cli.bino.bi/reference/dataset/#standard-dataset-schema

## Reporting period

`spec.period` of a DataSet (from Bino v0.142.0 on) keeps only the rows of the reporting period, for example
`latest month`, `ytd`, `2026-Q3` or `{ from: 2026-01, to: 2026-09 }`. It runs after `derive`, so set it
whenever the DataSet has `derive` (not for a chart that shows both periods on purpose), and do not write a condition on the date for it. `latest` and `ytd` count
from the last row with a value in `ac1`, not from today. `spec.periods` gives a Table with `interval: setname`
one block of columns per period. `bino-data-modeling` has the rules.
Docs: https://cli.bino.bi/reference/dataset/#reporting-period

## Earlier periods, year to date and rolling sums

`spec.derive` of a DataSet fills a scenario slot from another one, without SQL: `shift: 1 year` gives the value
one year ago, and from Bino v0.143.0 on `cumulate: year` the year to date and `rolling: 12 months` the last 12
months. A month and its year to date in one row is `derive` with one `period: latest month`.
Docs: https://cli.bino.bi/reference/dataset/#running-totals-and-rolling-sums

## SQL functions of Bino

A query can call these without an import: `bino_cum` (running total) and `bino_rolling` (rolling sum), for both
prefer `derive`, `bino_shift` (value of an earlier period, prefer
`derive`), `bino_period` (rows of one period, prefer `period`), `bino_num` (number from a German text),
`bino_month` (number of a month name), `op` and `iop` (sign). Do not write a running or rolling sum with a window function by hand: it counts rows, not
periods, and is wrong when a row is missing. `bino_cum`, `bino_rolling`, `bino_num` and `bino_month` are
from Bino v0.141.0 on, `bino_period` from v0.142.0 on. `bino-data-modeling` says how to call them.
Docs: https://cli.bino.bi/reference/dataset/#built-in-sql-functions

## Layout children: ref or inline, and params

A child of `LayoutPage` / `LayoutCard` / `Grid` is either **`kind` + `ref`** - a standalone document
referenced by its `metadata.name`; any `spec` given alongside overrides the referenced spec (objects
deep-merge, arrays replace) - or **`kind` + `spec`** - defined inline. `Text`, `Table`, the charts,
`Tree`, `Grid`, `SmallMultiple`, `LayoutCard` and `Image` can be referenced; a `LayoutPage` cannot. A missing `ref`
fails the build unless the child is `optional: true`.

A page declares `metadata.params` (`name`, `type`, `default`, …). An artefact then renders the same
page once per parameter set - `layoutPages: [{page: sales, params: {REGION: EU}}, …]` - and
`${REGION}` expands anywhere in the page's spec. Explicit value > declared default > env var.
Docs: https://cli.bino.bi/reference/layout-page/ and https://cli.bino.bi/guides/layoutpage-params/

## Annotations

An `Annotation` is a non-visual document that points at a component or one data point of it and draws a
marker, a frame or an arrow over the page. An `AnnotationList` is a layout child that prints the numbered
texts. The direction is annotation to component: the component does not name it. The CLI gives the
numbers per page. Live artefacts (`bino serve`) show neither. The slot of a list stays empty there, and
`bino lint` warns about it (`annotation-list-in-live`). `metadata.annotations` is an unrelated,
unused map. See `bino-authoring`.

## Constraints

`metadata.constraints` includes a document only when every condition holds, evaluated per artefact
against `mode` (`build` / `preview` / `serve`), `artefactKind`, `labels.<key>` or `spec.<field>`.
The common case is `constraints: [mode==preview]` on a DataSet that samples rows, so `bino preview`
stays fast while `bino build` uses the full data. Operators: `==`, `!=`, `in`, `not-in`; AND only.
`ReportArtefact` itself cannot carry constraints, and on a `LiveReportArtefact` they have no effect. In
`bino serve` a route with `artefact` is checked against that `ReportArtefact`, a route with `layoutPages`
against the `LiveReportArtefact`. Names only need to be unique _after_ filtering.
Docs: https://cli.bino.bi/concepts/constraints-and-scoped-names/

## Live Artefacts

All of this is from Bino v0.139.0 on. An older `bino` refuses the fields `spec.shell`, `group` and
`multiple`, and the project does not load.

`bino serve` puts a menu and filters around the report of a `LiveReportArtefact`. The menu has the
routes in the order of the manifest, and `group` on a route is a heading in it. Each entry of a route's
`queryParams` is a filter, and it applies at once, there is no Apply button. `spec.shell` sets the look,
all fields are optional:

- `layout`: `sidebar` (default), `topbar`, or `stage` for meetings (one large page and a dock).
- `view`: `fluent` (all pages below each other) or `paged` (one page at a time, default with `stage`).
  `viewSwitch: false` takes away the switch between them.
- `theme`: `accent`, `background`, `text` and `canvas`, each as `#rrggbb`. It does not change a report page.
- `header` and `footer`: Markdown. An image is an Asset, `![Logo](asset:logo)`.

In a DataSet with a mapping a request value is a value in `where`, `where: { Region: "${REGION}" }`. This is the
only form there, for one value and for more than one.

A `select` with `multiple: true` takes more than one value, and its `default` can be a list. A query or a
`filter` takes them in one SQL form only, `region IN ('${REGION}')`: the string has only the reference in
it. With any other form, like `region = '${REGION}'`, `bino serve` does not start and `bino lint` reports
`live-artefact-invalid`. PRQL does not take such a parameter.
Docs: https://cli.bino.bi/reference/live-report-artefact/

## Inline datasets

A component may carry its own DataSet instead of binding to one: `spec.dataset: {source, mapping}` or
`spec.dataset: {query, dependencies}`. Entries in that `dependencies` list may themselves be inline DataSource specs; the SQL
then addresses them positionally as `@inline(0)`, `@inline(1)`. Named dependencies are addressed by
name as usual. Prefer a standalone DataSet when more than one component needs the same rows.
Docs: https://cli.bino.bi/reference/dataset/

## Variables

Any string value may contain `${VAR}` or `${VAR:default}`, resolved from the environment. `bino
preview` warns about an unresolved variable and substitutes an empty string; `bino build` fails and
lists it. A manifest that only exists for preview still needs defaults or it breaks the build.
Docs: https://cli.bino.bi/concepts/workdir-and-manifests/

## bino.toml and the output directories

`bino.toml` marks the project root (bino searches upward for it) and holds `report-id` (a UUID from
`bino init`) and an optional `engine-version` pin. `dist/` is build output and `.bino/` is cache and
agent state; both are generated, never edited by hand.
Docs: https://cli.bino.bi/concepts/project-configuration/

## Packages

A **package** is a set of predef documents published to a registry under `@scope/name`. The project
declares it in `bino.toml` `[dependencies]` (an exact version or a tag such as `latest`), `bino.lock`
pins the resolved version and digests (commit it), and `bino registry install` - or the `registry_add`
tool - materializes the files under `.bino/registry/` (generated, gitignored). Installed documents join
the project load exactly like local ones: reference them by `metadata.name`, and a package document
that shares kind and name with a local document fails the build's duplicate-name check - rename the
local document. `registry_packages` lists what the project depends on; `registry_search` and `registry_info` look
in the registry. Package signatures are checked against the signer `bino.lock` pins and the `[trust]` policy; when
a registry tool fails because a signer changed or the policy rejects a package, stop and tell the human:
accepting a new signer (`bino registry trust accept <package>`) is their decision.
Docs: https://cli.bino.bi/guides/registry-and-dependencies/

## Three levels of checking

- `validate_draft(yaml)` - one document, in memory, against the schema and constraint syntax. It
  cannot see other documents, so a wrong `ref` or a missing dependency passes here.
- `validate_project(execute_queries?)` - the project on disk: references, dependencies, lint rules
  across documents; with `execute_queries` it runs the datasets and reports data-validation warnings.
- `build` - resolves everything, runs the DataSets and renders. Only here do layout and rendering problems
  surface, and only a human looking at the PDF catches the rest.
  Docs: https://cli.bino.bi/cli/mcp/

## When a concept is missing

If a term in a diagnostic, a brief, or an outline is not covered above, fetch
https://cli.bino.bi/llms-small.txt (the docs site also publishes `llms.txt` and `llms-full.txt`) and
read the matching section before guessing.
