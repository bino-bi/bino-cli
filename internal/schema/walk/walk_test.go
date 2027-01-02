package walk

import (
	"encoding/json"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"bino.bi/bino/internal/schema"
)

// miniSchema mirrors every composition shape the real document schema uses:
// root if/then kind discrimination, $defs with an allOf base, a layoutChild-style
// child-kind conditional with a nested non-kind conditional, oneOf
// string-or-array enums, additionalProperties maps, and a recursive $ref.
const miniSchema = `{
  "properties": {
    "apiVersion": {"const": "bino.bi/v1alpha1"},
    "kind": {"enum": ["Table", "LayoutPage", "I18n"]},
    "metadata": {"properties": {"name": {"description": "Unique name."}}, "required": ["name"]},
    "spec": {}
  },
  "required": ["apiVersion", "kind", "metadata", "spec"],
  "$defs": {
    "tableBase": {
      "type": "object",
      "properties": {
        "title": {"description": "The table title.", "type": "string"},
        "order": {"oneOf": [
          {"enum": ["category", "auto"]},
          {"type": "array", "items": {"enum": ["category", "auto"]}}
        ]},
        "grouped": {"type": "boolean", "default": false},
        "scale": {"type": "string", "default": "auto"}
      }
    },
    "tableSpec": {"allOf": [{"$ref": "#/$defs/tableBase"}], "required": ["dataset"],
      "properties": {"dataset": {"description": "Bound dataset."}}},
    "layoutChild": {
      "type": "object",
      "required": ["kind"],
      "properties": {
        "kind": {"enum": ["Text", "Table"], "description": "The child component type."},
        "ref": {"type": "string"},
        "optional": {"type": "boolean"},
        "spec": {}
      },
      "allOf": [
        {"if": {"properties": {"kind": {"const": "Table"}}},
         "then": {
           "if": {"required": ["ref"]},
           "then": {"properties": {"spec": {"$ref": "#/$defs/tableBase"}}},
           "else": {"properties": {"spec": {"$ref": "#/$defs/tableSpec"}}}
         }}
      ]
    },
    "layoutPageSpec": {
      "type": "object",
      "properties": {
        "pageFormat": {"enum": ["a4", "xga"], "default": "xga"},
        "children": {"type": "array", "items": {"$ref": "#/$defs/layoutChild"}}
      }
    },
    "i18nSpec": {
      "type": "object",
      "properties": {"code": {"type": "string"}},
      "additionalProperties": {"type": "string", "description": "A translation entry."}
    }
  },
  "allOf": [
    {"if": {"properties": {"kind": {"const": "Table"}}},
     "then": {"properties": {"spec": {"$ref": "#/$defs/tableSpec"}}}},
    {"if": {"properties": {"kind": {"const": "LayoutPage"}}},
     "then": {"properties": {"spec": {"$ref": "#/$defs/layoutPageSpec"}}}},
    {"if": {"properties": {"kind": {"const": "I18n"}}},
     "then": {"properties": {"spec": {"$ref": "#/$defs/i18nSpec"}}}}
  ]
}`

func miniModel(t *testing.T) *Model {
	t.Helper()
	m := Parse(json.RawMessage(miniSchema))
	if m.Empty() {
		t.Fatal("mini schema failed to parse")
	}
	return m
}

func propNames(props []PropInfo) []string {
	names := make([]string, len(props))
	for i, p := range props {
		names[i] = p.Name
	}
	sort.Strings(names)
	return names
}

