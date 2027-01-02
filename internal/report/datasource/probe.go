package datasource

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

// ProbeRequest describes a not-yet-registered data source to introspect.
type ProbeRequest struct {
	// SpecJSON is the DataSource spec object, e.g. {"type":"csv","path":"data.csv"}.
	SpecJSON json.RawMessage
	// BaseDir resolves relative file paths in the spec (typically the directory
	// of the manifest that will eventually hold the DataSource).
	BaseDir string
	// Docs are sibling documents used to resolve ConnectionSecret references for
	// database sources. May be nil for file sources.
	Docs []config.Document
	// Sheet optionally overrides the Excel sheet to read.
	Sheet string
	// Limit caps the number of sample rows returned (default 100 when <= 0).
	Limit int
}

// ProbeColumn is a single introspected column with its DuckDB type.
type ProbeColumn struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// DetectedCSV reports CSV options auto-detected by DuckDB's sniff_csv, so the
// wizard can pre-fill the delimiter/header/skip fields.
type DetectedCSV struct {
	Delimiter string `json:"delimiter,omitempty"`
	HasHeader *bool  `json:"hasHeader,omitempty"`
	SkipRows  *int   `json:"skipRows,omitempty"`
}

// ProbeResult is the introspection of a draft data source.
type ProbeResult struct {
	Columns     []ProbeColumn    `json:"columns"`
	Sheets      []string         `json:"sheets,omitempty"`
	SampleRows  []map[string]any `json:"sampleRows"`
	Truncated   bool             `json:"truncated"`
	DetectedCSV *DetectedCSV     `json:"detectedCsv,omitempty"`
	// Values has the different values of each text, whole number and boolean
	// column with few of them, over all rows. An author picks a scenario by
	// them. Only for files, because a database would run its query again.
	Values map[string][]string `json:"values,omitempty"`
}

// Probe introspects a draft data source described by req, returning its columns
// (with types), a sample of rows, and source-specific extras (Excel sheet names,
// detected CSV options). It is read-only: it builds the same source SELECT the
// engine would use and wraps it, never creating views or mutating the session.
// The caller owns the session lifecycle (the daemon and lsp-helper each pass a
// fresh ephemeral session so introspection never pollutes the shared session).
func Probe(ctx context.Context, session *duckdb.Session, req ProbeRequest) (*ProbeResult, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}

	spec, err := parseProbeSpec(req.SpecJSON)
	if err != nil {
		return nil, err
	}
	spec.Name = "_probe"
	spec.BaseDir = req.BaseDir
	if req.Sheet != "" {
		spec.Sheet = req.Sheet
	}

	if spec.Type == sourceTypeInline {
		return nil, fmt.Errorf("inline sources cannot be introspected")
	}
	if spec.Type == sourceTypeGateway {
		return probeGatewaySource(ctx, session, spec, req.BaseDir, limit)
	}

	result := &ProbeResult{
		Columns:    []ProbeColumn{},
		SampleRows: []map[string]any{},
	}

	// Excel sheet names are read directly from the workbook zip (the excel
	// extension exposes no sheet-listing function).
	if spec.Type == sourceTypeExcel {
		if path, ok := localFilePath(spec); ok {
			if sheets, err := sheetNames(path); err == nil {
				result.Sheets = sheets
			}
		}
	}

	db := session.DB()

	if ext := extensionForSource(spec.Type); ext != "" {
		if err := session.InstallAndLoadExtensions(ctx, []string{ext}); err != nil {
			return nil, fmt.Errorf("load %s extension: %w", ext, err)
		}
	}

	// Database sources need credentials + an ATTACH before the source query runs.
	if attachName, attachSQL := buildAttachSQL(spec); attachSQL != "" {
		if _, _, err := LoadSecrets(ctx, db, req.Docs); err != nil {
			return nil, fmt.Errorf("load secrets: %w", err)
		}
		if _, err := db.ExecContext(ctx, attachSQL); err != nil { // codeql[go/sql-injection] ATTACH string is SQL-escaped; connects to the developer's own DB on a local ephemeral session
			return nil, fmt.Errorf("attach %s: %w", attachName, err)
		}
	}

	base, err := buildViewSourceSQL(ctx, db, spec)
	if err != nil {
		return nil, explainCSVError(err)
	}

	cols, rows, truncated, err := sampleAndDescribe(ctx, db, base, limit)
	if err != nil {
		return nil, err
	}
	result.Columns = cols
	result.SampleRows = rows
	result.Truncated = truncated
	if spec.Path != "" && !pathutil.IsURL(spec.Path) {
		result.Values = fewValues(ctx, db, base, cols)
	}

	if spec.Type == sourceTypeCSV {
		if path, ok := localFilePath(spec); ok {
			delimiter, _, _ := csvDelimiter(ctx, db, spec) //nolint:errcheck // the source was read above
			result.DetectedCSV = sniffCSV(ctx, db, path, delimiter)
		}
	}

	return result, nil
}

