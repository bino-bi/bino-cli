package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"bino.bi/bino/internal/engine"
	"bino.bi/bino/internal/mcp"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/schema"
)

const annotateYAML = `# the numbers
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: sales}
spec:
  type: inline
  content:
    - {category: DACH, ac1: 1, pp1: 2}
    - {category: Nordics, ac1: 3, pp1: 4}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: page}
spec:
  children:
    - kind: Table
      metadata: {name: t}
      spec: {dataset: $sales, scenarios: [ac1, pp1]}
---
# keep me
apiVersion: bino.bi/v1alpha1
kind: Annotation
metadata: {name: note}
spec:
  target: {kind: Table, name: t, point: {category: DACH, scenario: ac1}} # why
  mark: difference
  to: {kind: Table, name: t, point: {category: DACH, scenario: pp1}}
  digits: 1
  title: Old
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: r}
spec: {filename: r.pdf, title: R, layoutPages: [page]}
`

func annotateProject(t *testing.T, yaml string) *cliAuthoring {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"bino.toml": "report-id = \"t\"\n", "report.yaml": yaml} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return &cliAuthoring{root: dir}
}

func tablePoint(category string) *schema.AnnotationTarget {
	return &schema.AnnotationTarget{Kind: "Table", Name: "t", Point: &schema.AnnotationPoint{Category: category, Scenario: "ac1"}}
}

func TestPlanAnnotationUpdate(t *testing.T) {
	a := annotateProject(t, annotateYAML)
	ctx := context.Background()

	// another mark reads neither to nor digits, so they go
	plan, err := a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "update", Name: "note", Mark: "marker", Text: "new", Remove: []string{"title"}})
	if err != nil {
		t.Fatal(err)
	}
	if s := plan.Spec; s.To != nil || s.Digits != nil || s.Title != "" || s.Text != "new" || s.Target.Point.Category != "DACH" {
		t.Errorf("spec %+v", s)
	}
	for _, keep := range []string{"# the numbers\n", "# keep me\n", "# why\n", "metadata: {name: r}\n"} {
		if !strings.Contains(plan.Content, keep) {
			t.Errorf("lost %q:\n%s", keep, plan.Content)
		}
	}

	if err := a.ApplyAnnotation(plan); err != nil {
		t.Fatal(err)
	}
	if err := a.ApplyAnnotation(plan); err == nil || !strings.Contains(err.Error(), "changed in the meantime") {
		t.Errorf("a stale plan was written: %v", err)
	}
	if err := a.RevertAnnotation(plan); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(a.root, "report.yaml")); err != nil || string(got) != annotateYAML {
		t.Errorf("not reverted: %v\n%s", err, got)
	}

	for want, in := range map[string]mcp.AnnotationInput{
		"nothing to change":          {Action: "update", Name: "note", Title: "Old"},
		"no field \"color\"":         {Action: "update", Name: "note", Remove: []string{"color"}},
		"set and removed":            {Action: "update", Name: "note", Title: "x", Remove: []string{"title"}},
		"only: note":                 {Action: "update", Name: "nope", Title: "x"},
		"name is required":           {Action: "delete"},
		"no row of the dataset":      {Action: "update", Name: "note", Target: tablePoint("Spain")},
		"target is required":         {Action: "create"},
		"already exists":             {Action: "create", Name: "note", Target: tablePoint("DACH")},
		"action must be":             {Action: "move"},
		"would make the annotation ": {Action: "update", Name: "note", Mark: "circle"},
	} {
		if _, err := a.PlanAnnotation(ctx, in); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: got %v, want %q", in, err, want)
		}
	}
}