func hasString(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

func TestResolveAt_RootProps(t *testing.T) {
	m := miniModel(t)
	node := m.ResolveAt(nil, map[string]string{"": "Table"})
	props := node.Props()
	names := propNames(props)
	for _, want := range []string{"apiVersion", "kind", "metadata", "spec"} {
		if !hasString(names, want) {
			t.Errorf("root props missing %q (got %v)", want, names)
		}
	}
	for _, p := range props {
		if p.Name == "kind" && !p.Required {
			t.Error("kind must be marked required at the root")
		}
		if p.Name == "apiVersion" && !hasString(p.Enum, "bino.bi/v1alpha1") {
			t.Errorf("apiVersion const must surface as a one-value enum, got %v", p.Enum)
		}
	}
}

func TestResolveAt_MetadataProps(t *testing.T) {
	m := miniModel(t)
	props := m.ResolveAt([]string{"metadata"}, map[string]string{"": "Table"}).Props()
	if len(props) != 1 || props[0].Name != "name" || !props[0].Required {
		t.Fatalf("metadata props = %+v, want the required name field", props)
	}
}

func TestResolveAt_SpecPropsMergeAllOfBaseAndRequired(t *testing.T) {
	m := miniModel(t)
	props := m.ResolveAt([]string{"spec"}, map[string]string{"": "Table"}).Props()
	names := propNames(props)
	for _, want := range []string{"dataset", "title", "order", "grouped", "scale"} {
		if !hasString(names, want) {
			t.Errorf("Table spec props missing %q (got %v)", want, names)
		}
	}
	for _, p := range props {
		switch p.Name {
		case "dataset":
			if !p.Required {
				t.Error("dataset must be required (declared on tableSpec, not the base)")
			}
		case "grouped":
			if p.Type != "boolean" || p.Default != false {
				t.Errorf("grouped metadata lost: type=%q default=%v", p.Type, p.Default)
			}
		case "scale":
			if p.Default != "auto" {
				t.Errorf("scale default lost: %v", p.Default)
			}
		}
	}
}

func TestResolveAt_OneOfEnumUnion(t *testing.T) {
	m := miniModel(t)
	vals := m.ResolveAt([]string{"spec", "order"}, map[string]string{"": "Table"}).EnumValues()
	if !hasString(vals, "category") || !hasString(vals, "auto") {
		t.Fatalf("oneOf-wrapped enum (string or array-of) must union, got %v", vals)
	}
}

func TestResolveAt_LayoutChildKindEnum(t *testing.T) {
	m := miniModel(t)
	kinds := map[string]string{"": "LayoutPage"}
	vals := m.ResolveAt([]string{"spec", "children", "0", "kind"}, kinds).EnumValues()
	if !hasString(vals, "Text") || !hasString(vals, "Table") {
		t.Fatalf("layout child kind enum unreachable, got %v", vals)
	}
	// The same resolution with a partially-typed child kind ("Ta") must still
	// reach the enum - the conditional simply matches no branch.
	kinds["spec.children.0"] = "Ta"
	vals = m.ResolveAt([]string{"spec", "children", "0", "kind"}, kinds).EnumValues()
	if !hasString(vals, "Table") {
		t.Fatalf("mid-word child kind broke enum resolution, got %v", vals)
	}
}

func TestResolveAt_LayoutChildKeys(t *testing.T) {
	m := miniModel(t)
	kinds := map[string]string{"": "LayoutPage", "spec.children.0": "Table"}
	node := m.ResolveAt([]string{"spec", "children", "0"}, kinds)
	if !node.IsObject() {
		t.Fatal("layout child position must be object-shaped")
	}
	names := propNames(node.Props())
	for _, want := range []string{"kind", "ref", "optional", "spec"} {
		if !hasString(names, want) {
			t.Errorf("child keys missing %q (got %v)", want, names)
		}
	}
	if hasString(names, "dataset") {
		t.Errorf("top-level spec fields leaked into the child key position: %v", names)
	}
}

func TestResolveAt_NestedChildSpecUnionsConditional(t *testing.T) {
	// The child's spec resolves through the nested non-kind conditional (ref
	// present vs not) - both branches union, so tableBase fields appear.
	m := miniModel(t)
	kinds := map[string]string{"": "LayoutPage", "spec.children.0": "Table"}
	props := m.ResolveAt([]string{"spec", "children", "0", "spec"}, kinds).Props()
	names := propNames(props)
	if !hasString(names, "title") || !hasString(names, "dataset") {
		t.Fatalf("nested child spec props incomplete, got %v", names)
	}
}

func TestResolveAt_AdditionalProperties(t *testing.T) {
	m := miniModel(t)
	node := m.ResolveAt([]string{"spec", "de_DE"}, map[string]string{"": "I18n"})
	if node.Doc() != "A translation entry." {
		t.Fatalf("additionalProperties fallback failed, doc=%q", node.Doc())
	}
}

func TestResolveAt_UnknownKindOffersNoSpecFields(t *testing.T) {
	m := miniModel(t)
	props := m.ResolveAt([]string{"spec"}, map[string]string{}).Props()
	if len(props) != 0 {
		t.Fatalf("spec with unknown kind must offer nothing (not every kind's fields), got %v", propNames(props))
	}
}

func TestResolveAt_BoolAndCycleSafety(t *testing.T) {
	m := miniModel(t)
	kinds := map[string]string{"": "LayoutPage"}
	if !m.ResolveAt([]string{"spec", "children", "0", "optional"}, kinds).IsBool() {
		t.Error("optional must resolve as boolean")
	}
	// Degenerate schemas must not hang or panic.
	cyclic := Parse(json.RawMessage(`{"$defs": {"a": {"$ref": "#/$defs/b"}, "b": {"$ref": "#/$defs/a"}}, "properties": {"x": {"$ref": "#/$defs/a"}}}`))
	_ = cyclic.ResolveAt([]string{"x", "y"}, nil)
}

// TestResolveAt_RealSchema locks the resolver to the shipped document schema -
// the shapes the fixtures mirror must actually hold in the real file.
func TestResolveAt_RealSchema(t *testing.T) {
	m := Parse(schema.DocumentSchemaBytes())
	if m.Empty() {
		t.Fatal("real schema failed to parse")
	}

	t.Run("layout child kind enum", func(t *testing.T) {
		kinds := map[string]string{"": "LayoutPage"}
		vals := m.ResolveAt([]string{"spec", "children", "0", "kind"}, kinds).EnumValues()
		for _, want := range []string{"Text", "Table", "ChartTime", "Tree", "Grid", "SmallMultiple", "LayoutCard", "Image"} {
			if !hasString(vals, want) {
				t.Errorf("child kind enum missing %q (got %v)", want, vals)
			}
		}
	})

	t.Run("child key completion", func(t *testing.T) {
		kinds := map[string]string{"": "LayoutPage", "spec.children.0": "Table"}
		names := propNames(m.ResolveAt([]string{"spec", "children", "0"}, kinds).Props())
		for _, want := range []string{"kind", "ref", "optional", "params", "spec"} {
			if !hasString(names, want) {
				t.Errorf("child keys missing %q (got %v)", want, names)
			}
		}
	})

	t.Run("table spec fields with required dataset", func(t *testing.T) {
		props := m.ResolveAt([]string{"spec"}, map[string]string{"": "Table"}).Props()
		var hasDataset, hasSumTitle bool
		for _, p := range props {
			if p.Name == "dataset" {
				hasDataset = true
				if !p.Required {
					t.Error("Table spec dataset must be required")
				}
			}
			if p.Name == "sumTitle" {
				hasSumTitle = true
			}
		}
		if !hasDataset || !hasSumTitle {
			t.Errorf("Table spec fields incomplete (dataset=%v sumTitle=%v)", hasDataset, hasSumTitle)
		}
	})

	t.Run("root and metadata props", func(t *testing.T) {
		rootNames := propNames(m.ResolveAt(nil, map[string]string{"": "Table"}).Props())
		for _, want := range []string{"apiVersion", "kind", "metadata", "spec"} {
			if !hasString(rootNames, want) {
				t.Errorf("root props missing %q (got %v)", want, rootNames)
			}
		}
		metaNames := propNames(m.ResolveAt([]string{"metadata"}, map[string]string{"": "Table"}).Props())
		if !hasString(metaNames, "name") {
			t.Errorf("metadata props missing name (got %v)", metaNames)
		}
		if hasString(metaNames, "dataset") {
			t.Errorf("spec fields leaked into metadata (got %v)", metaNames)
		}
	})

	t.Run("oneOf enum union on table scale", func(t *testing.T) {
		props := m.ResolveAt([]string{"spec"}, map[string]string{"": "Table"}).Props()
		for _, p := range props {
			if p.Name != "scale" {
				continue
			}
			if len(p.Enum) == 0 {
				t.Errorf("scale enum lost through oneOf composition: %+v", p)
			}
			return
		}
		t.Error("scale prop not found on Table spec")
	})

	// order and titleOrder are an anyOf of keywords and a token pattern; the
	// keywords must still complete.
	t.Run("order keywords through anyOf", func(t *testing.T) {
		for _, c := range []struct {
			kind, field string
			want        []string
		}{
			{"Table", "order", []string{"auto", "category", "subcategory", "ac1", "inherited-closest", "inherited-page"}},
			{"LayoutPage", "titleOrder", []string{"category", "rowgroupindex", "pl1"}},
			{"LayoutCard", "titleOrder", []string{"category", "ac1", "inherited-page"}},
		} {
			vals := m.ResolveAt([]string{"spec", c.field}, map[string]string{"": c.kind}).EnumValues()
			for _, want := range c.want {
				if !hasString(vals, want) {
					t.Errorf("%s %s completion missing %q (got %v)", c.kind, c.field, want, vals)
				}
			}
		}
	})
}

// TestParse_EmbeddedSchemaKinds locks the walker to the embedded schema: the
// MCP server parses exactly these bytes to project a kind's spec.
func TestParse_EmbeddedSchemaKinds(t *testing.T) {
	if kinds := Parse(schema.DocumentSchemaBytes()).Kinds(); len(kinds) == 0 {
		t.Fatal("embedded schema yields no kinds")
	}
}

func TestProps_TypesUnionAcrossVariants(t *testing.T) {
	m := miniModel(t)
	for _, p := range m.ResolveAt([]string{"spec"}, map[string]string{"": "Table"}).Props() {
		if p.Name == "grouped" && !slices.Equal(p.Types, []string{"boolean"}) {
			t.Errorf("grouped Types = %v, want [boolean]", p.Types)
		}
	}
	full := Parse(schema.DocumentSchemaBytes())
	for _, p := range full.ResolveAt([]string{"spec"}, map[string]string{"": "Table"}).Props() {
		if p.Name != "dataset" {
			continue
		}
		if len(p.Types) < 2 || p.Type != p.Types[0] {
			t.Errorf("dataset Types = %v (Type %q): want the union of the oneOf branches, first one matching Type", p.Types, p.Type)
		}
	}
}

func TestIsMap(t *testing.T) {
	m := miniModel(t)
	if !m.ResolveAt([]string{"spec"}, map[string]string{"": "I18n"}).IsMap() {
		t.Error("i18n spec (additionalProperties) must be map-shaped")
	}
	if m.ResolveAt([]string{"spec"}, map[string]string{"": "Table"}).IsMap() {
		t.Error("Table spec must not be map-shaped")
	}
}

func TestResolveRefIntoArray(t *testing.T) {
	m := Parse(json.RawMessage(`{"allOf":[{"x":1},{"then":{"properties":{"spec":{"properties":{"title":{"type":"string"}}}}}}],
		"properties":{"child":{"properties":{"spec":{"$ref":"#/allOf/1/then/properties/spec"}}}}}`))
	props := m.ResolveAt([]string{"child", "spec"}, map[string]string{}).Props()
	if !hasString(propNames(props), "title") {
		t.Fatalf("want title through an allOf pointer, got %v", propNames(props))
	}
	if m.resolveRef("#/allOf/9/then") != nil || m.resolveRef("#/allOf/x") != nil {
		t.Error("out-of-range or non-numeric index must not resolve")
	}
}

func TestAnnotationScaffoldHasNoArrowEnd(t *testing.T) {
	body := ScaffoldBody(Parse(schema.DocumentSchemaBytes()), "Annotation", "bino.bi/v1alpha1", false)
	if !strings.Contains(body, "target:") {
		t.Fatalf("no target in:\n%s", body)
	}
	if strings.Contains(body, "\n  to:") {
		t.Fatalf("to is only for an arrow:\n%s", body)
	}
}

func TestTypesOf(t *testing.T) {
	if got := typesOf("string"); len(got) != 1 || got[0] != "string" {
		t.Fatalf("got %v", got)
	}
	if got := typesOf([]any{"string", "array"}); len(got) != 2 || got[1] != "array" {
		t.Fatalf("got %v", got)
	}
	if got := typesOf(nil); got != nil {
		t.Fatalf("got %v", got)
	}
}

// choiceSchema has the ways a schema offers a choice of required fields.
const choiceSchema = `{
  "$defs": {
    "token": {"type": "string", "pattern": "^ac1$"},
    "choice": {
      "type": "object",
      "required": ["id"],
      "properties": {"id": {}, "query": {}, "source": {}, "columns": {}, "note": {}},
      "anyOf": [
        {"required": ["query", "id"]},
        {"required": ["source", "columns"]}
      ]
    },
    "choiceBase": {"type": "object", "properties": {"by": {}, "items": {}}}
  },
  "properties": {
    "choice": {"$ref": "#/$defs/choice"},
    "refOrInline": {"oneOf": [
      {"$ref": "#/$defs/token"},
      {"enum": ["auto"]},
      {"$ref": "#/$defs/choice"},
      {"type": "array", "items": {"$ref": "#/$defs/choice"}}
    ]},
    "split": {"allOf": [{"$ref": "#/$defs/choiceBase"}], "anyOf": [{"required": ["by"]}, {"required": ["items"]}]},
    "common": {"properties": {"a": {}, "b": {}, "c": {}}, "oneOf": [
      {"required": ["a", "b"]},
      {"required": ["b", "c"]}
    ]},
    "optional": {"properties": {"a": {}, "b": {}}, "anyOf": [{"required": ["a"]}, {"properties": {"b": {}}}]},
    "nested": {"properties": {"a": {}, "b": {}, "c": {}, "d": {}}, "oneOf": [
      {"required": ["a"], "anyOf": [{"required": ["b"]}, {"required": ["c"]}]},
      {"required": ["d"]}
    ]},
    "contained": {"properties": {"a": {}, "b": {}, "c": {}}, "anyOf": [
      {"required": ["a", "b"]},
      {"required": ["b", "a"]},
      {"required": ["a", "b", "c"]},
      {"required": ["c"]}
    ]},
    "sum": {"properties": {"a": {}, "b": {}, "c": {}}, "required": ["a"], "allOf": [{"required": ["b"]}, {"required": ["c"]}]}
  }
}`

func requiredNames(n Node) []string {
	var out []string
	for _, p := range n.Props() {
		if p.Required {
			out = append(out, p.Name)
		}
	}
	sort.Strings(out)
	return out
}

func TestRequiredAcrossBranches(t *testing.T) {
	m := Parse(json.RawMessage(choiceSchema))
	for _, c := range []struct {
		field    string
		required []string
		oneOf    [][]string
	}{
		{"choice", []string{"id"}, [][]string{{"query"}, {"source", "columns"}}},
		// A text or a list has no fields, so these branches do not count.
		{"refOrInline", []string{"id"}, [][]string{{"query"}, {"source", "columns"}}},
		{"split", nil, [][]string{{"by"}, {"items"}}},
		{"common", []string{"b"}, [][]string{{"a"}, {"c"}}},
		{"optional", nil, nil},
		{"nested", nil, [][]string{{"a", "b"}, {"a", "c"}, {"d"}}},
		{"contained", nil, [][]string{{"a", "b"}, {"c"}}},
		{"sum", []string{"a", "b", "c"}, nil},
	} {
		n := m.ResolveAt([]string{c.field}, nil)
		if got := requiredNames(n); !slices.Equal(got, c.required) {
			t.Errorf("%s: required = %v, want %v", c.field, got, c.required)
		}
		if got := n.OneOf(); !slices.EqualFunc(got, c.oneOf, slices.Equal) {
			t.Errorf("%s: one of = %v, want %v", c.field, got, c.oneOf)
		}
	}
}

// A child position is described by more than one schema node with the same
// choice. The choice must not be multiplied with itself.
func TestOneOfThroughSeveralNodes(t *testing.T) {
	m := Parse(schema.DocumentSchemaBytes())
	for _, c := range []struct {
		path  string
		kinds map[string]string
		want  [][]string
	}{
		{
			"spec.children.0.spec.children.0.spec.panels",
			map[string]string{"": "LayoutPage", "spec.children.0": "LayoutCard", "spec.children.0.spec.children.0": "SmallMultiple"},
			[][]string{{"by"}, {"items"}},
		},
		{
			"spec.children.0.spec.dataset",
			map[string]string{"": "Grid", "spec.children.0": "Table"},
			[][]string{{"query"}, {"prql"}, {"source"}},
		},
	} {
		if got := m.ResolveAt(strings.Split(c.path, "."), c.kinds).OneOf(); !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("%s: one of = %v, want %v", c.path, got, c.want)
		}
	}
}

