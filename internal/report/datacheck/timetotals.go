package datacheck

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/graph"
	"bino.bi/bino/internal/report/spec"
)

// totalsSpec is the field totals of a ChartTime.
type totalsSpec struct {
	By          string             `json:"by"`
	Aggregation string             `json:"aggregation"`
	Dataset     string             `json:"dataset"`
	Scenarios   spec.StringOrSlice `json:"scenarios"`
}

// slotGroup is a slot in one total column.
type slotGroup struct{ slot, group string }

// timeTotals returns what the total columns of a ChartTime add up, as the
// engine makes them. A column has the series, which is the first scenario in
// the order of the engine and those that follow it with scenarioSwitch, the
// next scenario with values as the reference, the slots of totals.scenarios,
// and the variances of the series. All but the series need a value in each
// period of the column that the series has one in. main is the chart without
// its totals.
func (c *checker) timeTotals(s drawnSpec, main added) []added {
	t, fromDataset := s.Totals, s.Totals.Dataset != ""
	if t.Aggregation != "" && t.Aggregation != "sum" && !fromDataset || s.Stack != nil || s.ChartMode == "line" || !fixedScale(s.UnitScaling) || c.sortsScenarios() {
		return nil
	}
	var scenarios []string
	for _, r := range main.reads {
		if r.field == "scenarios" {
			scenarios = append(scenarios, r.column)
		}
	}
	rows, ok := c.drawnRows(main)
	if !ok || len(rows) == 0 || len(scenarios) == 0 {
		return nil
	}
	slices.SortFunc(scenarios, engineOrder)
	interval := main.interval
	if interval == "auto" {
		interval = autoInterval(rows, main.limit)
	}
	if s.ChartMode == "auto" && !surelyWithin(rows, interval, s.MaxBars) {
		return nil
	}

	p := newTotalPeriods(rows, interval, t.By)
	columns := slices.Compact(slices.Sorted(maps.Values(p.groups)))
	if len(columns) > 1 && len(columns) == len(p.groups) {
		return nil // a total for each period is not drawn
	}

	series, reference := p.series(scenarios, s.ScenarioSwitch)
	seen := p.seen(series)
	if len(seen) == 0 {
		return nil
	}

	total := added{dataset: main.dataset, filter: main.filter, by: main.by, fix: "set 'aggregation: last' in 'totals'"}
	if fromDataset {
		total = added{dataset: t.Dataset}
		rows, seen = c.rows(t.Dataset), nil // all of them count
	}
	if t.By != "all" {
		total.interval = t.By
	}
	sums := p.sums(rows, seen)
	for _, group := range columns {
		for _, slot := range series {
			if sum, ok := sums[slotGroup{slot, group}]; ok && (sum < 0 || sum == 0 && !fromDataset) {
				return nil // a column cannot show it, so no total is drawn
			}
		}
	}

	extras := t.extras(sums, scenarios)
	reads := append(slices.Clone(series), extras...)
	if reference != "" {
		reads = append(reads, reference)
	}
	reads = append(reads, compared(s.Variances, series, scenarios)...)
	for _, slot := range slices.Compact(slices.Sorted(slices.Values(reads))) {
		total.reads = append(total.reads, read{column: slot, field: "totals"})
	}
	total.uses = func(row map[string]any, slot string) bool {
		period, group := p.at(row)
		key := slotGroup{slot, group}
		switch {
		case !slices.Contains(columns, group):
			return false
		case slices.Contains(extras, slot) && sums[key] <= 0:
			return false
		case fromDataset:
			return true
		case slices.Contains(series, slot):
			return seen[period] == slot
		}
		return seen[period] != "" && !p.gap(seen, key)
	}
	return []added{total}
}

// totalPeriods has the periods of a ChartTime with totals.
type totalPeriods struct {
	interval, by string
	groups       map[string]string          // the total column of each period
	has          map[string]map[string]bool // the slots with a value in each period
}

func newTotalPeriods(rows []map[string]any, interval, by string) totalPeriods {
	p := totalPeriods{interval: interval, by: by, groups: map[string]string{}, has: map[string]map[string]bool{}}
	for _, row := range rows {
		period, group := p.at(row)
		if period == "" {
			continue
		}
		if p.groups[period] = group; p.has[period] == nil {
			p.has[period] = map[string]bool{}
		}
		for slot, v := range row {
			if _, ok := v.(float64); ok && graph.IsScenarioSlot(slot) {
				p.has[period][slot] = true
			}
		}
	}
	return p
}

// at returns the period and the total column of a row.
func (p totalPeriods) at(row map[string]any) (period, group string) {
	date, ok := rowDate(row)
	if !ok {
		return "", ""
	}
	if p.by != "" && p.by != "all" {
		group = periodStart(date, p.by)
	}
	return periodStart(date, p.interval), group
}

