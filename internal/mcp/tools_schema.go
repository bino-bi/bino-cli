package mcp

import (
	"context"
	"fmt"
	"slices"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/schema/walk"
)

// outlineMaxDepth caps the outline's recursion below spec, counted in walker
// segments (an array's items count as one): attributes[].label is three deep
// and emitted, edges[].style.color is four deep and is not.
const outlineMaxDepth = 3

type outlineKindInput struct {
	Kind string `json:"kind" jsonschema:"the manifest kind to outline, e.g. Table or LayoutPage"`
}

// outlineField is one spec field of a kind, addressed by a dotted path where
// [] marks array items (attributes[].label).
type outlineField struct {
	Path string `json:"path"`
	Type string `json:"type"`
	// Required is left out when false, most fields are optional.
	Required bool     `json:"required,omitempty"`
	Enum     []string `json:"enum,omitempty"`
	// EnumOpen: the field also takes a pattern, so Enum lists only keywords.
	EnumOpen    bool   `json:"enumOpen,omitempty"`
	Default     any    `json:"default,omitempty"`
	Description string `json:"description,omitempty"`
}

// outlineChoice says that the object at Path (empty for the spec itself) needs
// the fields of one of Sets. Those fields are not flagged required.
type outlineChoice struct {
	Path string     `json:"path"`
	Sets [][]string `json:"sets"`
}

type outlineKindOutput struct {
	Kind        string          `json:"kind"`
	Found       bool            `json:"found"`
	Description string          `json:"description,omitempty"`
	Required    []string        `json:"required"`
	OneOf       []outlineChoice `json:"oneOf,omitempty"`
	Fields      []outlineField  `json:"fields"`
	// ChildKinds lists the kinds a layout kind's children slot admits; the
	// slot's own keys appear in Fields but its per-kind specs are not expanded.
	ChildKinds []string `json:"childKinds,omitempty"`
}

type scaffoldKindInput struct {
	Kind string `json:"kind" jsonschema:"the manifest kind to scaffold, e.g. Table or DataSet"`
}

type scaffoldKindOutput struct {
	Kind        string   `json:"kind"`
	Found       bool     `json:"found"`
	Description string   `json:"description,omitempty"`
	Required    []string `json:"required"`
	// OneOf: besides Required, the spec needs the fields of one of these sets.
	// YAML has the first one.
	OneOf [][]string `json:"oneOf,omitempty"`
	YAML  string     `json:"yaml,omitempty"`
}

func (h *handlers) registerSchemaTools(srv *mcpsdk.Server) {
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "outline_kind",
		Title:       "Outline a kind",
		Annotations: readOnlyTool("Outline a kind"),
		Description: "Compact outline of a manifest kind's spec: one entry per field with its dotted path ([] marks array items, three levels deep), type, required (only when true), enum, default and full description. Layout kinds report the allowed child kinds as childKinds instead of expanding the children slot. Start here before writing a manifest; use describe_kind only for a shape the outline leaves ambiguous. oneOf lists the choices: the object at path (empty for the spec itself) needs the fields of one of the sets, and they are not flagged required. Note: fields that are needed only for some values of another field, like path for a csv DataSource, are also flagged required or listed in oneOf.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in outlineKindInput) (*mcpsdk.CallToolResult, outlineKindOutput, error) {
		m, err := h.schemaModel(ctx)
		if err != nil {
			return nil, outlineKindOutput{}, err
		}
		return nil, outlineKind(m, in.Kind), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "scaffold_kind",
		Title:       "Scaffold a kind document",
		Annotations: readOnlyTool("Scaffold a kind document"),
		Description: "Starter YAML document for a manifest kind: apiVersion, kind, metadata.name and every required spec field, pre-filled with its default or first enum value. Where the spec needs one of several sets of fields, the YAML has the first set and oneOf lists them all. A DataSet starts with source and mapping: ask the author which column or value is the plan, never guess it, and remove the lines you do not fill. Use query in place of both only for what a mapping cannot do. A DataSource gets the fields of every type: keep only those of its type (csv, excel, parquet: path; inline: inline or content; a database: connection and query; gateway: gateway and query). Fill in the placeholders, then validate_draft.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in scaffoldKindInput) (*mcpsdk.CallToolResult, scaffoldKindOutput, error) {
		m, err := h.schemaModel(ctx)
		if err != nil {
			return nil, scaffoldKindOutput{}, err
		}
		return nil, scaffoldKind(m, in.Kind), nil
	})
}

// schemaModel parses the merged schema (built-in + plugin kinds). The
// aggregator embeds every plugin spec as a kind-discriminated allOf block and
// extends the kind enum, which is exactly the shape the walker resolves, so one
// model serves built-in and plugin kinds alike. The walker resolves local $refs
// inside a plugin spec against the merged root, so they do not resolve here;
// validation resolves them inside the plugin schema.
func (h *handlers) schemaModel(ctx context.Context) (*walk.Model, error) {
	agg, err := h.aggregator(ctx)
	if err != nil {
		return nil, err
	}
	m := walk.Parse(agg.MergedSchema())
	if m.Empty() {
		return nil, fmt.Errorf("merged schema failed to parse")
	}
	return m, nil
}

