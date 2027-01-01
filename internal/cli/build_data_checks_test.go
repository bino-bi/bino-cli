package cli

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/lint"
)

const checkedTypo = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: sales}
spec: {query: "SELECT 'a' AS category, 1 AS ac1"}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: p}
spec:
  children:
    - {kind: Table, spec: {dataset: slaes, scenarios: [ac1]}}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: r}
spec: {filename: r.pdf, title: R}
`

// The [lint] table decides whether a name that nothing defines fails the build.
func TestDataChecks_UndefinedFollowsLintTable(t *testing.T) {
	for _, tt := range []struct {
		name, table string
		want        bool
	}{
		{"default", "", true},
		{"disabled", "[lint]\ndisable = [\"dataset-reference-undefined\"]\n", false},
		{"warning", "[lint.severity]\ndataset-reference-undefined = \"warning\"\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{"bino.toml": "report-id = \"t\"\n" + tt.table, "main.yaml": checkedTypo})
			manifests := loadOverlayManifests(t, dir)
			d := &dataFindings{runner: manifests.LintRunner}
			err := d.dataChecks(dir, manifests.LintFindings, nil).Undefined["slaes"]
			if (err != nil) != tt.want {
				t.Fatalf("error = %v, want one: %v", err, tt.want)
			}
			if !tt.want {
				return
			}
			if !strings.HasPrefix(err.Error(), "main.yaml:11:37: DataSet \"slaes\" is not defined") || !strings.Contains(err.Error(), "dataset-reference-undefined") {
				t.Errorf("error = %v", err)
			}
			rec := errorRecords(t, RuntimeError(err))[0]
			if rec["file"] != filepath.Join(dir, "main.yaml") || rec["line"] != float64(11) || rec["column"] != float64(37) {
				t.Errorf("record = %v, want file, line and column of the name", rec)
			}
		})
	}
}

// With --overlay the error names the project file, not the temporary one.
func TestDataChecks_OverlayPath(t *testing.T) {
	project, draft := t.TempDir(), t.TempDir()
	writeFiles(t, project, map[string]string{"bino.toml": "report-id = \"t\"\n", "main.yaml": strings.Replace(checkedTypo, "slaes", "sales", 1)})
	writeFiles(t, draft, map[string]string{"main.yaml": checkedTypo})
	overlay, err := newBuildOverlay(project, draft)
	if err != nil {
		t.Fatal(err)
	}
	defer overlay.Close() //nolint:errcheck // test cleanup
	manifests := loadOverlayManifests(t, overlay.Root)
	d := &dataFindings{runner: manifests.LintRunner}
	err = overlay.WrapError(d.dataChecks(overlay.Root, manifests.LintFindings, nil).Undefined["slaes"])
	var at *config.SourceError
	if !errors.As(err, &at) || at.File != filepath.Join(project, "main.yaml") || !strings.HasPrefix(err.Error(), "main.yaml:11:37: ") {
		t.Errorf("error = %v at %+v", err, at)
	}
}

func TestDataChecks_Findings(t *testing.T) {
	if c := (&dataFindings{}).dataChecks("", nil, nil); c.OnFinding != nil || c.Undefined != nil {
		t.Error("--no-lint leaves a check on")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"bino.toml": "report-id = \"t\"\n[lint]\ndisable = [\"scenario-column\"]\n"})
	d := &dataFindings{runner: lint.NewProjectRunner(dir)}
	add := d.dataChecks(dir, nil, nil).OnFinding
	f := lint.Finding{RuleID: lint.RuleSourceUnreadable, Message: "m", File: filepath.Join(dir, "a.yaml"), Line: 3, Column: 5, Severity: "warning"}
	add(f)
	add(f)
	add(lint.Finding{RuleID: lint.RuleScenarioColumn, Message: "disabled"})
	got := findingWarnings(dir, d.list)
	if len(got) != 1 || got[0] != "a.yaml:3:5: m (datasource-unreadable)" {
		t.Errorf("warnings = %q", got)
	}
}
