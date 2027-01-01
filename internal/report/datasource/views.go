// Package datasource provides data collection from various sources (files, S3, databases).
package datasource

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bmatcuk/doublestar/v4"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/runtimecfg"
	"bino.bi/bino/pkg/duckdb"
)

// ViewsOptions configures view registration behavior.
type ViewsOptions struct {
	// TempDir is the directory for temporary files (e.g., inline CSV files).
	// If empty, inline sources will be skipped.
	TempDir string

	// GatewayLookupOnly never sends a gateway query: a gateway source reads
	// the answer an earlier fetch left on disk, and has no view without one.
	// Editor lookups set it, so a keystroke never reaches a gateway.
	GatewayLookupOnly bool

	// GatewayAll fetches every gateway source in docs. Without it a gateway
	// source is fetched only when another document names it (see
	// gatewayReadBy); the others get no view and send no request.
	GatewayAll bool

	// Secrets loads the secrets also when no view needs them.
	Secrets bool

	// GatewayFiles is filled with the rows files the gateway views read, so
	// a locked session can allow exactly those.
	GatewayFiles []string
}

// RegisterViews creates DuckDB views for all DataSource documents in the session.
// Each DataSource becomes a view named by metadata.name, so subsequent queries
// can simply `SELECT * FROM <name>`.
//
// Inline sources are materialized as CSV files in opts.TempDir and registered
// as views using read_csv_auto(). If opts is nil or TempDir is empty, inline
// sources are skipped.
//
// This function:
//   - Installs required extensions (postgres, mysql) based on source types
//   - Attaches external databases (postgres, mysql) using ATTACH with appropriate secrets
//   - Creates `CREATE OR REPLACE VIEW "<name>" AS <sourceSQL>` for each DataSource
//   - Returns diagnostics for individual failures without aborting the entire operation
func RegisterViews(ctx context.Context, session *duckdb.Session, docs []config.Document, opts *ViewsOptions) ([]Diagnostic, error) { //nolint:gocognit // grandfathered complexity - refactor before extending
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var (
		diags        []Diagnostic
		extensions   = map[string]struct{}{}
		views        []viewDef
		inlineViews  []inlineViewDef
		gatewayViews []gatewayViewDef
	)
	fail := func(name, stage string, err error) {
		diags = append(diags, diagnostic(name, stage, errors.Join(err, dropView(ctx, session, name))))
	}

	// Determine if we can handle inline sources
	tempDir := ""
	if opts != nil {
		tempDir = opts.TempDir
	}

	// Collect all DataSource documents and determine required extensions
	for _, doc := range docs {
		if doc.Kind != "DataSource" {
			continue
		}

		spec, err := parseSpec(doc.Raw)
		if err != nil {
			fail(doc.Name, "spec", err)
			continue
		}

		baseDir := filepath.Dir(doc.File)
		spec.Name = doc.Name
		spec.BaseDir = baseDir

		// Handle inline sources separately
		if spec.Type == sourceTypeInline {
			// Skip inline sources if no tempDir is provided
			if tempDir == "" {
				continue
			}
			payload, err := spec.inlinePayload()
			if err != nil {
				fail(doc.Name, "inline", err)
				continue
			}
			inlineViews = append(inlineViews, inlineViewDef{
				name:    doc.Name,
				payload: payload,
			})
			continue
		}

		if spec.Type == sourceTypeGateway {
			gatewayViews = append(gatewayViews, gatewayViewDef{spec: spec, file: doc.File})
			continue
		}

		// Track required extensions
		if ext := extensionForSource(spec.Type); ext != "" {
			extensions[ext] = struct{}{}
		}

		views = append(views, viewDef{
			name: doc.Name,
			spec: spec,
		})
	}

	if session != nil && opts != nil && opts.GatewayLookupOnly {
		// A lookup session registers all its sources at once, so a source
		// that is gone or no longer a gateway loses its record here.
		b := bindingsOf(session)
		b.mu.Lock()
		b.views = map[string]*gatewayBinding{}
		b.mu.Unlock()
	}
	if len(gatewayViews) > 0 {
		fetch := opts == nil || !opts.GatewayLookupOnly
		if fetch && (opts == nil || !opts.GatewayAll) {
			read := gatewayReadBy(docs)
			kept := gatewayViews[:0]
			for _, d := range gatewayViews {
				if read(d.spec.Name) {
					kept = append(kept, d)
				}
			}
			gatewayViews = kept
		}
		files, err := createGatewayViews(ctx, session, gatewayViews, fetch)
		if opts != nil {
			opts.GatewayFiles = append(opts.GatewayFiles, files...)
		}
		if err != nil {
			return diags, err
		}
	}

	if len(views) == 0 && len(inlineViews) == 0 && (opts == nil || !opts.Secrets) {
		return diags, nil
	}

	// Install required extensions
	if len(extensions) > 0 {
		requested := make([]string, 0, len(extensions))
		for name := range extensions {
			requested = append(requested, name)
		}
		sort.Strings(requested)
		if err := session.InstallAndLoadExtensions(ctx, requested); err != nil {
			return diags, err
		}
	}

	db := session.DB()

	// Load secrets from ConnectionSecret documents before attaching databases
	secretExts, secretDiags, err := LoadSecrets(ctx, db, docs)
	if err != nil {
		return append(diags, secretDiags...), err
	}
	diags = append(diags, secretDiags...)

	// Install extensions required by secrets (if any weren't already loaded)
	if len(secretExts) > 0 {
		var standardExts, communityExts []string
		for _, ext := range secretExts {
			if _, loaded := extensions[ext]; !loaded {
				if IsCommunityExtension(ext) {
					communityExts = append(communityExts, ext)
				} else {
					standardExts = append(standardExts, ext)
				}
			}
		}
		if len(standardExts) > 0 {
			if err := session.InstallAndLoadExtensions(ctx, standardExts); err != nil {
				return diags, err
			}
		}
		if len(communityExts) > 0 {
			if err := session.InstallAndLoadCommunityExtensions(ctx, communityExts); err != nil {
				return diags, err
			}
		}
	}

	// Attach external databases (postgres, mysql) before creating views
	attached := views[:0]
	for _, v := range views {
		if err := ctx.Err(); err != nil {
			return diags, err
		}

		attachName, attachSQL := buildAttachSQL(v.spec)
		if attachSQL != "" {
			if err := attachDatabase(ctx, session, v.name, attachName, attachSQL, attachKey(attachSQL, v.spec.Connection.Secret, docs)); err != nil {
				fail(v.name, "datasource", err)
				continue
			}
		}
		attached = append(attached, v)
	}

	// Create views for each DataSource
	for _, v := range attached {
		if err := ctx.Err(); err != nil {
			return diags, err
		}

		if err := createView(ctx, db, session, v); err != nil {
			fail(v.name, "create view", err)
			continue
		}
	}

	// Create views for inline DataSources
	for _, iv := range inlineViews {
		if err := ctx.Err(); err != nil {
			return diags, err
		}

		if err := createInlineView(ctx, db, session, iv, tempDir); err != nil {
			fail(iv.name, "create view", err)
			continue
		}
	}

	return diags, nil
}

