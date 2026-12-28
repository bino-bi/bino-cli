package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/schema"
)

const testReview = "r20260101-120000-0a1b2c3d"

func saveInput(keys ...string) saveFeedbackInput {
	in := saveFeedbackInput{Review: testReview, Artefact: "sales"}
	for _, k := range keys {
		in.Items = append(in.Items, savedFeedback{Key: k, Text: "text of " + k, FeedbackPlace: FeedbackPlace{
			Page: "p1", File: "report.yaml", Line: 3,
			Target: &FeedbackTarget{Kind: "Table", Name: "t", Point: &schema.AnnotationPoint{Category: "A", Scenario: "ac1"}},
		}})
	}
	return in
}

func TestFeedbackLifecycle(t *testing.T) {
	h := &handlers{deps: Deps{ProjectRoot: t.TempDir()}}
	ctx := context.Background()

	_, saved, err := h.saveFeedback(ctx, nil, saveInput("one", "two"))
	if err != nil || len(saved.Items) != 2 {
		t.Fatalf("got %+v, %v", saved, err)
	}
	// the answer got lost and the page saves again, with one more
	_, again, err := h.saveFeedback(ctx, nil, saveInput("one", "two", "three"))
	if err != nil || again.Items[0].ID != saved.Items[0].ID {
		t.Fatalf("got %+v, %v", again, err)
	}
	_, open, err := h.listFeedback(ctx, nil, listFeedbackInput{})
	if err != nil || open.Total != 3 {
		t.Fatalf("got %+v, %v", open, err)
	}
	if got := open.Items[0].Text + open.Items[1].Text; got != "text of onetext of two" {
		t.Errorf("order: %q", got)
	}
	if want := `Table/t, point {"category":"A","scenario":"ac1"}, page p1 (report.yaml:3)`; open.Items[0].String() != want {
		t.Errorf("got %s", open.Items[0])
	}

	_, done, err := h.resolveFeedback(ctx, nil, resolveFeedbackInput{ID: saved.Items[0].ID, Note: "is a waterfall now"})
	if err != nil || done.Status != feedbackResolved || done.Resolved == nil {
		t.Fatalf("got %+v, %v", done, err)
	}
	// saving a resolved item again does not open it
	if _, _, err := h.saveFeedback(ctx, nil, saveInput("one")); err != nil {
		t.Fatal(err)
	}
	for status, want := range map[string]int{"open": 2, "resolved": 1, "all": 3} {
		if _, out, err := h.listFeedback(ctx, nil, listFeedbackInput{Status: status}); err != nil || out.Total != want {
			t.Errorf("%s: %d, %v", status, out.Total, err)
		}
	}
	for _, id := range []string{"f000000000000", "../../bino", ""} {
		if _, _, err := h.resolveFeedback(ctx, nil, resolveFeedbackInput{ID: id}); err == nil {
			t.Errorf("%q was resolved", id)
		}
	}

	// old renders go, the feedback stays; a broken file is named and hides nothing
	reviews := filepath.Join(h.root(), filepath.FromSlash(reviewDir))
	pruneReviews(reviews, 0)
	if err := os.WriteFile(filepath.Join(reviews, "feedback", "faaaaaaaaaaaa.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, out, err := h.listFeedback(ctx, nil, listFeedbackInput{Status: "all"}); err != nil || out.Total != 3 || !strings.Contains(out.Note, "faaaaaaaaaaaa.json") {
		t.Errorf("got %+v, %v", out, err)
	}
}

// A copied file must not write over the item it was copied from.
func TestFeedbackFileWithAnotherID(t *testing.T) {
	h := &handlers{deps: Deps{ProjectRoot: t.TempDir()}}
	ctx := context.Background()
	_, saved, err := h.saveFeedback(ctx, nil, saveInput("one"))
	if err != nil {
		t.Fatal(err)
	}
	dir := h.feedback().dir
	raw, err := os.ReadFile(filepath.Join(dir, saved.Items[0].ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "faaaaaaaaaaaa.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := h.resolveFeedback(ctx, nil, resolveFeedbackInput{ID: "faaaaaaaaaaaa"}); err == nil {
		t.Error("the copy was resolved")
	}
	if _, out, _ := h.listFeedback(ctx, nil, listFeedbackInput{}); out.Total != 1 || !strings.Contains(out.Note, "faaaaaaaaaaaa.json") {
		t.Errorf("got %+v", out)
	}
}

func TestFeedbackPart(t *testing.T) {
	h := &handlers{deps: Deps{ProjectRoot: t.TempDir()}}
	ctx := context.Background()
	read := func() string {
		_, out, err := h.reviewPagePart(ctx, nil, reviewPageInput{Review: testReview, Page: 1, Part: "feedback"})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.StdEncoding.DecodeString(out.Data)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	if got := read(); got != "[]" {
		t.Errorf("got %s", got)
	}
	if _, _, err := h.saveFeedback(ctx, nil, saveInput("one")); err != nil {
		t.Fatal(err)
	}
	if got := read(); !strings.Contains(got, "text of one") {
		t.Errorf("got %s", got)
	}
}

func TestFeedbackFromTwoViews(t *testing.T) {
	h := &handlers{deps: Deps{ProjectRoot: t.TempDir()}}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if _, _, err := h.saveFeedback(context.Background(), nil, saveInput(fmt.Sprint(i), fmt.Sprint(i, "b"))); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if _, out, _ := h.listFeedback(context.Background(), nil, listFeedbackInput{}); out.Total != 40 {
		t.Errorf("%d of 40 items", out.Total)
	}
}

func TestSaveFeedbackRefuses(t *testing.T) {
	h := &handlers{deps: Deps{ProjectRoot: t.TempDir()}}
	for name, change := range map[string]func(*saveFeedbackInput){
		"review id":  func(in *saveFeedbackInput) { in.Review = "../x" },
		"no items":   func(in *saveFeedbackInput) { in.Items = nil },
		"no key":     func(in *saveFeedbackInput) { in.Items[0].Key = "" },
		"empty text": func(in *saveFeedbackInput) { in.Items[0].Text = " \n" },
		"long text":  func(in *saveFeedbackInput) { in.Items[0].Text = strings.Repeat("ü", maxFeedbackText+1) },
		"long name": func(in *saveFeedbackInput) {
			in.Items[0].Target.Point.Category = strings.Repeat("x", maxFeedbackField+1)
		},
		"no kind":      func(in *saveFeedbackInput) { in.Items[0].Target.Kind = "" },
		"many at once": func(in *saveFeedbackInput) { in.Items = make([]savedFeedback, maxFeedbackItems+1) },
	} {
		in := saveInput("k")
		change(&in)
		if _, _, err := h.saveFeedback(context.Background(), nil, in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := os.Stat(filepath.Join(h.root(), ".bino")); !os.IsNotExist(err) {
		t.Error("a refused call wrote something")
	}
}

func TestReviewPageParts(t *testing.T) {
	h := &handlers{deps: Deps{ProjectRoot: t.TempDir()}}
	dir := filepath.Join(h.root(), filepath.FromSlash(reviewDir), testReview)
	if err := os.MkdirAll(filepath.Join(dir, "screenshots"), 0o755); err != nil {
		t.Fatal(err)
	}
	image := []byte(strings.Repeat("0123456789", 90_000))
	shot := buildlog.ScreenshotEntry{Page: 1, Path: filepath.Join(dir, "screenshots", "p.png"), ReviewMap: filepath.Join(dir, "screenshots", "p.map.json")}
	log, err := json.Marshal(buildlog.JSONBuildLog{Screenshots: []buildlog.ScreenshotEntry{shot}})
	if err != nil {
		t.Fatal(err)
	}
	for path, data := range map[string][]byte{shot.Path: image, shot.ReviewMap: []byte("{}"), filepath.Join(dir, "bino-build-1.json"): log} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var got []byte
	for more := true; more; {
		_, out, err := h.reviewPagePart(context.Background(), nil, reviewPageInput{Review: testReview, Page: 1, Part: "image", Offset: int64(len(got))})
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Data) > 512<<10 {
			t.Errorf("a part of %d characters", len(out.Data))
		}
		part, err := base64.StdEncoding.DecodeString(out.Data)
		if err != nil {
			t.Fatal(err)
		}
		got, more = append(got, part...), out.HasMore
	}
	if string(got) != string(image) {
		t.Errorf("put together: %d of %d bytes", len(got), len(image))
	}

	for _, in := range []reviewPageInput{
		{Review: "../../etc", Page: 1, Part: "image"},
		{Review: testReview + "/..", Page: 1, Part: "image"},
		{Review: "r20200101-120000-0a1b2c3d", Page: 1, Part: "image"},
		{Review: testReview, Page: 0, Part: "image"},
		{Review: testReview, Page: 2, Part: "image"},
		{Review: testReview, Page: 1, Part: "../../bino.toml"},
		{Review: testReview, Page: 1, Part: "map", Offset: 99},
		{Review: testReview, Page: 1, Part: "map", Offset: -1},
	} {
		if _, _, err := h.reviewPagePart(context.Background(), nil, in); err == nil {
			t.Errorf("%+v: accepted", in)
		}
	}
}

func TestReviewToolsMeta(t *testing.T) {
	tools, err := ListTools(context.Background(), NewServer(fullDeps(t)))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, tool := range tools {
		ui, _ := tool.Meta["ui"].(map[string]any)
		switch tool.Name {
		case "review_report":
			seen++
			if ui["resourceUri"] != reviewURI || tool.Meta["ui/resourceUri"] != reviewURI {
				t.Errorf("%s: %v", tool.Name, tool.Meta)
			}
		case "review_page", "save_feedback":
			seen++
			if v, _ := ui["visibility"].([]any); len(v) != 1 || v[0] != "app" {
				t.Errorf("%s: %v", tool.Name, tool.Meta)
			}
		default:
			if len(tool.Meta) > 0 {
				t.Errorf("%s: %v", tool.Name, tool.Meta)
			}
		}
	}
	if seen != 3 {
		t.Errorf("%d review tools", seen)
	}
}

func TestNewReviewIDIsValid(t *testing.T) {
	id, err := newReviewID(time.Now())
	if err != nil || !reviewID.MatchString(id) {
		t.Errorf("%q, %v", id, err)
	}
}
