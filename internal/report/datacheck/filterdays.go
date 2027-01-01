package datacheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/graph"
	"bino.bi/bino/internal/report/lint"
)

var (
	dayText     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	dayTimeText = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(Z|:\d{2}(\.\d+)?(Z|[+-]\d{2}(:?\d{2})?)?)?$`)
	midnight    = regexp.MustCompile(`^.{11}00:00(:00(\.0+)?)?(Z|[+-]\d{2}(:?\d{2})?)?$`)
)

// dateForm is how the rows write the dates of a column.
type dateForm int

const (
	noDates dateForm = iota // other values too, or none at all
	plainDays
	daysWithTime
)

// dateFormOf reads the rows, a JSON array, until the form of the column is known.
func dateFormOf(rows []byte, column string) dateForm {
	dec := json.NewDecoder(bytes.NewReader(rows))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return noDates
	}
	form := noDates
	for dec.More() {
		var row map[string]json.RawMessage
		if dec.Decode(&row) != nil {
			return noDates
		}
		var value any
		if raw, ok := row[column]; !ok || json.Unmarshal(raw, &value) != nil || value == nil {
			continue
		}
		text, _ := value.(string)
		this := noDates
		switch {
		case text == "infinity" || text == "-infinity": // of a DATE or a TIMESTAMP
			continue
		case dayText.MatchString(text):
			this = plainDays
		case dayTimeText.MatchString(text):
			this = daysWithTime
		}
		if this == noDates || form != noDates && form != this {
			return noDates
		}
		form = this
	}
	return form
}

// comparedForm returns the form of the dates in a column that make cmp give
// wrong rows, because a filter compares texts. It is noDates when there is none.
// 2026-01-31T00:00:00Z is greater than 2026-01-31 and not equal to it, so some
// comparisons are right for both forms.
func comparedForm(cmp graph.Comparison) dateForm {
	switch {
	case cmp.Op == "LIKE":
	case dayText.MatchString(cmp.Value) && cmp.Op != ">=" && cmp.Op != "<":
		return daysWithTime
	case dayTimeText.MatchString(cmp.Value) && (cmp.Op == "=" || midnight.MatchString(cmp.Value) && cmp.Op != "<=" && cmp.Op != ">"):
		return plainDays
	}
	return noDates
}

// namesBothForms reports whether the filter has the day of cmp in the other form
// too, as in "d = '2026-01-31' OR d = '2026-01-31T00:00:00Z'". Then it is written
// for both.
func namesBothForms(all []graph.Comparison, cmp graph.Comparison) bool {
	day := cmp.Value[:len("2026-01-31")]
	return slices.ContainsFunc(all, func(o graph.Comparison) bool {
		if o.Column != cmp.Column || !strings.HasPrefix(o.Value, day) {
			return false
		}
		switch o.Op {
		case "LIKE":
			return true
		case "=", "<>":
			if cmp.Value == day {
				return midnight.MatchString(o.Value)
			}
			return o.Value == day
		}
		return false
	})
}

// checkFilter reports the columns that f compares with a day although the rows
// have a time, or the other way round. The message leaves the value out: it can
// come from a param, and then each page would have a warning of its own.
func (c *checker) checkFilter(f graph.Filter, locate func(r read) (doc *config.Document, path, token string)) {
	if c.data == nil || c.data.Rows == nil {
		return
	}
	reported := map[string]bool{}
	all := graph.Comparisons(f.Text)
	for _, cmp := range all {
		wrong := comparedForm(cmp)
		if wrong == noDates || reported[cmp.Column] || namesBothForms(all, cmp) || c.dateForm(f.Dataset, cmp.Column) != wrong {
			continue
		}
		reported[cmp.Column] = true
		doc, path, _ := locate(read{column: cmp.Column, role: graph.RoleFilter, field: f.Path, text: f.Text})
		if doc == nil {
			continue
		}
		with, have, effect, fix := "a plain day", "days with a time, like 2026-01-31T00:00:00Z", "the rows of that day count as later", "cast the column with ::DATE in the SQL"
		if wrong == plainDays {
			with, have, effect, fix = "a day and a time", "plain days, like 2026-01-31", "the rows of that day count as earlier", "write the plain day in the filter"
		}
		if cmp.Op == "=" || cmp.Op == "<>" {
			effect = "no row is equal"
		}
		c.findings = append(c.findings, c.src.finding(doc, lint.RuleFilterDayTime, "warning", path,
			fmt.Sprintf("filter compares column %q as text with %s, but %s has %s: %s; %s", cmp.Column, with, c.bindingNames([]string{f.Dataset}), have, effect, fix)))
	}
}

// dateForm is dateFormOf for a column of the rows of a binding.
func (c *checker) dateForm(binding, column string) dateForm {
	key := [2]string{c.canonical(binding), column}
	form, ok := c.data.forms[key]
	if !ok {
		form = dateFormOf(c.data.Rows(key[0]), column)
		if c.data.forms == nil {
			c.data.forms = map[[2]string]dateForm{}
		}
		c.data.forms[key] = form
	}
	return form
}

// fieldValue returns the value at a dotted path of a spec.
func fieldValue(sp map[string]any, path string) (v any, ok bool) {
	v = sp
	for _, key := range strings.Split(path, ".") {
		switch at := v.(type) {
		case map[string]any:
			if v, ok = at[key]; !ok {
				return nil, false
			}
		case []any:
			i, err := strconv.Atoi(key)
			if err != nil || i < 0 || i >= len(at) {
				return nil, false
			}
			v = at[i]
		default:
			return nil, false
		}
	}
	return v, true
}
