package config

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/report/period"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

// serve parses the manifests once, with a marker for each reference to a
// query parameter, and puts the values of a request into the parsed scalars.
// A value is data: it never becomes a key, an entry, a document or a reference.

// QueryValue is a value that a request sent for a query parameter.
type QueryValue struct {
	Text string
	// Limited is true when the type or the static options of the parameter
	// limit the value.
	Limited bool
	// List has the values of a parameter that takes more than one, also when
	// only one is chosen, and one empty value when none is. Text has them joined.
	List []string
}

// ListValue is the value of a parameter that takes more than one.
func ListValue(list []string, limited bool) QueryValue {
	return QueryValue{Text: strings.Join(list, ", "), List: list, Limited: limited}
}

// QueryValues are the values of the query parameters in one request, by the
// name of the reference (NAME, NAME_max, NAME_LABEL).
type QueryValues struct {
	Sent     map[string]QueryValue
	Defaults map[string]string // the author's defaults, also of the sent ones
	// RangeEnds are the options.max of the number_range parameters, by NAME_max.
	// They count when nothing else has a value.
	RangeEnds map[string]string
	// Lists is set to find the places that do not take a list, see ListCheck.
	Lists *ListCheck
}

// ListCheck collects the places that do not take a list of values. With it in
// QueryValues, Fill and ExpandDocument do not refuse a value: the place stays
// empty, so the rest of the documents is read too.
type ListCheck struct{ Places []ListPlace }

// ListPlace is a field of a document that does not take a list of values.
type ListPlace struct {
	File, Kind, Doc string
	Position        int
	Path            string // of the field, like spec.query
	Name            string // the reference, see QueryValues
	Param           string // the param of the document that has the list, when the field has ${Param} and not ${Name}
	IsSQL           bool   // a query or a filter, it takes a list in another form
}

func (c *ListCheck) add(doc Document, refused []usedValue) {
	docName, _, _ := strings.Cut(doc.Name, "#") // the values of its params follow the name of a page
	for _, r := range refused {
		_, isQuery := queryPlaces[r.at]
		place := ListPlace{
			File: doc.File, Kind: doc.Kind, Doc: docName, Position: doc.Position,
			Path: r.path, Name: r.name, Param: r.param, IsSQL: isQuery && r.at != placePRQL,
		}
		if !slices.Contains(c.Places, place) {
			c.Places = append(c.Places, place)
		}
	}
}

// RefusedValueError reports request values that their place in a manifest
// does not take.
type RefusedValueError struct {
	Names []string // the references, see QueryValues
}

func (e *RefusedValueError) Error() string {
	return "value not allowed for query parameter " + strings.Join(e.Names, ", ")
}

func refusedValues(names []string) error {
	names = slices.Clone(names)
	slices.Sort(names)
	return &RefusedValueError{Names: slices.Compact(names)}
}

// A marker stands for a reference in the parsed manifests. Its characters are
// no text in Unicode, and a request value must not hold them (see ValidRequestText).
const (
	markerStart = "\uFDD0"
	markerEnd   = "\uFDD1"
	plainScalar = "\uFDD2" // in front of a scalar without quotes
	flowScalar  = "\uFDD3" // the same, as an entry of a [...] list
	markerRunes = markerStart + markerEnd + plainScalar + flowScalar
)

// markerPattern matches name, inline default in hex, and how the scalar was
// written: in double or single quotes, or the plain reference alone. With ":l"
// it stands for no value, it notes a request value in the label of a panel. With
// ":v" it stands for the labels in hex, one for each chosen value of name.
var markerPattern = regexp.MustCompile(markerStart + `([A-Za-z_][A-Za-z0-9_]*)(\.[0-9a-f]*)?(:[dsplv])?` + markerEnd)

// ValidRequestText reports whether s can be used as a request value.
func ValidRequestText(s string) bool { return !strings.ContainsAny(s, "\x00"+markerRunes) }

// QueryReference returns text that takes the value of the query parameter
// name when a document is filled for a request.
func QueryReference(name string) string { return markerStart + name + markerEnd }

// reference is a parsed marker.
type reference struct {
	name   string
	inline *string // the default of ${NAME:default}
	// The author's value is YAML text, in these quotes.
	isYAML bool
	quote  string
	isNote bool // no value, see markerPattern
	labels []string
}

// replaceReferences calls replace for each marker in s.
func replaceReferences(s string, replace func(ref reference, raw string) string) string {
	if !strings.Contains(s, markerStart) {
		return s
	}
	return markerPattern.ReplaceAllStringFunc(s, func(raw string) string {
		m := markerPattern.FindStringSubmatch(raw)
		ref := reference{name: m[1], isYAML: m[3] != "", quote: map[string]string{":d": `"`, ":s": "'"}[m[3]], isNote: m[3] == ":l"}
		if m[2] != "" {
			if inline, err := hex.DecodeString(m[2][1:]); err == nil {
				text := string(inline)
				ref.inline = &text
			}
		}
		if m[3] == ":v" && ref.inline != nil {
			ref.labels = strings.Split(*ref.inline, "\x00")
		}
		return replace(ref, raw)
	})
}

// resolvedValue is what a reference stands for.
type resolvedValue struct {
	QueryValue
	sent  bool // from the request, else the author's text
	found bool
}

// resolve returns the value of ref: the request, the default of the query
// parameter, the environment, the inline default, the end of the range, empty.
func (v QueryValues) resolve(ref reference) resolvedValue {
	if sent, ok := v.Sent[ref.name]; ok {
		if ref.labels != nil {
			sent = ListValue(ref.labels, sent.Limited)
		}
		return resolvedValue{QueryValue: sent, sent: true, found: true}
	}
	return v.resolveAuthor(ref)
}

// resolveAuthor is resolve without the request.
func (v QueryValues) resolveAuthor(ref reference) resolvedValue {
	text, found := ChainLookup(MapLookup(v.Defaults), EnvLookup())(ref.name)
	if !found && ref.inline != nil {
		text, found = *ref.inline, true
	}
	if !found {
		text, found = v.RangeEnds[ref.name]
	}
	return resolvedValue{QueryValue: QueryValue{Text: ref.unquote(text)}, found: found}
}

// unquote returns the value of text, the author's text at the place of ref.
func (ref reference) unquote(text string) string {
	if ref.isYAML {
		var unquoted string
		if yaml.Unmarshal([]byte(ref.quote+text+ref.quote), &unquoted) == nil {
			return unquoted
		}
	}
	return text
}

// text fills s with the values as they are.
func (v QueryValues) text(s string) string {
	return replaceReferences(s, func(ref reference, _ string) string {
		if ref.isNote {
			return ""
		}
		return v.resolve(ref).Text
	})
}

// RequestTemplates are the manifests of the startup load, ready to take the
// values of a request.
type RequestTemplates struct {
	docs     []requestTemplate
	provider KindProvider
}

// requestTemplate is one parsed document with its markers.
type requestTemplate struct {
	doc  Document // of the startup load
	tree map[string]any
	raw  json.RawMessage // set when the document has no marker
}

// documentRequest ties a document that takes params to the request it was
// filled for. The params are expanded later, so it keeps the markers.
type documentRequest struct {
	tree     map[string]any
	values   QueryValues
	artefact *spec.ConstraintContext // see filler
	refused  []usedValue             // values that the document does not take, an error when it is drawn
}

