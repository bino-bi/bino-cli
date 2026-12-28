package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/numbervalues"
	"bino.bi/bino/internal/report/reviewmap"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

// maxListed is how many differences or findings one result lists.
const maxListed = 100

func (h *handlers) registerCheckTools(srv *mcpsdk.Server) {
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "render_draft",
		Title:       "Render a draft",
		Annotations: writeTool("Render a draft"),
		Description: "Render the report with changed or new files on top of the project, without writing them into it: returns the pages as images, or diagnostics with file and line when the draft is broken. Slow (headless Chrome). " +
			"Give whole files, not patches. bino.toml cannot be replaced. The pre-build and pre-datasource hooks of the project run, the post-build hook does not.",
	}, h.renderDraft)
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "verify_numbers",
		Title:       "Verify the numbers",
		Annotations: writeTool("Verify the numbers"),
		Description: "Render the report and compare every number its tables and charts show with the rows of their DataSets. Returns how many were checked, the differences with data point, shown and expected value, and why others could not be checked. " +
			"It reads the data as build does: when a DataSet does not list a source in dependencies, its rows can be old ones from the cache (lint_project reports this). " +
			"Slow (headless Chrome). Numbers written in a Text are not checked.",
	}, h.verifyNumbers)
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "lint_project",
		Title:       "Lint the project",
		Annotations: writeTool("Lint the project"),
		Description: "Run `bino lint`: findings with rule, severity, file, line (or the number of the document in the file) and message. When a file cannot be read, only the message names it. validate_project checks the schema and the references, this also checks the rules for good reports. With with_data it runs the queries and checks the data too (slower).",
	}, h.lintProject)
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "diff_builds",
		Title:       "Compare with an earlier review",
		Annotations: writeTool("Compare with an earlier review"),
		Description: "Render the report as it is now and compare it with an earlier review_report: which pages and components look different, and which numbers changed. Use it after a change, to see that nothing else moved. " +
			"The last five reviews are kept. Slow (headless Chrome).",
	}, h.diffBuilds)
}

// tempRun is a folder for one run of bino that nothing of stays. The temporary
// files of the run are in it too, because a canceled run cannot delete them.
type tempRun struct{ dir string }

func newTempRun() (*tempRun, error) {
	dir, err := os.MkdirTemp("", "bino-mcp-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary directory: %w", err)
	}
	t := &tempRun{dir}
	for _, sub := range []string{"tmp", "out", "draft"} {
		if err := os.Mkdir(t.path(sub), 0o700); err != nil {
			t.close()
			return nil, fmt.Errorf("create temporary directory: %w", err)
		}
	}
	return t, nil
}

func (t *tempRun) path(name string) string { return filepath.Join(t.dir, name) }

func (t *tempRun) env() []string {
	return []string{"TMPDIR=" + t.path("tmp"), "TMP=" + t.path("tmp"), "TEMP=" + t.path("tmp")}
}

// clean takes the paths of the run out of a message.
func (t *tempRun) clean(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, t.path("draft")+string(filepath.Separator), ""), t.dir, "")
}

// diagnostic describes why a file of the draft did not load.
func (t *tempRun) diagnostic(err error) draftDiagnostic {
	d := draftDiagnostic{Message: t.clean(err.Error())}
	var docErr *config.DocumentError
	var schemaErr *spec.SchemaValidationError
	switch {
	case errors.As(err, &schemaErr):
		d.File = schemaErr.File
		if len(schemaErr.Errors) > 0 {
			d.Line, d.Column = schemaErr.Errors[0].Line, schemaErr.Errors[0].Column
		}
	case errors.As(err, &docErr):
		d.File = docErr.File
	}
	d.File = filepath.ToSlash(t.clean(d.File))
	return d
}

