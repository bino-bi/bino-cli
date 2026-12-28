//go:build integration

package cli

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/mcp"
)

type annotated struct {
	Name, File, Content, BaseSHA256 string
	Written, NewFile, DeleteFile    bool
	Drawn                           *bool
	Pages, Messages                 []string
}

func target(kind, name string, point map[string]any) map[string]any {
	t := map[string]any{"kind": kind, "name": name}
	if point != nil {
		t["point"] = point
	}
	return t
}

// refused calls a tool that must fail and returns why.
func refused(t *testing.T, cs *mcpsdk.ClientSession, name string, args map[string]any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	text := res.Content[0].(*mcpsdk.TextContent).Text
	if !res.IsError {
		t.Fatalf("%s %v was not refused: %s", name, args, text)
	}
	return text
}

func readReport(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "report.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestAnnotateDrawsTheMark(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	cs := reviewClient(t, dir)
	before := readReport(t, dir)

	panel := target("SmallMultiple", "sites", map[string]any{"date": "2026-03-01", "scenario": "ac1"})
	panel["panel"] = "DACH"
	for _, tt := range []struct {
		name, page string
		args       map[string]any
	}{
		{"revenue_chart_note", "sample-page", map[string]any{"target": target("ChartStructure", "revenue_chart", map[string]any{"category": "DACH", "scenario": "ac1"}), "text": "won a client"}},
		{"revenue_table_note", "second-page", map[string]any{"target": target("Table", "revenue_table", map[string]any{"category": "Nordics", "scenario": "pp1"}), "mark": "frame"}},
		{"sites_note", "second-page", map[string]any{"target": panel}},
		{"revenue_chart_note_2", "sample-page", map[string]any{"target": target("ChartStructure", "revenue_chart", map[string]any{"category": "DACH", "scenario": "ac1"}),
			"to": target("ChartStructure", "revenue_chart", map[string]any{"category": "Nordics", "scenario": "ac1"}), "mark": "difference"}},
	} {
		tt.args["action"] = "create"
		var out annotated
		callReview(t, cs, "annotate", tt.args, &out)
		if out.Name != tt.name || out.File != "report.yaml" || !out.Written || out.Drawn == nil || !*out.Drawn || len(out.Pages) != 1 || out.Pages[0] != tt.page {
			t.Errorf("got %+v, want %s on %s", out, tt.name, tt.page)
		}
		if note := strings.Join(out.Messages, " "); strings.Contains(note, "AnnotationList") != (tt.args["text"] != nil) {
			t.Errorf("%s: messages %q", tt.name, out.Messages)
		}
	}
	after := readReport(t, dir)
	if !strings.HasPrefix(after, before) || strings.Count(after, "kind: Annotation\n") != 4 {
		t.Errorf("report.yaml:\n%s", strings.TrimPrefix(after, before))
	}

	// deleting them again gives the file of before, byte for byte
	for _, name := range []string{"revenue_table_note", "revenue_chart_note_2", "revenue_chart_note", "sites_note"} {
		callReview(t, cs, "annotate", map[string]any{"action": "delete", "name": name}, &annotated{})
	}
	if got := readReport(t, dir); got != before {
		t.Errorf("after delete:\n%q\nwant\n%q", got[max(0, len(got)-200):], before[len(before)-200:])
	}
	if left, err := filepath.Glob(filepath.Join(dir, ".bino", "review", "*")); err != nil || len(left) != 0 {
		t.Errorf("renders left: %v %v", left, err)
	}
}

func TestAnnotateRefusesAPoint(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	cs := reviewClient(t, dir)
	before := readReport(t, dir)
	for name, tt := range map[string]struct {
		target map[string]any
		want   []string
	}{
		"not in the data": {target("Table", "revenue_table", map[string]any{"category": "Spain", "scenario": "ac1"}), []string{"Spain", `{"category":"DACH","scenario":"ac1"}`}},
		"fits two":        {target("ChartStructure", "revenue_chart", map[string]any{"scenario": "ac1"}), []string{`"category":"DACH"`, `"category":"Nordics"`}},
		"not shown":       {target("Table", "revenue_table", map[string]any{"category": "DACH", "scenario": "ac1", "part": "label"}), []string{"revenue_table"}},
		"no panel":        {target("SmallMultiple", "sites", map[string]any{"date": "2026-03-01", "scenario": "ac1"}), []string{`Panels: "DACH", "Nordics"`}},
		"no component":    {target("Table", "nope", nil), []string{"nope"}},
	} {
		got := refused(t, cs, "annotate", map[string]any{"action": "create", "target": tt.target})
		t.Logf("%s: %s", name, got)
		for _, want := range tt.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: %q misses %q", name, got, want)
			}
		}
		if readReport(t, dir) != before {
			t.Fatalf("%s: the file changed", name)
		}
	}
}

// A hosted server runs plan_annotation on a tree it mounts read-only and
// writes the file itself: it must get what annotate writes.
func TestPlanAnnotationOnAReadOnlyTree(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	before := readReport(t, dir)
	args := map[string]any{
		"action": "create", "mark": "frame", "title": "Why: \"so\" #low", "text": "line one\nline two",
		"target": target("Table", "revenue_table", map[string]any{"category": "Nordics", "scenario": "pp1"}),
	}
	mode := func(d, f os.FileMode) {
		if err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() {
				return os.Chmod(p, d)
			}
			return os.Chmod(p, f)
		}); err != nil {
			t.Fatal(err)
		}
	}

	project := newLazyProject(context.Background(), logx.Nop(), dir)
	t.Cleanup(project.close)
	deps := newStandaloneDeps(project, false)
	deps.ReadOnly = true
	ct, st := mcpsdk.NewInMemoryTransports()
	ss, err := mcp.NewServer(deps).Connect(context.Background(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	ro, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "v0"}, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ro.Close() })
	mode(0o500, 0o400)
	t.Cleanup(func() { mode(0o700, 0o600) })
	var plan annotated
	callReview(t, ro, "plan_annotation", args, &plan)
	mode(0o700, 0o600)
	if plan.File != "report.yaml" || plan.NewFile || plan.BaseSHA256 != contentSHA256(before) || readReport(t, dir) != before {
		t.Fatalf("plan %+v", plan)
	}

	cs := reviewClient(t, dir)
	var dry annotated
	dryArgs := map[string]any{"dry_run": true}
	for k, v := range args {
		dryArgs[k] = v
	}
	callReview(t, cs, "annotate", dryArgs, &dry)
	if dry.Written || dry.Name != plan.Name || readReport(t, dir) != before {
		t.Fatalf("dry run %+v", dry)
	}
	args["skip_render"] = true
	var out annotated
	callReview(t, cs, "annotate", args, &out)
	if got := readReport(t, dir); got != plan.Content || out.Drawn != nil {
		t.Errorf("annotate wrote\n%s\nthe plan has\n%s", got, plan.Content)
	}
}