// NewRequestTemplates parses the manifests of docs, the startup load, again
// from the text that load has read. names are the references to query parameters.
// open are names for OpenReferences, nil when nobody asks for them.
func NewRequestTemplates(docs []Document, names, open map[string]struct{}, provider KindProvider) (*RequestTemplates, error) {
	t := &RequestTemplates{provider: provider}
	sameName := make(map[[2]string]int)
	for _, doc := range docs {
		sameName[[2]string{doc.Kind, doc.Name}]++
	}
	var file string
	var trees []map[string]any
	for _, doc := range docs {
		if IsGeneratedInline(doc) {
			continue
		}
		if doc.File != file {
			var err error
			if trees, err = parseTemplates(doc.source, names, open, provider); err != nil {
				return nil, &DocumentError{Op: "decode", File: doc.File, Err: fmt.Errorf("with references to query parameters: %w", err)}
			}
			file = doc.File
		}
		if doc.Position < 1 || doc.Position > len(trees) {
			return nil, &DocumentError{Op: "decode", File: doc.File, Position: doc.Position, Err: errors.New("a reference to a query parameter changes the documents of the file")}
		}
		tmpl := requestTemplate{doc: doc, tree: trees[doc.Position-1]}
		raw, err := json.Marshal(tmpl.tree)
		if err != nil {
			return nil, &DocumentError{Op: "marshal", File: doc.File, Position: doc.Position, Err: err}
		}
		if !strings.Contains(string(raw), markerStart) {
			tmpl.raw = raw
		}
		tmpl.doc.varies = tmpl.raw == nil || sameName[[2]string{doc.Kind, doc.Name}] > 1
		t.docs = append(t.docs, tmpl)
	}
	return t, nil
}

// parseTemplates decodes the documents of a manifest file as the loader does,
// with markers for the references to names and to open.
func parseTemplates(source string, names, open map[string]struct{}, provider KindProvider) ([]map[string]any, error) {
	fileParams := collectParamNamesFromYAML(source)
	text, _ := ExpandVars(markReferences(markReferences(source, names, open), fileParams, nil), func(name string) (string, bool) {
		if _, ok := fileParams[name]; ok {
			return "${" + name + "}", true
		}
		return EnvLookup()(name)
	})
	forRequest := func(ref reference) bool {
		_, isName := names[ref.name]
		_, isOpen := open[ref.name]
		return isName || isOpen && ref.inline == nil
	}

	var trees []map[string]any
	decoder := yaml.NewDecoder(strings.NewReader(text))
	for {
		tree, err := decodeMarked(decoder, provider)
		if errors.Is(err, io.EOF) {
			return trees, nil
		} else if err != nil {
			return nil, err
		}
		if len(tree) == 0 {
			continue
		}
		trees = append(trees, resolveParams(tree, EnvLookup(), forRequest))
	}
}

// decodeMarked reads the next document of a text with markers.
func decodeMarked(decoder *yaml.Decoder, provider KindProvider) (tree map[string]any, err error) {
	var node yaml.Node
	if err := decoder.Decode(&node); err != nil {
		return nil, err
	}
	markScalars(&node, false)
	mappingTexts(&node, provider)
	spec.PlainDays(&node)
	err = node.Decode(&tree)
	return tree, err
}

func mappingTexts(node *yaml.Node, provider KindProvider) {
	spec.MappingTexts(node, func(kind string) bool { return IsDataSourceKind(kind, provider) })
}

// decodeScalars decodes text, which is at at, as decodeMarked does.
func decodeScalars(text string, at place, out any) error {
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(text), &node); err != nil {
		return err
	}
	if at == placeMapping || at == placeCondition || at == placeBound {
		spec.ScalarTexts(&node)
	}
	spec.PlainDays(&node)
	return node.Decode(out)
}

// markReferences replaces each ${NAME} and ${NAME:default} of names by its marker,
// and each ${NAME} of open. An inline default there can be YAML, with keys.
func markReferences(text string, names, open map[string]struct{}) string {
	var b strings.Builder
	last := 0
	for _, m := range VarRefs(text) {
		name := text[m[2]:m[3]]
		_, isName := names[name]
		if _, isOpen := open[name]; !isName && (!isOpen || m[4] >= 0) {
			continue
		}
		b.WriteString(text[last:m[0]] + markerStart + name)
		if m[4] >= 0 {
			b.WriteString("." + hex.EncodeToString([]byte(text[m[4]:m[5]])))
		}
		b.WriteString(markerEnd)
		last = m[1]
	}
	return b.String() + text[last:]
}

// markScalars notes on each scalar with a marker how it was written. A scalar
// without quotes gets its type only when the value is in.
func markScalars(node *yaml.Node, inFlow bool) {
	for i, child := range node.Content {
		isKey := node.Kind == yaml.MappingNode && i%2 == 0
		if child.Kind != yaml.ScalarNode {
			markScalars(child, child.Kind == yaml.SequenceNode && child.Style&yaml.FlowStyle != 0)
			continue
		}
		if !strings.Contains(child.Value, markerStart) {
			continue
		}
		if child.Style&yaml.TaggedStyle != 0 && child.Tag != "!!str" {
			child.Tag, child.Style = "", 0 // the marker is no !!int
		}
		switch {
		case child.Style&yaml.DoubleQuotedStyle != 0:
			child.Value = strings.ReplaceAll(child.Value, markerEnd, ":d"+markerEnd)
		case child.Style&yaml.SingleQuotedStyle != 0:
			child.Value = strings.ReplaceAll(child.Value, markerEnd, ":s"+markerEnd)
		case child.Style != 0 || isKey:
			// a block scalar, a tag or a key: always a string
		case inFlow:
			child.Value = flowScalar + child.Value
		default:
			child.Value = plainScalar + child.Value
		}
	}
}

// resolveParams puts text in place of the markers in a document. A param of the
// document itself becomes ${NAME}, because its value comes later. Any other
// reference takes the value of lookup or its inline default, and without both
// it becomes ${NAME} too. Those that forRequest wants stay markers.
func resolveParams(doc map[string]any, lookup LookupFunc, forRequest func(ref reference) bool) map[string]any {
	own := declaredParamNames(doc)
	resolved, _ := mapStrings(doc, func(s string) string { //nolint:errcheck // a map stays a map
		if !strings.Contains(s, markerStart) {
			return s
		}
		out := replaceReferences(s, func(ref reference, raw string) string {
			if _, isOwn := own[ref.name]; !isOwn {
				if forRequest != nil && forRequest(ref) {
					return raw
				}
				if text, ok := lookup(ref.name); ok {
					return ref.unquote(text)
				}
				if ref.inline != nil {
					return ref.unquote(*ref.inline)
				}
			}
			return "${" + ref.name + "}"
		})
		if !strings.Contains(out, markerStart) {
			out = strings.Trim(out, plainScalar+flowScalar)
		}
		return out
	}).(map[string]any)
	return resolved
}

// mapStrings returns node with change applied to each key and string.
func mapStrings(node any, change func(s string) string) any {
	switch v := node.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		// Markers sort last. So a key that is written out wins over a reference
		// that becomes the same key, and not a random one.
		for _, key := range slices.Backward(slices.Sorted(maps.Keys(v))) {
			out[change(key)] = mapStrings(v[key], change)
		}
		return out
	case map[any]any: // with a key that is no string, like a year
		out := make(map[any]any, len(v))
		for key, child := range v {
			if s, ok := key.(string); ok {
				key = change(s)
			}
			out[key] = mapStrings(child, change)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = mapStrings(child, change)
		}
		return out
	case string:
		return change(v)
	default:
		return node
	}
}

