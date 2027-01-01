package duckdb

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestQueryRows(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()

	tests := []struct {
		name, query, wantType string
		want                  any
		wantErr               string
	}{
		{"date with a time zone", `SELECT DATE '2026-01-31' AT TIME ZONE 'UTC' AS "a ""b""";`, "TIMESTAMPTZ", time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC), ""},
		{"timestamp with a time zone", `SELECT TIMESTAMP '2026-01-31 08:30:00' AT TIME ZONE 'UTC' AS a`, "TIMESTAMPTZ", time.Date(2026, 1, 31, 8, 30, 0, 0, time.UTC), ""},
		{"null", `SELECT NULL AS a`, "SQLNULL", nil, ""},
		{"no rows", `SELECT DATE '2026-01-31' AT TIME ZONE 'UTC' AS a LIMIT 0`, "TIMESTAMPTZ", nil, "no rows"},
		{"another type without a name", `SELECT TIME_NS '10:00:00' AS clock`, "", nil, `cast "clock"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := QueryRows(t.Context(), db, tt.query)
			if err != nil {
				if tt.wantErr == "" || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			defer rows.Close()
			types, err := rows.ColumnTypes()
			if err != nil {
				t.Fatal(err)
			}
			if got := types[0].DatabaseTypeName(); got != tt.wantType {
				t.Errorf("type = %s, want %s", got, tt.wantType)
			}
			if !rows.Next() {
				if tt.wantErr != "no rows" || rows.Err() != nil {
					t.Errorf("no rows, error = %v", rows.Err())
				}
				return
			}
			var got any
			if err := rows.Scan(&got); err != nil {
				t.Fatal(err)
			}
			if at, ok := got.(time.Time); ok {
				got = at.UTC()
			}
			if got != tt.want {
				t.Errorf("value = %v, want %v", got, tt.want)
			}
		})
	}
}
