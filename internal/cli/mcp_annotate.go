package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/engine"
	"bino.bi/bino/internal/mcp"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/annotation"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/diagnostics"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

// maxCandidates is how many points a refusal offers.
const maxCandidates = 20

// annotationMarkFields are the spec fields that only some marks read, as in
// vscode-bino/src/annotations/annotationModel.ts.
var annotationMarkFields = map[string][]string{
	"to":               {"arrow", "difference", "bracket", "frame"},
	"markText":         {"frame", "bracket"},
	"markTextPosition": {"frame"},
	"percent":          {"difference", "bracket"},
	"digits":           {"difference"},
	"sentiment":        {"difference"},
	"highlight":        {"difference"},
}

// PlanAnnotation implements mcp.Annotations.
func (a *cliAuthoring) PlanAnnotation(ctx context.Context, in mcp.AnnotationInput) (mcp.AnnotationPlan, error) {
	if err := a.checkAnnotationEngine(); err != nil {
		return mcp.AnnotationPlan{}, err
	}
	docs, err := config.LoadDirWithOptions(ctx, a.root, config.LoadOptions{Lenient: true, KindProvider: a.kinds})
	if err != nil {
		return mcp.AnnotationPlan{}, fmt.Errorf("load project: %w", err)
	}
	// YAML does not keep a line break at the start of a text, and it prints nothing
	for _, s := range []*string{&in.Title, &in.Text, &in.MarkText} {
		*s = strings.TrimSpace(*s)
	}
	var plan mcp.AnnotationPlan
	switch in.Action {
	case "create":
		plan, err = a.planCreate(ctx, docs, in)
	case "update":
		plan, err = a.planUpdate(ctx, docs, in)
	case "delete":
		plan, err = a.planDelete(docs, in)
	default:
		return mcp.AnnotationPlan{}, fmt.Errorf("action must be create, update or delete, not %q", in.Action)
	}
	if err != nil {
		return mcp.AnnotationPlan{}, err
	}
	if in.Action != "delete" {
		if err := a.checkPlan(ctx, &plan); err != nil {
			return mcp.AnnotationPlan{}, err
		}
	}
	// a canceled check did not check everything
	if err := ctx.Err(); err != nil {
		return mcp.AnnotationPlan{}, err
	}
	return plan, nil
}

func (a *cliAuthoring) checkAnnotationEngine() error {
	cfg, err := pathutil.LoadProjectConfig(a.root)
	if err != nil {
		return fmt.Errorf("read bino.toml: %w", err)
	}
	return engine.CheckAnnotationSupport(engine.ResolveVersion(cfg.EngineVersion))
}

func (a *cliAuthoring) planCreate(ctx context.Context, docs []config.Document, in mcp.AnnotationInput) (mcp.AnnotationPlan, error) {
	if in.Target == nil {
		return mcp.AnnotationPlan{}, errors.New("target is required")
	}
	if len(in.Remove) > 0 {
		return mcp.AnnotationPlan{}, errors.New("remove is only for update")
	}
	plan := mcp.AnnotationPlan{Action: in.Action, Name: in.Name}
	taken := func(name string) bool {
		return slices.ContainsFunc(docs, func(d config.Document) bool { return d.Kind == schema.KindAnnotation && d.Name == name })
	}
	if plan.Name == "" {
		base := noteName(in.Target.Name)
		plan.Name = base
		for i := 2; taken(plan.Name); i++ {
			plan.Name = fmt.Sprintf("%s_%d", base, i)
		}
	} else if taken(plan.Name) {
		return mcp.AnnotationPlan{}, fmt.Errorf("an Annotation named %q already exists", plan.Name)
	}
	if err := ValidateName(plan.Name); err != nil {
		return mcp.AnnotationPlan{}, err
	}

	fields, err := annotationFields(in)
	if err != nil {
		return mcp.AnnotationPlan{}, err
	}
	// false is the default, and a written annotation leaves it out
	maps.DeleteFunc(fields, func(_ string, v any) bool { return v == false })
	if in.Name == "" {
		if same := a.sameAnnotation(docs, fields); same != nil {
			// a call that is repeated because its answer got lost
			plan.Name = same.Name
			if err := a.readPlanned(&plan, same.File); err != nil {
				return mcp.AnnotationPlan{}, err
			}
			plan.Content = plan.Before
			plan.Messages = append(plan.Messages, "The report already has this annotation, so nothing was added.")
			return plan, nil
		}
	}
	raw, err := json.Marshal(holdVars(fields))
	if err != nil {
		return mcp.AnnotationPlan{}, fmt.Errorf("encode annotation: %w", err)
	}
	var s schema.AnnotationSpec
	if err := json.Unmarshal(raw, &s); err != nil {
		return mcp.AnnotationPlan{}, fmt.Errorf("encode annotation: %w", err)
	}
	text, err := yaml.Marshal(&schema.Document{
		APIVersion: schema.APIVersion, Kind: schema.KindAnnotation, Metadata: schema.Metadata{Name: plan.Name}, Spec: s,
	})
	if err != nil {
		return mcp.AnnotationPlan{}, fmt.Errorf("encode annotation: %w", err)
	}
	if err := config.ValidateManifest(ctx, a.kinds, []byte(readVars(string(text)))); err != nil {
		return mcp.AnnotationPlan{}, fmt.Errorf("invalid annotation: %w", err)
	}

	file := a.fileOfTarget(docs, *in.Target)
	if file == "" {
		file = a.annotationFile(docs, plan.Name)
	}
	err = a.readPlanned(&plan, file)
	if errors.Is(err, os.ErrNotExist) {
		plan.NewFile, plan.Content = true, writeVars(string(text))
		return plan, nil
	}
	if err != nil {
		return mcp.AnnotationPlan{}, err
	}
	plan.Content = appendedManifest(plan.Before, writeVars(string(text)))
	return plan, nil
}