// dropView drops the view that an earlier call on the session made for a
// DataSource. A DataSet would read its old rows.
func dropView(ctx context.Context, session *duckdb.Session, name string) error {
	_, err := session.DB().ExecContext(ctx, "DROP VIEW IF EXISTS "+quoteIdentifier(name))
	return err
}

// Unregister drops the views and secrets that RegisterViews made for docs. The
// next run on a long-lived session then has no old rows or credentials to read.
func Unregister(ctx context.Context, session *duckdb.Session, docs []config.Document) error {
	for _, doc := range docs {
		var err error
		switch doc.Kind {
		case "DataSource":
			err = dropView(ctx, session, doc.Name)
		case "ConnectionSecret":
			_, err = session.DB().ExecContext(ctx, "DROP TEMPORARY SECRET IF EXISTS "+quoteIdentifier(doc.Name))
		}
		if err != nil {
			return fmt.Errorf("drop %s %s: %w", doc.Kind, doc.Name, err)
		}
	}
	return nil
}

// attachKey identifies a database that attachSQL attaches with the
// ConnectionSecret secret of docs. It has only a hash of the credentials.
func attachKey(attachSQL, secret string, docs []config.Document) string {
	key := attachSQL
	for _, doc := range docs {
		if doc.Kind != "ConnectionSecret" || !strings.EqualFold(doc.Name, strings.TrimSpace(secret)) {
			continue
		}
		spec, err := parseSecretSpec(doc.Raw)
		if err != nil {
			continue // LoadSecrets reports it
		}
		if stmt, err := buildCreateSecret(doc.Name, spec); err == nil {
			key = fmt.Sprintf("%s\n%x", attachSQL, sha256.Sum256([]byte(stmt)))
		}
	}
	return key
}

// attachDatabase attaches the database of the DataSource source under name, in
// place of one that an earlier call attached there with another key.
func attachDatabase(ctx context.Context, session *duckdb.Session, source, name, attachSQL, key string) error {
	if session.IsDBAttached(name, key) {
		return nil
	}
	session.MarkDBAttached(name, "") // the old one is gone, also when the new one fails
	db := session.DB()
	if _, err := db.ExecContext(ctx, "DETACH DATABASE IF EXISTS "+quoteIdentifier(name)); err != nil {
		return err
	}

	session.LogQuery(attachSQL)
	attachStart := time.Now()
	_, execErr := db.ExecContext(ctx, attachSQL)
	attachDuration := time.Since(attachStart)

	// Emit query execution metadata for ATTACH statement
	meta := duckdb.QueryExecMeta{
		Query:      attachSQL,
		QueryType:  "attach",
		Datasource: source,
		StartTime:  attachStart,
		DurationMs: attachDuration.Milliseconds(),
		RowCount:   0,
	}
	if execErr != nil {
		meta.Error = execErr.Error()
	}
	session.LogQueryExec(meta)

	if execErr != nil {
		return execErr
	}
	session.MarkDBAttached(name, key)
	return nil
}