// LayoutPages returns the layoutPages of a route of the LiveReportArtefact
// live, with the entry params for this request. Pages, count and order stay
// those of pages, the startup load.
func (t *RequestTemplates) LayoutPages(live, route string, pages LayoutPagesOrRefs, values QueryValues) LayoutPagesOrRefs {
	i := slices.IndexFunc(t.docs, func(d requestTemplate) bool {
		return d.doc.Kind == "LiveReportArtefact" && d.doc.Name == live
	})
	if i < 0 || t.docs[i].raw != nil {
		return pages
	}
	var tmpl struct {
		Spec struct {
			Routes map[string]struct {
				LayoutPages LayoutPagesOrRefs `json:"layoutPages"`
			} `json:"routes"`
		} `json:"spec"`
	}
	raw, err := json.Marshal((&filler{}).keep(t.docs[i].tree))
	if err != nil || json.Unmarshal(raw, &tmpl) != nil || len(tmpl.Spec.Routes[route].LayoutPages) != len(pages) {
		return pages
	}
	pages = slices.Clone(pages)
	for i, entry := range tmpl.Spec.Routes[route].LayoutPages {
		if len(entry.Params) == 0 {
			continue
		}
		params := make(map[string]string, len(entry.Params))
		for name, value := range entry.Params {
			refs, found := 0, false
			filled := replaceReferences(value, func(ref reference, _ string) string {
				v := values.resolve(ref)
				refs++
				found = found || v.found
				return v.Text
			})
			if refs > 0 && !found && filled == "" {
				continue // no value at all: the default of the page counts
			}
			params[name] = value
		}
		pages[i].Params = params
	}
	return pages
}

// Fill returns the documents with the values of a request. It returns a
// *RefusedValueError when a place does not take a request value. A page or a
// component may not be a part of the response, so its error comes later, from
// ExpandDocument or RefusedValues. kind and name are the artefact of the route,
// see ServeConstraintContext, or empty: what the constraints leave out does not
// refuse a value.
func (t *RequestTemplates) Fill(ctx context.Context, values QueryValues, kind, name string) ([]Document, error) {
	var validator *schema.Validator
	if vp, ok := t.provider.(DocumentValidatorProvider); ok {
		v, err := vp.DocumentValidator(ctx)
		if err != nil {
			return nil, err
		}
		validator = v
	}

	docs := make([]Document, 0, len(t.docs))
	constraintCtx := t.constraintContext(kind, name, values, validator)
	var refused, used []usedValue
	for i := range t.docs {
		f := &filler{values: values, artefact: constraintCtx}
		if doc := t.docs[i].doc; doc.Kind == "LiveReportArtefact" && (doc.Kind != kind || doc.Name != name) {
			f.values.Sent = nil // the route does not read its labels
		}
		doc, err := t.fillDocument(&t.docs[i], f, validator)
		docs = append(docs, doc)
		if values.Lists != nil {
			values.Lists.add(doc, f.refused)
			continue
		}
		if err != nil && len(f.refused) == 0 {
			return nil, err
		}
		refused = append(refused, f.refused...)
		used = append(used, f.used...)
	}
	if len(refused) > 0 {
		return nil, refusedValues(namesOf(refused))
	}

	docs, err := MaterializeInlineDefinitions(docs)
	if err == nil {
		err = ValidateDocuments(docs)
	}
	if err != nil {
		if len(used) > 0 { // the author's values passed at startup
			return nil, refusedValues(namesOf(used))
		}
		return nil, err
	}
	passConditionValues(docs)
	for i := range docs {
		if doc := &docs[i]; doc.request != nil && len(doc.Params) > 0 {
			var filled any
			if err := json.Unmarshal(doc.Raw, &filled); err != nil {
				return nil, err
			}
			doc.request.tree, _ = withInlineNames(doc.request.tree, filled).(map[string]any) //nolint:errcheck // a map stays a map
		}
	}
	return docs, nil
}

// passConditionValues gives the DataSets that were inline in a document the
// values in their conditions.
func passConditionValues(docs []Document) {
	for i := range docs {
		doc := &docs[i]
		if doc.Kind != "DataSet" || doc.Position > 0 {
			continue
		}
		position, path := holderOf(*doc)
		for _, holder := range docs {
			if holder.File != doc.File || holder.Position != position {
				continue
			}
			// The path has an index also for the one DataSet that is no list.
			for _, at := range []string{path, strings.TrimSuffix(path, ".0")} {
				for _, value := range holder.conditionValues {
					if field, ok := strings.CutPrefix(value.path, at+"."); ok {
						value.path = "spec." + field
						doc.conditionValues = append(doc.conditionValues, value)
					}
				}
			}
		}
	}
}

// ServeConstraintContext returns what serve checks constraints against on a
// route of doc: its ReportArtefact, or the LiveReportArtefact when the route has
// layoutPages. The LiveReportArtefact is not what the constraints were written
// for, so what it cannot decide stays in.
func ServeConstraintContext(doc Document) (*spec.ConstraintContext, error) {
	fields, err := spec.ToMap(doc.Raw)
	if err != nil {
		return nil, err
	}
	return &spec.ConstraintContext{
		Labels:       doc.Labels,
		Spec:         fields,
		Mode:         spec.ModeServe,
		ArtefactKind: "report",
		KeepUnknown:  doc.Kind == "LiveReportArtefact",
	}, nil
}

// AssetsForServe returns the Assets with name that the constraints keep for
// live, for an image that belongs to no route. Each has an address of its own
// when the project has several of the name, because a route can show another one.
func AssetsForServe(docs []Document, live Document, name string) ([]Document, error) {
	constraintCtx, err := ServeConstraintContext(live)
	if err != nil {
		return nil, err
	}
	constraintCtx.KeepUnknown = false
	var kept []Document
	count := 0
	for _, doc := range docs {
		if doc.Kind != "Asset" || doc.Name != name {
			continue
		}
		count++
		match, err := spec.EvaluateParsedConstraintsWithContext(doc.Constraints, constraintCtx, doc.Kind, doc.Name)
		if err != nil {
			return nil, err
		}
		if match {
			kept = append(kept, doc)
		}
	}
	for i := range kept {
		kept[i].varies = count > 1
	}
	return kept, nil
}

// constraintContext returns what the pipeline checks constraints against when
// it renders a route of the artefact, or nil without one.
func (t *RequestTemplates) constraintContext(kind, name string, values QueryValues, validator *schema.Validator) *spec.ConstraintContext {
	i := slices.IndexFunc(t.docs, func(d requestTemplate) bool {
		return d.doc.Kind == kind && d.doc.Name == name
	})
	if i < 0 {
		return nil
	}
	doc, err := t.fillDocument(&t.docs[i], &filler{values: values}, validator)
	if err != nil {
		return nil // Fill reports it
	}
	constraintCtx, err := ServeConstraintContext(doc)
	if err != nil {
		return nil
	}
	return constraintCtx
}