// parseProbeSpec parses a bare spec object (no manifest envelope) into a sourceSpec.
func parseProbeSpec(specJSON json.RawMessage) (sourceSpec, error) {
	if len(specJSON) == 0 {
		return sourceSpec{}, fmt.Errorf("spec is required")
	}
	wrapped := append([]byte(`{"spec":`), specJSON...)
	wrapped = append(wrapped, '}')
	return parseSpec(wrapped)
}

// sampleAndDescribe runs the source SELECT once with LIMIT n+1, deriving the
// typed columns from the result schema and scanning up to limit sample rows.
func sampleAndDescribe(ctx context.Context, db *sql.DB, base string, limit int) (cols []ProbeColumn, sample []map[string]any, truncated bool, err error) {
	query := fmt.Sprintf("SELECT * FROM (%s) AS _probe LIMIT %d", base, limit+1) //nolint:gosec // G201: base comes from buildViewSourceSQL (internal, escaped), not user free-text
	rows, err := db.QueryContext(ctx, query)                                     // codeql[go/sql-injection] source SELECT is built from an escaped, developer-supplied spec on a local ephemeral session
	if err != nil {
		return nil, nil, false, fmt.Errorf("introspect source: %w", explainCSVError(err))
	}
	defer rows.Close()

	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, false, fmt.Errorf("column types: %w", err)
	}
	cols = make([]ProbeColumn, len(colTypes))
	for i, ct := range colTypes {
		cols[i] = ProbeColumn{Name: ct.Name(), Type: ct.DatabaseTypeName()}
	}

	sample = []map[string]any{}
	values := make([]any, len(colTypes))
	ptrs := make([]any, len(colTypes))
	for i := range values {
		ptrs[i] = &values[i]
	}
	count := 0
	for rows.Next() {
		count++
		if count > limit {
			break
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, false, fmt.Errorf("scan row: %w", err)
		}
		row := make(map[string]any, len(cols))
		for i, c := range cols {
			row[c.Name] = normalizeValue(values[i], c.Type)
		}
		sample = append(sample, row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, false, fmt.Errorf("read rows: %w", err)
	}
	return cols, sample, count > limit, nil
}

const (
	maxFewValues   = 20
	fewValuesLimit = 10 * time.Second
)

// ViewColumns returns the columns of a source that has its view on the session.
func ViewColumns(ctx context.Context, db *sql.DB, name string) ([]ProbeColumn, error) {
	cols, _, _, err := sampleAndDescribe(ctx, db, "SELECT * FROM "+quoteIdent(name), 1)
	return cols, err
}

// ViewValues returns the different values of a column when there are few of them.
func ViewValues(ctx context.Context, db *sql.DB, name, column string) []string {
	return fewValues(ctx, db, "SELECT * FROM "+quoteIdent(name), []ProbeColumn{{Name: column, Type: "VARCHAR"}})[column]
}

