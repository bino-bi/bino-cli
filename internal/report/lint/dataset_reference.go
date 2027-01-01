package lint

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/mdscan"
	"bino.bi/bino/internal/report/spec"
)

// RuleDatasetReference is the ID of the rule for a dataset name that nothing
// defines. bino build fails when a component it draws has such a finding.
const RuleDatasetReference = "dataset-reference-undefined"

// componentRef is one {kind, ref, spec} object of a layout, or a component
// document itself.
type componentRef struct {
	kind, ref string
	spec      map[string]any
	path      string // of the object in its document, "" for the document
	// unused has the spec keys that no panel of a SmallMultiple reads: in its
	// base the dataset, and in both what every panels.items entry replaces.
	unused map[string]bool
	// params are the names of the parameters that the object gives a value.
	params map[string]any
	// markdown is true for a ":ref" in the Markdown of a DocumentArtefact.
	markdown bool
}

// boundName is a dataset name in a component spec. key is the spec key that a
// ref replaces, use the key in withoutData.
type boundName struct {
	key, use, path, name string
}

// withoutData says per use what the page lacks without the dataset.
var withoutData = map[string]string{
	"dataset":    "the component shows no data",
	"sumDataset": "the total row has no values",
	"totals":     "the totals have no values",
	"panels":     "the panel shows no data",
}

// datasetReferenceUndefined reports a dataset name that stands for no DataSet
// and no DataSource. The component would say "No data". Constraints do not
// count: a DataSet that exists for another artefact only is not a typo. The
// documents of a package are left out, whoever uses it binds the data there.
func datasetReferenceUndefined(pkg *pathutil.IncludeSet) Rule {
	return Rule{
		ID:   RuleDatasetReference,
		Name: "Dataset Reference Undefined",
		Description: "A dataset name of a component ('dataset', 'sumDataset', 'totals.dataset' and the dataset of a panel) " +
			"must be the name of a DataSet, or '$' and the name of a DataSource.",
		Check: func(_ context.Context, docs []Document) []Finding {
			r := newDatasetRefs(docs, docs, pkg)
			findings := r.findings(docs, false)
			locate(findings)
			return findings
		},
	}
}

// UndefinedDatasets returns the findings for those of names that stand for no
// data. names are what a render binds, drawn the documents it draws, docs all
// documents. Other than a run of the rule it also sees a component that only
// this render draws as it is, the value of a parameter, and what a package
// binds. The name "" stands for a parameter without a value. The findings have
// the [lint] table applied.
func (r *Runner) UndefinedDatasets(docs, drawn []Document, names []string) []Finding {
	refs := newDatasetRefs(docs, drawn, r.pkg)
	refs.rendered = true
	for _, name := range names {
		refs.bound[name] = true
	}
	own, packages := refs.findings(drawn, false), refs.findings(drawn, true)
	var findings []Finding
	for _, name := range names {
		if refs.defined(name) {
			continue
		}
		found := len(findings)
		for _, places := range [][]Finding{own, packages} {
			for _, f := range places {
				if (f.Dataset == name || name == "" && lacksParameter(f)) && !slices.Contains(findings, f) {
					findings = append(findings, f)
				}
			}
			if len(findings) > found {
				break
			}
		}
		if len(findings) > found || name == "" {
			continue
		}
		// No spec has the name, so the render would not load a source for it.
		what, why, hint := refs.describe(name, true)
		f := Finding{RuleID: RuleDatasetReference, Message: fmt.Sprintf("%s %s, so %s%s", what, why, withoutData["dataset"], hint), Severity: "error", Dataset: name}
		if i := slices.IndexFunc(drawn, func(d Document) bool { return d.File != "" }); i >= 0 {
			f.File, f.DocIdx = drawn[i].File, drawn[i].Position
		}
		findings = append(findings, f)
	}
	locate(findings)
	return r.Apply(findings)
}

// datasetRefs has the data that docs define and the components of some of them.
type datasetRefs struct {
	pkg        *pathutil.IncludeSet
	sets       map[string]bool
	sources    map[string]bool // DataSource and plugin documents
	bound      map[string]bool // every name that a component binds
	byName     map[string][]Document
	components [][]componentRef // per checked document
	// kept says for "Kind:name" which spec keys a ref in a layout does not replace.
	kept map[string]map[string]bool
	// refs has the refs to a "Kind:name".
	refs map[string][]componentRef
	// inMarkdown has the "Kind:name" that a ":ref" in Markdown draws as it is.
	inMarkdown map[string]bool
	// rendered is true after a render, which knows the sources without rows.
	rendered bool
}

