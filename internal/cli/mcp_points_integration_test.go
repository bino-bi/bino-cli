//go:build integration

package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/mcp"
	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/reviewmap"
	"bino.bi/bino/internal/schema"
)

// reviewProjectYAML has the point kinds on the second page: an offset that is
// wrong shows only there.
const reviewProjectYAML = statelessSampleYAML + `---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: by_month
spec:
  query: |
    SELECT category, categoryIndex, make_date(2026, m, 1) AS date, ac1 * m AS ac1, pp1 * m AS pp1
    FROM revenue_data, range(1, 4) AS r(m)
  dependencies: [revenue_data]
---
apiVersion: bino.bi/v1alpha1
kind: ChartTime
metadata:
  name: trend
spec:
  dataset: by_month
  scenarios: [ac1]
  dateInterval: month
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: second-page
spec:
  pageLayout: 2x2
  children:
    - kind: Table
      metadata:
        name: revenue_table
      spec:
        dataset: revenue_by_region
        scenarios: [ac1, pp1]
        variances: [dac1_pp1_pos]
    - kind: ChartTime
      ref: trend
    - kind: SmallMultiple
      metadata:
        name: sites
      spec:
        dataset: by_month
        scale: "0.6"
        unitScaling: 0.001
        base:
          kind: ChartTime
          ref: trend
        panels:
          by: category
        columns: 2
    - kind: Text
      spec:
        value: no name
`

// reviewProject writes the sample as a project with both pages in the report.
func reviewProject(t *testing.T) string {
	t.Helper()
	t.Setenv("BINO_DISABLE_UPDATE_CHECK", "1")
	dir := t.TempDir()
	yaml := strings.Replace(reviewProjectYAML, "    - sample-page\n---", "    - sample-page\n    - second-page\n---", 1)
	for name, content := range map[string]string{"bino.toml": "report-id = \"6f1d3c0e-6a57-4f0c-9b1c-2f3f7f0a1b11\"\n", "report.yaml": yaml} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// reviewClient is a client of a standalone server over a project.
func reviewClient(t *testing.T, dir string) *mcpsdk.ClientSession {
	t.Helper()
	ctx := context.Background()
	project := newLazyProject(ctx, logx.Nop(), dir)
	t.Cleanup(project.close)
	ct, st := mcpsdk.NewInMemoryTransports()
	ss, err := mcp.NewServer(newStandaloneDeps(project, false)).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "v0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func callReview(t *testing.T, cs *mcpsdk.ClientSession, name string, args map[string]any, out any) *mcpsdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		t.Fatalf("%s %v: %s", name, args, res.Content[0].(*mcpsdk.TextContent).Text)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		t.Fatal(err)
	}
	return res
}

type listedPoints struct {
	Kind, Name, File string
	Pages            []string
	Points           []struct {
		Panel     string
		Point     schema.AnnotationPoint
		Ambiguous bool
	}
}

// Every point list_points names, that is not ambiguous, draws a mark.
func TestListPointsAreAnnotationTargets(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	cs := reviewClient(t, dir)

	var doc strings.Builder
	count := 0
	for ref, want := range map[string]schema.AnnotationPoint{
		"ChartStructure/revenue_chart": {Category: "DACH", Scenario: "ac1"},
		"revenue_table":                {Category: "Nordics", Scenario: "pp1"},
		"Table/revenue_table":          {Category: "DACH"},
		"ChartTime/trend":              {Date: "2026-02-01", Scenario: "ac1"},
		"SmallMultiple/sites":          {Date: "2026-03-01", Scenario: "ac1"},
	} {
		var got listedPoints
		callReview(t, cs, "list_points", map[string]any{"component": ref}, &got)
		found := false
		for _, p := range got.Points {
			found = found || p.Point == want
			if (got.Kind == "SmallMultiple") != (p.Panel != "") {
				t.Errorf("%s: panel %q", ref, p.Panel)
			}
			if p.Ambiguous {
				continue
			}
			target, err := json.Marshal(schema.AnnotationTarget{Kind: got.Kind, Name: got.Name, Panel: p.Panel, Point: &p.Point})
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&doc, "---\napiVersion: bino.bi/v1alpha1\nkind: Annotation\nmetadata:\n  name: note_%d\nspec:\n  target: %s\n", count, target)
			count++
		}
		if !found || got.File != "report.yaml" || len(got.Pages) != 1 {
			t.Errorf("%s: no point %+v, or a wrong place: %+v", ref, want, got)
		}
	}
	if count < 20 {
		t.Fatalf("only %d points", count)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.yaml"), []byte(doc.String()), 0o600); err != nil {
		t.Fatal(err)
	}

	log := buildReview(t, dir)
	for _, w := range log.Warnings {
		if strings.Contains(w, "annotation-") {
			t.Errorf("warning: %s", w)
		}
	}
	drawn := map[string]bool{}
	for _, shot := range log.Screenshots {
		m, err := reviewmap.Read(shot.ReviewMap)
		if err != nil {
			t.Fatal(err)
		}
		for _, mark := range m.Marks {
			if mark.Box != nil && mark.File == "notes.yaml" && mark.Line > 0 {
				drawn[mark.Name] = true
			}
		}
	}
	for i := range count {
		if !drawn[fmt.Sprintf("note_%d", i)] {
			t.Errorf("note_%d is not drawn", i)
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "dist")); !os.IsNotExist(err) {
		t.Errorf("list_points wrote to dist: %v", err)
	}
}

