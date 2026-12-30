package cli

import (
	"fmt"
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
		{"wrong default", lintLiveParam(`{name: YEAR, type: number, default: all}`), `wrong default on route "/": param "YEAR" value "all" is not a valid number`},
		{"wrong range default", lintLiveParam(`{name: PRICE, type: number_range, default: "10-20"}`), `param "PRICE" value "10-20" is not a valid number`},
		{"default outside the items", lintLiveParam(`{name: R, type: select, default: Europe, options: {items: [{value: EU, label: Europe}]}}`), `param "R" value "Europe" is not a valid option (valid: [EU])`},
		{"wrong default from the environment", lintLiveParam(`{name: DAY, type: date, default: "${LINT_YEAR}-31-12"}`), `param "DAY" value "2024-31-12" is not a valid date`},
		{"unknown DataSet", lintLiveParam(`{name: R, type: select, options: {dataset: region, valueColumn: id}}`), `query param "R" from unknown DataSet "region"`},
		// No route declares REGION here, so it is not set. It is not in the
		// text of the LiveReportArtefact, which is checked still.
		{"reserved path", "    /: {artefact: r}\n    /assets/sales: {artefact: r}\n", `route path "/assets/sales" is reserved`},
		{"unknown ReportArtefact", "    /: {artefact: x}\n", `route "/" references unknown ReportArtefact "x"`},
		{"unknown image in the header", "    /: {artefact: r}\n  shell: {header: '![Logo](asset:logo)'}\n", `shell.header references unknown Asset "logo"`},
		{"image in the header for a build only", "    /: {artefact: r}\n  shell: {header: '![Logo](asset:logo)'}\n---\n" +
			constrained("Asset", "logo", "[mode==build]", "  type: image\n  mediaType: image/png\n  source: {inlineBase64: eA==}"), `shell.header references unknown Asset "logo"`},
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

// TestLintCommand_LiveArtefactUnknownValue has a LiveReportArtefact with values
// that only the server knows. It is checked only when none of them is in a field
// that the check reads.
func TestLintCommand_LiveArtefactUnknownValue(t *testing.T) {
	const (
		serveEnv = "[serve.env]\nLINT_NAME = \"r\"\n"
		wrongAll = `param "DAY" value "all" is not a valid`
	)
	pageParam := withParams(serveValueDoc("LayoutPage", "other", "  children: [{kind: Text, spec: {value: \"${LINT_NAME}\"}}]"), "[{name: LINT_NAME, default: x}]")
	for _, tt := range []struct {
		name, toml, env, routes string
		sameFile, otherFile     string // more documents
		want                    string // the finding, empty for none
	}{
		{name: "query parameter of the same name", routes: lintLiveParam(`{name: LINT_NAME, type: number, default: "${LINT_NAME}"}`) + "        - {name: DAY, type: date, default: \"${LINT_NAME}-01-01\"}\n"},
		{name: "page parameter of the same name", otherFile: pageParam, routes: lintLiveParam(`{name: DAY, type: date, default: "${LINT_NAME}-01-01"}`)},
		{name: "artefact from bino.toml", toml: serveEnv, routes: "    /: {artefact: \"${LINT_NAME:draft}\"}\n"},
		{name: "DataSet from bino.toml", toml: "[serve.env]\nLINT_NAME = \"regions\"\n", routes: lintLiveParam(`{name: R, type: select, options: {dataset: "${LINT_NAME:demo}", valueColumn: id}}`)},
		{name: "path of a route", toml: serveEnv, routes: "    /: {artefact: r}\n    /${LINT_NAME:healthz}: {artefact: r}\n"},
		{name: "part of the YAML", routes: lintLiveParam(`{name: DAY, type: date, default: all}`) + "    ${LINT_NAME}\n    /b: {artefact: r}\n"},

		{name: "name of a DataSet from bino.toml", toml: serveEnv, sameFile: serveValueDoc("DataSet", "regions-${LINT_NAME:x}", "  query: SELECT 'EU' AS id"),
			routes: lintLiveParam(`{name: R, type: select, options: {dataset: regions-r, valueColumn: id}}`)},
		{name: "wrong value from bino.toml", toml: serveEnv, routes: lintLiveParam(`{name: DAY, type: date, default: "${LINT_NAME:2024-01-01}"}`), want: `param "DAY" value "r" is not a valid`},
		{name: "bino.toml and the shell", toml: serveEnv, env: "draft", routes: "    /: {artefact: \"${LINT_NAME:r}\"}\n", want: `unknown ReportArtefact "draft"`},
		{name: "texts and entry params", toml: serveEnv, want: wrongAll, routes: `    /:
      title: Sales ${LINT_NAME}
      layoutPages: [{page: p, params: {X: "${LINT_NAME:x}"}}]
      queryParams:
        - {name: LINT_NAME, type: select, description: "${LINT_NAME}", default: a, options: {items: [{value: a, label: "${LINT_NAME}"}]}}
        - {name: DAY, type: date, default: all}
`},
		{name: "inline default, also open in another document", sameFile: serveValueDoc("DataSet", "open", "  query: SELECT '${LINT_NAME}' AS id"), want: wrongAll,
			routes: lintLiveParam(`{name: DAY, type: number, default: "${LINT_NAME:all}"}`)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LINT_NAME", tt.env)
			if tt.env == "" {
				os.Unsetenv("LINT_NAME")
			}
			files := map[string]string{"all.yaml": lintLiveManifests(tt.routes) + tt.sameFile, "other.yaml": tt.otherFile}
			out, err := runLintCommand(t, writeLintProject(t, "report-id = \"t\"\n"+tt.toml, files))
			if err != nil {
				t.Fatalf("lint: %v\n%s", err, out)
			}
			if tt.want == "" && strings.Contains(out, "live-artefact-invalid") || !strings.Contains(out, tt.want) {
				t.Errorf("want the finding %q, got:\n%s", tt.want, out)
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
	want := fmt.Sprintf(`[live-artefact-invalid] b.yaml #1: multiple LiveReportArtefact documents share metadata.name "live": %s #1 and %s #1`,
		filepath.Join(dir, "a.yaml"), filepath.Join(dir, "b.yaml"))
	if !strings.Contains(out, want) {
		t.Errorf("want %q, got:\n%s", want, out)
	}
}

// The schema allows this entry, but serve cannot read it.
func TestLintCommand_LiveArtefactParseError(t *testing.T) {
	dir := writeLintProject(t, "report-id = \"t\"\n", map[string]string{"all.yaml": lintLiveManifests("    /: {layoutPages: [{page: \"p*\", params: {A: x}}]}\n")})
	out, err := runLintCommand(t, dir)
	if err != nil || !strings.Contains(out, `[live-artefact-invalid] all.yaml #4: parse LiveReportArtefact live: `) {
		t.Errorf("want the finding with its place, got %v\n%s", err, out)
	}
}

// TestLintCommand_LiveArtefactUndeclaredParam has routes that use documents
// with a ${NAME} that nothing declares. The name can still have a value on the
// server, so it is a warning.
func TestLintCommand_LiveArtefactUndeclaredParam(t *testing.T) {
	const (
		declared = "    /: {artefact: r, queryParams: [{name: REGION, optional: true}]}\n"
		usesSet  = "    /: {layoutPages: [table], queryParams: [{name: REGION, optional: true}]}\n"
	)
	table := func(query string) string {
		return serveValueDoc("LayoutPage", "table", "  children: [{kind: Table, spec: {dataset: rows}}]") + serveValueDoc("DataSet", "rows", "  query: "+query)
	}
	filtered := table("SELECT 1 AS ac1 WHERE '${LINT_NAME}' = ''")
	named := serveValueDoc("ReportArtefact", "named", "  filename: n.pdf\n  title: Sales ${LINT_NAME}\n  layoutPages: [p]")
	for _, tt := range []struct {
		name, toml, env, routes, manifests string
		want                               []string // place of each warning
	}{
		{name: "declared", routes: declared + "    /b: {layoutPages: [table], queryParams: [{name: LINT_NAME}]}\n", manifests: filtered},
		{name: "not used", routes: declared, manifests: filtered, want: []string{`all.yaml: a file `}},
		{name: "not used, declared elsewhere", routes: declared + "    /b: {artefact: r, queryParams: [{name: LINT_NAME, optional: true}]}\n", manifests: filtered},
		{name: "inline default", routes: usesSet, manifests: table("SELECT 1 AS ac1 WHERE '${LINT_NAME:x}' = 'x'")},
		{name: "environment", env: "x", routes: usesSet, manifests: filtered},
		{name: "environment of serve in bino.toml", toml: "[serve.env]\nLINT_NAME = \"x\"\n", routes: usesSet, manifests: filtered},
		{name: "disabled", toml: "[lint]\ndisable = [\"live-artefact-undeclared-param\"]\n", routes: usesSet, manifests: filtered},
		{name: "DataSet", routes: usesSet, manifests: filtered, want: []string{`all.yaml #6: route "/" `}},
		{name: "one of two routes", routes: declared + "    /b: {layoutPages: [table]}\n    /c: {layoutPages: [table], queryParams: [{name: LINT_NAME}]}\n",
			manifests: filtered, want: []string{`all.yaml #6: route "/b" `}},
		{name: "two routes", routes: usesSet + "    /b: {layoutPages: [table]}\n", manifests: filtered,
			want: []string{`all.yaml #6: route "/" `, `all.yaml #6: route "/b" `}},
		{name: "entry", routes: "    /: {layoutPages: [{page: text, params: {MSG: \"${LINT_NAME}\"}}], queryParams: [{name: REGION, optional: true}]}\n",
			manifests: withParams(serveValueDoc("LayoutPage", "text", "  children: [{kind: Text, spec: {value: \"${MSG}\"}}]"), "[{name: MSG}]"),
			want:      []string{`all.yaml #4: route "/" `}},
		{name: "comment", routes: declared, manifests: "# ${LINT_NAME}\n", want: []string{`all.yaml: a file `}},
		{name: "default of a query parameter", routes: "    /: {artefact: r, queryParams: [{name: REGION, type: date, default: \"${LINT_NAME}-12-31\"}]}\n",
			want: []string{`all.yaml #4: the queryParams of route "/" `}},
		{name: "label of a query parameter, declared", routes: "    /: {artefact: r, queryParams: [{name: REGION, default: x, label: \"${LINT_NAME}\"}, {name: LINT_NAME, default: x}]}\n",
			want: []string{`all.yaml #4: the queryParams of route "/" `}},
		{name: "title of a route", routes: "    /: {artefact: r, title: \"${LINT_NAME}\", queryParams: [{name: REGION, optional: true}]}\n",
			want: []string{`all.yaml #4: the title of route "/" `}},
		{name: "header of the shell, declared", routes: "    /: {artefact: r, queryParams: [{name: REGION, optional: true}, {name: LINT_NAME, default: x}]}\n  shell: {header: \"${LINT_NAME}\"}\n",
			want: []string{`all.yaml #4: the shell `}},
		{name: "title of the ReportArtefact, declared", routes: "    /: {artefact: named, queryParams: [{name: REGION, optional: true}, {name: LINT_NAME, default: x}]}\n",
			manifests: named, want: []string{`all.yaml #5: the title of route "/" `}},
		{name: "title of the route in its place", routes: "    /: {artefact: named, title: T, queryParams: [{name: REGION, optional: true}, {name: LINT_NAME, default: x}]}\n", manifests: named},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LINT_NAME", tt.env)
			if tt.env == "" {
				os.Unsetenv("LINT_NAME")
			}
			dir := writeLintProject(t, "report-id = \"t\"\n"+tt.toml, map[string]string{"all.yaml": lintLiveManifests(tt.routes) + tt.manifests})
			out, err := runLintCommand(t, dir)
			if err != nil {
				t.Fatalf("the warning must not fail the command on its own: %v\n%s", err, out)
			}
			if len(tt.want) == 0 {
				if !strings.Contains(out, "No lint warnings found") || strings.Contains(out, "bino.toml:") {
					t.Errorf("expected no finding, got:\n%s", out)
				}
				return
			}
			for _, want := range tt.want {
				want = "[live-artefact-undeclared-param] " + want + `of LiveReportArtefact "live" uses ${LINT_NAME}`
				if strings.Count(out, want) != 1 {
					t.Errorf("want one line with %q, got:\n%s", want, out)
				}
			}
			if n := strings.Count(out, "or set the environment variable. A variable that only the server has"); n != len(tt.want) || !strings.Contains(out, fmt.Sprintf("Found %d lint warning(s):", n)) {
				t.Errorf("want %d warning(s) with the ways to give the name a value, got:\n%s", len(tt.want), out)
			}
		})
	}
}

// A document that did not load is missing for the check of a live report, which
// is no mistake of the live report.
func TestLintCommand_LiveArtefactAfterLoadError(t *testing.T) {
	files := map[string]string{
		"all.yaml": lintLiveManifests(lintLiveParam(`{name: R, type: select, options: {dataset: cities, valueColumn: id}}`)+"    /b: {layoutPages: [table]}\n") +
			serveValueDoc("LayoutPage", "table", "  children: [{kind: Table, spec: {dataset: regions}}]"),
		"cities.yaml": strings.TrimPrefix(serveValueDoc("DataSet", "cities", "  query: SELECT 'EU' AS id\n  unknown: 1"), "---\n"),
	}
	out, err := runLintCommand(t, writeLintProject(t, "report-id = \"t\"\n", files))
	if err == nil || !strings.Contains(out, "[schema-validation] cities.yaml") {
		t.Fatalf("want the schema error, got %v\n%s", err, out)
	}
	if strings.Contains(out, "live-artefact-") {
		t.Errorf("want no finding about the live report, got:\n%s", out)
	}

	files["cities.yaml"] = strings.Replace(files["cities.yaml"], "  unknown: 1\n", "", 1)
	out, err = runLintCommand(t, writeLintProject(t, "report-id = \"t\"\n", files))
	if err != nil || !strings.Contains(out, "live-artefact-undeclared-param") {
		t.Errorf("want the warning after the fix, got %v\n%s", err, out)
	}
}

// bino serve does not start when the project loads only without [serve.env].
func TestLintCommand_LiveArtefactLoadErrorFromServeEnv(t *testing.T) {
	const toml = "report-id = \"t\"\n[serve.env]\nLINT_LIMIT = \"all\"\n"
	files := map[string]string{
		"all.yaml":  lintLiveManifests("    /: {artefact: r}\n"),
		"page.yaml": strings.TrimPrefix(serveValueDoc("LayoutPage", "other", "  children:\n    - kind: Table\n      spec:\n        dataset: demo\n        limit: ${LINT_LIMIT:10}"), "---\n"),
	}
	out, err := runLintCommand(t, writeLintProject(t, toml, files))
	if err != nil || !strings.Contains(out, "[live-artefact-invalid] page.yaml") || !strings.Contains(out, "[serve.env]") {
		t.Errorf("want a finding about page.yaml, got %v\n%s", err, out)
	}

	files["all.yaml"] = strings.TrimPrefix(serveValueDoc("LayoutPage", "p", "  children: []"), "---\n")
	out, err = runLintCommand(t, writeLintProject(t, toml, files))
	if err != nil || strings.Contains(out, "live-artefact-") {
		t.Errorf("want no finding without a live report, got %v\n%s", err, out)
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
	if err != nil || strings.Contains(out, "live-artefact-") {
		t.Errorf("expected no finding: %v\n%s", err, out)
	}
}
