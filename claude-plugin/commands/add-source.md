---
description: Probe a CSV / Excel / database source and scaffold a typed DataSource (and optional DataSet).
argument-hint: '<path or connection> ["what you want from it"]'
---

Add a data source to the current bino report. Source: **$ARGUMENTS**

1. **Probe first.** Build the bare `DataSource` spec for the source and call
   `introspect_source(spec, sheet?, limit?)` to learn its real columns, sample rows, Excel sheet
   names, for a file the `values` of the columns with few different ones, and (for CSV) the detected options.
   Show the human what came back.
   - **Excel**: a title above the table needs `skipRows: n` or a `range` (`A4:D7`, or `A4:D` with an
     open end) that starts at the header row. Never both. Blank rows are left out, but a note or a
     total below the table is read as a row: end the `range` above it.
   - **CSV**: `columns` maps names to types and does not rename. A file without a header row needs
     `header: false` and `columnNames` in the order of the file, next to `columns` or alone. Names and
     types together always need `header`, also when it is `true`. A German file (`;`, `1.234,56`,
     `31.12.2025`) needs only `locale: de`.
   - **Credentialed sources** (any database / S3 / WebDAV / `connection` block): this is a hard human
     gate. Write only the `*FromEnv` skeleton - **never an inline secret** - and ask the human to set
     the env vars. Don't introspect a live connection on their behalf without confirmation.
2. **Ask what goes where.** A `DataSet` is a `mapping`: which column is the category, the date, the actual. Is it
   not clear which column or value is the plan or the previous year, ask with the real names: "`Version` has the
   values `Ist`, `Budget` and `Hochrechnung`. Which one is the plan, and what happens with the others?" Do not guess
   from a name.
3. **Scaffold.** Call `scaffold_source(dataSource, dataSet?)` with the `mapping` to write the typed `DataSource`
   and, when it's useful, the `DataSet`. It runs the mapping on the data before it writes, and returns
   `warnings` and a `todo`. Write a `query` only for averages, ratios, distinct counts, arithmetic between columns,
   joins, months as columns or two files together.
4. **Confirm.** `get_rows` on the new dataset: show the human some rows and every warning, such as rows that
   are in no slot. Then `validate_project()` to confirm the project is still clean.
5. Suggest modeling the data into IBCS scenarios next (`/bino:report`, applying `bino-concepts` and
   `bino-ibcs`).
