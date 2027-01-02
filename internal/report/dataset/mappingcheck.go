package dataset

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// The checks of a mapping that need the source. They come before its SQL, so an
// author reads the column, the cell and the field, and not an error of DuckDB.
// The SQL has strict casts on top: a cell that the checks miss stops it too.

// sourceColumn is a column of the source, as the source writes its name.
type sourceColumn struct{ name, kind string }

// mappingNote is a warning about the source of a mapping. Path is the field below
// the spec, and Values are the values of a condition that it is about.
type mappingNote struct {
	Path   string   `json:"path"`
	Text   string   `json:"text"`
	Values []string `json:"values,omitempty"`
}

func noteTexts(notes []mappingNote) []string {
	texts := make([]string, len(notes))
	for i, note := range notes {
		texts[i] = note.Text
	}
	return texts
}

// wholeNumbers are the types whose values always fit into the numbers of a slot.
var wholeNumbers = []string{"TINYINT", "SMALLINT", "INTEGER", "BIGINT", "UTINYINT", "USMALLINT", "UINTEGER", "UBIGINT"}

// checkMappingData runs all checks and returns the warnings.
func checkMappingData(ctx context.Context, session *duckdb.Session, q *mappingSQL) ([]mappingNote, error) {
	columns, err := checkMappingColumns(ctx, session, q)
	if err != nil || columns == nil {
		return nil, err
	}
	return checkMappingRows(ctx, session, q, columns, nil)
}

// checkMappingRows runs the checks that read the rows. load makes the copy of the
// source first, when q reads one.
func checkMappingRows(ctx context.Context, session *duckdb.Session, q *mappingSQL, columns map[string]sourceColumn, load func() error) (notes []mappingNote, err error) {
	view, isCSV := datasource.CSVViewOf(session, q.source)
	var csv *datasource.CSVView
	if isCSV {
		csv = &view
	}
	if load != nil {
		err = load()
	}
	if err == nil {
		notes, err = checkMappingCells(ctx, session.DB(), q, columns, csv)
	}
	if err != nil && isCSV && !view.Inline {
		err = q.csvFault(err)
	}
	if err != nil || !isCSV {
		return notes, err
	}
	found, err := foundYears(ctx, session, q, columns, view)
	return append(notes, found...), err
}

// foundYears warns about a year with two digits in a CSV file without a date
// format. DuckDB takes the first format that fits, and reads 05.01.26 as the 26th
// of January 2005.
func foundYears(ctx context.Context, session *duckdb.Session, q *mappingSQL, columns map[string]sourceColumn, view datasource.CSVView) ([]mappingNote, error) {
	if view.DateFormat() != "" {
		return nil, nil
	}
	var notes []mappingNote
	for _, use := range q.typedDays(columns) {
		if q.dayColumn(use.name).Format != "" {
			continue // checkReadDates has compared it
		}
		dates, formats, err := view.DateFormats(ctx, session)
		if err != nil {
			return nil, ctx.Err() // the query reads the same files
		}
		column := columns[reportspec.FoldColumn(use.name)]
		if column.kind == "DATE" {
			formats = dates
		}
		i := slices.IndexFunc(formats, func(format string) bool { return strings.Contains(format, "%y") })
		if i < 0 {
			continue
		}
		// Most files have the day first.
		hint := fmt.Sprintf("Set dateFormat in the DataSource, for example %q", yearFirst.ReplaceAllString(formats[i], "%d$1%m$1%y"))
		if column.kind != "DATE" && q.hasTimeFor(use.name) {
			hint = keepText(column.name)
		}
		if view.Inline {
			hint = "Write the days as " + q.exampleDay(use.name, column.kind != "DATE")
		}
		notes = append(notes, mappingNote{Path: "source", Text: fmt.Sprintf("source: the column %q has dates that DuckDB has read with the format %q, which it has found on its own. The year has two digits, so the days can be wrong. %s", column.name, formats[i], hint)})
	}
	return notes, nil
}

// yearFirst matches the day, the month and the year of a format such as %y.%m.%d.
var yearFirst = regexp.MustCompile(`%y(\W)%m\W%d`)

type dayUse struct {
	name string
	// where is the condition for the rows that are read.
	where []reportspec.Condition
}

// typedDays returns the columns of the source with dates that the mapping reads as
// days, each once.
func (q mappingSQL) typedDays(columns map[string]sourceColumn) []dayUse {
	var uses []dayUse
	add := func(name string, where []reportspec.Condition) {
		kind := columns[reportspec.FoldColumn(name)].kind
		if kind != "DATE" && !strings.HasPrefix(kind, "TIMESTAMP") ||
			slices.ContainsFunc(uses, func(u dayUse) bool { return reportspec.FoldColumn(u.name) == reportspec.FoldColumn(name) }) {
			return
		}
		uses = append(uses, dayUse{name, where})
	}
	for _, column := range q.mapping.Columns {
		if column.Name == "date" && column.Year == "" {
			add(column.Column, q.mapping.Where)
		}
	}
	for _, use := range q.conditions() {
		if isDayRange(use.Condition) || slices.ContainsFunc(use.Values, isDayOrTime) {
			add(use.Column, q.rowsBefore(use))
		}
	}
	return uses
}

// rowsBefore is the condition for the rows that use reads.
func (q mappingSQL) rowsBefore(use conditionUse) []reportspec.Condition {
	if use.place == "where" {
		return use.before
	}
	return slices.Concat(q.mapping.Where, use.before)
}

// CheckMapping checks the cells that a mapping reads, when RunSetup has not done
// it. Call it after RunSetup when nobody asks for the rows: it makes no copy of
// the source.
func CheckMapping(ctx context.Context, session *duckdb.Session, c Compiled) (warnings []string, err error) {
	if c.mapping == nil || len(c.Setup) > 0 {
		return nil, nil
	}
	notes, err := checkMappingData(ctx, session, c.mapping)
	if err != nil {
		return nil, fmt.Errorf("check: %w", err)
	}
	return noteTexts(notes), nil
}

