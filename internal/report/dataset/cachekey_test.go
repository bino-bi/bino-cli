package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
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

// A query that calls a Bino macro must run again when the macro changes. Every
// other key stays, also when only another macro changes.
func TestComputeDigestWithDeps_MacroRevision(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, dir, "cum.sql", "SELECT * FROM bino_cum('t', 'ac1', 'year', 'month')")
	writeTestFile(t, dir, "rolling.prql", `from s"SELECT * FROM bino_rolling('t', 'ac1', '1 year', 'month')"`)
	writeTestFile(t, dir, "plain.sql", "SELECT 1 AS ac1")

	derive := map[string]any{"pp1": map[string]any{"from": "ac1", "shift": "1 year", "grain": "month"}}
	year := map[string]any{"from": "ac1", "cumulate": "year", "grain": "month"}
	rolling := map[string]any{"from": "ac1", "rolling": "12 months", "grain": "month"}
	tests := []struct {
		name  string
		spec  map[string]any
		calls []string
	}{
		{"shift", map[string]any{"query": "SELECT * FROM bino_shift('t', 'ac1', '1 year', 'month')"}, []string{duckdb.ShiftMacroName}},
		{"cum in capitals", map[string]any{"query": "SELECT * FROM BINO_CUM ('t', 'ac1', 'year', 'month')"}, []string{duckdb.CumMacroName}},
		{"cum in a file", map[string]any{"query": map[string]any{"$file": "cum.sql"}}, []string{duckdb.CumMacroName}},
		{"rolling in a prql file", map[string]any{"prql": map[string]any{"$file": "rolling.prql"}}, []string{duckdb.RollingMacroName}},
		{"two macros", map[string]any{"query": "SELECT bino_num(a) AS ac1, bino_month(b) AS m FROM t"}, []string{duckdb.NumMacroName, duckdb.MonthMacroName}},
		{"derive", map[string]any{"query": "SELECT 1 AS ac1", "derive": derive}, []string{duckdb.ShiftMacroName}},
		{"derive over cum", map[string]any{"query": map[string]any{"$file": "cum.sql"}, "derive": derive}, []string{duckdb.ShiftMacroName, duckdb.CumMacroName}},
		{"cumulate", map[string]any{"query": "SELECT 1 AS ac1", "derive": map[string]any{"ac2": year}}, []string{duckdb.CumMacroName}},
		{"rolling", map[string]any{"query": "SELECT 1 AS ac1", "derive": map[string]any{"ac2": rolling}}, []string{duckdb.RollingMacroName}},
		{"all forms of derive", map[string]any{"query": "SELECT 1 AS ac1", "derive": map[string]any{"ac2": year, "ac3": rolling, "pp1": derive["pp1"]}},
			[]string{duckdb.ShiftMacroName, duckdb.CumMacroName, duckdb.RollingMacroName}},
		{"assert", map[string]any{"query": "SELECT 1 AS ac1", "assert": derive}, []string{duckdb.ShiftMacroName}},
		{"period", map[string]any{"source": "t", "period": 2026}, []string{duckdb.PeriodMacroName}},
		{"periods over derive", map[string]any{"query": "SELECT 1 AS ac1", "derive": derive, "periods": map[string]any{"A": "ytd"}}, []string{duckdb.ShiftMacroName, duckdb.PeriodMacroName}},
		{"period in the query", map[string]any{"query": "SELECT * FROM bino_period('t', 'ytd')"}, []string{duckdb.PeriodMacroName}},
		{"plain", map[string]any{"query": "SELECT 1 AS ac1"}, nil},
		{"plain file", map[string]any{"query": map[string]any{"$file": "plain.sql"}}, nil},
		{"source", map[string]any{"source": "t"}, nil},
		{"mapping", map[string]any{"source": "t", "mapping": map[string]any{"ac1": "N", "date": "D"}}, nil},
		{"mapping with month names", map[string]any{"source": "t", "mapping": map[string]any{"ac1": "N", "date": map[string]any{"column": "M", "year": "J"}}, "derive": derive}, []string{duckdb.MonthMacroName, duckdb.ShiftMacroName}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(map[string]any{"spec": tt.spec})
			if err != nil {
				t.Fatal(err)
			}
			doc := config.Document{Kind: "DataSet", Name: "ds", File: filepath.Join(dir, "ds.yaml"), Raw: raw}
			spec, err := parseDataSetSpec(raw)
			if err != nil {
				t.Fatal(err)
			}
			before, _ := computeDigestWithDeps(doc, spec, nil)
			for name := range duckdb.MacroRevisions {
				macroRevisions[name]++
				after, _ := computeDigestWithDeps(doc, spec, nil)
				macroRevisions[name]--
				if changed, want := after != before, slices.Contains(tt.calls, name); changed != want {
					t.Errorf("new revision of %s: key changed = %v, want %v", name, changed, want)
				}
			}
		})
	}
}

// A DataSet without a mapping keeps its SQL and its key, so its cached rows
// stay valid with a new version of Bino.
func TestComputeDigestWithDeps_KeepsOldKeys(t *testing.T) {
	for raw, want := range map[string][2]string{
		`{"spec":{"query":"SELECT 1 AS ac1"}}`:                {"SELECT 1 AS ac1", "b8692ca8e2f3d1013869237aeed381bc19d91e72a4a2f4f5c533e4b4019673ac"},
		`{"spec":{"source":"t","dependencies":["t"]}}`:        {`SELECT * FROM "t"`, "7d1b83eddc85c83ba030874fe58e7d12dd39e8c2461c619e1d4ab6c6e8d55a17"},
		`{"spec":{"source":"t","constants":{"unit":"kEUR"}}}`: {`SELECT * FROM "t"`, "f03c79da912e6572969d4bbca7c1965bef8c317556dae5e569e16b49e16f3547"},
	} {
		doc := config.Document{Kind: "DataSet", Name: "ds", File: "ds.yaml", Raw: json.RawMessage(raw)}
		c, err := Compile(doc)
		if err != nil {
			t.Fatal(err)
		}
		spec, err := parseDataSetSpec(doc.Raw)
		if err != nil {
			t.Fatal(err)
		}
		key, _ := computeDigestWithDeps(doc, spec, nil)
		if c.Query != want[0] || len(c.Setup) > 0 || key != want[1] {
			t.Errorf("%s: %q, setup %v, key %s, want %q and %s", raw, c.Query, c.Setup, key, want[0], want[1])
		}
	}
}