// viewDef holds the information needed to create a DuckDB view.
type viewDef struct {
	name string
	spec sourceSpec
}

// gatewayViewDef is a gateway DataSource and the manifest it came from.
type gatewayViewDef struct {
	spec sourceSpec
	file string
}

// gatewayBinding is what a gateway view on a session reads.
type gatewayBinding struct {
	spec sourceSpec
	g    gatewaySource
	rows string // rows file name of the answer, "" when the view has none
	file string // rows file path of the answer
}

// gatewayBindings are the gateway views of one session, by view name.
type gatewayBindings struct {
	mu    sync.Mutex
	views map[string]*gatewayBinding
}

type gatewayBindingsKey struct{}

func bindingsOf(session *duckdb.Session) *gatewayBindings {
	b, _ := session.Attachment(gatewayBindingsKey{}, func() any { //nolint:errcheck // always this type
		return &gatewayBindings{views: map[string]*gatewayBinding{}}
	}).(*gatewayBindings)
	return b
}

// createGatewayViews creates a view over the fetched answer of each gateway
// source. A failed fetch fails the whole registration: a report must not be
// rendered without, or from part of, a gateway's answer.
func createGatewayViews(ctx context.Context, session *duckdb.Session, defs []gatewayViewDef, fetch bool) ([]string, error) {
	b := bindingsOf(session)
	b.mu.Lock()
	defer b.mu.Unlock()
	var files []string
	for _, d := range defs {
		if err := ctx.Err(); err != nil {
			return files, err
		}
		g := resolveGatewaySource(d.spec, d.file)
		if !fetch {
			b.views[d.spec.Name] = &gatewayBinding{spec: d.spec, g: g}
		}
		if cur := b.views[d.spec.Name]; fetch && heldOnly(ctx) && cur != nil && cur.rows != "" && cur.g.key == g.key && fileExists(cur.file) {
			// The view already reads this query; only the owner of refetching moves it.
			files = appendRowsFile(files, cur.file)
			continue
		}
		viewSQL, meta, err := gatewayView(ctx, session, d.spec, g, fetch)
		if err != nil {
			if !fetch {
				continue
			}
			return files, err
		}
		if viewSQL == "" {
			continue
		}
		files = appendRowsFile(files, g.rowsPath(meta))
		if execErr := execGatewayView(ctx, session, d.spec.Name, viewSQL); execErr != nil {
			if fetch {
				return files, fmt.Errorf("DataSource %s: create view: %w", d.spec.Name, execErr)
			}
			continue
		}
		b.views[d.spec.Name] = &gatewayBinding{spec: d.spec, g: g, rows: meta.Rows, file: g.rowsPath(meta)}
	}
	return files, nil
}

func appendRowsFile(files []string, rowsFile string) []string {
	files = append(files, filepath.ToSlash(rowsFile))
	// DuckDB compares the path as written; a symlinked dir (macOS /tmp) can appear either way.
	if resolved, err := filepath.EvalSymlinks(rowsFile); err == nil && filepath.ToSlash(resolved) != filepath.ToSlash(rowsFile) {
		files = append(files, filepath.ToSlash(resolved))
	}
	return files
}

func execGatewayView(ctx context.Context, session *duckdb.Session, name, viewSQL string) error {
	session.LogQuery(viewSQL)
	start := time.Now()
	_, execErr := session.DB().ExecContext(ctx, viewSQL)
	meta := duckdb.QueryExecMeta{
		Query:      viewSQL,
		QueryType:  "create_view",
		Datasource: name,
		StartTime:  start,
		DurationMs: time.Since(start).Milliseconds(),
	}
	if execErr != nil {
		meta.Error = execErr.Error()
	}
	session.LogQueryExec(meta)
	return execErr
}

// SyncGatewayViews moves the gateway views of a lookup session to the
// answer on disk now. Call it before a query on a long-lived session: a
// fetch elsewhere may have committed a new answer and pruned the old rows.
// It reads only the small metadata files and never fetches.
func SyncGatewayViews(ctx context.Context, session *duckdb.Session) {
	if session == nil {
		return
	}
	b := bindingsOf(session)
	b.mu.Lock()
	defer b.mu.Unlock()
	for name, v := range b.views {
		meta, ok := readGatewayMeta(v.g)
		if ok && meta.Rows == v.rows && fileExists(v.g.rowsPath(meta)) {
			continue
		}
		viewSQL, meta, err := gatewayView(ctx, session, v.spec, v.g, false)
		if err != nil || viewSQL == "" {
			if v.rows != "" {
				if _, err := session.DB().ExecContext(ctx, "DROP VIEW IF EXISTS "+quoteIdentifier(name)); err == nil {
					v.rows, v.file = "", ""
				}
			}
			continue
		}
		if execGatewayView(ctx, session, name, viewSQL) == nil {
			v.rows, v.file = meta.Rows, v.g.rowsPath(meta)
		}
	}
}

