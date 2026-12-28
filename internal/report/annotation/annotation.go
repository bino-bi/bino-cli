// Package annotation holds what the renderer and the linter share about
// Annotation documents: parsing, and whether a point can exist in the data.
package annotation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

// Parse reads the spec of an Annotation document.
func Parse(raw json.RawMessage) (schema.AnnotationSpec, error) {
	var payload struct {
		Spec schema.AnnotationSpec `json:"spec"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return schema.AnnotationSpec{}, err
	}
	return payload.Spec, nil
}

// HasContent reports whether an annotation has something to list. Only those
// get a number.
func HasContent(s schema.AnnotationSpec) bool {
	return strings.TrimSpace(s.Title) != "" || strings.TrimSpace(s.Text) != ""
}

// Key identifies a component on a page.
func Key(kind, name string) string { return kind + ":" + name }

// TargetKey identifies what an end of an annotation points at: a component, or
// one panel of a SmallMultiple.
func TargetKey(t schema.AnnotationTarget) string {
	if t.Panel == "" {
		return Key(t.Kind, t.Name)
	}
	return Key(t.Kind, t.Name) + "\x00" + t.Panel
}

// PanelRows are the rows of one panel of a SmallMultiple with panels.by: those
// whose by column has the label of the panel.
func PanelRows(rows Rows, by, label string) Rows {
	if rows == nil {
		return nil
	}
	out := Rows{}
	for _, row := range rows {
		if value, ok := row[by]; ok && value != nil && text(value) == label {
			out = append(out, row)
		}
	}
	return out
}

// PanelLabels are the values of the panel column, each once, in the order of the rows.
func PanelLabels(rows Rows, by string) []string {
	var out []string
	for _, row := range rows {
		if row[by] == nil {
			continue
		}
		if label := text(row[by]); !contains(out, label) {
			out = append(out, label)
		}
	}
	return out
}

// Rows are the rows of one dataset.
type Rows []map[string]any

// DecodeRows reads a JSON array of rows. Numbers stay as written, so a category
// of 2024 compares equal to the point value "2024".
func DecodeRows(raw json.RawMessage) (Rows, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	rows := Rows{}
	if err := dec.Decode(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

// Binding returns the one dataset a component spec binds, "$name" for a
// DataSource. It is "" when the spec binds none or several: which of several a
// component draws is up to the order of delivery, so its rows prove nothing.
func Binding(componentSpec json.RawMessage) string {
	if names := Bindings(componentSpec); len(names) == 1 {
		return names[0]
	}
	return ""
}

// Bindings returns every dataset a component spec binds.
func Bindings(componentSpec json.RawMessage) []string {
	var p struct {
		Dataset spec.DatasetList `json:"dataset"`
	}
	if json.Unmarshal(componentSpec, &p) != nil {
		return nil
	}
	return p.Dataset.Strings()
}

// Sums are the sum rows a ChartStructure draws below its data rows. A sum row
// can be a point: the name of the rowGroup, or the sum title, is its value of
// the level column of the chart.
type Sums struct {
	Groups bool
	Total  string
	// Level is the point field of the level: rowGroup, category or subCategory.
	// Empty means the chart detects it from the data.
	Level string
}

// SumsOf reads the sum rows of a component spec. Only a ChartStructure has
// them. defaults are the fields that the primary dataset of the chart sets for
// what the spec leaves out: the renderer merges them before it draws.
func SumsOf(componentSpec json.RawMessage, defaults ...map[string]json.RawMessage) Sums {
	var p struct {
		Sums     *string `json:"sums"`
		SumTitle *string `json:"sumTitle"`
		Level    *string `json:"level"`
	}
	// a component without a spec of its own still gets the defaults
	if len(componentSpec) > 0 && json.Unmarshal(componentSpec, &p) != nil {
		return Sums{}
	}
	fields := map[string]**string{"sums": &p.Sums, "sumTitle": &p.SumTitle, "level": &p.Level}
	for _, set := range defaults {
		for name, field := range fields {
			var value string
			if *field == nil && json.Unmarshal(set[name], &value) == nil && len(set[name]) > 0 {
				*field = &value
			}
		}
	}
	return sumsOf(deref(p.Sums), deref(p.SumTitle), deref(p.Level))
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func sumsOf(sums, sumTitle, chartLevel string) Sums {
	p := struct{ Sums, SumTitle, Level string }{sums, sumTitle, chartLevel}
	s := Sums{Groups: p.Sums == "groups" || p.Sums == "all"}
	if p.Sums == "total" || p.Sums == "all" {
		s.Total = p.SumTitle
		if s.Total == "" {
			s.Total = "SUM_TOTAL"
		}
	}
	if !s.Groups && s.Total == "" {
		return Sums{}
	}
	switch level := strings.ToLower(p.Level); {
	case strings.HasPrefix(level, "rowgroup"):
		s.Level = "rowGroup"
	case strings.HasPrefix(level, "subcategory"):
		s.Level = "subCategory"
	case strings.HasPrefix(level, "category"):
		s.Level = "category"
	}
	return s
}

// levelOf is the level column of the chart: the one of the spec, or like the
// engine detects it: the lowest dimension that the rows fill, and category
// when they fill none.
func (s Sums) levelOf(rows Rows) string {
	if s.Level != "" {
		return s.Level
	}
	for _, column := range []string{"subCategory", "category", "rowGroup"} {
		for _, row := range rows {
			if row[column] != nil && text(row[column]) != "" {
				return column
			}
		}
	}
	return "category"
}

// WithLevelOf fixes the level of a chart without one from the rows of its
// dataset. The engine detects the level on the whole dataset, also for a panel
// that shows a part of it: call this before the rows are cut down to the panel.
// Rows that are not known leave the level open.
func (s Sums) WithLevelOf(rows Rows) Sums {
	if s.Level == "" && len(rows) > 0 {
		s.Level = s.levelOf(rows)
	}
	return s
}

// Rows adds one row per sum row to the rows of the dataset. A sum row has the
// columns that any of its rows fills. Rows that are not known or empty stay as
// they are: a chart without rows draws no sum row. Group sums exist at level
// category only, as in the engine.
func (s Sums) Rows(rows Rows) Rows {
	if len(rows) == 0 || (!s.Groups && s.Total == "") {
		return rows
	}
	level := s.levelOf(rows)
	sum := func(name string, members Rows) map[string]any {
		row := map[string]any{}
		for _, member := range members {
			for column, value := range member {
				if value != nil {
					row[column] = value
				}
			}
		}
		for _, dimension := range []string{"rowGroup", "category", "subCategory"} {
			delete(row, dimension)
		}
		row[level] = name
		return row
	}
	out := append(Rows{}, rows...)
	if s.Groups && level == "category" {
		groups := map[string]Rows{}
		var order []string
		for _, row := range rows {
			if row["rowGroup"] == nil || text(row["rowGroup"]) == "" {
				continue
			}
			name := text(row["rowGroup"])
			if _, known := groups[name]; !known {
				order = append(order, name)
			}
			groups[name] = append(groups[name], row)
		}
		for _, name := range order {
			out = append(out, sum(name, groups[name]))
		}
	}
	if s.Total != "" {
		out = append(out, sum(s.Total, rows))
	}
	return out
}

// pointFields are the point fields the engine reports per kind. A kind that is
// missing here has no data points at all.
var pointFields = map[string][]string{
	schema.KindChartTime:      {"date", "scenario", "category", "row"},
	schema.KindChartStructure: {"rowGroup", "category", "subCategory", "scenario", "row"},
	schema.KindChartScatter:   {"rowGroup", "category", "subCategory"},
	schema.KindChartBubble:    {"rowGroup", "category", "subCategory"},
	schema.KindChartBullet:    {"rowGroup", "category", "subCategory", "scenario"},
	schema.KindTable:          {"rowGroup", "category", "subCategory", "date", "scenario", "row"},
}

// CheckPoint returns why a point cannot exist in a component, or "" when it can.
// Nil rows mean the data is not known, so only the fields of the point are
// judged. A row with the values is no proof of a single rendered element: the
// engine has the last word, and a component's filter is not looked at.
func CheckPoint(kind string, p *schema.AnnotationPoint, rows Rows) string {
	if p == nil || *p == (schema.AnnotationPoint{}) {
		return ""
	}
	if reason := checkFields(kind, p); reason != "" {
		return reason
	}
	if rows == nil || p.Row == "total" {
		return ""
	}
	// The engine adds up the rows of a data point first, so a column counts when
	// any of them fills it: a variance can have its two slots on different rows.
	matched := false
	filled := map[string]bool{}
	for _, row := range rows {
		if !matchesDimensions(row, p) {
			continue
		}
		matched = true
		for column, value := range row {
			if value != nil {
				filled[column] = true
			}
		}
	}
	if !matched {
		return fmt.Sprintf("no row of the dataset has %s", Describe(p))
	}
	if scenarioHasValue(kind, filled, p) {
		return ""
	}
	return fmt.Sprintf("scenario %q has no value on the rows with %s", p.Scenario, Describe(p))
}

func checkFields(kind string, p *schema.AnnotationPoint) string {
	allowed, ok := pointFields[kind]
	if !ok && kind == schema.KindSmallMultiple {
		return "a data point of a SmallMultiple sits in one panel, set panel"
	}
	if !ok {
		return kind + " has no data points, use a target without point"
	}
	for _, f := range setFields(p) {
		if !contains(allowed, f) {
			return fmt.Sprintf("a data point of %s has no %s, only %s", kind, f, strings.Join(allowed, ", "))
		}
	}
	if kind == schema.KindTable && p.Part != "" && p.Part != "element" {
		return fmt.Sprintf("a data point of Table has no part %q, only element", p.Part)
	}
	return ""
}

// Describe renders the set fields of a point for a message.
func Describe(p *schema.AnnotationPoint) string {
	fields := setFields(p)
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		parts = append(parts, f+"="+fieldValue(p, f))
	}
	return strings.Join(parts, ", ")
}

func setFields(p *schema.AnnotationPoint) []string {
	var fields []string
	for _, f := range []string{"rowGroup", "category", "subCategory", "date", "scenario", "row"} {
		if fieldValue(p, f) != "" {
			fields = append(fields, f)
		}
	}
	return fields
}

func fieldValue(p *schema.AnnotationPoint, field string) string {
	switch field {
	case "rowGroup":
		return p.RowGroup
	case "category":
		return p.Category
	case "subCategory":
		return p.SubCategory
	case "date":
		return p.Date
	case "scenario":
		return p.Scenario
	case "row":
		return p.Row
	}
	return ""
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func matchesDimensions(row map[string]any, p *schema.AnnotationPoint) bool {
	for _, f := range []string{"rowGroup", "category", "subCategory"} {
		if want := fieldValue(p, f); want != "" && text(row[f]) != want {
			return false
		}
	}
	return p.Date == "" || dateInPeriod(text(row["date"]), p.Date)
}

// dateInPeriod reports whether want can be the first day of a period around the
// row's date. The interval of a chart can be left to the engine, so every
// period counts. A row date in another form (2024-01, epoch milliseconds) is
// for the engine to read. Too generous at worst, and then the engine draws nothing.
func dateInPeriod(rowDate, want string) bool {
	if rowDate == "" || len(want) < 10 {
		return false
	}
	if len(rowDate) < 10 {
		return true
	}
	day, err := time.Parse(time.DateOnly, rowDate[:10])
	if err != nil {
		return true
	}
	start, err := time.Parse(time.DateOnly, want[:10])
	if err != nil {
		return false
	}
	// a week starts on a day that depends on the locale
	if age := day.Sub(start); age >= 0 && age < 7*24*time.Hour {
		return true
	}
	if start.Year() != day.Year() || start.Day() != 1 {
		return false
	}
	return start.Month() == day.Month() || start.Month() == time.January ||
		start.Month() == time.Month((int(day.Month())-1)/3*3+1)
}

var (
	slotToken     = regexp.MustCompile(`^(?:ac|pp|fc|pl)[1-4]$`)
	familyToken   = regexp.MustCompile(`^(?:ac|pp|fc|pl)$`)
	varianceToken = regexp.MustCompile(`^(?:dr|d)((?:ac|pp|fc|pl)[1-4])_((?:ac|pp|fc|pl)[1-4])(?:_(?:pos|neg|neu|opinv|op))?$`)
)

func scenarioHasValue(kind string, filled map[string]bool, p *schema.AnnotationPoint) bool {
	scenario := p.Scenario
	switch {
	case scenario == "":
		return true
	case slotToken.MatchString(scenario):
		return filled[scenario]
	case familyToken.MatchString(scenario) && p.Part == "total":
		// A stack that overlays families (ac and pl) has one total per family.
		return filled[scenario+"1"] || filled[scenario+"2"] || filled[scenario+"3"] || filled[scenario+"4"]
	}
	if m := varianceToken.FindStringSubmatch(scenario); m != nil {
		return filled[m[1]] && filled[m[2]]
	}
	// A table column can be an attribute, which is computed and not in the rows.
	return kind == schema.KindTable || filled[scenario]
}

func text(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}
