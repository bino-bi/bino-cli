package datasource

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"bino.bi/bino/pkg/duckdb"
)

// CSVView is a view over CSV files. DuckDB finds the types of their columns on
// its own, so they can be others than the author thinks.
type CSVView struct {
	spec sourceSpec
	// Inline is set for the rows of an inline DataSource.
	Inline bool
}

// csvViews are the views of one session over CSV files, by name in lower case.
type csvViews struct {
	sync.Mutex
	views map[string]CSVView
}

type csvViewsKey struct{}

func csvViewsOf(session *duckdb.Session) *csvViews {
	v, _ := session.Attachment(csvViewsKey{}, func() any { return &csvViews{views: map[string]CSVView{}} }).(*csvViews) //nolint:errcheck // always this type
	return v
}

// recordView keeps how the view name reads its CSV files. A view with another
// type takes the place of one over CSV files.
func recordView(session *duckdb.Session, name string, spec sourceSpec, inline bool) {
	v := csvViewsOf(session)
	v.Lock()
	defer v.Unlock()
	delete(v.views, strings.ToLower(name))
	if spec.Type == sourceTypeCSV {
		v.views[strings.ToLower(name)] = CSVView{spec: spec, Inline: inline}
	}
}

// CSVViewOf returns the view name of the session when it reads CSV files.
func CSVViewOf(session *duckdb.Session, name string) (CSVView, bool) {
	v := csvViewsOf(session)
	v.Lock()
	defer v.Unlock()
	view, ok := v.views[strings.ToLower(name)]
	return view, ok
}

// DateFormat is the one of the manifest. Without it DuckDB finds one on its own.
func (v CSVView) DateFormat() string { return v.spec.DateFormat }

// DateFormats returns the formats with which DuckDB reads the dates and the
// times of the view. There is more than one when it looks at each file alone.
func (v CSVView) DateFormats(ctx context.Context, session *duckdb.Session) (dates, times []string, err error) {
	db, spec := session.DB(), v.spec
	delimiter, glob, err := csvDelimiter(ctx, db, spec)
	if err != nil {
		return nil, nil, err
	}
	spec.Delimiter = cmp.Or(spec.Delimiter, delimiter, glob.delimiter)
	paths, err := sourceFiles(spec)
	if err != nil {
		return nil, nil, err
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf("SELECT file FROM glob('%s')", escapeSQLString(paths[0]))) //nolint:gosec // G201: path is SQL-string-escaped
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var files []string
	for rows.Next() && (len(files) == 0 || glob.byName) {
		var file string
		if err := rows.Scan(&file); err != nil {
			return nil, nil, err
		}
		files = append(files, file)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	rows.Close()
	found, err := csvFilesFit(ctx, db, spec, files)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range found {
		dates, times = append(dates, d.date), append(times, d.timestamp)
	}
	for _, formats := range []*[]string{&dates, &times} {
		if one := csvDateFormat(*formats); one != "" {
			*formats = []string{one} // the reader has this one for all files
		}
	}
	slices.Sort(dates)
	slices.Sort(times)
	return slices.Compact(dates), slices.Compact(times), nil
}