// A plugin schema can have many independent choices. Their combinations must
// not grow without a limit.
func TestOneOfIsBounded(t *testing.T) {
	props, parts := make([]string, 0, 40), make([]string, 0, 40)
	for i := range 40 {
		a, b := "a"+strconv.Itoa(i), "b"+strconv.Itoa(i)
		props = append(props, `"`+a+`":{},"`+b+`":{}`)
		parts = append(parts, `{"anyOf":[{"required":["`+a+`"]},{"required":["`+b+`"]}]}`)
	}
	m := Parse(json.RawMessage(`{"required":["id"],"properties":{"id":{},` + strings.Join(props, ",") + `},"allOf":[` + strings.Join(parts, ",") + `]}`))
	n := m.ResolveAt(nil, nil)
	if got := requiredNames(n); !slices.Equal(got, []string{"id"}) {
		t.Errorf("required = %v, want [id]", got)
	}
	if got := len(n.OneOf()); got == 0 || got > maxWays {
		t.Errorf("%d ways, want 1 to %d", got, maxWays)
	}
}

func TestScaffoldWritesOneBranch(t *testing.T) {
	kindSchema := func(branches string) *Model {
		return Parse(json.RawMessage(`{"properties":{"kind":{"enum":["Q"]}},
			"allOf":[{"if":{"properties":{"kind":{"const":"Q"}}},"then":{"properties":{"spec":{
				"required":["name"],
				"properties":{"name":{},"query":{},"source":{},"mapping":{}},
				"anyOf":` + branches + `}}}}]}`))
	}
	for _, c := range []struct{ branches, plain, snippet string }{
		{
			`[{"required":["query"]},{"required":["source","mapping"]}]`,
			"spec:\n  name: \n  query: ",
			"spec:\n  name: ${2}\n  query: ${3}",
		},
		{
			`[{"required":["source","mapping"]},{"required":["query"]}]`,
			"spec:\n  mapping: \n  name: \n  source: ",
			"spec:\n  mapping: ${2}\n  name: ${3}\n  source: ${4}",
		},
	} {
		m := kindSchema(c.branches)
		if got := ScaffoldBody(m, "Q", "v1", false); !strings.HasSuffix(got, c.plain) {
			t.Errorf("plain scaffold:\n%s\nwant the end:\n%s", got, c.plain)
		}
		if got := ScaffoldBody(m, "Q", "v1", true); !strings.HasSuffix(got, c.snippet) {
			t.Errorf("snippet scaffold:\n%s\nwant the end:\n%s", got, c.snippet)
		}
	}
}

