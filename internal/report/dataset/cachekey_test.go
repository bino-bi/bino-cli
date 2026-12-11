package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

const diffDataSetYAML = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: diff
spec:
  query: SELECT (SELECT SUM(value) FROM actual) - (SELECT SUM(value) FROM plan) AS diff
  dependencies:
    - actual
    - plan
`

func inlineSourceYAML(name string, value int) string {
	return fmt.Sprintf(`apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: %s
spec:
  type: inline
  content:
    - value: %d
`, name, value)
}

func writeDiffProject(t *testing.T, workdir string, actual, plan int) []config.Document {
	t.Helper()
	files := map[string]string{
		"actual.yaml":  inlineSourceYAML("actual", actual),
		"plan.yaml":    inlineSourceYAML("plan", plan),
		"dataset.yaml": diffDataSetYAML,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(workdir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatalf("load docs: %v", err)
	}
	return docs
}

func runDiff(t *testing.T, workdir string, docs []config.Document) (diff string, cached bool) {
	t.Helper()
	results, _, err := Execute(context.Background(), workdir, docs, nil)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	var rows []map[string]any
	if err := json.Unmarshal(results[0].Data, &rows); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	return fmt.Sprint(rows[0]["diff"]), results[0].Cached
}

// Two dependencies that swap their contents keep the same set of content
// hashes; the cache must still miss and give the cold result.
func TestExecute_SwappedSourceContentsMissCache(t *testing.T) {
	t.Parallel()
	workdir := t.TempDir()

	if diff, _ := runDiff(t, workdir, writeDiffProject(t, workdir, 30, 10)); diff != "20" {
		t.Fatalf("first run diff = %s, want 20", diff)
	}

	swapped := writeDiffProject(t, workdir, 10, 30)
	diff, cached := runDiff(t, workdir, swapped)
	if cached {
		t.Fatal("run after the swap was served from the cache")
	}
	if diff != "-20" {
		t.Fatalf("diff after swap = %s, want -20", diff)
	}

	diff, cached = runDiff(t, workdir, swapped)
	if !cached {
		t.Fatal("unchanged rerun missed the cache")
	}
	if diff != "-20" {
		t.Fatalf("cached diff = %s, want -20", diff)
	}
}

func TestComputeDigestWithDeps_NameMappingChangesKey(t *testing.T) {
	t.Parallel()
	digest := func(actual, plan int) string {
		t.Helper()
		docs := writeDiffProject(t, t.TempDir(), actual, plan)
		index := map[string]config.Document{}
		var ds config.Document
		for _, d := range docs {
			if d.Kind == "DataSource" {
				index[d.Name] = d
			} else {
				ds = d
			}
		}
		spec, err := parseDataSetSpec(ds.Raw)
		if err != nil {
			t.Fatalf("parse spec: %v", err)
		}
		key, warnings := computeDigestWithDeps(ds, spec, index)
		if len(warnings) > 0 {
			t.Fatalf("unexpected warnings: %v", warnings)
		}
		return key
	}

	if a, b := digest(30, 10), digest(10, 30); a == b {
		t.Fatalf("swapped name mapping kept the key %s", a)
	}
	if a, b := digest(30, 10), digest(30, 10); a != b {
		t.Fatalf("same inputs gave different keys: %s != %s", a, b)
	}
}

func TestExecute_TruncatedCacheFileIsMiss(t *testing.T) {
	t.Parallel()
	workdir := t.TempDir()
	docs := writeDiffProject(t, workdir, 30, 10)

	if diff, _ := runDiff(t, workdir, docs); diff != "20" {
		t.Fatalf("first run diff = %s, want 20", diff)
	}

	cacheDir := filepath.Join(workdir, ".bino", "cache", "datasets")
	files, err := filepath.Glob(filepath.Join(cacheDir, "diff-*.json"))
	if err != nil || len(files) != 1 {
		t.Fatalf("cache files = %v (err %v), want one", files, err)
	}
	full, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("read cache file: %v", err)
	}
	if err := os.WriteFile(files[0], full[:len(full)/2], 0o644); err != nil {
		t.Fatalf("truncate cache file: %v", err)
	}

	diff, cached := runDiff(t, workdir, docs)
	if cached {
		t.Fatal("truncated cache file was served as a hit")
	}
	if diff != "20" {
		t.Fatalf("diff after truncation = %s, want 20", diff)
	}

	rewritten, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("read rewritten cache file: %v", err)
	}
	if !json.Valid(rewritten) {
		t.Fatalf("cache file was not rewritten: %q", rewritten)
	}
	info, err := os.Stat(files[0])
	if err != nil {
		t.Fatalf("stat cache file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o644 {
		t.Fatalf("cache file mode = %o, want 644", perm)
	}
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		t.Fatalf("read cache dir: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".tmp-") {
			t.Fatalf("temp file left behind: %s", e.Name())
		}
	}
}
