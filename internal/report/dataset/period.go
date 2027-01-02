package dataset

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/period"
	"bino.bi/bino/pkg/duckdb"
)

// periodCopy is one copy of the rows: those of the periods, each once. name
// goes into the column setname. It is empty for spec.period, which adds no
// column.
type periodCopy struct {
	name    string
	periods []period.Period
}

// periodCopies reads spec.period and spec.periods. The copies of periods are in
// the order of their names, because a manifest has no order of its keys.
func periodCopies(spec dataSetSpec) ([]periodCopy, error) {
	if spec.Period != nil && spec.Periods != nil {
		return nil, errors.New("period and periods cannot be used together")
	}
	if spec.Period != nil {
		p, err := period.Parse(spec.Period)
		if err != nil {
			return nil, fmt.Errorf("period: %w", err)
		}
		return []periodCopy{{periods: p}}, nil
	}
	var copies []periodCopy
	for _, name := range slices.Sorted(maps.Keys(spec.Periods)) {
		if name == "" {
			return nil, errors.New("periods: a name is empty")
		}
		p, err := period.Parse(spec.Periods[name])
		if err != nil {
			return nil, fmt.Errorf("periods.%s: %w", name, err)
		}
		copies = append(copies, periodCopy{name: name, periods: p})
	}
	return copies, nil
}

// periodQuerySQL is the SELECT for the copies of the rows of view. The macro
// raises the errors for a period without rows, so they reach every reader of a
// compiled DataSet.
func periodQuerySQL(view string, copies []periodCopy) string {
	var names, starts, ends []string
	for _, c := range copies {
		for _, p := range c.periods {
			names = append(names, sqlText(c.name))
			starts = append(starts, sqlText(p.From))
			ends = append(ends, sqlText(p.To))
		}
	}
	parts := make([]string, 0, len(copies))
	for _, c := range copies {
		column := ""
		if c.name != "" {
			column = ", " + sqlText(c.name) + " AS setname"
		}
		parts = append(parts, fmt.Sprintf("SELECT *%s FROM %s(%s, [%s], [%s], [%s], %s)", column, duckdb.PeriodFieldMacroName, sqlText(view),
			strings.Join(names, ", "), strings.Join(starts, ", "), strings.Join(ends, ", "), sqlText(c.name)))
	}
	return strings.Join(parts, " UNION ALL BY NAME ")
}

func sqlText(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

type periodLogKey struct{}

// periodLog has the lines that are logged already.
type periodLog struct {
	mu    sync.Mutex
	lines map[string]bool
}

// WithPeriodLog returns ctx in which Execute logs what "latest" and "ytd" are
// for each DataSet, once per DataSet, however many artefacts read it. An
// existing log is kept. Without it, Execute logs nothing.
func WithPeriodLog(ctx context.Context) context.Context {
	if _, ok := ctx.Value(periodLogKey{}).(*periodLog); ok {
		return ctx
	}
	return context.WithValue(ctx, periodLogKey{}, &periodLog{lines: map[string]bool{}})
}

func logPeriod(ctx context.Context, line string) {
	log, ok := ctx.Value(periodLogKey{}).(*periodLog)
	if !ok {
		return
	}
	log.mu.Lock()
	defer log.mu.Unlock()
	if !log.lines[line] {
		log.lines[line] = true
		logx.FromContext(ctx).Infof("%s", line)
	}
}

// reportPeriod logs what the periods that depend on the data are, and warns
// for a latest quarter without actuals in each month. It reads the rows of the
// result, as allNullDerivedSlots does, so cached rows give the same.
func reportPeriod(ctx context.Context, name string, data json.RawMessage, spec dataSetSpec) []Warning {
	copies, err := periodCopies(spec)
	if err != nil {
		return nil // the query has failed for it
	}
	var relative []period.Period
	for _, c := range copies {
		for _, p := range c.periods {
			if p.Relative() && !slices.Contains(relative, p) {
				relative = append(relative, p)
			}
		}
	}
	if len(relative) == 0 {
		return nil
	}
	days := actualDays(data)
	if len(days) == 0 {
		return nil
	}
	// Every such period has the row with the last actual.
	last := slices.MaxFunc(days, time.Time.Compare)

	var parts []string
	var warnings []Warning
	for _, p := range relative {
		text := fmt.Sprintf("%s is %s", p, p.Resolve(last))
		parts = append(parts, text)
		if p.Unit() != "quarter" || len(warnings) > 0 || coarseGrain(spec) {
			continue
		}
		quarter := period.Period{From: "latest quarter"}.Resolve(last)
		months := map[time.Month]bool{}
		for _, d := range days {
			if (period.Period{From: "latest quarter"}).Resolve(d) == quarter {
				months[d.Month()] = true
			}
		}
		if len(months) == 3 {
			continue
		}
		has := ", which has"
		if p.Resolve(last) != quarter {
			has = ", and " + quarter + " has"
		}
		warnings = append(warnings, Warning{DataSet: name, Message: fmt.Sprintf("period %s%s actuals for %d of its 3 months", text, has, len(months))})
	}
	logPeriod(ctx, fmt.Sprintf("DataSet %s: period %s", name, strings.Join(parts, ", ")))
	return warnings
}

// coarseGrain reports whether the DataSet says that a row stands for a quarter
// or a year, so a quarter has no three months of rows.
func coarseGrain(spec dataSetSpec) bool {
	for _, m := range []map[string]ShiftDeclaration{spec.Derive, spec.Assert} {
		for _, d := range m {
			if d.Grain == "quarter" || d.Grain == "year" {
				return true
			}
		}
	}
	return false
}

var rowDayPattern = regexp.MustCompile(`^\s*(\d{4})[-/](\d{1,2})[-/](\d{1,2})`)

// actualDays returns the day of every row with a value in ac1.
func actualDays(data json.RawMessage) []time.Time {
	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil
	}
	var days []time.Time
	for _, row := range rows {
		if row["ac1"] == nil {
			continue
		}
		for column, v := range row {
			text, _ := v.(string)
			if !strings.EqualFold(column, "date") {
				continue
			}
			if m := rowDayPattern.FindStringSubmatch(text); m != nil {
				if day, err := time.Parse("2006-1-2", m[1]+"-"+m[2]+"-"+m[3]); err == nil {
					days = append(days, day)
				}
			}
		}
	}
	return days
}