// DataSetTexts returns the SQL a DataSet runs, with $file queries and PRQL
// resolved. The dataset package sets it; while it is nil every gateway
// source counts as read.
var DataSetTexts func(doc config.Document) ([]string, error)

// gatewayReadBy reports whether a gateway source is read: a DataSet runs SQL
// that names it, or another document has a string that names it (a component
// binding $name). An inline source has a generated name, which is in the
// DataSet that holds it. When a DataSet cannot be compiled it answers yes for
// every source, so a source is never left without a view it needs. A name that
// merely appears in some text fetches one source too many. When its gateway
// does not answer, the run fails.
func gatewayReadBy(docs []config.Document) func(name string) bool {
	all := func(string) bool { return true }
	var texts []string
	for _, d := range docs {
		if d.Kind == "DataSource" {
			continue
		}
		var v any
		if err := json.Unmarshal(d.Raw, &v); err != nil {
			return all
		}
		texts = appendStrings(texts, v)
		if d.Kind == "DataSet" {
			if DataSetTexts == nil {
				return all
			}
			queries, err := DataSetTexts(d)
			if err != nil {
				return all
			}
			texts = append(texts, queries...)
		}
	}
	return func(name string) bool { return namedIn(texts, name) }
}

func namedIn(texts []string, name string) bool {
	re := regexp.MustCompile(`(?i)(^|[^A-Za-z0-9_])` + regexp.QuoteMeta(name) + `($|[^A-Za-z0-9_])`)
	return slices.ContainsFunc(texts, re.MatchString)
}

// appendStrings appends every string value in a decoded JSON document.
func appendStrings(out []string, v any) []string {
	switch x := v.(type) {
	case string:
		out = append(out, x)
	case []any:
		for _, e := range x {
			out = appendStrings(out, e)
		}
	case map[string]any:
		for _, e := range x {
			out = appendStrings(out, e)
		}
	}
	return out
}

// inlineViewDef holds the information needed to create a DuckDB view from inline data.
type inlineViewDef struct {
	name    string
	payload json.RawMessage
}

// createInlineView creates a DuckDB view from inline data by writing to a temp CSV file.
func createInlineView(ctx context.Context, db *sql.DB, session *duckdb.Session, iv inlineViewDef, tempDir string) error {
	viewSQL, err := buildInlineViewSQL(iv.name, tempDir, iv.payload)
	if err != nil {
		return err
	}

	session.LogQuery(viewSQL)
	viewStart := time.Now()
	_, execErr := db.ExecContext(ctx, viewSQL)
	viewDuration := time.Since(viewStart)

	// Emit query execution metadata for CREATE VIEW statement
	meta := duckdb.QueryExecMeta{
		Query:      viewSQL,
		QueryType:  "create_view",
		Datasource: iv.name,
		StartTime:  viewStart,
		DurationMs: viewDuration.Milliseconds(),
		RowCount:   0,
	}
	if execErr != nil {
		meta.Error = execErr.Error()
	}
	session.LogQueryExec(meta)

	if execErr != nil {
		return fmt.Errorf("execute CREATE VIEW: %w", execErr)
	}

	return nil
}

// createView executes CREATE OR REPLACE VIEW for a single DataSource.
func createView(ctx context.Context, db *sql.DB, session *duckdb.Session, v viewDef) error {
	sourceSQL, err := buildViewSourceSQL(ctx, db, v.spec)
	if err != nil {
		return explainCSVError(err)
	}

	// Append USING SAMPLE clause if configured
	sampleClause, err := buildSampleClause(v.spec.Sample)
	if err != nil {
		return fmt.Errorf("datasource %q: %w", v.name, err)
	}
	sourceSQL += sampleClause

	// Use quoted identifier for the view name to handle special characters
	viewSQL := fmt.Sprintf("CREATE OR REPLACE VIEW %q AS %s", v.name, sourceSQL)

	session.LogQuery(viewSQL)
	viewStart := time.Now()
	_, execErr := db.ExecContext(ctx, viewSQL)
	viewDuration := time.Since(viewStart)

	// Emit query execution metadata for CREATE VIEW statement
	meta := duckdb.QueryExecMeta{
		Query:      viewSQL,
		QueryType:  "create_view",
		Datasource: v.name,
		StartTime:  viewStart,
		DurationMs: viewDuration.Milliseconds(),
		RowCount:   0,
	}
	if execErr != nil {
		meta.Error = execErr.Error()
	}
	session.LogQueryExec(meta)

	if execErr != nil {
		return fmt.Errorf("execute CREATE VIEW: %w", explainCSVError(execErr))
	}

	return nil
}

