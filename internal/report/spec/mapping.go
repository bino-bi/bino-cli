package spec

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Mapping is the where and the mapping of a DataSet, with every value as the
// text that the author wrote. See MappingTexts.
type Mapping struct {
	// Where has the conditions of the whole DataSet. A row must match all.
	Where []Condition
	Slots []SlotMapping
	// Columns are the targets that are no slot.
	Columns []ColumnMapping
}

// SlotMapping is a scenario slot: the sum of a source column, or a count.
type SlotMapping struct {
	Name   string
	Column string // empty with Count
	Count  bool
	Where  []Condition
	// Negate turns the sign on every row, NegateWhere on the rows that match.
	Negate      bool
	NegateWhere []Condition
}

// ColumnMapping is a target that the rows are grouped by.
type ColumnMapping struct {
	Name   string
	Column string
	Value  string // the same on every row, when Column is empty
	Order  []string
	// Only for date. Year is a column or a fixed year.
	Format, Year, Grain string
}

// Condition is what the cell of a source column must be: one of Values, or
// empty with Null, or in the range. Not turns this around.
type Condition struct {
	Column   string
	Values   []string
	Null     bool
	From, To string // an empty side is open
	Not      bool
}

// MappingError is a fault in the mapping or the where of a DataSet that is known
// without data. Path is the field below the spec, for example mapping.ac1.where.
type MappingError struct {
	Path, Message string
	// Values are the values of the condition at Path that are wrong, when the
	// fault is only about them.
	Values []string
}

func (e MappingError) Error() string { return e.Message }

var (
	// MappingDimensions are the targets with an index that Bino writes.
	MappingDimensions = []string{"rowGroup", "category", "subCategory", "columnGroup", "columnSubGroup"}

	// mappingColumns are the targets that are no slot, without the _ columns.
	mappingColumns = func() (names []string) {
		for _, name := range append(slices.Clone(MappingDimensions), "setname") {
			names = append(names, name, name+"Index")
		}
		return append(names, "date", "operation")
	}()
)

// FoldColumn returns name in the form in which DuckDB compares the names of
// columns: a and A are the same, ä and Ä are not.
func FoldColumn(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		return r
	}, name)
}

// CheckMapping reads the mapping of ds and returns what is wrong with it. ds
// without mapping and where has no fault.
func CheckMapping(ds InlineDataSet) (Mapping, []MappingError) {
	m, faults := ParseMapping(ds.Mapping, ds.Where)
	fail := func(path, format string, args ...any) {
		faults = append(faults, MappingError{Path: path, Message: fmt.Sprintf(format, args...)})
	}
	if ds.Mapping == nil {
		if ds.Where != nil {
			fail("where", "where: works only next to mapping")
		}
		return m, faults
	}
	if ds.HasQuery() || ds.HasPrql() || !ds.HasSource() {
		fail("mapping", "mapping: needs source, and goes with no query and no prql")
	}

	slots, columns := map[string]bool{}, map[string]bool{}
	for _, slot := range m.Slots {
		slots[slot.Name] = true
		if _, ok := ds.Derive[slot.Name]; ok {
			fail("mapping."+slot.Name, "mapping: %s is in mapping and in derive, keep it in one of them", slot.Name)
		}
	}
	for _, column := range m.Columns {
		columns[column.Name] = true
	}
	for _, slot := range slices.Sorted(maps.Keys(ds.Derive)) {
		from := ds.Derive[slot].From
		if _, derived := ds.Derive[from]; !derived && !slots[from] {
			fail("derive."+slot+".from", "derive %s: %s is not in mapping", slot, from)
		}
	}
	for _, slot := range slices.Sorted(maps.Keys(ds.Assert)) {
		from := ds.Assert[slot].From
		_, derived := ds.Derive[from]
		switch {
		case !slots[slot]:
			fail("assert."+slot, "assert: %s is not in mapping, and assert checks a slot that the source has", slot)
		case !derived && !slots[from]:
			fail("assert."+slot+".from", "assert %s: %s is not in mapping", slot, from)
		}
	}
	if !columns["date"] {
		for _, user := range []struct {
			name string
			used bool
		}{{"derive", len(ds.Derive) > 0}, {"assert", len(ds.Assert) > 0}, {"period", ds.Period != nil}, {"periods", ds.Periods != nil}} {
			if user.used {
				fail("mapping", "mapping: %s needs the column date, for example date: Month", user.name)
				break
			}
		}
	}
	if ds.Periods != nil && columns["setname"] {
		fail("mapping.setname", "mapping: periods writes its names into setname, so setname cannot be in mapping")
	}
	for _, column := range m.Columns {
		if name, isIndex := strings.CutSuffix(column.Name, "Index"); isIndex && column.Name[0] != '_' && !columns[name] {
			fail("mapping."+column.Name, "mapping: %s needs %s in mapping", column.Name, name)
		}
	}
	return m, faults
}