// sameAnnotation returns an annotation of the project with exactly these fields.
func (a *cliAuthoring) sameAnnotation(docs []config.Document, fields map[string]any) *config.Document {
	for i, d := range docs {
		var now struct {
			Spec map[string]any `json:"spec"`
		}
		if d.Kind != schema.KindAnnotation || a.isInstalled(d.File) || json.Unmarshal(d.Raw, &now) != nil {
			continue
		}
		want := maps.Clone(fields)
		if want["mark"] == nil {
			want["mark"] = "marker"
		}
		if now.Spec["mark"] == nil {
			now.Spec["mark"] = "marker"
		}
		for field, value := range now.Spec {
			now.Spec[field] = trimmed(value)
		}
		maps.DeleteFunc(now.Spec, func(_ string, v any) bool { return v == false || v == nil || v == "" })
		if sameJSON(now.Spec, want) {
			return &docs[i]
		}
	}
	return nil
}

// trimmed is a value as the input would hold it: its texts are trimmed too.
func trimmed(v any) any {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return v
}

// What a person types is meant as it is, but the loader fills in ${NAME}
// anywhere in the text of a file. The escape belongs in that text and not in the
// value, which YAML may quote: a word holds its place until the text is written.
const heldVar = "BINO_LITERAL_VAR_"

func holdVars(v any) any {
	switch v := v.(type) {
	case string:
		return strings.ReplaceAll(v, "${", heldVar)
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, value := range v {
			out[key] = holdVars(value)
		}
		return out
	}
	return v
}

func writeVars(text string) string { return strings.ReplaceAll(text, heldVar, `\${`) }

// readVars gives the text as the loader hands it to YAML.
func readVars(text string) string { return strings.ReplaceAll(text, heldVar, "${") }

// holdEscapes is the other way of writeVars. The escape is no YAML: in double
// quotes a file with it cannot be parsed as it is.
func holdEscapes(text string) string { return strings.ReplaceAll(text, `\${`, heldVar) }

// variableIn returns a string in a written value that refers to a variable, or "".
func variableIn(v any) string {
	switch v := v.(type) {
	case string:
		if len(config.VarRefs(v)) > 0 {
			return v
		}
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			if s := variableIn(v[key]); s != "" {
				return s
			}
		}
	}
	return ""
}

// noteName makes the name of an annotation from that of its component, which
// can hold signs and a length that a new name may not have.
func noteName(component string) string {
	const longest = 64 - len("_note_999")
	base := SuggestNameFix(strings.ReplaceAll(component, "/", "_"))
	if len(base) > longest {
		base = strings.TrimRight(base[:longest], "_")
	}
	if name := base + "_note"; ValidateName(name) == nil {
		return name
	}
	return "note"
}