// buildViewSourceSQL builds the source SELECT query for a DataSource.
// This is the query that becomes the view definition.
// Note: inline sources are not supported here - they are handled separately.
func buildViewSourceSQL(ctx context.Context, db *sql.DB, spec sourceSpec) (string, error) {
	switch spec.Type {
	case sourceTypeExcel:
		return buildExcelSourceSQL(ctx, db, spec)
	case sourceTypeCSV:
		delimiter, err := csvDelimiter(ctx, db, spec)
		if err != nil && len(spec.ColumnNames) == 0 {
			return "", err
		}
		if spec.Delimiter == "" {
			spec.Delimiter = delimiter
		}
		return buildCSVSourceSQL(spec)
	case sourceTypeParquet:
		return buildFileSourceSQL(spec, "read_parquet", "")
	case sourceTypePostgresQuery:
		return buildPostgresSourceSQL(spec)
	case sourceTypeMySQLQuery:
		return buildMySQLSourceSQL(spec)
	case sourceTypeInline:
		return "", fmt.Errorf("inline sources should not be registered as views")
	case sourceTypeGateway:
		return "", fmt.Errorf("gateway sources are registered from their fetched answer")
	default:
		return "", fmt.Errorf("unsupported datasource type: %s", spec.Type)
	}
}

// buildFileSourceSQL creates a query for file-based sources (csv, parquet) with
// optional extra DuckDB parameters.
func buildFileSourceSQL(spec sourceSpec, readerFn, extraParams string) (string, error) {
	files, err := sourceFiles(spec)
	if err != nil {
		return "", err
	}
	if extraParams != "" {
		extraParams = ", " + extraParams
	}
	return fmt.Sprintf("SELECT * FROM %s('%s'%s)", readerFn, escapeSQLString(files[0]), extraParams), nil
}

// sourceFiles resolves the path of a file-based source to what its reader gets:
// one path, URL or glob, or every matching file for Excel.
func sourceFiles(spec sourceSpec) ([]string, error) {
	path := strings.TrimSpace(spec.Path)
	if path == "" {
		return nil, fmt.Errorf("path is required for %s datasources", spec.Type)
	}

	// URLs (http, https, s3) are passed directly to DuckDB
	if pathutil.IsURL(path) {
		return []string{path}, nil
	}

	// Resolve local path relative to the manifest file
	resolved, err := pathutil.Resolve(spec.BaseDir, path)
	if err != nil {
		return nil, err
	}

	// Check if path is a directory - auto-generate glob pattern
	info, statErr := os.Stat(resolved)
	if statErr == nil && info.IsDir() {
		resolved = filepath.ToSlash(filepath.Join(resolved, defaultGlobForType(spec.Type)))
	}

	// Handle glob patterns
	if pathutil.HasGlob(resolved) {
		// read_xlsx doesn't support globs, so we need to expand
		if spec.Type == sourceTypeExcel {
			matches, err := doublestar.FilepathGlob(resolved)
			if err != nil {
				return nil, fmt.Errorf("expand glob %s: %w", resolved, err)
			}
			if len(matches) == 0 {
				return nil, fmt.Errorf("no files match pattern %s", resolved)
			}
			return matches, nil
		}
		// Other readers (csv, parquet) support globs natively
		return []string{resolved}, nil
	}

	// Check file exists
	if _, err := os.Stat(resolved); err != nil {
		return nil, err
	}

	return []string{resolved}, nil
}

// buildCSVSourceSQL creates a query for CSV datasources, using read_csv with explicit
// parameters when any CSV reader options are set, or read_csv_auto otherwise.
func buildCSVSourceSQL(spec sourceSpec) (string, error) {
	if err := checkCSVColumns(spec); err != nil {
		return "", err
	}
	params := buildCSVParams(spec)
	if params == "" {
		return buildFileSourceSQL(spec, "read_csv_auto", "")
	}
	if len(spec.Columns) == 0 || len(spec.ColumnNames) > 0 {
		return buildFileSourceSQL(spec, "read_csv", params)
	}
	// A glob can have files with another order of the columns. Without
	// union_by_name DuckDB then drops declared types.
	source, err := buildFileSourceSQL(spec, "read_csv", params+", union_by_name = true")
	if err != nil {
		return "", err
	}
	// DuckDB finds a name without regard to case and returns it as in the header.
	names := make([]string, 0, len(spec.Columns))
	for name := range spec.Columns {
		names = append(names, fmt.Sprintf("%[1]s AS %[1]s", quoteIdent(name)))
	}
	sort.Strings(names)
	return fmt.Sprintf("SELECT * RENAME (%s) FROM (%s)", strings.Join(names, ", "), source), nil
}