func newDatasetRefs(docs, checked []Document, pkg *pathutil.IncludeSet) *datasetRefs {
	r := &datasetRefs{
		pkg: pkg, sets: map[string]bool{}, sources: map[string]bool{}, bound: map[string]bool{},
		byName: map[string][]Document{}, kept: map[string]map[string]bool{}, refs: map[string][]componentRef{}, inMarkdown: map[string]bool{},
	}
	for _, doc := range docs {
		r.byName[doc.Kind+":"+doc.Name] = append(r.byName[doc.Kind+":"+doc.Name], doc)
		switch {
		case doc.Kind == "DataSet":
			r.sets[doc.Name] = true
		case doc.Kind == "DataSource" || isPluginKind(doc.Kind):
			r.sources[doc.Name] = true
		}
	}
	for _, doc := range checked {
		r.components = append(r.components, append(componentsOf(doc), markdownRefs(doc)...))
	}
	for _, list := range r.components {
		for i := range list {
			if c := &list[i]; c.kind == "SmallMultiple" && c.ref != "" {
				c.unused = map[string]bool{"dataset": itemsReplace("dataset", r.withTargets(*c)...)}
			}
			c := list[i]
			for _, b := range boundNames(c) {
				r.bound[b.name] = true
			}
			if c.ref == "" {
				continue
			}
			target := c.kind + ":" + c.ref
			if c.markdown {
				r.inMarkdown[target] = true
				continue
			}
			r.refs[target] = append(r.refs[target], c)
			if r.kept[target] == nil {
				r.kept[target] = map[string]bool{}
			}
			for _, key := range []string{"dataset", "sumDataset", "totals", "panels"} {
				if !replaces(c.spec, key) && !c.unused[key] {
					r.kept[target][key] = true
				}
			}
		}
	}
	return r
}

// findings checks the components of docs, the documents that r was made for:
// those of packages, or all others.
func (r *datasetRefs) findings(docs []Document, packages bool) []Finding {
	var findings []Finding
	for i, doc := range docs {
		if r.isPackage(doc) != packages {
			continue
		}
		for _, c := range r.components[i] {
			if !c.markdown {
				findings = append(findings, r.check(doc, c)...)
			}
		}
	}
	return findings
}

func (r *datasetRefs) isPackage(doc Document) bool {
	return strings.Contains(filepath.ToSlash(doc.File), "/.bino/registry/") || r.pkg.Contains(doc.File)
}

// check returns the findings of one component of doc. A component document
// counts when nothing refers to it, or when a ref keeps the value. A plugin
// document counts only with a ref: without one it may be a source. The build of
// a DocumentArtefact also loads a source that a component names without "$".
func (r *datasetRefs) check(doc Document, c componentRef) []Finding {
	var findings []Finding
	report := func(path, name, message string) {
		findings = append(findings, Finding{
			RuleID: RuleDatasetReference, Message: message, File: doc.File, DocIdx: doc.Position, Path: path, Severity: "error", Dataset: name,
		})
	}
	target := doc.Kind + ":" + doc.Name
	kept, hasRef := r.kept[target]
	for _, b := range boundNames(c) {
		if r.isUnused(doc, c, b.key) {
			continue
		}
		if c.path == "" && !kept[b.key] {
			if r.inMarkdown[target] {
				if !r.rendered && r.sources[b.name] && !isPluginKind(c.kind) {
					continue
				}
			} else if hasRef || isPluginKind(c.kind) {
				continue
			}
		}
		if r.defined(b.name) || r.hasValue(doc, b.name) {
			continue
		}
		what, why, hint := r.describe(b.name, r.takesNoSource(c, b.use))
		if param := parameterIn(b.name); param != "" && r.inMarkdown[target] {
			hint = "; a :ref in Markdown sets no parameter, also not to its default"
		} else if param != "" && doc.Kind == "LayoutPage" && hasDefault(doc, param) {
			hint = "; a ScreenshotArtefact sets no page parameter, also not to its default"
		}
		report(b.path, b.name, fmt.Sprintf("%s %s, so %s%s", what, why, withoutData[b.use], hint))
	}
	if c.ref == "" {
		return findings
	}
	for _, target := range r.byName[c.kind+":"+c.ref] {
		if !r.isPackage(target) {
			continue // reported in the document itself
		}
		for _, tc := range componentsOf(target) {
			if tc.path != "" {
				continue
			}
			for _, b := range boundNames(tc) {
				if replaces(c.spec, b.key) || c.unused[b.key] || r.defined(b.name) || r.hasValue(target, b.name) {
					continue
				}
				what, why, _ := r.describe(b.name, false)
				report(joinLintPath(c.path, "ref"), b.name, fmt.Sprintf("%s %q reads %s, which %s; set spec.%s here", c.kind, c.ref, what, why, b.key))
			}
		}
	}
	return findings
}