// fileOfTarget returns the file that defines a component, as the form of the
// VS Code extension does: a new annotation goes there. A component of an
// installed package has none, because its files are not the project's own.
func (a *cliAuthoring) fileOfTarget(docs []config.Document, t schema.AnnotationTarget) string {
	inline := ""
	for _, d := range docs {
		if a.isInstalled(d.File) {
			continue
		}
		if d.Kind == t.Kind && d.Name == t.Name {
			return d.File
		}
		if inline == "" && componentSpec([]config.Document{d}, t.Kind, t.Name) != nil {
			inline = d.File
		}
	}
	return inline
}

func (a *cliAuthoring) isInstalled(file string) bool {
	rel, err := filepath.Rel(a.root, file)
	return err == nil && strings.HasPrefix(filepath.ToSlash(rel), ".bino/")
}

// annotationFile places an annotation whose target has no file of its own.
func (a *cliAuthoring) annotationFile(docs []config.Document, name string) string {
	var manifests []ManifestInfo
	for _, d := range docs {
		if !a.isInstalled(d.File) {
			manifests = append(manifests, ManifestInfo{File: d.File, Position: d.Position, Kind: d.Kind, Name: d.Name})
		}
	}
	return SuggestOutputPath(a.root, DetectFilePattern(manifests, schema.KindAnnotation), name, schema.KindAnnotation)
}

// readPlanned fills the file of a plan and what is in it now.
func (a *cliAuthoring) readPlanned(plan *mcp.AnnotationPlan, file string) error {
	abs, err := pathutil.ResolveInRoot(a.root, file)
	if err != nil {
		return err
	}
	root, err := filepath.Abs(a.root)
	if err != nil {
		return fmt.Errorf("resolve root: %w", err)
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", file, err)
	}
	plan.File = filepath.ToSlash(rel)
	raw, err := os.ReadFile(abs) //nolint:gosec // G304: checked to be below the project root
	if err != nil {
		return fmt.Errorf("read %s: %w", plan.File, err)
	}
	plan.Before, plan.BaseSHA256 = string(raw), contentSHA256(string(raw))
	if info, err := os.Stat(abs); err == nil {
		plan.Mode = info.Mode().Perm()
	}
	if link, err := os.Readlink(abs); err == nil {
		plan.Link = link
	}
	return nil
}

// readAnnotation fills the file of a plan and returns where in it the
// annotation is.
func (a *cliAuthoring) readAnnotation(plan *mcp.AnnotationPlan, file string) (int, error) {
	if err := a.readPlanned(plan, file); err != nil {
		return 0, err
	}
	at, err := spec.FindYAMLDocuments(holdEscapes(plan.Before), schema.KindAnnotation, plan.Name)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", plan.File, err)
	}
	if len(at) != 1 {
		return 0, fmt.Errorf("annotation %s is not written under this name in %s: change it by hand", plan.Name, plan.File)
	}
	return at[0], nil
}

func contentSHA256(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// findAnnotation returns the one Annotation of the project with a name.
func (a *cliAuthoring) findAnnotation(docs []config.Document, name string) (*config.Document, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	var found *config.Document
	var names []string
	for i := range docs {
		d := &docs[i]
		if d.Kind != schema.KindAnnotation || a.isInstalled(d.File) {
			continue
		}
		names = append(names, d.Name)
		if d.Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("the project has more than one Annotation named %q: change it by hand", name)
		}
		found = d
	}
	if found == nil {
		if len(names) == 0 {
			return nil, fmt.Errorf("no Annotation named %q: the project has none", name)
		}
		return nil, fmt.Errorf("no Annotation named %q, only: %s", name, strings.Join(names, ", "))
	}
	return found, nil
}

