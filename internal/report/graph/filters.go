package graph

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	reportspec "bino.bi/bino/internal/report/spec"
)

// Filter is a filter of a component, with its references and params resolved.
type Filter struct {
	// Dataset is the binding whose rows it selects, as written.
	Dataset string
	Text    string
	// Path is the dotted path of the filter in the spec.
	Path string
}

// Filters returns the filters in the effective spec of a component. The nodes
// of a Tree that have a ref are not in it, and not a base of a SmallMultiple
// that gets its filter from a ref.
func Filters(kind string, raw json.RawMessage) []Filter {
	f := specFields(raw)
	var out []Filter
	add := func(dataset, text, path string) {
		if text = strings.TrimSpace(text); dataset == "" || text == "" {
			return
		}
		if filter := (Filter{dataset, text, path}); !slices.Contains(out, filter) {
			out = append(out, filter)
		}
	}
	switch kind {
	case "Table", "ChartStructure", "ChartTime", "ChartScatter", "ChartBubble", "ChartBullet":
		add(f.dataset(), f.str("filter"), "filter")
	case "Tree":
		var nodes []treeNodeSpec
		f.decode("nodes", &nodes)
		for i, n := range nodes {
			if n.Ref != "" {
				continue
			}
			for _, nf := range Filters(n.Kind, n.Spec) {
				add(nf.Dataset, nf.Text, fmt.Sprintf("nodes.%d.spec.%s", i, nf.Path))
			}
		}
	case "SmallMultiple":
		var base gridChildSpec
		f.decode("base", &base)
		for _, p := range f.panels() {
			add(p.dataset, f.str("filter"), "filter")
			add(p.dataset, specFields(base.Spec).str("filter"), "base.spec.filter")
			if p.item >= 0 {
				add(p.dataset, p.filter, fmt.Sprintf("panels.items.%d.filter", p.item))
			}
		}
	}
	return out
}

// baseFilters returns the filters of the base of a SmallMultiple for the dataset
// of each panel. base are those of the base alone. One that the SmallMultiple
// writes is in its own Filters.
func baseFilters(smallMultiple json.RawMessage, base []Filter) []Filter {
	f := specFields(smallMultiple)
	var out []Filter
	var spec struct {
		Spec fields `json:"spec"`
	}
	if f.decode("base", &spec) && spec.Spec["filter"] != nil {
		return nil
	}
	for _, p := range f.panels() {
		for _, filter := range base {
			filter.Dataset = p.dataset
			if p.dataset != "" && !slices.Contains(out, filter) {
				out = append(out, filter)
			}
		}
	}
	return out
}

// dataset is the binding of a component that draws one dataset.
func (f fields) dataset() string {
	var list reportspec.DatasetList
	f.decode("dataset", &list)
	if names := list.Strings(); len(names) > 0 {
		return strings.TrimSpace(names[0])
	}
	return ""
}

// filterPanel is an entry of panels.items with the dataset it reads, or with
// item -1 all panels of panels.by.
type filterPanel struct {
	item            int
	dataset, filter string
}

func (f fields) panels() []filterPanel {
	var panels struct {
		By    string `json:"by"`
		Items []struct {
			Dataset string `json:"dataset"`
			Filter  string `json:"filter"`
		} `json:"items"`
	}
	f.decode("panels", &panels)
	var out []filterPanel
	if panels.By != "" {
		out = append(out, filterPanel{-1, f.dataset(), ""})
	}
	for i, item := range panels.Items {
		dataset := strings.TrimSpace(item.Dataset)
		if dataset == "" {
			dataset = f.dataset()
		}
		out = append(out, filterPanel{i, dataset, item.Filter})
	}
	return out
}

// Comparison is a column that a filter compares with a text.
type Comparison struct {
	Column string
	// Op is "=", "<>", "<", "<=", ">", ">=" or "LIKE", with the column on the
	// left side. IN is "=", and NOT IN is "<>".
	Op    string
	Value string
}

