package dataset

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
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

// wholeNumbers are the types whose values always fit into the numbers of a slot.
var wholeNumbers = []string{"TINYINT", "SMALLINT", "INTEGER", "BIGINT", "UTINYINT", "USMALLINT", "UINTEGER", "UBIGINT"}

// checkMappingData runs all checks and returns the warnings.
func checkMappingData(ctx context.Context, session *duckdb.Session, q *mappingSQL) ([]string, error) {
	columns, err := checkMappingColumns(ctx, session, q)
	if err != nil || columns == nil {
		return nil, err
	}
	return checkMappingCells(ctx, session.DB(), q, columns)
}

// CheckMapping checks the cells that a mapping reads, when RunSetup has not done
// it. Call it after RunSetup.
func CheckMapping(ctx context.Context, session *duckdb.Session, c Compiled) error {
	if c.mapping == nil || len(c.Setup) > 0 {
		return nil
	}
	if _, err := checkMappingData(ctx, session, c.mapping); err != nil {
		return fmt.Errorf("check: %w", err)
	}
	return nil
}

// checkMappingColumns checks what needs no row: the names of the source columns,
// the values of the conditions and the format of the date. It returns no columns
// when the source cannot be read, and the query reports that.
func checkMappingColumns(ctx context.Context, session *duckdb.Session, q *mappingSQL) (map[string]sourceColumn, error) {
	db := session.DB()
	list, err := describeSource(ctx, db, q.source)
	if err != nil {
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
		if view.Inline {
			hint = "Write the days there as 2026-01-31"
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

var datePart = regexp.MustCompile(`%-?([a-zA-Z])`)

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
	var near string
	err := db.QueryRowContext(ctx, `SELECT column_name FROM (SELECT column_name, levenshtein(lower(column_name), lower($1::VARCHAR)) AS distance FROM (DESCRIBE SELECT * FROM `+quoteIdent(source)+`))
WHERE distance <= greatest(2, length($1::VARCHAR) // 3) AND distance * 2 < length($1::VARCHAR) ORDER BY distance LIMIT 1`, missing).Scan(&near)
	if err == nil {
		return fmt.Sprintf(", did you mean %q?", near)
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
	path string
	reportspec.Condition
}

func (q mappingSQL) conditions() []conditionUse {
	var uses []conditionUse
	add := func(path string, where []reportspec.Condition) {
		for _, c := range where {
			uses = append(uses, conditionUse{path + "." + c.Column, c})
		}
	}
	add("where", q.mapping.Where)
	for _, slot := range q.mapping.Slots {
		add("mapping."+slot.Name+".where", slot.Where)
		add("mapping."+slot.Name+".negate", slot.NegateWhere)
	}
	return uses
}

// checkConditionValues checks that each value of a condition has the type of its
// column. DuckDB gives an error for most of the others, and rounds 1.5 for a
// column with whole numbers. A value can be from a request, so it is a parameter
// and only the type is in the text.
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
		if kind == "VARCHAR" || strings.HasPrefix(kind, "ENUM(") {
			continue
		}
		bounds := slices.DeleteFunc([]string{use.From, use.To}, func(s string) bool { return s == "" })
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
	column, hint := columns[reportspec.FoldColumn(probes[i].use.Column)], ""
	if probes[i].value == "" {
		hint = ". Write null for an empty cell"
	}
	fault := mappingFault(probes[i].use.path, "%q does not fit the column %q, which has the type %s%s", shortText(probes[i].value), column.name, column.kind, hint)
	for j, fit := range fits {
		if !fit && probes[j].use.path == probes[i].use.path {
			fault.Values = append(fault.Values, probes[j].value)
		}
	}
	return fault
}

// cellCheck finds the cells of one target that Bino cannot read.
type cellCheck struct {
	path, column, year string
	isDate             bool
	format             string
	// where is the condition of the slot, bad the one for the cell.
	where, bad string
}

func (c cellCheck) condition() string {
	if c.where == "" {
		return c.bad
	}
	return c.where + " AND " + c.bad
}

func (q mappingSQL) cellChecks(columns map[string]sourceColumn) []cellCheck {
	var checks []cellCheck
	kind := func(name string) string { return columns[reportspec.FoldColumn(name)].kind }
	number := func(path, name, where string) {
		if name == "" || slices.Contains(wholeNumbers, kind(name)) {
			return
		}
		text := "trim(" + q.column(name) + "::VARCHAR)"
		checks = append(checks, cellCheck{path: path, column: name, where: where, bad: text + " <> '' AND TRY_CAST(" + text + " AS DECIMAL(38,6)) IS NULL"})
	}
	for _, column := range q.mapping.Columns {
		path := "mapping." + column.Name + ".column"
		switch {
		case column.Name == "date":
			if column.Year == "" && (kind(column.Column) == "DATE" || strings.HasPrefix(kind(column.Column), "TIMESTAMP")) {
				continue
			}
			day, filled := q.daySQL(column)
			check := cellCheck{path: path, column: column.Column, isDate: true, format: column.Format, bad: filled + " AND " + day + " IS NULL"}
			if !isFixedYear(column.Year) {
				check.year = column.Year
			}
			checks = append(checks, check)
		case strings.HasSuffix(column.Name, "Index") && column.Name[0] != '_':
			number(path, column.Column, "")
		}
	}
	for _, slot := range q.mapping.Slots {
		number("mapping."+slot.Name+".column", slot.Column, q.whereSQL(slot.Where))
	}
	return checks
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

// mostFreeRows is how many sets of values the warning for rows in no slot names.
const mostFreeRows = 5

// checkMappingCells reads the source once. It reports the first cell that is no
// number or no date, and returns a warning for the rows that no slot takes.
func checkMappingCells(ctx context.Context, db *sql.DB, q *mappingSQL, columns map[string]sourceColumn) ([]string, error) {
	checks := q.cellChecks(columns)
	names, free := q.slotFilters()
	if len(checks) == 0 && free == "" {
		return nil, nil
	}
	isFree := free
	if free == "" {
		isFree = "false"
	}
	groups := []string{isFree + " AS free", "count(*) AS n"}
	totals := []string{"free", "n", "coalesce(sum(n) FILTER (free) OVER (), 0)::BIGINT", "count_if(free) OVER ()::BIGINT"}
	order := []string{"free DESC", "n DESC"}
	for i, check := range checks {
		groups = append(groups, fmt.Sprintf("count_if(%s) AS bad%d", check.condition(), i))
		totals = append(totals, fmt.Sprintf("coalesce(sum(bad%d) OVER (), 0)::BIGINT", i))
	}
	for i, name := range names {
		groups = append(groups, fmt.Sprintf("CASE WHEN %s THEN %s END AS value%d", free, textSQL(q.column(name)), i))
		totals = append(totals, fmt.Sprintf("value%d", i))
		order = append(order, fmt.Sprintf("value%d", i))
	}
	where := ""
	if len(q.mapping.Where) > 0 {
		where = "\n  WHERE " + q.whereSQL(q.mapping.Where)
	}
	used := make([]string, 0, len(columns))
	for _, name := range q.sourceColumns() {
		used = append(used, q.prefix+"t."+quoteIdent(name))
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`WITH counted AS (
  SELECT %s
  FROM (SELECT %s FROM %s AS %[4]st) AS %[4]ss%[5]s
  GROUP BY ALL
)
SELECT %[6]s FROM counted ORDER BY %[7]s LIMIT %[8]d`,
		strings.Join(groups, ", "), strings.Join(used, ", "), quoteIdent(q.source), q.prefix, where, strings.Join(totals, ", "), strings.Join(order, ", "), mostFreeRows))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var (
		shown              []string
		freeRows, freeSets int64
		named              int64
	)
	for rows.Next() {
		var (
			noSlot bool
			n      int64
			bad    = make([]int64, len(checks))
			values = make([]sql.NullString, len(names))
			into   = []any{&noSlot, &n, &freeRows, &freeSets}
		)
		for i := range bad {
			into = append(into, &bad[i])
		}
		for i := range values {
			into = append(into, &values[i])
		}
		if err := rows.Scan(into...); err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(bad, func(n int64) bool { return n > 0 }); i >= 0 {
			rows.Close()
			return nil, q.badCell(ctx, db, checks[i], bad[i])
		}
		if noSlot {
			named += n
			shown = append(shown, describeRows(n, names, values))
		}
	}
	if err := rows.Err(); err != nil || len(shown) == 0 {
		return nil, err
	}
	if freeSets == 1 {
		verb := "is"
		if freeRows > 1 {
			verb = "are"
		}
		return []string{strings.Replace(shown[0], " with ", " "+plural(freeRows, "row")+" with ", 1) + " " + verb + " in no slot"}, nil
	}
	text := strings.Join(shown, ", ")
	if more := freeSets - int64(len(shown)); more > 0 {
		text += fmt.Sprintf(", and %d with %d other %s", freeRows-named, more, plural(more, "value"))
	}
	return []string{fmt.Sprintf("%d rows are in no slot: %s", freeRows, text)}, nil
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

// decimalComma matches a number with a decimal comma.
var decimalComma = regexp.MustCompile(`^-?\d+(\.\d{3})*,\d+$`)

// badCell reads the source again for the first of the count cells that fail a
// check, and returns the error for it.
func (q mappingSQL) badCell(ctx context.Context, db *sql.DB, check cellCheck, count int64) error {
	all := check.condition()
	if len(q.mapping.Where) > 0 {
		all = q.whereSQL(q.mapping.Where) + " AND " + all
	}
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
		q.prefix, q.sourceSQL(), textSQL(q.column(check.column)), year, all)).Scan(&row, &cell, &yearValue)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // the source has changed, and the query reads it again
	}
	if err != nil {
		return err
	}
	what, hint := "number", ""
	if check.isDate {
		what = "date"
		if check.year == "" && check.format == "" {
			hint = ". Write format when the cells have another form, or year when they are months"
		}
	} else if decimalComma.MatchString(strings.TrimSpace(cell)) {
		hint = fmt.Sprintf(". It looks like a German number: if %q is a CSV file, set locale: de there", q.source)
	}
	place := ""
	if yearValue.Valid {
		place = fmt.Sprintf(" with the year %q", shortText(yearValue.String))
	}
	place += fmt.Sprintf(" in data row %d", row)
	if count > 1 {
		place += fmt.Sprintf(", and %d more", count-1)
	}
	return mappingFault(check.path, "the column %q has a cell that is no %s: %q%s%s", check.column, what, shortText(cell), place, hint)
}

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

func readCachedWarnings(cachePath string) (notes []string, ok bool) {
	data, err := os.ReadFile(warningsPath(cachePath)) //nolint:gosec // G304: a file of the cache
	return notes, err == nil && json.Unmarshal(data, &notes) == nil
}

// writeCachedRows writes the warnings first, so rows in the cache have them.
func writeCachedRows(job dataSetJob, rows []byte, notes []string) error {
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
// while its cached rows stay.
func mappingWarnings(workdir string, doc config.Document, notes []string) []Warning {
	warnings := make([]Warning, len(notes))
	for i, note := range notes {
		if place := config.PlaceOf(doc, "spec.mapping"); place.Line > 0 {
			note = fmt.Sprintf("%s:%d:%d: %s", pathutil.RelPath(workdir, doc.File), place.Line, place.Column, note)
		}
		warnings[i] = Warning{DataSet: doc.Name, Message: note}
	}
	return warnings
}