func TestKindDocMarkdownNamesTheChoice(t *testing.T) {
	doc := KindDocMarkdown(Parse(schema.DocumentSchemaBytes()), "DataSet")
	if !strings.HasSuffix(doc, "One of: `query` | `prql` | `source`") || strings.Contains(doc, "Required:") {
		t.Errorf("DataSet doc must name the choice and no required field:\n%s", doc)
	}
}

func TestScaffoldDataSet(t *testing.T) {
	m := Parse(schema.DocumentSchemaBytes())
	plain, snippet := ScaffoldBody(m, "DataSet", "v1", false), ScaffoldBody(m, "DataSet", "v1", true)
	for _, want := range []string{"  source: ${2}\n", "    category: ${3}\n", "    date: ${4}\n", "    ac1: ${5}\n"} {
		if !strings.Contains(snippet, want) {
			t.Errorf("no %q in the snippet\n%s", want, snippet)
		}
		if i := strings.Index(want, "$"); !strings.Contains(plain, want[:i]+"\n") {
			t.Errorf("no %q in the plain text\n%s", want[:i], plain)
		}
	}
	if got := regexp.MustCompile(`\$\{\d\}`).ReplaceAllString(strings.Replace(snippet, "${1:name}", "name", 1), ""); got != plain {
		t.Errorf("snippet\n%s\nplain\n%s", got, plain)
	}
}
