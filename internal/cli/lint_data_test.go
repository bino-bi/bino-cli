package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	// lintDataTOML silences the findings of a project without a report.
	lintDataTOML   = "report-id = \"t\"\n\n[lint]\ndisable = [\"report-artefact-required\", \"dataset-dependency-undeclared\"]\n"
	lintDataSource = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales_src
spec:
  type: inline
  content:
    - category: EU
      categoryIndex: 1
      ac1: 10
`
	// The typo "amout" is on line 8.
	lintDataSetTypo = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  query: |
    SELECT category,
           amout
    FROM sales_src
`
	lintDataSetOK = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  query: SELECT category, categoryIndex, ac1 FROM sales_src
`
)

func TestLintWithoutDataRunsNoQuery(t *testing.T) {
	dir := writeLintProject(t, lintDataTOML, map[string]string{"src.yaml": lintDataSource, "set.yaml": lintDataSetTypo})
	out, err := runLintCommand(t, dir)
	if err != nil {
		t.Fatalf("lint without --with-data must not see the query error, got %v\n%s", err, out)
	}
	for _, s := range []string{"dataset-sql", "Executing dataset queries", "Checking dataset queries"} {
		if strings.Contains(out, s) {
			t.Errorf("lint without --with-data ran queries (%q):\n%s", s, out)
		}
	}
}

func TestLintWithDataReportsSQLError(t *testing.T) {
	for _, flag := range []string{"--with-data", "--execute-queries"} {
		t.Run(flag, func(t *testing.T) {
			dir := writeLintProject(t, lintDataTOML, map[string]string{"src.yaml": lintDataSource, "set.yaml": lintDataSetTypo})
			out, err := runLintCommand(t, dir, flag, "--lint-log-format", "json")
			if err == nil {
				t.Fatalf("a failing query must fail lint:\n%s", out)
			}
			if !strings.Contains(out, "[error] [dataset-sql] set.yaml:8:12 (spec.query): DataSet \"sales\": Binder Error") {
				t.Errorf("missing dataset-sql finding on line 8:\n%s", out)
			}
			if strings.Contains(out, "data validation warning") {
				t.Errorf("the query error is reported twice:\n%s", out)
			}

			logs, _ := filepath.Glob(filepath.Join(dir, "out", "bino-lint-*.json"))
			if len(logs) != 1 {
				t.Fatalf("json logs = %v", logs)
			}
			b, err := os.ReadFile(logs[0])
			if err != nil {
				t.Fatal(err)
			}
			var log struct {
				Lint []struct {
					RuleID   string `json:"rule_id"`
					Severity string `json:"severity"`
					Line     int    `json:"line"`
				} `json:"lint"`
			}
			if err := json.Unmarshal(b, &log); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, e := range log.Lint {
				if e.RuleID == "dataset-sql" && e.Severity == "error" && e.Line == 8 {
					found = true
				}
			}
			if !found {
				t.Errorf("json log lacks the dataset-sql finding:\n%s", b)
			}
		})
	}
}

func TestLintWithDataClean(t *testing.T) {
	dir := writeLintProject(t, lintDataTOML, map[string]string{"src.yaml": lintDataSource, "set.yaml": lintDataSetOK})
	out, err := runLintCommand(t, dir, "--with-data", "--fail-on-warnings")
	if err != nil || !strings.Contains(out, "No lint warnings found") {
		t.Fatalf("clean project: %v\n%s", err, out)
	}
}

func TestLintWithDataTimeout(t *testing.T) {
	dir := writeLintProject(t, lintDataTOML, map[string]string{"src.yaml": lintDataSource, "set.yaml": lintDataSetTypo})
	out, err := runLintCommand(t, dir, "--with-data", "--data-timeout", "1ns", "--fail-on-warnings")
	if err != nil {
		t.Fatalf("the time limit must not fail lint, got %v\n%s", err, out)
	}
	if !strings.Contains(out, "[info] [data-timeout] bino.toml:1:1: data checks stopped after 1ns; not checked: sales") {
		t.Errorf("missing data-timeout finding:\n%s", out)
	}
	if strings.Contains(out, "dataset-sql") {
		t.Errorf("a stopped check reported findings:\n%s", out)
	}
}

// The deadline falls inside the full execution of the last DataSet: its
// LIMIT 0 check is fast, its full query is not.
func TestLintWithDataTimeoutDuringExecution(t *testing.T) {
	slow := `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: slow
