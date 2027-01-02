---
name: bino-authoring
description:
  The disciplined loop for authoring bino report manifests (YAML) through the bino
  MCP server - outline the kind, scaffold the document, learn a dataset's columns, draft,
  validate_draft, write, then validate_project and build. Use whenever creating, editing, or wiring
  bino manifests (DataSource, DataSet, Table, Text, Tree, ChartTime, ChartStructure, LayoutPage,
  ReportArtefact, …) or fixing validation diagnostics. Assumes bino-concepts; pairs with bino-ibcs for
  the report semantics.
---

# Authoring bino manifests

bino is **Report-as-Code**: a report is a set of YAML manifests (each typed by a `kind`).
bino's JSON Schema and validators tell you precisely whether what you wrote is correct - they are
your guardrails. Lean on them; never guess structure.

Read `bino-concepts` first - it is the mental model this loop assumes (names are tables,
dependencies, the standard columns, ref vs inline children, constraints, variables).

## The one rule: introspect live, never invent

**Always read structure from the running server. Never recall or hard-code a manifest's fields.**
The schema is the source of truth and it evolves.

- `list_kinds` → every available kind and its capability category (`data` / `layout` / `embeddable`
  / `artefact` / `config`). Plugins can add kinds, so always check.
- `outline_kind(kind)` → the **first read for any kind**: one entry per spec field with its path,
  type, required flag, enum, default and description. `oneOf` lists the choices: write the fields of
  one of its sets, not of all. But fields that only some values of `type` need are also flagged:
  a `csv`, `excel` or `parquet` DataSource needs only `path`, `inline` needs `inline` or `content`, a
  database `connection` and `query`, `gateway` needs `gateway` and `query`. For a layout kind it lists the
  allowed child kinds as `childKinds` instead of expanding them.
- `scaffold_kind(kind)` → **starts every new document**: the minimal YAML with `apiVersion`, `kind`,
  `metadata.name` and every required spec field pre-filled, plus the first set of a `oneOf`.
  A DataSource gets the fields of every `type`: delete the ones that its `type` does not need.
  A DataSet starts with `source` and `mapping`: keep this form, and take `query` only for the cases of step 2.
  Fill the placeholders; do not ship it as is.
- `describe_kind(kind)` (or the `bino://schema/{kind}` resource) → the full spec JSON Schema with
  `$defs`. Large. Use it **only** when the outline leaves a shape ambiguous.
- `describe_project()` / `bino://documents` → every document already in the project.

If you find yourself writing a field you did not see in the outline, stop and re-read it.

If outline_kind is not offered by this server, the bino binary predates it - use describe_kind and
read only its `properties` and `required` keys; ignore allOf/if/then wrappers.

## The authoring loop

**Check the registry before authoring from scratch.** A published predef may already ship the
component: `registry_search("kpi card", kinds: ["Table"])` finds candidates, `registry_info("@acme/kpi-card")`
shows what one contains, and `registry_add(["@acme/kpi-card"])` installs it as a dependency. Call
`registry_packages()` to see what the project already depends on and reference those documents by
`metadata.name` instead of re-authoring them. Author the component yourself only when nothing fits.
If the server does not offer the registry tools, the bino binary predates them - skip this check.

For every manifest you create:

1. **Read the shape** - `outline_kind("Table")` (or whichever kind), then `scaffold_kind("Table")`
   and fill its placeholders. For a layout kind (`LayoutPage`, `LayoutCard`, `Grid`, `SmallMultiple`): read
   `childKinds`, then `outline_kind(child)` for each child kind you place.
2. **Learn the data** - before writing a mapping or a `${data…}` binding, call `get_columns("sales")`
   to get the real column names (prefix `$` to force a DataSource: `get_columns("$raw")`), and `profile_data`
   for their values. Use `get_rows("sales", 20)` to ground values you'll reference in narrative.
   **A DataSet is a mapping first** (`source` and `mapping`, from Bino v0.144.0 on). SQL is only for averages,
   ratios, distinct counts, arithmetic between columns, joins, months as columns and two sources together.
   Load `bino-data-modeling` before you write or change a DataSet. Is it unclear which column or value is the
   plan or the previous year, show the human the columns and the values and ask.
3. **Draft** the YAML document(s) against the outline you just read.
4. **Validate in memory** - `validate_draft(yaml)` before touching disk. Fix every diagnostic and
   re-validate until clean. This is the pre-write guardrail; use it on every draft.
5. **Write** - `create_manifest(kind, name, spec, …)` to create a new manifest (it builds the
   `apiVersion`/`kind`/`metadata`/`spec` envelope, validates, and places the file by convention), or
   `write_manifest(file, yaml, append?)` for a full document / a multi-doc file.
6. **Validate the project** - `validate_project()` to catch cross-document and reference problems
   that an in-memory draft can't see. Resolve diagnostics (see _Fixing_ below).
