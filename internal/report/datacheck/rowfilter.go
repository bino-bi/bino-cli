package datacheck

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// condition compares a column with constants, each a string or a float64.
type condition struct {
	column, op string // "=" also stands for IN
	values     []any
}

// groups: bracket, comma or operator, text, number, quoted column, word
var conditionToken = regexp.MustCompile(`^\s*(?:([(),]|<=|>=|<>|!==?|={1,3}|<|>)|'((?:''|[^'\\])*)'|(-?\d+(?:\.\d+)?)|\[([^\]']+)\]|([A-Za-z_][A-Za-z0-9_]*))`)

var (
	conditionOps = map[string]string{"=": "=", "==": "=", "===": "=", "<>": "<>", "!=": "<>", "!==": "<>", "<": "<", "<=": "<=", ">": ">", ">=": ">="}
	flippedOp    = map[string]string{"=": "=", "<>": "<>", "<": ">", "<=": ">=", ">": "<", ">=": "<="}
	filterWords  = []string{"AND", "OR", "NOT", "IN", "IS", "NULL", "LIKE", "BETWEEN", "TRUE", "FALSE", "CASE", "EXISTS"}
)

type filterReader struct{ tokens [][]string }

func (r *filterReader) next() (group int, text string) {
	if len(r.tokens) == 0 {
		return 0, ""
	}
	t := r.tokens[0]
	r.tokens = r.tokens[1:]
	for i := 1; i < len(t); i++ {
		if t[i] != "" {
			return i, t[i]
		}
	}
	return 2, "" // the empty text ''
}

// accept takes the next token when it is this operator or keyword.
func (r *filterReader) accept(text string) bool {
	rest := r.tokens
	if group, got := r.next(); (group == 1 || group == 5) && strings.EqualFold(got, text) {
		return true
	}
	r.tokens = rest
	return false
}

// operand reads a constant or, with an empty value, a column.
func (r *filterReader) operand() (column string, value any, ok bool) {
	switch group, text := r.next(); group {
	case 2:
		return "", strings.ReplaceAll(text, "''", "'"), true
	case 3:
		n, err := strconv.ParseFloat(text, 64)
		return "", n, err == nil
	case 4:
		return text, nil, true
	case 5:
		return text, nil, !slices.Contains(filterWords, strings.ToUpper(text))
	}
	return "", nil, false
}

func (r *filterReader) constant() (any, bool) {
	column, value, ok := r.operand()
	return value, ok && column == ""
}

// all reads conditions that AND joins.
func (r *filterReader) all() (out []condition, ok bool) {
	for {
		var part []condition
		if r.accept("(") {
			if part, ok = r.all(); !ok || !r.accept(")") {
				return nil, false
			}
		} else if part, ok = r.one(); !ok {
			return nil, false
		}
		out = append(out, part...)
		if !r.accept("AND") {
			return out, true
		}
	}
}

func (r *filterReader) one() ([]condition, bool) {
	column, left, ok := r.operand()
	if !ok {
		return nil, false
	}
	switch {
	case column != "" && r.accept("IN"):
		c := condition{column: column, op: "="}
		if !r.accept("(") {
			return nil, false
		}
		for {
			value, ok := r.constant()
			if !ok {
				return nil, false
			}
			c.values = append(c.values, value)
			if !r.accept(",") {
				return []condition{c}, r.accept(")")
			}
		}
	case column != "" && r.accept("BETWEEN"):
		from, fromOK := r.constant()
		and := r.accept("AND")
		to, toOK := r.constant()
		return []condition{{column, ">=", []any{from}}, {column, "<=", []any{to}}}, fromOK && and && toOK
	}
	_, text := r.next()
	op := conditionOps[text]
	other, right, ok := r.operand()
	switch {
	case !ok || op == "":
	case column != "" && other == "":
		return []condition{{column, op, []any{right}}}, true
	case column == "" && other != "":
		return []condition{{other, flippedOp[op], []any{left}}}, true
	}
	return nil, false
}

// parseFilter reads a filter of conditions that AND joins. Any other filter is
// not ok: it takes the engine to know what it does. Neither is a filter with a
// parameter that has no value, which leaves "${NAME}" or an empty text.
func parseFilter(filter string) ([]condition, bool) {
	if strings.Contains(filter, "${") {
		return nil, false
	}
	r := &filterReader{}
	for filter = strings.TrimSpace(filter); filter != ""; filter = strings.TrimSpace(filter) {
		m := conditionToken.FindStringSubmatch(filter)
		if m == nil {
			return nil, false
		}
		r.tokens = append(r.tokens, m)
		filter = filter[len(m[0]):]
	}
	if len(r.tokens) == 0 {
		return nil, true
	}
	out, ok := r.all()
	noValue := slices.ContainsFunc(out, func(c condition) bool { return c.op != "=" && c.op != "<>" && c.values[0] == "" })
	return out, ok && !noValue && len(r.tokens) == 0
}

// keeps reports whether the row surely passes. A value of another type than the
// constant, or none, does not count.
func (c condition) keeps(row map[string]any) bool {
	return slices.ContainsFunc(c.values, func(want any) bool {
		var order int
		switch have := row[c.column].(type) {
		case string:
			text, ok := want.(string)
			if !ok {
				return false
			}
			order = strings.Compare(have, text)
		case float64:
			n, ok := want.(float64)
			if !ok {
				return false
			}
			switch {
			case have < n:
				order = -1
			case have > n:
				order = 1
			}
		default:
			return false
		}
		switch c.op {
		case "=":
			return order == 0
		case "<>":
			return order != 0
		case "<":
			return order < 0
		case "<=":
			return order <= 0
		case ">":
			return order > 0
		default:
			return order >= 0
		}
	})
}