// fillDocument fills one document. Refused values are in f afterwards.
func (t *RequestTemplates) fillDocument(tmpl *requestTemplate, f *filler, validator *schema.Validator) (Document, error) {
	doc := tmpl.doc
	if _, ok := ParamCapableKinds[doc.Kind]; ok {
		doc.request = &documentRequest{tree: tmpl.tree, values: f.values, artefact: f.artefact}
	}
	if tmpl.raw != nil {
		doc.Raw = tmpl.raw
		return doc, nil
	}

	raw, err := json.Marshal(f.fill(tmpl.tree, documentPlace(doc.Kind, t.provider), ""))
	if err != nil {
		f.always = true
		f.refuseFor(err)
		return doc, &DocumentError{Op: "marshal", File: doc.File, Position: doc.Position, Err: err}
	}
	doc.Raw = raw

	switch {
	case len(f.refused) > 0:
	case validator != nil:
		err = spec.ValidateDocumentWith(validator, raw)
	case !IsPluginKind(doc.Kind, t.provider):
		err = spec.ValidateDocument(raw)
	default:
	}
	if err != nil {
		f.refuseFor(err)
	}
	if doc.Kind == "DataSet" && slices.ContainsFunc(f.used, func(u usedValue) bool { return u.at == placePeriod }) {
		doc.periodValues = namesOf(f.used)
	}
	for _, u := range f.used {
		if u.at == placeCondition || u.at == placeBound {
			doc.conditionValues = append(doc.conditionValues, u)
		}
	}
	var header documentHeader
	headerErr := json.Unmarshal(raw, &header)
	if headerErr == nil {
		doc.Name, doc.Labels, doc.Params = header.Metadata.Name, header.Metadata.Labels, header.Metadata.Params
		doc.Constraints, headerErr = spec.ParseMixedConstraints(header.Metadata.Constraints)
	}
	if headerErr != nil {
		f.always = true
		f.refuseFor(headerErr)
		err = headerErr
	}
	if len(f.refused) > 0 && !f.refusedAlways && doc.request != nil {
		doc.request.refused, f.refused = f.refused, nil
		return doc, nil
	}
	if err != nil {
		return doc, fmt.Errorf("%s document %d: %w", doc.File, doc.Position, err)
	}
	return doc, nil
}

// WithValues returns docs, the result of Fill, with the values also in the
// params that Fill leaves to ExpandDocument.
func WithValues(docs []Document, values QueryValues) ([]Document, error) {
	docs = slices.Clone(docs)
	for i := range docs {
		if !strings.Contains(string(docs[i].Raw), markerStart) {
			continue
		}
		tree, err := decodeJSON(docs[i].Raw)
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(mapStrings(tree, values.text))
		if err != nil {
			return nil, err
		}
		docs[i].Raw = raw
	}
	return docs, nil
}

// withInlineNames returns tree with the generated names of its inline
// datasets, taken from filled, the document they were materialized in.
func withInlineNames(tree, filled any) any {
	switch v := tree.(type) {
	case map[string]any:
		other, ok := filled.(map[string]any)
		if !ok {
			return tree
		}
		out := make(map[string]any, len(v))
		for key, child := range v {
			if key == "dataset" && hasObject(child) && !hasObject(other[key]) {
				out[key] = other[key]
				continue
			}
			out[key] = withInlineNames(child, other[key])
		}
		return out
	case []any:
		other, ok := filled.([]any)
		if !ok || len(other) != len(v) {
			return tree
		}
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = withInlineNames(child, other[i])
		}
		return out
	default:
		return tree
	}
}

// hasObject reports whether a dataset field holds an inline definition.
func hasObject(dataset any) bool {
	if list, ok := dataset.([]any); ok {
		return slices.ContainsFunc(list, hasObject)
	}
	_, ok := dataset.(map[string]any)
	return ok
}

// place is what a manifest field does with its text.
type place int

const (
	placeDocument      place = iota
	placeMetadata            // metadata of a document or a child
	placeParams              // metadata.params
	placeComponent           // the spec of a component, a page or an artefact, and every field in it that is not known: a name or a setting
	placeSmallMultiple       // the spec of a SmallMultiple
	placePanels              // its panels
	placePanelLabel          // the label of a panel: text that the renderer puts into other fields
	placeText                // only shown as text: more values at once are joined
	placeData                // as placeText, but one value only: it is compared with the data or sets a format
	placeTranslations        // the spec of an Internationalization
	placeDataSet             // a dataset: a name or an inline definition
	placeConstants           // constants of a DataSet: data
	placePeriod              // period or periods of a DataSet: only what the grammar of a period takes
	placeMapping             // mapping of a DataSet: columns and settings, no request value
	placeWhere               // where, negate or count of a mapping: below it are conditions, itself it takes no request value
	placeCondition           // a value of the data in a where or a negate: any text, and more values at once as a list
	placeBound               // from or to there: any text, but one value only
	placeDataSource          // a DataSource: a name or an inline definition
	placeName                // opens or names something
	placeAuthor              // takes no request value, the author's value stays
	placeLive                // a LiveReportArtefact or its metadata: only the labels take a request value
	placeQuery               // query of a DataSet
	placePRQL                // prql of a DataSet
	placePostgres            // query of a postgres_query or gateway DataSource
	placeMySQL               // query of a mysql_query DataSource
	placeFilter              // filter of a component
)

var queryPlaces = map[place]queryLang{
	placeQuery: langDuckDB, placePRQL: langPRQL, placePostgres: langPostgres, placeMySQL: langMySQL, placeFilter: langAlaSQL,
}

// textFields are the component fields that are only shown as text.
var textFields = map[string]bool{
	"value": true, "text": true, "title": true, "chartTitle": true, "caption": true, "label": true, "description": true,
	"footerText": true, "messageText": true, "markText": true, "sumTitle": true, "totalTitle": true, "titleBusinessUnit": true,
	"author": true, "subject": true, "keywords": true,
}

// dataFields are the component fields that name rows of the data, or that set
// units, dates and headers. The engine never makes them a part of a query.
var dataFields = map[string]bool{
	"valueSuffix": true, "titleMeasures": true, "titleDateStart": true, "titleDateEnd": true,
	"columnHeaders": true, "rowHeaders": true, "unit": true, "measureUnit": true,
	"thereof": true, "partof": true, "columnthereof": true, "ratios": true, "points": true, "point": true, "panel": true,
	"italicCategories": true, "exclude": true,
}

// documentPlace is the place of the spec of a document.
func documentPlace(kind string, provider KindProvider) specPlace {
	switch kind {
	case "DataSet":
		return specPlace{placeDocument, placeDataSet}
	case "DataSource":
		return specPlace{placeDocument, placeDataSource}
	case "ConnectionSecret", "Asset":
		return specPlace{placeDocument, placeName}
	case "Internationalization":
		return specPlace{placeDocument, placeTranslations}
	case "SmallMultiple":
		return specPlace{placeDocument, placeSmallMultiple}
	case "LiveReportArtefact":
		return specPlace{at: placeLive}
	case "DocumentArtefact", "ScreenshotArtefact", "SigningProfile":
		return specPlace{placeAuthor, placeAuthor}
	default:
		if provider != nil {
			if info, ok := provider.GetKind(kind); ok && info.Category == KindCategoryDataSource {
				return specPlace{placeDocument, placeName}
			}
		}
		return specPlace{placeDocument, placeComponent}
	}
}

// specPlace is a place, with the place of the spec below a document.
type specPlace struct{ at, spec place }