func (a *cliAuthoring) planUpdate(ctx context.Context, docs []config.Document, in mcp.AnnotationInput) (mcp.AnnotationPlan, error) {
	doc, err := a.findAnnotation(docs, in.Name)
	if err != nil {
		return mcp.AnnotationPlan{}, err
	}
	plan := mcp.AnnotationPlan{Action: in.Action, Name: in.Name}
	position, err := a.readAnnotation(&plan, doc.File)
	if err != nil {
		return mcp.AnnotationPlan{}, err
	}
	var now struct {
		Spec map[string]any `json:"spec"`
	}
	if err := json.Unmarshal(doc.Raw, &now); err != nil {
		return mcp.AnnotationPlan{}, fmt.Errorf("read annotation %s: %w", in.Name, err)
	}
	fields, err := annotationFields(in)
	if err != nil {
		return mcp.AnnotationPlan{}, err
	}

	mark, _ := now.Spec["mark"].(string)
	if in.Mark != "" {
		mark = in.Mark
	}
	if mark == "" || slices.Contains(in.Remove, "mark") {
		mark = "marker"
	}
	before := holdEscapes(plan.Before)
	if _, ok := spec.RemoveYAMLDocument(before, position); !ok {
		return mcp.AnnotationPlan{}, fmt.Errorf("%s is written in a way that one document cannot be changed without the others: change it by hand", plan.File)
	}
	keepsVariable := func(field string) error {
		written, err := spec.YAMLDocumentValue(before, position, "spec."+field)
		if err != nil {
			return err
		}
		if now.Spec[field] != nil && written == nil {
			return fmt.Errorf("%s of annotation %s comes from another place in %s: change it by hand", field, in.Name, plan.File)
		}
		if s := variableIn(written); s != "" {
			return fmt.Errorf("%s of annotation %s is written with a variable, %q: change it in %s, or the variable is lost", field, in.Name, s, plan.File)
		}
		return nil
	}
	patch, paths := map[string]any{}, []string{}
	for field, value := range fields {
		if sameJSON(trimmed(now.Spec[field]), value) {
			continue
		}
		if err := keepsVariable(field); err != nil {
			return mcp.AnnotationPlan{}, err
		}
		patch["spec."+field] = holdVars(value)
	}
	for field := range now.Spec {
		marks := annotationMarkFields[field]
		_, given := fields[field]
		asked := slices.Contains(in.Remove, field)
		if !asked && (given || len(marks) == 0 || slices.Contains(marks, mark)) {
			continue
		}
		if !asked {
			if err := keepsVariable(field); err != nil {
				return mcp.AnnotationPlan{}, fmt.Errorf("the mark %s has no %s: %w", mark, field, err)
			}
		}
		paths = append(paths, "spec."+field)
	}
	slices.Sort(paths)
	for _, field := range in.Remove {
		if _, ok := now.Spec[field]; !ok {
			return mcp.AnnotationPlan{}, fmt.Errorf("annotation %s has no field %q to remove", in.Name, field)
		}
		if _, both := fields[field]; both {
			return mcp.AnnotationPlan{}, fmt.Errorf("%s is set and removed at once", field)
		}
	}
	if len(patch) == 0 && len(paths) == 0 {
		return mcp.AnnotationPlan{}, fmt.Errorf("nothing to change: annotation %s is already like that", in.Name)
	}

	content, edited := before, ""
	if len(patch) > 0 {
		if content, edited, err = spec.EditYAMLDocument(content, position, patch); err != nil {
			return mcp.AnnotationPlan{}, err
		}
	}
	if len(paths) > 0 {
		if content, edited, err = spec.RemoveYAMLPaths(content, position, paths); err != nil {
			return mcp.AnnotationPlan{}, err
		}
	}
	if err := config.ValidateManifest(ctx, a.kinds, []byte(readVars(edited))); err != nil {
		return mcp.AnnotationPlan{}, fmt.Errorf("the change would make the annotation invalid: %w", err)
	}
	plan.Content = writeVars(content)
	return plan, nil
}

func (a *cliAuthoring) planDelete(docs []config.Document, in mcp.AnnotationInput) (mcp.AnnotationPlan, error) {
	doc, err := a.findAnnotation(docs, in.Name)
	if err != nil {
		return mcp.AnnotationPlan{}, err
	}
	plan := mcp.AnnotationPlan{Action: in.Action, Name: in.Name}
	position, err := a.readAnnotation(&plan, doc.File)
	if err != nil {
		return mcp.AnnotationPlan{}, err
	}
	rest, ok := spec.RemoveYAMLDocument(holdEscapes(plan.Before), position)
	if !ok {
		return mcp.AnnotationPlan{}, fmt.Errorf("%s is written in a way that one document cannot be cut out safely: delete it by hand", plan.File)
	}
	plan.Content, plan.DeleteFile = writeVars(rest), rest == ""
	for _, page := range lint.ListsNaming(lint.DocumentsFromConfig(docs), in.Name) {
		plan.Messages = append(plan.Messages, fmt.Sprintf("An AnnotationList on page %q still names %s: take the name out of the list, or validation fails.", page, in.Name))
	}
	return plan, nil
}