// ParseMapping reads the mapping and the where of a DataSet.
func ParseMapping(mapping, where map[string]any) (Mapping, []MappingError) {
	p := &mappingParser{}
	m := Mapping{Where: p.conditions("where", "where", where)}
	rest := maps.Clone(mapping)
	for _, family := range []string{"ac", "pp", "fc", "pl"} {
		for n := range 4 {
			name := family + strconv.Itoa(n+1)
			if value, ok := rest[name]; ok {
				m.Slots = append(m.Slots, p.slot(name, value))
				delete(rest, name)
			}
		}
	}
	for _, name := range mappingColumns {
		if value, ok := rest[name]; ok {
			m.Columns = append(m.Columns, p.column(name, value))
			delete(rest, name)
		}
	}
	same := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(rest)) {
		if len(name) < 2 || name[0] != '_' {
			p.fail("mapping."+name, "mapping: %q is no column of Bino", name)
			continue
		}
		p.text("mapping."+name, "mapping: the name of a column", name)
		if other, ok := same[FoldColumn(name)]; ok {
			p.fail("mapping."+name, "mapping: %q and %q are the same column, upper and lower case do not count", name, other)
		}
		same[FoldColumn(name)] = name
		m.Columns = append(m.Columns, p.column(name, rest[name]))
	}
	return m, p.faults
}

// mappingParser collects the faults.
type mappingParser struct{ faults []MappingError }

func (p *mappingParser) fail(path, format string, args ...any) {
	p.faults = append(p.faults, MappingError{Path: path, Message: fmt.Sprintf(format, args...)})
}

// text returns the text of the scalar value, which must not be empty.
func (p *mappingParser) text(path, of string, value any) string {
	text, ok := mappingText(value)
	switch {
	case !ok:
		p.fail(path, "%s: must be one text", of)
	case text == "":
		p.fail(path, "%s: must not be empty", of)
		p.faults[len(p.faults)-1].Values = []string{text}
	case strings.Contains(text, "\x00"):
		p.fail(path, "%s: must not have a NUL character", of)
		p.faults[len(p.faults)-1].Values = []string{text}
	}
	return text
}

// entry returns the fields of a target. The name of a column alone is short for
// {column: name}. A field that is not in known is a fault.
func (p *mappingParser) entry(name string, value any, known ...string) map[string]any {
	fields, ok := value.(map[string]any)
	if !ok {
		fields = map[string]any{"column": value}
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if !slices.Contains(known, key) {
			p.fail("mapping."+name+"."+key, "mapping %s: has no field %q, only %s", name, key, strings.Join(known, ", "))
		}
	}
	_, hasColumn := fields["column"]
	if second := known[1:]; len(second) == 0 || second[0] == "format" {
		if !hasColumn {
			p.fail("mapping."+name, "mapping %s: needs column", name)
		}
	} else if _, has := fields[second[0]]; has == hasColumn {
		p.fail("mapping."+name, "mapping %s: needs column or %s, and not both", name, second[0])
	}
	return fields
}

func (p *mappingParser) slot(name string, value any) SlotMapping {
	path, of := "mapping."+name, "mapping "+name
	fields := p.entry(name, value, "column", "count", "where", "negate")
	s := SlotMapping{Name: name}
	if column, ok := fields["column"]; ok {
		s.Column = p.text(path+".column", of, column)
	}
	if count, ok := fields["count"]; ok {
		if s.Count, _ = count.(bool); !s.Count {
			p.fail(path+".count", "%s: count takes only true", of)
		}
	}
	s.Where = p.conditionsOf(path+".where", of+" where", fields, "where")
	if turns, isBool := fields["negate"].(bool); isBool {
		s.Negate = turns
	} else {
		s.NegateWhere = p.conditionsOf(path+".negate", of+" negate", fields, "negate")
	}
	return s
}

