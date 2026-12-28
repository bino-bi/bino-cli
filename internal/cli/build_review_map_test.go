package cli

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"bino.bi/bino/internal/report/pipeline"
)

func TestRemoveOldReviewMaps(t *testing.T) {
	dir := t.TempDir()
	keep := []string{"sales.png", "sales-old.map.json", "salesman.map.json", "sales.layout.json"}
	gone := []string{"sales.map.json", "sales-001.map.json", "sales-012.map.json"}
	for _, name := range append(slices.Clone(keep), gone...) {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	jobs := []screenshotJob{{Capture: pipeline.ScreenshotRef{FileBase: "sales"}}}
	if err := removeOldReviewMaps(dir, jobs); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	left := make([]string, 0, len(entries))
	for _, e := range entries {
		left = append(left, e.Name())
	}
	slices.Sort(keep)
	if !slices.Equal(left, keep) {
		t.Errorf("left %v", left)
	}
	if err := removeOldReviewMaps(filepath.Join(dir, "missing"), jobs); err != nil {
		t.Error(err)
	}
}
