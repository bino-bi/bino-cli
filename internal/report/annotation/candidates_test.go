package annotation

import (
	"slices"
	"testing"

	"bino.bi/bino/internal/schema"
)

func TestCandidates(t *testing.T) {
	rows := Rows{
		{"category": "A", "ac1": 1.0, "pp1": 2.0},
		{"category": "B", "ac1": 3.0, "pp1": nil},
		{"category": "B", "ac1": 3.0, "pp1": nil},
	}
	want := &schema.AnnotationPoint{Category: "B", Scenario: "pp1"}
	got := Candidates(schema.KindTable, []string{"ac1", "pp1"}, rows, want, 10)
	// the nearest first, no empty cell, nothing twice
	if len(got) != 3 || slices.Contains(got, *want) || got[2] != (schema.AnnotationPoint{Category: "A", Scenario: "ac1"}) {
		t.Errorf("got %+v", got)
	}
	if got := Candidates(schema.KindTable, nil, rows, nil, 2); len(got) != 2 {
		t.Errorf("limit: %+v", got)
	}
	days := Candidates(schema.KindChartTime, []string{"ac1"}, Rows{{"date": "2026-02-01T00:00:00Z", "ac1": 1.0}}, nil, 5)
	if len(days) != 1 || days[0].Date != "2026-02-01" {
		t.Errorf("days %+v", days)
	}
	deep := Rows{{"rowGroup": "G", "category": "A", "subCategory": "x", "ac1": 1.0}, {"rowGroup": "G", "category": "A", "subCategory": "y", "ac1": 1.0}}
	if got := Candidates(schema.KindTable, []string{"ac1"}, deep, &schema.AnnotationPoint{Category: "Z", Scenario: "ac1"}, 5); len(got) != 1 || got[0] != (schema.AnnotationPoint{Category: "A", Scenario: "ac1"}) {
		t.Errorf("deeper rows: %+v", got)
	}
	// the caller took a dimension that the data does not have
	wrong := &schema.AnnotationPoint{RowGroup: "A", Scenario: "ac1"}
	if got := Candidates(schema.KindTable, []string{"ac1"}, rows, wrong, 5); len(got) != 2 || got[0].Category != "A" {
		t.Errorf("unknown dimension: %+v", got)
	}
	if got := Candidates(schema.KindText, nil, rows, nil, 5); got != nil {
		t.Errorf("text has points: %+v", got)
	}
}