// isUnused reports whether no panel reads what c binds with key. For a document
// the refs to it decide that.
func (r *datasetRefs) isUnused(doc Document, c componentRef, key string) bool {
	return c.unused[key] && (c.path != "" || !r.kept[doc.Kind+":"+doc.Name][key])
}

// withTargets returns the spec of c and those of the documents that it refers to.
func (r *datasetRefs) withTargets(c componentRef) []map[string]any {
	specs := []map[string]any{c.spec}
	for _, target := range r.byName[c.kind+":"+c.ref] {
		if all := componentsOf(target); len(all) > 0 {
			specs = append(specs, all[0].spec)
		}
	}
	return specs
}

// hasValue reports whether the first parameter in name has a value in doc: a
// default, a variable of the environment, or one from every ref. Then it is
// another document that writes the same name and has none.
func (r *datasetRefs) hasValue(doc Document, name string) bool {
	param := parameterIn(name)
	target := doc.Kind + ":" + doc.Name
	if param == "" || r.inMarkdown[target] || len(r.refs[target]) == 0 {
		return false
	}
	_, inEnv := config.EnvLookup()(param)
	if inEnv || strings.Contains(name, "${"+param+":") || hasDefault(doc, param) {
		return true
	}
	return !slices.ContainsFunc(r.refs[target], func(c componentRef) bool { return c.params[param] == nil })
}

func hasDefault(doc Document, param string) bool {
	return slices.ContainsFunc(doc.Params, func(p config.LayoutPageParamSpec) bool { return p.Name == param && p.Default != nil })
}

// lacksParameter reports whether f is about a component dataset with a parameter.
// The names of totals can have "${panel.label}", which each panel replaces.
func lacksParameter(f Finding) bool {
	return parameterIn(f.Dataset) != "" && (strings.Contains(f.Path, "spec.dataset") || strings.HasSuffix(f.Message, "set spec.dataset here"))
}

// parameterIn returns the name of the first "${...}" in a dataset name.
func parameterIn(name string) string {
	_, rest, _ := strings.Cut(name, "${")
	param, _, _ := strings.Cut(rest, "}")
	param, _, _ = strings.Cut(param, ":") // an inline default
	return param
}

// defined reports whether the engine finds data under name. It keeps DataSets
// and DataSources in one table list, but only the sources that some component
// binds with "$" are in the page. A render gives every parameter its value, so a
// name that still has one after it stands for nothing.
func (r *datasetRefs) defined(name string) bool {
	if strings.Contains(name, "${") {
		return !r.rendered
	}
	if strings.HasPrefix(name, "inherited-") || strings.HasPrefix(name, "_inline_") {
		return true
	}
	base, isSource := strings.CutPrefix(name, "$")
	return r.sets[base] || r.sources[base] && (isSource || r.bound["$"+base])
}

// takesNoSource reports whether the field of c takes a DataSet only: the dataset
// of a panel, and that of a SmallMultiple with panels.by.
func (r *datasetRefs) takesNoSource(c componentRef, use string) bool {
	if use != "dataset" || c.kind != "SmallMultiple" {
		return use == "panels"
	}
	return slices.ContainsFunc(r.withTargets(c), func(s map[string]any) bool {
		panels, _ := s["panels"].(map[string]any)
		return panels["by"] != nil
	})
}