// field returns the place of the field key of the object parent at p.
func (p specPlace) field(key string, parent map[string]any) specPlace {
	in := func(at place) specPlace { return specPlace{at: at} }
	switch p.at {
	case placeDocument:
		switch key {
		case "spec":
			return in(p.spec)
		case "metadata":
			return in(placeMetadata)
		default:
			return in(placeAuthor)
		}
	case placeMetadata:
		switch key {
		case "params":
			return in(placeParams)
		case "description":
			return in(placeText)
		case "annotations":
			return in(placeData)
		default:
			return in(placeName)
		}
	case placeLive:
		switch key {
		case "metadata":
			return p
		case "labels":
			return in(placeName)
		default:
			return in(placeAuthor)
		}
	case placeParams:
		switch key {
		case "description":
			return in(placeText)
		case "value", "label": // the document can use them in any place
			return in(placeData)
		default:
			return p
		}
	case placeTranslations:
		if key == "content" {
			return in(placeText)
		}
		return in(placeData)
	case placeComponent:
		switch {
		case key == "filter":
			return in(placeFilter)
		case key == "dataset" || key == "sumDataset":
			return in(placeDataSet)
		case key == "metadata":
			return in(placeMetadata)
		case key == "filename" || key == "signingProfile":
			return in(placeAuthor) // only used by a build
		case textFields[key]:
			return in(placeText)
		case dataFields[key], key == "labels" && parent["measure"] != nil: // share.labels names points
			return in(placeData)
		case key == "spec" && parent["kind"] == "SmallMultiple":
			return in(placeSmallMultiple)
		default:
			return p
		}
	case placeSmallMultiple:
		if key == "panels" {
			return in(placePanels)
		}
		return in(placeComponent).field(key, parent)
	case placePanels:
		switch key {
		case "items", "overrides":
			return p
		case "label":
			return in(placePanelLabel)
		case "value": // of an override, it picks a panel
			return in(placeData)
		default:
			return in(placeComponent).field(key, parent)
		}
	case placeDataSet:
		switch key {
		case "query":
			return in(placeQuery)
		case "prql":
			return in(placePRQL)
		case "source", "dependencies":
			return in(placeDataSource)
		case "constants":
			return in(placeConstants)
		case "period", "periods":
			return in(placePeriod)
		case "where":
			return in(placeWhere)
		case "mapping":
			return in(placeMapping)
		default:
			return in(placeName)
		}
	case placeMapping:
		switch key {
		case "where", "negate", "count":
			return in(placeWhere)
		default:
			return p
		}
	case placeWhere:
		return in(placeCondition)
	case placeCondition:
		if key == "from" || key == "to" {
			return in(placeBound)
		}
		return p
	case placeDataSource:
		if key != "query" {
			return in(placeName)
		}
		switch parent["type"] {
		case "postgres_query", "gateway":
			return in(placePostgres)
		case "mysql_query":
			return in(placeMySQL)
		default:
			return in(placeName)
		}
	case placeConstants:
		if key == "spec" { // constants.spec.<kind>.<field> sets a field of a component
			return in(placeComponent)
		}
		return p
	case placeQuery, placePRQL, placePostgres, placeMySQL, placeFilter:
		return in(placeName) // {$file: ...}
	default:
		return p
	}
}

// filler puts the values of a request into a document.
type filler struct {
	values QueryValues
	// params expands the ${NAME} references of a document that takes params.
	params LookupFunc

	// artefact is what the constraints are checked against, nil when they do not count.
	artefact *spec.ConstraintContext

	// always is set for a part of the document that counts in every request,
	// also when the document is not drawn: its metadata and its inline datasets.
	always bool

	refused       []usedValue
	refusedAlways bool // one of refused is in such a part
	used          []usedValue
}

// usedValue notes where a request value went, or where it was refused.
type usedValue struct {
	path, name string
	param      string // see ListPlace
	at         place
	always     bool
	texts      []string // in a condition or a bound: what stands there now
}

func namesOf(values []usedValue) []string {
	names := make([]string, len(values))
	for i, v := range values {
		names[i] = v.name
	}
	return names
}

func (f *filler) refuse(values ...usedValue) {
	for _, v := range values {
		f.refused = append(f.refused, v)
		f.refusedAlways = f.refusedAlways || f.always || v.always
	}
}

// usedAt returns the request values used at path or below.
func (f *filler) usedAt(path string) []usedValue {
	var used []usedValue
	for _, u := range f.used {
		if path == "" || u.path == path || strings.HasPrefix(u.path, path+".") {
			used = append(used, u)
		}
	}
	return used
}

// refuseFor refuses the values that err is about, or all when that is not known.
func (f *filler) refuseFor(err error) {
	var schemaErr *spec.SchemaValidationError
	var used []usedValue
	if errors.As(err, &schemaErr) {
		for _, issue := range schemaErr.Errors {
			for _, u := range f.usedAt(issue.Field) {
				if f.values.Lists == nil || u.path == issue.Field { // the issue can be about the other values
					used = append(used, u)
				}
			}
		}
	}
	if len(used) == 0 && f.values.Lists == nil {
		used = f.usedAt("")
	}
	f.refuse(used...)
}

// fill returns node with the values in. The template is not changed.
func (f *filler) fill(node any, at specPlace, path string) any {
	switch v := node.(type) {
	case map[string]any:
		before := *f
		if !f.always && (at.at == placeDataSet || path == "metadata") {
			f.always = true
			defer func() { f.always = false }()
		}
		out := make(map[string]any, len(v))
		_, isRef := v["ref"]
		_, isPage := v["page"]
		for key, child := range v {
			below := strings.TrimPrefix(path+"."+key, ".")
			filledKey := f.key(key, at, below)
			switch {
			case key == "params" && (isRef || isPage) && (at.at == placeComponent || at.at == placeAuthor),
				key == "default" && at.at == placeParams:
				// The document that takes the params fills the values.
				out[filledKey] = f.keep(child)
			default:
				out[filledKey] = f.fill(child, at.field(key, v), below)
				if at.at == placeDataSet {
					f.checkPeriod(key, out[filledKey], below)
					f.checkDerive(key, out[filledKey], below)
					f.checkMapping(key, out[filledKey], below)
				}
				if entries, ok := out[filledKey].(flowEntries); ok { // an alias of an entry
					out[filledKey] = nil
					if len(entries) > 0 {
						out[filledKey] = entries[0]
					}
				}
			}
		}
		if len(f.refused) > len(before.refused) && f.leavesOut(v) {
			*f = before
			return f.fill(v, specPlace{placeAuthor, placeAuthor}, path)
		}
		return out
	case []any:
		out := make([]any, 0, len(v))
		for i, child := range v {
			filled := f.fill(child, at, strings.TrimPrefix(path+"."+strconv.Itoa(i), "."))
			if entries, ok := filled.(flowEntries); ok {
				out = append(out, entries...)
				continue
			}
			if chosen, ok := filled.([]any); ok && at.at == placeCondition {
				if _, isText := child.(string); isText { // the chosen values of a parameter
					out = append(out, chosen...)
					continue
				}
			}
			out = append(out, filled)
		}
		return out
	case string:
		return f.scalar(v, at.at, path)
	default:
		return node
	}
}

// checkPeriod refuses the request values in the filled period or periods of a
// DataSet when it is no period. The place looks at the whole field, because a
// value can be a part of the text, as in "latest ${N} months".
func (f *filler) checkPeriod(key string, filled any, path string) {
	used := f.usedAt(path)
	if len(used) == 0 || f.values.Lists != nil { // that one looks for lists only
		return
	}
	switch key {
	case "period":
		if _, err := period.Parse(filled); err != nil {
			f.refuse(used...)
		}
	case "periods":
		names, _ := filled.(map[string]any)
		for name, value := range names {
			if _, err := period.Parse(value); err != nil {
				f.refuse(f.usedAt(path + "." + name)...)
			}
		}
	default:
	}
}