var comparisonOps = map[string]string{
	"=": "=", "==": "=", "===": "=", "<>": "<>", "!=": "<>", "!==": "<>",
	"<": "<", "<=": "<=", ">": ">", ">=": ">=",
}

var flippedOps = map[string]string{"=": "=", "<>": "<>", "<": ">", "<=": ">=", ">": "<", ">=": "<="}

// filterPart is a token of a filter with the text between it and the one before.
type filterPart struct {
	before  string
	column  string
	keyword string
	text    string
	isText  bool
	call    bool // a name or keyword with an open bracket
}

func filterParts(filter string) []filterPart {
	var parts []filterPart
	before, end := "", 0
	for _, m := range filterToken.FindAllStringSubmatchIndex(filter, -1) {
		group := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return filter[m[2*i]:m[2*i+1]]
		}
		before += filter[end:m[0]]
		end = m[1]
		token := group(0)
		if strings.HasPrefix(token, "--") || strings.HasPrefix(token, "/*") {
			continue
		}
		p := filterPart{before: strings.TrimSpace(before), call: group(5) != ""}
		before = ""
		switch name := group(4); {
		case token[0] == '\'' || token[0] == '"':
			quote := token[:1]
			p.isText, p.text = true, strings.ReplaceAll(token[1:len(token)-1], quote+quote, quote)
		case group(1) != "" || group(2) != "":
			p.column = group(1) + group(2)
		case name != "" && group(3) == "" && filterKeywords[strings.ToUpper(name)]:
			p.keyword = strings.ToUpper(name)
		case name != "" && group(3) == "" && !p.call:
			p.column = name
		}
		parts = append(parts, p)
	}
	return append(parts, filterPart{before: strings.TrimSpace(before + filter[end:])})
}

// Comparisons returns where a filter compares a column with a text: with an
// operator, IN, BETWEEN or LIKE. An expression on one of the sides is left out.
func Comparisons(filter string) []Comparison {
	parts := filterParts(filter)
	last := len(parts) - 1 // it has no token, only the text at the end
	at := func(i int) filterPart { return parts[min(i, last)] }
	starts := func(i int) bool {
		p := parts[i]
		if p.before == "" {
			return i == 0 || parts[i-1].keyword != "" || parts[i-1].call
		}
		return strings.HasSuffix(p.before, "(") || strings.HasSuffix(p.before, ",")
	}
	ends := func(i int) bool { // the operand before part i is complete
		p := at(i)
		if p.before == "" {
			return i >= last || p.keyword != ""
		}
		return strings.ContainsAny(p.before[:1], "),;")
	}
	var out []Comparison
	for i := range parts[:last] {
		left, next := parts[i], at(i+1)
		if left.column == "" && !left.isText || !starts(i) {
			continue
		}
		if op := comparisonOps[next.before]; op != "" && ends(i+2) {
			switch {
			case left.column != "" && next.isText:
				out = append(out, Comparison{left.column, op, next.text})
			case left.isText && next.column != "":
				out = append(out, Comparison{next.column, flippedOps[op], left.text})
			}
			continue
		}
		if left.column == "" || next.before != "" {
			continue
		}
		j, not := i+1, next.keyword == "NOT"
		if not {
			j++
		}
		switch at(j).keyword {
		case "IN":
			op := "="
			if not {
				op = "<>"
			}
			for j++; j < last && parts[j].isText; j++ {
				if ends(j + 1) {
					out = append(out, Comparison{left.column, op, parts[j].text})
				}
			}
		case "LIKE":
			if like := at(j + 1); like.isText && like.before == "" && ends(j+2) {
				out = append(out, Comparison{left.column, "LIKE", like.text})
			}
		case "BETWEEN":
			from, to := at(j+1), at(j+3)
			low, high := ">=", "<="
			if not {
				low, high = "<", ">"
			}
			if from.isText && from.before == "" && at(j+2).keyword == "AND" && at(j+2).before == "" {
				out = append(out, Comparison{left.column, low, from.text})
				if to.isText && to.before == "" && ends(j+4) {
					out = append(out, Comparison{left.column, high, to.text})
				}
			}
		}
	}
	return out
}
