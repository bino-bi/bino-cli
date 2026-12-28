package mcp

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/numbervalues"
	"bino.bi/bino/internal/report/reviewmap"
	"bino.bi/bino/internal/schema"
)

func TestSummarizeNumbers(t *testing.T) {
	text := "4,2"
	file := &numbervalues.File{
		Components: []numbervalues.Component{
			{ID: "1", Kind: "Table", Name: "t", PageName: "p", Check: &numbervalues.Summary{Matched: 3, Differences: 1}},
			{ID: "2", Kind: "Tree", Name: "x", Check: &numbervalues.Summary{Unmatched: 2, UnmatchedReasons: map[string]int{"no rows": 2}}},
			{ID: "3", Kind: "Table", Name: "broken", Error: "no detail"},
		},
		Differences: &[]numbervalues.Difference{{Component: "1", Key: "ac1", Point: map[string]string{"category": "DACH"}, Shown: 4200.0, Text: &text, Expected: 4250.0, Reason: "value differs"}},
	}
	out, err := summarizeNumbers("r", file, "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Checked != 4 || out.NotChecked != 2 || out.NotCheckedWhy["no rows"] != 2 || len(out.Errors) != 1 || out.TotalDifferences != 1 {
		t.Errorf("got %+v", out)
	}
	if d := out.Differences[0]; d.Component != "Table/t" || d.Page != "p" || d.Point["category"] != "DACH" || d.Shown != 4200.0 || d.Expected != 4250.0 {
		t.Errorf("got %+v", d)
	}
	if !strings.HasPrefix(out.Result, "1 of 4 checked numbers differ") {
		t.Errorf("result %q", out.Result)
	}
	// nothing checked is not the same as nothing wrong
	for _, only := range []string{"x", "Tree/x", "broken"} {
		if out, err := summarizeNumbers("r", file, only); err != nil || out.Checked != 0 || !strings.HasPrefix(out.Result, "No number was checked") {
			t.Errorf("%s: %+v, %v", only, out, err)
		}
	}
	if _, err := summarizeNumbers("r", file, "nope"); err == nil || !strings.Contains(err.Error(), "Table/t, Tree/x") {
		t.Errorf("got %v", err)
	}
}