func (p *mappingParser) column(name string, value any) ColumnMapping {
	path, of := "mapping."+name, "mapping "+name
	known := []string{"column", "value"}
	switch {
	case name == "date":
		known = []string{"column", "format", "year", "grain"}
	case slices.Contains(MappingDimensions, name), name == "setname":
		known = append(known, "order")
	case name[0] != '_' && strings.HasSuffix(name, "Index"):
		known = known[:1]
	}
	fields := p.entry(name, value, known...)
	c := ColumnMapping{Name: name}
	for _, field := range []struct {
		name string
		to   *string
	}{{"column", &c.Column}, {"value", &c.Value}, {"format", &c.Format}, {"year", &c.Year}, {"grain", &c.Grain}} {
		if value, ok := fields[field.name]; ok && slices.Contains(known, field.name) {
			*field.to = p.text(path+"."+field.name, of, value)
		}
	}
	if c.Format != "" && c.Year != "" {
		p.fail(path+".format", "%s: format does not go with year", of)
	}
	if c.Grain != "" && !slices.Contains(deriveGrains, c.Grain) {
		p.fail(path+".grain", "%s: grain %q must be one of %s", of, c.Grain, strings.Join(deriveGrains, ", "))
	}
	if order, ok := fields["order"]; ok {
		list, _ := order.([]any)
		if len(list) == 0 {
			p.fail(path+".order", "%s: order must be a list of values", of)
		}
		for i, item := range list {
			text := p.text(fmt.Sprintf("%s.order.%d", path, i), of+" order", item)
			if slices.Contains(c.Order, text) {
				p.fail(path+".order", "%s: order has %q twice", of, text)
			}
			c.Order = append(c.Order, text)
		}
	}
	return c
}

func (p *mappingParser) conditionsOf(path, of string, fields map[string]any, key string) []Condition {
	value, ok := fields[key]
	if !ok {
		return nil
	}
	conditions, ok := value.(map[string]any)
	if !ok || len(conditions) == 0 {
		p.fail(path, "%s: must be a map of columns and values, for example { Version: Actual }", of)
	}
	return p.conditions(path, of, conditions)
}

// conditions reads a where: a column and its condition per entry.
func (p *mappingParser) conditions(path, of string, where map[string]any) []Condition {
	all := make([]Condition, 0, len(where))
	for _, column := range slices.Sorted(maps.Keys(where)) {
		p.text(path+"."+column, of, column)
		all = append(all, p.condition(path+"."+column, of+" "+column, column, where[column]))
	}
	return all
}

func (p *mappingParser) condition(path, of, column string, value any) Condition {
	c := Condition{Column: column}
	fields, isMap := value.(map[string]any)
	if !isMap {
		p.values(path, of, &c, value)
		return c
	}
	if not, ok := fields["not"]; ok && len(fields) == 1 {
		c.Not = true
		p.values(path+".not", of, &c, not)
		return c
	}
	sides := 0
	if bound, ok := fields["from"]; ok {
		c.From = p.text(path+".from", of+" from", bound)
		sides++
	}
	if bound, ok := fields["to"]; ok {
		c.To = p.text(path+".to", of+" to", bound)
		sides++
	}
	if sides == 0 || len(fields) > sides {
		p.fail(path, "%s: a condition is %s", of, conditionForms)
	}
	return c
}

const conditionForms = "a value, a list, null, { from: 1, to: 9 } or { not: ... }"

// values reads a value, null or a list of them into c.
func (p *mappingParser) values(path, of string, c *Condition, value any) {
	list, isList := value.([]any)
	if !isList {
		list = []any{value}
	}
	if len(list) == 0 {
		p.fail(path, "%s: the list is empty", of)
	}
	for _, item := range list {
		if item == nil {
			c.Null = true
			continue
		}
		text, ok := mappingText(item)
		switch {
		case !ok:
			p.fail(path, "%s: a condition is %s", of, conditionForms)
			return
		case strings.Contains(text, "\x00"):
			p.fail(path, "%s: must not have a NUL character", of)
			p.faults[len(p.faults)-1].Values = []string{text}
		}
		c.Values = append(c.Values, text)
	}
}