// csvDelimiter returns the delimiter with which the file has the declared
// columns. DuckDB goes by the rows alone, and takes the comma in a text or a
// number for the delimiter. It returns "" when DuckDB finds the columns on its
// own and when spec has no types. When no delimiter fits, the error says why the
// one of spec does not.
func csvDelimiter(ctx context.Context, db *sql.DB, spec sourceSpec) (string, error) {
	if len(spec.Columns) == 0 {
		return "", nil
	}
	declared := spec.Delimiter
	candidates := []string{"", ";", ",", "\t", "|"}
	if strings.Contains(spec.DecimalSeparator+spec.Thousands, ",") {
		candidates = []string{";", "\t", "|", "", ","}
	}
	if declared != "" {
		candidates = []string{declared}
	}
	var declaredErr error
	for _, delimiter := range candidates {
		spec.Delimiter = delimiter
		err := csvFits(ctx, db, spec)
		if err == nil {
			return delimiter, nil
		}
		if strings.HasPrefix(err.Error(), "IO Error") || strings.HasPrefix(err.Error(), "HTTP Error") {
			return "", err // there is no file to read, and a URL is slow to fail
		}
		if delimiter == declared {
			declaredErr = err
		}
	}
	return "", declaredErr
}

// csvFits returns an error when the file does not have the declared columns with
// the options of spec. DuckDB refuses a type for a name that is not in the header
// row, but of a glob it asks only that one file has the name, so each file is
// read on its own. Names from columnNames fit any file, so there the number of
// columns and the types of the first rows decide.
func csvFits(ctx context.Context, db *sql.DB, spec sourceSpec) error {
	source, err := buildCSVSourceSQL(spec)
	if err != nil {
		return err
	}
	if len(spec.ColumnNames) > 0 {
		names, err := csvNames(ctx, db, source, csvSampleRows)
		if err == nil && len(names) != len(spec.ColumnNames) {
			err = fmt.Errorf("the file has %d columns, columnNames has %d", len(names), len(spec.ColumnNames))
		}
		return err
	}
	paths, err := sourceFiles(spec)
	if err != nil {
		return err
	}
	var files sql.NullString
	if err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT string_agg(file, chr(10)) FROM glob('%s')", escapeSQLString(paths[0]))).Scan(&files); err != nil { //nolint:gosec // G201: path is SQL-string-escaped
		return err
	}
	if !strings.Contains(files.String, "\n") {
		return csvFileFits(ctx, db, spec)
	}
	for file := range strings.SplitSeq(files.String, "\n") {
		spec.Path = file
		if err := csvFileFits(ctx, db, spec); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}