// describe names the reference, what is wrong with it and the existing name that
// is nearest to it. With setsOnly that is never a DataSource.
func (r *datasetRefs) describe(name string, setsOnly bool) (what, why, hint string) {
	base, isSource := strings.CutPrefix(name, "$")
	what = fmt.Sprintf("DataSet %q", name)
	if isSource && !strings.HasPrefix(name, "${") {
		what = fmt.Sprintf("DataSource %q", base)
	}
	if param := parameterIn(name); param != "" {
		return what, fmt.Sprintf("has no value for the parameter %q", param), ""
	}
	known := make([]string, 0, len(r.sets)+len(r.sources))
	for n := range r.sets {
		known = append(known, n)
	}
	if !setsOnly {
		for n := range r.sources {
			// A plugin document can be a component too. It is a source when
			// something binds it.
			if len(r.byName["DataSource:"+n]) > 0 || r.bound["$"+n] {
				known = append(known, "$"+n)
			}
		}
	}
	slices.Sort(known)
	best, bestDistance := "", max(2, len(base)/3)+1
	for _, k := range known {
		plain := strings.TrimPrefix(k, "$")
		if strings.HasPrefix(plain, "_inline_") {
			continue
		}
		d := editDistance(strings.ToLower(base), strings.ToLower(plain))
		sameKind := strings.HasPrefix(k, "$") == isSource
		if d < bestDistance || d == bestDistance && best != "" && sameKind && strings.HasPrefix(best, "$") != isSource {
			best, bestDistance = k, d
		}
	}
	if best != "" {
		hint = fmt.Sprintf("; did you mean %q?", best)
	}
	return what, "is not defined", hint
}

// editDistance is the Levenshtein distance of two names.
func editDistance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		diagonal := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := diagonal
			if a[i-1] != b[j-1] {
				cost = 1 + min(diagonal, row[j], row[j-1])
			}
			diagonal, row[j] = row[j], cost
		}
	}
	return row[len(b)]
}

// DatasetNames returns the dataset names that the components in checked read,
// some of docs.
func DatasetNames(docs, checked []Document) map[string]bool {
	r := newDatasetRefs(docs, checked, nil)
	out := map[string]bool{}
	for i, doc := range checked {
		for _, c := range r.components[i] {
			for _, b := range boundNames(c) {
				if !r.isUnused(doc, c, b.key) {
					out[b.name] = true
				}
			}
		}
	}
	return out
}

// markdownRefs lists the components that the Markdown of a DocumentArtefact
// names. Such a ref has no spec, so it replaces nothing. A source that cannot be
// read is reported elsewhere.
func markdownRefs(doc Document) []componentRef {
	if doc.Kind != "DocumentArtefact" {
		return nil
	}
	var root struct {
		Spec struct {
			Sources config.SourcesOrStrings `json:"sources"`
		} `json:"spec"`
	}
	if json.Unmarshal(doc.Raw, &root) != nil {
		return nil
	}
	var out []componentRef
	for _, source := range root.Spec.Sources {
		files, err := mdscan.ResolveSourceFiles(filepath.Dir(doc.File), []string{source})
		if err != nil {
			continue
		}
		for _, file := range files {
			content, err := os.ReadFile(file) //nolint:gosec // G304: a source that the project names
			if err != nil {
				continue
			}
			for _, ref := range mdscan.ScanRefs(content) {
				out = append(out, componentRef{kind: ref.Kind, ref: ref.Name, markdown: true})
			}
		}
	}
	return out
}

// componentsOf lists the components of a document: the document when it is one
// itself, and what its layout has inline. The spec of a plugin kind is not
// looked into.
func componentsOf(doc Document) []componentRef {
	var root map[string]any
	if json.Unmarshal(doc.Raw, &root) != nil {
		return nil // Schema validation reports malformed documents.
	}
	if !isPluginKind(doc.Kind) && !layoutKinds[doc.Kind] {
		return nil
	}
	var out []componentRef
	var walk func(c componentRef)
	child := func(v any, path string, unused map[string]bool) {
		node, _ := v.(map[string]any)
		kind, _ := node["kind"].(string)
		if kind == "" {
			return
		}
		componentSpec, _ := node["spec"].(map[string]any)
		ref, _ := node["ref"].(string)
		params, _ := node["params"].(map[string]any)
		walk(componentRef{kind: kind, ref: strings.TrimSpace(ref), spec: componentSpec, path: path, unused: unused, params: params})
	}
	walk = func(c componentRef) {
		if c.kind == "SmallMultiple" {
			c.unused = map[string]bool{"dataset": itemsReplace("dataset", c.spec)}
		}
		out = append(out, c)
		if isPluginKind(c.kind) {
			return
		}
		for _, key := range []string{"children", "nodes"} {
			items, _ := c.spec[key].([]any)
			for i, item := range items {
				child(item, joinLintPath(c.path, "spec."+key+"."+strconv.Itoa(i)), nil)
			}
		}
		if c.kind == "SmallMultiple" {
			child(c.spec["base"], joinLintPath(c.path, "spec.base"), map[string]bool{
				"dataset": true, "sumDataset": itemsReplace("sumDataset", c.spec), "totals": itemsReplace("totals", c.spec),
			})
		}
	}
	rootSpec, _ := root["spec"].(map[string]any)
	walk(componentRef{kind: doc.Kind, spec: rootSpec})
	return out
}