// series returns the scenarios that one total column joins and the one it is
// compared with.
func (p totalPeriods) series(scenarios []string, scenarioSwitch bool) (series []string, reference string) {
	series = scenarios[:1:1]
	for _, slot := range scenarios[1:] {
		values, both := false, false
		for _, slots := range p.has {
			values = values || slots[slot]
			both = both || slots[slot] && slots[scenarios[0]]
		}
		switch {
		case values && !both && scenarioSwitch:
			series = append(series, slot)
		case values && reference == "":
			reference = slot
		}
	}
	return series, reference
}

// seen returns the slot of the series in each period that has one.
func (p totalPeriods) seen(series []string) map[string]string {
	seen := map[string]string{}
	for period, slots := range p.has {
		if i := slices.IndexFunc(series, func(slot string) bool { return slots[slot] }); i >= 0 {
			seen[period] = series[i]
		}
	}
	return seen
}

// sums adds up the slots in the periods of seen, or in all when it is nil.
func (p totalPeriods) sums(rows []map[string]any, seen map[string]string) map[slotGroup]float64 {
	sums := map[slotGroup]float64{}
	for _, row := range rows {
		period, group := p.at(row)
		if seen != nil && seen[period] == "" {
			continue
		}
		for slot, v := range row {
			if value, ok := v.(float64); ok && graph.IsScenarioSlot(slot) {
				sums[slotGroup{slot, group}] += value
			}
		}
	}
	return sums
}

// gap reports whether the slot has no value in a period of the total column
// that the series has one in.
func (p totalPeriods) gap(seen map[string]string, key slotGroup) bool {
	for period := range seen {
		if p.groups[period] == key.group && !p.has[period][key.slot] {
			return true
		}
	}
	return false
}

// extras returns the slots that the total columns have beside the scenarios.
func (t totalsSpec) extras(sums map[slotGroup]float64, scenarios []string) []string {
	slots := map[string]bool{}
	for key := range sums {
		slots[key.slot] = true
	}
	var extras []string
	for _, slot := range slices.Sorted(maps.Keys(slots)) {
		listed := slices.Contains(t.Scenarios, slot) || t.Dataset != "" && len(t.Scenarios) == 0
		if listed && !slices.Contains(scenarios, slot) && len(extras) < 4 {
			extras = append(extras, slot)
		}
	}
	return extras
}

// compared returns the scenarios that a variance compares with the series.
func compared(variances spec.StringOrSlice, series, scenarios []string) []string {
	var out []string
	for _, tok := range splitTokens(variances) {
		base, other, _ := graph.VarianceSlots(tok)
		if slices.Contains(series, other) {
			base, other = other, base
		}
		if slices.Contains(series, base) && slices.Contains(scenarios, other) {
			out = append(out, other)
		}
	}
	return out
}

// sortsScenarios reports whether a RuleSet changes the order that engineOrder
// has.
func (c *checker) sortsScenarios() bool {
	return slices.ContainsFunc(c.docs, func(d config.Document) bool {
		return d.Kind == "RuleSet" && bytes.Contains(d.Raw, []byte("sortIndex"))
	})
}

// engineOrder sorts scenarios as a chart does: actuals, forecast, plan and
// previous periods, and the highest number first.
func engineOrder(a, b string) int {
	rank := func(slot string) string {
		family := strings.TrimRight(slot, "1234")
		return fmt.Sprint(strings.Index("pp pl fc ac", family)) + slot[len(family):]
	}
	return strings.Compare(rank(b), rank(a))
}

// surelyWithin reports whether the rows have at most limit periods from the
// first to the last one, with the empty ones between them. Near the limit it
// says no, because it counts 30 days for a month.
func surelyWithin(rows []map[string]any, interval string, limit float64) bool {
	if limit == 0 {
		limit = 28
	}
	first, last := dateRange(rows)
	days := map[string]float64{"day": 1, "week": 7, "month": 30, "quarter": 90, "year": 365}[interval]
	return days > 0 && last.Sub(first).Hours()/24/days+2 <= limit
}

// scalePattern is a number as the engine reads it in unitScaling.
var scalePattern = regexp.MustCompile(`^(\d+(\.\d+)?|\.\d+)\s*[kKMGT]?$`)

// fixedScale reports whether a unitScaling is a number. What the name of a
// ScalingGroup stands for is not known here.
func fixedScale(v any) bool {
	switch scale := v.(type) {
	case float64:
		return scale > 0
	case string:
		scale = strings.TrimSpace(scale)
		return scalePattern.MatchString(scale) && strings.ContainsAny(scale, "123456789")
	}
	return false
}
