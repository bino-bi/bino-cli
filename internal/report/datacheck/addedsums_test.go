package datacheck

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/spec"
)

func TestParseFilter(t *testing.T) {
	rows := []map[string]any{
		{"date": "2026-01-31", "region": "N", "n": 1.0},
		{"date": "2026-02-28", "region": "O'B", "n": 2.0},
		{"date": "2026-03-31", "region": nil, "n": nil},
		{"date": "2026-04-30", "n": "4"},
	}
	for _, tt := range []struct {
		filter, want string // the months of the rows that surely pass, or "?"
	}{
		{"", "1234"},
		{"date = '2026-01-31'", "1"},
		{"[date] == '2026-01-31' AND `n` === 1", "?"},
		{"[date] == '2026-01-31' and n === 1", "1"},
		{"(date >= '2026-02-01') AND ((date < '2026-04-01'))", "23"},
		{"'2026-02-28' <= date", "234"},
		{"date BETWEEN '2026-01-31' AND '2026-02-28' AND n > 1.5", "2"},
		{"region IN ('N', 'O''B')", "12"},
		{"region <> 'N'", "2"},
		{"region != ''", "12"},
		{"n >= -1", "12"},
		{"n = '1'", ""},
		{"date = '2026-01-31' OR n = 2", "?"},
		{"NOT date = '2026-01-31'", "?"},
		{"date NOT IN ('2026-01-31')", "?"},
		{"date LIKE '2026%'", "?"},
		{"region IS NULL", "?"},
		{"SUBSTRING(date, 1, 7) = '2026-01'", "?"},
		{"date = DATE '2026-01-31'", "?"},
		{"n = 1 + 1", "?"},
		{"n = 1 -1", "?"},
		{"n = m", "?"},
		{"date = '${DAY}' + x", "?"},
		{"date = ${DAY}", "?"},
		{"date >= '${DAY}'", "?"},
		{"date >= ''", "?"},
		{"date = 'a\\'b'", "?"},
		{"(date = '2026-01-31'", "?"},
		{"date = '2026-01-31')", "?"},
		{"date = '2026-01-31' AND", "?"},
		{"date = '2026-01-31' -- x", "?"},
		{"t.date = '2026-01-31'", "?"},
		{"date IN ()", "?"},
		{"date", "?"},
	} {
		got := "?"
		if conditions, ok := parseFilter(tt.filter); ok {
			got = ""
			for _, row := range rows {
				if !slices.ContainsFunc(conditions, func(c condition) bool { return !c.keeps(row) }) {
					got += row["date"].(string)[6:7]
				}
			}
		}
		if got != tt.want {
			t.Errorf("%s: rows %q, want %q", tt.filter, got, tt.want)
		}
	}
}

func TestSumSlots(t *testing.T) {
	slots := sumSlots(map[string]spec.DeriveDeclaration{
		"ac2": {From: "ac1", Cumulate: "year", Grain: "month"},
		"ac3": {From: "ac2", Cumulate: "month", Grain: "month"},
		"ac4": {From: "ac1", Cumulate: "quarter", Grain: "year"},
		"pl1": {From: "pl2", Cumulate: "none", Grain: "year"},
		"pl3": {From: "pl2", Rolling: "3 months", Grain: "quarter"},
		"pl4": {From: "pl2", Rolling: "14 days", Grain: "week"},
		"fc2": {From: "fc1", Rolling: "7 days", Grain: "week"},
		"pp1": {From: "pp2", Shift: "1 month", Grain: "month"},
		"pp2": {From: "ac3", Shift: "1 year", Grain: "month"},
		"pp3": {From: "ac1", Shift: "1 year", Grain: "month"},
	})
	if got, want := strings.Join(slices.Sorted(maps.Keys(slots)), " "), "ac2 ac3 pl1 pl4 pp1 pp2"; got != want {
		t.Errorf("slots = %s, want %s", got, want)
	}
}

// The engine counts 30 days for a month and 91 for a quarter.
func TestAutoInterval(t *testing.T) {
	for _, tt := range []struct {
		first, last, want string
	}{
		{"2026-01-01", "2026-01-20", "day"},
		{"2026-01-01", "2026-06-01", "week"},
		{"2024-01-01", "2026-04-01", "month"},
		{"2024-01-01", "2026-05-01", "quarter"},
		{"2010-01-01", "2026-01-01", "year"},
	} {
		if got := autoInterval([]map[string]any{{"date": tt.last}, {}, {"date": tt.first + "T00:00:00Z"}}, 28); got != tt.want {
			t.Errorf("%s to %s = %s, want %s", tt.first, tt.last, got, tt.want)
		}
	}
	if start := periodStart(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), "week"); start != "2026W53" {
		t.Errorf("week = %s", start)
	}
}