func TestPlanAnnotationOnlyInALiveArtefact(t *testing.T) {
	yaml := annotateYAML + `---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: live-page}
spec:
  children:
    - kind: Table
      metadata: {name: live_table}
      spec: {dataset: $sales}
---
apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: live}
spec:
  title: Live
  routes:
    /: {layoutPages: [live-page]}
`
	a := annotateProject(t, yaml)
	_, err := a.PlanAnnotation(context.Background(), mcp.AnnotationInput{
		Action: "create", Target: &schema.AnnotationTarget{Kind: "Table", Name: "live_table"},
	})
	if err == nil || !strings.Contains(err.Error(), "live artefacts never show annotations") {
		t.Errorf("got %v", err)
	}
}

// The files of an installed package are not the project's own.
func TestPlanAnnotationForAPackageComponent(t *testing.T) {
	a := annotateProject(t, strings.Replace(annotateYAML, "    - kind: Table\n", "    - {kind: Text, ref: \"@acme/note\"}\n    - kind: Table\n", 1))
	pkg := filepath.Join(a.root, ".bino", "registry", "acme")
	if err := os.MkdirAll(pkg, 0o750); err != nil {
		t.Fatal(err)
	}
	doc := "apiVersion: bino.bi/v1alpha1\nkind: Text\nmetadata: {name: \"@acme/note\"}\nspec: {value: hi}\n"
	if err := os.WriteFile(filepath.Join(pkg, "note.yaml"), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	plan, err := a.PlanAnnotation(context.Background(), mcp.AnnotationInput{
		Action: "create", Target: &schema.AnnotationTarget{Kind: "Text", Name: "@acme/note"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(plan.File, ".bino/") || plan.Name != "acme_note_note" {
		t.Errorf("writes %s to %s", plan.Name, plan.File)
	}
}

func TestNoteName(t *testing.T) {
	for component, want := range map[string]string{
		"sales": "sales_note", "Sales by-Region": "sales_by_region_note", "": "note",
		strings.Repeat("a", 80): strings.Repeat("a", 55) + "_note",
	} {
		if got := noteName(component); got != want {
			t.Errorf("%q: got %s, want %s", component, got, want)
		}
	}
}

func TestPlanAnnotationNeedsANewerEngine(t *testing.T) {
	a := annotateProject(t, annotateYAML)
	if err := os.WriteFile(filepath.Join(a.root, "bino.toml"), []byte("report-id = \"t\"\nengine-version = \"v1.0.0-next.20\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := a.PlanAnnotation(context.Background(), mcp.AnnotationInput{Action: "create", Target: tablePoint("DACH")})
	if err == nil || !strings.Contains(err.Error(), engine.AnnotationsMinVersion) {
		t.Errorf("got %v", err)
	}
}

// The loader does not count a section with only comments, the file has it still.
func TestPlanAnnotationWithACommentSection(t *testing.T) {
	yaml := strings.Replace(annotateYAML, "---\n", "---\n# ===== pages =====\n---\n", 1)
	a := annotateProject(t, yaml)
	ctx := context.Background()
	plan, err := a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "delete", Name: "note"})
	if err != nil {
		t.Fatal(err)
	}
	from, to := strings.Index(yaml, "---\n# keep me"), strings.Index(yaml, "---\napiVersion: bino.bi/v1alpha1\nkind: ReportArtefact")
	if want := yaml[:from] + yaml[to:]; plan.Content != want {
		t.Errorf("got\n%s\nwant\n%s", plan.Content, want)
	}
	plan, err = a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "update", Name: "note", Title: "New"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Spec.Title != "New" || strings.Contains(plan.Content, "title: Old") {
		t.Errorf("got %+v\n%s", plan.Spec, plan.Content)
	}
}

// Typed text is literal: a ${NAME} in it is not a variable.
func TestPlanAnnotationKeepsTypedVariables(t *testing.T) {
	t.Setenv("ANN_SET", "secret")
	a := annotateProject(t, strings.Replace(annotateYAML, "title: Old", `title: "Old ${ANN_SET}"`, 1))
	ctx := context.Background()
	const typed = "a \"b\"\tc ${ANN_SET} ${ANN_NOPE}\nd: ${X:1}"
	check := func(plan mcp.AnnotationPlan) {
		t.Helper()
		if plan.Spec.Text != typed {
			t.Errorf("text %q\n%s", plan.Spec.Text, plan.Content)
		}
		if missing := config.CheckMissingEnvVars([]config.Document{{MissingEnvVars: missingIn(plan.Content)}}); missing != nil {
			t.Errorf("a build fails: %v", missing)
		}
	}
	plan, err := a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "create", Target: tablePoint("DACH"), Text: typed})
	if err != nil {
		t.Fatal(err)
	}
	check(plan)
	if plan, err = a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "update", Name: "note", Text: typed}); err != nil {
		t.Fatal(err)
	}
	check(plan)
	if !strings.Contains(plan.Content, `Old ${ANN_SET}`) {
		t.Errorf("the variable of the title is gone:\n%s", plan.Content)
	}
	_, err = a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "update", Name: "note", Title: "Old secret!"})
	if err == nil || !strings.Contains(err.Error(), "written with a variable") {
		t.Errorf("got %v", err)
	}
}

