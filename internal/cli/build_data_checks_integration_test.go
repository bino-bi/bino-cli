//go:build integration

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/buildlog"
)

// TestBuild_EmptyPageMistakes builds projects that gave a green build and a
// page without data. The exit code and both build logs must say so.
func TestBuild_EmptyPageMistakes(t *testing.T) {
	requireRenderStack(t)
	t.Setenv("CI", "1")
	const head = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: sales}
spec: {query: "SELECT 'a' AS category, 1 AS categoryIndex, 1 AS ac1, DATE '2026-01-01' AS day, date_trunc('month', day) AS month"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: shots, constraints: ["artefactKind==screenshot"]}
spec: {query: "SELECT 1 AS ac1"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: raw}
spec: {type: csv, path: missing.csv}
---
apiVersion: bino.bi/v1alpha1
kind: Table
metadata: {name: unused}
spec: {dataset: typo}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: p, params: [{name: DS, default: sales}, {name: MONTH, type: date, default: 2026-01-01}]}
spec:
  children:
    - {kind: Table, spec: {dataset: `
	const tail = `}}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: r}
spec: {filename: r.pdf, title: R}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: ytd}
spec: {query: "SELECT 'a' AS category, 1 AS categoryIndex, d::DATE AS date, 1 AS ac1 FROM range(DATE '2026-01-01', DATE '2026-04-01', INTERVAL 1 MONTH) t(d)", derive: {ac2: {from: ac1, cumulate: year, grain: month}}}
`
	for _, tt := range []struct {
		name, table, toml string
		flags             []string
		code              int
		// The error when the build fails, else the one new warning. The place of
		// it is line:column.
		want, rule, place string
	}{
		{name: "unknown DataSet", table: "slaes, scenarios: [ac1]", code: 2, want: `DataSet "slaes" is not defined`, place: "26:37"},
		{name: "unknown DataSet, query errors are warnings", table: "slaes, scenarios: [ac1]", flags: []string{"--warn-on-query-errors"}, code: 2, want: `DataSet "slaes" is not defined`, place: "26:37"},
		{name: "unknown DataSet on a screenshot", table: "slaes, scenarios: [ac1]", flags: []string{"--screenshot", "LayoutPage/p"}, code: 2, want: `DataSet "slaes" is not defined`, place: "26:37"},
		{name: "unknown DataSet, no lint", table: "slaes, scenarios: [ac1]", flags: []string{"--no-lint"}},
		{name: "unknown DataSet, a warning", table: "slaes, scenarios: [ac1]", toml: "[lint.severity]\ndataset-reference-undefined = \"warning\"\n", want: `DataSet "slaes" is not defined`, rule: "dataset-reference-undefined", place: "26:37"},
		{name: "missing file", table: "$raw, scenarios: [ac1]", code: 2, want: `DataSource "raw" cannot be read`, place: "14:25"},
		{name: "missing file, query errors are warnings", table: "$raw, scenarios: [ac1]", flags: []string{"--warn-on-query-errors"}, want: `DataSource "raw" cannot be read`, rule: "datasource-unreadable", place: "14:25"},
		{name: "missing scenario column", table: "sales, scenarios: [ac1, pl1]", want: `scenarios reads column "pl1", which DataSet "sales" does not have`, rule: "scenario-column", place: "26:61"},
		{name: "day against a time", table: `sales, scenarios: [ac1], filter: "month = '${MONTH}'"`, want: `filter compares column "month" as text with a plain day, but DataSet "sales" has days with a time`, rule: "filter-day-time", place: "26:70"},
		{name: "day against a time, >= and <", table: `sales, scenarios: [ac1], filter: "month >= '${MONTH}' AND month < '2026-02-01'"`},
		{name: "day against a day", table: `sales, scenarios: [ac1], filter: "day = '${MONTH}'"`},
		{name: "time against a day", table: `sales, scenarios: [ac1], filter: "day = '2026-01-01T00:00:00Z'"`, want: `filter compares column "day" as text with a day and a time, but DataSet "sales" has plain days`, rule: "filter-day-time", place: "26:70"},
		{name: "a running total added up", table: `ytd, scenarios: [ac2]`, want: `Table adds up several months of ac2 from DataSet "ytd", but these are running totals, so the result is wrong; keep one month with 'period'`, rule: "sum-added-up", place: "26:54"},
		{name: "a running total added up, disabled", table: `ytd, scenarios: [ac2]`, toml: "[lint]\ndisable = [\"sum-added-up\"]\n"},
		{name: "a running total of one month", table: `ytd, scenarios: [ac2], filter: "date = '2026-03-01'"`},
		{name: "name from a parameter", table: `"${DS}", scenarios: [ac1]`},
		{name: "DataSet of another artefact", table: "shots, scenarios: [ac1]"},
		{name: "unused mistakes", table: "sales, scenarios: [ac1]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir, outDir := t.TempDir(), t.TempDir()
			writeFiles(t, dir, map[string]string{"bino.toml": "report-id = \"t\"\n" + tt.toml, "main.yaml": head + tt.table + tail})
			var stdout, stderr bytes.Buffer
			root := newRootCommand()
			root.SetOut(&stdout)
			root.SetErr(&stderr)
			root.SetArgs(append([]string{"build", "--work-dir", dir, "--out-dir", outDir, "--build-log-format", "json", "--no-graph", "--log-format", "json"}, tt.flags...))
			err := root.ExecuteContext(context.Background())
			if _, code := FormatError(context.Background(), err); code != tt.code {
				t.Fatalf("exit code %d, want %d (%v)", code, tt.code, err)
			}
			if tt.code != 0 {
				if !strings.Contains(err.Error(), "main.yaml:"+tt.place+": "+tt.want) {
					t.Errorf("error = %v, want %s at %s", err, tt.want, tt.place)
				}
				var records bytes.Buffer
				LogErrorJSON(logx.NewJSON(nil, &records, false), err)
				var rec struct {
					File string
					Line int
				}
				if json.Unmarshal(records.Bytes(), &rec) != nil || rec.File != filepath.Join(dir, "main.yaml") || !strings.HasPrefix(tt.place, fmt.Sprintf("%d:", rec.Line)) {
					t.Errorf("JSON log = %s", records.String())
				}
				return
			}

			text, log := readBuildLogs(t, outDir)
			var got []string
			for _, w := range log.Warnings {
				// A wrong name that no page draws is a warning in every build.
				if strings.HasPrefix(w, "main.yaml:") && !strings.Contains(w, `DataSet "typo"`) {
					got = append(got, w)
				}
			}
			if tt.want == "" && tt.rule == "" {
				if len(got) != 0 {
					t.Errorf("warnings = %q, want none", got)
				}
				return
			}
			prefix := "main.yaml:" + tt.place + ": " + tt.want
			if len(got) != 1 || !strings.HasPrefix(got[0], prefix) || !strings.Contains(text, prefix) {
				t.Errorf("warnings = %q, want %q in both logs", got, prefix)
			}
			found := false
			for _, e := range log.Lint {
				if e.RuleID == tt.rule && e.File == filepath.Join(dir, "main.yaml") && fmt.Sprintf("%d:%d", e.Line, e.Column) == tt.place {
					found = true
				}
			}
			if !found {
				t.Errorf("lint entries = %+v, want %s at %s", log.Lint, tt.rule, tt.place)
			}
		})
	}
}

// readBuildLogs returns the text log and the JSON log of the one build in dir.
func readBuildLogs(t *testing.T, dir string) (string, buildlog.JSONBuildLog) {
	t.Helper()
	read := func(pattern string) []byte {
		files, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil || len(files) != 1 {
			t.Fatalf("%s: %v, %v", pattern, files, err)
		}
		data, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var log buildlog.JSONBuildLog
	if err := json.Unmarshal(read("bino-build-*.json"), &log); err != nil {
		t.Fatal(err)
	}
	return string(read("bino-build-*.log")), log
}
