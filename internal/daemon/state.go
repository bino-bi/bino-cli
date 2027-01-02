package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/diagnostics"
	"bino.bi/bino/internal/report/graph"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/runtimecfg"
	"bino.bi/bino/pkg/duckdb"
)

// State holds the shared daemon state with cached documents and diagnostics.
type State struct {
	mu            sync.RWMutex
	setupMu       sync.Mutex // serializes dataset view setup on the shared session
	projectRoot   string
	session       *duckdb.Session
	documents     []config.Document
	introspect    []config.Document // documents resolved for queries, see config.ResolveForIntrospection
	ambiguous     config.Ambiguities
	diagnostics   []Diagnostic
	lastIndexAt   time.Time
	logger        logx.Logger
	tempDir       string
	kindProvider  config.KindProvider
	pluginLinters lint.PluginLinterRegistry
	engineCompat  func(dir string) (Diagnostic, bool)
	configDiags   []Diagnostic
}

// NewState creates a new daemon state.
func NewState(projectRoot string, session *duckdb.Session, logger logx.Logger) (*State, error) {
	tempDir, err := os.MkdirTemp("", "bino-daemon-")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	return &State{
		projectRoot: projectRoot,
		session:     session,
		logger:      logger,
		tempDir:     tempDir,
	}, nil
}

// Close releases resources held by the state.
func (s *State) Close() {
	if s.tempDir != "" {
		os.RemoveAll(s.tempDir)
	}
}

// Refresh reloads documents from disk, registers views, and re-validates.
func (s *State) Refresh(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	// Load documents in lenient mode
	docs, err := config.LoadDirWithOptions(ctx, s.projectRoot, config.LoadOptions{Lenient: true, KindProvider: s.kindProvider})
	if err != nil {
		return fmt.Errorf("load documents: %w", err)
	}

	introspect, ambiguous := config.ResolveForIntrospection(docs)

	// The shared session outlives refreshes: drop every DataSource view
	// first, so a name that is now ambiguous, or whose definition fails to
	// register below, cannot keep serving what an earlier refresh registered.
	for _, doc := range docs {
		if doc.Kind != "DataSource" {
			continue
		}
		if _, err := s.session.DB().ExecContext(ctx, fmt.Sprintf("DROP VIEW IF EXISTS %q", doc.Name)); err != nil {
			s.logger.Warnf("drop view %s: %v", doc.Name, err)
		}
	}

	// Register views on the shared session
	_, err = datasource.RegisterViews(ctx, s.session, introspect, &datasource.ViewsOptions{
		TempDir:           s.tempDir,
		GatewayLookupOnly: true,
		LongLived:         true,
	})
	if err != nil {
		s.logger.Warnf("register views: %v", err)
	}

	// Validate
	diags := s.validateDocs(ctx)

	s.documents = docs
	s.introspect = introspect
	s.ambiguous = ambiguous
	s.diagnostics = diags
	s.lastIndexAt = time.Now()

	return nil
}

// Documents returns a copy of the cached document list.
func (s *State) Documents() []config.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.documents)
}

// Diagnostics returns a copy of the cached diagnostics.
func (s *State) Diagnostics() []Diagnostic {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.diagnostics)
}

// IntrospectionDocuments returns the documents resolved for queries, see
// config.ResolveForIntrospection.
func (s *State) IntrospectionDocuments() []config.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.introspect)
}

// LastIndexAt returns when the last refresh completed.
func (s *State) LastIndexAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastIndexAt
}

// Session returns the shared DuckDB session.
func (s *State) Session() *duckdb.Session {
	return s.session
}

// ProjectRoot returns the project root directory.
func (s *State) ProjectRoot() string {
	return s.projectRoot
}

// SetKindProvider sets the KindProvider for plugin kind validation.
func (s *State) SetKindProvider(kp config.KindProvider) {
	s.kindProvider = kp
}

// SetPluginLinters sets the plugin linter registry for validation.
func (s *State) SetPluginLinters(linters lint.PluginLinterRegistry) {
	s.pluginLinters = linters
}

// SetEngineCompat sets the engine-version compatibility check consulted during
// validation. The check lives in the CLI layer (it knows the engine cache), so
// it is injected here like the kind provider.
func (s *State) SetEngineCompat(check func(dir string) (Diagnostic, bool)) {
	s.engineCompat = check
}

// SetConfigDiagnostics sets bino.toml diagnostics found outside validation,
// such as a plugin that did not load. Every validation reports them.
func (s *State) SetConfigDiagnostics(diags []Diagnostic) {
	s.configDiags = diags
}