// checkDerive refuses the request values in an entry of the filled derive of a
// DataSet with a fault that the schema does not see, such as a window that does
// not fit the grain.
func (f *filler) checkDerive(key string, filled any, path string) {
	if key != "derive" || len(f.usedAt(path)) == 0 || f.values.Lists != nil {
		return
	}
	raw, err := json.Marshal(filled)
	if err != nil {
		return
	}
	var derive map[string]spec.DeriveDeclaration
	if json.Unmarshal(raw, &derive) != nil {
		return // the schema reports it
	}
	for _, fault := range spec.CheckDerive(derive) {
		used := f.usedAt(path + "." + fault.Slot)
		if len(used) == 0 { // another slot of a circle has the value
			used = f.usedAt(path)
		}
		f.refuse(used...)
	}
}

// checkMapping refuses the request values in the filled where or mapping of a
// DataSet with a fault, such as an empty side of a range.
func (f *filler) checkMapping(key string, filled any, path string) {
	if key != "where" && key != "mapping" || len(f.usedAt(path)) == 0 || f.values.Lists != nil {
		return
	}
	fields, _ := filled.(map[string]any)
	_, faults := spec.ParseMapping(map[string]any{}, fields)
	if key == "mapping" {
		_, faults = spec.ParseMapping(fields, nil)
	}
	for _, fault := range faults {
		f.refuse(f.usedAt(strings.TrimSuffix(path, key) + fault.Path)...)
	}
}

// leavesOut reports whether constraints leave node, a document or a child, out
// of the artefact.
func (f *filler) leavesOut(node map[string]any) bool {
	metadata, _ := node["metadata"].(map[string]any)
	list, _ := metadata["constraints"].([]any)
	if f.artefact == nil || len(list) == 0 || node["kind"] == "ReportArtefact" {
		return false
	}
	known := true
	mapStrings(list, func(s string) string {
		known = known && !strings.Contains(s, markerStart) && !strings.Contains(s, "${")
		return s
	})
	constraints, err := spec.ParseMixedConstraints(list)
	if !known || err != nil {
		return false
	}
	match, err := spec.EvaluateParsedConstraints(constraints, f.artefact)
	return err == nil && !match
}

// keep returns node with its markers, ready to be a param value.
func (f *filler) keep(node any) any {
	return mapStrings(node, func(s string) string {
		text := strings.TrimLeft(s, plainScalar+flowScalar)
		if text != s && markerPattern.FindString(text) == text {
			text = strings.TrimSuffix(text, markerEnd) + ":p" + markerEnd
		}
		return f.expandParams(text)
	})
}

// paramWith returns the param in s, a text before expandParams, that has the
// value of the query parameter name, or "" when s has its reference.
func (f *filler) paramWith(s, name string) string {
	has := func(s string) (found bool) {
		replaceReferences(s, func(ref reference, raw string) string {
			found = found || ref.name == name
			return raw
		})
		return found
	}
	if f.params == nil || has(s) {
		return ""
	}
	for _, m := range VarRefs(s) {
		if value, _ := f.params(s[m[2]:m[3]]); has(value) {
			return s[m[2]:m[3]]
		}
	}
	return ""
}

func (f *filler) expandParams(s string) string {
	if f.params == nil || !strings.Contains(s, "${") {
		return s
	}
	s, _ = ExpandVars(s, f.params)
	return s
}

// key fills a mapping key. A request value cannot be one.
func (f *filler) key(key string, at specPlace, path string) string {
	written := strings.TrimLeft(key, plainScalar+flowScalar) // an alias has the prefix of its anchor
	return replaceReferences(f.expandParams(written), func(ref reference, _ string) string {
		if v := f.values.resolve(ref); v.sent && at.at != placeAuthor {
			f.refuse(usedValue{path: path, name: ref.name, param: f.paramWith(written, ref.name), at: placeName})
		}
		return f.values.resolveAuthor(ref).Text
	})
}

// flowEntries are the entries that the author's value adds to a [...] list.
type flowEntries []any

// scalar fills a scalar and gives it its type.
func (f *filler) scalar(s string, at place, path string) any {
	text := strings.TrimLeft(s, plainScalar+flowScalar)
	isFlow, isPlain := strings.HasPrefix(s, flowScalar), strings.HasPrefix(s, plainScalar)
	// A scalar with a param of the document was a string before the param was in.
	isString := !isFlow && !isPlain || strings.Contains(text, "${") && len(VarRefs(text)) > 0
	written := text
	text = f.expandParams(text)
	if !strings.Contains(text, markerStart) {
		return text
	}

	var sent []usedValue
	resolve := func(ref reference) resolvedValue {
		if at == placeAuthor {
			return f.values.resolveAuthor(ref)
		}
		v := f.values.resolve(ref)
		if v.sent {
			sent = append(sent, usedValue{path: path, name: ref.name, at: at, always: f.always})
		}
		return v
	}
	if at == placeCondition && markerPattern.FindString(text) == text {
		var v resolvedValue
		replaceReferences(text, func(ref reference, _ string) string { v = resolve(ref); return "" })
		if v.List != nil { // one of the chosen values
			for i := range sent {
				sent[i].texts = v.List
			}
			f.used = append(f.used, sent...)
			values := make([]any, len(v.List))
			for i, chosen := range v.List {
				values[i] = chosen
			}
			return values
		}
		sent = nil
	}
	template := text
	text, refused := fillText(template, at, resolve)
	for _, name := range refused {
		f.refuse(usedValue{path: path, name: name, param: f.paramWith(written, name), at: at})
	}
	if at == placeCondition || at == placeBound {
		for i := range sent {
			sent[i].texts = []string{text}
		}
	}
	f.used = append(f.used, sent...)
	// A SmallMultiple replaces ${panel.label} and the like in the filled spec.
	if panel := "${panel."; (at == placeText || at == placeData || at == placePanelLabel || at == placeFilter) && strings.Count(text, panel) > strings.Count(template, panel) {
		f.refuse(sent...)
	}
	if at == placePanelLabel {
		n := len(text)
		for _, u := range sent {
			if !f.values.Sent[u.name].Limited {
				text += markerStart + u.name + ":l" + markerEnd
			}
		}
		if len(text) > n {
			return text
		}
	}

	isList := slices.ContainsFunc(sent, func(u usedValue) bool { return f.values.Sent[u.name].List != nil })
	switch {
	case len(sent) > 0 && (at == placeCondition || at == placeBound): // a value of the data, whatever YAML would read in it
		return text
	case isString:
		return text
	case isFlow && text == "":
		return flowEntries(nil)
	case isList: // a text also when one number is chosen
		return text
	case len(sent) > 0:
		// The value is one scalar, whatever YAML would read in it.
		var value any
		node := yaml.Node{Kind: yaml.ScalarNode, Value: text}
		spec.PlainDays(&node)
		if err := node.Decode(&value); err != nil {
			return text
		}
		if _, err := json.Marshal(value); err != nil { // .inf and .nan
			f.refuse(sent...)
			return text
		}
		return value
	case isFlow:
		var entries []any
		if decodeScalars("["+text+"]", at, &entries) == nil {
			return flowEntries(entries)
		}
	default:
		var value any
		if decodeScalars(text, at, &value) == nil {
			return value
		}
	}
	return text
}

