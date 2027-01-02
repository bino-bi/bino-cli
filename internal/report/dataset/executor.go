// Package dataset provides execution and caching for DataSet manifests.
//
// A DataSet executes a SQL query against DuckDB, referencing DataSource
// manifests which are registered as views. Results are cached under .bino/cache/datasets/
// in the working directory and invalidated when the dataset definition changes
// or when any dependent datasource files are modified. When that dir is not
// writable, e.g. on a read-only project mount, the cache is off and every
// DataSet runs.
//
// DataSources are materialized as DuckDB views via datasource.RegisterViews,
// so DataSet queries can simply SELECT FROM <datasource_name>.
package dataset

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/filehash"
	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/runtimecfg"
	"bino.bi/bino/pkg/duckdb"
)

// Result captures the evaluated rows for a dataset manifest.
type Result struct {
	Name string
	Data json.RawMessage
	// Defaults are the dataset defaults folded from the rows' `_spec_` columns
	// (see FoldDefaults); nil when the rows carry none.
	Defaults Defaults
	// Cached is true when the rows came from the dataset cache.
	Cached bool
	// Duration is the time spent on this dataset: the cache read and checks
	// for a cached one, the query for an executed one.
	Duration time.Duration
}

// Warning represents a non-fatal issue encountered during dataset execution.
type Warning struct {
	DataSet string
	Message string
}

func (w Warning) String() string {
	return fmt.Sprintf("dataset %s: %s", w.DataSet, w.Message)
}

// ExecuteOptions configures dataset execution behavior.
type ExecuteOptions struct {
	// QueryLogger is called for each SQL query executed. May be nil.
	QueryLogger duckdb.QueryLogger
	// QueryExecLogger is called for each query execution with detailed metadata. May be nil.
	QueryExecLogger duckdb.QueryExecLogger
	// EmbedOptions configures CSV embedding for build logs.
	EmbedOptions buildlog.EmbedOptions
	// DataValidation controls how data validation errors are handled.
	// Default is DataValidationOff for backwards compatibility.
	DataValidation DataValidationMode
	// DataValidationSampleSize limits how many rows are validated.
	// Default (0) uses GetDataValidationSampleSize() which reads from env.
	DataValidationSampleSize int

	// ContinueOnQueryError downgrades dataset query execution failures to
	// warnings and continues with the remaining datasets. Default (false)
	// fails execution on the first query error so a broken query can never
	// produce a green build. Dev surfaces (preview, lint, lsp, daemon) set
	// this so one broken query doesn't abort their diagnostics loop.
	ContinueOnQueryError bool

	// Session is an optional pre-existing DuckDB session to reuse.
	// When set, dataset execution skips opening a new session and reuses this one.
	// The caller is responsible for closing the session.
	// When the project is not writable, the session also owns the temp dir
	// for inline DataSource files; closing it removes the dir.
	// Extension loading and view registration are idempotent on a reused session.
	Session *duckdb.Session

	// NoCache runs every DataSet and stores no rows. The cache key has only the
	// declared dependencies and no age, so serve does not use it: a DataSource
	// that only the SQL names can take a request value.
	NoCache bool
}

// macroRevisions are the revisions of Bino's own macros that are hashed into
// the cache digest; a copy so tests can bump one.
var macroRevisions = maps.Clone(duckdb.MacroRevisions)

// cacheKeyVersion is the version of the dataset cache key and of the rows that
// are stored under it.
const cacheKeyVersion = 4

// dataSetSpec mirrors the new minimal DataSet spec structure.
type dataSetSpec struct {
	Query        reportspec.QueryField `json:"query"`
	Prql         reportspec.QueryField `json:"prql"`
	Source       string                `json:"source"` // DataSource to read, as it is or through Mapping (mutually exclusive with query/prql)
	Dependencies []string              `json:"dependencies"`

	// Where and Mapping make the rows from Source. See reportspec.ParseMapping.
	Where   map[string]any `json:"where"`
	Mapping map[string]any `json:"mapping"`

	Derive map[string]DeriveDeclaration `json:"derive"`
	Assert map[string]ShiftDeclaration  `json:"assert"`

	// Period and Periods keep the rows of one or several reporting periods, after
	// derive. The period package reads their values.
	Period  any            `json:"period"`
	Periods map[string]any `json:"periods"`

	// Constants are the values written as `_`-prefixed columns onto every row.
	Constants map[string]any `json:"constants"`
}

