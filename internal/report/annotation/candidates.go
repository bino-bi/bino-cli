package annotation

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"bino.bi/bino/internal/schema"
)

var scenarioColumn = regexp.MustCompile(`^(ac|pp|fc|pl|bu|py)[1-4]$`)

// Candidates lists points that exist in the rows of a component, those that
// share the most values with want first. scenarios are the ones the component
// lists; empty means every scenario column of the data.
func Candidates(kind string, scenarios []string, rows Rows, want *schema.AnnotationPoint, limit int) []schema.AnnotationPoint {
	fields := pointFields[kind]
	if len(fields) == 0 {
		return nil
	}
	if want == nil {
		want = &schema.AnnotationPoint{}
	}
	seen := map[schema.AnnotationPoint]bool{}
	var out []schema.AnnotationPoint
	add := func(p schema.AnnotationPoint) {
		if !seen[p] && p != (schema.AnnotationPoint{}) && CheckPoint(kind, &p, rows) == "" {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, row := range rows {
		var p schema.AnnotationPoint
		if kind == schema.KindChartTime {
			p.Date = dayOf(row["date"])
		} else {
			p.RowGroup, p.Category, p.SubCategory = cell(row, "rowGroup"), cell(row, "category"), cell(row, "subCategory")
		}
		if !contains(fields, "scenario") {
			add(p)
			continue
		}
		for _, s := range scenariosOf(row, scenarios) {
			q := p
			q.Scenario = s
			add(q)
		}
	}
	slices.SortStableFunc(out, func(a, b schema.AnnotationPoint) int { return cmp.Compare(shared(&b, want), shared(&a, want)) })
	return out[:min(limit, len(out))]
}

func scenariosOf(row map[string]any, listed []string) []string {
	names := slices.Clone(listed)
	if len(names) == 0 {
		for column := range row {
			if scenarioColumn.MatchString(column) {
				names = append(names, column)
			}
		}
		slices.Sort(names)
	}
	return slices.DeleteFunc(names, func(s string) bool { return row[s] == nil })
}

func shared(a, b *schema.AnnotationPoint) int {
	n := 0
	for _, f := range setFields(a) {
		if fieldValue(a, f) == fieldValue(b, f) {
			n++
		}
	}
	return n
}

func cell(row map[string]any, column string) string {
	if row[column] == nil {
		return ""
	}
	return text(row[column])
}

func dayOf(v any) string {
	if v == nil {
		return ""
	}
	day, _, _ := strings.Cut(text(v), "T00:00:00")
	return day
}
