package datasource

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"bino.bi/bino/internal/pathutil"
)

// buildExcelSourceSQL creates a query for Excel datasources. read_xlsx takes no
// glob, so the files of a glob are joined with UNION ALL.
func buildExcelSourceSQL(ctx context.Context, db *sql.DB, spec sourceSpec) (string, error) {
	if spec.Range != "" && spec.SkipRows > 0 {
		return "", errors.New("range and skipRows do not go together: the range already starts at the header row")
	}
	files, err := sourceFiles(spec)
	if err != nil {
		return "", err
	}
	parts := make([]string, len(files))
	for i, file := range files {
		find := excelFileCall
		if pathutil.IsURL(file) {
			find = excelURLCall
		}
		call, err := find(ctx, db, file, spec)
		if err != nil {
			return "", err
		}
		// By default read_xlsx stops at the first empty row and drops the rest.
		// Without that stop it returns empty rows too, so the WHERE takes them out.
		parts[i] = "SELECT * FROM " + call + " WHERE concat_ws('|', '', *COLUMNS(*)) <> ''"
	}
	// In one SELECT the sample is taken before the WHERE, so it gets its own.
	return "SELECT * FROM (" + strings.Join(parts, " UNION ALL ") + ")", nil
}

// excelURLCall is excelFileCall for a URL. read_xlsx sends more than a thousand
// requests for a small file, so excelFileCall gets a copy that takes two.
func excelURLCall(ctx context.Context, db *sql.DB, url string, spec sourceSpec) (string, error) {
	dir, err := os.MkdirTemp("", "bino-excel-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // best-effort cleanup of the copy
	file := filepath.ToSlash(filepath.Join(dir, "copy.xlsx"))
	if _, err := db.ExecContext(ctx, fmt.Sprintf("COPY (SELECT content FROM read_blob('%s')) TO '%s' (FORMAT BLOB)", escapeSQLString(url), escapeSQLString(file))); err != nil {
		return "", err
	}
	call, err := excelFileCall(ctx, db, file, spec)
	if err != nil {
		return "", errors.New(strings.ReplaceAll(err.Error(), file, url))
	}
	return strings.ReplaceAll(call, escapeSQLString(file), escapeSQLString(url)), nil
}

// excelFileCall returns the read_xlsx call for one file. read_xlsx takes the
// column types from the first row below the header, also when that row is blank:
// then every column is a number, and a text stops the build. In that case the
// call starts at the first row with a value and gets the names of the header.
func excelFileCall(ctx context.Context, db *sql.DB, file string, spec sourceSpec) (string, error) {
	const keepEmpty = "stop_at_empty = false"
	// peek returns the column names and the number of blank rows above the data.
	peek := func(cells string, params ...string) (names []string, blank int, err error) {
		params = append(params, keepEmpty, "all_varchar = true")
		query := fmt.Sprintf("SELECT * FROM %s LIMIT %d", excelCall(file, spec.Sheet, cells, params...), maxBlankRows) //nolint:gosec // G201: the strings are SQL-escaped
		blank, _, _, names, err = firstFilledRow(ctx, db, query)
		return names, blank, err
	}

	cells := spec.Range
	if cells != "" {
		_, blank, err := peek(cells, "header = false")
		if err != nil {
			return "", err
		}
		cells = moveExcelRange(cells, blank)
	}
	if spec.SkipRows > 0 {
		var err error
		if cells, err = excelRangeBelow(ctx, db, file, spec.Sheet, spec.SkipRows); err != nil {
			return "", fmt.Errorf("skipRows: %w", err)
		}
	}
	var header []string
	if spec.Header != nil {
		header = []string{fmt.Sprintf("header = %t", *spec.Header)}
	}
	names, blank, err := peek(cells, header...)
	if err != nil {
		return "", err
	}
	if blank <= 0 {
		return excelCall(file, spec.Sheet, cells, append(header, keepEmpty)...), nil
	}

	// The first row of the cells has a value. So it is the header when the data
	// starts with a blank row.
	if cells == "" {
		if cells, err = excelRangeBelow(ctx, db, file, spec.Sheet, 0); err != nil {
			return "", err
		}
		if names, _, err = peek(cells, "header = true"); err != nil {
			return "", err
		}
	}
	for i, name := range names {
		names[i] = quoteIdent(name)
	}
	call := excelCall(file, spec.Sheet, moveExcelRange(cells, 1+blank), "header = false", keepEmpty)
	return fmt.Sprintf("%s AS t(%s)", call, strings.Join(names, ", ")), nil
}

var excelRangeStart = regexp.MustCompile(`^([A-Z]+)(\d*)`)

// moveExcelRange moves the first row of a range down, A4:D7 by 2 is A6:D7.
func moveExcelRange(cells string, rows int) string {
	start := excelRangeStart.FindStringSubmatch(cells)
	if start == nil || rows <= 0 {
		return cells
	}
	row, _ := strconv.Atoi(start[2]) //nolint:errcheck // digits, or nothing for row 1
	return fmt.Sprintf("%s%d%s", start[1], max(row, 1)+rows, cells[len(start[0]):])
}

func excelCall(file, sheet, cells string, params ...string) string {
	if sheet = strings.TrimSpace(sheet); sheet != "" {
		params = append(params, fmt.Sprintf("sheet = '%s'", escapeSQLString(sheet)))
	}
	if cells != "" {
		params = append(params, fmt.Sprintf("range = '%s'", escapeSQLString(cells)))
	}
	return fmt.Sprintf("read_xlsx('%s', %s)", escapeSQLString(file), strings.Join(params, ", "))
}

// excelRangeBelow returns the range of the table that starts below the first
// skip rows, with an open end. read_xlsx has no option to skip rows, and a range
// needs its columns: over all 16384 of a sheet it does not finish. The table
// starts at the first row with a value, and that row sets the columns. These are
// the rules of read_xlsx for a sheet without a range.
func excelRangeBelow(ctx context.Context, db *sql.DB, file, sheet string, skip int) (string, error) {
	first, last, row := 0, 0, 0
	for _, lastColumn := range []string{"IV", "XFD"} { // 256 columns, then all of a sheet
		cells := fmt.Sprintf("A%d:%s", skip+1, lastColumn)
		if row > 0 {
			cells = fmt.Sprintf("A%d:%s%d", row, lastColumn, row)
		}
		query := fmt.Sprintf("SELECT * FROM %s LIMIT %d", excelCall(file, sheet, cells, "header = false", "all_varchar = true"), maxBlankRows) //nolint:gosec // G201: the strings are SQL-escaped
		found, from, to, names, err := firstFilledRow(ctx, db, query)
		if err != nil {
			return "", err
		}
		if found < 0 {
			return "", fmt.Errorf("no row with a value after row %d in the next %d rows of %s; set skipRows to the number of rows above the header", skip, maxBlankRows, file)
		}
		if row == 0 {
			row = skip + 1 + found
		}
		first, last = from, to
		if to < len(names)-1 {
			break
		}
	}
	return fmt.Sprintf("%s%d:%s", excelColumn(first), row, excelColumn(last)), nil
}

// maxBlankRows is how far the search for the next row with a value goes.
const maxBlankRows = 1000

// firstFilledRow returns the index of the first row with a value, the indexes of
// its first and last value, and the column names. The index is -1 when
// there is none.
func firstFilledRow(ctx context.Context, db *sql.DB, query string) (row, first, last int, names []string, err error) {
	rows, err := db.QueryContext(ctx, query) // codeql[go/sql-injection] the strings are SQL-escaped; reads a file the developer names on a local session
	if err != nil {
		return 0, 0, 0, nil, err
	}
	defer rows.Close()
	names, err = rows.Columns()
	if err != nil {
		return 0, 0, 0, nil, err
	}
	cells := make([]sql.NullString, len(names))
	ptrs := make([]any, len(names))
	for i := range cells {
		ptrs[i] = &cells[i]
	}
	for ; rows.Next(); row++ {
		if err := rows.Scan(ptrs...); err != nil {
			return 0, 0, 0, nil, err
		}
		first, last = -1, -1
		for i, c := range cells {
			if c.Valid {
				last = i
				if first < 0 {
					first = i
				}
			}
		}
		if first >= 0 {
			return row, first, last, names, nil
		}
	}
	return -1, 0, 0, names, rows.Err()
}

// excelColumn returns the letters of a column, 0 is A.
func excelColumn(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}
