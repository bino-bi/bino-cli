//go:build integration

package cli

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// projectFiles reads all files of a project.
func projectFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		out[path] = string(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// tempDirs gives the server and its children a temporary folder of their own,
// and returns what is left in it of the runs.
func tempDirs(t *testing.T) func() []string {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	return func() []string {
		left, err := filepath.Glob(filepath.Join(tmp, "bino-mcp-*"))
		if err != nil {
			t.Fatal(err)
		}
		return left
	}
}

type drafted struct {
	Success     bool
	Artefact    string
	Pages       []struct{ Name string }
	Diagnostics []struct {
		File, Message string
		Line          int
	}
}

func TestRenderDraft(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	left := tempDirs(t)
	cs := reviewClient(t, dir)
	report := readReport(t, dir)
	before := projectFiles(t, dir)

	picture := func(content string) []byte {
		t.Helper()
		var out drafted
		res := callReview(t, cs, "render_draft", map[string]any{"page": "sample-page", "files": []map[string]any{{"path": "report.yaml", "content": content}}}, &out)
		if !out.Success || len(out.Pages) != 1 || out.Pages[0].Name != "sample-page" || len(res.Content) != 2 {
			t.Fatalf("got %+v with %d parts", out, len(res.Content))
		}
		if text := res.Content[0].(*mcpsdk.TextContent).Text; strings.Contains(text, "bino-mcp-") {
			t.Errorf("a path that is gone: %s", text)
		}
		return res.Content[1].(*mcpsdk.ImageContent).Data
	}
	if string(picture(report)) == string(picture(strings.Replace(report, "Revenue by Region", "Quite another title", 1))) {
		t.Error("the new title is not in the picture")
	}

	var out drafted
	broken := strings.Replace(report, "pageLayout: 2x2", "pageLayout: 77x2", 1)
	callReview(t, cs, "render_draft", map[string]any{"files": []map[string]any{{"path": "report.yaml", "content": broken}}}, &out)
	if out.Success || len(out.Diagnostics) == 0 || !strings.Contains(out.Diagnostics[0].Message, "pageLayout") {
		t.Errorf("got %+v", out)
	}
	if d := out.Diagnostics; len(d) > 0 && (d[0].File != "report.yaml" || d[0].Line == 0) {
		t.Errorf("no place: %+v", d)
	}
	for _, d := range out.Diagnostics {
		if strings.Contains(d.File+d.Message, "bino-mcp-") || filepath.IsAbs(d.File) {
			t.Errorf("a path that is gone: %+v", d)
		}
	}
	renamed := strings.Replace(report, "name: sample-report", "name: renamed", 1)
	if renamed == report {
		t.Fatal("no artefact to rename")
	}
	out = drafted{}
	callReview(t, cs, "render_draft", map[string]any{"files": []map[string]any{{"path": "report.yaml", "content": renamed}}}, &out)
	if !out.Success || out.Artefact != "renamed" {
		t.Errorf("got %+v", out)
	}
	out = drafted{}
	callReview(t, cs, "render_draft", map[string]any{"files": []map[string]any{{"path": "report.yaml", "content": "kind: ["}}}, &out)
	if out.Success || len(out.Diagnostics) != 1 || out.Diagnostics[0].File != "report.yaml" {
		t.Errorf("got %+v", out)
	}
	twice := strings.Replace(report, "name: sample-report", "name: sample-report\n  name: sample-report", 1)
	out = drafted{}
	callReview(t, cs, "render_draft", map[string]any{"files": []map[string]any{{"path": "report.yaml", "content": twice}}}, &out)
	if out.Success || len(out.Diagnostics) == 0 || out.Diagnostics[0].File != "report.yaml" || strings.Contains(out.Diagnostics[0].Message, "bino-mcp-") {
		t.Errorf("a key that is there twice: %+v", out)
	}
	variable := strings.Replace(report, "name: sample-report", "name: ${BINO_TEST_UNSET:sample-report}", 1)
	out = drafted{}
	callReview(t, cs, "render_draft", map[string]any{"files": []map[string]any{
		{"path": "report.yaml", "content": variable}, {"path": "node_modules/x.yaml", "content": renamed},
	}}, &out)
	if !out.Success || out.Artefact != "sample-report" {
		t.Errorf("a name with a variable, and a file in an ignored folder: %+v", out)
	}
	draft := []map[string]any{{"path": "report.yaml", "content": report}}

	// the name and the ignored folders come from the project, as in a build
	toml := filepath.Join(dir, "bino.toml")
	config, err := os.ReadFile(toml)
	if err != nil {
		t.Fatal(err)
	}
	ignore := filepath.Join(dir, ".bnignore")
	if err := os.WriteFile(toml, []byte(string(config)+"\n[build.env]\nBINO_TEST_UNSET = \"from-toml\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ignore, []byte("drafts/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out = drafted{}
	callReview(t, cs, "render_draft", map[string]any{"files": []map[string]any{
		{"path": "report.yaml", "content": variable}, {"path": "drafts/x.yaml", "content": renamed},
	}}, &out)
	if !out.Success || out.Artefact != "from-toml" {
		t.Errorf("a name from bino.toml, and a file .bnignore excludes: %+v", out)
	}
	// the same for a report the draft does not touch, with rules of the draft
	file := filepath.Join(dir, "report.yaml")
	if err := os.WriteFile(file, []byte(variable), 0o600); err != nil {
		t.Fatal(err)
	}
	out = drafted{}
	callReview(t, cs, "render_draft", map[string]any{"files": []map[string]any{
		{"path": ".bnignore", "content": "old/\n"}, {"path": "old/x.yaml", "content": renamed},
	}}, &out)
	if !out.Success || out.Artefact != "from-toml" {
		t.Errorf("a report that is not in the draft: %+v", out)
	}
	if err := os.WriteFile(file, []byte(report), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(toml, config, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(ignore); err != nil {
		t.Fatal(err)
	}
	out = drafted{}
	callReview(t, cs, "render_draft", map[string]any{"artefact": "sample-report", "page": "second-page", "files": draft}, &out)
	if !out.Success || out.Artefact != "sample-report" || len(out.Pages) != 1 || out.Pages[0].Name != "second-page" {
		t.Errorf("got %+v", out)
	}
	if why := refused(t, cs, "render_draft", map[string]any{"artefact": "sample-report", "page": "nope", "files": draft}); !strings.Contains(why, "second-page") {
		t.Errorf("got %s", why)
	}
	out = drafted{}
	callReview(t, cs, "render_draft", map[string]any{"artefact": "nope", "page": "second-page", "files": draft}, &out)
	if out.Success {
		t.Errorf("a report that is not there: %+v", out)
	}
	for path, why := range map[string]string{"bino.toml": "bino.toml", "../x.yaml": "inside the project root"} {
		args := map[string]any{"files": []map[string]any{{"path": path, "content": "x"}}}
		res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: "render_draft", Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		if text := res.Content[0].(*mcpsdk.TextContent).Text; !strings.Contains(text, why) {
			t.Errorf("%s: %s", path, text)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()
	if _, err := cs.CallTool(ctx, &mcpsdk.CallToolParams{Name: "render_draft", Arguments: map[string]any{"files": []map[string]any{{"path": "report.yaml", "content": report}}}}); err == nil {
		t.Error("the call was not canceled")
	}
	for range 100 {
		if len(left()) == 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if dirs := left(); len(dirs) != 0 {
		t.Errorf("left: %v", dirs)
	}
	after := projectFiles(t, dir)
	for path, content := range before {
		if after[path] != content {
			t.Errorf("%s changed", path)
		}
	}
	if len(after) != len(before) {
		t.Errorf("%d files, before %d", len(after), len(before))
	}
}

func TestVerifyNumbersTool(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	left := tempDirs(t)
	cs := reviewClient(t, dir)
	var out struct {
		Artefact, Result string
		Checked          int
		TotalDifferences int
	}
	callReview(t, cs, "verify_numbers", nil, &out)
	if out.Checked == 0 || out.TotalDifferences != 0 || !strings.HasPrefix(out.Result, "All ") {
		t.Errorf("got %+v", out)
	}
	all := out.Checked
	callReview(t, cs, "verify_numbers", map[string]any{"component": "revenue_table"}, &out)
	if out.Checked == 0 || out.Checked >= all {
		t.Errorf("got %+v of %d", out, all)
	}
	if why := refused(t, cs, "verify_numbers", map[string]any{"component": "nope"}); !strings.Contains(why, "Table/revenue_table") {
		t.Errorf("got %s", why)
	}
	if dirs := left(); len(dirs) != 0 {
		t.Errorf("left: %v", dirs)
	}
	if _, err := os.Stat(filepath.Join(dir, "dist")); err == nil {
		t.Error("dist was written")
	}
}

func TestLintProjectTool(t *testing.T) {
	dir := reviewProject(t)
	left := tempDirs(t)
	cs := reviewClient(t, dir)
	report := strings.Replace(readReport(t, dir), "FROM revenue_data,", "FROM no_such_table,", 1)
	report += "---\napiVersion: bino.bi/v1alpha1\nkind: Annotation\nmetadata: {name: lost}\nspec: {target: {kind: Table, name: no_such_component}}\n"
	if err := os.WriteFile(filepath.Join(dir, "report.yaml"), []byte(report), 0o600); err != nil {
		t.Fatal(err)
	}
	type linted struct {
		Total    int
		Counts   map[string]int
		Findings []struct {
			Rule, Severity, File, Message string
			Line                          int
		}
	}
	has := func(out linted, severity, text string) bool {
		for _, f := range out.Findings {
			if strings.Contains(f.Message, text) && f.File == "report.yaml" && f.Rule != "" && f.Severity == severity {
				return true
			}
		}
		return false
	}
	var out linted
	callReview(t, cs, "lint_project", nil, &out)
	if !has(out, "error", "no_such_component") || out.Counts["error"] == 0 || has(out, "error", "no_such_table") {
		t.Errorf("got %+v", out)
	}
	out = linted{}
	callReview(t, cs, "lint_project", map[string]any{"with_data": true}, &out)
	if !has(out, "error", "no_such_table") {
		t.Errorf("got %+v", out)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.yaml"), []byte(strings.Replace(report, "pageLayout: 2x2", "pageLayout: 77x2", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	out = linted{}
	callReview(t, cs, "lint_project", nil, &out)
	if !has(out, "error", "split-horizontal") {
		t.Errorf("a page that cannot be built: %+v", out)
	}
	if dirs := left(); len(dirs) != 0 {
		t.Errorf("left: %v", dirs)
	}
}

func TestDiffBuildsTool(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	cs := reviewClient(t, dir)
	if why := refused(t, cs, "diff_builds", nil); !strings.Contains(why, "review_report before the change") {
		t.Errorf("got %s", why)
	}
	var first struct{ Review string }
	callReview(t, cs, "review_report", nil, &first)

	type diffed struct {
		Base  string
		Same  bool
		Pages []struct {
			Page, Change string
			Components   []string
		}
		Numbers []struct {
			Component, Before, After string
			Point                    struct{ Category, Scenario string }
		}
	}
	var out diffed
	callReview(t, cs, "diff_builds", nil, &out)
	if !out.Same || out.Base != first.Review {
		t.Errorf("without a change: %+v", out)
	}
	report := strings.Replace(readReport(t, dir), "        dataset: revenue_by_region\n        scenarios: [ac1, pp1]", "        dataset: changed\n        scenarios: [ac1, pp1]", 1) + `---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: changed}
spec:
  query: SELECT * REPLACE (CASE WHEN category = 'DACH' THEN 9000 ELSE ac1 END AS ac1) FROM revenue_data ORDER BY categoryIndex
  dependencies: [revenue_data]
`
	if err := os.WriteFile(filepath.Join(dir, "report.yaml"), []byte(report), 0o600); err != nil {
		t.Fatal(err)
	}
	out = diffed{}
	callReview(t, cs, "diff_builds", map[string]any{"base": first.Review}, &out)
	if out.Same || len(out.Pages) != 1 || out.Pages[0].Page != "second-page" || strings.Join(out.Pages[0].Components, ",") != "Table/revenue_table" {
		t.Errorf("got %+v", out.Pages)
	}
	found := false
	for _, n := range out.Numbers {
		if n.Component != "Table/revenue_table" {
			t.Errorf("another component changed: %+v", n)
		}
		found = found || (n.Point.Category == "DACH" && n.Point.Scenario == "ac1" && n.Before != n.After && n.Before != "" && n.After != "")
	}
	if !found {
		t.Errorf("numbers %+v", out.Numbers)
	}
	if kept, err := filepath.Glob(filepath.Join(dir, ".bino", "review", "*")); err != nil || len(kept) != 1 {
		t.Errorf("kept %v, %v", kept, err)
	}
}
