package datacheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/graph"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/spec"
)

// sumSlot is a derived slot whose values are sums over several periods, so that
// the values of two periods must not be added.
type sumSlot struct{ grain, what string }

var (
	// periodUnits are sorted by length.
	periodUnits = []string{"day", "week", "month", "quarter", "year"}
	unitDays    = map[string]int{"day": 1, "week": 7}
	unitMonths  = map[string]int{"month": 1, "quarter": 3, "year": 12}
)

// sumSlots returns the slots of derive that are running totals or rolling sums,
// and those that are shifted ones. A sum over no more than one period of the
// grain is none of them.
func sumSlots(derive map[string]spec.DeriveDeclaration) map[string]sumSlot {
	out := map[string]sumSlot{}
	order, circle := spec.DeriveOrder(derive)
	if len(circle) > 0 {
		return nil
	}
	for _, slot := range order {
		d := derive[slot]
		what := out[d.From].what
		var n int
		var unit string
		switch {
		case d.Cumulate != "" && (d.Cumulate == "none" || slices.Index(periodUnits, d.Cumulate) > slices.Index(periodUnits, d.Grain)):
			what = "running totals"
		case d.Rolling != "":
			if _, err := fmt.Sscanf(d.Rolling, "%d %s", &n, &unit); err != nil {
				continue
			}
			unit = strings.TrimSuffix(unit, "s")
			if n*unitDays[unit] != unitDays[d.Grain] || n*unitMonths[unit] != unitMonths[d.Grain] {
				what = "rolling sums"
			}
		}
		if what != "" {
			out[slot] = sumSlot{d.Grain, what}
		}
	}
	return out
}

// derived is what the check knows about a DataSet with a sumSlot.
type derived struct {
	slots map[string]sumSlot
	// periods is set when the field periods puts each row in a named copy.
	periods bool
	rows    []map[string]any
}

// derivedSet returns nil for a binding without a sumSlot, and when its rows are
// not known.
func (c *checker) derivedSet(binding string) *derived {
	name := c.canonical(strings.TrimSpace(binding))
	if d, ok := c.data.derived[name]; ok {
		return d
	}
	var d *derived
	if doc := c.src.doc("DataSet", name); doc != nil {
		var payload struct {
			Spec struct {
				Derive  map[string]spec.DeriveDeclaration `json:"derive"`
				Periods json.RawMessage                   `json:"periods"`
			} `json:"spec"`
		}
		if json.Unmarshal(doc.Raw, &payload) == nil {
			if slots := sumSlots(payload.Spec.Derive); len(slots) > 0 {
				d = &derived{slots: slots, periods: len(payload.Spec.Periods) > 0}
				if json.Unmarshal(c.data.Rows(name), &d.rows) != nil {
					d = nil
				}
			}
		}
	}
	if c.data.derived == nil {
		c.data.derived = map[string]*derived{}
	}
	c.data.derived[name] = d
	return d
}

// hasSumSlots reports whether a DataSet has a sumSlot.
func (c *checker) hasSumSlots() bool {
	return c.data.Rows != nil && slices.ContainsFunc(c.docs, func(d config.Document) bool {
		return d.Kind == "DataSet" && (bytes.Contains(d.Raw, []byte(`"cumulate"`)) || bytes.Contains(d.Raw, []byte(`"rolling"`))) && c.derivedSet(d.Name) != nil
	})
}

// drawnSpec has the fields that decide what a component adds up.
type drawnSpec struct {
	Dataset           spec.DatasetList       `json:"dataset"`
	Scenarios         *spec.StringOrSlice    `json:"scenarios"`
	Variances         spec.StringOrSlice     `json:"variances"`
	Filter            string                 `json:"filter"`
	Interval          string                 `json:"interval"`
	Columnthereof     spec.ColumnthereofList `json:"columnthereof"`
	Stack             any                    `json:"stack"`
	Sums              string                 `json:"sums"`
	SumScenarios      spec.StringOrSlice     `json:"sumScenarios"`
	SumDataset        string                 `json:"sumDataset"`
	Actual            any                    `json:"actual"`
	Target            any                    `json:"target"`
	DateInterval      string                 `json:"dateInterval"`
	IntervalSpanLimit float64                `json:"intervalSpanLimit"`
	ChartMode         string                 `json:"chartMode"`
	MaxBars           float64                `json:"maxBars"`
	ScenarioSwitch    bool                   `json:"scenarioSwitch"`
	UnitScaling       any                    `json:"unitScaling"`
	Totals            *totalsSpec            `json:"totals"`
}

// added is a set of rows that a component adds up.
type added struct {
	dataset string
	reads   []read
	filter  string
	// interval is the part of the time that one value is for: a unit of time,
	// "auto", "setname", or empty for all rows. limit is the number of intervals
	// that auto takes at most.
	interval string
	limit    float64
	// by is a column that splits the rows too.
	by string
	// uses tells which rows count for a slot, all of them without it.
	uses func(row map[string]any, slot string) bool
	fix  string
}