// buildReview runs a build with a review map and returns its log.
func buildReview(t *testing.T, dir string, extra ...string) *buildlog.JSONBuildLog {
	t.Helper()
	return buildShot(t, dir, append([]string{"--screenshot", "ReportArtefact/sample-report", "--review-map"}, extra...)...)
}

func buildShot(t *testing.T, dir string, extra ...string) *buildlog.JSONBuildLog {
	t.Helper()
	out := t.TempDir()
	if i := slices.Index(extra, "--out-dir"); i >= 0 {
		out = extra[i+1]
	}
	args := append([]string{"build", "--work-dir", dir, "--out-dir", out, "--build-log-format", "json"}, extra...)
	app := New()
	app.root.SetArgs(args)
	app.root.SetOut(&strings.Builder{})
	app.root.SetErr(&strings.Builder{})
	if err := app.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
	logs, err := filepath.Glob(filepath.Join(out, "bino-build-*.json"))
	if err != nil || len(logs) == 0 {
		t.Fatalf("build logs %v: %v", logs, err)
	}
	raw, err := os.ReadFile(logs[0])
	if err != nil {
		t.Fatal(err)
	}
	var log buildlog.JSONBuildLog
	if err := json.Unmarshal(raw, &log); err != nil {
		t.Fatal(err)
	}
	return &log
}

func TestReviewMapFile(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	log := buildReview(t, dir, "--layout-state", "--screenshot-scale", "2")
	if len(log.Screenshots) != 2 {
		t.Fatalf("got %d pages", len(log.Screenshots))
	}
	shot := log.Screenshots[1]
	raw, err := os.ReadFile(shot.ReviewMap)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), dir) || strings.Contains(string(raw), filepath.Dir(shot.Path)) {
		t.Error("the map holds an absolute path")
	}
	m, err := reviewmap.Read(shot.ReviewMap)
	if err != nil {
		t.Fatal(err)
	}
	if m.Page != "second-page" || m.Scale != 2 || int(m.Width*m.Scale) != shot.Width || int(m.Height*m.Scale) != shot.Height {
		t.Errorf("map of %s is %gx%g at %g, the image %dx%d", m.Page, m.Width, m.Height, m.Scale, shot.Width, shot.Height)
	}
	unnamed := false
	for _, c := range m.Components {
		unnamed = unnamed || (c.Kind == "Text" && c.Name == "" && c.File == "report.yaml" && c.Line > 0)
	}
	if !unnamed {
		t.Error("the Text without a name is missing")
	}
	for _, a := range m.Areas {
		c := m.Components[a.Component].Box
		x, y := a.Box[0]+a.Box[2]/2, a.Box[1]+a.Box[3]/2
		if x < c[0]-1 || y < c[1]-1 || x > c[0]+c[2]+1 || y > c[1]+c[3]+1 {
			t.Errorf("%+v is outside of %+v", a, m.Components[a.Component])
		}
	}

	// the layout state does not know about the map
	layout, err := os.ReadFile(shot.LayoutState)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(layout), `"elements"`) {
		t.Error("the layout state has full detail")
	}
}

