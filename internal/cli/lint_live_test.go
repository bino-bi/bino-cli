package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lintLiveManifests is a project in one file: the DataSet reads a query
// parameter that the LiveReportArtefact declares. routes is the YAML below
// spec.routes, with four spaces.
func lintLiveManifests(routes string) string {
	return lintCfgReportXGA + "---\n" + lintCfgPage + `---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: regions
spec:
  query: SELECT 'EU' AS id WHERE '${REGION}' <> ''
---
apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata:
  name: live
spec:
  title: Live
  routes:
` + routes
}

// lintLiveParam is a root route with one more query parameter, in flow YAML.
func lintLiveParam(param string) string {
	return "    /:\n      artefact: r\n      queryParams:\n        - {name: REGION, optional: true}\n        - " + param + "\n"
}

func TestLintCommand_LiveArtefact(t *testing.T) {
	const clean = "" // no finding
	tests := []struct {
		name   string
		routes string
		want   string
	}{
		{"valid", lintLiveParam(`{name: YEAR, type: number, default: "2024"}`), clean},
		{"date without quotes", lintLiveParam(`{name: DAY, type: date, default: 2024-12-31}`), clean},
		{"empty default", lintLiveParam(`{name: DAY, type: date, default: ""}`), clean},
		{"options from a DataSet", lintLiveParam(`{name: R, type: select, options: {dataset: regions, valueColumn: id}}`), clean},
		{"default from the environment", lintLiveParam(`{name: DAY, type: date, default: "${LINT_YEAR}-12-31"}`), clean},
		{"variable that is not set", lintLiveParam(`{name: DAY, type: date, default: "${LINT_UNSET}-12-31"}`), clean},
		{"wrong default", lintLiveParam(`{name: YEAR, type: number, default: all}`), `wrong default on route "/": param "YEAR" value "all" is not a valid number`},
		{"wrong range default", lintLiveParam(`{name: PRICE, type: number_range, default: "10-20"}`), `param "PRICE" value "10-20" is not a valid number`},
		{"default outside the items", lintLiveParam(`{name: R, type: select, default: Europe, options: {items: [{value: EU, label: Europe}]}}`), `param "R" value "Europe" is not a valid option (valid: [EU])`},
		{"wrong default from the environment", lintLiveParam(`{name: DAY, type: date, default: "${LINT_YEAR}-31-12"}`), `param "DAY" value "2024-31-12" is not a valid date`},
		{"unknown DataSet", lintLiveParam(`{name: R, type: select, options: {dataset: region, valueColumn: id}}`), `query param "R" from unknown DataSet "region"`},
		// No route declares REGION here, so it is not set. It is not in the
		// text of the LiveReportArtefact, which is checked still.
		{"reserved path", "    /: {artefact: r}\n    /assets/sales: {artefact: r}\n", `route path "/assets/sales" is reserved`},
		{"unknown ReportArtefact", "    /: {artefact: x}\n", `route "/" references unknown ReportArtefact "x"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LINT_YEAR", "2024")
			dir := writeLintProject(t, "report-id = \"t\"\n", map[string]string{"all.yaml": lintLiveManifests(tt.routes)})
			out, err := runLintCommand(t, dir)
			if err != nil {
				t.Fatalf("the finding must not fail the command on its own: %v\n%s", err, out)
			}
			if tt.want == clean {
				if !strings.Contains(out, "No lint warnings found") {
					t.Errorf("expected no finding, got:\n%s", out)
				}
				return
			}
			if !strings.Contains(out, `[live-artefact-invalid] all.yaml #4: LiveReportArtefact "live": `) || !strings.Contains(out, tt.want) {
				t.Errorf("expected a live-artefact-invalid finding with %q, got:\n%s", tt.want, out)
			}
		})
	}
}

// Installed registry packages bring DataSets too.
func TestLintCommand_LiveArtefactPackageDataSet(t *testing.T) {
	dir := writeLintProject(t, "report-id = \"t\"\n", map[string]string{
		"all.yaml": lintLiveManifests(lintLiveParam(`{name: R, type: select, options: {dataset: "@acme/kit/regions", valueColumn: id}}`)),
	})
	pkg := filepath.Join(dir, ".bino", "registry", "@acme", "kit")
	if err := os.MkdirAll(pkg, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: \"@acme/kit/regions\"\nspec:\n  query: SELECT 'EU' AS id\n"
	if err := os.WriteFile(filepath.Join(pkg, "regions.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, _ := runLintCommand(t, dir); strings.Contains(out, "live-artefact-invalid") {
		t.Errorf("the DataSet of the package was not found:\n%s", out)
	}
}

// serve does not start when two LiveReportArtefacts share a name.
func TestLintCommand_LiveArtefactDuplicateName(t *testing.T) {
	live := "apiVersion: bino.bi/v1alpha1\nkind: LiveReportArtefact\nmetadata:\n  name: live\nspec:\n  title: Live\n  routes:\n    /: {artefact: r}\n"
	dir := writeLintProject(t, "report-id = \"t\"\n", map[string]string{
		"report.yaml": lintCfgReportXGA, "page.yaml": lintCfgPage, "a.yaml": live, "b.yaml": live,
	})
	out, err := runLintCommand(t, dir)
	if err != nil {
		t.Fatalf("lint: %v\n%s", err, out)
	}
	if !strings.Contains(out, `share metadata.name "live"`) {
		t.Errorf("expected the shared name to be reported, got:\n%s", out)
	}
}

func TestLintCommand_LiveArtefactLintTable(t *testing.T) {
	files := map[string]string{"all.yaml": lintLiveManifests("    /: {artefact: x}\n")}
	out, err := runLintCommand(t, writeLintProject(t, "report-id = \"t\"\n\n[lint]\ndisable = [\"live-artefact-invalid\"]\n", files))
	if err != nil || strings.Contains(out, "live-artefact-invalid") {
		t.Errorf("disable did not silence the finding: %v\n%s", err, out)
	}
	out, err = runLintCommand(t, writeLintProject(t, "report-id = \"t\"\n\n[lint.severity]\nlive-artefact-invalid = \"error\"\n", files))
	if err == nil || !strings.Contains(out, "live-artefact-invalid") {
		t.Errorf("severity error did not fail the command:\n%s", out)
	}
}

// The standard template is the example project with a LiveReportArtefact.
func TestLintCommand_LiveArtefactStandardTemplate(t *testing.T) {
	dir := t.TempDir()
	data := initTemplateData{
		Directory: dir, ReportName: "sample-report", ReportTitle: "Sample", Language: "en", Filename: "sample-report.pdf",
		LayoutName: "sample-report-page", DataSourceName: "sample_report_data", DataSetName: "sample_report_dataset",
	}
	if _, _, err := renderBuiltinBundle("standard", data, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "reports", "live.yaml")); err != nil {
		t.Fatal(err)
	}
	out, err := runLintCommand(t, dir)
	if err != nil || strings.Contains(out, "live-artefact-invalid") {
		t.Errorf("expected no finding: %v\n%s", err, out)
	}
}