// validateDocs runs full validation and returns diagnostics.
// Must be called with s.mu held.
func (s *State) validateDocs(ctx context.Context) []Diagnostic {
	return diagnostics.Collect(ctx, s.projectRoot, diagnostics.Options{
		KindProvider:      s.kindProvider,
		SkipForeign:       true,
		PluginLinters:     s.pluginLinters,
		EngineCompat:      s.engineCompat,
		ConfigDiagnostics: s.configDiags,
	})
}

// ValidateWithQueries runs validation including query execution and returns diagnostics.
func (s *State) ValidateWithQueries(ctx context.Context) []Diagnostic {
	s.mu.RLock()
	docs := s.introspect
	dir := s.projectRoot
	s.mu.RUnlock()

	diags := s.Diagnostics()

	if len(docs) == 0 {
		return diags
	}

	return append(diags, diagnostics.RunQueryValidation(ctx, dir, docs)...)
}

// ValidateDraft validates in-memory manifest YAML (one or more documents)
// against the schema and constraints, without touching the project on disk. It
// reports schema-validation and constraint diagnostics for the draft only; it
// does not run project-wide lint rules (which assume the full document set and
// would produce false positives against a single draft). This is the agent's
// pre-write guardrail.
func (s *State) ValidateDraft(ctx context.Context, yamlBytes []byte) ([]Diagnostic, error) {
	// Foreign buffers (docker-compose etc. - the editor attaches to every YAML
	// file) validate to nothing, and skip the per-keystroke strict load
	// entirely. Empty buffers are foreign too: a brand-new file must not open
	// with a wall of missing-property errors.
	if !s.draftIsBino(yamlBytes) {
		return []Diagnostic{}, nil
	}

	tmpDir, err := os.MkdirTemp("", "bino-draft-")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	draftPath := filepath.Join(tmpDir, "draft.yaml")
	if err := os.WriteFile(draftPath, yamlBytes, 0o600); err != nil {
		return nil, fmt.Errorf("write draft: %w", err)
	}

	// Strict load collects every schema/constraint error per document. The temp
	// dir is outside the project, so this neither touches project files nor
	// triggers the watcher.
	var loadErrs []error
	_, fatalErr := config.LoadDirWithOptions(ctx, tmpDir, config.LoadOptions{
		Lenient:       false,
		KindProvider:  s.kindProvider,
		CollectErrors: &loadErrs,
	})
	// Document issues arrive via CollectErrors. A fatal error (e.g. plugin
	// schemas that do not merge) stops the load before any document is
	// checked, so it is the only diagnostic.
	if fatalErr != nil && len(loadErrs) == 0 {
		loadErrs = append(loadErrs, fatalErr)
	}

	diags := make([]Diagnostic, 0, len(loadErrs))
	for _, loadErr := range loadErrs {
		for _, d := range diagnostics.FromLoadError(loadErr) {
			d.File = "<draft>" // the temp path is meaningless to callers
			// Defense in depth for error shapes the parsers miss: never leak the
			// temp path into an editor-visible message.
			d.Message = strings.ReplaceAll(d.Message, draftPath, "<draft>")
			d.Message = strings.ReplaceAll(d.Message, tmpDir, "<draft>")
			diags = append(diags, d)
		}
	}
	return diags, nil
}

// draftIsBino reports whether any document in a draft buffer identifies as a
// bino manifest (apiVersion prefix, or a known kind while the header is still
// being typed). On a syntax-broken buffer it falls back to a substring sniff,
// so a broken bino manifest still gets its yaml-syntax diagnostic while a
// broken docker-compose stays silent.
func (s *State) draftIsBino(yamlBytes []byte) bool {
	dec := yaml.NewDecoder(bytes.NewReader(yamlBytes))
	for {
		var head struct {
			APIVersion string `yaml:"apiVersion"`
			Kind       string `yaml:"kind"`
		}
		err := dec.Decode(&head)
		if errors.Is(err, io.EOF) {
			return false
		}
		if err != nil {
			if bytes.Contains(yamlBytes, []byte("bino.bi/")) {
				return true
			}
			return sniffKnownKind(yamlBytes, s.kindProvider)
		}
		if config.IsBinoHeader(head.APIVersion, head.Kind, s.kindProvider) {
			return true
		}
	}
}

// sniffKnownKind scans a syntax-broken buffer line-wise for a `kind:` whose
// value bino recognizes - a half-typed bino manifest must keep its yaml-syntax
// diagnostic even before apiVersion exists.
func sniffKnownKind(yamlBytes []byte, kp config.KindProvider) bool {
	for line := range strings.SplitSeq(string(yamlBytes), "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "kind:")
		if !ok {
			continue
		}
		kind := strings.Trim(strings.TrimSpace(rest), `"'`)
		if kind != "" && config.IsBinoHeader("", kind, kp) {
			return true
		}
	}
	return false
}