// An engine without data points gives whole components and says why.
func TestReviewMapOldEngine(t *testing.T) {
	requireRenderStack(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	const old = "v1.0.0-next.28"
	if _, err := os.Stat(filepath.Join(home, ".bino", "cdn", "bn-template-engine", old)); err != nil {
		t.Skipf("engine %s is not installed", old)
	}
	dir := reviewProject(t)
	toml := filepath.Join(dir, "bino.toml")
	if err := os.WriteFile(toml, []byte("report-id = \"6f1d3c0e-6a57-4f0c-9b1c-2f3f7f0a1b11\"\nengine-version = \""+old+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// the SmallMultiple needs a newer engine
	if err := os.WriteFile(filepath.Join(dir, "report.yaml"), []byte(statelessSampleYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	log := buildReview(t, dir)
	m, err := reviewmap.Read(log.Screenshots[0].ReviewMap)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Components) == 0 || len(m.Areas) != 0 || !strings.Contains(m.Note, old) {
		t.Errorf("got %d components, %d areas, note %q", len(m.Components), len(m.Areas), m.Note)
	}
}

// Reviews do not pile up, list_points leaves none and takes none away, and
// nothing else in the project changes.
func TestReviewRendersKept(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	reviews := filepath.Join(dir, ".bino", "review")
	for i := range 7 {
		if err := os.MkdirAll(filepath.Join(reviews, fmt.Sprintf("r20250101-00000%d-00000000", i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cs := reviewClient(t, dir)
	left := func() int {
		entries, err := os.ReadDir(reviews)
		if err != nil {
			t.Fatal(err)
		}
		return len(entries)
	}
	callReview(t, cs, "list_points", map[string]any{"component": "trend"}, &listedPoints{})
	if n := left(); n != 7 {
		t.Errorf("list_points: %d renders are left", n)
	}
	callReview(t, cs, "review_report", nil, &struct{}{})
	if n := left(); n != 5 {
		t.Errorf("review_report: %d renders are left", n)
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if !d.IsDir() && !strings.HasPrefix(rel, ".bino") && rel != "bino.toml" && rel != "report.yaml" {
			t.Errorf("unexpected file %s", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A row that its cell cuts off is no target, and does not lie over what is
// below the cell or use up the space of the components after it.
func TestReviewMapLeavesOutCutOffRows(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	yaml := strings.Replace(statelessSampleYAML, "    - sample-page\n---", "    - long-page\n---", 1) + `---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: many_rows
spec:
  query: |
    SELECT 'R' || lpad(i::VARCHAR, 4, '0') AS category, i AS categoryIndex, i AS ac1 FROM range(1, 3001) AS r(i)
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: long-page
spec:
  pageLayout: split-horizontal
  children:
    - kind: Table
      metadata:
        name: long
      spec:
        dataset: many_rows
        scenarios: [ac1]
    - kind: ChartStructure
      metadata:
        name: below
      spec:
        dataset: revenue_by_region
        scenarios: [ac1]
`
	if err := os.WriteFile(filepath.Join(dir, "report.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := reviewmap.Read(buildReview(t, dir).Screenshots[0].ReviewMap)
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, a := range m.Areas {
		c := m.Components[a.Component]
		count[c.Name]++
		if y := a.Box[1] + a.Box[3]/2; y > c.Box[1]+c.Box[3] {
			t.Fatalf("%+v of %s is cut off", a, c.Name)
		}
	}
	if m.OmittedAreas != 0 || count["below"] == 0 || count["long"] == 0 || count["long"] > 300 {
		t.Errorf("areas %v, %d omitted", count, m.OmittedAreas)
	}
}

// The image of one component has the marks that lie on it, and only those.
func TestReviewMapOfComponent(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	notes := `apiVersion: bino.bi/v1alpha1
kind: Annotation
metadata: {name: on_table}
spec:
  target: {kind: Table, name: revenue_table, point: {category: DACH, scenario: ac1}}
---
apiVersion: bino.bi/v1alpha1
kind: Annotation
metadata: {name: on_trend}
spec:
  target: {kind: ChartTime, name: trend, point: {date: "2026-02-01", scenario: ac1}}
`
	if err := os.WriteFile(filepath.Join(dir, "notes.yaml"), []byte(notes), 0o600); err != nil {
		t.Fatal(err)
	}
	shot := buildShot(t, dir, "--screenshot", "Table/revenue_table", "--review-map").Screenshots[0]
	m, err := reviewmap.Read(shot.ReviewMap)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Marks) != 1 || m.Marks[0].Name != "on_table" || m.Marks[0].Box == nil {
		t.Errorf("marks %+v", m.Marks)
	}
	if len(m.Areas) == 0 {
		t.Error("no areas")
	}
}

// A build without the flag does not leave the map of an older image behind.
func TestReviewMapNotStale(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	out := t.TempDir()
	args := []string{"--screenshot", "LayoutPage/sample-page", "--out-dir", out}
	buildShot(t, dir, append([]string{"--review-map"}, args...)...)
	maps, _ := filepath.Glob(filepath.Join(out, "screenshots", "*"+reviewmap.Suffix))
	if len(maps) != 1 {
		t.Fatalf("maps %v", maps)
	}
	buildShot(t, dir, args...)
	if maps, _ = filepath.Glob(filepath.Join(out, "screenshots", "*"+reviewmap.Suffix)); len(maps) != 0 {
		t.Errorf("still there: %v", maps)
	}
}

// A page with params, the image of one component and a card that cuts off a
// child: the map names what was rendered, and only what can be seen.
func TestReviewMapNamesWhatIsRendered(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	yaml := strings.Replace(statelessSampleYAML, "    - sample-page\n---", "    - page: par\n      params: {C: x1}\n---", 1) + `---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: par
  params:
    - name: C
spec:
  pageLayout: split-horizontal
  children:
    - kind: Table
      metadata:
        name: u
      spec:
        dataset: revenue_by_region
        scenarios: [pp1]
    - kind: LayoutCard
      metadata:
        name: card
      spec:
        cardLayout: split-horizontal
        cardFitToContent: true
        children:
          - kind: Table
            metadata:
              name: long
            spec:
              dataset: many_rows
              scenarios: [ac1]
          - kind: Table
            metadata:
              name: unseen
            spec:
              dataset: revenue_by_region
              scenarios: [ac1]
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: many_rows
spec:
  query: SELECT 'R' || i AS category, i AS categoryIndex, i AS ac1 FROM range(1, 81) AS r(i)
`
	other := `apiVersion: bino.bi/v1alpha1
kind: Table
metadata:
  name: u
spec:
  dataset: revenue_by_region
  scenarios: [ac1]
`
	for name, content := range map[string]string{"report.yaml": yaml, "other.yaml": other} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, ref := range []string{"ReportArtefact/sample-report", "Table/u"} {
		m, err := reviewmap.Read(buildShot(t, dir, "--screenshot", ref, "--review-map").Screenshots[0].ReviewMap)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, c := range m.Components {
			if c.Name == "u" {
				found = true
				if c.File != "report.yaml" {
					t.Errorf("%s: u is in %s:%d", ref, c.File, c.Line)
				}
			}
			if c.Name == "unseen" {
				t.Errorf("%s: a component below the edge is listed: %+v", ref, c)
			}
			if c.Box[1]+c.Box[3] > m.Height+1 {
				t.Errorf("%s: %+v ends below the image", ref, c)
			}
		}
		if !found {
			t.Errorf("%s: no u in %+v", ref, m.Components)
		}
	}
}

// The row the engine sums the others up in is no target, and looking at points
// hands nothing on.
func TestListPointsRestRowAndHook(t *testing.T) {
	requireRenderStack(t)
	dir := reviewProject(t)
	for name, change := range map[string][2]string{
		"report.yaml": {"        variances: [dac1_pp1_pos]\n", "        variances: [dac1_pp1_pos]\n        limit: 1\n"},
		"bino.toml":   {"\n", "\n\n[build.hooks]\npre-build = [\"touch pre\"]\npost-build = [\"touch post\"]\n"},
	} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.Replace(string(raw), change[0], change[1], 1)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var got listedPoints
	callReview(t, reviewClient(t, dir), "list_points", map[string]any{"component": "revenue_table"}, &got)
	rest, others := 0, 0
	for _, p := range got.Points {
		if p.Point.Category == "REST" {
			rest++
			if !p.Ambiguous {
				t.Errorf("%+v is offered as a target", p.Point)
			}
		} else if !p.Ambiguous {
			others++
		}
	}
	if rest == 0 || others == 0 {
		t.Errorf("%d REST points, %d others", rest, others)
	}
	if _, err := os.Stat(filepath.Join(dir, "pre")); err != nil {
		t.Error("the pre-build hook did not run")
	}
	if _, err := os.Stat(filepath.Join(dir, "post")); err == nil {
		t.Error("the post-build hook ran")
	}
}