func missingIn(content string) []string {
	_, missing := config.ExpandEnvVars(content)
	return missing
}

// The answer of a call can get lost, and then it comes again.
func TestPlanAnnotationTwice(t *testing.T) {
	a := annotateProject(t, annotateYAML)
	ctx := context.Background()
	in := mcp.AnnotationInput{Action: "create", Target: tablePoint("Nordics"), Text: "low"}
	first, err := a.PlanAnnotation(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ApplyAnnotation(first); err != nil {
		t.Fatal(err)
	}
	again, err := a.PlanAnnotation(ctx, in)
	if err != nil || again.Name != first.Name || again.Content != first.Content || len(again.Messages) == 0 {
		t.Errorf("got %+v, %v", again, err)
	}
	in.Text = "other"
	if other, err := a.PlanAnnotation(ctx, in); err != nil || other.Name != "t_note_2" {
		t.Errorf("got %s, %v", other.Name, err)
	}
}

// Before it is a variable, the escape is only text: in double quotes no YAML
// parser takes it.
func TestPlanAnnotationWithEscapesInQuotes(t *testing.T) {
	a := annotateProject(t, strings.Replace(annotateYAML, "title: R,", `title: "R \${X}",`, 1))
	ctx := context.Background()
	for _, typed := range []string{"cost ${X} \U0001F680", "tab\t${X}", "a ${X}\r\nb"} {
		for _, in := range []mcp.AnnotationInput{
			{Action: "create", Target: tablePoint("DACH"), Text: typed},
			{Action: "update", Name: "note", Text: typed},
		} {
			plan, err := a.PlanAnnotation(ctx, in)
			if err != nil {
				t.Errorf("%s %q: %v", in.Action, typed, err)
				continue
			}
			if plan.Spec.Text != typed || !strings.Contains(plan.Content, `title: "R \${X}",`) {
				t.Errorf("%s: text %q\n%s", in.Action, plan.Spec.Text, plan.Content)
			}
		}
	}
	plan, err := a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "delete", Name: "note"})
	if err != nil || !strings.Contains(plan.Content, `title: "R \${X}",`) || strings.Contains(plan.Content, "keep me") {
		t.Errorf("got %v\n%s", err, plan.Content)
	}
}

func TestPlanAnnotationKeepsVariableReferences(t *testing.T) {
	yaml := strings.Replace(annotateYAML, "category: DACH, scenario: ac1}} # why", `category: "${ANN_CAT:DACH}", scenario: ac1}} # why`, 1)
	yaml = strings.Replace(yaml, "  digits: 1\n", "  digits: 1\n  sentiment: \"${ANN_S:positive}\"\n", 1)
	a := annotateProject(t, yaml)
	for _, in := range []mcp.AnnotationInput{
		{Action: "update", Name: "note", Target: tablePoint("Nordics")},
		{Action: "update", Name: "note", Mark: "marker"},
	} {
		if _, err := a.PlanAnnotation(context.Background(), in); err == nil || !strings.Contains(err.Error(), "written with a variable") {
			t.Errorf("%+v: got %v", in, err)
		}
	}
}