spec:
  query: SELECT count(*) AS n FROM range(100000000) a, range(1000) b
`
	dir := writeLintProject(t, lintDataTOML, map[string]string{"src.yaml": lintDataSource, "set.yaml": lintDataSetOK, "slow.yaml": slow})
	out, err := runLintCommand(t, dir, "--with-data", "--data-timeout", "1500ms", "--fail-on-warnings")
	if err != nil {
		t.Fatalf("the time limit must not fail lint, got %v\n%s", err, out)
	}
	if !strings.Contains(out, "Query execution stopped by --data-timeout") {
		t.Fatalf("the deadline did not fall inside the execution:\n%s", out)
	}
	// Under -race the deadline can also catch sales before it ran.
	if !regexp.MustCompile(`\[info\] \[data-timeout\] bino\.toml:1:1: data checks stopped after 1\.5s; not checked: (sales, )?slow\n`).MatchString(out) {
		t.Errorf("missing data-timeout finding naming slow:\n%s", out)
	}
	if strings.Contains(out, "data validation warning") || strings.Contains(out, "BNR_MAX_QUERY_DURATION_MS") {
		t.Errorf("the cancelled query is reported as a warning:\n%s", out)
	}
}

func TestLintWithDataMissingFileReportedOnce(t *testing.T) {
	src := `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales_src
spec:
  type: csv
  path: missing.csv
`
	dir := writeLintProject(t, lintDataTOML, map[string]string{"src.yaml": src, "set.yaml": lintDataSetOK})
	out, _ := runLintCommand(t, dir, "--with-data")
	if !strings.Contains(out, "[dataset-sql]") || !strings.Contains(out, `DataSource "sales_src"`) {
		t.Fatalf("missing dataset-sql finding naming the DataSource:\n%s", out)
	}
	if strings.Contains(out, "data validation warning") {
		t.Errorf("the missing file is reported twice:\n%s", out)
	}
}

// A component that binds the DataSource has no DataSet query to fail, so the
// DataSource has the finding itself.
func TestLintWithDataUnreadableSource(t *testing.T) {
	src := `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales_src
spec:
  type: csv
  path: missing.csv
---
apiVersion: bino.bi/v1alpha1
kind: Table
metadata:
  name: sales
spec:
  dataset: $sales_src
`
	dir := writeLintProject(t, lintDataTOML, map[string]string{"src.yaml": src})
	out, err := runLintCommand(t, dir, "--with-data")
	if err == nil {
		t.Error("the command does not fail")
	}
	if !strings.Contains(out, `[datasource-unreadable] src.yaml:7:9 (spec.path): DataSource "sales_src" cannot be read`) || strings.Count(out, "missing.csv") != 1 {
		t.Errorf("want one finding for the missing file:\n%s", out)
	}
	if out, err := runLintCommand(t, dir); err != nil || strings.Contains(out, "datasource-unreadable") {
		t.Errorf("without --with-data: %v\n%s", err, out)
	}
}

// lintVariantTOML silences the page findings the minimal artefacts raise.
const lintVariantTOML = "report-id = \"t\"\n\n[lint]\ndisable = [\"artefact-layoutpage-required\"]\n"

// lintVariantFiles are two language variants of one DataSource and DataSet;
// each artefact builds with its own pair.
func lintVariantFiles() map[string]string {
	artefact := func(name, lang string) string {
		return `apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata:
  name: ` + name + `
spec:
  format: a4
  orientation: portrait
  language: ` + lang + `
  filename: ` + name + `.pdf
  title: T
  layoutPages: [p]
`
	}
	variant := func(lang, col string) string {
		return `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: src
  constraints: [spec.language==` + lang + `]
spec:
  type: inline
  content:
    - category: EU
      categoryIndex: 1
      ` + col + `: 1
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
  constraints: [spec.language==` + lang + `]
