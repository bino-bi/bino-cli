package duckdb

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"
)

func TestNormalizeInfinity(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()

	tests := []struct {
		expr string
		want string // JSON of the normalized value
	}{
		{"'infinity'::DATE", `"infinity"`},
		{"'-infinity'::DATE", `"-infinity"`},
		{"'infinity'::TIMESTAMP", `"infinity"`},
		{"'-infinity'::TIMESTAMP", `"-infinity"`},
		{"'infinity'::TIMESTAMPTZ", `"infinity"`},
		{"'-infinity'::TIMESTAMPTZ", `"-infinity"`},
		{"'infinity'::TIMESTAMP_S", `"infinity"`},
		{"'-infinity'::TIMESTAMP_S", `"-infinity"`},
		{"'infinity'::TIMESTAMP_MS", `"infinity"`},
		{"'-infinity'::TIMESTAMP_MS", `"-infinity"`},
		{"'infinity'::TIMESTAMP_NS", `"infinity"`},
		{"'-infinity'::TIMESTAMP_NS", `"-infinity"`},
		{"'2024-01-15'::DATE", `"2024-01-15T00:00:00Z"`},
		{"'2024-01-15 08:30:00'::TIMESTAMP", `"2024-01-15T08:30:00Z"`},
		{"'2262-04-11 23:47:16.854775806'::TIMESTAMP_NS", `"2262-04-11T23:47:16.854775806Z"`},
		{"NULL::DATE", `null`},
		{"['infinity'::DATE, '2024-01-15'::DATE]", `["infinity","2024-01-15T00:00:00Z"]`},
		{"{'a': '-infinity'::TIMESTAMP}", `{"a":"-infinity"}`},
		{"MAP {'a': 'infinity'::DATE}", `{"a":"infinity"}`},
		{"MAP {'a': ['infinity'::TIMESTAMP, '-infinity'::TIMESTAMP]}", `{"a":["infinity","-infinity"]}`},
		{"MAP {'infinity'::DATE: 1, '2024-01-15'::DATE: 2}", `{"infinity":1,"2024-01-15T00:00:00Z":2}`},
		{"union_value(d := '-infinity'::TIMESTAMP)", `{"value":"-infinity","tag":"d"}`},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			var v any
			if err := db.QueryRowContext(t.Context(), "SELECT "+tt.expr).Scan(&v); err != nil {
				t.Fatalf("scan: %v", err)
			}
			got, err := json.Marshal(NormalizeInfinity(v))
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

// The largest and smallest finite values sit one tick next to the
// infinities and must stay times.
func TestNormalizeInfinityKeepsFiniteNeighbours(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()

	for _, expr := range []string{
		"'5881580-07-10'::DATE",
		"'5877642-06-25 (BC)'::DATE",
		"'294247-01-10 04:00:54.775806'::TIMESTAMP",
		"'290309-12-22 (BC) 00:00:00'::TIMESTAMP",
		"'10000-01-01'::DATE",
	} {
		var v any
		if err := db.QueryRowContext(t.Context(), "SELECT "+expr).Scan(&v); err != nil {
			t.Fatalf("%s: scan: %v", expr, err)
		}
		if _, ok := NormalizeInfinity(v).(time.Time); !ok {
			t.Errorf("%s: got %v, want a time", expr, NormalizeInfinity(v))
		}
	}
}

// Finite MAP and UNION values must encode exactly as the driver's own
// values do.
func TestNormalizeInfinityKeepsFiniteMapAndUnion(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()

	for _, expr := range []string{
		"MAP {'b': '2024-01-15'::DATE, 'a': NULL}",
		"MAP {3: 1.5::DECIMAL(4,2), 1: 2.25::DECIMAL(4,2)}",
		"MAP {'x': [1, 2]}",
		"union_value(d := '2024-01-15 08:30:00'::TIMESTAMP)",
	} {
		var v any
		if err := db.QueryRowContext(t.Context(), "SELECT "+expr).Scan(&v); err != nil {
			t.Fatalf("%s: scan: %v", expr, err)
		}
		want, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s: marshal raw: %v", expr, err)
		}
		got, err := json.Marshal(NormalizeInfinity(v))
		if err != nil {
			t.Fatalf("%s: marshal: %v", expr, err)
		}
		if string(got) != string(want) {
			t.Errorf("%s: got %s, want %s", expr, got, want)
		}
	}
}
