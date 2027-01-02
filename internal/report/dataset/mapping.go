package dataset

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"bino.bi/bino/internal/report/config"
	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// The SQL of a mapping
//
// Every text of the author becomes a quoted name or a quoted value here, and
// nothing else. The text depends on the manifest only, never on the data. The
// steps are common table expressions:
//
//	_bino_s  the source columns in use, and the number of the row
//	_bino_m  the rows that the where of the DataSet keeps, with the targets
//	_bino_g  one row for each set of values of the targets that are no slot
//	_bino_f  also the first row of each value that gets a number
//
// A column is always written with its step in front. DuckDB reads a name alone
// as the whole row when a step or the source has this name. And it reads the
// name of a step as a column when there is one with this name, so no name of the
// author starts as those of the steps.

const (
	// orderDefaultColumn is the dataset default that makes components sort by
	// categoryIndex. Every component with an order takes this value.
	orderDefaultColumn = "_spec_any_order"
	orderDefaultValue  = "categoryindex"
)

// mappingSQL writes the SQL for the mapping of a DataSet.
type mappingSQL struct {
	mapping reportspec.Mapping
	source  string
	// prefix starts the names of the steps and of their own columns. It is
	// "_bino_" when no name of the author starts with it.
	prefix string
	// strict makes a cell that is no day stop a range of days. The checks leave
	// it out, because they look for such a cell.
	strict bool
	// copied is the table with a copy of the source, see copySQL. Without one the
	// steps read the source.
	copied string
}

// mappingOf returns the mapping of a DataSet, or its first fault.
func mappingOf(spec dataSetSpec) (mappingSQL, error) {
	ds := reportspec.InlineDataSet{
		Query: spec.Query, Prql: spec.Prql, Where: spec.Where, Mapping: spec.Mapping,
		Derive: spec.Derive, Assert: spec.Assert, Period: spec.Period, Periods: spec.Periods,
	}
	if spec.Source != "" {
		ds.Source = &reportspec.DataSourceRef{Ref: spec.Source}
	}
	mapping, faults := reportspec.CheckMapping(ds)
	if len(faults) > 0 {
		return mappingSQL{}, faults[0]
	}
	q := mappingSQL{mapping: mapping, source: spec.Source, prefix: "_bino_"}
	names := append(q.sourceColumns(), spec.Source)
	for _, column := range mapping.Columns {
		names = append(names, column.Name)
	}
	for slices.ContainsFunc(names, func(name string) bool { return strings.HasPrefix(strings.ToLower(name), q.prefix) }) {
		q.prefix += "_"
	}
	return q, nil
}

// mappingQuery returns the SQL for the mapping of a DataSet with these constants.
func mappingQuery(spec dataSetSpec, constants []Constant) (string, error) {
	q, err := mappingOf(spec)
	if err != nil {
		return "", err
	}
	return q.statement(q.sortsByIndex(constants)), nil
}

// MappingSQL returns the SQL for the mapping of a DataSet. As the query of the
// same DataSet it gives the same rows, so a column that constants sets is not
// in it twice.
func MappingSQL(doc config.Document) (string, error) {
	spec, err := parseDataSetSpec(doc.Raw)
	if err != nil {
		return "", fmt.Errorf("parse dataset spec: %w", err)
	}
	if !spec.maps() {
		return "", fmt.Errorf("DataSet %s has no mapping, so Bino writes no SQL for it", doc.Name)
	}
	constants, err := FlattenConstants(spec.Constants)
	if err != nil {
		return "", err
	}
	return mappingQuery(spec, constants)
}

// sortsByIndex reports whether the mapping makes components sort by
// categoryIndex. A value that the author gives for this default wins.
func (q mappingSQL) sortsByIndex(constants []Constant) bool {
	sorts := false
	for _, column := range q.mapping.Columns {
		if reportspec.FoldColumn(column.Name) == orderDefaultColumn {
			return false
		}
		sorts = sorts || column.Name == "category" && len(column.Order) > 0
	}
	return sorts && !slices.ContainsFunc(constants, func(c Constant) bool { return c.Column == orderDefaultColumn })
}