// checkMappingColumns checks what needs no row: the names of the source columns,
// the values of the conditions and the format of the date. It returns no columns
// when the source cannot be read, and the query reports that.
func checkMappingColumns(ctx context.Context, session *duckdb.Session, q *mappingSQL) (map[string]sourceColumn, error) {
	db := session.DB()
	list, err := describeSource(ctx, db, q.source)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Catalog Error: Table with name ") && ctx.Err() == nil {
			return nil, mappingFault("source", "the DataSource %q is missing or cannot be read%s", q.source,
				nearest(ctx, db, "SELECT view_name FROM duckdb_views() WHERE NOT internal AND NOT starts_with(view_name, '_')", q.source))
		}
		return nil, ctx.Err()
	}
	columns := map[string]sourceColumn{} // by reportspec.FoldColumn
	for _, column := range list {
		columns[reportspec.FoldColumn(column.name)] = column
	}
	for _, use := range q.columnUses() {
		if _, ok := columns[reportspec.FoldColumn(use.name)]; !ok {
			return nil, mappingFault(use.path, "the source %q has no column %q%s", q.source, use.name, otherColumns(ctx, db, q.source, use.name, list))
		}
	}
	for _, column := range q.mapping.Columns {
		if column.Format == "" {
			continue
		}
		var day any
		err := db.QueryRowContext(ctx, "SELECT try_strptime('', "+sqlText(column.Format)+")").Scan(&day)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil || !strings.Contains(column.Format, "%") {
			return nil, mappingFault("mapping."+column.Name+".format", "%q is no date format. Write one like '%%d.%%m.%%Y'", column.Format)
		}
		if err := checkReadDates(ctx, session, q, column, columns[reportspec.FoldColumn(column.Column)]); err != nil {
			return nil, err
		}
	}
	return columns, checkConditionValues(ctx, db, q, columns)
}

// checkReadDates checks the format for a column of a CSV file that DuckDB has
// read as dates already. It finds their form on its own, and takes 31.01.26 for
// a day of 2031 and 02/01/2026 for the second of January.
func checkReadDates(ctx context.Context, session *duckdb.Session, q *mappingSQL, column reportspec.ColumnMapping, cells sourceColumn) error {
	isTime := strings.HasPrefix(cells.kind, "TIMESTAMP")
	view, ok := datasource.CSVViewOf(session, q.source)
	if !ok || cells.kind != "DATE" && !isTime {
		return nil
	}
	formats, times, err := view.DateFormats(ctx, session)
	if err != nil {
		return ctx.Err() // the query reads the same files
	}
	if isTime {
		formats = times
	}
	for _, format := range formats {
		format = cmp.Or(format, "%Y-%m-%d")
		if dateParts(format) == dateParts(column.Format) {
			continue
		}
		hint := fmt.Sprintf("Set dateFormat: %q in the DataSource, or keep the text there with columns: { %s: VARCHAR }", column.Format, cells.name)
		if isTime && !hasTime.MatchString(column.Format) {
			// The format of the cells must have their time too.
			if time := timePart(format); time != "" {
				hint = fmt.Sprintf("Set dateFormat: %q in the DataSource, or keep the text there with columns: { %s: VARCHAR } and write this format here", column.Format+time, cells.name)
			} else {
				hint = fmt.Sprintf("Keep the text there with columns: { %s: VARCHAR }, and write a format with the time here, such as %q for 10:30:00", cells.name, column.Format+" %H:%M:%S")
			}
		}
		if isTime && q.hasTimeFor(column.Column) {
			// With a dateFormat, DuckDB reads dates and cuts off the time.
			hint = fmt.Sprintf("Keep the text there with columns: { %s: VARCHAR }", cells.name)
			if !hasTime.MatchString(column.Format) {
				hint += fmt.Sprintf(", and write format: %q here", column.Format+cmp.Or(timePart(format), " %H:%M:%S"))
			}
		}
		if view.Inline {
			hint = "Write the days there as " + q.exampleDay(column.Column, isTime)
		}
		return mappingFault("mapping."+column.Name+".format", "the source %q has read the column %q as dates already, with the format %q and not %q. %s", q.source, cells.name, format, column.Format, hint)
	}
	return nil
}

// dateParts returns dmY for %d.%m.%Y: the order of the day, the month and the
// year, and if the year has two or four digits.
func dateParts(format string) string {
	var parts strings.Builder
	for _, part := range datePart.FindAllStringSubmatch(format, 3) {
		parts.WriteString(part[1])
	}
	return parts.String()
}

var (
	datePart = regexp.MustCompile(`%-?([a-zA-Z])`)
	hasTime  = regexp.MustCompile(`%-?[HITXc]`)
)

// timePart returns what stands behind the day, the month and the year in format,
// for example " %H:%M:%S".
func timePart(format string) string {
	parts := datePart.FindAllStringIndex(format, 3)
	if len(parts) < 3 || hasTime.MatchString(format[:parts[2][1]]) {
		return ""
	}
	return format[parts[2][1]:]
}

func mappingFault(path, format string, args ...any) reportspec.MappingError {
	return reportspec.MappingError{Path: path, Message: strings.TrimSuffix(path, ".column") + ": " + fmt.Sprintf(format, args...)}
}