// checkAddedSums warns when d adds up several periods of a running total or a
// rolling sum. It does not warn when only the engine can tell which rows d adds
// up: for a filter that is more than some comparisons, say.
func (c *checker) checkAddedSums(d graph.Draw, locate func(r read) (doc *config.Document, path, token string)) {
	if !c.hasSums {
		return
	}
	var s drawnSpec
	raw, ok := c.withDefaults(d)
	if !ok || json.Unmarshal(raw, &s) != nil || len(s.Dataset.Strings()) == 0 {
		return
	}
	main := added{dataset: s.Dataset.Strings()[0], filter: s.Filter, by: d.By}
	var reads []read
	if d.Kind == "ChartBullet" {
		reads = c.bulletReads(s, main.dataset)
	} else if reads, ok = c.scenarioReads(s, d.Kind, main.dataset); !ok {
		return
	}
	main.reads = reads
	var also []added
	total := main
	switch d.Kind {
	case "Table":
		if interval := strings.ToLower(strings.TrimSpace(s.Interval)); interval != "none" && len(s.Columnthereof) == 0 {
			main.interval, main.limit = interval, 32
		}
	case "ChartStructure":
		if sums := strings.ToLower(s.Sums); sums != "total" && sums != "all" || s.Stack != nil {
			break
		}
		total.reads = nil
		if s.SumDataset != "" {
			total.dataset, total.filter, total.by = s.SumDataset, "", ""
			if set := c.derivedSet(s.SumDataset); set != nil {
				for _, slot := range slices.Sorted(maps.Keys(set.slots)) {
					drawn := slices.ContainsFunc(reads, func(r read) bool { return r.field == "scenarios" && r.column == slot })
					if len(s.SumScenarios) == 0 || drawn || slices.Contains(s.SumScenarios, slot) {
						total.reads = append(total.reads, read{column: slot, field: "sumDataset"})
					}
				}
			}
		} else {
			for _, slot := range s.SumScenarios {
				total.reads = append(total.reads, read{column: slot, role: graph.RoleScenario, field: "sumScenarios"})
			}
		}
		also = append(also, total)
	case "ChartTime":
		main.interval, main.limit = strings.ToLower(strings.TrimSpace(s.DateInterval)), 28
		if main.interval == "" {
			main.interval = "auto"
		}
		if s.IntervalSpanLimit > 0 {
			main.limit = s.IntervalSpanLimit
		}
		main.fix = "set 'dateInterval: %s'"
		if s.Totals != nil {
			also = c.timeTotals(s, main)
		}
	}
	for _, a := range append([]added{main}, also...) {
		if c.checkAdded(d, a, locate) {
			return
		}
	}
}

// rows returns the rows of a binding, or nothing when they are not known.
func (c *checker) rows(binding string) []map[string]any {
	if set := c.derivedSet(binding); set != nil {
		return set.rows
	}
	var rows []map[string]any
	if json.Unmarshal(c.data.Rows(c.canonical(strings.TrimSpace(binding))), &rows) != nil {
		return nil
	}
	return rows
}

// drawnRows returns the rows that pass the filter of a. It is not ok when only
// the engine can tell.
func (c *checker) drawnRows(a added) (rows []map[string]any, ok bool) {
	conditions, ok := parseFilter(a.filter)
	if !ok {
		return nil, false
	}
	for _, row := range c.rows(a.dataset) {
		if !slices.ContainsFunc(conditions, func(c condition) bool { return !c.keeps(row) }) {
			rows = append(rows, row)
		}
	}
	return rows, true
}

