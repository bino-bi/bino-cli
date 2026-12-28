package mcp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/reviewmap"
	"bino.bi/bino/internal/schema"
)

func pointMaps() []*reviewmap.Map {
	return []*reviewmap.Map{
		{Page: "one", Components: []reviewmap.Component{
			{Kind: "Table", Name: "sales", File: "a.yaml", Line: 3},
			{Kind: "SmallMultiple", Name: "sites"},
			{Kind: "SmallMultiple", Name: "sites", Panel: "Bonn"},
			{Kind: "SmallMultiple", Name: "sites", Panel: "Kiel"},
			{Kind: "Text", Name: "twice"},
			{Kind: "Text", Name: ""},
		}, Areas: []reviewmap.Area{
			{Component: 0, Point: schema.AnnotationPoint{Category: "A", Scenario: "ac1"}},
			{Component: 2, Point: schema.AnnotationPoint{Date: "2026-01-01"}},
			{Component: 3, Point: schema.AnnotationPoint{Date: "2026-01-01"}},
		}},
		{Page: "two", Note: "a note", Components: []reviewmap.Component{
			{Kind: "Table", Name: "sales", File: "a.yaml", Line: 3},
			{Kind: "Table", Name: "twice"},
		}, Areas: []reviewmap.Area{
			{Component: 0, Point: schema.AnnotationPoint{Category: "A", Scenario: "ac1"}, Ambiguous: true},
			{Component: 0, Point: schema.AnnotationPoint{Category: "B", Scenario: "ac1"}},
		}},
	}
}

func TestPointsOfUnclearPlace(t *testing.T) {
	maps := pointMaps()
	maps[1].Components[0].Line = 40
	out, err := pointsOf(maps, "sales", "")
	if err != nil || out.File != "" || out.Line != 0 || !strings.Contains(out.Note, "more than one place") {
		t.Errorf("got %+v, %v", out, err)
	}
}

func TestPointsOf(t *testing.T) {
	out, err := pointsOf(pointMaps(), "sales", "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Kind != "Table" || out.Total != 2 || !slices.Equal(out.Pages, []string{"one", "two"}) || out.File != "a.yaml" || out.Note != "a note" {
		t.Fatalf("got %+v", out)
	}
	if !out.Points[0].Ambiguous || out.Points[1].Ambiguous {
		t.Errorf("a point that is ambiguous on one page is ambiguous: %+v", out.Points)
	}

	out, err = pointsOf(pointMaps(), "SmallMultiple/sites", "Kiel")
	if err != nil {
		t.Fatal(err)
	}
	if out.Total != 1 || out.Points[0].Panel != "Kiel" || !slices.Equal(out.Panels, []string{"Bonn", "Kiel"}) {
		t.Fatalf("got %+v", out)
	}

	out, err = pointsOf(pointMaps(), "Text/twice", "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Total != 0 || !strings.Contains(out.Note, "without point") {
		t.Fatalf("got %+v", out)
	}
}

func TestPointsOfRefusals(t *testing.T) {
	for _, tc := range []struct{ component, panel, want string }{
		{"nope", "", `no component "nope", only: SmallMultiple/sites, Table/sales, Table/twice, Text/twice`},
		{"twice", "", "not unique, use one of: Text/twice, Table/twice"},
		{"sites", "Ulm", `no panel "Ulm", only: Bonn, Kiel`},
		{"sales", "Ulm", "has no panels"},
	} {
		if _, err := pointsOf(pointMaps(), tc.component, tc.panel); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s %s: got %v, want %q", tc.component, tc.panel, err, tc.want)
		}
	}
}

func TestPruneReviewsKeepsTheNewestAndOtherFiles(t *testing.T) {
	dir := t.TempDir()
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ids := make([]string, 0, 4)
	for i := range 4 {
		id, err := newReviewID(start.Add(time.Duration(i) * time.Second))
		if err != nil {
			t.Fatal(err)
		}
		if !reviewID.MatchString(id) {
			t.Fatalf("id %q does not match its own pattern", id)
		}
		ids = append(ids, id)
	}
	for _, name := range append([]string{"feedback"}, ids...) {
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	pruneReviews(dir, 2)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	left := make([]string, 0, len(entries))
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if want := []string{"feedback", ids[2], ids[3]}; !slices.Equal(left, want) {
		t.Errorf("left %v, want %v", left, want)
	}
}
