package duckdb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// QueryRows runs a query whose rows are read. The driver cannot read a
// TIMESTAMPTZ_NS, which DuckDB gives for a DATE with AT TIME ZONE, and has no
// name for it. Such a column is cast to TIMESTAMPTZ.
func QueryRows(ctx context.Context, db interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}, query string) (*sql.Rows, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	types, err := rows.ColumnTypes()
	if err != nil {
		return rows, nil //nolint:nilerr // the caller gets the same error
	}
	var casts []string
	for _, t := range types {
		if t.DatabaseTypeName() == "" {
			name := `"` + strings.ReplaceAll(t.Name(), `"`, `""`) + `"`
			casts = append(casts, fmt.Sprintf("%[1]s::TIMESTAMPTZ AS %[1]s", name))
		}
	}
	if len(casts) == 0 {
		return rows, nil
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// query() takes the text as it is, also with a comment after the last semicolon.
	rows, err = db.QueryContext(ctx, fmt.Sprintf("SELECT * REPLACE (%s) FROM query('%s')", strings.Join(casts, ", "), strings.ReplaceAll(query, "'", "''"))) //nolint:gosec // G201: the names and the query are quoted
	if err != nil {
		return nil, fmt.Errorf("cast %s: %w", strings.Join(casts, ", "), err)
	}
	return rows, nil
}
