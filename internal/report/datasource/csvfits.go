package datasource

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
)

// csvDialect is what DuckDB finds in the first rows of a file. layout has the
// columns and what is above them. quote and escape are "" when no row has one.
type csvDialect struct{ layout, delimiter, quote, escape, date, timestamp string }

// csvGlob is how the files of a glob are read together.
type csvGlob struct {
	// byName is for files that differ: DuckDB then looks at each one on its own.
	// Else it takes what it finds in the first file for all.
	byName bool
	// delimiter and quoting are what all files share, or "". With them DuckDB does
	// not have to find them again in each file of each query, which takes most of
	// the time and of the memory. quoting has the reader options quote and escape.
	delimiter, quoting string
	// dates has the reader options for the day and the month, when a file does not
	// say on its own which one is first.
	dates string
}

// csvFileKey is one file with the reader options it was checked with.
type csvFileKey struct{ path, options string }

type csvFile struct {
	info    os.FileInfo
	dialect csvDialect
}

// csvFiles has the local files that fit their DataSource. serve registers the
// views for each request, and to open all files of a folder again is slow.
var csvFiles = struct {
	sync.Mutex
	fit map[csvFileKey]csvFile
}{fit: map[csvFileKey]csvFile{}}

const (
	maxCSVFiles      = 100_000 // bounds csvFiles in a process that runs for long
	parallelCSVFiles = 8       // bounds the connections, each one takes memory
)

// csvGlobFits checks all files of a glob and returns how to read them together.
// The error is the one of the first file that does not fit.
func csvGlobFits(ctx context.Context, db *sql.DB, spec sourceSpec, files []string) (csvGlob, error) {
	found, err := csvFilesFit(ctx, db, spec, files)
	if err != nil {
		return csvGlob{}, err
	}
	first := found[0]
	if len(spec.ColumnNames) > 0 && spec.Delimiter == "" &&
		slices.ContainsFunc(found, func(d csvDialect) bool { return d.delimiter != first.delimiter }) {
		// The names fit any two columns, also those left and right of a comma in a
		// text. So the delimiter of the first file goes before the one of each file.
		same := spec
		same.Delimiter = first.delimiter
		if glob, err := csvGlobFits(ctx, db, same, files); err == nil {
			return glob, nil
		}
	}
	glob := csvGlob{delimiter: first.delimiter}
	var (
		quote, escape    string
		mixed            bool
		unquoted         []string
		dates, timestamp []string
	)
	for i, d := range found {
		if d.delimiter != first.delimiter {
			glob.delimiter = ""
		}
		if d.layout != first.layout || d.delimiter != first.delimiter || d.date != first.date || d.timestamp != first.timestamp {
			glob.byName = true
		}
		mixed = mixed || (d.quote != "" && quote != "" && d.quote != quote) || (d.escape != "" && escape != "" && d.escape != escape)
		quote, escape = cmp.Or(quote, d.quote), cmp.Or(escape, d.escape)
		if d.quote == "" {
			unquoted = append(unquoted, files[i])
		}
		dates, timestamp = append(dates, d.date), append(timestamp, d.timestamp)
	}
	if quote != "" {
		escape = cmp.Or(escape, quote)
	}
	quoting := fmt.Sprintf("quote = '%s', escape = '%s'", escapeSQLString(quote), escapeSQLString(escape))
	if !mixed && quote != "" && len(unquoted) > 0 {
		// These files can have quotes further down, or a text that starts with an inch
		// sign. Only the second kind cannot be read with the quotes of the others.
		spec.Delimiter = cmp.Or(spec.Delimiter, glob.delimiter)
		spec.glob.quoting = quoting
		_, err := csvFilesFit(ctx, db, spec, unquoted)
		mixed = err != nil
	}
	if !mixed {
		glob.quoting = quoting
	}
	glob.byName = glob.byName || mixed || first.quote != quote
	if format := csvDateFormat(dates); format != "" {
		glob.dates = fmt.Sprintf(", dateformat = '%s'", escapeSQLString(format))
	}
	if format := csvDateFormat(timestamp); format != "" {
		glob.dates += fmt.Sprintf(", timestampformat = '%s'", escapeSQLString(format))
	}
	return glob, nil
}

// csvDateFormat returns the first format when the files do not have the day, the
// month and the year in the same order: 02/01/2026 is another day in each. It
// returns "" when each file can be read with its own format.
func csvDateFormat(formats []string) string {
	first := ""
	for _, format := range formats {
		switch {
		case dateOrder(format) == "":
		case first == "":
			first = format
		case dateOrder(format) != dateOrder(first):
			return first
		}
	}
	return ""
}

// dateOrder returns dmy for %d.%m.%Y. It returns "" when the format starts with a
// year of four digits: there the month is always next.
func dateOrder(format string) string {
	letters := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, format)
	if len(letters) < 3 || letters[0] == 'Y' {
		return ""
	}
	return strings.ToLower(letters[:3])
}