func TestPlanAnnotationRefusesAFileItCannotSplit(t *testing.T) {
	a := annotateProject(t, annotateYAML+"...\n")
	for _, action := range []string{"update", "delete"} {
		in := mcp.AnnotationInput{Action: action, Name: "note"}
		if action == "update" {
			in.Title = "New"
		}
		if _, err := a.PlanAnnotation(context.Background(), in); err == nil || !strings.Contains(err.Error(), "by hand") {
			t.Errorf("%s: got %v", action, err)
		}
	}
}

// canceledAfter is done after it was asked a number of times, so a test can
// cancel in the middle of a check.
type canceledAfter struct {
	context.Context
	left atomic.Int64
}

func (c *canceledAfter) Err() error {
	if c.left.Add(-1) < 0 {
		return context.Canceled
	}
	return nil
}

func TestPlanAnnotationCanceled(t *testing.T) {
	a := annotateProject(t, annotateYAML)
	for asked := range int64(30) {
		ctx := &canceledAfter{Context: context.Background()}
		ctx.left.Store(asked)
		_, err := a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "create", Target: tablePoint("Spain")})
		if err == nil {
			t.Fatalf("canceled after %d: a point that is not in the data was planned", asked)
		}
	}
}

func TestPlanAnnotationTwiceWithDefaults(t *testing.T) {
	a := annotateProject(t, annotateYAML)
	ctx, off := context.Background(), false
	in := mcp.AnnotationInput{Action: "create", Target: tablePoint("Nordics"), Text: "\n\nlead ", Percent: &off}
	first, err := a.PlanAnnotation(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if first.Spec.Text != "lead" {
		t.Errorf("text %q", first.Spec.Text)
	}
	if err := a.ApplyAnnotation(first); err != nil {
		t.Fatal(err)
	}
	if again, err := a.PlanAnnotation(ctx, in); err != nil || again.Name != first.Name || again.Content != first.Content {
		t.Errorf("got %s, %v", again.Name, err)
	}
}

// What a file holds counts as the same as the input, also when it is written in
// another way.
func TestPlanAnnotationComparesWithWhatIsWritten(t *testing.T) {
	ctx, off := context.Background(), false
	a := annotateProject(t, strings.Replace(annotateYAML, "  title: Old\n", "  title: Old\n  text: |\n    Hello ${ANN_T:Bob}\n", 1))
	plan, err := a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "update", Name: "note", Title: "New", Text: "Hello Bob\n"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan.Content, "Hello ${ANN_T:Bob}") || !strings.Contains(plan.Content, "title: New") {
		t.Errorf("content:\n%s", plan.Content)
	}

	a = annotateProject(t, annotateYAML)
	in := mcp.AnnotationInput{Action: "create", Target: tablePoint("Nordics"), Title: "T"}
	first, err := a.PlanAnnotation(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	first.Content = strings.Replace(first.Content, "title: T\n", "title: T\n    percent: false\n    text:\n    sentiment: \"\"\n", 1)
	if !strings.Contains(first.Content, "percent: false") {
		t.Fatalf("content:\n%s", first.Content)
	}
	if err := a.ApplyAnnotation(first); err != nil {
		t.Fatal(err)
	}
	in.Percent = &off
	if again, err := a.PlanAnnotation(ctx, in); err != nil || again.Name != first.Name {
		t.Errorf("a second one: %s, %v", again.Name, err)
	}

	a = annotateProject(t, strings.Replace(annotateYAML, "  title: Old\n", "  title:\n", 1))
	if _, err := a.PlanAnnotation(ctx, mcp.AnnotationInput{Action: "update", Name: "note", Title: "New"}); err != nil {
		t.Errorf("an empty title: %v", err)
	}
}

func TestPlanAnnotationSaysWhenThereAreSeveralDatasets(t *testing.T) {
	a := annotateProject(t, strings.Replace(annotateYAML, "dataset: $sales", "dataset: [$sales, $sales]", 1))
	plan, err := a.PlanAnnotation(context.Background(), mcp.AnnotationInput{Action: "create", Target: tablePoint("Spain")})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(plan.Messages, " "); !strings.Contains(got, "reads more than one dataset, so the point is not checked") {
		t.Errorf("messages %q", got)
	}
}

func TestPlanAnnotationSaysWhenThePointIsNotChecked(t *testing.T) {
	yaml := strings.Replace(annotateYAML, "dataset: $sales", "dataset: broken", 1) + `---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: broken}
spec: {query: SELECT nope FROM sales, dependencies: [sales]}
`
	plan, err := annotateProject(t, yaml).PlanAnnotation(context.Background(), mcp.AnnotationInput{Action: "create", Target: tablePoint("Spain")})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(plan.Messages, " "); !strings.Contains(got, "The data of broken could not be read") {
		t.Errorf("messages %q", got)
	}
}

func TestPlanAnnotationKeepsAMergedField(t *testing.T) {
	a := annotateProject(t, strings.Replace(annotateYAML, "  title: Old\n", "  <<: {title: \"${ANN_T:Old}\"}\n", 1))
	_, err := a.PlanAnnotation(context.Background(), mcp.AnnotationInput{Action: "update", Name: "note", Title: "New"})
	if err == nil || !strings.Contains(err.Error(), "by hand") {
		t.Errorf("got %v", err)
	}
}

func TestApplyAnnotationKeepsLinkAndMode(t *testing.T) {
	a := annotateProject(t, annotateYAML)
	link, file := filepath.Join(a.root, "report.yaml"), filepath.Join(a.root, "shared.txt")
	if err := os.Rename(link, file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("shared.txt", link); err != nil {
		t.Skip(err)
	}
	plan, err := a.PlanAnnotation(context.Background(), mcp.AnnotationInput{Action: "create", Target: tablePoint("DACH")})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ApplyAnnotation(plan); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != plan.Content {
		t.Errorf("the file behind the link: %v\n%s", err, got)
	}
	if err := a.RevertAnnotation(plan); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link is gone: %v", err)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, %v", info.Mode(), err)
	}
}

