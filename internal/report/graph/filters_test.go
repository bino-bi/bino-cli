package graph

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestComparisons(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		filter string
		want   []Comparison
	}{
		{"", nil},
		{"date = 'D'", []Comparison{{"date", "=", "D"}}},
		{`date == "D" AND a === 'x'`, []Comparison{{"date", "=", "D"}, {"a", "=", "x"}}},
		{"date <> 'D' or date != 'E' or date !== 'F'", []Comparison{{"date", "<>", "D"}, {"date", "<>", "E"}, {"date", "<>", "F"}}},
		{"date >= 'A' AND date<'B'", []Comparison{{"date", ">=", "A"}, {"date", "<", "B"}}},
		{"'A' <= date AND 'B' > [my date]", []Comparison{{"date", ">=", "A"}, {"my date", "<", "B"}}},
		{"(date > 'A') OR NOT (`date` <= 'B')", []Comparison{{"date", ">", "A"}, {"date", "<=", "B"}}},
		{"date IN ('A', 'B') AND date NOT IN('C')", []Comparison{{"date", "=", "A"}, {"date", "=", "B"}, {"date", "<>", "C"}}},
		{"date BETWEEN 'A' AND 'B' AND x = 'y'", []Comparison{{"date", ">=", "A"}, {"date", "<=", "B"}, {"x", "=", "y"}}},
		{"date NOT BETWEEN 'A' AND 'B'", []Comparison{{"date", "<", "A"}, {"date", ">", "B"}}},
		{"CASE WHEN date = 'A' THEN 1 ELSE 0 END = 1", []Comparison{{"date", "=", "A"}}},
		{"note = 'it''s' -- date = 'A'", []Comparison{{"note", "=", "it's"}}},
		{"date LIKE 'D%' OR date NOT LIKE 'E%'", []Comparison{{"date", "LIKE", "D%"}, {"date", "LIKE", "E%"}}},
		{"a = 'x' /* AND date = 'D' AND b = 'y'\n*/ AND c = 'z'", []Comparison{{"a", "=", "x"}, {"c", "=", "z"}}},
		// not the column and the text alone
		{"SUBSTRING(date, 1, 10) = 'D'", nil},
		{"UPPER(date) = 'D'", nil},
		{"'x' || date = 'D'", nil},
		{"date = 'D' || 'T00:00:00Z'", nil},
		{"date LIKE 'D%' || x", nil},
		{"date = ${DAY}", nil},
		{"amount > 10 AND category IS NULL", nil},
		{"date = other", nil},
	} {
		if got := Comparisons(tt.filter); !slices.Equal(got, tt.want) {
			t.Errorf("Comparisons(%q) = %v, want %v", tt.filter, got, tt.want)
		}
	}
}

func TestFilters(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		kind, spec string
		want       []Filter
	}{
		{"Table", `{"dataset":"sales","filter":"a = 'x'"}`, []Filter{{"sales", "a = 'x'", "filter"}}},
		{"ChartBullet", `{"dataset":["$src"],"filter":"a = 'x'"}`, []Filter{{"$src", "a = 'x'", "filter"}}},
		{"ChartTime", `{"dataset":"sales"}`, nil},
		{"Table", `{"filter":"a = 'x'"}`, nil},
		{"Text", `{"dataset":"sales","filter":"a = 'x'"}`, nil},
		{"Tree", `{"nodes":[{"id":"a","kind":"Label"},{"id":"b","kind":"Table","spec":{"dataset":"sales","filter":"f"}},{"id":"c","kind":"Table","ref":"t","spec":{"dataset":"sales","filter":"f"}}]}`,
			[]Filter{{"sales", "f", "nodes.1.spec.filter"}}},
		{"SmallMultiple", `{"dataset":"sales","filter":"f","base":{"kind":"Table","spec":{"filter":"g"}},"panels":{"items":[{"label":"a","filter":"h"},{"label":"b","dataset":"plan","filter":"i"}]}}`,
			[]Filter{{"sales", "f", "filter"}, {"sales", "g", "base.spec.filter"}, {"sales", "h", "panels.items.0.filter"}, {"plan", "f", "filter"}, {"plan", "g", "base.spec.filter"}, {"plan", "i", "panels.items.1.filter"}}},
		{"SmallMultiple", `{"dataset":"sales","filter":"f","panels":{"items":[{"label":"b","dataset":"plan"}]}}`, []Filter{{"plan", "f", "filter"}}},
		{"SmallMultiple", `{"dataset":"sales","filter":"f","panels":{"by":"category","items":[{"label":"b","dataset":"plan"}]}}`, []Filter{{"sales", "f", "filter"}, {"plan", "f", "filter"}}},
	} {
		if got := Filters(tt.kind, json.RawMessage(tt.spec)); !slices.Equal(got, tt.want) {
			t.Errorf("Filters(%s, %s) = %v, want %v", tt.kind, tt.spec, got, tt.want)
		}
	}
}