// sourceColumns returns the source columns in use, each once.
func (q mappingSQL) sourceColumns() []string {
	var names []string
	add := func(name string) {
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	addWhere := func(where []reportspec.Condition) {
		for _, c := range where {
			add(c.Column)
		}
	}
	for _, column := range q.mapping.Columns {
		add(column.Column)
		if !isFixedYear(column.Year) {
			add(column.Year)
		}
	}
	for _, slot := range q.mapping.Slots {
		add(slot.Column)
		addWhere(slot.Where)
		addWhere(slot.NegateWhere)
	}
	addWhere(q.mapping.Where)
	return names
}

// column is a column of the step with the rows of the source.
func (q mappingSQL) column(name string) string { return q.prefix + "s." + quoteIdent(name) }

// sourceSQL is the step with the rows of the source. The number of a row is that
// in the source, also when the where of the DataSet takes rows out.
func (q mappingSQL) sourceSQL() string {
	number := "row_number() OVER ()"
	if q.copied != "" {
		number = q.prefix + "t.rowid + 1"
	}
	return q.cellsSQL(number + " AS " + q.prefix + "row")
}

// cellsSQL selects the source columns in use, and then more.
func (q mappingSQL) cellsSQL(more ...string) string {
	names := q.sourceColumns()
	columns := make([]string, 0, len(names)+len(more))
	from := quoteIdent(q.source)
	if q.copied != "" {
		from = quoteIdent(q.copied)
	}
	for i, name := range names {
		if q.copied != "" {
			columns = append(columns, fmt.Sprintf("%st.c%d AS %s", q.prefix, i, quoteIdent(name)))
		} else {
			columns = append(columns, q.prefix+"t."+quoteIdent(name))
		}
	}
	return fmt.Sprintf("SELECT %s FROM %s AS %st", strings.Join(append(columns, more...), ", "), from, q.prefix)
}

// copySQL selects what the copy of the source has: the columns in use, in the
// order of the source. DuckDB numbers the rows of a table on its own, and reads
// them in several threads. For row_number() over a source it takes only one. The
// columns get plain names, because a column with the name rowid hides the numbers.
func (q mappingSQL) copySQL() string {
	columns := []string{}
	for i, name := range q.sourceColumns() {
		columns = append(columns, fmt.Sprintf("%st.%s AS c%d", q.prefix, quoteIdent(name), i))
	}
	if len(columns) == 0 {
		columns = append(columns, "true AS c0") // count: true needs the rows only
	}
	return fmt.Sprintf("SELECT %s FROM %s AS %st", strings.Join(columns, ", "), quoteIdent(q.source), q.prefix)
}

// statement is the whole SELECT. Its rows are in the order in which the source
// has them for the first time.
func (q mappingSQL) statement(sortByIndex bool) string {
	q.strict = true
	mapped := map[string]bool{}
	for _, column := range q.mapping.Columns {
		mapped[column.Name] = true
	}
	mappedStep, groupStep, firstStep, row := q.prefix+"m", q.prefix+"g", q.prefix+"f", q.prefix+"row"
	targets := make([]string, 0, len(q.mapping.Columns)+len(q.mapping.Slots)+1)
	sums := make([]string, 0, len(q.mapping.Slots)+1)
	var groups, firsts, out []string
	for _, column := range q.mapping.Columns {
		name := quoteIdent(column.Name)
		targets = append(targets, q.columnSQL(column)+" AS "+name)
		groups = append(groups, mappedStep+"."+name)
		value := firstStep + "." + name
		out = append(out, value)
		index := column.Name + "Index"
		numbered := slices.Contains(reportspec.MappingDimensions, column.Name) || column.Name == "setname" && len(column.Order) > 0
		if numbered && !mapped[index] {
			first := row + "_" + column.Name
			firsts = append(firsts, fmt.Sprintf("min(%[1]s.%[2]s) OVER (PARTITION BY %[1]s.%[3]s) AS %[4]s", groupStep, row, name, first))
			out = append(out, indexSQL(value, firstStep+"."+first, column.Order)+" AS "+quoteIdent(index))
		}
	}
	for _, slot := range q.mapping.Slots {
		name := quoteIdent(slot.Name)
		targets = append(targets, q.slotSQL(slot)+" AS "+name)
		sums = append(sums, fmt.Sprintf("sum(%[1]s.%[2]s)::DOUBLE AS %[2]s", mappedStep, name))
		out = append(out, firstStep+"."+name)
	}
	if sortByIndex {
		out = append(out, sqlText(orderDefaultValue)+" AS "+quoteIdent(orderDefaultColumn))
	}
	targets = append(targets, q.prefix+"s."+row)
	sums = append(sums, fmt.Sprintf("min(%[1]s.%[2]s) AS %[2]s", mappedStep, row))

	where := ""
	if len(q.mapping.Where) > 0 {
		where = "\n  WHERE " + q.whereSQL(q.mapping.Where)
	}
	list := func(columns []string) string { return strings.Join(columns, ",\n    ") }
	return fmt.Sprintf(`WITH %[1]ss AS (
  %[2]s
),
%[1]sm AS (
  SELECT %[3]s
  FROM %[1]ss%[4]s
),
%[1]sg AS (
  SELECT %[5]s
  FROM %[1]sm
  GROUP BY ALL
),
%[1]sf AS (
  SELECT %[6]s
  FROM %[1]sg
)
SELECT %[7]s
FROM %[1]sf
ORDER BY %[1]sf.%[1]srow`,
		q.prefix, q.sourceSQL(), list(targets), where, list(append(groups, sums...)), list(append([]string{"*"}, firsts...)), list(out))
}

// indexSQL numbers the values of a dimension: first those of order, each with
// its place there, then the others by the first row that has them. A value of
// order keeps its number for itself also when the data does not have it. An
// empty cell has no number.
func indexSQL(value, first string, order []string) string {
	if len(order) == 0 {
		return fmt.Sprintf("CASE WHEN %[1]s IS NOT NULL THEN dense_rank() OVER (ORDER BY CASE WHEN %[1]s IS NOT NULL THEN %[2]s END NULLS LAST) END", value, first)
	}
	var b strings.Builder
	b.WriteString("CASE")
	for i, text := range order {
		fmt.Fprintf(&b, " WHEN %s = %s THEN %d", value, sqlText(text), i+1)
	}
	fmt.Fprintf(&b, " WHEN %[1]s IS NOT NULL THEN %[2]d + dense_rank() OVER (ORDER BY CASE WHEN %[1]s NOT IN (%[3]s) THEN %[4]s END NULLS LAST) END",
		value, len(order), sqlTexts(order), first)
	return b.String()
}

// slotSQL is what a source row adds to a slot, or NULL.
func (q mappingSQL) slotSQL(slot reportspec.SlotMapping) string {
	value := "1"
	if !slot.Count {
		value = numberSQL(q.column(slot.Column))
	}
	switch {
	case slot.Negate:
		value = "-" + value
	case len(slot.NegateWhere) > 0:
		value = fmt.Sprintf("CASE WHEN %s THEN -%s ELSE %s END", q.whereSQL(slot.NegateWhere), value, value)
	}
	if len(slot.Where) > 0 {
		return fmt.Sprintf("CASE WHEN %s THEN %s END", q.whereSQL(slot.Where), value)
	}
	return value
}

// columnSQL is the value of a target that is no slot.
func (q mappingSQL) columnSQL(column reportspec.ColumnMapping) string {
	value := q.column(column.Column)
	switch {
	case column.Name == "date":
		return q.dateSQL(column)
	case column.Column == "":
		return sqlText(column.Value)
	case column.Name[0] == '_':
		return value
	case strings.HasSuffix(column.Name, "Index"):
		return numberSQL(value) + "::DOUBLE"
	}
	return "nullif(" + textSQL(value) + ", '')"
}

// withZone matches the types whose text depends on the time zone of the machine.
const withZone = "IN ('TIMESTAMP WITH TIME ZONE', 'TIMESTAMPTZ_NS')"

// textSQL is a cell as a text. A spreadsheet has the year 2025 as 2025.0, and a
// DECIMAL has zeros at the end, so these are cut. A time with a zone is in UTC,
// as in the rows. The casts through VARCHAR let each branch bind for all types.
func textSQL(cell string) string {
	return fmt.Sprintf(`CASE WHEN typeof(%[1]s) IN ('DOUBLE', 'FLOAT') OR typeof(%[1]s) LIKE 'DECIMAL%%' THEN regexp_replace(%[1]s::VARCHAR, '^(-?\d+)(?:\.0*|(\.\d*[1-9])0*)$', '\1\2')
      WHEN typeof(%[1]s) %[2]s THEN (%[1]s::VARCHAR::TIMESTAMPTZ AT TIME ZONE 'UTC')::VARCHAR ELSE %[1]s::VARCHAR END`, cell, withZone)
}

// numberSQL reads a cell as a number. An empty text is no value, and any other
// text that is no number stops the query.
func numberSQL(cell string) string {
	return "CAST(nullif(trim(" + cell + "::VARCHAR), '') AS DECIMAL(38,6))"
}

// dateSQL reads the cells of a date. A cell that is no date stops the query, and
// an empty one gives no date.
func (q mappingSQL) dateSQL(column reportspec.ColumnMapping) string {
	day, filled := q.daySQL(column)
	sql := q.orError("mapping date", column.Column, day, filled)
	if column.Grain != "" {
		return fmt.Sprintf("date_trunc(%s, %s)::DATE", sqlText(column.Grain), sql)
	}
	return sql
}

// orError is day, and stops the query for a filled cell of name without a day.
func (q mappingSQL) orError(what, name, day, filled string) string {
	return fmt.Sprintf("coalesce(%s, CASE WHEN %s THEN error(%s || %s::VARCHAR || '\"') END)", day, filled,
		sqlText(fmt.Sprintf("%s: the column %q has a cell that is no date: \"", what, name)), q.column(name))
}

// daySQL returns the day of a source row, which is NULL for a cell that is no
// date, and the condition for a row whose cells are not empty.
func (q mappingSQL) daySQL(column reportspec.ColumnMapping) (day, filled string) {
	fromText, filled := q.textDaySQL(column, "DATE")
	if column.Year != "" {
		return fromText, filled
	}
	cell := q.column(column.Column)
	return fmt.Sprintf("CASE WHEN typeof(%[1]s) = 'DATE' OR typeof(%[1]s) LIKE 'TIMESTAMP%%' THEN %[2]s ELSE %[3]s END",
		cell, duckdb.UTCDaySQL(cell), fromText), filled
}

// firstDay is the first day that a text can be. %Y also reads 26, as the year 26.
const firstDay = "1000-01-01"

// formatSQL reads a cell with a format, as a time without a zone. A time zone in
// the cell counts.
func formatSQL(cell, format string) string {
	moment := fmt.Sprintf("try_strptime(trim(%s), %s)", textSQL(cell), sqlText(format))
	if strings.Contains(strings.ToLower(format), "%z") {
		moment = "(" + moment + "::TIMESTAMPTZ AT TIME ZONE 'UTC')"
	}
	return fmt.Sprintf("CASE WHEN %[1]s >= '%[2]s' THEN %[1]s END", moment, firstDay)
}

// textDaySQL is daySQL for a column with texts. kind is DATE, or TIMESTAMP for
// the day with its time. DuckDB takes 05-01-26 for a day of the year 5, so a
// text without format must start with four digits. It drops a time zone, so that
// of a text goes through TIMESTAMPTZ, which takes no space before it.
func (q mappingSQL) textDaySQL(column reportspec.ColumnMapping, kind string) (day, filled string) {
	cell := q.column(column.Column)
	text := "trim(" + cell + "::VARCHAR)"
	filled = text + " <> ''"
	switch {
	case column.Year != "":
		year := sqlText(column.Year)
		end := "right(" + year + ", 2)"
		if !isFixedYear(column.Year) {
			end = "right(trim(" + textSQL(q.column(column.Year)) + "), 2)"
			year = "trim(" + q.column(column.Year) + "::VARCHAR)"
			filled += " AND " + year + " <> ''"
		}
		// A month name can have a year behind it, which must be the same one.
		name := fmt.Sprintf(`CASE WHEN regexp_extract(%[1]s, '(\d{2})$', 1) IN ('', %[2]s) THEN %[3]s(%[1]s) END`, text, end, duckdb.MonthMacroName)
		return fmt.Sprintf("make_date(%s, coalesce(%s, %s), 1)", wholeSQL(year, 1000, 9999), wholeSQL(text, 1, 12), name), filled
	case column.Format != "":
		return "(" + formatSQL(cell, column.Format) + ")::" + kind, filled
	}
	return fmt.Sprintf(`CASE WHEN regexp_full_match(%[1]s, '\d{4}-\d{2}') THEN TRY_CAST(%[1]s || '-01' AS %[2]s)
      WHEN regexp_matches(%[1]s, '^\d{4}\D.*:\d{2}(\.\d+)? ?(Z|[+-]\d{2}(:?\d{2})?)$') THEN (TRY_CAST(regexp_replace(%[1]s, ' ([Z+-])', '\1') AS TIMESTAMPTZ) AT TIME ZONE 'UTC')::%[2]s
      WHEN regexp_matches(%[1]s, '^\d{4}\D') THEN TRY_CAST(%[1]s AS %[2]s) END`, text, kind), filled
}

// dayColumn says how the cells of a source column are read as days: as those of
// date when it has the same column, and else without a format.
func (q mappingSQL) dayColumn(name string) reportspec.ColumnMapping {
	for _, column := range q.mapping.Columns {
		if column.Name == "date" && reportspec.FoldColumn(column.Column) == reportspec.FoldColumn(name) {
			column.Column = name
			return column
		}
	}
	return reportspec.ColumnMapping{Column: name}
}

// wholeSQL reads a text as a whole number from low to high, and gives NULL for
// any other.
func wholeSQL(text string, low, high int) string {
	number := "TRY_CAST(" + text + " AS DOUBLE)"
	return fmt.Sprintf("CASE WHEN %[1]s BETWEEN %[2]d AND %[3]d AND %[1]s %% 1 = 0 THEN %[1]s::INTEGER END", number, low, high)
}

var fixedYear = regexp.MustCompile(`^[1-9]\d{3}$`)

func isFixedYear(year string) bool { return fixedYear.MatchString(year) }

// whereSQL is the condition for the rows that match all of where. It can be NULL
// for a row that does not match, so turn it around with IS NOT TRUE. Only the
// rows that match all the others must have a day for a range of days.
func (q mappingSQL) whereSQL(where []reportspec.Condition) string {
	var steps []string
	for i, c := range rangesLast(where) {
		if sql := q.conditionSQL(c); i == 0 || q.strict && isDayRange(c) {
			steps = append(steps, sql)
		} else {
			steps[len(steps)-1] += " AND " + sql
		}
	}
	sql := steps[len(steps)-1]
	for _, step := range slices.Backward(steps[:len(steps)-1]) {
		sql = "CASE WHEN " + step + " THEN " + sql + " END"
	}
	return sql
}

var (
	// plainNumber matches a decimal number without a leading zero.
	plainNumber = regexp.MustCompile(`^-?(0|[1-9]\d*)(\.\d+)?$`)
	// dayOrTime matches a day, and with it a time without a zone.
	dayOrTime = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([ T]\d{2}:\d{2}(:\d{2}(\.\d+)?)?)?$`)
)

func isDayOrTime(value string) bool { return dayOrTime.MatchString(value) }

// isDay reports whether value is a day without a time.
func isDay(value string) bool {
	match := dayOrTime.FindStringSubmatch(value)
	return len(match) > 1 && match[1] == ""
}

func isRange(c reportspec.Condition) bool { return c.From != "" || c.To != "" }

// isNumberRange reports whether c is a range that goes over numbers.
func isNumberRange(c reportspec.Condition) bool {
	return isRange(c) && (c.From == "" || plainNumber.MatchString(c.From)) && (c.To == "" || plainNumber.MatchString(c.To))
}

// doubleSQL is a cell as a number, or NULL. A FLOAT goes through its text: 2.1 is
// 2.0999999 as a DOUBLE.
func doubleSQL(cell string) string {
	return fmt.Sprintf("CASE WHEN typeof(%[1]s) = 'FLOAT' THEN TRY_CAST(%[1]s::VARCHAR AS DOUBLE) ELSE TRY_CAST(%[1]s AS DOUBLE) END", cell)
}

// isDayRange reports whether c is a range that goes over days.
func isDayRange(c reportspec.Condition) bool { return isDayOrTime(c.From) || isDayOrTime(c.To) }

// rangesLast returns where with its ranges at the end, those of days last. So a
// range meets only the rows that match the other conditions.
func rangesLast(where []reportspec.Condition) []reportspec.Condition {
	rank := func(c reportspec.Condition) int {
		switch {
		case isDayRange(c):
			return 2
		case isRange(c):
			return 1
		}
		return 0
	}
	where = slices.Clone(where)
	slices.SortStableFunc(where, func(a, b reportspec.Condition) int { return rank(a) - rank(b) })
	return where
}

// equalSQL compares a cell with a value. In a column with a time a day is the
// whole day. In one with a time zone, days and times are in UTC: DuckDB would
// take the zone of the machine. Next to a DATE it would cut off the time of the
// value. A text is equal to a day when it is the same text, or when it is this day
// in another form.
func (q mappingSQL) equalSQL(name, value string) string {
	cell := q.column(name)
	plain := cell + " = " + sqlText(value)
	if !isDayOrTime(value) {
		return plain
	}
	kind := "TIMESTAMP"
	if isDay(value) {
		kind = "DATE"
	}
	moment, _ := q.textDaySQL(q.dayColumn(name), kind)
	plain = fmt.Sprintf("%s OR %s = TRY_CAST(%s AS %s)", plain, moment, sqlText(value), kind)
	if isDay(value) {
		return fmt.Sprintf("CASE WHEN typeof(%s) LIKE 'TIMESTAMP%%' THEN %s = %s ELSE %s END", cell, duckdb.UTCDaySQL(cell), sqlText(value), plain)
	}
	return fmt.Sprintf("CASE WHEN typeof(%[1]s) %[2]s THEN %[1]s::VARCHAR::TIMESTAMPTZ = %[3]s::TIMESTAMPTZ WHEN typeof(%[1]s) = 'DATE' THEN %[1]s::VARCHAR::TIMESTAMP = %[5]s::TIMESTAMP ELSE %[4]s END", cell, withZone, sqlText(value+"+00"), plain, sqlText(value))
}

// rangeSQL returns the conditions for the sides of a range. Sides that are
// numbers compare as numbers: as texts, 40000 comes before 4999. Days compare as
// days, and a text in the column is read as one.
func (q mappingSQL) rangeSQL(c reportspec.Condition) []string {
	cell := q.column(c.Column)
	day, filled := q.daySQL(q.dayColumn(c.Column))
	moment, _ := q.textDaySQL(q.dayColumn(c.Column), "TIMESTAMP")
	if q.strict {
		day, moment = q.orError("mapping", c.Column, day, filled), q.orError("mapping", c.Column, moment, filled)
	}
	if isDay(c.From) && isDay(c.To) {
		return []string{day + " BETWEEN " + sqlText(c.From) + " AND " + sqlText(c.To)}
	}
	if isNumberRange(c) {
		cell = doubleSQL(cell)
	}
	var parts []string
	for _, side := range []struct{ operator, value string }{{">=", c.From}, {"<=", c.To}} {
		switch {
		case side.value == "":
		case isDay(side.value):
			parts = append(parts, fmt.Sprintf("%s %s %s", day, side.operator, sqlText(side.value)))
		case isDayOrTime(side.value):
			parts = append(parts, fmt.Sprintf("CASE WHEN typeof(%[1]s) %[2]s THEN %[1]s::VARCHAR::TIMESTAMPTZ %[3]s %[4]s::TIMESTAMPTZ WHEN typeof(%[1]s) = 'DATE' THEN %[1]s::VARCHAR::TIMESTAMP %[3]s %[5]s::TIMESTAMP WHEN typeof(%[1]s) LIKE 'TIMESTAMP%%' THEN %[1]s %[3]s %[5]s ELSE %[6]s %[3]s %[5]s::TIMESTAMP END",
				cell, withZone, side.operator, sqlText(side.value+"+00"), sqlText(side.value), moment))
		default:
			parts = append(parts, cell+" "+side.operator+" "+sqlText(side.value))
		}
	}
	return parts
}

// conditionSQL compares with quoted texts. DuckDB gives them the type of the
// column.
func (q mappingSQL) conditionSQL(c reportspec.Condition) string {
	cell := q.column(c.Column)
	var parts []string
	join := " OR "
	if isRange(c) {
		join, parts = " AND ", q.rangeSQL(c)
	}
	if len(c.Values) > 1 && !slices.ContainsFunc(c.Values, isDayOrTime) {
		parts = append(parts, cell+" IN ("+sqlTexts(c.Values)+")")
	} else {
		for _, value := range c.Values {
			parts = append(parts, q.equalSQL(c.Column, value))
		}
	}
	if c.Null {
		parts = append(parts, cell+" IS NULL")
	}
	sql := strings.Join(parts, join)
	switch {
	case c.Not:
		return "(" + sql + ") IS NOT TRUE"
	case len(parts) > 1:
		return "(" + sql + ")"
	}
	return sql
}

func quoteIdent(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

func sqlTexts(texts []string) string {
	quoted := make([]string, len(texts))
	for i, text := range texts {
		quoted[i] = sqlText(text)
	}
	return strings.Join(quoted, ", ")
}