func TestRevertAnnotationOfADeletedFile(t *testing.T) {
	for _, linked := range []bool{false, true} {
		a := annotateProject(t, annotateYAML)
		note, file := filepath.Join(a.root, "note.yaml"), filepath.Join(a.root, "note.yaml")
		if linked {
			file = filepath.Join(a.root, "note.txt")
			if err := os.Symlink("note.txt", note); err != nil {
				t.Skip(err)
			}
		}
		const only = `apiVersion: bino.bi/v1alpha1
kind: Annotation
metadata: {name: alone}
spec: {target: {kind: Table, name: t}}
`
		if err := os.WriteFile(file, []byte(only), 0o600); err != nil {
			t.Fatal(err)
		}
		plan, err := a.PlanAnnotation(context.Background(), mcp.AnnotationInput{Action: "delete", Name: "alone"})
		if err != nil {
			t.Fatal(err)
		}
		if err := a.ApplyAnnotation(plan); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(note); !os.IsNotExist(err) {
			t.Fatalf("still there: %v", err)
		}
		if err := a.RevertAnnotation(plan); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(note)
		if err != nil || (info.Mode()&os.ModeSymlink != 0) != linked {
			t.Errorf("linked %v: %v, %v", linked, info, err)
		}
		if info, err := os.Stat(note); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("linked %v: mode %v, %v", linked, info, err)
		}
		if got, err := os.ReadFile(note); err != nil || string(got) != only {
			t.Errorf("linked %v: %v\n%s", linked, err, got)
		}
	}
}