7. **Look at it** - `preview_server_start(name)` starts the live preview (or reuses the one this
   server started) and returns `embedding_url`: only that component, page or artefact, without the
   preview UI, reloading on every change. The URL is loopback on the machine that runs bino. If you
   can drive a browser on that machine (in a local Claude desktop session: the built-in browser),
   open `embedding_url` there and take a screenshot to check the render: empty tables, cut-off text,
   the wrong comparison. Otherwise give the URL to the human when they work on that machine. Skip
   this step when the server does not offer `preview_server_start`.
8. **Build** - `build(artefacts?)` only when the project validates. It renders PDFs via headless
   Chrome: slow, and it writes files. A clean `validate_project` does not guarantee a good-looking
   PDF - a human still needs to look at it.
9. **Let the human review it** - `review_report(artefact?)` shows the pages in the chat. The human
   clicks a point and writes what should change, and you get the component, the point, and the file and
   line. Call `list_feedback()` before you say a report is done. After a fix call `review_report` again,
   and call `resolve_feedback(id, note)` only when the new picture shows the change. Feedback is work for
   you: never copy it into a manifest. Skip this step when the server does not offer `review_report`.

The MCP server's own instructions summarize this loop; this skill is the disciplined version of it.

## Wiring references - leaves first

A report is a small dependency graph. Build it **from the leaves up** so every reference resolves at
the moment you write it:

1. **Data** first - `DataSource` (raw input), then `DataSet` (a mapping of its columns, SQL only when a mapping cannot do it).
2. **Embeddables** next - `Table`, `Text`, `Tree`, `ChartTime`, `ChartStructure` - each binding to a
   dataset by name.
3. **Layout** - `LayoutPage` / `LayoutCard` / `Grid` arranging the embeddables. For the same chart
   once per region, product or location (IBCS small multiples), use `SmallMultiple` instead of a
   hand-written `Grid`: `panels.by` names the column, and a fixed `scale` plus `unitScaling` keep the
   panels comparable.
4. **Artefact** last - `ReportArtefact` referencing the pages.

References are by `metadata.name` (and `$ref` where the schema uses it). After wiring, use
`graph_deps(kind, name, direction?)` to confirm dependencies (`out`) and dependents (`in`) resolve.

## Fixing diagnostics

- Prefer **`edit_manifest(file, position?, patch)`** for surgical fixes: it applies dotted-path edits
  (e.g. `{"spec.title": "Q3", "spec.columns[0]": "region"}`) **in place, preserving comments and key
  order**, and validates before writing. Reach for it before rewriting a whole document.
- After any edit, re-run `validate_project()` and confirm the specific diagnostic is gone - don't
  assume a fix worked.
- Read the diagnostic's file/position; bino's messages point at the offending document and key.

## Annotations

To point at a number, call `annotate(action: "create", target, mark, title, text)`. It writes a separate
`Annotation` document into the file of the target, refuses a point that does not work and says whether the
mark is drawn. `action: "update"` or `"delete"` changes one by `name`. The chart or table stays as it is, and
this works on a package's component too. `outline_kind("Annotation")` shows the fields.

1. `target.kind` and `target.name` are the component: the document a child refs, or `metadata.name` of
   an inline child. A child of a `Grid` or `Tree` cannot be a target.
2. `target.point` holds raw values, not formatted labels. Take it from `list_points(component)`: it
   renders the report and returns the points the component shows, ready to paste. Leave out a field and it is a
   wildcard, but the point must match exactly one element. A `ChartTime` point has only `date` (the first
   day of the period) and `scenario`, `part: total` is a stack total. A table point without `scenario`
   is the whole row.
3. Add an `AnnotationList` child to the page when an annotation has a `title` or `text`. It takes a
   slot, so count it in `pageLayout`.
4. `validate_project(execute_queries: true)` checks the point against the data (`annotation-point-missing`),
   and `build` reports the same in its `warnings`, so check again after the data changed. Numbers are given by the CLI. They only exist for a
   point that was found, so never write a number into the text.

The engine must be v1.0.0-next.30 or newer. Live artefacts never show annotations. `annotate` says that
the mark is drawn, not that it looks good: look at the page (`review_report` or `build` with `screenshots`).

## Don't

- Don't copy a kind's schema into your draft from memory - `outline_kind` every time.
- Don't write a mapping, SQL or a data binding before `get_columns` confirms the column names.
- Don't write a `query` for what a `mapping` can do, and don't guess which column is the plan.
- Don't set `spec.fillHeight` on a `Table` unless the user asks for it. If a table already has it, leave it.
- Don't `build` before `validate_project` is clean.
- Don't treat "validates + builds" as "correct" - that's what the human review is for. Your own look
  in the browser finds obvious faults early; it does not replace the human's check of the PDF.