// PanelLabel splits the label of a SmallMultiple panel, as Fill leaves it, into
// the text and the names of the request values in it that have no limit.
func PanelLabel(label string) (text string, names []string) {
	text = replaceReferences(label, func(ref reference, _ string) string {
		names = append(names, ref.name)
		return ""
	})
	return text, names
}

// FillPanel puts the label of a panel into raw, the spec of its chart or its
// card, for ${panel.label} and ${panel.value}. names are those of PanelLabel. It
// returns a *RefusedValueError when a place does not take the label.
func FillPanel(raw json.RawMessage, label string, names []string) (json.RawMessage, error) {
	tree, err := decodeJSON(raw)
	if err != nil {
		return nil, err
	}
	const name = "panel"
	placeholders := strings.NewReplacer("${panel.label}", QueryReference(name), "${panel.value}", QueryReference(name))
	f := &filler{values: QueryValues{Sent: map[string]QueryValue{name: {Text: label}}}}
	filled, err := json.Marshal(f.fill(mapStrings(tree, placeholders.Replace), specPlace{at: placeComponent}, ""))
	if len(f.refused) > 0 {
		return nil, refusedValues(names)
	}
	return filled, err
}

// fillText fills the references of text for its place and returns the names
// of the request values that the place does not take.
func fillText(text string, at place, resolve func(reference) resolvedValue) (filled string, refused []string) {
	if lang, ok := queryPlaces[at]; ok {
		return fillQuery(text, lang, resolve)
	}
	isText := at == placeText || at == placeData
	isJSON := isText && isJSONText(text)
	var free []string
	filled = replaceReferences(text, func(ref reference, _ string) string {
		v := resolve(ref)
		switch {
		case !v.sent:
		case v.List != nil && !takesList(at), !v.Limited && !takesText(at, v.Text), at == placeMapping, at == placeWhere:
			refused = append(refused, ref.name)
			return ""
		case isJSON:
			if quoted, err := json.Marshal(v.Text); err == nil {
				return string(quoted[1 : len(quoted)-1])
			}
		default:
		}
		if v.sent && !v.Limited && !decimalPattern.MatchString(v.Text) {
			free = append(free, ref.name)
		}
		return v.Text
	})
	if isText && !isJSON && isJSONText(filled) { // the list must come from the author
		refused = append(refused, free...)
	}
	return filled, refused
}

// isJSONText reports whether a text field reads text as JSON, some also take a list.
func isJSONText(text string) bool {
	text = strings.TrimSpace(text)
	return (strings.HasPrefix(text, "[") || strings.HasPrefix(text, "{")) && json.Valid([]byte(text))
}

// decodeJSON decodes raw and keeps its numbers as they are written.
func decodeJSON(raw json.RawMessage) (tree any, err error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	err = decoder.Decode(&tree)
	return tree, err
}

// takesText reports whether a place that is no query takes text as a free value.
func takesText(at place, text string) bool {
	switch at {
	case placeText, placeData, placePanelLabel, placeConstants:
		return true
	case placeComponent, placeSmallMultiple, placePanels:
		return settingPattern.MatchString(text)
	case placePeriod: // see checkPeriod
		return true
	case placeCondition, placeBound: // the compiler quotes it
		return true
	default:
		return namePattern.MatchString(text)
	}
}

// takesList reports whether a place that is no query takes more values at once,
// joined with ", ". It does not depend on how many there are.
func takesList(at place) bool { return at == placeText || at == placeConstants }

// ForRequest reports whether doc was filled for a request and still holds the
// markers of its params.
func (d Document) ForRequest() bool { return d.request != nil }

// VariesByRequest reports whether another request can have another document with
// the kind and the name of doc: a request value is in doc, or constraints pick
// one of several. It is false for a document that was not filled for a request.
func (d Document) VariesByRequest() bool { return d.varies }

// RefusedValues returns the *RefusedValueError of a document that does not take
// the values of its request, or nil.
func (d Document) RefusedValues() error {
	if d.request == nil || len(d.request.refused) == 0 {
		return nil
	}
	if lists := d.request.values.Lists; lists != nil {
		lists.add(d, d.request.refused)
		return nil
	}
	return refusedValues(namesOf(d.request.refused))
}

// EmptyPeriod returns the error for a DataSet that has no rows in its period. It
// is a *RefusedValueError when the request has set the period, because another
// value helps then. It names every request value of the DataSet: a filter can
// have left no rows too.
func (d Document) EmptyPeriod(err error) error {
	if len(d.periodValues) == 0 {
		return err
	}
	return fmt.Errorf("%w: %w", refusedValues(d.periodValues), err)
}

// UnfitValue returns the error for values that a condition cannot have. path is
// the condition, like spec.where.Region. It is a *RefusedValueError when each of
// them is from the request. Else it is the mistake of the author, and another
// value of the visitor does not help.
func (d Document) UnfitValue(path string, values []string, err error) error {
	var names, sent []string
	for _, used := range d.conditionValues {
		field, below := strings.CutPrefix(used.path, path)
		if !below || !conditionField.MatchString(field) {
			continue
		}
		if slices.ContainsFunc(used.texts, func(text string) bool { return slices.Contains(values, text) }) {
			names, sent = append(names, used.name), append(sent, used.texts...)
		}
	}
	if len(names) == 0 || slices.ContainsFunc(values, func(value string) bool { return !slices.Contains(sent, value) }) {
		return err
	}
	return fmt.Errorf("%w: %w", refusedValues(names), err)
}

// IsRequested reports whether one of the values of the conditions at path and
// below is from the request, and any of them when values is nil.
func (d Document) IsRequested(path string, values []string) bool {
	return slices.ContainsFunc(d.conditionValues, func(used usedValue) bool {
		return (used.path == path || strings.HasPrefix(used.path, path+".")) &&
			(values == nil || slices.ContainsFunc(used.texts, func(text string) bool { return slices.Contains(values, text) }))
	})
}

// conditionField matches the fields of a condition. A column can have a dot, so
// where.a.b is no field of the condition where.a.
var conditionField = regexp.MustCompile(`^(\.from|\.to|(\.not)?(\.\d+)?)$`)

// ExpandDocument returns the raw content of doc with its params expanded, and
// the effective values. A document of a served request also takes the request
// values here; the error is a *RefusedValueError then.
func ExpandDocument(doc Document, refParams map[string]string) (raw json.RawMessage, effective map[string]string, err error) {
	if doc.request == nil {
		raw, effective = ExpandDocParams(doc.Raw, doc.Params, refParams)
		return raw, effective, nil
	}
	if err := doc.RefusedValues(); err != nil {
		return nil, nil, err
	}
	if len(doc.Params) == 0 {
		return doc.Raw, nil, nil
	}
	values := doc.request.values
	params := effectiveParamValues(doc.Params, refParams, values.selectLabel)
	lookup := ChainLookup(MapLookup(params), EnvLookup())
	f := &filler{values: values, artefact: doc.request.artefact, params: func(name string) (string, bool) {
		value, ok := lookup(name)
		return unescapeJSON(value), ok
	}}
	raw, err = json.Marshal(f.fill(doc.request.tree, documentPlace(doc.Kind, nil), ""))
	if values.Lists != nil {
		values.Lists.add(doc, f.refused)
	} else if len(f.refused) > 0 {
		return nil, nil, refusedValues(namesOf(f.refused))
	}
	if err != nil {
		return nil, nil, err
	}
	effective = make(map[string]string, len(params))
	for name, value := range params {
		effective[name] = values.text(value)
	}
	return raw, effective, nil
}