// maps reports whether Bino writes the query of the DataSet.
func (s dataSetSpec) maps() bool { return s.Mapping != nil || s.Where != nil }

// declares reports whether derive, assert, period or periods use the macro.
func (s dataSetSpec) declares(macro string) bool {
	uses := func(form func(DeriveDeclaration) string) bool {
		for _, d := range s.Derive {
			if form(d) != "" {
				return true
			}
		}
		return false
	}
	switch macro {
	case duckdb.ShiftMacroName:
		return len(s.Assert) > 0 || uses(func(d DeriveDeclaration) string { return d.Shift })
	case duckdb.CumMacroName:
		return uses(func(d DeriveDeclaration) string { return d.Cumulate })
	case duckdb.RollingMacroName:
		return uses(func(d DeriveDeclaration) string { return d.Rolling })
	case duckdb.PeriodMacroName:
		return s.Period != nil || s.Periods != nil
	}
	return false
}

// effectiveDependencies returns the DataSource names the dataset's cache
// depends on: spec.dependencies plus spec.source when it is not listed.
func (s dataSetSpec) effectiveDependencies() []string {
	if s.Source == "" || slices.Contains(s.Dependencies, s.Source) {
		return s.Dependencies
	}
	return append(slices.Clip(s.Dependencies), s.Source)
}