spec:
  dependencies: [src]
  query: SELECT category, categoryIndex, ` + col + ` AS ac1 FROM src
`
	}
	return map[string]string{
		"de.yaml": artefact("r_de", "de"), "en.yaml": artefact("r_en", "en"),
		"v_de.yaml": variant("de", "umsatz"), "v_en.yaml": variant("en", "revenue"),
		"page.yaml": lintCfgPage,
	}
}

func TestLintWithDataConstraintVariants(t *testing.T) {
	dir := writeLintProject(t, lintVariantTOML, lintVariantFiles())
	out, err := runLintCommand(t, dir, "--with-data", "--fail-on-warnings")
	if err != nil {
		t.Fatalf("each artefact builds, so lint must pass, got %v\n%s", err, out)
	}
	if strings.Contains(out, "Binder Error") || strings.Contains(out, "data validation warning") {
		t.Errorf("a variant was checked against the other one:\n%s", out)
	}
}

func TestLintWithDataUnselectedDataSet(t *testing.T) {
	files := lintVariantFiles()
	files["orphan.yaml"] = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: orphan
  constraints: [mode==preview]
spec:
  query: SELECT 1 AS ac1
`
	dir := writeLintProject(t, lintVariantTOML, files)
	out, err := runLintCommand(t, dir, "--with-data", "--fail-on-warnings")
	if err != nil {
		t.Fatalf("an unchecked DataSet is info, got %v\n%s", err, out)
	}
	if !strings.Contains(out, "[info] [data-unchecked] bino.toml:1:1: not checked: orphan (no artefact selects them)") {
		t.Errorf("missing data-unchecked finding:\n%s", out)
	}
}

// lintSharedSetFiles: an unconstrained DataSet sales reads src, which has
// one variant per artefact language.
func lintSharedSetFiles(extra map[string]string) map[string]string {
	files := lintVariantFiles()
	for _, lang := range []string{"de", "en"} {
		col := map[string]string{"de": "umsatz", "en": "revenue"}[lang]
		files["v_"+lang+".yaml"] = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: src
  constraints: [spec.language==` + lang + `]
spec:
  type: inline
  content:
    - category: EU
      categoryIndex: 1
      ac1: 1
      ` + col + `: 1
`
	}
	files["sales.yaml"] = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales
spec:
  dependencies: [src]
  query: SELECT category, categoryIndex, ac1 FROM src
`
	for k, v := range extra {
		files[k] = v
	}
	return files
}

const (
	lintDocumentArtefact = `apiVersion: bino.bi/v1alpha1
kind: DocumentArtefact
metadata:
  name: manual
spec:
  format: a4
  sources: [./docs/*.md]
`
	lintLiveArtefact = `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata:
  name: live
spec:
  title: Live
  routes:
    "/":
      artefact: r_de
`
)

func TestLintWithDataArtefactKinds(t *testing.T) {
	for name, extra := range map[string]map[string]string{
		"document artefact": {"doc.yaml": lintDocumentArtefact},
		"live artefact":     {"live.yaml": lintLiveArtefact},
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeLintProject(t, lintVariantTOML, lintSharedSetFiles(extra))
			out, err := runLintCommand(t, dir, "--with-data", "--fail-on-warnings")
			if err != nil {
				t.Fatalf("every artefact builds, so lint must pass, got %v\n%s", err, out)
			}
			if strings.Contains(out, "dataset-sql") {
				t.Errorf("a set without src was checked:\n%s", out)
			}
		})
	}
}

// A DataSet that only a live route selects is checked through it.
func TestLintWithDataLiveRouteServeMode(t *testing.T) {
	served := `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: served
  constraints: [mode==serve, spec.language==de]
spec:
  dependencies: [src]
  query: SELECT umsatz_typo FROM src
`
	dir := writeLintProject(t, lintVariantTOML, lintSharedSetFiles(map[string]string{"live.yaml": lintLiveArtefact, "served.yaml": served}))
	out, _ := runLintCommand(t, dir, "--with-data")
	if strings.Contains(out, "data-unchecked") {
		t.Errorf("served is selected by the live route:\n%s", out)
	}
	if !strings.Contains(out, `[dataset-sql] served.yaml:8:10 (spec.query): DataSet "served"`) {
		t.Errorf("served was not checked:\n%s", out)
	}
}