func describeSource(ctx context.Context, db *sql.DB, source string) ([]sourceColumn, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("SELECT column_name, column_type FROM (DESCRIBE SELECT * FROM %s)", quoteIdent(source)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var columns []sourceColumn
	for rows.Next() {
		var c sourceColumn
		if err := rows.Scan(&c.name, &c.kind); err != nil {
			return nil, err
		}
		columns = append(columns, c)
	}
	return columns, rows.Err()
}

// otherColumns is the end of the message for a column that is missing: the
// nearest name, or what the source has.
func otherColumns(ctx context.Context, db *sql.DB, source, missing string, columns []sourceColumn) string {
	if near := nearest(ctx, db, "SELECT column_name FROM (DESCRIBE SELECT * FROM "+quoteIdent(source)+")", missing); near != "" {
		return near
	}
	const most = 8
	names := make([]string, 0, most)
	for _, c := range columns[:min(len(columns), most)] {
		names = append(names, c.name)
	}
	text := ". It has " + strings.Join(names, ", ")
	if more := len(columns) - most; more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

// nearest returns the end of a message with the name that is most like text, or
// "". names is a SELECT with one column.
func nearest(ctx context.Context, db *sql.DB, names, text string) string {
	var near string
	if db.QueryRowContext(ctx, `SELECT name FROM (SELECT name, levenshtein(lower(name), lower($1::VARCHAR)) AS distance FROM (`+names+`) AS t(name))
WHERE distance <= greatest(2, length($1::VARCHAR) // 3) AND distance * 2 < length($1::VARCHAR) ORDER BY distance, name LIMIT 1`, text).Scan(&near) != nil {
		return ""
	}
	return fmt.Sprintf(", did you mean %q?", near)
}

type columnUse struct{ path, name string }

// columnUses returns each place that names a source column.
func (q mappingSQL) columnUses() []columnUse {
	var uses []columnUse
	add := func(path, name string) {
		if name != "" {
			uses = append(uses, columnUse{path, name})
		}
	}
	for _, column := range q.mapping.Columns {
		add("mapping."+column.Name+".column", column.Column)
		if !isFixedYear(column.Year) {
			add("mapping."+column.Name+".year", column.Year)
		}
	}
	for _, slot := range q.mapping.Slots {
		add("mapping."+slot.Name+".column", slot.Column)
	}
	for _, c := range q.conditions() {
		add(c.path, c.Column)
	}
	return uses
}

type conditionUse struct {
	// place is where, mapping.ac1.where or mapping.ac1.negate, and path has the
	// column too.
	place, path string
	// before are the conditions that a row has passed when this one reads it.
	before []reportspec.Condition
	reportspec.Condition
}

func (q mappingSQL) conditions() []conditionUse {
	var uses []conditionUse
	add := func(place string, where, before []reportspec.Condition) {
		where = rangesLast(where)
		for i, c := range where {
			uses = append(uses, conditionUse{place, place + "." + c.Column, slices.Concat(before, where[:i]), c})
		}
	}
	add("where", q.mapping.Where, nil)
	for _, slot := range q.mapping.Slots {
		add("mapping."+slot.Name+".where", slot.Where, nil)
		add("mapping."+slot.Name+".negate", slot.NegateWhere, slot.Where)
	}
	return uses
}

// checkConditionValues checks that each value of a condition has the type of its
// column. DuckDB gives an error for most of the others, and rounds 1.5 for a
// column with whole numbers. A value can be from a request, so it is a parameter
// and only the type is in the text. In a text column each value fits, but a side
// of a range next to a day must be a day too.
func checkConditionValues(ctx context.Context, db *sql.DB, q *mappingSQL, columns map[string]sourceColumn) error {
	type probe struct {
		use   conditionUse
		value string
	}
	var (
		probes []probe
		tests  []string
		values []any
	)
	for _, use := range q.conditions() {
		kind := columns[reportspec.FoldColumn(use.Column)].kind
		bounds := slices.DeleteFunc([]string{use.From, use.To}, func(s string) bool { return s == "" })
		if isText(kind) {
			for _, value := range bounds {
				if isDayRange(use.Condition) {
					probes, tests, values = append(probes, probe{use, value}), append(tests, fmt.Sprintf("%t AND TRY_CAST($%d::VARCHAR AS TIMESTAMP) IS NOT NULL", isDayOrTime(value), len(values)+1)), append(values, value)
				}
			}
			continue
		}
		asNumbers := !slices.ContainsFunc(bounds, func(s string) bool { return !plainNumber.MatchString(s) })
		for _, value := range slices.Concat(use.Values, bounds) {
			n := len(values) + 1
			test := fmt.Sprintf("TRY_CAST($%d::VARCHAR AS %s) IS NOT NULL", n, kind)
			switch {
			case len(bounds) > 0 && asNumbers:
				if !strings.HasPrefix(kind, "DATE") && !strings.HasPrefix(kind, "TIME") {
					continue
				}
				test = fmt.Sprintf("$%d::VARCHAR IS NULL", n) // a number is no day
			case slices.Contains(wholeNumbers, kind) || strings.HasPrefix(kind, "DECIMAL(") || strings.HasSuffix(kind, "HUGEINT"):
				test = fmt.Sprintf("abs(TRY_CAST($%[1]d::VARCHAR AS %[2]s)::DOUBLE - TRY_CAST($%[1]d::VARCHAR AS DOUBLE)) <= 1e-12 * greatest(1, abs(TRY_CAST($%[1]d::VARCHAR AS DOUBLE)))", n, kind)
			}
			probes, tests, values = append(probes, probe{use, value}), append(tests, "coalesce("+test+", false)"), append(values, value)
		}
	}
	if len(probes) == 0 {
		return nil
	}
	fits := make([]bool, len(probes))
	into := make([]any, len(probes))
	for i := range fits {
		into[i] = &fits[i]
	}
	if err := db.QueryRowContext(ctx, "SELECT "+strings.Join(tests, ", "), values...).Scan(into...); err != nil {
		return ctx.Err() // the query has the error then
	}
	i := slices.Index(fits, false)
	if i < 0 {
		return nil
	}
	column := columns[reportspec.FoldColumn(probes[i].use.Column)]
	hint := valueHint(probes[i].value)
	isTime := isText(column.kind) || column.kind == "DATE" || strings.HasPrefix(column.kind, "TIMESTAMP")
	switch {
	case probes[i].value == "":
		hint = ". Write null for an empty cell"
	case hint == "" && isTime && isFixedYear(probes[i].value):
		hint = fmt.Sprintf(". Write { from: %[1]s-01-01, to: %[1]s-12-31 } for a year", probes[i].value)
	case hint == "" && isTime:
		hint = ". Write a day as 2026-01-31"
	}
	fault := mappingFault(probes[i].use.path, "%q does not fit the column %q, which has the type %s%s", shortText(probes[i].value), column.name, column.kind, hint)
	if isText(column.kind) {
		other := ", and the other side of the range is one"
		if isDayOrTime(probes[i].value) {
			other = ""
		}
		fault = mappingFault(probes[i].use.path, "%q is no day%s%s", shortText(probes[i].value), other, hint)
	}
	for j, fit := range fits {
		if !fit && probes[j].use.path == probes[i].use.path {
			fault.Values = append(fault.Values, probes[j].value)
		}
	}
	return fault
}

func isText(kind string) bool { return kind == "VARCHAR" || strings.HasPrefix(kind, "ENUM(") }

// sqlOperator matches a value that starts as a comparison in SQL.
var sqlOperator = regexp.MustCompile(`^\s*(<|>|=|!=)`)

// valueHint is the end of the message for a value that is a piece of SQL.
func valueHint(value string) string {
	if !sqlOperator.MatchString(value) {
		return ""
	}
	return ". A condition is no SQL: write { from: 100 } for 100 and more, { to: 100 } for 100 and less, and { not: Plan } for all but Plan"
}

// cellCheck finds the cells of one target that Bino cannot read.
type cellCheck struct {
	path, column, year string
	isDate             bool
	// forDays is set for a condition over days, which has no format of its own.
	forDays bool
	format  string
	// warns is set when such a cell is no fault.
	warns *conditionUse
	// early is set for dates of the first years. They are no fault either.
	early bool
	// where is the condition for the rows that are read, bad the one for the cell.
	where []reportspec.Condition
	bad   string
}

func (q mappingSQL) badSQL(c cellCheck) string {
	if len(c.where) == 0 {
		return c.bad
	}
	return q.whereSQL(c.where) + " AND " + c.bad
}

// dayCheck finds the cells of a column that are read as days and are none.
func (q mappingSQL) dayCheck(path string, column reportspec.ColumnMapping) cellCheck {
	day, filled := q.daySQL(column)
	check := cellCheck{path: path, column: column.Column, isDate: true, format: column.Format, bad: filled + " AND " + day + " IS NULL"}
	if !isFixedYear(column.Year) {
		check.year = column.Year
	}
	return check
}

func (q mappingSQL) cellChecks(columns map[string]sourceColumn) []cellCheck {
	var checks []cellCheck
	kind := func(name string) string { return columns[reportspec.FoldColumn(name)].kind }
	number := func(path, name string, where []reportspec.Condition) {
		if name == "" || slices.Contains(wholeNumbers, kind(name)) {
			return
		}
		text := "trim(" + q.column(name) + "::VARCHAR)"
		where = slices.Concat(q.mapping.Where, where)
		checks = append(checks, cellCheck{path: path, column: name, where: where, bad: text + " <> '' AND TRY_CAST(" + text + " AS DECIMAL(38,6)) IS NULL"})
	}
	for _, use := range q.conditions() {
		var check cellCheck
		switch {
		case !isText(kind(use.Column)):
			continue
		case isDayRange(use.Condition):
			check = q.dayCheck(use.path, q.dayColumn(use.Column))
			check.forDays = true
		case isNumberRange(use.Condition):
			cell := q.column(use.Column)
			// An account such as A1 is right, and no number in another form.
			check = cellCheck{path: use.path, column: use.Column, warns: &use, bad: fmt.Sprintf("regexp_full_match(trim(%s::VARCHAR), %s) AND %s IS NULL", cell, sqlText(otherNumber), doubleSQL(cell))}
		default:
			continue
		}
		check.where = q.rowsBefore(use)
		checks = append(checks, check)
	}
	for _, use := range q.typedDays(columns) {
		// 0001-01-01 stands for no day in many databases.
		bad := fmt.Sprintf("%[1]s < '%[2]s' AND %[1]s <> '0001-01-01'", duckdb.UTCDaySQL(q.column(use.name)), firstDay)
		checks = append(checks, cellCheck{path: "source", column: use.name, early: true, where: use.where, bad: bad})
	}
	for _, column := range q.mapping.Columns {
		path := "mapping." + column.Name + ".column"
		switch {
		case column.Name == "date":
			if column.Year == "" && (kind(column.Column) == "DATE" || strings.HasPrefix(kind(column.Column), "TIMESTAMP")) {
				continue
			}
			check := q.dayCheck(path, column)
			check.where = q.mapping.Where
			checks = append(checks, check)
		case strings.HasSuffix(column.Name, "Index") && column.Name[0] != '_':
			number(path, column.Column, nil)
		}
	}
	for _, slot := range q.mapping.Slots {
		number("mapping."+slot.Name+".column", slot.Column, slot.Where)
	}
	return checks
}

// otherNumber matches a number that DuckDB does not read, such as 1.500,00, 1'500,
// (75,00) or CHF 75. KST100 is none: a currency needs a space, except EUR.
const (
	otherNumber = `\(?([-+]` + space + `?)?(([€$£]|EUR)` + space + `?|[A-Z]{3}` + space + `)?[-+]?` +
		`(\d{1,3}([., \x{a0}'’]\d{3})+|\d+)([.,]\d+)?-?\)?` +
		`(` + space + `?([€$£%]|EUR)|` + space + `[A-Z]{3})?\)?`
	space = `[ \x{a0}]`
)

// otherDay matches the start of a text that looks like a day.
const otherDay = `^(\d{1,4}[./-]\d{1,2}[./-]\d{1,4}|\d{8}$)`

// otherDaySQL is the condition for a cell that can be the day of v in another form.
// Bino cannot read it, and it is no value of the same condition.
func (q mappingSQL) otherDaySQL(v whereValue) string {
	text := "trim(" + q.column(v.Column) + "::VARCHAR)"
	return fmt.Sprintf("%s AND regexp_matches(%s, '%s') AND %[2]s NOT IN (%[4]s)", q.dayCheck("", q.dayColumn(v.Column)).bad, text, otherDay, sqlTexts(v.Values))
}

// slotFilters returns the columns that the conditions of the slots read and the
// condition for a row that no slot takes. There are none when a slot takes every
// row.
func (q mappingSQL) slotFilters() (names []string, free string) {
	parts := make([]string, 0, len(q.mapping.Slots))
	for _, slot := range q.mapping.Slots {
		if len(slot.Where) == 0 {
			return nil, ""
		}
		parts = append(parts, "("+q.whereSQL(slot.Where)+") IS NOT TRUE")
		for _, c := range slot.Where {
			if !slices.Contains(names, c.Column) {
				names = append(names, c.Column)
			}
		}
	}
	return names, strings.Join(parts, " AND ")
}

// mostShown is how many sets of values the warning for rows in no slot names, and
// how many values of a where or a negate that no row has.
const mostShown = 5

// mostWhereValues is how many values of a where or a negate are looked up. A
// request can choose many.
const mostWhereValues = 50

// checkMappingCells reads the source once, or its copy. It reports the first cell that is no
// number or no date, and returns a warning for the rows that no slot takes and for
// a where that takes nothing. Of a CSV file it reads all columns in use: DuckDB
// knows their types from the first rows, and a cell further down can have another.
func checkMappingCells(ctx context.Context, db *sql.DB, q *mappingSQL, columns map[string]sourceColumn, csv *datasource.CSVView) ([]mappingNote, error) {
	checks := q.cellChecks(columns)
	names, free := q.slotFilters()
	values := q.whereValues(columns)
	typed := []string{"0"}
	for _, name := range q.sourceColumns() {
		if csv != nil && q.copied == "" && columns[reportspec.FoldColumn(name)].kind != "VARCHAR" {
			typed = append(typed, "count("+q.column(name)+")")
		}
	}
	if len(checks) == 0 && free == "" && len(q.mapping.Where) == 0 && len(values) == 0 && len(typed) == 1 {
		return nil, nil
	}
	kept, isFree := "true", "false"
	if len(q.mapping.Where) > 0 {
		kept = "(" + q.whereSQL(q.mapping.Where) + ") IS TRUE"
	}
	if free != "" {
		isFree = kept + " AND " + free
	}
	groups := []string{isFree + " AS free", "count(*) AS n", "count_if(" + kept + ") AS kept", strings.Join(typed, " + ") + " AS typed"}
	totals := []string{"free", "n", "coalesce(sum(n) FILTER (free) OVER (), 0)::BIGINT", "count_if(free) OVER ()::BIGINT"}
	order := []string{"free DESC", "n DESC"}
	add := func(name, sql string) {
		groups = append(groups, sql+" AS "+name)
		totals = append(totals, "coalesce(sum("+name+") OVER (), 0)::BIGINT")
	}
	totals = append(totals, "coalesce(sum(n) OVER (), 0)::BIGINT", "coalesce(sum(kept) OVER (), 0)::BIGINT", "coalesce(sum(typed) OVER (), 0)::BIGINT")
	for i, check := range checks {
		add(fmt.Sprintf("bad%d", i), "count_if("+q.badSQL(check)+")")
	}
	for i, v := range values {
		add(fmt.Sprintf("hits%d", i), "count_if("+q.equalSQL(v.Column, v.value)+")")
		others := "0"
		if isDayOrTime(v.value) && isText(columns[reportspec.FoldColumn(v.Column)].kind) {
			others = "count_if(" + q.otherDaySQL(v) + ")"
		}
		add(fmt.Sprintf("others%d", i), others)
	}
	for i, name := range names {
		groups = append(groups, fmt.Sprintf("CASE WHEN %s THEN %s END AS value%d", isFree, textSQL(q.column(name)), i))
		totals = append(totals, fmt.Sprintf("value%d", i))
		order = append(order, fmt.Sprintf("value%d", i))
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`WITH counted AS (
  SELECT %s
  FROM (%s) AS %ss
  GROUP BY ALL
)
SELECT %s FROM counted ORDER BY %s LIMIT %d`,
		strings.Join(groups, ", "), q.cellsSQL(), q.prefix, strings.Join(totals, ", "), strings.Join(order, ", "), mostShown))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var (
		shown                     []string
		freeRows, freeSets, named int64
		all, keptRows, typedCells int64
		hits, others              = make([]int64, len(values)), make([]int64, len(values))
		bad                       = make([]int64, len(checks))
	)
	for rows.Next() {
		var (
			noSlot bool
			n      int64
			cells  = make([]sql.NullString, len(names))
			into   = []any{&noSlot, &n, &freeRows, &freeSets, &all, &keptRows, &typedCells}
		)
		for i := range bad {
			into = append(into, &bad[i])
		}
		for i := range hits {
			into = append(into, &hits[i], &others[i])
		}
		for i := range cells {
			into = append(into, &cells[i])
		}
		if err := rows.Scan(into...); err != nil {
			return nil, err
		}
		for i, check := range checks {
			if bad[i] > 0 && check.warns == nil && !check.early {
				rows.Close()
				return nil, q.badCell(ctx, db, csv, check, bad[i])
			}
		}
		if noSlot {
			named += n
			shown = append(shown, describeRows(n, names, cells))
		}
	}
	if err := rows.Err(); err != nil || all == 0 {
		return nil, err
	}
	var notes []mappingNote
	if keptRows == 0 {
		notes = append(notes, mappingNote{Path: "where", Text: fmt.Sprintf("where keeps none of the %d %s", all, plural(all, "row"))})
	}
	more, err := q.valueNotes(ctx, db, csv, columns, values, hits, others)
	if err != nil {
		return nil, err
	}
	notes = append(notes, more...)
	for i, check := range checks {
		if bad[i] == 0 {
			continue
		}
		text, err := q.firstBad(ctx, db, csv, check, bad[i])
		if err != nil {
			return nil, err
		}
		if text == "" {
			continue
		}
		if check.early {
			notes = append(notes, mappingNote{Path: check.path, Text: fmt.Sprintf("%s: the column %q has %s", check.path, check.column, text)})
			continue
		}
		use := check.warns
		notes = append(notes, mappingNote{Path: use.path, Text: fmt.Sprintf("%s: the range of %s does not match %s", use.place, use.Column, text), Values: []string{use.From, use.To}})
	}
	if len(shown) > 0 {
		notes = append(notes, mappingNote{Path: "mapping", Text: freeRowsText(shown, freeRows, freeSets, named)})
	}
	return notes, ctx.Err()
}

// freeRowsText is the warning for the rows that no slot takes. shown are their
// first sets of values, which named rows have.
func freeRowsText(shown []string, rows, sets, named int64) string {
	if sets == 1 {
		verb, hint := "is", "Give it a slot, or leave it out with where next to mapping"
		if rows > 1 {
			verb, hint = "are", "Give them a slot, or leave them out with where next to mapping"
		}
		return strings.Replace(shown[0], " with ", " "+plural(rows, "row")+" with ", 1) + " " + verb + " in no slot. " + hint
	}
	text := strings.Join(shown, ", ")
	if more := sets - int64(len(shown)); more > 0 {
		text += fmt.Sprintf(", and %d with %d other %s", rows-named, more, plural(more, "value"))
	}
	return fmt.Sprintf("%d rows are in no slot: %s. Give them a slot, or leave them out with where next to mapping", rows, text)
}

type whereValue struct {
	conditionUse
	value string
	// onlyDay is set for a day that can be missing. It gives a warning only when
	// the column has texts that are no day: they can be this day in another form,
	// and not would keep them.
	onlyDay bool
}

// whereValues returns the values that a where of the DataSet keeps or a negate
// turns. One in not can be there before the data has it, and the rows that a slot
// misses have their own warning.
func (q mappingSQL) whereValues(columns map[string]sourceColumn) []whereValue {
	var all []whereValue
	count := map[string]int{} // by place
	for _, use := range q.conditions() {
		for _, value := range use.Values {
			v := whereValue{use, value, use.Not || use.place != "where" && !strings.HasSuffix(use.place, ".negate")}
			isDay := isDayOrTime(value) && isText(columns[reportspec.FoldColumn(use.Column)].kind)
			if (!v.onlyDay || isDay) && count[use.place] < mostWhereValues {
				count[use.place]++
				all = append(all, v)
			}
		}
	}
	return all
}

// valueNotes returns the warnings for the values that no row has, and for a day
// when the column has others cells that are no day.
func (q mappingSQL) valueNotes(ctx context.Context, db *sql.DB, csv *datasource.CSVView, columns map[string]sourceColumn, values []whereValue, hits, others []int64) ([]mappingNote, error) {
	var notes []mappingNote
	missed := map[string][]string{} // by place
	unread := map[string]bool{}     // by path
	for i, v := range values {
		if hits[i] > 0 || v.onlyDay && others[i] == 0 {
			if others[i] > 0 && !unread[v.path] {
				unread[v.path] = true
				text, err := q.notADay(ctx, db, csv, v, others[i])
				if err != nil {
					return nil, err
				}
				notes = append(notes, mappingNote{Path: v.path, Text: fmt.Sprintf("%s: %s = %s does not match %s", v.place, v.Column, v.value, text), Values: []string{v.value}})
			}
			continue
		}
		missed[v.place] = append(missed[v.place], v.value)
		if len(missed[v.place]) <= mostShown {
			note, err := q.missedValue(ctx, db, csv, v, columns[reportspec.FoldColumn(v.Column)], others[i])
			if err != nil {
				return nil, err
			}
			notes = append(notes, note)
		}
	}
	for _, place := range slices.Sorted(maps.Keys(missed)) {
		if more := len(missed[place]) - mostShown; more > 0 {
			notes = append(notes, mappingNote{Path: place, Text: fmt.Sprintf("%s: no row has %d other %s", place, more, plural(int64(more), "value")), Values: missed[place][mostShown:]})
		}
	}
	return notes, nil
}

// notADay describes the first of the count cells that are no day, for a value that
// is one.
func (q mappingSQL) notADay(ctx context.Context, db *sql.DB, csv *datasource.CSVView, v whereValue, count int64) (string, error) {
	check := q.dayCheck(v.path, q.dayColumn(v.Column))
	check.forDays, check.bad = true, q.otherDaySQL(v)
	text, err := q.firstBad(ctx, db, csv, check, count)
	return cmp.Or(text, "a cell that is no date"), err
}

// missedValue is the warning for a value that no row has, with the nearest text
// of the column. others counts the cells that are no day, when the value is one.
func (q mappingSQL) missedValue(ctx context.Context, db *sql.DB, csv *datasource.CSVView, v whereValue, column sourceColumn, others int64) (mappingNote, error) {
	hint := valueHint(v.value)
	switch {
	case others > 0:
		text, err := q.notADay(ctx, db, csv, v, others)
		if err != nil {
			return mappingNote{}, err
		}
		hint = ", and the column has " + text
	case hint == "" && column.kind == "VARCHAR":
		hint = nearest(ctx, db, fmt.Sprintf("SELECT DISTINCT %s FROM (%s) AS %ss", q.column(v.Column), q.cellsSQL(), q.prefix), v.value)
	}
	return mappingNote{Path: v.path, Text: fmt.Sprintf("%s: no row has %s = %s%s", v.place, v.Column, shortText(v.value), hint), Values: []string{v.value}}, nil
}

var (
	csvLine  = regexp.MustCompile(`CSV Error on Line: (\d+)`)
	csvCell  = regexp.MustCompile(`(?s)Error when converting column "(.+?)"\. Could not convert string "(.*)" to '([^']+)'`)
	csvFiles = regexp.MustCompile(`(?m)^\s*file = (.+)$`)
)

// csvFault returns the fault for a cell of a CSV file that does not have the type
// that DuckDB knows from the rows before, or err when it is another error.
func (q mappingSQL) csvFault(err error) error {
	line, cell := csvLine.FindStringSubmatch(err.Error()), csvCell.FindStringSubmatch(err.Error())
	if line == nil || cell == nil {
		return err
	}
	column, text, kind := cell[1], cell[2], cell[3]
	uses := q.columnUses()
	i := slices.IndexFunc(uses, func(u columnUse) bool { return reportspec.FoldColumn(u.name) == reportspec.FoldColumn(column) })
	if i < 0 {
		return err
	}
	place := "line " + line[1]
	if file := csvFiles.FindStringSubmatch(err.Error()); file != nil {
		place += " of " + filepath.Base(file[1])
	}
	hint := fmt.Sprintf("To read the column as text, set columns: { %s: VARCHAR } in the DataSource", column)
	if numbers := numberHint(text, ""); numbers != "" {
		hint = numbers
	}
	return mappingFault(uses[i].path, "the column %q has %q in %s, and the rows before have the type %s. %s", column, shortText(text), place, kind, hint)
}

func plural(n int64, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

// describeRows returns "3 with Version = Budget and Region empty".
func describeRows(n int64, names []string, values []sql.NullString) string {
	parts := make([]string, len(names))
	for i, name := range names {
		switch {
		case !values[i].Valid:
			parts[i] = name + " empty"
		case values[i].String == "":
			parts[i] = name + ` = ""`
		default:
			parts[i] = name + " = " + shortText(values[i].String)
		}
	}
	return fmt.Sprintf("%d with %s", n, strings.Join(parts, " and "))
}

// shortText cuts a long value of the data for a message.
func shortText(s string) string {
	const most = 60
	if r := []rune(s); len(r) > most {
		return string(r[:most]) + "..."
	}
	return s
}

var (
	// decimalComma matches a number with a decimal comma, and one that only has
	// dots for the thousands. 1.234 alone can be both.
	decimalComma = regexp.MustCompile(`^-?(\d+(\.\d{3})*,\d+|\d{1,3}(\.\d{3}){2,})$`)
	// anyComma matches a number whose comma can be for the thousands too.
	anyComma = regexp.MustCompile(`^-?[1-9]\d{0,2},\d{3}$`)
)

// numberHint says how a CSV file with the number in cell is read, or "". source
// is the name of a source that can be another kind of file.
func numberHint(cell, source string) string {
	cell = strings.TrimSpace(cell)
	if !decimalComma.MatchString(cell) {
		return ""
	}
	set, there := "set", "in the DataSource"
	if source != "" {
		set, there = fmt.Sprintf("if %q is a CSV file, set", source), "there"
	}
	if anyComma.MatchString(cell) {
		return sentence(set) + ` thousands: "," ` + there + ` when the comma is for the thousands, and decimalSeparator: "," when it is for the decimals`
	}
	return "It looks like a German number: " + set + " locale: de " + there
}

// badCell reads the source again for the first of the count cells that fail a
// check, and returns the error for it.
func (q mappingSQL) badCell(ctx context.Context, db *sql.DB, csv *datasource.CSVView, check cellCheck, count int64) error {
	text, err := q.firstBad(ctx, db, csv, check, count)
	if err != nil || text == "" {
		return err // without a text the source has changed, and the query reads it again
	}
	return mappingFault(check.path, "the column %q has %s", check.column, text)
}

// firstBad describes the first of the count cells that fail a check: the value,
// its row and the way out. It is "" when there is none.
func (q mappingSQL) firstBad(ctx context.Context, db *sql.DB, csv *datasource.CSVView, check cellCheck, count int64) (string, error) {
	year := "NULL"
	if check.year != "" {
		year = textSQL(q.column(check.year))
	}
	var (
		row       int64
		cell      string
		yearValue sql.NullString
	)
	err := db.QueryRowContext(ctx, fmt.Sprintf("WITH %[1]ss AS (%[2]s) SELECT %[1]ss.%[1]srow, %[3]s, %[4]s FROM %[1]ss WHERE %[5]s ORDER BY 1 LIMIT 1",
		q.prefix, q.sourceSQL(), textSQL(q.column(check.column)), year, q.badSQL(check))).Scan(&row, &cell, &yearValue)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	what, hint := "a cell that is no number", ""
	switch {
	case check.early:
		year, _, _ := strings.Cut(cell, "-")
		what = "a day in the year " + cmp.Or(strings.TrimLeft(year, "0"), "0")
		switch {
		case csv == nil:
		case hasTime.MatchString(csv.DateFormat()) && q.hasTimeFor(check.column):
			hint = ". " + keepText(check.column)
		default:
			hint = ". " + earlyHint(csv)
		}
	case check.isDate:
		what = "a cell that is no date"
		forms, err := q.dayForms(ctx, db, check.column, cell)
		if err != nil {
			return "", err
		}
		switch {
		case check.forDays:
			hint = ". " + q.dayHint(csv, check.column, forms)
		case check.year != "" || q.dayColumn(check.column).Year != "":
		case forms.all != "":
			hint = ". Write format: " + forms.all
		case check.format == "":
			hint = ". Write format when the cells have another form, or year when they are months"
		}
	default:
		if hint = numberHint(cell, q.source); hint != "" {
			hint = ". " + hint
		}
	}
	place := ""
	if yearValue.Valid {
		place = fmt.Sprintf(" with the year %q", shortText(yearValue.String))
	}
	place += fmt.Sprintf(" in data row %d", row)
	if count > 1 {
		place += fmt.Sprintf(", and %d more", count-1)
	}
	return fmt.Sprintf("%s: %q%s%s", what, shortText(cell), place, hint), nil
}

// keepText is the way out for a column whose times DuckDB would cut off.
func keepText(name string) string {
	return fmt.Sprintf("Keep the text with columns: { %s: VARCHAR } in the DataSource", name)
}

// earlyHint says how the years of a CSV file get four digits.
func earlyHint(csv *datasource.CSVView) string {
	if csv.Inline {
		return "Write the years with four digits"
	}
	format := "%d.%m.%Y"
	if declared := csv.DateFormat(); strings.Contains(declared, "%Y") {
		format = declared
	}
	return fmt.Sprintf("Write the years with four digits in the file, or set dateFormat: %q in the DataSource when all of them have two", strings.Replace(format, "%Y", "%y", 1))
}

// dayFormats are the usual forms of a day or a month. Each can have a time too.
var dayFormats = []string{
	"%d.%m.%Y", "%d.%m.%y", "%Y.%m.%d", "%m.%Y",
	"%d/%m/%Y", "%m/%d/%Y", "%d/%m/%y", "%m/%d/%y", "%Y/%m/%d", "%m/%Y",
	"%d-%m-%Y", "%d-%m-%y", "%y-%m-%d", "%Y-%m-%d", "%m-%Y",
	"%Y%m%d", "%Y%m", "%d %b %Y", "%d %B %Y",
}

// dayForms are the formats with which Bino reads the cells of a column as days.
type dayForms struct {
	// known is set when the first cell that fails looks like a day.
	known bool
	// all are the formats that read all cells, as the end of a sentence.
	// 01/02/2026 has two.
	all string
	// other is the first cell that is no day in any form.
	other string
}

// dayForms tries the formats that read cell on the whole column.
func (q mappingSQL) dayForms(ctx context.Context, db *sql.DB, name, cell string) (dayForms, error) {
	all := make([]string, 0, 3*len(dayFormats))
	for _, format := range dayFormats {
		all = append(all, format, format+" %H:%M", format+" %H:%M:%S")
	}
	formats, err := formatsThat(ctx, db, all, func(format string) string { return "(" + formatSQL("$1::VARCHAR", format) + ") IS NOT NULL" }, "", cell)
	if err != nil || len(formats) == 0 {
		return dayForms{known: startsAsDay.MatchString(strings.TrimSpace(cell))}, err
	}
	column := q.column(name)
	day, filled := q.textDaySQL(q.dayColumn(name), "DATE")
	source := fmt.Sprintf(" FROM (%s) AS %ss", q.sourceSQL(), q.prefix)
	formats, err = formatsThat(ctx, db, formats, func(format string) string {
		return fmt.Sprintf("count_if(%s AND (%s) IS NULL) = 0", filled, formatSQL(column, format))
	}, source)
	if err != nil {
		return dayForms{}, err
	}
	forms := dayForms{known: true}
	if len(formats) > 0 {
		for i, format := range formats {
			formats[i] = fmt.Sprintf("%q", format)
		}
		forms.all = strings.Join(formats, " or ")
		return forms, nil
	}
	var (
		row   int64
		other string
	)
	err = db.QueryRowContext(ctx, fmt.Sprintf("SELECT %[1]ss.%[1]srow, %[2]s%[3]s WHERE %[4]s AND (%[5]s) IS NULL AND try_strptime(trim(%[2]s), [%[6]s]) IS NULL ORDER BY 1 LIMIT 1",
		q.prefix, textSQL(column), source, filled, day, sqlTexts(all))).Scan(&row, &other)
	if errors.Is(err, sql.ErrNoRows) {
		return forms, nil
	}
	if err != nil {
		return forms, err
	}
	forms.other = fmt.Sprintf("%q in data row %d", shortText(other), row)
	return forms, nil
}

// formatsThat returns the formats whose test is true.
func formatsThat(ctx context.Context, db *sql.DB, formats []string, test func(format string) string, from string, args ...any) ([]string, error) {
	tests, fits, into := make([]string, len(formats)), make([]bool, len(formats)), make([]any, len(formats))
	for i, format := range formats {
		tests[i], into[i] = test(format), &fits[i]
	}
	if err := db.QueryRowContext(ctx, "SELECT "+strings.Join(tests, ", ")+from, args...).Scan(into...); err != nil {
		return nil, err
	}
	var fit []string
	for i, format := range formats {
		if fits[i] {
			fit = append(fit, format)
		}
	}
	return fit, nil
}

var startsAsDay = regexp.MustCompile(otherDay)

// dayHint says how the cells of a column with texts become days. DuckDB reads a
// column as dates only when all its cells have the same form, so the type is in
// the hint too. A DATE has no time, and a condition can have one.
func (q mappingSQL) dayHint(csv *datasource.CSVView, name string, forms dayForms) string {
	date := q.dayColumn(name)
	switch {
	case !forms.known:
		return "Only days and empty cells go with from and to. Change the cell in the source, leave its row out with a condition on another column, or write a query"
	case forms.other != "" && date.Year == "":
		return forms.other + " is no day in a form that Bino knows. Change this cell in the source to a day in the form of the others or leave it empty, or write a query"
	case forms.all == "" || date.Year != "":
		example := "2026-01-31"
		if q.hasTimeFor(name) {
			example += " or " + q.exampleDay(name, true)
		}
		return "Write all days of this column in the same form in the source, for example " + example
	case date.Format != "":
		return "Write format: " + forms.all + " in mapping.date"
	}
	withTime := strings.Contains(forms.all, "%H")
	asDate := csv != nil && !csv.Inline && (!withTime || !q.hasTimeFor(name))
	hint := "write the days in the source as " + q.exampleDay(name, withTime)
	if asDate {
		hint = fmt.Sprintf("set dateFormat: %s and columns: { %s: DATE } in the DataSource", forms.all, name)
	}
	switch {
	case date.Name != "":
		hint = "write format: " + forms.all + " in mapping.date, or " + hint
	case !asDate && !slices.ContainsFunc(q.mapping.Columns, func(c reportspec.ColumnMapping) bool { return c.Name == "date" }):
		hint += fmt.Sprintf(", or read the column with date: { column: %s, format: %s }", name, forms.all)
	}
	return sentence(hint)
}

// exampleDay is a day for a message. It has a time when the cells of the column
// have one that a condition needs.
func (q mappingSQL) exampleDay(name string, withTime bool) string {
	if withTime && q.hasTimeFor(name) {
		return "2026-01-31 10:30:00"
	}
	return "2026-01-31"
}

// hasTimeFor reports whether a condition on the column has a time.
func (q mappingSQL) hasTimeFor(name string) bool {
	return slices.ContainsFunc(q.conditions(), func(use conditionUse) bool {
		return reportspec.FoldColumn(use.Column) == reportspec.FoldColumn(name) &&
			slices.ContainsFunc(append([]string{use.From, use.To}, use.Values...), func(value string) bool { return strings.Contains(value, ":") })
	})
}

func sentence(text string) string { return strings.ToUpper(text[:1]) + text[1:] }

// placeFault adds the file and the line to a fault of a mapping. A value of a
// request that does not fit is refused.
func placeFault(workdir string, doc config.Document, err error) error {
	var fault reportspec.MappingError
	if !errors.As(err, &fault) {
		return err
	}
	err = doc.UnfitValue("spec."+fault.Path, fault.Values, err)
	place := config.PlaceOf(doc, "spec."+fault.Path)
	if place.Line == 0 {
		return err
	}
	return &config.SourceError{
		File: doc.File, Position: place.Position, Line: place.Line, Column: place.Column,
		Err: fmt.Errorf("%s:%d:%d: %w", pathutil.RelPath(workdir, doc.File), place.Line, place.Column, err),
	}
}

// The warnings of a mapping need the source, so they are in a file next to the
// cached rows. A DataSet without a mapping has no such file.
func warningsPath(cachePath string) string { return cachePath + ".warnings" }

func readCachedWarnings(cachePath string) (notes []mappingNote, ok bool) {
	data, err := os.ReadFile(warningsPath(cachePath)) //nolint:gosec // G304: a file of the cache
	return notes, err == nil && json.Unmarshal(data, &notes) == nil
}

// writeCachedRows writes the warnings first, so rows in the cache have them.
func writeCachedRows(job dataSetJob, rows []byte, notes []mappingNote) error {
	if job.spec.maps() {
		data, err := json.Marshal(notes)
		if err != nil {
			return err
		}
		if err := writeCache(warningsPath(job.cachePath), data); err != nil {
			return err
		}
	}
	return writeCache(job.cachePath, rows)
}

// mappingWarnings adds the place now, because the lines of a file can change
// while its cached rows stay. What a visitor chooses in a where is no mistake of
// the author, so it gives no warning.
func mappingWarnings(workdir string, doc config.Document, notes []mappingNote) []Warning {
	warnings := make([]Warning, 0, len(notes))
	for _, note := range notes {
		if note.Path != "mapping" && doc.IsRequested("spec."+note.Path, note.Values) {
			continue
		}
		text := note.Text
		if place := config.PlaceOf(doc, "spec."+note.Path); place.Line > 0 {
			text = fmt.Sprintf("%s:%d:%d: %s", pathutil.RelPath(workdir, doc.File), place.Line, place.Column, text)
		}
		warnings = append(warnings, Warning{DataSet: doc.Name, Message: text})
	}
	return warnings
}
