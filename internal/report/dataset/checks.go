package dataset

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// runDeclarationChecks verifies the derive/assert declarations of a compiled
// dataset against every row of its base view, after Setup ran and before the
// final query. Every failure is an error: a declared expectation is not a
// sampled type check, so these fail the build regardless of --data-validation.
//
//   - a derived slot must not already be in the query result
//   - an asserted slot, every from slot that is not derived itself and "date"
//     must be in the result
//   - no two rows may share an identity within one period (per declared grain)
//   - a supplied (asserted) slot must equal the shifted value wherever one exists
func runDeclarationChecks(ctx context.Context, db *sql.DB, c Compiled) error {
	columns, err := viewColumns(ctx, db, c.View)
	if err != nil {
		return err
	}
	if !columns["date"] {
		return fmt.Errorf(`column "date" is missing from the query result`)
	}
	for _, slot := range sortedSlots(c.Derive) {
		d := c.Derive[slot]
		if columns[slot] && d.Shift != "" {
			return fmt.Errorf("slot %s is already in the query result; use assert: for a supplied slot", slot)
		}
		if name := sameName(columns, slot); name != "" && d.Shift == "" {
			return fmt.Errorf("slot %s is already in the query result; take it out of the query, or fill another slot", name)
		}
		if _, derived := c.Derive[d.From]; !derived && !columns[d.From] {
			return fmt.Errorf("slot %s (from of %s) is missing from the query result", d.From, slot)
		}
		// The macro adds a column with this name, and with two of them the layer
		// would read the wrong one.
		for _, form := range [][3]string{{"shift", d.Shift, shiftColumn}, {"cumulate", d.Cumulate, cumColumn}, {"rolling", d.Rolling, rollingColumn}} {
			if name := sameName(columns, form[2]); name != "" && form[1] != "" {
				return fmt.Errorf("column %s is in the query result; %s needs the name %s, so give the column another one", name, form[0], form[2])
			}
		}
	}
	for _, slot := range sortedSlots(c.Assert) {
		if !columns[slot] {
			return fmt.Errorf("slot %s is asserted but missing from the query result", slot)
		}
		if from := c.Assert[slot].From; !columns[from] {
			return fmt.Errorf("slot %s (from of %s) is missing from the query result", from, slot)
		}
	}

	for _, grain := range declaredGrains(c.Derive, c.Assert) {
		if err := checkDuplicates(ctx, db, c, grain); err != nil {
			return err
		}
	}

	for _, slot := range sortedSlots(c.Assert) {
		if err := checkAssert(ctx, db, c, slot); err != nil {
			return err
		}
	}
	return nil
}

// sameName returns the column that has this name for DuckDB, which does not look
// at upper and lower case, or nothing.
func sameName(columns map[string]bool, name string) string {
	for column := range columns {
		if strings.EqualFold(column, name) {
			return column
		}
	}
	return ""
}

func viewColumns(ctx context.Context, db *sql.DB, view string) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("SELECT * FROM %q LIMIT 0", view))
	if err != nil {
		return nil, fmt.Errorf("describe %s: %w", view, err)
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	columns := make(map[string]bool, len(names))
	for _, n := range names {
		columns[n] = true
	}
	return columns, nil
}

func declaredGrains(derive map[string]DeriveDeclaration, assert map[string]ShiftDeclaration) []string {
	seen := map[string]bool{}
	for _, d := range derive {
		seen[d.Grain] = true
	}
	for _, d := range assert {
		seen[d.Grain] = true
	}
	return sortedSlots(seen)
}

// checkDuplicates reports the first pair of rows sharing an identity within a period.
func checkDuplicates(ctx context.Context, db *sql.DB, c Compiled, grain string) error {
	query := fmt.Sprintf(`WITH _bino_b AS (SELECT *, 1 AS %s FROM %q),
_bino_k AS (SELECT *, row(*COLUMNS(lambda c: NOT regexp_matches(c, '%s'))) AS _bino_key, date_trunc('%s', %s) AS _bino_period FROM _bino_b)
SELECT * EXCLUDE (_bino_key) FROM _bino_k QUALIFY count(*) OVER (PARTITION BY _bino_key, _bino_period) > 1 ORDER BY ALL LIMIT 1`,
		duckdb.IdentityHelperColumn, c.View, duckdb.IdentityColumnPattern, grain, c.day())
	row, err := firstRow(ctx, db, query)
	if err != nil {
		return fmt.Errorf("duplicate check (grain %s): %w", grain, err)
	}
	if row == nil {
		return nil
	}
	text := fmt.Sprintf("duplicate rows for identity %s in period %s (grain %s)",
		renderIdentity(row), renderPeriod(row["_bino_period"]), grain)
	if c.mapping != nil {
		// A mapping has one row for each date, so the days of a month are several.
		i := slices.IndexFunc(c.mapping.mapping.Columns, func(column reportspec.ColumnMapping) bool { return column.Name == "date" })
		if i >= 0 {
			return mappingFault("mapping.date", "%s. Add grain: %s, for example date: { column: %s, grain: %[2]s }, so that they become one row", text, grain, c.mapping.mapping.Columns[i].Column)
		}
	}
	return errors.New(text)
}