// close deletes the folder. The browser of a canceled run can still write for a
// moment, so it tries again.
func (t *tempRun) close() {
	for range 20 {
		if os.RemoveAll(t.dir) == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// --- render_draft ---

type draftFile struct {
	Path    string `json:"path" jsonschema:"path relative to the project root, with /"`
	Content string `json:"content" jsonschema:"the whole content of the file"`
}

type renderDraftInput struct {
	Files    []draftFile `json:"files" jsonschema:"files that replace those of the project or are added, for this render only"`
	Artefact string      `json:"artefact,omitempty" jsonschema:"metadata.name of the ReportArtefact (default: the only one, or an error when the project has several)"`
	Page     string      `json:"page,omitempty" jsonschema:"metadata.name of one LayoutPage: render only this page"`
}

type draftDiagnostic struct {
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
	Message string `json:"message"`
}

type draftPage struct {
	Page   int    `json:"page,omitempty"`
	Name   string `json:"name,omitempty"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type renderDraftOutput struct {
	Success     bool              `json:"success"`
	Artefact    string            `json:"artefact,omitempty"`
	Pages       []draftPage       `json:"pages,omitempty"`
	Diagnostics []draftDiagnostic `json:"diagnostics,omitempty"`
	Warnings    []string          `json:"warnings,omitempty"`
	Note        string            `json:"note,omitempty"`
}

func (h *handlers) renderDraft(ctx context.Context, req *mcpsdk.CallToolRequest, in renderDraftInput) (*mcpsdk.CallToolResult, renderDraftOutput, error) {
	buildMu.Lock()
	defer buildMu.Unlock()

	if len(in.Files) == 0 {
		return nil, renderDraftOutput{}, errors.New("files is required: without a draft, call review_report or build")
	}
	t, err := newTempRun()
	if err != nil {
		return nil, renderDraftOutput{}, err
	}
	defer t.close()
	if err := writeDraft(t.path("draft"), in.Files); err != nil {
		return nil, renderDraftOutput{}, err
	}
	out := renderDraftOutput{Artefact: in.Artefact}
	if in.Page == "" && in.Artefact == "" {
		artefact, broken, err := h.artefactWithDraft(ctx, in.Files, t)
		if err != nil {
			return nil, renderDraftOutput{}, err
		}
		if broken != nil {
			out.Diagnostics = broken
			return nil, out, nil
		}
		out.Artefact = artefact
	}
	// a LayoutPage alone is rendered as the first report shows it, so with a
	// report the page is picked from all of its pages
	ref := "ReportArtefact/" + out.Artefact
	if out.Artefact == "" {
		ref = "LayoutPage/" + in.Page
	}
	b, err := h.binoBuildEnv(ctx, req, t.path("out"), t.env(), "--overlay", t.path("draft"), "--screenshot", ref, "--skip-post-build")
	if err != nil {
		return nil, renderDraftOutput{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, renderDraftOutput{}, err
	}
	out.Success, out.Warnings = b.Success, b.Warnings
	if !b.Success {
		out.Diagnostics = h.buildErrors(b.Output, t)
		return nil, out, nil
	}
	shots, names := b.Screenshots, []string{}
	if in.Page != "" && in.Artefact != "" {
		shots = nil
		for _, s := range b.Screenshots {
			names = append(names, s.LayoutPage)
			if s.LayoutPage == in.Page || strings.HasPrefix(s.LayoutPage, in.Page+"#") {
				shots = append(shots, s)
			}
		}
		if len(shots) == 0 {
			return nil, renderDraftOutput{}, fmt.Errorf("the report %s has no page %q, only: %s", in.Artefact, in.Page, strings.Join(names, ", "))
		}
	}
	for _, s := range shots {
		out.Pages = append(out.Pages, draftPage{Page: s.Page, Name: s.LayoutPage, Width: s.Width, Height: s.Height})
	}
	images, note := inlineScreenshots(shots)
	if note != "" {
		out.Note = fmt.Sprintf("%d of %d pages are shown, the others are over the limits of one result. Pass page to see one of them.", len(images), len(shots))
	}
	text, err := json.Marshal(out)
	if err != nil {
		return nil, renderDraftOutput{}, fmt.Errorf("encode result: %w", err)
	}
	return &mcpsdk.CallToolResult{Content: append([]mcpsdk.Content{&mcpsdk.TextContent{Text: string(text)}}, images...)}, out, nil
}

// artefactWithDraft names the only ReportArtefact of the project with the draft
// on top. When the draft cannot be read, it says why instead. The loader reads
// the draft, so names with variables and ignored folders count as in a build.
func (h *handlers) artefactWithDraft(ctx context.Context, files []draftFile, t *tempRun) (string, []draftDiagnostic, error) {
	st, err := h.state(ctx)
	if err != nil {
		return "", nil, err
	}
	opts, err := h.draftOptions(ctx)
	if err != nil {
		return "", nil, err
	}
	dropIgnore, err := h.lendIgnore(t.path("draft"))
	if err != nil {
		return "", nil, err
	}
	defer dropIgnore()
	opts.Lenient = true
	docs, err := config.LoadDirWithOptions(ctx, t.path("draft"), opts)
	if ctx.Err() != nil {
		return "", nil, ctx.Err()
	}
	if err != nil {
		return "", []draftDiagnostic{t.diagnostic(err)}, nil
	}
	replaced := map[string]bool{}
	for _, f := range files {
		replaced[path.Clean(f.Path)] = true
	}
	var names []string
	for _, d := range docs {
		if d.Kind == "ReportArtefact" {
			names = append(names, d.Name)
		}
	}
	for _, d := range st.Documents() {
		if d.Kind == "ReportArtefact" && !replaced[h.relative(d.File)] {
			names = append(names, d.Name)
		}
	}
	if len(names) == 0 {
		// the lenient load skips what it cannot read, this one says why
		var problems []error
		opts.Lenient, opts.CollectErrors = false, &problems
		if _, err := config.LoadDirWithOptions(ctx, t.path("draft"), opts); err != nil {
			problems = append(problems, err)
		}
		var broken []draftDiagnostic
		for _, err := range problems {
			broken = append(broken, t.diagnostic(err))
		}
		if len(broken) > 0 {
			return "", broken, nil
		}
	}
	artefact, err := onlyArtefact(names)
	return artefact, nil, err
}

// draftOptions load a draft as `bino build` does: with the kinds of the plugins
// and the [build.env] of bino.toml, where the real environment wins.
func (h *handlers) draftOptions(ctx context.Context) (config.LoadOptions, error) {
	var opts config.LoadOptions
	reg, err := h.registry(ctx)
	if err != nil {
		return opts, err
	}
	if reg != nil {
		opts.KindProvider = reg
	}
	// the build reports a bino.toml that cannot be read
	if cfg, err := pathutil.LoadProjectConfig(h.root()); err == nil {
		opts.Lookup = config.ChainLookup(config.EnvLookup(), config.MapLookup(cfg.Build.Env.Values))
	}
	return opts, nil
}

// lendIgnore puts the .bnignore of the project into a draft that has none,
// because the loader reads it from the folder it loads. The returned function
// takes it out again.
func (h *handlers) lendIgnore(draft string) (func(), error) {
	const name = ".bnignore"
	file := filepath.Join(draft, name)
	if _, err := os.Lstat(file); err == nil {
		return func() {}, nil
	}
	rules, err := os.ReadFile(filepath.Join(h.root(), name))
	if err != nil {
		return func() {}, nil //nolint:nilerr // the loader goes on without rules it cannot read
	}
	if err := os.WriteFile(file, rules, 0o600); err != nil { //nolint:gosec // G703: a fixed name in our own folder
		return nil, fmt.Errorf("write draft: %w", err)
	}
	return func() { os.Remove(file) }, nil //nolint:errcheck,gosec // the folder is temporary
}

// writeDraft writes the files of a draft. bino build checks the rest: the
// size, links in the project, and bino.toml.
func writeDraft(dir string, files []draftFile) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("write draft: %w", err)
	}
	defer root.Close() //nolint:errcheck // everything is written and closed
	seen := map[string]bool{}
	for _, f := range files {
		name := filepath.FromSlash(f.Path)
		if !filepath.IsLocal(name) || filepath.Clean(name) == "." || strings.Contains(f.Path, `\`) {
			return fmt.Errorf("path %q must stay inside the project root and be relative to it", f.Path)
		}
		name = filepath.Clean(name)
		if seen[name] {
			return fmt.Errorf("path %q is in the draft twice", f.Path)
		}
		seen[name] = true
		if err := root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			return fmt.Errorf("write draft: %w", err)
		}
		if err := root.WriteFile(name, []byte(f.Content), 0o600); err != nil {
			return fmt.Errorf("write draft: %w", err)
		}
	}
	return nil
}

// buildErrors reads the errors out of the JSON lines of a failed run, or gives
// the end of its output when it has none.
func (h *handlers) buildErrors(output string, t *tempRun) []draftDiagnostic {
	var out []draftDiagnostic
	for _, line := range strings.Split(output, "\n") {
		var e struct {
			Level, Msg, File string
			Line, Column     int
		}
		if json.Unmarshal([]byte(line), &e) != nil || e.Level != "error" {
			continue
		}
		out = append(out, draftDiagnostic{File: h.relative(e.File), Line: e.Line, Column: e.Column, Message: t.clean(e.Msg)})
	}
	if len(out) == 0 {
		out = append(out, draftDiagnostic{Message: t.clean(tail(output, 2000))})
	}
	return out
}

// relative gives a path of the project as the manifests name it.
func (h *handlers) relative(file string) string {
	root, err := filepath.Abs(h.root())
	if err != nil || file == "" {
		return file
	}
	rel, err := filepath.Rel(root, file)
	if err != nil || !filepath.IsLocal(rel) {
		return file
	}
	return filepath.ToSlash(rel)
}

// --- verify_numbers ---

type verifyNumbersInput struct {
	Artefact  string `json:"artefact,omitempty" jsonschema:"metadata.name of the ReportArtefact (default: the only one, or an error when the project has several)"`
	Component string `json:"component,omitempty" jsonschema:"only this component, as Kind/name or name"`
}

type numberDifference struct {
	Component string            `json:"component"`
	Page      string            `json:"page,omitempty"`
	Column    string            `json:"column"`
	Point     map[string]string `json:"point,omitempty"`
	Shown     any               `json:"shown"`
	Text      string            `json:"text,omitempty"`
	Expected  any               `json:"expected"`
	Reason    string            `json:"reason"`
}

type verifyNumbersOutput struct {
	Artefact string `json:"artefact"`
	// Result says in words what the counts mean.
	Result           string             `json:"result"`
	Checked          int                `json:"checked"`
	NotChecked       int                `json:"notChecked"`
	NotCheckedWhy    map[string]int     `json:"notCheckedWhy,omitempty"`
	TotalDifferences int                `json:"totalDifferences"`
	Differences      []numberDifference `json:"differences"`
	// Errors are components that could not say what they show.
	Errors []string `json:"errors,omitempty"`
}

func (h *handlers) verifyNumbers(ctx context.Context, req *mcpsdk.CallToolRequest, in verifyNumbersInput) (*mcpsdk.CallToolResult, verifyNumbersOutput, error) {
	buildMu.Lock()
	defer buildMu.Unlock()

	artefact, err := h.resolveArtefact(ctx, in.Artefact)
	if err != nil {
		return nil, verifyNumbersOutput{}, err
	}
	t, err := newTempRun()
	if err != nil {
		return nil, verifyNumbersOutput{}, err
	}
	defer t.close()
	b, err := h.binoBuildEnv(ctx, req, t.path("out"), t.env(), "--artefact", artefact, "--verify-numbers", "--no-graph", "--skip-post-build")
	if err != nil {
		return nil, verifyNumbersOutput{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, verifyNumbersOutput{}, err
	}
	if !b.Success {
		return nil, verifyNumbersOutput{}, fmt.Errorf("the build of %s failed, so no number was checked: %s", artefact, h.buildErrors(b.Output, t)[0])
	}
	values := ""
	for _, a := range b.Artefacts {
		if a.Name == artefact {
			values = a.Values
		}
	}
	if values == "" {
		return nil, verifyNumbersOutput{}, fmt.Errorf("the build of %s gave no numbers", artefact)
	}
	raw, err := os.ReadFile(values)
	if err != nil {
		return nil, verifyNumbersOutput{}, fmt.Errorf("read the numbers of %s: %w", artefact, err)
	}
	var file numbervalues.File
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, verifyNumbersOutput{}, fmt.Errorf("read the numbers of %s: %w", artefact, err)
	}
	out, err := summarizeNumbers(artefact, &file, in.Component)
	return nil, out, err
}

func (d draftDiagnostic) String() string {
	if d.File == "" {
		return d.Message
	}
	return fmt.Sprintf("%s:%d: %s", d.File, d.Line, d.Message)
}

func componentLabel(c numbervalues.Component) string {
	name := c.Name
	if name == "" {
		name = c.Ref
	}
	if name == "" {
		name = c.ID
	}
	return c.Kind + "/" + name
}

func summarizeNumbers(artefact string, file *numbervalues.File, only string) (verifyNumbersOutput, error) {
	out := verifyNumbersOutput{Artefact: artefact, NotCheckedWhy: map[string]int{}, Differences: []numberDifference{}}
	chosen := map[string]numbervalues.Component{}
	var labels []string
	for _, c := range file.Components {
		label := componentLabel(c)
		if !strings.Contains(strings.Join(labels, "\n")+"\n", label+"\n") {
			labels = append(labels, label)
		}
		if only != "" && only != label && !strings.HasSuffix(label, "/"+only) {
			continue
		}
		chosen[c.ID] = c
		if c.Error != "" {
			out.Errors = append(out.Errors, label+": "+c.Error)
		}
		if c.Check == nil {
			continue
		}
		out.Checked += c.Check.Matched + c.Check.Differences
		out.NotChecked += c.Check.Unmatched
		for why, n := range c.Check.UnmatchedReasons {
			out.NotCheckedWhy[why] += n
		}
	}
	if only != "" && len(chosen) == 0 {
		if len(labels) == 0 {
			return verifyNumbersOutput{}, fmt.Errorf("%s has no table or chart", artefact)
		}
		return verifyNumbersOutput{}, fmt.Errorf("%s shows no table or chart %q, only: %s", artefact, only, strings.Join(labels, ", "))
	}
	if file.Differences != nil {
		for _, d := range *file.Differences {
			c, ok := chosen[d.Component]
			if !ok {
				continue
			}
			out.TotalDifferences++
			if len(out.Differences) == maxListed {
				continue
			}
			text := ""
			if d.Text != nil {
				text = *d.Text
			}
			out.Differences = append(out.Differences, numberDifference{
				Component: componentLabel(c), Page: c.PageName, Column: d.Key, Point: d.Point,
				Shown: d.Shown, Text: text, Expected: d.Expected, Reason: d.Reason,
			})
		}
	}
	switch {
	case out.Checked == 0:
		out.Result = "No number was checked, so this says nothing about the report."
	case out.TotalDifferences > 0:
		out.Result = fmt.Sprintf("%d of %d checked numbers differ from the data.", out.TotalDifferences, out.Checked)
	default:
		out.Result = fmt.Sprintf("All %d checked numbers fit the data.", out.Checked)
	}
	if out.Checked > 0 && out.NotChecked > 0 {
		out.Result += fmt.Sprintf(" %d more could not be checked.", out.NotChecked)
	}
	if n := len(out.Errors); n > 0 {
		out.Result += fmt.Sprintf(" %d component(s) could not be read.", n)
	}
	return out, nil
}

// --- lint_project ---

type lintProjectInput struct {
	WithData bool `json:"with_data,omitempty" jsonschema:"run the queries and check the data: SQL errors, missing columns, CSV format (slower)"`
}

type lintFinding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file,omitempty"`
	// Document counts the YAML documents of the file from 1, for a finding
	// without a line.
	Document int    `json:"document,omitempty"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
	Path     string `json:"path,omitempty"`
	Message  string `json:"message"`
}

type lintProjectOutput struct {
	Total    int            `json:"total"`
	Counts   map[string]int `json:"counts"`
	Findings []lintFinding  `json:"findings"`
}

func (h *handlers) lintProject(ctx context.Context, req *mcpsdk.CallToolRequest, in lintProjectInput) (*mcpsdk.CallToolResult, lintProjectOutput, error) {
	buildMu.Lock()
	defer buildMu.Unlock()

	t, err := newTempRun()
	if err != nil {
		return nil, lintProjectOutput{}, err
	}
	defer t.close()
	args := []string{"lint", "--work-dir", h.root(), "--out-dir", t.path("out"), "--lint-log-format", "json", "--log-format", "json"}
	if in.WithData {
		args = append(args, "--with-data")
	}
	output, exitCode, err := runBino(ctx, req, t.env(), args...)
	if err != nil {
		return nil, lintProjectOutput{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, lintProjectOutput{}, err
	}
	// without a log, lint did not run
	logs, err := filepath.Glob(filepath.Join(t.path("out"), "bino-lint-*.json"))
	if err != nil || len(logs) == 0 {
		return nil, lintProjectOutput{}, fmt.Errorf("lint did not run: %s", h.buildErrors(output, t)[0])
	}
	raw, err := os.ReadFile(logs[0])
	if err != nil {
		return nil, lintProjectOutput{}, fmt.Errorf("read lint log: %w", err)
	}
	var log struct {
		Lint         []buildlog.LintEntry `json:"lint"`
		DataWarnings []struct {
			DataSet string `json:"dataset"`
			Message string `json:"message"`
		} `json:"data_warnings"`
	}
	if err := json.Unmarshal(raw, &log); err != nil {
		return nil, lintProjectOutput{}, fmt.Errorf("read lint log: %w", err)
	}
	out := lintProjectOutput{Counts: map[string]int{}, Findings: []lintFinding{}}
	failed := false
	for _, l := range log.Lint {
		if l.RuleID == "schema-validation" || l.RuleID == "manifest-load" {
			l.Severity = "error" // the log says warning, but nothing can be built
		}
		failed = failed || l.Severity == "error"
		out.Findings = append(out.Findings, lintFinding{Rule: l.RuleID, Severity: l.Severity, File: h.relative(l.File), Document: l.DocIdx, Line: l.Line, Column: l.Column, Path: l.Path, Message: l.Message})
	}
	for _, w := range log.DataWarnings {
		out.Findings = append(out.Findings, lintFinding{Rule: "data-validation", Severity: "warning", Message: "DataSet " + w.DataSet + ": " + w.Message})
	}
	if exitCode != 0 && !failed {
		for _, d := range h.buildErrors(output, t) {
			out.Findings = append(out.Findings, lintFinding{Rule: "lint", Severity: "error", File: d.File, Line: d.Line, Column: d.Column, Message: d.Message})
		}
	}
	rank := map[string]int{"error": 0, "warning": 1}
	order := func(severity string) int {
		if n, ok := rank[severity]; ok {
			return n
		}
		return len(rank)
	}
	sort.SliceStable(out.Findings, func(i, j int) bool { return order(out.Findings[i].Severity) < order(out.Findings[j].Severity) })
	for _, f := range out.Findings {
		out.Counts[f.Severity]++
	}
	out.Total = len(out.Findings)
	out.Findings = out.Findings[:min(out.Total, maxListed)]
	return nil, out, nil
}

// --- diff_builds ---

type diffBuildsInput struct {
	Artefact string `json:"artefact,omitempty" jsonschema:"metadata.name of the ReportArtefact (default: the only one, or an error when the project has several)"`
	Base     string `json:"base,omitempty" jsonschema:"id of an earlier review_report of this report (default: the last one)"`
}

type changedPage struct {
	Page string `json:"page"`
	// Change is changed, added or removed.
	Change string `json:"change"`
	// Components are those whose picture is another one.
	Components []string `json:"components,omitempty"`
}

type changedNumber struct {
	Page      string                 `json:"page"`
	Component string                 `json:"component"`
	Point     schema.AnnotationPoint `json:"point"`
	// Before and After are empty when the point was not there.
	Before string `json:"before"`
	After  string `json:"after"`
}

type diffBuildsOutput struct {
	Artefact     string          `json:"artefact"`
	Base         string          `json:"base"`
	Same         bool            `json:"same"`
	Pages        []changedPage   `json:"pages"`
	SamePages    []string        `json:"samePages,omitempty"`
	TotalNumbers int             `json:"totalNumbers"`
	Numbers      []changedNumber `json:"numbers"`
	Note         string          `json:"note,omitempty"`
}

func (h *handlers) diffBuilds(ctx context.Context, req *mcpsdk.CallToolRequest, in diffBuildsInput) (*mcpsdk.CallToolResult, diffBuildsOutput, error) {
	buildMu.Lock()
	defer buildMu.Unlock()

	artefact, err := h.resolveArtefact(ctx, in.Artefact)
	if err != nil {
		return nil, diffBuildsOutput{}, err
	}
	base, err := h.readReview(artefact, in.Base)
	if err != nil {
		return nil, diffBuildsOutput{}, err
	}
	t, err := newTempRun()
	if err != nil {
		return nil, diffBuildsOutput{}, err
	}
	defer t.close()
	now, err := h.renderPages(ctx, req, artefact, t.path("out"), t.env())
	if err != nil {
		return nil, diffBuildsOutput{}, err
	}
	out, err := diffReviews(base, now)
	return nil, out, err
}

// readReview reads a kept render of a report, the last one without an id.
func (h *handlers) readReview(artefact, id string) (*reviewRender, error) {
	dir := filepath.Join(h.root(), filepath.FromSlash(reviewDir))
	ids := []string{id}
	if id == "" {
		entries, err := os.ReadDir(dir)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read reviews: %w", err)
		}
		ids = nil
		for _, e := range entries {
			if e.IsDir() && reviewID.MatchString(e.Name()) {
				ids = append(ids, e.Name())
			}
		}
		sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	} else if !reviewID.MatchString(id) {
		return nil, fmt.Errorf("%q is not a review id", id)
	}
	for _, id := range ids {
		_, log := newestBuildLog(filepath.Join(dir, id), nil)
		if log == nil {
			continue
		}
		r := &reviewRender{ID: id, Artefact: artefact}
		for _, shot := range log.Screenshots {
			if shot.Ref != "ReportArtefact/"+artefact {
				continue
			}
			// the log has the paths of its time, the project can have moved
			shot.Path = filepath.Join(dir, id, "screenshots", filepath.Base(shot.Path))
			m, err := reviewmap.Read(reviewmap.PathFor(shot.Path))
			if err != nil {
				return nil, err
			}
			r.Pages = append(r.Pages, reviewPage{Shot: shot, Map: m})
		}
		if len(r.Pages) > 0 {
			return r, nil
		}
	}
	if id != "" {
		return nil, fmt.Errorf("no review %s of %s: only the last %d are kept", id, artefact, maxReviewRenders)
	}
	return nil, fmt.Errorf("no earlier review of %s to compare with: call review_report before the change", artefact)
}

func diffReviews(base, now *reviewRender) (diffBuildsOutput, error) {
	out := diffBuildsOutput{Artefact: now.Artefact, Base: base.ID, Pages: []changedPage{}, Numbers: []changedNumber{}}
	before := map[string]reviewPage{}
	for _, p := range base.Pages {
		before[p.Map.Page] = p
	}
	hasNumbers := func(m *reviewmap.Map) bool {
		for _, a := range m.Areas {
			if shownNumber(a) != "" {
				return true
			}
		}
		return len(m.Areas) == 0
	}
	noPoints := func(m *reviewmap.Map) bool { return m.Note != "" && len(m.Areas) == 0 }
	oldFormat := false
	unlisted := false // something differs or was not compared, and only a note says it
	var notes []string
	note := func(m *reviewmap.Map) {
		said := m.Note
		if said == "" && m.OmittedAreas > 0 {
			said = fmt.Sprintf("Page %s has too many data points, %d of them are not compared.", m.Page, m.OmittedAreas)
		}
		if said != "" && !slices.Contains(notes, said) {
			notes = append(notes, said)
		}
	}
	for _, p := range now.Pages {
		name := p.Map.Page
		old, ok := before[name]
		delete(before, name)
		if !ok {
			out.Pages = append(out.Pages, changedPage{Page: name, Change: "added"})
			continue
		}
		changed, components, err := diffImages(old, p)
		if err != nil {
			return diffBuildsOutput{}, err
		}
		if changed {
			out.Pages = append(out.Pages, changedPage{Page: name, Change: "changed", Components: components})
		} else {
			out.SamePages = append(out.SamePages, name)
		}
		note(old.Map)
		note(p.Map)
		if hasNumbers(p.Map) && !hasNumbers(old.Map) {
			oldFormat = true
			continue
		}
		if noPoints(old.Map) != noPoints(p.Map) {
			unlisted = true
			continue // one side has none to compare with, its note says why
		}
		numbers, repeated := diffNumbers(old.Map, p.Map)
		out.Numbers = append(out.Numbers, numbers...)
		if repeated > 0 {
			unlisted = true
			notes = append(notes, fmt.Sprintf("Page %s has %d changed data points that it shows more than once. Their numbers are not listed.", name, repeated))
		}
	}
	for _, p := range base.Pages {
		if _, gone := before[p.Map.Page]; gone {
			out.Pages = append(out.Pages, changedPage{Page: p.Map.Page, Change: "removed"})
			delete(before, p.Map.Page)
		}
	}
	if oldFormat {
		notes = append(notes, "The earlier review holds no numbers, so they are not compared.")
	}
	out.Note = strings.Join(notes, " ")
	out.TotalNumbers = len(out.Numbers)
	out.Numbers = out.Numbers[:min(out.TotalNumbers, maxListed)]
	out.Same = len(out.Pages) == 0 && out.TotalNumbers == 0 && !oldFormat && !unlisted
	return out, nil
}

// diffImages compares two pictures of a page and names the components of the
// new one that look different. A change outside of all components has no name.
func diffImages(old, now reviewPage) (changed bool, components []string, err error) {
	a, err := readPNG(old.Shot.Path)
	if err != nil {
		return false, nil, err
	}
	b, err := readPNG(now.Shot.Path)
	if err != nil {
		return false, nil, err
	}
	if a.Rect != b.Rect {
		return true, nil, nil
	}
	differs := func(r image.Rectangle) bool {
		r = r.Intersect(b.Rect)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			if !bytes.Equal(a.Pix[a.PixOffset(r.Min.X, y):a.PixOffset(r.Max.X, y)], b.Pix[b.PixOffset(r.Min.X, y):b.PixOffset(r.Max.X, y)]) {
				return true
			}
		}
		return false
	}
	if !differs(b.Rect) {
		return false, nil, nil
	}
	seen := map[string]bool{}
	name := func(m *reviewmap.Map, c reviewmap.Component) {
		label := c.Kind + "/" + c.Name
		if c.Name == "" {
			label = c.Kind + " without a name"
		}
		if c.Panel != "" {
			label += ", panel " + c.Panel
		}
		x, y, w, h := c.Box[0]*m.Scale, c.Box[1]*m.Scale, c.Box[2]*m.Scale, c.Box[3]*m.Scale
		if !seen[label] && differs(image.Rect(int(x), int(y), int(x+w)+1, int(y+h)+1)) {
			seen[label] = true
			components = append(components, label)
		}
	}
	for _, c := range now.Map.Components {
		name(now.Map, c)
	}
	// one that is gone is only in the old map
	for _, c := range old.Map.Components {
		name(old.Map, c)
	}
	return true, components, nil
}

func readPNG(file string) (*image.NRGBA, error) {
	f, err := os.Open(file) //nolint:gosec // G304: a file of our own render
	if err != nil {
		return nil, fmt.Errorf("read page: %w", err)
	}
	defer f.Close() //nolint:errcheck // read-only
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("read page %s: %w", filepath.Base(file), err)
	}
	if n, ok := img.(*image.NRGBA); ok {
		return n, nil
	}
	n := image.NewNRGBA(img.Bounds())
	draw.Draw(n, n.Rect, img, n.Rect.Min, draw.Src)
	return n, nil
}

type numberKey struct {
	component string
	point     schema.AnnotationPoint
}

func shownNumber(a reviewmap.Area) string {
	if a.Text != "" {
		return a.Text
	}
	if a.Value != nil {
		return fmt.Sprintf("%.12g", *a.Value)
	}
	return ""
}

// diffNumbers compares what the data points of two pages show. A point that
// stands on a page more than once has no counterpart and is left out; repeated
// counts those that changed.
func diffNumbers(old, now *reviewmap.Map) (out []changedNumber, repeated int) {
	twice := map[numberKey]bool{}
	numbers := func(m *reviewmap.Map) (map[numberKey][]string, []numberKey) {
		out := map[numberKey][]string{}
		var order []numberKey
		for _, a := range m.Areas {
			shown := shownNumber(a)
			if shown == "" {
				continue
			}
			c := m.Components[a.Component]
			key := numberKey{c.Kind + "/" + c.Name, a.Point}
			if c.Panel != "" {
				key.component += ", panel " + c.Panel
			}
			if len(out[key]) == 0 {
				order = append(order, key)
			}
			out[key] = append(out[key], shown)
			twice[key] = twice[key] || len(out[key]) > 1
		}
		return out, order
	}
	before, oldOrder := numbers(old)
	after, order := numbers(now)
	distinct := func(shown []string) []string { return slices.Compact(slices.Sorted(slices.Values(shown))) }
	// a point over the limit of the map is not in it, but it is on the page
	allBefore, allNow := old.OmittedAreas == 0, now.OmittedAreas == 0
	for key, both := range twice {
		if !both || !allBefore || !allNow {
			continue
		}
		was, is := before[key], after[key]
		if len(was) != len(is) { // shown more or less often is not a changed number
			was, is = distinct(was), distinct(is)
		}
		if !slices.Equal(was, is) {
			repeated++
		}
	}
	for _, key := range order {
		was, known := before[key]
		if twice[key] || (!known && !allBefore) || slices.Equal(was, after[key]) {
			continue
		}
		out = append(out, changedNumber{Page: now.Page, Component: key.component, Point: key.point, Before: strings.Join(was, ""), After: after[key][0]})
	}
	for _, key := range oldOrder {
		if _, still := after[key]; !twice[key] && !still && allNow {
			out = append(out, changedNumber{Page: now.Page, Component: key.component, Point: key.point, Before: before[key][0]})
		}
	}
	return out, repeated
}