// annotationFields are the spec fields an input sets, as JSON values.
func annotationFields(in mcp.AnnotationInput) (map[string]any, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	for _, other := range []string{"action", "name", "remove"} {
		delete(fields, other)
	}
	return fields, nil
}

func sameJSON(a, b any) bool {
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && bytes.Equal(x, y)
}

// checkPlan checks a created or changed annotation in the project as it would
// be: its ends are on a page, and its points are in the data.
func (a *cliAuthoring) checkPlan(ctx context.Context, plan *mcp.AnnotationPlan) error {
	docs, err := a.docsWith(ctx, *plan)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(docs, func(d config.Document) bool {
		return d.Kind == schema.KindAnnotation && d.Name == plan.Name && !a.isInstalled(d.File)
	})
	if at < 0 {
		return fmt.Errorf("%s would not hold annotation %s: is the file excluded by .bnignore?", plan.File, plan.Name)
	}
	s, err := annotation.Parse(docs[at].Raw)
	if err != nil {
		return fmt.Errorf("read annotation %s: %w", plan.Name, err)
	}
	plan.Spec = &s

	lintDocs := lint.DocumentsFromConfig(docs)
	var problems []string
	for _, f := range lint.AnnotationFindings(lintDocs, plan.Name) {
		if f.Severity == "error" {
			problems = append(problems, f.Message)
		} else {
			plan.Messages = append(plan.Messages, f.Message)
		}
	}
	if len(problems) > 0 {
		if live := lint.LiveArtefactsWith(lintDocs, s.Target.Kind, s.Target.Name); len(live) > 0 {
			problems = append(problems, fmt.Sprintf("only the live artefact %s shows it, and live artefacts never show annotations", strings.Join(live, ", ")))
		}
		return errors.New(strings.Join(problems, "; "))
	}
	return a.checkPoints(ctx, docs, s, plan)
}

func (a *cliAuthoring) docsWith(ctx context.Context, plan mcp.AnnotationPlan) ([]config.Document, error) {
	abs, err := pathutil.ResolveInRoot(a.root, plan.File)
	if err != nil {
		return nil, err
	}
	docs, err := config.LoadDirWithOptions(ctx, a.root, config.LoadOptions{
		Lenient: true, KindProvider: a.kinds, Overlay: map[string]string{abs: plan.Content},
	})
	if err != nil {
		return nil, fmt.Errorf("load project: %w", err)
	}
	if !plan.NewFile {
		return docs, nil
	}
	// the loader walks the disk, where a new file is not yet
	var payload any
	if err := yaml.Unmarshal([]byte(readVars(holdEscapes(plan.Content))), &payload); err != nil {
		return nil, fmt.Errorf("read annotation: %w", err)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("read annotation: %w", err)
	}
	return append(docs, config.Document{File: abs, Position: 1, Kind: schema.KindAnnotation, Name: plan.Name, Raw: raw}), nil
}