// checkAssert compares a supplied slot to the shifted value on every row
// where a shifted value exists. Tolerance is 1e-9 relative to the larger
// magnitude (at least 1); a NULL on exactly one side is a mismatch.
func checkAssert(ctx context.Context, db *sql.DB, c Compiled, slot string) error {
	d := c.Assert[slot]
	macro, _ := c.shiftMacro(slot)
	// fill := false: assert compares the rows the query supplied; a row added
	// for an identity that exists only in the prior period has nothing to compare.
	source := fmt.Sprintf("%s('%s', '%s', '%s', '%s', fill := false)", macro, c.View, d.From, d.Shift, d.Grain)
	mismatch := fmt.Sprintf(`shifted IS NOT NULL AND (%q::DOUBLE IS NULL OR abs(%q::DOUBLE - shifted::DOUBLE) > 1e-9 * greatest(abs(%q::DOUBLE), abs(shifted::DOUBLE), 1))`,
		slot, slot, slot)

	var count int
	if err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT count(*) FROM %s WHERE %s", source, mismatch)).Scan(&count); err != nil {
		return fmt.Errorf("assert %s: %w", slot, err)
	}
	if count == 0 {
		return nil
	}
	row, err := firstRow(ctx, db, fmt.Sprintf(`SELECT *, date_trunc('%s', %s) AS _bino_period FROM %s WHERE %s ORDER BY ALL LIMIT 1`, d.Grain, c.day(), source, mismatch))
	if err != nil {
		return fmt.Errorf("assert %s: %w", slot, err)
	}
	return fmt.Errorf("assert %s: %d row(s) differ from %s shifted by %s (grain %s); first at identity %s, period %s",
		slot, count, d.From, d.Shift, d.Grain, renderIdentity(row), renderPeriod(row["_bino_period"]))
}

func firstRow(ctx context.Context, db *sql.DB, query string) (map[string]any, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		return nil, rows.Err()
	}
	values := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range values {
		ptrs[i] = &values[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	row := make(map[string]any, len(cols))
	for i, c := range cols {
		row[c] = values[i]
	}
	return row, nil
}

// renderIdentity prints the identity columns of a row as {a=1, b=2}: every
// column except date, the scenario slots and the helper columns.
func renderIdentity(row map[string]any) string {
	keys := make([]string, 0, len(row))
	for k := range row {
		switch {
		case k == "date", k == "shifted", slotNames[k],
			k == duckdb.IdentityHelperColumn, k == "_bino_period":
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, row[k]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func renderPeriod(v any) string {
	if t, ok := v.(time.Time); ok {
		return t.Format("2006-01-02")
	}
	return fmt.Sprintf("%v", v)
}

// CheckDeclarations runs the checks of the build for a preview of the rows, so
// that it does not show values where the build stops. It returns the warnings
// about the source of a mapping. Call it after RunSetup.
func CheckDeclarations(ctx context.Context, session *duckdb.Session, c Compiled) (warnings []string, err error) {
	warnings, err = CheckMapping(ctx, session, c)
	if err != nil {
		return nil, err
	}
	if c.Declares() {
		if err := runDeclarationChecks(ctx, session.DB(), c); err != nil {
			return nil, fmt.Errorf("check: %w", err)
		}
	}
	return warnings, nil
}

// allNullDerivedSlots warns for every derived slot that is NULL on all rows of
// a non-empty result: there was nothing to read. It works on the serialized
// rows, so it applies to cached results as well.
func allNullDerivedSlots(name string, data json.RawMessage, derive map[string]DeriveDeclaration) []Warning {
	if len(derive) == 0 {
		return nil
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		return nil
	}
	allNull := func(slot string) bool {
		for _, row := range rows {
			if v, ok := row[slot]; ok && string(v) != "null" {
				return false
			}
		}
		return true
	}
	var warnings []Warning
	for _, slot := range sortedSlots(derive) {
		if !allNull(slot) {
			continue
		}
		d := derive[slot]
		const noWindow = "the query does not go back far enough to fill the window of "
		reason := "the query window has no prior period"
		switch window := rollingBefore(d.From, derive); {
		case d.Shift != "" && window != "":
			reason = noWindow + window + " in the earlier period"
		case d.Shift != "":
		case d.Rolling != "" && !allNull(d.From):
			reason = noWindow + d.Rolling
		default:
			reason = fmt.Sprintf("there is no %s value to add up, or these rows come after the last one", d.From)
		}
		warnings = append(warnings, Warning{
			DataSet: name,
			Message: fmt.Sprintf("%s derived from %s is null on every row - %s", slot, d.From, reason),
		})
	}
	return warnings
}

// rollingBefore returns the window of the last rolling sum in the chain that
// ends with slot, or "".
func rollingBefore(slot string, derive map[string]DeriveDeclaration) string {
	for d, ok := derive[slot]; ok; d, ok = derive[d.From] {
		if d.Rolling != "" {
			return d.Rolling
		}
	}
	return ""
}