// csvFilesFit returns the dialects of the files. The error is the one of the first
// file that does not fit.
func csvFilesFit(ctx context.Context, db *sql.DB, spec sourceSpec, files []string) ([]csvDialect, error) {
	var (
		dialects = make([]csvDialect, len(files))
		errs     = make([]error, len(files))
		next     atomic.Int64
		failed   atomic.Bool
		wg       sync.WaitGroup
	)
	for range min(parallelCSVFiles, len(files)) {
		wg.Go(func() {
			for !failed.Load() {
				i := int(next.Add(1)) - 1
				if i >= len(files) {
					return
				}
				file := spec
				file.Path = files[i]
				if dialects[i], errs[i] = csvFileFits(ctx, db, file, files[i]); errs[i] != nil {
					failed.Store(true)
				}
			}
		})
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("%s: %w", files[i], err)
		}
	}
	return dialects, nil
}

// csvFileFits is csvFits for one file with a header row. A local file that did
// not change since it was good is not read again.
func csvFileFits(ctx context.Context, db *sql.DB, spec sourceSpec, file string) (csvDialect, error) {
	info, err := os.Stat(file)
	if err != nil {
		return sniffCSVFile(ctx, db, spec) // a URL, or a file that is gone
	}
	key := csvFileKey{file, buildCSVParams(spec)}
	csvFiles.Lock()
	known, ok := csvFiles.fit[key]
	csvFiles.Unlock()
	if ok && os.SameFile(known.info, info) && known.info.Size() == info.Size() && known.info.ModTime().Equal(info.ModTime()) {
		return known.dialect, nil
	}
	dialect, err := sniffCSVFile(ctx, db, spec)
	if err != nil || ctx.Err() != nil {
		return dialect, err
	}
	csvFiles.Lock()
	defer csvFiles.Unlock()
	if len(csvFiles.fit) >= maxCSVFiles {
		clear(csvFiles.fit)
	}
	csvFiles.fit[key] = csvFile{info, dialect}
	return dialect, nil
}

// sniffCSVFile returns an error when the file does not have the declared
// columns, or when a name in columns can be two columns of the file. With the
// quotes of other files it reads all rows, because DuckDB looks for a quote that
// does not end only in the first ones.
func sniffCSVFile(ctx context.Context, db *sql.DB, spec sourceSpec) (csvDialect, error) {
	paths, err := sourceFiles(spec)
	if err != nil {
		return csvDialect{}, err
	}
	if spec.glob.quoting != "" {
		var rows int64
		err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT count(*) FROM read_csv('%s', %s)", escapeSQLString(paths[0]), buildCSVParams(spec))).Scan(&rows) //nolint:gosec // G201: path and options are SQL-string-escaped
		return csvDialect{}, err
	}
	var (
		d     csvDialect
		names any // a list of strings
	)
	err = db.QueryRowContext(ctx, fmt.Sprintf( //nolint:gosec // G201: path and options are SQL-string-escaped
		"SELECT concat_ws(' ', Columns::VARCHAR, SkipRows, Comment, NewLineDelimiter), Delimiter, replace(Quote, '(empty)', ''), replace(Escape, '(empty)', ''), coalesce(DateFormat, ''), coalesce(TimestampFormat, ''), [c.name FOR c IN Columns] FROM sniff_csv('%s', %s)",
		escapeSQLString(paths[0]), buildCSVParams(spec))).Scan(&d.layout, &d.delimiter, &d.quote, &d.escape, &d.date, &d.timestamp, &names)
	if err != nil {
		return csvDialect{}, err
	}
	list, _ := names.([]any) //nolint:errcheck // always this type
	if len(spec.ColumnNames) > 0 {
		return d, checkCSVNames(spec, len(list))
	}
	return d, csvNameTwice(ctx, db, spec, list)
}

// csvNameTwice refuses a name in columns that can be two columns of the file with
// the column names names.
func csvNameTwice(ctx context.Context, db *sql.DB, spec sourceSpec, names []any) error {
	for column := range spec.Columns {
		// For a header row AC1;ac1 the names are AC1 and ac1_1.
		if !slices.ContainsFunc(names, func(name any) bool {
			return strings.HasPrefix(strings.ToLower(fmt.Sprint(name)), strings.ToLower(column)+"_")
		}) {
			continue
		}
		raw := spec
		raw.Columns, raw.Header = nil, new(bool)
		head, err := buildCSVSourceSQL(raw)
		if err != nil {
			return err
		}
		var first, second string
		err = db.QueryRowContext(ctx, fmt.Sprintf( //nolint:gosec // G201: path and name are SQL-string-escaped
			"SELECT n[1], n[2] FROM (SELECT list(value) AS n FROM (UNPIVOT (SELECT COLUMNS(*)::VARCHAR FROM (%s LIMIT 1)) ON COLUMNS(*)) WHERE lower(value) = lower('%s')) WHERE len(n) > 1",
			head, escapeSQLString(column))).Scan(&first, &second)
		if err == nil && first != column {
			return fmt.Errorf("columns has %[3]s, but the header row has %[1]s and %[2]s. DuckDB does not see upper and lower case and names the second one %[2]s_1: write %[1]s or %[2]s_1 in columns", first, second, column)
		}
	}
	return nil
}