// fewValues returns the values of the columns with at most maxFewValues of them.
// Best-effort: a file that is too large or has a bad cell gives none.
func fewValues(ctx context.Context, db *sql.DB, base string, cols []ProbeColumn) map[string][]string {
	ctx, cancel := context.WithTimeout(ctx, fewValuesLimit)
	defer cancel()

	read := func(names []string, format string, values any) error {
		if len(names) == 0 {
			return sql.ErrNoRows
		}
		exprs := make([]string, len(names))
		for i, name := range names {
			exprs[i] = fmt.Sprintf(format, quoteIdent(name))
		}
		query := fmt.Sprintf("SELECT to_json([%s])::VARCHAR FROM (%s) AS _probe", strings.Join(exprs, ", "), base) //nolint:gosec // G201: base comes from buildViewSourceSQL, and the names are quoted
		var text string
		if err := db.QueryRowContext(ctx, query).Scan(&text); err != nil { // codeql[go/sql-injection] as in sampleAndDescribe
			return err
		}
		return json.Unmarshal([]byte(text), values)
	}

	var names, few []string
	for _, c := range cols {
		if c.Type == "VARCHAR" || c.Type == "BOOLEAN" || strings.HasSuffix(c.Type, "INT") || c.Type == "INTEGER" {
			names = append(names, c.Name)
		}
	}
	// The estimate keeps the lists of the second read short.
	var counts []int
	if read(names, "approx_count_distinct(%s)", &counts) != nil {
		return nil
	}
	for i, count := range counts {
		if count > 0 && count <= 2*maxFewValues {
			few = append(few, names[i])
		}
	}
	var lists [][]string
	if read(few, "list_sort(list(DISTINCT %[1]s::VARCHAR) FILTER (%[1]s IS NOT NULL))", &lists) != nil {
		return nil
	}
	values := map[string][]string{}
	for i, list := range lists {
		if len(list) <= maxFewValues {
			values[few[i]] = list
		}
	}
	return values
}

// sniffCSV runs DuckDB's sniff_csv to surface auto-detected CSV options.
// delimiter is the one that is known from the declared columns, or "".
// Best-effort: returns nil if sniffing fails.
func sniffCSV(ctx context.Context, db *sql.DB, path, delimiter string) *DetectedCSV {
	query, args := "SELECT Delimiter, HasHeader, SkipRows FROM sniff_csv(?)", []any{path}
	if delimiter != "" {
		query, args = "SELECT Delimiter, HasHeader, SkipRows FROM sniff_csv(?, delim = ?)", []any{path, delimiter}
	}
	row := db.QueryRowContext(ctx, query, args...)
	var (
		delim    sql.NullString
		header   sql.NullBool
		skipRows sql.NullInt64
	)
	if err := row.Scan(&delim, &header, &skipRows); err != nil {
		return nil
	}
	out := &DetectedCSV{}
	if delim.Valid {
		out.Delimiter = delim.String
	}
	if header.Valid {
		h := header.Bool
		out.HasHeader = &h
	}
	if skipRows.Valid {
		s := int(skipRows.Int64)
		out.SkipRows = &s
	}
	return out
}

// localFilePath resolves the spec's path to a single local file, returning
// (path, true) only when it is a concrete local file (not a URL, glob or directory).
func localFilePath(spec sourceSpec) (string, bool) {
	path := strings.TrimSpace(spec.Path)
	if path == "" || pathutil.IsURL(path) {
		return "", false
	}
	resolved, err := pathutil.Resolve(spec.BaseDir, path)
	if err != nil || pathutil.HasGlob(resolved) {
		return "", false
	}
	info, err := os.Stat(resolved) // codeql[go/path-injection] intentional stat of a developer-selected local file path (local introspection tool)
	if err != nil || info.IsDir() {
		return "", false
	}
	return resolved, true
}

// probeGatewaySource introspects a draft gateway source from the sample the
// gateway returns for its query.
func probeGatewaySource(ctx context.Context, session *duckdb.Session, spec sourceSpec, baseDir string, limit int) (*ProbeResult, error) {
	// One row more than shown tells the caller the sample is cut off.
	base, tmpDir, cut, err := probeGateway(ctx, spec, baseDir, limit+1)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir) //nolint:errcheck // best-effort cleanup of the probe scratch dir
	cols, rows, truncated, err := sampleAndDescribe(ctx, session.DB(), base, limit)
	if err != nil {
		return nil, err
	}
	return &ProbeResult{Columns: cols, SampleRows: rows, Truncated: truncated || cut}, nil
}
