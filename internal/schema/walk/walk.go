package walk

import (
	"encoding/json"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Model is a parsed view of the merged JSON schema. It exposes what
// completion, hover and schema projections need: the kind list and a
// path-walking resolver over the schema's $ref/allOf/oneOf/if-then composition.
type Model struct {
	doc map[string]any
}

// Parse decodes the merged document schema. A schema that fails to decode
// yields an empty model, which every method tolerates.
func Parse(merged json.RawMessage) *Model {
	var doc map[string]any
	if json.Unmarshal(merged, &doc) != nil {
		return &Model{}
	}
	return &Model{doc: doc}
}

// Empty reports that no schema is loaded (cold start or backend failure).
// Completion built from an empty model must be marked incomplete so the client
// re-queries instead of caching the empty list for the whole typing session.
func (m *Model) Empty() bool { return m.doc == nil }

// Kinds returns every manifest kind known to the schema, preferring the explicit
// properties.kind.enum and falling back to the per-kind allOf consts.
func (m *Model) Kinds() []string {
	if m.doc == nil {
		return nil
	}
	if props, ok := m.doc["properties"].(map[string]any); ok {
		if kind, ok := props["kind"].(map[string]any); ok {
			if enum, ok := kind["enum"].([]any); ok {
				return toStrings(enum)
			}
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, block := range m.allOf() {
		if c := kindConst(block); c != "" && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// PropInfo is the completion-relevant metadata of one schema property.
type PropInfo struct {
	Name        string
	Description string
	Enum        []string
	Type        string
	// Types lists every type declared across the property's variants in
	// first-seen order (Type keeps only the first). A oneOf of string and
	// array yields [string array].
	Types    []string
	Default  any
	Required bool
	// Pattern is the first string pattern across the variants. With it, Enum
	// lists only keywords, not every valid value.
	Pattern string
}

// KindDoc returns a kind's spec description (the per-kind prose carried by the
// schema's spec $defs) and its required spec field names, sorted.
func (m *Model) KindDoc(kind string) (desc string, required []string) {
	node := m.ResolveAt([]string{"spec"}, map[string]string{"": kind})
	for _, p := range node.Props() {
		if p.Required {
			required = append(required, p.Name)
		}
	}
	sort.Strings(required)
	// The description must come from the kind's own spec def, not the generic
	// root `spec` envelope the ResolveAt variants list first - read the
	// discriminated branch directly.
	for _, block := range m.allOf() {
		if kindConst(block) != kind {
			continue
		}
		then, _ := block["then"].(map[string]any)
		props, _ := then["properties"].(map[string]any)
		for _, v := range m.normalize(props["spec"], "", 0, map[string]bool{}) {
			if d, _ := v["description"].(string); d != "" {
				desc = d
				break
			}
		}
		if desc != "" {
			break
		}
	}
	return desc, required
}

// Node is the resolver's verdict for a path: the set of raw schema
// objects that could describe the position. Multiple variants arise from
// oneOf/anyOf and from allOf members, which are kept flat - helpers union
// across them, which is exactly the candidate semantics completion wants.
type Node struct {
	m        *Model
	variants []map[string]any
	// roots are the schema nodes that variants were expanded from, resolved for
	// kind. The flat variants do not say which of them exclude each other.
	roots []any
	kind  string
}

// maxSchemaDepth caps normalize recursion as a backstop; the visited-$ref set
// is the real cycle guard (layoutChild → layoutCardSpec → children is cyclic).
const maxSchemaDepth = 32

// ResolveAt walks the schema along a document path (mapping keys and sequence
// indices), discriminating kind-conditional branches with the document's
// kinds-by-path (see reportspec.PositionContext.KindsByPath; "" = root).
func (m *Model) ResolveAt(path []string, kinds map[string]string) Node {
	if m.doc == nil {
		return Node{m: m}
	}
	cur := m.normalize(m.doc, kinds[""], 0, map[string]bool{})
	roots := []any{m.doc}
	dotted := ""
	for _, seg := range path {
		if dotted == "" {
			dotted = seg
		} else {
			dotted += "." + seg
		}
		roots = nil
		for _, v := range cur {
			for _, sub := range m.step(v, seg) {
				roots = append(roots, sub)
			}
		}
		var expanded []map[string]any
		for _, v := range roots {
			expanded = append(expanded, m.normalize(v, kinds[dotted], 0, map[string]bool{})...)
		}
		cur = expanded
	}
	return Node{m: m, variants: cur, roots: roots, kind: kinds[dotted]}
}

// normalize expands one raw schema node into its concrete variants: $refs are
// followed, allOf members flattened in, kind-discriminated conditionals
// resolved against the document's kind at this level, other conditionals
// unioned (then + else), and oneOf/anyOf branches all kept.
func (m *Model) normalize(node any, kind string, depth int, seen map[string]bool) []map[string]any {
	obj, ok := node.(map[string]any)
	if !ok || depth > maxSchemaDepth {
		return nil
	}
	if ref, ok := obj["$ref"].(string); ok {
		if seen[ref] {
			return nil
		}
		seen[ref] = true
		out := m.normalize(m.resolveRef(ref), kind, depth+1, seen)
		delete(seen, ref) // guard chains, not siblings: diamonds stay resolvable
		return out
	}
	variants := []map[string]any{obj}
	expand := func(sub any) {
		variants = append(variants, m.normalize(sub, kind, depth+1, seen)...)
	}
	m.eachMember(obj, kind, expand)
	for _, key := range []string{"oneOf", "anyOf"} {
		if branches, ok := obj[key].([]any); ok {
			for _, b := range branches {
				expand(b)
			}
		}
	}
	return variants
}

// eachMember visits the sub-schemas that hold together with obj: its allOf
// members and the branches of its conditionals.
func (m *Model) eachMember(obj map[string]any, kind string, visit func(any)) {
	if allOf, ok := obj["allOf"].([]any); ok {
		for _, member := range allOf {
			mo, ok := member.(map[string]any)
			if !ok {
				continue
			}
			if _, isCond := mo["if"]; isCond {
				m.expandConditional(mo, kind, visit)
				continue
			}
			visit(mo)
		}
	}
	// An object-level conditional (if/then/else beside other keys) - the shape
	// layoutChild uses to switch a child's spec on `ref` presence.
	if _, isCond := obj["if"]; isCond {
		m.expandConditional(obj, kind, visit)
	}
}

// maxWays bounds the combinations of independent choices in one object.
const maxWays = 64

// ways returns the sets of fields that satisfy the required keywords of a
// schema node, one set per way to do it, in schema order. What allOf members
// and conditionals ask for adds up, each oneOf and anyOf branch is a way of its
// own. A node that admits no object, like the text in a oneOf of text and
// object, has no way.
func (m *Model) ways(node any, kind string, depth int, seen map[string]bool) [][]string {
	obj, ok := node.(map[string]any)
	if !ok || depth > maxSchemaDepth {
		return [][]string{nil}
	}
	if ref, ok := obj["$ref"].(string); ok {
		if seen[ref] {
			return [][]string{nil}
		}
		seen[ref] = true
		out := m.ways(m.resolveRef(ref), kind, depth+1, seen)
		delete(seen, ref)
		return out
	}
	types := typesOf(obj["type"])
	if (len(types) > 0 && !slices.Contains(types, "object")) || obj["enum"] != nil || obj["const"] != nil {
		return nil
	}
	req, _ := obj["required"].([]any)
	out := [][]string{toStrings(req)}
	m.eachMember(obj, kind, func(sub any) {
		out = joinWays(out, m.ways(sub, kind, depth+1, seen))
	})
	for _, key := range []string{"oneOf", "anyOf"} {
		branches, ok := obj[key].([]any)
		if !ok {
			continue
		}
		var either [][]string
		for _, b := range branches {
			either = append(either, m.ways(b, kind, depth+1, seen)...)
		}
		out = joinWays(out, either)
	}
	return out
}

// joinWays combines every way of a with every way of b. A way that asks for all
// fields of another one is left out: the shorter one is enough. Above maxWays
// only the fields that all ways of b share are kept.
func joinWays(a, b [][]string) [][]string {
	if len(a)*len(b) > maxWays {
		b = [][]string{sharedFields(b)}
	}
	out := [][]string{}
	for _, x := range a {
		for _, y := range b {
			way := appendUniqueStrings(slices.Clone(x), y)
			if slices.ContainsFunc(out, func(o []string) bool { return containsAll(way, o) }) {
				continue
			}
			out = slices.DeleteFunc(out, func(o []string) bool { return containsAll(o, way) })
			out = append(out, way)
		}
	}
	return out
}

// containsAll reports whether every field of sub is in way, in any order.
func containsAll(way, sub []string) bool {
	return !slices.ContainsFunc(sub, func(f string) bool { return !slices.Contains(way, f) })
}

// sharedFields returns the fields that are in every way.
func sharedFields(ways [][]string) []string {
	if len(ways) == 0 {
		return nil
	}
	var out []string
	for _, f := range ways[0] {
		if !slices.ContainsFunc(ways[1:], func(w []string) bool { return !slices.Contains(w, f) }) {
			out = append(out, f)
		}
	}
	return out
}

// ways returns the ways to satisfy all schema nodes that describe the position.
func (n Node) ways() [][]string {
	out := [][]string{nil}
	for _, root := range n.roots {
		if w := n.m.ways(root, n.kind, 0, map[string]bool{}); len(w) > 0 {
			out = joinWays(out, w)
		}
	}
	return out
}

// OneOf returns the choice of required fields at the position, in schema order:
// the object needs all fields of one of the sets, besides the fields that Props
// marks as required. It is nil when there is no choice, or when one of the ways
// needs no further field.
func (n Node) OneOf() [][]string {
	ways := n.ways()
	shared := sharedFields(ways)
	var out [][]string
	for _, w := range ways {
		rest := slices.DeleteFunc(slices.Clone(w), func(f string) bool { return slices.Contains(shared, f) })
		if len(rest) == 0 {
			return nil
		}
		out = append(out, rest)
	}
	return out
}

// expandConditional applies one if/then/else block: a kind-discriminated
// condition contributes `then` only when the document kind matches (nothing
// when the kind is unknown - offering every kind's fields would be noise); any
// other condition cannot be decided statically, so both branches are unioned.
func (m *Model) expandConditional(obj map[string]any, kind string, expand func(any)) {
	if kc := kindConst(obj); kc != "" {
		if kc == kind {
			expand(obj["then"])
		}
		return
	}
	expand(obj["then"])
	expand(obj["else"])
}

// step descends one path segment: a numeric segment enters `items`, a named
// one enters `properties` (falling back to `additionalProperties` for
// map-shaped nodes like i18n content).
func (m *Model) step(obj map[string]any, seg string) []map[string]any {
	if isIndexSegment(seg) {
		if items, ok := obj["items"].(map[string]any); ok {
			return []map[string]any{items}
		}
		return nil
	}
	if props, ok := obj["properties"].(map[string]any); ok {
		if sub, ok := props[seg].(map[string]any); ok {
			return []map[string]any{sub}
		}
	}
	if ap, ok := obj["additionalProperties"].(map[string]any); ok {
		return []map[string]any{ap}
	}
	return nil
}

func isIndexSegment(seg string) bool {
	if seg == "" {
		return false
	}
	for i := 0; i < len(seg); i++ {
		if seg[i] < '0' || seg[i] > '9' {
			return false
		}
	}
	return true
}

// Props returns the union of the variants' properties. `required` entries may
// name properties defined in a sibling variant (tableSpec declares required
// while tableSpecBase declares the properties), so requiredness is collected
// for the whole position first. A property that only some oneOf or anyOf
// branches ask for is not required, see OneOf.
func (n Node) Props() []PropInfo {
	required := sharedFields(n.ways())
	index := map[string]int{}
	var out []PropInfo
	for _, v := range n.variants {
		props, ok := v["properties"].(map[string]any)
		if !ok {
			continue
		}
		for name, raw := range props {
			if i, ok := index[name]; ok {
				n.m.enrichProp(&out[i], raw)
				continue
			}
			p := PropInfo{Name: name, Required: slices.Contains(required, name)}
			n.m.enrichProp(&p, raw)
			index[name] = len(out)
			out = append(out, p)
		}
	}
	return out
}

// enrichProp fills a property's completion metadata from its (possibly
// $ref/oneOf-composed) schema, unioning enums and keeping the first
// description/type/default found.
func (m *Model) enrichProp(p *PropInfo, raw any) {
	for _, v := range m.normalize(raw, "", 0, map[string]bool{}) {
		if p.Description == "" {
			p.Description, _ = v["description"].(string)
		}
		for _, t := range typesOf(v["type"]) {
			if p.Type == "" {
				p.Type = t
			}
			p.Types = appendUniqueStrings(p.Types, []string{t})
		}
		if p.Default == nil {
			p.Default = v["default"]
		}
		p.Enum = appendUniqueStrings(p.Enum, enumOf(v))
		if p.Pattern == "" {
			p.Pattern, _ = v["pattern"].(string)
		}
	}
}

// EnumValues returns the union of the variants' enum/const values, including
// the item enums of array-shaped variants (a oneOf of `enum` and `array of
// enum` completes the same tokens either way).
func (n Node) EnumValues() []string {
	var out []string
	for _, v := range n.variants {
		out = appendUniqueStrings(out, enumOf(v))
		if items, ok := v["items"].(map[string]any); ok {
			for _, iv := range n.m.normalize(items, "", 0, map[string]bool{}) {
				out = appendUniqueStrings(out, enumOf(iv))
			}
		}
	}
	return out
}

// Examples returns the texts in the examples of the variants.
func (n Node) Examples() []string {
	var out []string
	for _, v := range n.variants {
		examples, _ := v["examples"].([]any)
		out = appendUniqueStrings(out, toStrings(examples))
	}
	return out
}

// Pattern returns the first string pattern across the variants, or "".
func (n Node) Pattern() string {
	for _, v := range n.variants {
		if p, _ := v["pattern"].(string); p != "" {
			return p
		}
	}
	return ""
}

// DefaultValue returns the first declared default across the variants.
func (n Node) DefaultValue() any {
	for _, v := range n.variants {
		if d, ok := v["default"]; ok && d != nil {
			return d
		}
	}
	return nil
}

// Doc returns the first non-empty description across the variants.
func (n Node) Doc() string {
	for _, v := range n.variants {
		if d, _ := v["description"].(string); d != "" {
			return d
		}
	}
	return ""
}

// Prop returns the named property's metadata at this node, if declared.
func (n Node) Prop(name string) (PropInfo, bool) {
	for _, p := range n.Props() {
		if p.Name == name {
			return p, true
		}
	}
	return PropInfo{}, false
}

// IsObject reports whether any variant is object-shaped (a position where key
// completion applies, e.g. a bare `- ` under `children:`).
func (n Node) IsObject() bool {
	for _, v := range n.variants {
		if t, _ := v["type"].(string); t == "object" {
			return true
		}
		if _, ok := v["properties"].(map[string]any); ok {
			return true
		}
	}
	return false
}

// IsBool reports whether any variant is boolean-typed.
func (n Node) IsBool() bool {
	for _, v := range n.variants {
		if t, _ := v["type"].(string); t == "boolean" {
			return true
		}
	}
	return false
}

// IsMap reports whether any variant is map-shaped (an object-valued
// additionalProperties): its keys are user-chosen, so any named properties are
// examples rather than an enumerable key set.
func (n Node) IsMap() bool {
	for _, v := range n.variants {
		if _, ok := v["additionalProperties"].(map[string]any); ok {
			return true
		}
	}
	return false
}

// enumOf reads a node's own enum (or const, a one-value enum) as strings.
func enumOf(v map[string]any) []string {
	if enum, ok := v["enum"].([]any); ok {
		return toStrings(enum)
	}
	if c, ok := v["const"].(string); ok {
		return []string{c}
	}
	return nil
}

func appendUniqueStrings(dst []string, add []string) []string {
	for _, s := range add {
		found := false
		for _, d := range dst {
			if d == s {
				found = true
				break
			}
		}
		if !found {
			dst = append(dst, s)
		}
	}
	return dst
}

// resolveRef follows a local JSON pointer ("#/$defs/foo", "#/allOf/3/then").
func (m *Model) resolveRef(ref string) map[string]any {
	if m.doc == nil || !strings.HasPrefix(ref, "#/") {
		return nil
	}
	var cur any = m.doc
	for p := range strings.SplitSeq(strings.TrimPrefix(ref, "#/"), "/") {
		p = strings.ReplaceAll(strings.ReplaceAll(p, "~1", "/"), "~0", "~")
		switch c := cur.(type) {
		case map[string]any:
			cur = c[p]
		case []any:
			// Plugin layout children point into the root allOf.
			i, err := strconv.Atoi(p)
			if err != nil || i < 0 || i >= len(c) {
				return nil
			}
			cur = c[i]
		default:
			return nil
		}
	}
	out, _ := cur.(map[string]any)
	return out
}

func (m *Model) allOf() []map[string]any {
	if m.doc == nil {
		return nil
	}
	raw, ok := m.doc["allOf"].([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(raw))
	for _, b := range raw {
		if block, ok := b.(map[string]any); ok {
			out = append(out, block)
		}
	}
	return out
}

// kindConst reads if.properties.kind.const from a conditional block.
func kindConst(block map[string]any) string {
	ifClause, ok := block["if"].(map[string]any)
	if !ok {
		return ""
	}
	props, ok := ifClause["properties"].(map[string]any)
	if !ok {
		return ""
	}
	kind, ok := props["kind"].(map[string]any)
	if !ok {
		return ""
	}
	c, _ := kind["const"].(string)
	return c
}

func toStrings(raw []any) []string {
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// typesOf reads the type keyword: one name, or a list of names.
func typesOf(raw any) []string {
	switch t := raw.(type) {
	case string:
		if t != "" {
			return []string{t}
		}
	case []any:
		var out []string
		for _, e := range t {
			if name, _ := e.(string); name != "" {
				out = append(out, name)
			}
		}
		return out
	}
	return nil
}
