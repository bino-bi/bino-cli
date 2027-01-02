package walk

import (
	"encoding/json"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// KindDocMarkdown renders a kind's description plus its required spec fields
// and the choice between sets of fields, if the spec has one.
func KindDocMarkdown(m *Model, kind string) string {
	desc, req := m.KindDoc(kind)
	var parts []string
	if desc != "" {
		parts = append(parts, desc)
	}
	if len(req) > 0 {
		parts = append(parts, "Required: `"+strings.Join(req, "`, `")+"`")
	}
	if sets := m.ResolveAt([]string{"spec"}, map[string]string{"": kind}).OneOf(); len(sets) > 0 {
		choices := make([]string, len(sets))
		for i, set := range sets {
			choices[i] = "`" + strings.Join(set, "`, `") + "`"
		}
		parts = append(parts, "One of: "+strings.Join(choices, " | "))
	}
	return strings.Join(parts, "\n\n")
}

// ScaffoldAPIVersion reads the schema's apiVersion const/enum, with the
// current version as fallback.
func ScaffoldAPIVersion(m *Model) string {
	node := m.ResolveAt([]string{"apiVersion"}, nil)
	if vals := node.EnumValues(); len(vals) > 0 {
		return vals[0]
	}
	return "bino.bi/v1alpha1"
}

// ScaffoldBody renders a kind's full-document template. Tabstops cover
// metadata.name, every required spec field and the first set of fields where
// the spec has a choice; defaults are pre-filled and enums become snippet
// choices. With snippets false a plain-text body is rendered instead. A DataSet
// starts with a mapping.
func ScaffoldBody(m *Model, kind, apiVersion string, snippets bool) string {
	var b strings.Builder
	b.WriteString("apiVersion: " + apiVersion + "\n")
	b.WriteString("kind: " + kind + "\n")
	b.WriteString("metadata:\n")
	if snippets {
		b.WriteString("  name: ${1:name}\n")
	} else {
		b.WriteString("  name: name\n")
	}
	b.WriteString("spec:")
	node := m.ResolveAt([]string{"spec"}, map[string]string{"": kind})
	if kind == "DataSet" {
		b.WriteString("\n" + mappingBody(snippets))
		return b.String()
	}
	var chosen []string
	if sets := node.OneOf(); len(sets) > 0 {
		chosen = sets[0]
	}
	var required []PropInfo
	for _, p := range node.Props() {
		if p.Required || slices.Contains(chosen, p.Name) {
			required = append(required, p)
		}
	}
	sort.Slice(required, func(i, j int) bool { return required[i].Name < required[j].Name })
	if len(required) == 0 {
		if snippets {
			b.WriteString("\n  $2")
		} else {
			b.WriteString(" {}")
		}
		return b.String()
	}
	tab := 2
	for _, p := range required {
		b.WriteString("\n  " + p.Name + ": " + scaffoldValue(p, tab, snippets))
		tab++
	}
	return b.String()
}

// mappingBody renders the spec of a DataSet with a mapping, the way to fill it
// without SQL. Only comments show a plan: a guess gives a wrong variance.
func mappingBody(snippets bool) string {
	body := `  source: ${2}
  mapping:
    # Left is a column of Bino, right a column of the source.
    category: ${3}
    date: ${4}
    # Numbers: ac is actual, pp a previous period, fc forecast, pl plan.
    # Bino adds up the rows with the same values in the columns above.
    ac1: ${5}
    # When one column has all numbers and another says what a row is:
    # pl1: { column: Sales, where: { Version: Plan } }
    # Do not guess which column or value is the plan: a wrong one gives a wrong variance.`
	if !snippets {
		body = strings.NewReplacer("${2}", "", "${3}", "", "${4}", "", "${5}", "").Replace(body)
	}
	return body
}

// scaffoldValue renders one required field's placeholder.
func scaffoldValue(p PropInfo, tab int, snippets bool) string {
	if !snippets {
		switch {
		case p.Default != nil:
			return RenderDefault(p.Default)
		case len(p.Enum) > 0:
			return p.Enum[0]
		default:
			return ""
		}
	}
	n := strconv.Itoa(tab)
	switch {
	case p.Default != nil:
		return "${" + n + ":" + RenderDefault(p.Default) + "}"
	case len(p.Enum) > 0:
		return "${" + n + "|" + strings.Join(p.Enum, ",") + "|}"
	default:
		return "${" + n + "}"
	}
}

// RenderDefault renders a schema default for display (strings unquoted).
func RenderDefault(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