// selectLabel returns the label of a param value with markers. The value can
// stand for more values, then the result stands for their labels.
func (v QueryValues) selectLabel(items []LayoutPageParamOptionItem, value string) string {
	if !isMarker(value) {
		return lookupSelectLabel(items, value, v.text(value))
	}
	return replaceReferences(value, func(ref reference, raw string) string {
		list := v.resolve(ref).List
		if list == nil {
			return lookupSelectLabel(items, raw, v.text(raw))
		}
		labels := make([]string, len(list))
		for i, text := range list {
			labels[i] = lookupSelectLabel(items, text, text)
		}
		return markerStart + ref.name + "." + hex.EncodeToString([]byte(strings.Join(labels, "\x00"))) + ":v" + markerEnd
	})
}

// unescapeJSON reads text as the inside of a JSON string, as ExpandDocParams
// does with a param value of the author.
func unescapeJSON(text string) string {
	var out string
	if json.Unmarshal([]byte(`"`+text+`"`), &out) != nil {
		return text
	}
	return out
}

// QueryParamNames returns the references that the query parameters of a
// LiveReportArtefact provide: NAME, NAME_max for a number_range and
// NAME_LABEL for a select with static items.
func (s LiveReportArtefactSpec) QueryParamNames() map[string]struct{} {
	names := make(map[string]struct{})
	for _, route := range s.Routes {
		maps.Copy(names, route.DeclaredNames())
		for _, p := range route.QueryParams {
			if p.Type == "number_range" {
				names[p.Name+"_max"] = struct{}{}
			}
		}
	}
	return names
}

// DeclaredNames returns the references that the documents of the route can use
// without a value of their own. NAME_max of a number_range is one only with an
// options.max: a request does not have to send it.
func (r LiveRouteSpec) DeclaredNames() map[string]struct{} {
	names := make(map[string]struct{})
	for _, p := range r.QueryParams {
		names[p.Name] = struct{}{}
		if p.Options == nil {
			continue
		}
		if p.Type == "number_range" && p.Options.Max != nil {
			names[p.Name+"_max"] = struct{}{}
		}
		if p.Type == "select" && len(p.Options.Items) > 0 {
			names[p.Name+"_LABEL"] = struct{}{}
		}
	}
	return names
}

// OpenNames returns each NAME of a ${NAME} in the files of docs that the
// environment has no value for.
func OpenNames(docs []Document) map[string]struct{} {
	names := make(map[string]struct{})
	var file string
	for _, doc := range docs {
		if doc.File == file {
			continue
		}
		file = doc.File
		for _, m := range VarRefs(doc.source) {
			name := doc.source[m[2]:m[3]]
			if _, ok := EnvLookup()(name); !ok {
				names[name] = struct{}{}
			}
		}
	}
	return names
}

// OpenReferences returns the names that doc uses below the field at path and
// that have no environment value, no inline default and no param of doc. A child,
// a ref or a layoutPages entry whose document artefact leaves out does not count,
// nor do descriptions and what doc.Given replaces. It knows the names that the
// templates were made for.
func (t *RequestTemplates) OpenReferences(doc Document, artefact *spec.ConstraintContext, path ...string) []string {
	var names []string
	t.eachReference(doc, artefact, path, nil, func(ref reference) {
		if _, ok := EnvLookup()(ref.name); !ok && ref.inline == nil {
			names = append(names, ref.name)
		}
	})
	slices.Sort(names)
	return slices.Compact(names)
}

// eachReference calls visit for the references of doc below the field at path,
// without the fields in skip and the children that artefact leaves out.
func (t *RequestTemplates) eachReference(doc Document, artefact *spec.ConstraintContext, path []string, skip map[string]bool, visit func(ref reference)) {
	i := slices.IndexFunc(t.docs, func(d requestTemplate) bool {
		return d.doc.File == doc.File && d.doc.Position == doc.Position
	})
	if i < 0 {
		return
	}
	var node any = t.docs[i].tree
	for _, key := range path {
		fields, _ := node.(map[string]any)
		node = fields[key]
	}
	collect := func(s string) {
		replaceReferences(s, func(ref reference, raw string) string {
			visit(ref)
			return raw
		})
	}
	f := &filler{artefact: artefact}
	if entries, ok := node.([]any); ok { // layoutPages
		node = slices.DeleteFunc(slices.Clone(entries), func(entry any) bool {
			fields, _ := entry.(map[string]any)
			return t.leavesOutAll(f, "LayoutPage", fields["page"], false)
		})
	}
	// override is merged over node, with the rule of ref.MergeSpec.
	var walk func(node any, override map[string]any)
	walk = func(node any, override map[string]any) {
		switch v := node.(type) {
		case map[string]any:
			if f.leavesOut(v) || v["ref"] != nil && t.leavesOutAll(f, v["kind"], v["ref"], v["optional"] == true) {
				return
			}
			name, _ := v["name"].(string)
			for key, child := range v {
				if skip[key] {
					continue
				}
				if key == "metadata" {
					child = usedMetadata(child)
				}
				collect(key)
				value, replaced := override[key]
				below, isObject := value.(map[string]any)
				_, wasObject := child.(map[string]any)
				if replaced && (!isObject || !wasObject) || key == "default" && slices.Contains(doc.Given.Params, name) {
					continue
				}
				walk(child, below)
			}
		case []any:
			for _, child := range v {
				walk(child, nil)
			}
		case string:
			collect(v)
		}
	}
	var given map[string]any
	_ = json.Unmarshal(doc.Given.Spec, &given) //nolint:errcheck // nil without a spec
	walk(node, map[string]any{"spec": given})
}

// uncheckedLiveFields are the fields of a LiveReportArtefact that
// ValidateLiveArtefact does not read: its texts and the params of a page.
var uncheckedLiveFields = map[string]bool{"title": true, "description": true, "label": true, "group": true, "params": true}

// LiveCheckNeedsServer reports whether ValidateLiveArtefact reads a field of the
// LiveReportArtefact doc with a reference that has no value here. The server can
// have one.
func LiveCheckNeedsServer(doc Document) bool {
	docs := []Document{doc}
	templates, err := NewRequestTemplates(docs, nil, OpenNames(docs), nil)
	if err != nil {
		return true // the missing text can be a part of the YAML
	}
	needsServer := false
	templates.eachReference(doc, nil, []string{"spec"}, uncheckedLiveFields, func(reference) { needsServer = true })
	return needsServer
}

// leavesOutAll reports whether the constraints leave out each document with kind
// and name. Without such a document it returns optional.
func (t *RequestTemplates) leavesOutAll(f *filler, kind, name any, optional bool) bool {
	if s, _ := name.(string); strings.Contains(s, markerStart) || strings.Contains(s, "${") {
		return false
	}
	found := false
	for _, d := range t.docs {
		if d.doc.Kind != kind || d.doc.Name != name {
			continue
		}
		if !f.leavesOut(d.tree) {
			return false
		}
		found = true
	}
	return found || optional
}

// usedMetadata returns the fields of metadata that can change a page.
func usedMetadata(metadata any) any {
	fields, _ := metadata.(map[string]any)
	all, _ := fields["params"].([]any)
	params := slices.Clone(all)
	for i, param := range params {
		used, _ := param.(map[string]any)
		used = maps.Clone(used)
		delete(used, "description")
		params[i] = used
	}
	return map[string]any{"name": fields["name"], "params": params, "constraints": fields["constraints"]}
}