// IntrospectSource probes a not-yet-registered data source described by specJSON
// (a bare DataSource spec object) and returns its columns, a sample of rows,
// Excel sheet names, and detected CSV options. It opens a fresh ephemeral
// session so introspection never pollutes the shared one (matching the daemon's
// introspect-draft handler and lsp-helper).
func (s *State) IntrospectSource(ctx context.Context, specJSON json.RawMessage, sheet string, limit int) (*datasource.ProbeResult, error) {
	cfg := runtimecfg.Current()
	if limit <= 0 {
		limit = 100
	}
	if cfg.MaxQueryRows > 0 && limit > cfg.MaxQueryRows {
		limit = cfg.MaxQueryRows
	}
	timeout := cfg.MaxQueryDuration
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	opts, err := duckdb.DefaultOptions()
	if err != nil {
		return nil, err
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		return nil, err
	}
	defer session.Close() //nolint:errcheck // teardown of an ephemeral in-memory session

	return datasource.Probe(ctx, session, datasource.ProbeRequest{
		SpecJSON: specJSON,
		BaseDir:  s.ProjectRoot(),
		Docs:     s.IntrospectionDocuments(),
		Sheet:    sheet,
		Limit:    limit,
	})
}

// target finds the document a query for name reads, among the documents
// resolved for introspection: "$x" is the DataSource x, a bare "x" is the
// DataSet x or else the DataSource x. A name whose duplicates the artefacts do
// not resolve is an error, never a guess.
func (s *State) target(name string) (*config.Document, config.Ambiguities, error) {
	s.mu.RLock()
	docs := s.introspect
	ambiguous := s.ambiguous
	s.mu.RUnlock()

	if err := ambiguous.Lookup(docs, name); err != nil {
		return nil, nil, err
	}

	isDataSource := strings.HasPrefix(name, "$")
	lookupName := strings.TrimPrefix(name, "$")

	var targetDoc *config.Document
	for i := range docs {
		doc := &docs[i]
		if doc.Name != lookupName {
			continue
		}
		if isDataSource && doc.Kind == "DataSource" {
			targetDoc = doc
			break
		}
		if !isDataSource && doc.Kind == "DataSet" {
			targetDoc = doc
			break
		}
		if !isDataSource && doc.Kind == "DataSource" {
			targetDoc = doc
		}
	}

	if targetDoc == nil {
		return nil, nil, fmt.Errorf("document not found: %s", name)
	}
	return targetDoc, ambiguous, nil
}

// IntrospectColumns returns column names for a DataSource or DataSet using the shared session.
func (s *State) IntrospectColumns(ctx context.Context, name string) ([]string, error) {
	targetDoc, ambiguous, err := s.target(name)
	if err != nil {
		return nil, err
	}
	return s.columnsFor(ctx, targetDoc, ambiguous)
}

