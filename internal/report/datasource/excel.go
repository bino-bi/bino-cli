package datasource

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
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
		cells := spec.Range
		if spec.SkipRows > 0 {
			if cells, err = excelRangeBelow(ctx, db, file, spec.Sheet, spec.SkipRows); err != nil {
				return "", err
			}
		}
		// By default read_xlsx stops at the first empty row and drops the rest.
		// Without that stop it returns empty rows too, so the WHERE takes them out.
		call := excelCall(file, spec.Sheet, cells, "stop_at_empty = false")
		if spec.Header != nil {
			call = excelCall(file, spec.Sheet, cells, "stop_at_empty = false", fmt.Sprintf("header = %t", *spec.Header))
		}
		parts[i] = "SELECT * FROM " + call + " WHERE concat_ws('|', '', *COLUMNS(*)) <> ''"
	}
	// In one SELECT the sample is taken before the WHERE, so it gets its own.
	return "SELECT * FROM (" + strings.Join(parts, " UNION ALL ") + ")", nil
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
	const maxBlank = 1000
	first, last, row := 0, 0, 0
	for _, lastColumn := range []string{"IV", "XFD"} { // 256 columns, then all of a sheet
		cells := fmt.Sprintf("A%d:%s", skip+1, lastColumn)
		if row > 0 {
			cells = fmt.Sprintf("A%d:%s%d", row, lastColumn, row)
		}
		query := fmt.Sprintf("SELECT * FROM %s LIMIT %d", excelCall(file, sheet, cells, "header = false", "all_varchar = true"), maxBlank) //nolint:gosec // G201: the strings are SQL-escaped
		found, from, to, width, err := firstFilledRow(ctx, db, query)
		if err != nil {
			return "", fmt.Errorf("skipRows: %w", err)
		}
		if found < 0 {
			return "", fmt.Errorf("skipRows: no row with a value after row %d in the next %d rows of %s; set skipRows to the number of rows above the header", skip, maxBlank, file)
		}
		if row == 0 {
			row = skip + 1 + found
		}
		first, last = from, to
		if to < width-1 {
			break
		}
	}
	return fmt.Sprintf("%s%d:%s", excelColumn(first), row, excelColumn(last)), nil
}

// firstFilledRow returns the index of the first row with a value, the indexes of
// its first and last value, and the number of columns. The index is -1 when
// there is none.
func firstFilledRow(ctx context.Context, db *sql.DB, query string) (row, first, last, width int, err error) {
	rows, err := db.QueryContext(ctx, query) // codeql[go/sql-injection] the strings are SQL-escaped; reads a file the developer names on a local session
	if err != nil {
		return 0, 0, 0, 0, err
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return 0, 0, 0, 0, err
	}
	cells := make([]sql.NullString, len(names))
	ptrs := make([]any, len(names))
	for i := range cells {
		ptrs[i] = &cells[i]
	}
	for ; rows.Next(); row++ {
		if err := rows.Scan(ptrs...); err != nil {
			return 0, 0, 0, 0, err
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
			return row, first, last, len(names), nil
		}
	}
	return -1, 0, 0, len(names), rows.Err()
}

// excelColumn returns the letters of a column, 0 is A.
func excelColumn(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}