// csvFileFits is csvFits for one file with a header row. It also refuses a name
// that can be two columns of the file.
func csvFileFits(ctx context.Context, db *sql.DB, spec sourceSpec) error {
	source, err := buildCSVSourceSQL(spec)
	if err != nil {
		return err
	}
	names, err := csvNames(ctx, db, source, 0)
	if err != nil {
		return err
	}
	for column := range spec.Columns {
		// For a header row AC1;ac1 the names are AC1 and ac1_1.
		if !slices.ContainsFunc(names, func(name string) bool {
			return strings.HasPrefix(strings.ToLower(name), strings.ToLower(column)+"_")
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

// csvNames returns the column names of source after it has read limit rows.
func csvNames(ctx context.Context, db *sql.DB, source string, limit int) ([]string, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("%s LIMIT %d", source, limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	for rows.Next() { //nolint:revive // only the error counts
	}
	return names, rows.Err()
}

// checkCSVColumns refuses types without names for a file declared to have no
// header row: spec.columns is a map, so it does not know the order. Types with
// names need a declared header: DuckDB takes the first row of a file with only
// text for a header, and one of numbers for data.
func checkCSVColumns(spec sourceSpec) error {
	if len(spec.Columns) == 0 {
		return nil
	}
	if len(spec.ColumnNames) > 0 && spec.Header == nil {
		return errors.New("columnNames with columns needs header: write header: false when the file has no header row, or header: true when columnNames replaces the names in its header row")
	}
	if len(spec.ColumnNames) == 0 && spec.Header != nil && !*spec.Header {
		return errors.New("header: false with columns needs columnNames: columnNames has the names in the order of the file, columns has their types")
	}
	return nil
}

// explainCSVError adds what DuckDB does not know: where the names in
// spec.columns come from, and that the delimiter can be the reason.
func explainCSVError(err error) error {
	switch {
	case err == nil:
		return nil
	case strings.Contains(err.Error(), "COLUMN_TYPES error"):
		return fmt.Errorf("columns names a column the file does not have (the names come from the header row or from columnNames; a file without a header row needs header: false and columnNames; with the wrong delimiter the names are not found either, then set delimiter): %w", err)
	case strings.Contains(err.Error(), "Duplicate named argument"):
		return fmt.Errorf("columns has a name twice, upper and lower case do not count (a file with the columns AC1 and ac1 has the names AC1 and ac1_1): %w", err)
	case strings.Contains(err.Error(), "detect the CSV Header"):
		return fmt.Errorf("the file has fewer columns than columnNames (when the rows are not split at the right character, set delimiter): %w", err)
	default:
		return err
	}
}

// buildCSVParams builds the DuckDB parameter string from CSV reader options on the spec.
// Returns an empty string if no CSV options are set.
func buildCSVParams(spec sourceSpec) string {
	var parts []string

	if spec.Delimiter != "" {
		parts = append(parts, fmt.Sprintf("delim = '%s'", escapeSQLString(spec.Delimiter)))
	}
	switch {
	case spec.Header != nil:
		parts = append(parts, fmt.Sprintf("header = %t", *spec.Header))
	case len(spec.Columns) > 0 && len(spec.ColumnNames) == 0:
		// The names can only be from a header row. DuckDB takes one of numbers
		// (2024;2025) for data when it has to guess.
		parts = append(parts, "header = true")
	}
	if spec.SkipRows > 0 {
		parts = append(parts, fmt.Sprintf("skip = %d", spec.SkipRows))
	}
	if spec.Thousands != "" {
		parts = append(parts, fmt.Sprintf("thousands = '%s'", escapeSQLString(spec.Thousands)))
	}
	if spec.DecimalSeparator != "" {
		parts = append(parts, fmt.Sprintf("decimal_separator = '%s'", escapeSQLString(spec.DecimalSeparator)))
	}
	if spec.DateFormat != "" {
		parts = append(parts, fmt.Sprintf("dateformat = '%s'", escapeSQLString(spec.DateFormat)))
	}
	if len(spec.Columns) > 0 {
		// types goes by name. The columns parameter goes by position, and the
		// order of the manifest is gone here.
		parts = append(parts, fmt.Sprintf("types = %s", formatDuckDBStruct(spec.Columns)))
	}
	if len(spec.ColumnNames) > 0 {
		parts = append(parts, fmt.Sprintf("names = %s", formatDuckDBList(spec.ColumnNames)))
	}

	return strings.Join(parts, ", ")
}

// formatDuckDBStruct formats a map as a DuckDB struct literal: {'key1': 'val1', 'key2': 'val2'}.
// Keys are sorted for deterministic output.
func formatDuckDBStruct(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("'%s': '%s'", escapeSQLString(k), escapeSQLString(m[k])))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// formatDuckDBList formats a string slice as a DuckDB list literal: ['a', 'b', 'c'].
func formatDuckDBList(items []string) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, fmt.Sprintf("'%s'", escapeSQLString(item)))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// buildPostgresSourceSQL creates a query for postgres_query datasources.
// According to DuckDB documentation, postgres_query takes (attached_database, query).
// The database must be attached first using ATTACH with TYPE postgres.
func buildPostgresSourceSQL(spec sourceSpec) (string, error) {
	if spec.Connection == nil {
		return "", fmt.Errorf("connection settings are required")
	}
	query := strings.TrimSpace(spec.Query)
	if query == "" {
		return "", fmt.Errorf("query is required for postgres_query datasources")
	}

	// Construct the ATTACH name based on the datasource name
	attachName := postgresAttachName(spec.Name)

	return fmt.Sprintf(
		"SELECT * FROM postgres_query('%s', '%s')",
		escapeSQLString(attachName),
		escapeSQLString(query),
	), nil
}

// buildMySQLSourceSQL creates a query for mysql_query datasources.
// According to DuckDB documentation, mysql_query takes (attached_database, query).
// The database must be attached first using ATTACH with TYPE mysql.
func buildMySQLSourceSQL(spec sourceSpec) (string, error) {
	if spec.Connection == nil {
		return "", fmt.Errorf("connection settings are required")
	}
	query := strings.TrimSpace(spec.Query)
	if query == "" {
		return "", fmt.Errorf("query is required for mysql_query datasources")
	}

	// Construct the ATTACH name based on the datasource name
	attachName := mysqlAttachName(spec.Name)

	return fmt.Sprintf(
		"SELECT * FROM mysql_query('%s', '%s')",
		escapeSQLString(attachName),
		escapeSQLString(query),
	), nil
}

// buildAttachSQL returns the ATTACH statement for external database sources.
// Returns (attachName, attachSQL). If the source doesn't need ATTACH, returns ("", "").
func buildAttachSQL(spec sourceSpec) (attachName string, attachSQL string) {
	switch spec.Type {
	case sourceTypePostgresQuery:
		return buildPostgresAttachSQL(spec)
	case sourceTypeMySQLQuery:
		return buildMySQLAttachSQL(spec)
	default:
		return "", ""
	}
}

// postgresAttachName returns the name used for attaching a PostgreSQL database.
func postgresAttachName(sourceName string) string {
	return fmt.Sprintf("_pg_%s", sourceName)
}

// mysqlAttachName returns the name used for attaching a MySQL database.
func mysqlAttachName(sourceName string) string {
	return fmt.Sprintf("_mysql_%s", sourceName)
}

// buildPostgresAttachSQL builds ATTACH statement for PostgreSQL.
// Per DuckDB docs: ATTACH 'connStr' AS name (TYPE postgres, READ_ONLY, SECRET secretName)
// READ_ONLY: a report never writes to its source.
func buildPostgresAttachSQL(spec sourceSpec) (attachName string, attachSQL string) {
	if spec.Connection == nil {
		return "", ""
	}

	attachName = postgresAttachName(spec.Name)
	connStr := buildPostgresConnection(*spec.Connection)

	if secretName := strings.TrimSpace(spec.Connection.Secret); secretName != "" {
		// Use ATTACH with SECRET for authentication
		// Quote both names to handle characters like hyphens, '@', and '/'
		// (attachName embeds the DataSource's metadata.name, which may be a
		// full "@scope/name" registry identity).
		return attachName, fmt.Sprintf(
			"ATTACH '%s' AS %q (TYPE postgres, READ_ONLY, SECRET %q)",
			escapeSQLString(connStr),
			attachName,
			secretName,
		)
	}

	// Without a secret, use connection string directly
	return attachName, fmt.Sprintf(
		"ATTACH '%s' AS %q (TYPE postgres, READ_ONLY)",
		escapeSQLString(connStr),
		attachName,
	)
}

// buildMySQLAttachSQL builds ATTACH statement for MySQL.
// Per DuckDB docs: ATTACH 'connStr' AS name (TYPE mysql, READ_ONLY, SECRET secretName)
// READ_ONLY: a report never writes to its source.
func buildMySQLAttachSQL(spec sourceSpec) (attachName string, attachSQL string) {
	if spec.Connection == nil {
		return "", ""
	}

	attachName = mysqlAttachName(spec.Name)
	connStr := buildMySQLConnection(*spec.Connection)

	if secretName := strings.TrimSpace(spec.Connection.Secret); secretName != "" {
		// Use ATTACH with SECRET for authentication
		// Quote both names to handle characters like hyphens, '@', and '/'
		// (attachName embeds the DataSource's metadata.name, which may be a
		// full "@scope/name" registry identity).
		return attachName, fmt.Sprintf(
			"ATTACH '%s' AS %q (TYPE mysql, READ_ONLY, SECRET %q)",
			escapeSQLString(connStr),
			attachName,
			secretName,
		)
	}

	// Without a secret, use connection string directly
	return attachName, fmt.Sprintf(
		"ATTACH '%s' AS %q (TYPE mysql, READ_ONLY)",
		escapeSQLString(connStr),
		attachName,
	)
}

// queryViewWithin is QueryView with the row and time limits of a DataSet query.
func queryViewWithin(ctx context.Context, db *sql.DB, session *duckdb.Session, name string, limits runtimecfg.Config) (json.RawMessage, error) {
	if limits.MaxQueryDuration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, limits.MaxQueryDuration)
		defer cancel()
	}
	data, err := QueryView(ctx, db, session, name, limits.MaxQueryRows)
	if err != nil {
		return nil, DescribeQueryLimitError(ctx, err, limits.MaxQueryDuration)
	}
	return data, nil
}

// QueryView executes SELECT * FROM "<name>" and returns the result as JSON.
// Use this after RegisterViews to fetch data for a DataSource.
// If session is provided, query execution metadata will be logged.
// More than maxRows rows are an error, 0 means no limit.
func QueryView(ctx context.Context, db *sql.DB, session *duckdb.Session, name string, maxRows int) (json.RawMessage, error) {
	query := fmt.Sprintf("SELECT * FROM %q", name) //nolint:gosec // G201: name is an internal registered DuckDB view, not user input

	queryStart := time.Now()
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		// Emit metadata for failed query
		if session != nil {
			meta := duckdb.QueryExecMeta{
				Query:      query,
				QueryType:  "datasource_query",
				Datasource: name,
				StartTime:  queryStart,
				DurationMs: time.Since(queryStart).Milliseconds(),
				RowCount:   0,
				Error:      err.Error(),
			}
			session.LogQueryExec(meta)
		}
		return nil, fmt.Errorf("query view %s: %w", name, err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("get columns: %w", err)
	}
	types, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("get column types: %w", err)
	}

	var result []map[string]any
	for rows.Next() {
		if err := CheckRowLimit(len(result), maxRows); err != nil {
			return nil, err
		}
		scanTargets := make([]any, len(columns))
		holders := make([]any, len(columns))
		for i := range scanTargets {
			holders[i] = &scanTargets[i]
		}
		if err := rows.Scan(holders...); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		row := make(map[string]any, len(columns))
		for idx, col := range columns {
			row[col] = normalizeValue(scanTargets[idx], types[idx].DatabaseTypeName())
		}
		result = append(result, row)
	}

	queryDuration := time.Since(queryStart)

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	// Emit query execution metadata
	if session != nil {
		meta := duckdb.QueryExecMeta{
			Query:      query,
			QueryType:  "datasource_query",
			Datasource: name,
			StartTime:  queryStart,
			DurationMs: queryDuration.Milliseconds(),
			RowCount:   len(result),
			Columns:    columns,
		}
		session.LogQueryExec(meta)
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode rows: %w", err)
	}

	return json.RawMessage(data), nil
}