// checkAdded reports the sumSlots that a adds up.
func (c *checker) checkAdded(d graph.Draw, a added, locate func(r read) (doc *config.Document, path, token string)) bool {
	set := c.derivedSet(a.dataset)
	if set == nil {
		return false
	}
	rows, ok := c.drawnRows(a)
	if !ok {
		return false
	}
	if a.interval == "auto" {
		a.interval = autoInterval(rows, a.limit)
	}
	var first read
	var grain string
	var slots, whats []string
	for _, r := range a.reads {
		slot, ok := set.slots[r.column]
		if !ok || slices.Contains(slots, r.column) || grain != "" && slot.grain != grain || !set.addsPeriods(rows, r.column, slot.grain, a) {
			continue
		}
		if len(slots) == 0 {
			first, grain = r, slot.grain
		}
		slots = append(slots, r.column)
		if !slices.Contains(whats, slot.what) {
			whats = append(whats, slot.what)
		}
	}
	if len(slots) == 0 {
		return false
	}
	if d.Node != "" {
		first.field = "nodes[" + d.Node + "]." + first.field
	}
	doc, path, _ := locate(first)
	if doc == nil {
		return false
	}
	name := d.Kind
	if doc.Kind == d.Kind {
		name = fmt.Sprintf("%s %q", d.Kind, doc.Name)
	}
	fix := a.fix
	switch {
	case strings.Contains(fix, "%s"):
		fix = fmt.Sprintf(fix, grain)
	case fix != "":
	case unitMonths[grain] == 0:
		fix = fmt.Sprintf("keep one %s with a filter on the column date", grain)
	case set.periods:
		fix = fmt.Sprintf("keep one %[1]s in each entry of 'periods', for example 'latest %[1]s'", grain)
	default:
		fix = fmt.Sprintf("keep one %[1]s with 'period', for example 'period: latest %[1]s'", grain)
	}
	c.findings = append(c.findings, c.src.finding(doc, lint.RuleSumAddedUp, "warning", path,
		fmt.Sprintf("%s adds up several %ss of %s from %s, but these are %s, so the result is wrong; %s",
			name, grain, listed(slots), c.bindingNames([]string{a.dataset}), listed(whats), fix)))
	return true
}