// Execute evaluates all DataSet documents, using cached results when available.
// Results are cached under workdir/.bino/cache/datasets/ and invalidated when the
// dataset definition (query or dependencies) changes, or when any dependent
// datasource files are modified. When that dir is not writable the cache is
// skipped and every DataSet runs.
//
// DataSources are registered as DuckDB views via datasource.RegisterViews,
// so DataSet queries can simply `SELECT * FROM <datasource_name>`.
// The dependencies field is used for validation and caching, not for SQL wiring.
//
// Ephemeral datasources (databases, URLs, files outside workdir) always skip
// the cache and are refetched on every build. This ensures data freshness for
// sources that may change without manifest modifications.
//
// The opts parameter allows configuring execution behavior, such as SQL query logging.
// Pass nil for default behavior (no logging).
func Execute(ctx context.Context, workdir string, docs []config.Document, opts *ExecuteOptions) ([]Result, []Warning, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	cacheDir := filepath.Join(workdir, ".bino", "cache", "datasets")
	if opts != nil && opts.NoCache {
		cacheDir = ""
	} else if err := probeWritable(cacheDir); err != nil {
		logx.FromContext(ctx).Channel("dataset").Infof("cache off, cannot write cache dir: %v", err)
		cacheDir = ""
	}

	// Build index of DataSource documents by name for dependency lookup
	dataSourceIndex := make(map[string]config.Document)
	for _, doc := range docs {
		if doc.Kind == "DataSource" {
			dataSourceIndex[doc.Name] = doc
		}
	}

	// Collect DataSet documents
	var dataSetDocs []config.Document
	for _, doc := range docs {
		if doc.Kind == "DataSet" {
			dataSetDocs = append(dataSetDocs, doc)
		}
	}

	if len(dataSetDocs) == 0 {
		return nil, nil, nil
	}

	// cacheCheckResult holds the result of checking cache for a single dataset
	type cacheCheckResult struct {
		doc       config.Document
		spec      dataSetSpec
		cached    bool
		data      json.RawMessage
		cachePath string
		warnings  []Warning
		duration  time.Duration
	}

	// Check cache for each dataset in parallel
	resultCh := make(chan cacheCheckResult, len(dataSetDocs))
	var wg sync.WaitGroup

	for _, doc := range dataSetDocs {
		wg.Go(func() {
			start := time.Now()
			result := cacheCheckResult{doc: doc}
			send := func() {
				result.duration = time.Since(start)
				resultCh <- result
			}

			spec, err := parseDataSetSpec(doc.Raw)
			if err != nil {
				result.warnings = append(result.warnings, Warning{DataSet: doc.Name, Message: fmt.Sprintf("parse spec: %v", err)})
				send()
				return
			}
			result.spec = spec

			// Check if any dependency is ephemeral - if so, skip cache entirely
			hasEphemeralDep := false
			for _, depName := range spec.effectiveDependencies() {
				depDoc, ok := dataSourceIndex[depName]
				if !ok {
					continue
				}
				if filehash.IsEphemeralSource(depDoc, workdir) {
					hasEphemeralDep = true
					break
				}
			}

			if hasEphemeralDep {
				// Skip cache for datasets with ephemeral dependencies
				result.cachePath = "" // No caching for ephemeral sources
				send()
				return
			}

			// Compute cache key including datasource file hashes
			digest, depWarnings := computeDigestWithDeps(doc, spec, dataSourceIndex)
			result.warnings = append(result.warnings, depWarnings...)

			result.cachePath, result.data, result.cached = readCache(cacheDir, doc.Name, digest)
			if result.cached && spec.maps() {
				notes, ok := readCachedWarnings(result.cachePath)
				result.warnings = append(result.warnings, mappingWarnings(workdir, doc, notes)...)
				result.cached = ok
			}

			send()
		})
	}

	// Wait for all cache checks to complete and close the channel
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Collect results
	var (
		results  []Result
		warnings []Warning
		toRun    []dataSetJob
	)

	// Determine validation sample size for cached results
	validationSampleSize := 0
	if opts != nil && opts.DataValidation != DataValidationOff && opts.DataValidation != "" {
		if opts.DataValidationSampleSize > 0 {
			validationSampleSize = opts.DataValidationSampleSize
		} else {
			validationSampleSize = GetDataValidationSampleSize()
		}
	}

	for result := range resultCh {
		warnings = append(warnings, result.warnings...)

		if result.spec.Query.IsEmpty() && result.spec.Prql.IsEmpty() && result.spec.Source == "" {
			// No spec parsed (error case) - must have query, prql, or source
			continue
		}

		if result.cached {
			// Validate cached data if validation is enabled
			if validationSampleSize > 0 {
				validationResult := ValidateRows(result.doc.Name, result.data, validationSampleSize)
				if !validationResult.Valid {
					validationWarnings := DataValidationResultToWarnings(validationResult)
					warnings = append(warnings, validationWarnings...)

					// In fail mode, return error immediately
					if opts != nil && opts.DataValidation == DataValidationFail {
						return nil, warnings, fmt.Errorf("data validation failed for %s: %d error(s)", result.doc.Name, len(validationResult.Errors))
					}
				}
			}
			warnings = append(warnings, allNullDerivedSlots(result.doc.Name, result.data, result.spec.Derive)...)
			warnings = append(warnings, reportPeriod(ctx, result.doc.Name, result.data, result.spec)...)
			defaults, defaultWarnings := FoldDefaults(result.doc.Name, result.data)
			warnings = append(warnings, defaultWarnings...)
			results = append(results, Result{Name: result.doc.Name, Data: result.data, Defaults: defaults, Cached: true, Duration: result.duration})
			continue
		}

		toRun = append(toRun, dataSetJob{
			doc:       result.doc,
			spec:      result.spec,
			cachePath: result.cachePath,
		})
	}

	if len(toRun) == 0 {
		return results, warnings, nil
	}

	// Execute datasets that weren't cached
	execResults, execWarnings, err := executeDataSets(ctx, workdir, toRun, docs, opts)
	if err != nil {
		return results, append(warnings, execWarnings...), err
	}

	results = append(results, execResults...)
	warnings = append(warnings, execWarnings...)
	return results, warnings, nil
}

