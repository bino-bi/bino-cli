package duckdb

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"
)

func TestNormalizeValue(t *testing.T) {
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
		{"100.5", `100.5`},
		{"-0.05::DECIMAL(18,2)", `-0.05`},
		{"0::DECIMAL(18,2)", `0`},
		{"1200::DECIMAL(18,2)", `1200`},
		{"sum(1.25::DECIMAL(18,2))", `1.25`},
		{"12345678901234567890123456789012345.678::DECIMAL(38,3)", `12345678901234567890123456789012345.678`},
		{"NULL::DECIMAL(18,2)", `null`},
		{"[1.5, 2.25]", `[1.5,2.25]`},
		{"{'a': 1.5}", `{"a":1.5}`},
		{"MAP {1.5: 2.5}", `{"1.5":2.5}`},
		{"union_value(d := 1.5)", `{"value":1.5,"tag":"d"}`},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			var v any
			if err := db.QueryRowContext(t.Context(), "SELECT "+tt.expr).Scan(&v); err != nil {
				t.Fatalf("scan: %v", err)
			}
			got, err := json.Marshal(NormalizeValue(v))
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
func TestNormalizeValueKeepsFiniteNeighbours(t *testing.T) {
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
		if _, ok := NormalizeValue(v).(time.Time); !ok {
			t.Errorf("%s: got %v, want a time", expr, NormalizeValue(v))
		}
	}
}

// Finite MAP and UNION values must encode exactly as the driver's own
// values do.
func TestNormalizeValueKeepsFiniteMapAndUnion(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()

	for _, expr := range []string{
		"MAP {'b': '2024-01-15'::DATE, 'a': NULL}",
		"MAP {3: 1.5::DOUBLE, 1: 2.25::DOUBLE}",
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
		got, err := json.Marshal(NormalizeValue(v))
		if err != nil {
			t.Fatalf("%s: marshal: %v", expr, err)
		}
		if string(got) != string(want) {
			t.Errorf("%s: got %s, want %s", expr, got, want)
		}
	}
}

func TestNormalizeColumnValue(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()

	for expr, want := range map[string]string{
		"'2024-01-15'::DATE":               `"2024-01-15"`,
		"'12024-01-15'::DATE":              `"12024-01-15"`, // encoding/json refuses this year
		"'infinity'::DATE":                 `"infinity"`,
		"NULL::DATE":                       `null`,
		"'2024-01-15 00:00:00'::TIMESTAMP": `"2024-01-15T00:00:00Z"`,
		"['2024-01-15'::DATE]":             `["2024-01-15T00:00:00Z"]`,
		"1.5":                              `1.5`,
	} {
		rows, err := db.QueryContext(t.Context(), "SELECT "+expr)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		types, err := rows.ColumnTypes()
		if err != nil {
			t.Fatal(err)
		}
		var v any
		if !rows.Next() {
			t.Fatalf("%s: no row: %v", expr, rows.Err())
		}
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		_ = rows.Close()
		got, err := json.Marshal(NormalizeColumnValue(v, types[0].DatabaseTypeName()))
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if string(got) != want {
			t.Errorf("%s: got %s, want %s", expr, got, want)
		}
	}
}