// scaffoldKind renders the plain-text document scaffold the LSP offers for a
// fresh buffer, with the kind's prose and required fields alongside.
func scaffoldKind(m *walk.Model, kind string) scaffoldKindOutput {
	out := scaffoldKindOutput{Kind: kind, Required: []string{}}
	if !slices.Contains(m.Kinds(), kind) {
		return out
	}
	out.Found = true
	out.Description, out.Required = m.KindDoc(kind)
	if out.Required == nil {
		out.Required = []string{}
	}
	out.OneOf = m.ResolveAt(specPath(nil), map[string]string{"": kind}).OneOf()
	out.YAML = walk.ScaffoldBody(m, kind, walk.ScaffoldAPIVersion(m), false)
	return out
}

// outlineKind projects a kind's spec into a flat, path-sorted field list.
func outlineKind(m *walk.Model, kind string) outlineKindOutput {
	out := outlineKindOutput{Kind: kind, Required: []string{}, Fields: []outlineField{}}
	if !slices.Contains(m.Kinds(), kind) {
		return out
	}
	out.Found = true
	out.Description, out.Required = m.KindDoc(kind)
	if out.Required == nil {
		out.Required = []string{}
	}
	o := &outliner{m: m, kinds: map[string]string{"": kind}}
	o.walk(nil, "")
	slices.SortFunc(o.fields, func(a, b outlineField) int { return strings.Compare(a.Path, b.Path) })
	out.Fields = append(out.Fields, o.fields...)
	out.OneOf = o.oneOf
	out.ChildKinds = o.childKinds
	return out
}

// outliner accumulates the outline of one kind while walking its spec. The
// kinds map carries only the root kind: nested kind-discriminated conditionals
// (a layout child's per-kind spec) therefore contribute nothing, which is what
// keeps children[].spec a bare object instead of every child kind's fields.
type outliner struct {
	m          *walk.Model
	kinds      map[string]string
	fields     []outlineField
	oneOf      []outlineChoice
	childKinds []string
}

// walk emits the properties of the node at spec + segs (prefix is the
// rendered path of that node) and descends into object properties and array
// items until outlineMaxDepth. A children slot - array items that carry a kind
// enum and a spec - is emitted one level deep and recorded in childKinds.
func (o *outliner) walk(segs []string, prefix string) {
	node := o.m.ResolveAt(specPath(segs), o.kinds)
	if sets := node.OneOf(); len(sets) > 0 {
		o.oneOf = append(o.oneOf, outlineChoice{Path: strings.TrimSuffix(prefix, "."), Sets: sets})
	}
	props := node.Props()
	sortProps(props)
	depth := len(segs) + 1
	for _, p := range props {
		path := prefix + p.Name
		o.fields = append(o.fields, toField(p, path))
		if depth+1 <= outlineMaxDepth {
			obj := o.m.ResolveAt(specPath(segs, p.Name), o.kinds)
			if obj.IsObject() && !obj.IsMap() {
				o.walk(append(slices.Clone(segs), p.Name), path+".")
				continue
			}
		}
		if depth+2 > outlineMaxDepth {
			continue
		}
		items := o.m.ResolveAt(specPath(segs, p.Name, "0"), o.kinds)
		if !items.IsObject() || items.IsMap() {
			continue
		}
		kindProp, hasKind := items.Prop("kind")
		_, hasSpec := items.Prop("spec")
		if hasKind && len(kindProp.Enum) > 0 && hasSpec {
			o.childKinds = appendUnique(o.childKinds, kindProp.Enum)
			slot := items.Props()
			sortProps(slot)
			for _, q := range slot {
				o.fields = append(o.fields, toField(q, path+"[]."+q.Name))
			}
			continue
		}
		o.walk(append(slices.Clone(segs), p.Name, "0"), path+"[].")
	}
}

// specPath builds a fresh walker path spec + segs + extra.
func specPath(segs []string, extra ...string) []string {
	out := make([]string, 0, 1+len(segs)+len(extra))
	out = append(out, "spec")
	out = append(out, segs...)
	return append(out, extra...)
}

// sortProps orders properties by name; Props() iterates a map.
func sortProps(props []walk.PropInfo) {
	slices.SortFunc(props, func(a, b walk.PropInfo) int { return strings.Compare(a.Name, b.Name) })
}

func toField(p walk.PropInfo, path string) outlineField {
	return outlineField{
		Path:        path,
		Type:        strings.Join(p.Types, "|"),
		Required:    p.Required,
		Enum:        p.Enum,
		EnumOpen:    len(p.Enum) > 0 && p.Pattern != "",
		Default:     p.Default,
		Description: p.Description,
	}
}

func appendUnique(dst, add []string) []string {
	for _, s := range add {
		if !slices.Contains(dst, s) {
			dst = append(dst, s)
		}
	}
	return dst
}