// itemsReplace reports whether the panels of a SmallMultiple are entries of
// panels.items that each have their own value for key. specs are the spec of the
// SmallMultiple and those of its documents; the items of the first one count.
func itemsReplace(key string, specs ...map[string]any) bool {
	var items []any
	for _, s := range specs {
		panels, _ := s["panels"].(map[string]any)
		if panels["by"] != nil {
			return false
		}
		if list, ok := panels["items"].([]any); ok && items == nil {
			items = list
		}
	}
	return len(items) > 0 && !slices.ContainsFunc(items, func(item any) bool {
		panel, _ := item.(map[string]any)
		if key == "dataset" {
			name, _ := panel["dataset"].(string)
			return name == ""
		}
		itemSpec, _ := panel["spec"].(map[string]any)
		return !replaces(itemSpec, key)
	})
}

// replaces reports whether fields, merged over another spec, give the dataset name
// of key a new value. Objects merge field by field.
func replaces(fields map[string]any, key string) bool {
	v, ok := fields[key]
	field := map[string]string{"totals": "dataset", "panels": "items"}[key]
	if object, isObject := v.(map[string]any); isObject && field != "" {
		_, ok = object[field]
	}
	return ok
}

// layoutKinds are the built-in documents that are a component or hold some.
var layoutKinds = map[string]bool{
	"LayoutPage": true, "LayoutCard": true, "Grid": true, "Tree": true, "SmallMultiple": true, "Text": true, "Table": true,
	"ChartStructure": true, "ChartTime": true, "ChartScatter": true, "ChartBubble": true, "ChartBullet": true,
}

// boundNames returns the dataset names in the spec of a component.
func boundNames(c componentRef) []boundName {
	var out []boundName
	add := func(key, use, path string, v any) {
		s, _ := v.(string)
		for _, name := range strings.Split(s, ",") { // the engine splits it too
			if name = strings.TrimSpace(name); name != "" {
				out = append(out, boundName{key, use, joinLintPath(c.path, "spec."+path), name})
			}
		}
	}
	add("dataset", "dataset", "dataset", c.spec["dataset"])
	list, _ := c.spec["dataset"].([]any)
	for i, v := range list {
		add("dataset", "dataset", "dataset."+strconv.Itoa(i), v)
	}
	add("sumDataset", "sumDataset", "sumDataset", c.spec["sumDataset"])
	totals, _ := c.spec["totals"].(map[string]any)
	add("totals", "totals", "totals.dataset", totals["dataset"])
	if c.kind == "SmallMultiple" {
		panels, _ := c.spec["panels"].(map[string]any)
		items, _ := panels["items"].([]any)
		for i, item := range items {
			panel, _ := item.(map[string]any)
			path := "panels.items." + strconv.Itoa(i)
			add("panels", "panels", path+".dataset", panel["dataset"])
			itemSpec, _ := panel["spec"].(map[string]any)
			add("panels", "sumDataset", path+".spec.sumDataset", itemSpec["sumDataset"])
			totals, _ := itemSpec["totals"].(map[string]any)
			add("panels", "totals", path+".spec.totals.dataset", totals["dataset"])
		}
	}
	return out
}

// locate fills the line and column of findings from the manifest files.
func locate(findings []Finding) {
	files := map[string][]*yaml.Node{}
	for i := range findings {
		f := &findings[i]
		nodes, ok := files[f.File]
		if !ok {
			if text, err := os.ReadFile(f.File); err == nil {
				parsed, _ := spec.ParseYAMLNodes(string(text)) //nolint:errcheck // a broken file yields no nodes
				nodes = spec.ManifestNodes(parsed)
			}
			files[f.File] = nodes
		}
		if f.DocIdx < 1 || f.DocIdx > len(nodes) {
			continue
		}
		if line, column, ok := spec.ResolvePathPosition(nodes[f.DocIdx-1], f.Path); ok {
			f.Line, f.Column = line, column
		}
	}
}