// mappingText returns value, a scalar of a document, as a text.
func mappingText(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case bool:
		return strconv.FormatBool(v), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case json.Number:
		return v.String(), true
	}
	return "", false
}

// mappingField matches the path of a field in the where or the mapping of a
// DataSet: target, field of it and the rest.
var mappingField = regexp.MustCompile(`(?:^|\.)(?:spec|dataset(?:\.\d+)?)\.(?:mapping(?:\.([^.]+)(?:\.([^.]+)(\..+)?)?)?|where(\..+)?)$`)

const whereHint = "Write a column and its value, for example { Version: Actual }"

// nearTarget returns the target that name is but for upper and lower case, _ and
// -, or "".
func nearTarget(name string) string {
	plain := func(s string) string {
		return strings.ToLower(strings.NewReplacer("_", "", "-", "", " ", "").Replace(s))
	}
	if slot := plain(name); scenarioSlotPattern.MatchString(slot) {
		return slot
	}
	for _, target := range mappingColumns {
		if plain(target) == plain(name) {
			return target
		}
	}
	return ""
}

// mappingHint returns the hint for a schema error in a field that mappingField
// matches.
func mappingHint(m []string, desc string) string {
	target, field, below, where := m[1], m[2], m[3], m[4]
	isSlot := scenarioSlotPattern.MatchString(target)
	isIndex := strings.HasSuffix(target, "Index") && target[0] != '_'
	switch {
	case where != "", (field == "where" || field == "negate") && below != "":
		if strings.HasSuffix(below+where, ".from") || strings.HasSuffix(below+where, ".to") {
			return "Write a number, a date or a text, or leave the side out"
		}
		return "A condition is " + conditionForms
	case target == "" && strings.HasSuffix(m[0], ".where"):
		return whereHint
	case target == "":
		return "Write one of Bino's columns and the source column per line, for example ac1: Sales"
	case target == "where":
		return "'where' goes next to 'mapping', or into the object of a slot, for example ac1: { column: Sales, where: { Version: Actual } }"
	case target == "order":
		return "'order' goes into the object of a column, for example category: { column: Region, order: [South, North] }"
	case slices.Contains([]string{"source", "derive", "assert", "period", "periods", "constants"}, target):
		return fmt.Sprintf("'%s' goes next to 'mapping', not into it", target)
	case strings.Contains(desc, "'not' failed"):
		if near := nearTarget(target); near != "" {
			return fmt.Sprintf("'%s' is no column of Bino, did you mean %s?", target, near)
		}
		return fmt.Sprintf("'%s' is no column of Bino. Use a slot (ac1 to ac4, pp1 to pp4, fc1 to fc4, pl1 to pl4), %s, or a name with a leading _",
			target, strings.Join(slices.DeleteFunc(slices.Clone(mappingColumns), func(name string) bool { return strings.HasSuffix(name, "Index") }), ", "))
	case field == "negate":
		return "Write 'true' to turn the sign on every row, or the rows, for example { Account: Revenue }"
	case field == "where":
		return whereHint
	case field == "order" && !strings.Contains(desc, "additional propert"):
		return "Write the values as a list, for example [South, North]"
	case field == "grain":
		return "Write day, week, month, quarter or year"
	case field == "format" && strings.Contains(desc, "false schema"):
		return "'format' does not go with 'year': with 'year' the column has only the month, as a number or a name"
	case field == "" && !strings.Contains(desc, "missing propert"):
		return "Write the name of one column of the source, or an object such as { column: Sales }"
	case field == "column" && !strings.Contains(desc, "false schema"):
		return "Write the name of one column of the source"
	case field == "value" && !strings.Contains(desc, "additional propert"):
		return "Write one text"
	case isSlot && strings.Contains(desc, "additional propert"):
		return "A slot has 'column', 'count', 'where' and 'negate'"
	case isSlot:
		return "Write 'column' or 'count: true', and not both"
	case target == "date" && field == "":
		return "'column' is the column with the date, or with the month next to 'year'"
	case target == "date":
		return "date has 'column', 'format', 'year' and 'grain'"
	case isIndex:
		return target + " has only 'column'. Without it, Bino writes the number itself"
	case strings.Contains(desc, "additional propert"):
		return target + " has 'column' and 'value'"
	}
	return "Write 'column' or 'value', and not both"
}
