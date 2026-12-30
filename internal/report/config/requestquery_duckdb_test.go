package config

import (
	"database/sql"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	_ "github.com/duckdb/duckdb-go/v2"
)

// FuzzFillQuery_List checks in DuckDB that IN ('${X}') returns exactly the rows
// whose value is chosen. cells are the values of the rows, with a "|" between
// them. chosen has a bit for each row, other is one more chosen value.
func FuzzFillQuery_List(f *testing.F) {
	f.Add("Germany|France|Italy", uint16(0b011), "Spain")
	f.Add("Germany|France|Italy", uint16(0), "")
	f.Add("Germany|France", uint16(0), "German")
	f.Add("O'Brien|O|Brien|'|''", uint16(0b1), "'")
	f.Add(`a\|a|\'|\`, uint16(0b101), `\`)
	f.Add("a, b|a|b|a','b", uint16(0b1), "a")
	f.Add("') OR true --|x|/*|*/", uint16(0b1101), "$$")
	f.Add("%|_|x|X|x ", uint16(0b11), "X")
	f.Add("1|01|1.0||NULL|null", uint16(0b1), "NULL")
	f.Add("ä|a\u0308|\u200b|\n|\r\n", uint16(0b10), "ä")

	db, err := sql.Open("duckdb", "")
	if err != nil {
		f.Fatal(err)
	}
	f.Cleanup(func() { _ = db.Close() })
	const template = "SELECT cell FROM (SELECT unnest($1::VARCHAR[]) AS cell) WHERE cell IN ('${X}')"
	text := markReferences(template, map[string]struct{}{"X": {}}, nil)

	f.Fuzz(func(t *testing.T, cells string, chosen uint16, other string) {
		if !utf8.ValidString(cells) || !utf8.ValidString(other) || !ValidRequestText(cells+other) {
			t.Skip()
		}
		rows := strings.Split(cells, "|")
		list := []string{other}
		for i, row := range rows {
			if i < 16 && chosen&(1<<i) != 0 {
				list = append(list, row)
			}
		}
		var want []string
		for _, row := range rows {
			if slices.Contains(list, row) {
				want = append(want, row)
			}
		}

		value := QueryValue{Text: strings.Join(list, ", "), List: list}
		query, refused := fillQuery(text, langDuckDB, func(reference) resolvedValue {
			return resolvedValue{QueryValue: value, sent: true, found: true}
		})
		if len(refused) > 0 {
			t.Fatalf("%q is refused", list)
		}
		result, err := db.QueryContext(t.Context(), query, rows)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		defer func() { _ = result.Close() }()
		var got []string
		for result.Next() {
			var cell string
			if err := result.Scan(&cell); err != nil {
				t.Fatal(err)
			}
			got = append(got, cell)
		}
		if err := result.Err(); err != nil {
			t.Fatal(err)
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s\n got %q\nwant %q", query, got, want)
		}
	})
}