// RunDocs returns what Execute needs to run the DataSets that runs reports. A
// gateway source that any other document names would be fetched too, and fail
// the run when it is broken.
func RunDocs(docs []config.Document, runs func(name string) bool) []config.Document {
	return slices.DeleteFunc(slices.Clone(docs), func(doc config.Document) bool {
		if doc.Kind == "DataSet" {
			return !runs(doc.Name)
		}
		return doc.Kind != "DataSource" && doc.Kind != "ConnectionSecret"
	})
}

func probeWritable(dir string) error { return datasource.ProbeWritable(dir, 0o755) }

// DisableProjectCache keeps this process from writing the dataset cache,
// inline CSV scratch files and gateway answers into the project: they then
// go to a temp dir. A read-only daemon calls it, so it writes nothing into
// the tree even when the tree is writable.
func DisableProjectCache() { datasource.SetProjectCacheOff(true) }

// readCache returns the cache file path for a dataset and its cached rows.
// An empty cacheDir means the cache is off: no path, no read.
func readCache(cacheDir, name, digest string) (path string, data json.RawMessage, ok bool) {
	if cacheDir == "" {
		return "", nil, false
	}
	path = filepath.Join(cacheDir, fmt.Sprintf("%s-%s.json", name, digest[:16]))
	data, err := os.ReadFile(path)
	// A torn or corrupt file is a miss; the fresh result overwrites it.
	return path, data, err == nil && json.Valid(data)
}

