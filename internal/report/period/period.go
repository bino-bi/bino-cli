// Package period reads the reporting period of a DataSet: the value of
// spec.period, and each value of spec.periods.
package period

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	// FixedPattern matches a year, a quarter or a month.
	FixedPattern = `[1-9]\d{3}(-[Qq][1-4]|-(0[1-9]|1[012]))?`
	// TextPattern matches every period that is one text. The SQL function
	// bino_period reads the same texts.
	TextPattern = FixedPattern + `|latest (month|quarter|year)|latest [1-9]\d{0,3} (month|quarter|year)s?|ytd( ` + monthPattern + `)?`

	monthPattern = `[1-9]\d{3}-(0[1-9]|1[012])`
)

// Forms shows how a period can be written.
const Forms = "2026, 2026-Q3, 2026-09, latest month, latest 3 months, ytd, { ytd: 2026-09 }, { from: 2026-01, to: 2026-09 } or a list of these"

var (
	fixedRE = regexp.MustCompile(`^(` + FixedPattern + `)$`)
	textRE  = regexp.MustCompile(`^(` + TextPattern + `)$`)
	monthRE = regexp.MustCompile(`^(` + monthPattern + `)$`)
	yearRE  = regexp.MustCompile(`^[1-9]\d{3}$`)
	dayRE   = regexp.MustCompile(`^\d{4}-\d{1,2}-\d{1,2}`)
)

// Period is one period without a gap. Its texts have been read by Parse, so
// they have only the characters of TextPattern.
type Period struct {
	// From and To are the period that the rows start with and the one they end
	// with. They are equal unless the period is a range. An open side of a range
	// is empty.
	From, To string
}

func (p Period) String() string {
	switch {
	case p.From == p.To:
		return p.From
	case p.From == "":
		return "to " + p.To
	case p.To == "":
		return "from " + p.From
	}
	return "from " + p.From + " to " + p.To
}

// Relative reports whether the data decides which days the period has.
func (p Period) Relative() bool {
	return p.From == "ytd" || strings.HasPrefix(p.From, "latest ")
}

// Unit returns month, quarter or year for a latest period, else an empty text.
func (p Period) Unit() string {
	if !strings.HasPrefix(p.From, "latest ") {
		return ""
	}
	return strings.TrimSuffix(p.From[strings.LastIndex(p.From, " ")+1:], "s")
}

// Resolve returns the days of a relative period as a text, such as 2026-11 or
// 2026-01 to 2026-11. last is the day of the last actual.
func (p Period) Resolve(last time.Time) string {
	first, unit := time.Date(last.Year(), time.January, 1, 0, 0, 0, 0, time.UTC), p.Unit()
	if unit != "" {
		var n int
		if _, err := fmt.Sscanf(p.From, "latest %d ", &n); err != nil {
			n = 1 // no number
		}
		months := map[string]int{"month": 1, "quarter": 3, "year": 12}[unit] * (n - 1)
		first = time.Date(last.Year(), last.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -months, 0)
	}
	from, to := in(first, unit), in(last, unit)
	if from == to {
		return to
	}
	return from + " to " + to
}

// in returns the year, the quarter or the month that a day is in.
func in(day time.Time, unit string) string {
	switch unit {
	case "year":
		return day.Format("2006")
	case "quarter":
		return fmt.Sprintf("%d-Q%d", day.Year(), (int(day.Month())+2)/3)
	}
	return day.Format("2006-01")
}

// Parse reads the value of a period. It is a text, a year as a number, a map
// with ytd or with from and to, or a list of these.
func Parse(v any) ([]Period, error) {
	list, ok := v.([]any)
	if !ok {
		p, err := parseOne(v)
		if err != nil {
			return nil, err
		}
		return []Period{p}, nil
	}
	if len(list) == 0 {
		return nil, errors.New("the list is empty, use " + Forms)
	}
	periods := make([]Period, 0, len(list))
	for _, item := range list {
		p, err := parseOne(item)
		if err != nil {
			return nil, err
		}
		periods = append(periods, p)
	}
	return periods, nil
}

func parseOne(v any) (Period, error) {
	m, ok := v.(map[string]any)
	if !ok {
		t, ok := text(v)
		if !ok || !textRE.MatchString(t) {
			return Period{}, unreadable(v)
		}
		t = canonical(t)
		return Period{From: t, To: t}, nil
	}

	if month, ok := m["ytd"]; ok && len(m) == 1 {
		t, _ := text(month)
		if !monthRE.MatchString(t) {
			return Period{}, fmt.Errorf("ytd %s is not a month, use for example { ytd: 2026-09 }", show(month))
		}
		return Period{From: "ytd " + t, To: "ytd " + t}, nil
	}

	var p Period
	for _, key := range slices.Sorted(maps.Keys(m)) {
		side := &p.From
		switch key {
		case "from":
		case "to":
			side = &p.To
		default:
			return Period{}, unreadable(v)
		}
		t, _ := text(m[key])
		if !fixedRE.MatchString(t) {
			return Period{}, fmt.Errorf("%s %s is not a year, a quarter or a month, use for example { from: 2026-01, to: 2026-09 }", key, show(m[key]))
		}
		*side = canonical(t)
	}
	switch {
	case p == Period{}:
		return Period{}, unreadable(v)
	case p.From != "" && p.To != "" && !firstDay(p.From).Before(dayAfter(p.To)):
		return Period{}, fmt.Errorf("from %s is after to %s", p.From, p.To)
	}
	return p, nil
}

// text returns a text, or the year of a number: YAML reads 2026 as a number.
func text(v any) (string, bool) {
	switch n := v.(type) {
	case string:
		return n, true
	case int, int64, uint64, float64, json.Number:
		t := fmt.Sprint(n)
		return t, yearRE.MatchString(t)
	}
	return "", false
}

func canonical(t string) string { return strings.Replace(t, "-q", "-Q", 1) }

func unreadable(v any) error {
	if t, ok := v.(string); ok && dayRE.MatchString(t) {
		return fmt.Errorf("%s is a day, and a period is a year, a quarter or a month. Use %s", show(v), Forms)
	}
	return fmt.Errorf("cannot read %s, use %s", show(v), Forms)
}

func show(v any) string {
	if v == nil {
		return "an empty value"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%q", fmt.Sprint(v))
	}
	return string(b)
}

// firstDay returns the first day of a year, a quarter or a month.
func firstDay(fixed string) time.Time {
	day, _ := span(fixed)
	return day
}

// dayAfter returns the day after the last day of a year, a quarter or a month.
func dayAfter(fixed string) time.Time {
	day, months := span(fixed)
	return day.AddDate(0, months, 0)
}

func span(fixed string) (first time.Time, months int) {
	var year, n int
	if _, err := fmt.Sscanf(fixed, "%d-Q%d", &year, &n); err == nil {
		return time.Date(year, time.Month(n*3-2), 1, 0, 0, 0, 0, time.UTC), 3
	}
	if _, err := fmt.Sscanf(fixed, "%d-%d", &year, &n); err == nil {
		return time.Date(year, time.Month(n), 1, 0, 0, 0, 0, time.UTC), 1
	}
	return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC), 12
}