// listed joins names as in "a, b and c".
func listed(names []string) string {
	last := len(names) - 1
	if last == 0 {
		return names[0]
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// addsPeriods reports whether a adds up the slot of two periods for one
// identity: the columns besides date and the slots, as in the macros.
func (s *derived) addsPeriods(rows []map[string]any, slot, grain string, a added) bool {
	if unit := slices.Index(periodUnits, a.interval); unit >= 0 && unit <= slices.Index(periodUnits, grain) {
		return false
	}
	seen := map[string]string{}
	for _, row := range rows {
		value, _ := row[slot].(float64)
		date, ok := rowDate(row)
		if value == 0 || !ok || a.uses != nil && !a.uses(row, slot) {
			continue
		}
		identity := map[string]any{}
		for column, v := range row {
			if column != "date" && !graph.IsScenarioSlot(column) && (column != "setname" || !s.periods || a.interval == "setname" || a.by == "setname") {
				identity[column] = v
			}
		}
		if a.by == "date" {
			identity["date"] = row["date"]
		}
		key, err := json.Marshal(identity)
		if err != nil {
			continue
		}
		group := string(key)
		if a.interval != "" && a.interval != "setname" {
			start := periodStart(date, a.interval)
			if start == "" {
				return false // shorter than a day, or not known
			}
			group += start
		}
		period := periodStart(date, grain)
		if other, ok := seen[group]; ok && other != period {
			return true
		}
		seen[group] = period
	}
	return false
}

func rowDate(row map[string]any) (time.Time, bool) {
	text, _ := row["date"].(string)
	if len(text) < len(time.DateOnly) {
		return time.Time{}, false
	}
	date, err := time.Parse(time.DateOnly, text[:len(time.DateOnly)])
	return date, err == nil
}

// periodStart returns a text for the period of the date, empty for a unit that
// is not in periodUnits.
func periodStart(date time.Time, unit string) string {
	switch unit {
	case "day":
		return date.Format(time.DateOnly)
	case "week":
		year, week := date.ISOWeek()
		return fmt.Sprintf("%dW%d", year, week)
	case "month":
		return date.Format("2006-01")
	case "quarter":
		return fmt.Sprintf("%dQ%d", date.Year(), (int(date.Month())+2)/3)
	case "year":
		return date.Format("2006")
	}
	return ""
}

// dateRange returns the first and the last date of the rows.
func dateRange(rows []map[string]any) (first, last time.Time) {
	for _, row := range rows {
		date, ok := rowDate(row)
		if !ok {
			continue
		}
		if first.IsZero() || date.Before(first) {
			first = date
		}
		if date.After(last) {
			last = date
		}
	}
	return first, last
}

// autoInterval returns the interval that the engine takes for the time between
// the first and the last row, so that there are not more than limit. It is the
// shorter one when a time zone could make the difference.
func autoInterval(rows []map[string]any, limit float64) string {
	first, last := dateRange(rows)
	days := last.Sub(first).Hours()/24 - 1
	for i, length := range []float64{1, 7, 30, 91} {
		if days/length < limit {
			return periodUnits[i]
		}
	}
	return "year"
}

// scenarioReads returns the slots that a Table, ChartStructure or ChartTime
// draws, those of scenarios first. It is not ok when the spec does not tell.
func (c *checker) scenarioReads(s drawnSpec, kind, binding string) (out []read, ok bool) {
	isChart := kind != "Table"
	var scenarios []string
	if s.Scenarios != nil {
		scenarios = splitTokens(*s.Scenarios)
	}
	variances := splitTokens(s.Variances)
	if slices.ContainsFunc(slices.Concat(scenarios, variances), func(tok string) bool { return strings.HasPrefix(tok, "inherited-") || strings.Contains(tok, "${") }) {
		return nil, false
	}
	switch none := isChart && s.Scenarios != nil && len(*s.Scenarios) == 0; {
	case none:
	case len(scenarios) == 0 || len(scenarios) == 1 && strings.EqualFold(scenarios[0], "auto"):
		if set := c.derivedSet(binding); set != nil {
			if scenarios = set.slotsWithData(); isChart && len(scenarios) > 4 {
				scenarios = nil // a chart draws four of them
			}
		}
	case isChart && len(scenarios) > 4 && !c.sortsScenarios():
		four := slices.SortedFunc(slices.Values(scenarios), engineOrder)[:4]
		scenarios = slices.DeleteFunc(scenarios, func(tok string) bool { return !slices.Contains(four, tok) })
	}
	if isChart && len(scenarios) > 0 {
		// A chart draws only the variances of its own scenarios.
		variances = slices.DeleteFunc(variances, func(tok string) bool {
			a, b, _ := graph.VarianceSlots(tok)
			return !slices.Contains(scenarios, a) || !slices.Contains(scenarios, b)
		})
		if stack, _ := s.Stack.(map[string]any); stack["by"] == "dimensions" && !s.ScenarioSwitch {
			scenarios = scenarios[:1]
		}
	}
	for _, tok := range scenarios {
		if graph.IsScenarioSlot(tok) {
			out = append(out, read{column: tok, role: graph.RoleScenario, field: "scenarios"})
		}
	}
	for _, tok := range variances {
		if a, b, ok := graph.VarianceSlots(tok); ok {
			out = append(out, read{column: a, role: graph.RoleVariance, field: "variances"}, read{column: b, role: graph.RoleVariance, field: "variances"})
		}
	}
	return out, true
}

func splitTokens(list spec.StringOrSlice) []string {
	var out []string
	for _, tok := range strings.Split(list.String(), ",") {
		if tok = strings.TrimSpace(tok); tok != "" {
			out = append(out, tok)
		}
	}
	return out
}

// slotsWithData returns the slots with a value in any row.
func (s *derived) slotsWithData() []string {
	found := map[string]bool{}
	for _, row := range s.rows {
		for column, v := range row {
			if v != nil && graph.IsScenarioSlot(column) {
				found[column] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(found))
}

// bulletReads returns the measures of a ChartBullet, or the slots that the
// engine takes without them.
func (c *checker) bulletReads(s drawnSpec, binding string) []read {
	var have []string
	if set := c.derivedSet(binding); set != nil {
		have = set.slotsWithData()
	}
	var out []read
	for _, m := range []struct {
		field string
		value any
		auto  []string
	}{{"actual", s.Actual, []string{"ac1"}}, {"target", s.Target, []string{"pl1", "pp1", "fc1"}}} {
		if mapping, ok := m.value.(map[string]any); ok {
			m.value = mapping["measure"]
		}
		slot, _ := m.value.(string)
		if slot = strings.TrimSpace(slot); slot == "" || strings.EqualFold(slot, "auto") {
			if i := slices.IndexFunc(m.auto, func(s string) bool { return slices.Contains(have, s) }); i >= 0 {
				slot = m.auto[i]
			}
		}
		if graph.IsScenarioSlot(slot) {
			out = append(out, read{column: slot, role: graph.RoleMeasure, field: m.field})
		}
	}
	return out
}

// withDefaults returns the spec of d with the defaults of its dataset for the
// fields that are not set, as the render merges them.
func (c *checker) withDefaults(d graph.Draw) (json.RawMessage, bool) {
	var bound struct {
		Dataset spec.DatasetList `json:"dataset"`
	}
	if json.Unmarshal(d.Spec, &bound) != nil || len(bound.Dataset.Strings()) == 0 {
		return nil, false
	}
	name := strings.TrimSpace(bound.Dataset.Strings()[0])
	if strings.HasPrefix(name, "$") || strings.HasPrefix(c.canonical(name), "$") {
		return d.Spec, true // a DataSource has no defaults
	}
	rows := c.data.Rows(name)
	if !bytes.Contains(rows, []byte(`"`+dataset.DefaultsPrefix)) {
		return d.Spec, true
	}
	defaults, _ := dataset.FoldDefaults(name, rows)
	merged := map[string]json.RawMessage{}
	maps.Copy(merged, defaults[dataset.AnyToken])
	maps.Copy(merged, defaults[strings.ToLower(d.Kind)])
	var own map[string]json.RawMessage
	if json.Unmarshal(d.Spec, &own) != nil {
		return nil, false
	}
	for field, value := range own {
		if string(value) != "null" {
			merged[field] = value
		}
	}
	raw, err := json.Marshal(merged)
	return raw, err == nil
}