// checkPoints looks the data points of an annotation up in the data.
func (a *cliAuthoring) checkPoints(ctx context.Context, docs []config.Document, s schema.AnnotationSpec, plan *mcp.AnnotationPlan) error {
	ends := []schema.AnnotationTarget{s.Target}
	if s.To != nil {
		ends = append(ends, *s.To)
	}
	if !slices.ContainsFunc(ends, func(t schema.AnnotationTarget) bool { return t.Point != nil || t.Panel != "" }) {
		return nil
	}
	docs, _ = config.ResolveForIntrospection(docs)
	results, warnings, err := dataset.Execute(ctx, a.root, docs, &dataset.ExecuteOptions{ContinueOnQueryError: true})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		plan.Messages = append(plan.Messages, fmt.Sprintf("The data could not be read, so the point is not checked: %v", err))
		return nil
	}
	rows := diagnostics.AnnotationRows(ctx, docs, results)
	for _, end := range ends {
		names := bindingsOf(docs, end)
		if len(names) == 0 || (end.Point == nil && end.Panel == "") || (len(names) == 1 && rows(names[0]) != nil) {
			continue
		}
		message := fmt.Sprintf("%s/%s reads more than one dataset, so the point is not checked.", end.Kind, end.Name)
		if len(names) == 1 {
			message = fmt.Sprintf("The data of %s could not be read, so the point is not checked.", names[0])
		}
		for _, w := range warnings {
			if slices.Contains(names, w.DataSet) {
				message += " " + w.Message
			}
		}
		if !slices.Contains(plan.Messages, message) {
			plan.Messages = append(plan.Messages, message)
		}
	}
	own := func(f lint.Finding) bool {
		return slices.ContainsFunc(docs, func(d config.Document) bool {
			return d.Kind == schema.KindAnnotation && d.Name == plan.Name && d.File == f.File && d.Position == f.DocIdx
		})
	}
	var problems []string
	for _, f := range diagnostics.AnnotationPointFindings(ctx, docs, results) {
		if !own(f) {
			continue
		}
		if f.RuleID == "annotation-panel-ambiguous" {
			plan.Messages = append(plan.Messages, f.Message)
			continue
		}
		problem := f.Message
		end := s.Target
		if strings.HasPrefix(f.Path, "spec.to.") && s.To != nil {
			end = *s.To
		}
		if panels := panelsThatExist(docs, rows, end); panels != "" {
			problem += ". Panels: " + panels
		} else if points := pointsThatExist(docs, rows, end); points != "" {
			problem += ". The data has, for example: " + points + ". A component can group rows, then it draws fewer points than the data has"
		}
		problems = append(problems, problem)
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

// bindingOf returns what a component reads its data from, "" when nothing or
// more than one dataset.
func bindingOf(docs []config.Document, end schema.AnnotationTarget) string {
	if names := bindingsOf(docs, end); len(names) == 1 {
		return names[0]
	}
	return ""
}

func bindingsOf(docs []config.Document, end schema.AnnotationTarget) []string {
	raw := componentSpec(docs, end.Kind, end.Name)
	if raw == nil {
		return nil
	}
	names := annotation.Bindings(raw)
	if len(names) > 0 || end.Kind != schema.KindSmallMultiple {
		return names
	}
	var c struct {
		Base struct {
			Kind string          `json:"kind"`
			Ref  string          `json:"ref"`
			Spec json.RawMessage `json:"spec"`
		} `json:"base"`
	}
	if json.Unmarshal(raw, &c) != nil {
		return nil
	}
	base := c.Base.Spec
	if c.Base.Ref != "" {
		base = componentSpec(docs, c.Base.Kind, c.Base.Ref)
	}
	return annotation.Bindings(base)
}

// panelsThatExist lists the panels of a SmallMultiple that a target must choose
// from, "" when the target has one or needs none.
func panelsThatExist(docs []config.Document, rows func(string) annotation.Rows, end schema.AnnotationTarget) string {
	var c struct {
		Panels struct {
			By string `json:"by"`
		} `json:"panels"`
	}
	raw := componentSpec(docs, end.Kind, end.Name)
	if end.Kind != schema.KindSmallMultiple || end.Panel != "" || raw == nil || json.Unmarshal(raw, &c) != nil {
		return ""
	}
	binding := bindingOf(docs, end)
	if binding == "" || c.Panels.By == "" {
		return ""
	}
	labels := annotation.PanelLabels(rows(binding), c.Panels.By)
	out := make([]string, 0, min(len(labels), maxCandidates))
	for _, label := range labels[:min(len(labels), maxCandidates)] {
		out = append(out, strconv.Quote(label))
	}
	return strings.Join(out, ", ")
}

// pointsThatExist lists points of a component as JSON, "" when none is known.
func pointsThatExist(docs []config.Document, rows func(string) annotation.Rows, end schema.AnnotationTarget) string {
	var c struct {
		Scenarios []string `json:"scenarios"`
		Panels    struct {
			By string `json:"by"`
		} `json:"panels"`
		Base struct {
			Kind string          `json:"kind"`
			Ref  string          `json:"ref"`
			Spec json.RawMessage `json:"spec"`
		} `json:"base"`
	}
	raw := componentSpec(docs, end.Kind, end.Name)
	if raw == nil || json.Unmarshal(raw, &c) != nil {
		return ""
	}
	kind, binding := end.Kind, bindingOf(docs, end)
	if kind == schema.KindSmallMultiple {
		kind = c.Base.Kind
		base := c.Base.Spec
		if c.Base.Ref != "" {
			base = componentSpec(docs, c.Base.Kind, c.Base.Ref)
		}
		var b struct {
			Scenarios []string `json:"scenarios"`
		}
		if json.Unmarshal(base, &b) == nil {
			c.Scenarios = b.Scenarios
		}
	}
	if binding == "" {
		return ""
	}
	data := rows(binding)
	if end.Panel != "" && c.Panels.By != "" {
		data = annotation.PanelRows(data, c.Panels.By, end.Panel)
	}
	var out []string
	for _, p := range annotation.Candidates(kind, c.Scenarios, data, end.Point, maxCandidates) {
		if raw, err := json.Marshal(p); err == nil {
			out = append(out, string(raw))
		}
	}
	return strings.Join(out, ", ")
}

// componentSpec returns the spec of a document or of an inline child.
func componentSpec(docs []config.Document, kind, name string) json.RawMessage {
	var find func(v any) any
	find = func(v any) any {
		switch v := v.(type) {
		case []any:
			for _, child := range v {
				if s := find(child); s != nil {
					return s
				}
			}
		case map[string]any:
			meta, _ := v["metadata"].(map[string]any)
			if _, isRef := v["ref"]; !isRef && v["kind"] == kind && meta["name"] == name && v["spec"] != nil {
				return v["spec"]
			}
			for _, child := range v {
				if s := find(child); s != nil {
					return s
				}
			}
		}
		return nil
	}
	for _, d := range docs {
		var doc any
		if json.Unmarshal(d.Raw, &doc) != nil {
			continue
		}
		if s := find(doc); s != nil {
			if raw, err := json.Marshal(s); err == nil {
				return raw
			}
		}
	}
	return nil
}

// ApplyAnnotation implements mcp.Annotations.
func (a *cliAuthoring) ApplyAnnotation(plan mcp.AnnotationPlan) error {
	return a.swapFile(plan, plan.Before, plan.Content, !plan.NewFile, !plan.DeleteFile)
}

// RevertAnnotation implements mcp.Annotations.
func (a *cliAuthoring) RevertAnnotation(plan mcp.AnnotationPlan) error {
	return a.swapFile(plan, plan.Content, plan.Before, !plan.DeleteFile, !plan.NewFile)
}

// swapFile replaces the content of a file, only when it still has the old one.
func (a *cliAuthoring) swapFile(plan mcp.AnnotationPlan, from, to string, exists, stays bool) error {
	file := plan.File
	abs, err := pathutil.ResolveInRoot(a.root, file)
	if err != nil {
		return err
	}
	if stays {
		// a link stays a link
		if behind, err := filepath.EvalSymlinks(abs); err == nil {
			abs = behind
		}
	}
	mode := os.FileMode(0o644)
	if plan.Mode != 0 {
		mode = plan.Mode
	}
	if info, err := os.Stat(abs); err == nil {
		mode = info.Mode().Perm()
	}
	now, err := os.ReadFile(abs) //nolint:gosec // G304: checked to be below the project root
	if err != nil && (exists || !errors.Is(err, os.ErrNotExist)) {
		return fmt.Errorf("read %s: %w", file, err)
	}
	if string(now) != from || (err == nil) != exists {
		return fmt.Errorf("%s changed in the meantime: try again", file)
	}
	if !stays {
		if err := os.Remove(abs); err != nil {
			return fmt.Errorf("delete %s: %w", file, err)
		}
		return nil
	}
	if err := pathutil.EnsureDir(filepath.Dir(abs)); err != nil {
		return fmt.Errorf("create folder of %s: %w", file, err)
	}
	if !exists && plan.Link != "" {
		// only the link was deleted, the file behind it is still there
		if err := os.Symlink(plan.Link, abs); err != nil {
			return fmt.Errorf("write %s: %w", file, err)
		}
		return nil
	}
	if err := atomicWriteFile(abs, []byte(to)); err != nil {
		return fmt.Errorf("write %s: %w", file, err)
	}
	if err := os.Chmod(abs, mode); err != nil {
		return fmt.Errorf("write %s: %w", file, err)
	}
	return nil
}
