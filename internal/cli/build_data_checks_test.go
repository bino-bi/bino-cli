package cli

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/pipeline"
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

// renderChecked renders the report of checkedTypo with the checks of a build.
func renderChecked(t *testing.T, dir string, manifests *buildManifestData) (*dataFindings, error) {
	t.Helper()
	d := &dataFindings{runner: manifests.LintRunner}
	b := &pipeline.Builder{Workdir: dir, EngineVersion: "v1.0.0", DataChecks: d.dataChecks(manifests.LintFindings, nil)}
	arts, err := config.CollectArtefacts(manifests.Documents)
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.RenderArtefactHTML(t.Context(), manifests.Documents, arts[0])
	return d, err
}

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
			d, err := renderChecked(t, dir, manifests)
			if (err != nil) != tt.want {
				t.Fatalf("error = %v, want one: %v", err, tt.want)
			}
			if len(d.list) != 0 {
				t.Errorf("reported again after lint: %+v", d.list)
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
	_, err = renderChecked(t, overlay.Root, manifests)
	err = overlay.WrapError(err)
	var at *config.SourceError
	if !errors.As(err, &at) || at.File != filepath.Join(project, "main.yaml") || !strings.HasPrefix(err.Error(), "main.yaml:11:37: ") {
		t.Errorf("error = %v at %+v", err, at)
	}
}

func TestDataChecks_Findings(t *testing.T) {
	if c := (&dataFindings{}).dataChecks(nil, nil); c.OnFinding != nil || c.Lint != nil {
		t.Error("--no-lint leaves a check on")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"bino.toml": "report-id = \"t\"\n[lint]\ndisable = [\"scenario-column\"]\n"})
	d := &dataFindings{runner: lint.NewProjectRunner(dir)}
	add := d.dataChecks(nil, nil).OnFinding
	f := lint.Finding{RuleID: lint.RuleSourceUnreadable, Message: "m", File: filepath.Join(dir, "a.yaml"), Line: 3, Column: 5, Severity: "warning"}
	add(f)
	add(f)
	add(lint.Finding{RuleID: lint.RuleScenarioColumn, Message: "disabled"})
	got := findingWarnings(dir, d.list)
	if len(got) != 1 || got[0] != "a.yaml:3:5: m (datasource-unreadable)" {
		t.Errorf("warnings = %q", got)
	}
}

// serve names an undefined dataset once at the start, unless the project turns
// the rule off.
func TestWarnUndefinedDatasets(t *testing.T) {
	for _, tt := range []struct {
		name, table, text string
		want              []string
	}{
		{"typo", "", checkedTypo, []string{`warn: main.yaml:11:37: DataSet "slaes" is not defined, so the component shows no data; did you mean "sales"? (dataset-reference-undefined)`}},
		{"defined", "", strings.Replace(checkedTypo, "slaes", "sales", 1), nil},
		{"disabled", "[lint]\ndisable = [\"dataset-reference-undefined\"]\n", checkedTypo, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{"bino.toml": "report-id = \"t\"\n" + tt.table, "main.yaml": tt.text})
			docs, err := config.LoadDir(t.Context(), dir)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			warnUndefinedDatasets(t.Context(), recordingLogger{Logger: logx.Nop(), lines: &got}, dir, docs)
			if !slices.Equal(got, tt.want) {
				t.Errorf("log = %q, want %q", got, tt.want)
			}
		})
	}
}