// columnsFor returns the columns of a document target already resolved.
func (s *State) columnsFor(ctx context.Context, targetDoc *config.Document, ambiguous config.Ambiguities) ([]string, error) {
	datasource.SyncGatewayViews(ctx, s.session)
	// Build query (datasource views already registered during refresh)
	var schemaQuery string
	var constants []dataset.Constant
	switch targetDoc.Kind {
	case "DataSource":
		schemaQuery = fmt.Sprintf("SELECT * FROM %q LIMIT 0", targetDoc.Name)
	case "DataSet":
		compiled, _, err := s.prepareDataSet(ctx, targetDoc, false)
		if err != nil {
			return nil, ambiguous.Explain(err)
		}
		schemaQuery = dataset.LimitQuery(compiled.Query, 0)
		constants = compiled.Constants
	default:
		return nil, fmt.Errorf("unsupported kind: %s", targetDoc.Kind)
	}

	rows, err := s.session.DB().QueryContext(ctx, schemaQuery)
	if err != nil {
		return nil, ambiguous.Explain(fmt.Errorf("query schema: %w", err))
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	cols, _ = dataset.StampConstants(nil, cols, constants)
	return cols, nil
}

// prepareDataSet compiles a DataSet the same way the build does and makes the
// shared session ready to run its query: the prql extension when needed and
// the view(s) a PRQL or derive/assert dataset is built on. Setup runs on
// demand under setupMu so concurrent handlers do not race on CREATE OR
// REPLACE VIEW, and a failing view reports its real error to the caller. rows says
// that the caller reads the rows and not only their columns. It calls DropRows
// then.
func (s *State) prepareDataSet(ctx context.Context, doc *config.Document, rows bool) (compiled dataset.Compiled, warnings []string, err error) {
	compiled, err = dataset.Compile(*doc)
	if err != nil {
		return dataset.Compiled{}, nil, err
	}
	if compiled.Prql {
		if err := s.session.LoadPRQL(ctx); err != nil {
			return dataset.Compiled{}, nil, err
		}
	}
	if len(compiled.Setup) > 0 {
		s.setupMu.Lock()
		defer s.setupMu.Unlock()
	}
	if rows {
		warnings, err = dataset.RunRowsSetup(ctx, s.session, &compiled)
	} else {
		err = dataset.RunSetup(ctx, s.session, compiled)
	}
	if err != nil {
		return dataset.Compiled{}, nil, err
	}
	return compiled, warnings, nil
}

// QueryRows returns preview rows for a DataSource or DataSet using the shared session.
func (s *State) QueryRows(ctx context.Context, name string, limit int) (columns []string, rowData []map[string]any, truncated bool, kind string, err error) {
	targetDoc, ambiguous, err := s.target(name)
	if err != nil {
		return nil, nil, false, "", err
	}
	p, err := s.rowsFor(ctx, targetDoc, ambiguous, limit)
	return p.columns, p.rows, p.truncated, p.kind, err
}

// rowsPreview is the result of rowsFor.
type rowsPreview struct {
	columns   []string
	types     []string // the DuckDB type of each column
	rows      []map[string]any
	truncated bool
	kind      string
	warnings  []string
}

// rowsFor returns preview rows of a document target already resolved.
func (s *State) rowsFor(ctx context.Context, targetDoc *config.Document, ambiguous config.Ambiguities, limit int) (rowsPreview, error) {
	datasource.SyncGatewayViews(ctx, s.session)
	var query string
	var constants []dataset.Constant
	var warnings []string
	switch targetDoc.Kind {
	case "DataSource":
		query = fmt.Sprintf("SELECT * FROM %q LIMIT %d", targetDoc.Name, limit+1)
	case "DataSet":
		compiled, notes, err := s.prepareDataSet(ctx, targetDoc, true)
		if err != nil {
			return rowsPreview{}, ambiguous.Explain(err)
		}
		defer func() {
			if err := compiled.DropRows(ctx, s.session); err != nil {
				s.logger.Warnf("drop the rows of %s: %v", targetDoc.Name, err)
			}
		}()
		if err := dataset.CheckDeclarations(ctx, s.session, compiled); err != nil {
			return rowsPreview{}, ambiguous.Explain(err)
		}
		warnings = notes
		query = dataset.LimitQuery(compiled.Query, limit+1)
		constants = compiled.Constants
	default:
		return rowsPreview{}, fmt.Errorf("unsupported kind: %s", targetDoc.Kind)
	}

	rows, err := duckdb.QueryRows(ctx, s.session.DB(), query)
	if err != nil {
		return rowsPreview{}, ambiguous.Explain(fmt.Errorf("query: %w", err))
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return rowsPreview{}, fmt.Errorf("get columns: %w", err)
	}
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return rowsPreview{}, fmt.Errorf("get column types: %w", err)
	}
	typeOf := make(map[string]string, len(colTypes))
	for _, ct := range colTypes {
		typeOf[ct.Name()] = ct.DatabaseTypeName()
	}

	var results []map[string]any
	values := make([]any, len(cols))
	valuePtrs := make([]any, len(cols))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	rowCount := 0
	for rows.Next() {
		rowCount++
		if rowCount > limit {
			break
		}
		if err := rows.Scan(valuePtrs...); err != nil {
			return rowsPreview{}, fmt.Errorf("scan row: %w", err)
		}
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			row[col] = normalizeValue(values[i], colTypes[i].DatabaseTypeName())
		}
		results = append(results, row)
	}

	if results == nil {
		results = []map[string]any{}
	}
	cols, _ = dataset.StampConstants(results, cols, constants)
	types := make([]string, len(cols))
	for i, c := range cols {
		types[i] = typeOf[c]
	}

	return rowsPreview{columns: cols, types: types, rows: results, truncated: rowCount > limit, kind: targetDoc.Kind, warnings: warnings}, nil
}

// BuildGraph computes the dependency graph from cached documents.
func (s *State) BuildGraph(ctx context.Context) (*graph.Graph, error) {
	s.mu.RLock()
	docs := s.documents
	kp := s.kindProvider
	s.mu.RUnlock()

	return graph.Build(ctx, docs, kp)
}

// normalizeValue converts database values to JSON-serializable types.
func normalizeValue(v any, typ string) any {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case []byte:
		var jsonVal any
		if err := json.Unmarshal(val, &jsonVal); err == nil {
			return jsonVal
		}
		return string(val)
	default:
		return duckdb.NormalizeColumnValue(val, typ)
	}
}