// The rows come from a DataSet and from a DataSource that no query reads.
func TestLintWithDataFilterDays(t *testing.T) {
	const project = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: months}
spec: {query: "SELECT 'a' AS category, 1 AS categoryIndex, date_trunc('month', DATE '2026-01-31')%s AS date, 1 AS ac1"}
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: src}
spec: {type: inline, content: [{category: a, categoryIndex: 1, date: 2026-01-31, ac1: 1}]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: p, params: [{name: MONTH, type: date}]}
spec:
  pageLayout: split-horizontal
  children:
    - {kind: Table, spec: {dataset: months, scenarios: [ac1], filter: "date = '${MONTH}'"}}
    - {kind: Table, spec: {dataset: $src, scenarios: [ac1], filter: "date >= '%s'"}}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: r}
spec: {filename: r.pdf, title: R, layoutPages: [{page: p, params: {MONTH: 2026-01-01}}]}
`
	toml := "report-id = \"t\"\n"
	dir := writeLintProject(t, toml, map[string]string{"main.yaml": fmt.Sprintf(project, "", "2026-01-31T00:00:00Z")})
	out, err := runLintCommand(t, dir, "--with-data")
	if err != nil {
		t.Errorf("a warning must not fail the command: %v\n%s", err, out)
	}
	for _, want := range []string{"[filter-day-time] main.yaml:17:71 (spec.children.0.spec.filter): ", "[filter-day-time] main.yaml:18:69 (spec.children.1.spec.filter): "} {
		if strings.Count(out, want) != 1 {
			t.Errorf("want one %s:\n%s", want, out)
		}
	}
	if out, err := runLintCommand(t, dir, "--with-data", "--fail-on-warnings"); err == nil {
		t.Errorf("--fail-on-warnings does not fail:\n%s", out)
	}
	dir = writeLintProject(t, toml, map[string]string{"main.yaml": fmt.Sprintf(project, "::DATE", "2026-01-31")})
	if out, err := runLintCommand(t, dir, "--with-data", "--fail-on-warnings"); err != nil {
		t.Errorf("after the fix: %v\n%s", err, out)
	}
}

// The same warning as in a build, and the ways to get rid of it.
func TestLintWithDataAddedSums(t *testing.T) {
	const project = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: sales}
spec:
  query: "SELECT 'a' AS category, 1 AS categoryIndex, d::DATE AS date, 1 AS ac1 FROM range(DATE '2026-01-01', DATE '2026-04-01', INTERVAL 1 MONTH) t(d)"
  derive: {ac2: {from: ac1, cumulate: year, grain: month}}%s
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: p}
spec: {children: [{kind: ChartStructure, spec: {dataset: sales, level: category, order: category, scenarios: [ac2]}}]}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: r}
spec: {filename: r.pdf, title: R}
`
	const toml = "report-id = \"t\"\n"
	for _, tt := range []struct {
		name, toml, period string
		want               int
	}{
		{"three months", toml, "", 1},
		{"one month", toml, "\n  period: latest month", 0},
		{"disabled", toml + "[lint]\ndisable = [\"sum-added-up\"]\n", "", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeLintProject(t, tt.toml, map[string]string{"main.yaml": fmt.Sprintf(project, tt.period)})
			out, err := runLintCommand(t, dir, "--with-data")
			if err != nil {
				t.Errorf("a warning must not fail the command: %v\n%s", err, out)
			}
			if got := strings.Count(out, "[sum-added-up] main.yaml:11:"); got != tt.want {
				t.Errorf("%d warnings, want %d:\n%s", got, tt.want, out)
			}
			if _, err := runLintCommand(t, dir, "--with-data", "--fail-on-warnings"); (err != nil) != (tt.want > 0) {
				t.Errorf("--fail-on-warnings: %v", err)
			}
		})
	}
}