func TestWriteDraftStaysInside(t *testing.T) {
	for _, path := range []string{"", ".", "/etc/x", "../x", "a/../../x", `a\b`} {
		if err := writeDraft(t.TempDir(), []draftFile{{Path: path}}); err == nil {
			t.Errorf("%q was written", path)
		}
	}
	if err := writeDraft(t.TempDir(), []draftFile{{Path: "a/b.yaml"}, {Path: "a/./b.yaml"}}); err == nil {
		t.Error("the same file twice")
	}
	dir := t.TempDir()
	if err := writeDraft(dir, []draftFile{{Path: "a/b.yaml", Content: "x"}}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "a", "b.yaml")); err != nil || string(got) != "x" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestDiffReviews(t *testing.T) {
	number := func(v float64) *float64 { return &v }
	page := func(name string, dot image.Point, areas ...reviewmap.Area) reviewPage {
		t.Helper()
		img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
		img.Set(dot.X, dot.Y, color.NRGBA{R: 255, A: 255})
		path := filepath.Join(t.TempDir(), name+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		return reviewPage{Shot: buildlog.ScreenshotEntry{Path: path, LayoutPage: name}, Map: &reviewmap.Map{
			Page: name, Scale: 2, Areas: areas,
			Components: []reviewmap.Component{{Kind: "Table", Name: "a", Box: [4]float64{0, 0, 20, 20}}, {Kind: "Table", Name: "b", Box: [4]float64{25, 25, 20, 20}}},
		}}
	}
	area := func(component int, category, text string, value *float64) reviewmap.Area {
		return reviewmap.Area{Component: component, Point: schema.AnnotationPoint{Category: category}, Text: text, Value: value}
	}
	base := &reviewRender{ID: "old", Pages: []reviewPage{
		page("same", image.Pt(5, 5), area(0, "x", "1", nil)),
		page("moved", image.Pt(60, 60), area(1, "x", "1", nil), area(1, "gone", "7", nil), area(1, "twice", "1", nil), area(1, "twice", "2", nil)),
		page("removed", image.Pt(5, 5)),
	}}
	now := &reviewRender{Artefact: "r", Pages: []reviewPage{
		page("same", image.Pt(5, 5), area(0, "x", "1", nil)),
		page("moved", image.Pt(61, 60), area(1, "x", "", number(2)), area(1, "new", "3", nil), area(1, "twice", "9", nil), area(1, "twice", "2", nil)),
		page("added", image.Pt(5, 5)),
	}}
	out, err := diffReviews(base, now)
	if err != nil {
		t.Fatal(err)
	}
	if out.Same || len(out.SamePages) != 1 || len(out.Pages) != 3 {
		t.Fatalf("got %+v", out)
	}
	if p := out.Pages[0]; p.Page != "moved" || p.Change != "changed" || len(p.Components) != 1 || p.Components[0] != "Table/b" {
		t.Errorf("got %+v", p)
	}
	if out.Pages[1].Change != "added" || out.Pages[2].Change != "removed" {
		t.Errorf("got %+v", out.Pages)
	}
	got := map[string]string{}
	for _, n := range out.Numbers {
		got[n.Point.Category] = n.Before + ">" + n.After
	}
	if len(got) != 3 || got["x"] != "1>2" || got["new"] != ">3" || got["gone"] != "7>" {
		t.Errorf("numbers %v", got)
	}
	if out, err := diffReviews(now, now); err != nil || !out.Same {
		t.Errorf("against itself: %+v, %v", out, err)
	}

	// shown once before and twice now: it did not go away, and the other way round
	once := &reviewRender{ID: "old", Pages: []reviewPage{page("p", image.Pt(5, 5), area(0, "x", "1", nil))}}
	twice := &reviewRender{Artefact: "r", Pages: []reviewPage{page("p", image.Pt(5, 5), area(0, "x", "1", nil), area(0, "x", "1", nil))}}
	for _, pair := range [][2]*reviewRender{{once, twice}, {twice, once}} {
		if out, err := diffReviews(pair[0], pair[1]); err != nil || out.TotalNumbers != 0 {
			t.Errorf("got %+v, %v", out, err)
		}
	}
	other := &reviewRender{Artefact: "r", Pages: []reviewPage{page("p", image.Pt(5, 5), area(0, "x", "1", nil), area(0, "x", "900", nil))}}
	if out, err := diffReviews(twice, other); err != nil || out.TotalNumbers != 0 || out.Same || !strings.Contains(out.Note, "more than once") {
		t.Errorf("a changed number got lost: %+v, %v", out, err)
	}

	// one side cannot say what it shows
	none := &reviewRender{ID: "none", Artefact: "r", Pages: []reviewPage{page("p", image.Pt(5, 5))}}
	none.Pages[0].Map.Note = "too old"
	for _, pair := range [][2]*reviewRender{{none, once}, {once, none}} {
		if out, err := diffReviews(pair[0], pair[1]); err != nil || out.TotalNumbers != 0 || out.Same || out.Note != "too old" {
			t.Errorf("got %+v, %v", out, err)
		}
	}
	// as often as before, with other numbers or in another order
	three := func(shown ...string) *reviewRender {
		areas := make([]reviewmap.Area, 0, len(shown))
		for _, s := range shown {
			areas = append(areas, area(0, "x", s, nil))
		}
		return &reviewRender{Artefact: "r", Pages: []reviewPage{page("p", image.Pt(5, 5), areas...)}}
	}
	for _, pair := range [][2]*reviewRender{{three("1", "1", "2"), three("1", "2", "2")}, {three("100", "200"), three("200", "100")}} {
		if out, err := diffReviews(pair[0], pair[1]); err != nil || out.Same || !strings.Contains(out.Note, "more than once") {
			t.Errorf("a changed number got lost: %+v, %v", out, err)
		}
	}
	// the second one is over the limit, so nothing says that it changed
	short := three("1")
	short.Pages[0].Map.OmittedAreas = 1
	if out, err := diffReviews(three("1", "2"), short); err != nil || out.Same || strings.Contains(out.Note, "more than once") {
		t.Errorf("got %+v, %v", out, err)
	}

	// a point that only the cut map has is new or gone for sure, one that only
	// the whole map has is not
	cut := &reviewRender{ID: "cut", Artefact: "r", Pages: []reviewPage{page("p", image.Pt(5, 5), area(0, "x", "2", nil), area(0, "y", "3", nil))}}
	cut.Pages[0].Map.OmittedAreas = 1
	for _, pair := range [][2]*reviewRender{{once, cut}, {cut, once}} {
		if out, err := diffReviews(pair[0], pair[1]); err != nil || out.TotalNumbers != 2 {
			t.Errorf("got %+v, %v", out, err)
		}
	}
	less := &reviewRender{ID: "less", Artefact: "r", Pages: []reviewPage{page("p", image.Pt(5, 5), area(0, "y", "3", nil))}}
	less.Pages[0].Map.OmittedAreas = 1
	for _, pair := range [][2]*reviewRender{{once, less}, {less, once}} {
		if out, err := diffReviews(pair[0], pair[1]); err != nil || out.TotalNumbers != 1 || out.Numbers[0].Point.Category != "y" {
			t.Errorf("got %+v, %v", out, err)
		}
	}
	for _, r := range []*reviewRender{less, none} {
		if out, err := diffReviews(r, r); err != nil || out.Same || out.Note == "" {
			t.Errorf("not everything was compared: %+v, %v", out, err)
		}
	}
	twice.Pages[0].Map.Note = "no data points"
	if out, err := diffReviews(once, twice); err != nil || out.Note != "no data points" {
		t.Errorf("got %+v, %v", out, err)
	}

	// a review made before maps had numbers
	for _, p := range base.Pages {
		for i := range p.Map.Areas {
			p.Map.Areas[i].Text = ""
		}
	}
	if out, err := diffReviews(base, now); err != nil || out.TotalNumbers != 0 || out.Note == "" {
		t.Errorf("got %+v, %v", out, err)
	}
}
