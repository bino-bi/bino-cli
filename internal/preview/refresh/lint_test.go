package refresh

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/lint"
)

// captureLogger records every line the refresh loop logs, per level.
type captureLogger struct {
	infos  []string
	warns  []string
	errors []string
}

func (c *captureLogger) Infof(format string, args ...any) {
	c.infos = append(c.infos, fmt.Sprintf(format, args...))
}
func (c *captureLogger) Successf(string, ...any) {}
func (c *captureLogger) Warnf(format string, args ...any) {
	c.warns = append(c.warns, fmt.Sprintf(format, args...))
}
func (c *captureLogger) Errorf(format string, args ...any) {
	c.errors = append(c.errors, fmt.Sprintf(format, args...))
}
func (c *captureLogger) Debugf(string, ...any)      {}
func (c *captureLogger) Channel(string) logx.Logger { return c }

// lintFixtureProject writes a bino.toml plus a bundle that raises exactly one
// artefact-layoutpage-required finding (a4 artefact, xga page).
func lintFixtureProject(t *testing.T, toml string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"bino.toml": toml,
		"report.yaml": `apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata:
  name: r
spec:
  format: a4
  orientation: portrait
  language: en
  filename: out.pdf
  title: Sample
  layoutPages:
    - p
`,
		"page.yaml": `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: p
spec:
  children:
    - kind: Text
      spec:
        value: hi
`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

// TestLogLintFindings pins the preview server's lint report against the
// project's [lint] table: disable removes the line, and a severity the project
// set decides the level it is logged at.
func TestLogLintFindings(t *testing.T) {
	tests := []struct {
		name       string
		toml       string
		wantInfo   int
		wantWarn   int
		wantErrors int
	}{
		{
			name:     "no lint table",
			toml:     "report-id = \"t\"\n",
			wantWarn: 1,
		},
		{
			name: "rule disabled",
			toml: "report-id = \"t\"\n\n[lint]\ndisable = [\"artefact-layoutpage-required\"]\n",
		},
		{
			name:       "rule raised to error",
			toml:       "report-id = \"t\"\n\n[lint.severity]\nartefact-layoutpage-required = \"error\"\n",
			wantErrors: 1,
		},
		{
			name:     "rule lowered to info",
			toml:     "report-id = \"t\"\n\n[lint.severity]\nartefact-layoutpage-required = \"info\"\n",
			wantInfo: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			dir := lintFixtureProject(t, tc.toml)
			docs, err := config.LoadDirWithOptions(ctx, dir, config.LoadOptions{})
			if err != nil {
				t.Fatalf("load manifests: %v", err)
			}

			logger := &captureLogger{}
			logLintFindings(ctx, logger, dir, lint.DocumentsFromConfig(docs), nil)

			if len(logger.infos) != tc.wantInfo || len(logger.warns) != tc.wantWarn || len(logger.errors) != tc.wantErrors {
				t.Fatalf("logged infos=%v warns=%v errors=%v, want %d/%d/%d",
					logger.infos, logger.warns, logger.errors, tc.wantInfo, tc.wantWarn, tc.wantErrors)
			}
			for _, line := range append(append(append([]string{}, logger.infos...), logger.warns...), logger.errors...) {
				if !strings.Contains(line, "[artefact-layoutpage-required] report.yaml #1:") {
					t.Errorf("line = %q, want the rule id and relative location", line)
				}
			}
		})
	}
}

// A hint is logged as an info, unless the project sets a severity.
func TestLogFindings_Hint(t *testing.T) {
	docs := []lint.Document{
		{Kind: "DataSet", Name: "sales", Position: 1, File: "/p/sales.yaml", Raw: []byte(`{"spec": {"derive": {"pp1": {"from": "ac1"}}}}`)},
		{Kind: "Table", Name: "t", Position: 1, File: "/p/t.yaml", Raw: []byte(`{"kind": "Table", "spec": {"dataset": "sales"}}`)},
	}
	for toml, want := range map[string][2]int{
		"": {1, 0},
		"\n[lint.severity]\ndataset-derive-without-period = \"warning\"\n": {0, 1},
	} {
		dir := lintFixtureProject(t, "report-id = \"t\"\n"+toml)
		logger := &captureLogger{}
		logLintFindings(context.Background(), logger, dir, docs, nil)
		var infos, warns int
		for _, line := range logger.infos {
			if strings.Contains(line, "dataset-derive-without-period") {
				infos++
			}
		}
		for _, line := range logger.warns {
			if strings.Contains(line, "dataset-derive-without-period") {
				warns++
			}
		}
		if got := [2]int{infos, warns}; got != want {
			t.Errorf("toml %q: infos, warnings = %v, want %v", toml, got, want)
		}
	}
}

// Without --lint the preview still says which dataset name nothing defines. It
// says it again only after the finding was gone or is a new one.
func TestRun_UndefinedDatasetWithoutLint(t *testing.T) {
	const page = "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata: {name: p}\nspec:\n  children:\n    - {kind: Table, spec: {dataset: NAME, scenarios: [ac1]}}\n"
	const sales = "---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: {name: sales}\nspec: {query: SELECT 1 AS ac1}\n"
	for _, tt := range []struct {
		name, toml string
		lint       bool
		want       []int // lines per refresh
	}{
		{"without --lint", "", false, []int{1, 0, 1, 0, 1}},
		{"rule disabled", "\n[lint]\ndisable = [\"dataset-reference-undefined\"]\n", false, []int{0, 0, 0, 0, 0}},
		{"with --lint", "", true, []int{1, 1, 1, 0, 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			srv := startTestServer(t)
			logger := &captureLogger{}
			cfg := &Config{Logger: logger, Workdir: dir, EnableLint: tt.lint, EmbedOnly: true}
			state := NewState()
			if err := os.WriteFile(filepath.Join(dir, "bino.toml"), []byte("report-id = \"t\"\n"+tt.toml), 0o600); err != nil {
				t.Fatal(err)
			}
			for i, name := range []string{"slaes", "slaes", "salez", "sales", "slaes"} {
				if err := os.WriteFile(filepath.Join(dir, "page.yaml"), []byte(strings.Replace(page, "NAME", name, 1)+sales), 0o600); err != nil {
					t.Fatal(err)
				}
				logger.warns = nil
				if _, err := Run(context.Background(), "test", nil, srv, nil, cfg, state); err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, line := range logger.warns {
					if strings.Contains(line, "[dataset-reference-undefined] page.yaml #1: DataSet \""+name+"\" is not defined") {
						got = append(got, line)
					}
				}
				if len(got) != tt.want[i] {
					t.Errorf("refresh %d: logged %q, want %d lines", i, logger.warns, tt.want[i])
				}
			}
		})
	}
}
