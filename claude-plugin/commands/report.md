---
description: Co-author a bino report end-to-end - from your data and a goal to a built PDF, step by step.
argument-hint: '<data/source hint> "<what the report should show>"'
---

The user wants to co-author a bino report with you. Their data/goal: **$ARGUMENTS**

You are the assistant; the **human drives**. Follow `bino-concepts` (the mental model) and the
`bino-authoring` discipline (`outline_kind` before drafting, `get_columns` before any mapping,
`validate_draft` before every write) and apply `bino-ibcs` semantics (scenarios, variances,
component choice, narrative). Confirm direction at each major step instead of running ahead.

1. **Orient.** `describe_project()` to see what already exists. If there is no bundle yet, offer
   `/bino:new` first. Restate the goal in IBCS terms (audience, the primary message **as a full
   sentence** - IBCS SAY, which scenarios and period, the variance, the granularity) and confirm it
   with the human.
2. **Data.** For each input the report needs, probe and scaffold it (`introspect_source` →
   `scaffold_source`, or `/bino:add-source`). A `DataSet` is a `mapping` of the columns, without SQL. Load
   `bino-data-modeling` before the first one. Write a `query` only for averages, ratios, distinct counts,
   arithmetic between columns, joins, months as columns and two files together.
   For a credentialed source, write only the `*FromEnv` skeleton - never an inline secret - and have
   the human set the env vars.
3. **Model (IBCS).** Map the raw columns, or the values of one column, onto scenario codes (`ac/pp/fc/pl`) and
   choose the variances the message needs (`d_`/`dr_`, correct direction). Is it not clear which column or value
   is the plan or the previous year, show the human the names and values and ask. Ask also if a favorable sign is
   ambiguous. Say which column went into which slot, and every warning of `get_rows`. A comparison
   with an earlier period is `derive:` on the DataSet, and with it `period:` for the reporting period (from
   Bino v0.142.0 on), never a condition on the date. Only a chart that shows both periods on purpose has no
   `period:`. A year to date or a rolling sum is `derive:` too, with `cumulate: year` or `rolling: 12 months`
   (from Bino v0.143.0 on), and not a window function. **A month and its year to date are one DataSet, not
   two**: `ac2: { from: ac1, cumulate: year, grain: month }` and `pp2: { from: ac2, shift: 1 year, grain: month }`
   next to `pp1`, with one `period: latest month`. Draw `scenarios: [pp1, ac1, pp2, ac2]`. The engine names
   them `AC2` and `PY2`, so write an `Internationalization` document with the `code` of the report language
   and `content: { global.ac2: "_AC", global.pp2: "_PY" }`. `bino-data-modeling` has the rules.
4. **Embeddables.** Choose the component per question (Table / ChartTime / ChartStructure), draft
   with `outline_kind` / `scaffold_kind`, `validate_draft`, then write. Add data-aware `Text`
   narrative tied to the primary message, grounding every number with `get_rows`.
5. **Layout + artefact.** Wire leaves-first: embeddables → `LayoutPage` → `ReportArtefact`. Confirm
   references resolve with `graph_deps`.
6. **Validate + build.** `validate_project()` to green, then `build`. Finally, **ask the human to open
   the PDF and review it** - "validates + builds" is not "correct."
