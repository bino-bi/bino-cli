package datasource

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// csvDialect is how DuckDB splits the rows of a file. quoting has the reader
// options quote and escape. "" is not known.
type csvDialect struct{ delimiter, quoting string }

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

// csvFilesFit checks all files of a glob. The error is the one of the first file
// that does not fit. The dialect has what is the same in all files.
func csvFilesFit(ctx context.Context, db *sql.DB, spec sourceSpec, files []string) (csvDialect, error) {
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
			return csvDialect{}, fmt.Errorf("%s: %w", files[i], err)
		}
	}
	same := dialects[0]
	for _, d := range dialects {
		if d.delimiter != same.delimiter {
			return csvDialect{}, nil
		}
		if d != same {
			same.quoting = ""
		}
	}
	return same, nil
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
// columns, or when a name in columns can be two columns of the file.
func sniffCSVFile(ctx context.Context, db *sql.DB, spec sourceSpec) (csvDialect, error) {
	paths, err := sourceFiles(spec)
	if err != nil {
		return csvDialect{}, err
	}
	var (
		delimiter, quote, escape string
		names                    any // a list of strings
	)
	err = db.QueryRowContext(ctx, fmt.Sprintf("SELECT Delimiter, replace(Quote, '(empty)', ''), replace(Escape, '(empty)', ''), [c.name FOR c IN Columns] FROM sniff_csv('%s', %s)", //nolint:gosec // G201: path and options are SQL-string-escaped
		escapeSQLString(paths[0]), buildCSVParams(spec))).Scan(&delimiter, &quote, &escape, &names)
	if err != nil {
		return csvDialect{}, err
	}
	list, _ := names.([]any) //nolint:errcheck // always this type
	dialect := csvDialect{delimiter, fmt.Sprintf("quote = '%s', escape = '%s'", escapeSQLString(quote), escapeSQLString(escape))}
	return dialect, csvNameTwice(ctx, db, spec, list)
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