// writeCache writes a cache file through a temp file and a rename, so a
// reader never sees a partly written file.
func writeCache(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(data)
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Chmod(tmp, 0o644) //nolint:gosec // G302: cache files need standard read perms
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

type dataSetJob struct {
	doc       config.Document
	spec      dataSetSpec
	cachePath string
}

func parseDataSetSpec(raw json.RawMessage) (dataSetSpec, error) {
	var payload struct {
		Spec dataSetSpec `json:"spec"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return dataSetSpec{}, err
	}
	return payload.Spec, nil
}

// computeDigest computes a simple SHA256 hash of the given data.
// This is used for basic digest computation without dependency tracking.
func computeDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// calledMacros returns the Bino macros that the dataset uses, sorted: those
// that its derive, assert, period and periods need, and every macro whose name
// is in the query text or in the SQL of its mapping. It does not parse the
// query. A name in a comment counts too, which only costs one more run after a
// macro change.
func calledMacros(doc config.Document, spec dataSetSpec) []string {
	var text strings.Builder
	if spec.maps() {
		if query, err := mappingQuery(spec, nil); err == nil {
			text.WriteString(strings.ToLower(query))
		}
	}
	for _, q := range []reportspec.QueryField{spec.Query, spec.Prql} {
		// A file that cannot be read is reported where it is hashed.
		if s, err := q.ResolveQuery(filepath.Dir(doc.File)); err == nil {
			text.WriteString(strings.ToLower(s))
		}
	}
	var names []string
	for _, name := range slices.Sorted(maps.Keys(macroRevisions)) {
		if strings.Contains(text.String(), name) || spec.declares(name) {
			names = append(names, name)
		}
	}
	return names
}

// computeDigestWithDeps computes a cache key that includes both the dataset
// definition and the content hashes of all dependent datasource files.
// This ensures the cache is invalidated when source data files change.
// It also includes hashes of external query files referenced via $file.
func computeDigestWithDeps(doc config.Document, spec dataSetSpec, dataSourceIndex map[string]config.Document) (string, []Warning) {
	var warnings []Warning

	h := sha256.New()
	// Bump when the key layout or the stored rows change, so keys from older
	// binaries never match.
	fmt.Fprintf(h, "cachekey:%d\x00", cacheKeyVersion)
	// Include dataset definition in hash
	h.Write(doc.Raw)

	// A DuckDB upgrade can change any query result (or make the query fail),
	// so rows cached by another DuckDB version must not be reused.
	fmt.Fprintf(h, "duckdb:%s", duckdb.LibraryVersion())

	// The result depends on the Bino macros that the query calls; a macro fix
	// must invalidate it and leave every other dataset's key unchanged.
	for _, name := range calledMacros(doc, spec) {
		fmt.Fprintf(h, "%s:%d", name, macroRevisions[name])
	}

	// The SQL of a mapping is Bino's, and another version can write another one.
	if spec.maps() {
		if query, err := mappingQuery(spec, nil); err == nil {
			fmt.Fprintf(h, "mapping:%s\x00", query)
		}
	}

	// Any query may call a plugin macro, so a changed macro body must not
	// reuse rows computed with the old one. Nothing is written when no plugin
	// registers macros, which keeps every existing key.
	for _, m := range duckdb.PluginMacros() {
		fmt.Fprintf(h, "macro:%s:%s\x00", m.Name, m.SQL)
	}

	// Include external query file hashes if using $file reference
	baseDir := filepath.Dir(doc.File)
	if spec.Query.HasFile() {
		queryFilePath := spec.Query.File
		if !filepath.IsAbs(queryFilePath) {
			queryFilePath = filepath.Join(baseDir, queryFilePath)
		}
		fileHash, err := filehash.HashFile(queryFilePath)
		if err != nil {
			warnings = append(warnings, Warning{
				DataSet: doc.Name,
				Message: fmt.Sprintf("hash query file %s: %v", spec.Query.File, err),
			})
		} else {
			h.Write([]byte(fileHash))
		}
	}
	if spec.Prql.HasFile() {
		prqlFilePath := spec.Prql.File
		if !filepath.IsAbs(prqlFilePath) {
			prqlFilePath = filepath.Join(baseDir, prqlFilePath)
		}
		fileHash, err := filehash.HashFile(prqlFilePath)
		if err != nil {
			warnings = append(warnings, Warning{
				DataSet: doc.Name,
				Message: fmt.Sprintf("hash prql file %s: %v", spec.Prql.File, err),
			})
		} else {
			h.Write([]byte(fileHash))
		}
	}

	// Collect and hash dependent datasource files
	var depHashes []string
	for _, depName := range spec.effectiveDependencies() {
		depDoc, ok := dataSourceIndex[depName]
		if !ok {
			// An unknown source already fails its own query, which names it.
			if slices.Contains(spec.Dependencies, depName) {
				warnings = append(warnings, Warning{
					DataSet: doc.Name,
					Message: fmt.Sprintf("missing dependency: %s", depName),
				})
			}
			continue
		}

		// Hash the datasource's files
		fileHash, err := filehash.HashDataSourceFiles(depDoc)
		if err != nil {
			// Log warning but continue - datasource may be inline or database type
			warnings = append(warnings, Warning{
				DataSet: doc.Name,
				Message: fmt.Sprintf("hash dependency %s: %v", depName, err),
			})
			continue
		}
		// The name is part of the entry: two sources that swap contents
		// must change the key.
		if fileHash != "" {
			depHashes = append(depHashes, depName+"\x00"+fileHash+"\x00")
		}
	}

	// Sort for deterministic ordering
	sort.Strings(depHashes)
	for _, dh := range depHashes {
		h.Write([]byte(dh))
	}

	return hex.EncodeToString(h.Sum(nil)), warnings
}

func executeDataSets(ctx context.Context, workdir string, jobs []dataSetJob, allDocs []config.Document, opts *ExecuteOptions) ([]Result, []Warning, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	// Reuse a caller-provided session or create a fresh one.
	var session *duckdb.Session
	if opts != nil && opts.Session != nil {
		session = opts.Session
	} else {
		duckdbOpts, err := duckdb.DefaultOptions()
		if err != nil {
			return nil, nil, fmt.Errorf("duckdb options: %w", err)
		}
		if opts != nil && opts.QueryLogger != nil {
			duckdbOpts.QueryLogger = opts.QueryLogger
		}
		if opts != nil && opts.QueryExecLogger != nil {
			duckdbOpts.QueryExecLogger = opts.QueryExecLogger
		}
		s, err := duckdb.OpenSession(ctx, duckdbOpts)
		if err != nil {
			return nil, nil, fmt.Errorf("duckdb open: %w", err)
		}
		defer s.Close() //nolint:errcheck // teardown of an ephemeral in-memory session
		session = s
	}

	var (
		results  []Result
		warnings []Warning
	)

	tempDir, cleanup, err := inlineScratchDir(workdir, opts)
	if err != nil {
		return nil, nil, err
	}
	defer cleanup()

	// Names starting with the view prefix would collide with the views a
	// derive/assert dataset is built on.
	for _, doc := range allDocs {
		if (doc.Kind == "DataSource" || doc.Kind == "DataSet") && strings.HasPrefix(doc.Name, ViewPrefix) {
			return nil, nil, fmt.Errorf("%s %q: names starting with %q are reserved", doc.Kind, doc.Name, ViewPrefix)
		}
	}

	// Register all DataSources as views first
	viewDiags, err := datasource.RegisterViews(ctx, session, allDocs, &datasource.ViewsOptions{
		TempDir: tempDir,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("register views: %w", err)
	}

	// Convert view diagnostics to warnings
	for _, diag := range viewDiags {
		warnings = append(warnings, Warning{
			DataSet: diag.Datasource,
			Message: fmt.Sprintf("datasource: %v", diag.Err),
		})
	}

	// Determine validation sample size
	validationSampleSize := 0
	if opts != nil && opts.DataValidation != DataValidationOff && opts.DataValidation != "" {
		if opts.DataValidationSampleSize > 0 {
			validationSampleSize = opts.DataValidationSampleSize
		} else {
			validationSampleSize = GetDataValidationSampleSize()
		}
	}

	// Execute each dataset query directly (views are already available)
	for _, job := range jobs {
		if err := ctx.Err(); err != nil {
			return results, warnings, err
		}

		start := time.Now()
		data, mappingNotes, execWarnings, err := executeDataSet(ctx, session, job, opts)
		if err != nil {
			err = placeFault(workdir, job.doc, err)
			if opts != nil && opts.ContinueOnQueryError {
				warnings = append(warnings, Warning{DataSet: job.doc.Name, Message: fmt.Sprintf("execute: %v", err)})
				continue
			}
			if duckdb.IsEmptyPeriod(err) {
				err = job.doc.EmptyPeriod(err)
			}
			// A DataSource whose view failed (a missing file, say) only
			// surfaces here as a missing table; name the real cause too.
			for _, diag := range viewDiags {
				// SQL identifiers are case-insensitive.
				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(diag.Datasource)) {
					continue
				}
				err = fmt.Errorf("%w\n  datasource %s: %w", err, diag.Datasource, diag.Err)
			}
			return results, warnings, config.WithSource(job.doc, fmt.Errorf("dataset %s: %w", job.doc.Name, err))
		}
		warnings = append(warnings, mappingWarnings(workdir, job.doc, mappingNotes)...)
		warnings = append(warnings, execWarnings...)

		// Validate data if enabled
		if validationSampleSize > 0 {
			validationResult := ValidateRows(job.doc.Name, data, validationSampleSize)
			if !validationResult.Valid {
				validationWarnings := DataValidationResultToWarnings(validationResult)
				warnings = append(warnings, validationWarnings...)

				// In fail mode, return error immediately
				if opts != nil && opts.DataValidation == DataValidationFail {
					return results, warnings, fmt.Errorf("data validation failed for %s: %d error(s)", job.doc.Name, len(validationResult.Errors))
				}
			}
		}

		warnings = append(warnings, allNullDerivedSlots(job.doc.Name, data, job.spec.Derive)...)
		warnings = append(warnings, reportPeriod(ctx, job.doc.Name, data, job.spec)...)
		defaults, defaultWarnings := FoldDefaults(job.doc.Name, data)
		warnings = append(warnings, defaultWarnings...)

		// Write to cache (skip for ephemeral sources where cachePath is empty)
		if job.cachePath != "" {
			if err := writeCachedRows(job, data, mappingNotes); err != nil {
				warnings = append(warnings, Warning{DataSet: job.doc.Name, Message: fmt.Sprintf("cache write: %v", err)})
			}
		}

		results = append(results, Result{Name: job.doc.Name, Data: data, Defaults: defaults, Duration: time.Since(start)})
	}

	return results, warnings, nil
}

// inlineScratchDir returns the dir for inline DataSource CSV files and its
// cleanup. It is .bino/cache/datasources when the project is writable, else a
// temp dir: the session's scratch dir when shared, a new one per run otherwise.
// Only a one-shot run removes the dir; a shared session's views keep reading it.
func inlineScratchDir(workdir string, opts *ExecuteOptions) (dir string, cleanup func(), err error) {
	shared := opts != nil && opts.Session != nil
	dir = filepath.Join(workdir, ".bino", "cache", "datasources")
	if probeWritable(dir) != nil {
		if shared {
			dir, err = opts.Session.ScratchDir()
		} else {
			dir, err = os.MkdirTemp("", "bino-inline-*")
		}
		if err != nil {
			return "", nil, fmt.Errorf("create datasources temp dir: %w", err)
		}
	}
	if shared {
		return dir, func() {}, nil
	}
	return dir, func() { os.RemoveAll(dir) }, nil
}

// executeDataSet runs one dataset and returns its rows as a JSON array, with
// spec.constants stamped onto every row. notes are the warnings about the source
// of a mapping, and warnings name the query columns a constant has shadowed.
func executeDataSet(ctx context.Context, session *duckdb.Session, job dataSetJob, _ *ExecuteOptions) (data json.RawMessage, notes []mappingNote, warnings []Warning, err error) {
	db := session.DB()

	// Resolve the dataset (source / prql / query, $file, @inline) into the
	// statements to run. DataSources are already registered as views.
	compiled, err := compileSpec(job.doc, job.spec)
	if err != nil {
		return nil, nil, nil, err
	}
	if compiled.Prql {
		if err := session.LoadPRQL(ctx); err != nil {
			return nil, nil, nil, err
		}
	}

	// Enforce the per-query duration limit (BNR_MAX_QUERY_DURATION_MS, 0 = unlimited).
	cfg := runtimecfg.Current()
	queryCtx := ctx
	if cfg.MaxQueryDuration > 0 {
		var cancel context.CancelFunc
		queryCtx, cancel = context.WithTimeout(ctx, cfg.MaxQueryDuration)
		defer cancel()
	}

	if compiled.mapping != nil {
		notes, err = checkMappingData(queryCtx, session, compiled.mapping)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("check: %w", datasource.DescribeQueryLimitError(queryCtx, err, cfg.MaxQueryDuration))
		}
	}

	if compiled.table != "" {
		defer func() {
			_, dropErr := db.ExecContext(context.WithoutCancel(ctx), fmt.Sprintf("DROP TABLE IF EXISTS %q", compiled.table))
			if err == nil {
				err = dropErr
			}
		}()
	}

	// Setup: the view(s) a PRQL or derive/assert dataset is built on.
	for _, stmt := range compiled.Setup {
		session.LogQuery(stmt)
		setupStart := time.Now()
		if _, err := db.ExecContext(queryCtx, stmt); err != nil {
			err = datasource.DescribeQueryLimitError(queryCtx, err, cfg.MaxQueryDuration)
			logQueryExecError(session, stmt, job.doc.Name, setupStart, err)
			return nil, nil, nil, fmt.Errorf("setup: %w", err)
		}
		session.LogQueryExec(duckdb.QueryExecMeta{
			Query:      stmt,
			QueryType:  "dataset_setup",
			Dataset:    job.doc.Name,
			StartTime:  setupStart,
			DurationMs: time.Since(setupStart).Milliseconds(),
		})
	}

	// Declared expectations are checked on every row before the query runs.
	if compiled.Declares() {
		if err := runDeclarationChecks(queryCtx, db, compiled); err != nil {
			return nil, nil, nil, fmt.Errorf("check: %w", datasource.DescribeQueryLimitError(queryCtx, err, cfg.MaxQueryDuration))
		}
	}

	query := compiled.Query

	// Log the query before execution
	session.LogQuery(query)

	// Record timing for query execution metadata
	startTime := time.Now()

	// Execute query
	rows, err := duckdb.QueryRows(queryCtx, db, query)
	if err != nil {
		err = datasource.DescribeQueryLimitError(queryCtx, err, cfg.MaxQueryDuration)
		// Log failed query execution if logger is available
		logQueryExecError(session, query, job.doc.Name, startTime, err)
		return nil, nil, nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	// Scan the rows and capture them for metadata.
	// Enforces the row limit (BNR_MAX_QUERY_ROWS, 0 = unlimited).
	scanned, columns, rowStrings, err := scanRows(rows, cfg.MaxQueryRows)
	if err != nil {
		err = datasource.DescribeQueryLimitError(queryCtx, err, cfg.MaxQueryDuration)
		logQueryExecError(session, query, job.doc.Name, startTime, err)
		return nil, nil, nil, fmt.Errorf("serialize: %w", err)
	}

	// Constants go onto every row after the query has run; a constant wins
	// over a query column of the same name.
	_, shadowed := StampConstants(scanned, columns, compiled.Constants)
	for _, c := range shadowed {
		warnings = append(warnings, Warning{
			DataSet: job.doc.Name,
			Message: fmt.Sprintf("constants.%s shadows query column %s", c.Path, c.Column),
		})
	}
	data, err = json.Marshal(scanned)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("serialize: %w", err)
	}

	// Calculate duration and emit query execution metadata
	durationMs := time.Since(startTime).Milliseconds()

	// Emit structured query execution metadata if logger is available
	session.LogQueryExec(duckdb.QueryExecMeta{
		Query:      query,
		QueryType:  "dataset_query",
		Dataset:    job.doc.Name,
		StartTime:  startTime,
		DurationMs: durationMs,
		RowCount:   len(rowStrings),
		Columns:    columns,
		Rows:       rowStrings,
	})

	return data, notes, warnings, nil
}

// logQueryExecError logs a failed query execution if the logger is available.
func logQueryExecError(session *duckdb.Session, query, datasetName string, startTime time.Time, err error) {
	if session == nil {
		return
	}
	session.LogQueryExec(duckdb.QueryExecMeta{
		Query:      query,
		QueryType:  "dataset_query",
		Dataset:    datasetName,
		StartTime:  startTime,
		DurationMs: time.Since(startTime).Milliseconds(),
		Error:      err.Error(),
	})
}

// scanRows scans rows into maps and also returns column names and rows as strings
// for CSV embedding in build logs. maxRows bounds the result size (0 = unlimited);
// exceeding it is an error so a capped result can never silently ship as complete data.
func scanRows(rows *sql.Rows, maxRows int) (results []map[string]any, columns []string, rowStrings [][]string, err error) {
	types, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, nil, err
	}
	cols := make([]string, len(types))
	for i, t := range types {
		cols[i] = t.Name()
	}

	values := make([]any, len(cols))
	valuePtrs := make([]any, len(cols))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	for rows.Next() {
		if err := datasource.CheckRowLimit(len(results), maxRows); err != nil {
			return nil, nil, nil, err
		}
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, nil, nil, err
		}
		row := make(map[string]any, len(cols))
		rowStr := make([]string, len(cols))
		for i, col := range cols {
			v := duckdb.NormalizeColumnValue(values[i], types[i].DatabaseTypeName())
			row[col] = v
			rowStr[i] = valueToString(v)
		}
		results = append(results, row)
		rowStrings = append(rowStrings, rowStr)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, err
	}

	if results == nil {
		results = []map[string]any{}
	}

	return results, cols, rowStrings, nil
}

// valueToString converts a value to its string representation for CSV building.
func valueToString(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}
