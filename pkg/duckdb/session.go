package duckdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	bindings "github.com/duckdb/duckdb-go-bindings"
	_ "github.com/duckdb/duckdb-go/v2" // register duckdb database driver
)

var standardExtensions = []string{"excel", "httpfs", "postgres", "mysql"}
var communityExtensions = []string{PRQLExtension, "webdavfs"}

// LibraryVersion returns the version of the linked DuckDB library, e.g. "v2.0.0".
func LibraryVersion() string {
	return bindings.LibraryVersion()
}

// PRQLExtension is the community extension that runs PRQL queries.
const PRQLExtension = "prql"

// ErrPRQLUnavailable is returned by LoadPRQL when the prql extension cannot be
// installed. It is not published for every platform, for example not for macOS
// on Intel.
var ErrPRQLUnavailable = errors.New("PRQL is currently not available")

// DefaultExtensions returns the built-in set of DuckDB extensions required by the CLI.
func DefaultExtensions() []string {
	return append([]string(nil), standardExtensions...)
}

// CommunityExtensions returns DuckDB community extensions installed via FROM community.
func CommunityExtensions() []string {
	return append([]string(nil), communityExtensions...)
}

// QueryLogger is called for each SQL query executed via the session.
// Use this to log queries to the terminal or a build log.
type QueryLogger func(query string)

// QueryExecMeta captures detailed metadata about a query execution.
type QueryExecMeta struct {
	// Query is the SQL query text.
	Query string
	// QueryType classifies the query: "dataset_query", "datasource_query", "attach", "create_view", "gateway_fetch".
	QueryType string
	// Dataset is the dataset name if applicable.
	Dataset string
	// Datasource is the datasource name if applicable.
	Datasource string
	// StartTime is when the query started.
	StartTime time.Time
	// DurationMs is the execution duration in milliseconds.
	DurationMs int64
	// RowCount is the number of rows returned.
	RowCount int
	// Columns contains the column names.
	Columns []string
	// Rows contains row data as strings for CSV building.
	Rows [][]string
	// Error is the error message if the query failed.
	Error string
	// Gateway names the data gateway a "gateway_fetch" was sent to.
	Gateway string
	// GatewayQueryID is the id the gateway gave that query, if any.
	GatewayQueryID string
}

// QueryExecLogger is called for each query execution with detailed metadata.
type QueryExecLogger func(meta QueryExecMeta)

// Session owns an in-memory DuckDB connection configured for CLI pipelines.
//
// The bookkeeping that tracks loaded extensions and ATTACHed databases is safe
// for concurrent use. The underlying database is shared, however: pipelines
// mutate session-wide state (ATTACH, CREATE OR REPLACE VIEW) with
// caller-specific values, so callers that share one Session across goroutines
// must serialize whole render/query operations externally (see the render
// mutex in `bino serve`).
type Session struct {
	db              *sql.DB
	cacheDir        string
	queryLogger     QueryLogger
	queryExecLogger QueryExecLogger

	mu          sync.Mutex          // guards loadedExts, attachedDBs, scratchDir, closed, prqlErr and attached
	loadedExts  map[string]struct{} // tracks loaded extensions for idempotent reloading
	attachedDBs map[string]string   // key of the ATTACHed database by name, for session reuse
	scratchDir  string              // created on first ScratchDir call, removed by Close
	closed      bool                // set by Close, so ScratchDir cannot leak a new dir
	prqlErr     error               // first LoadPRQL failure, returned without another download
	attached    map[any]any         // per-session state of other packages, see Attachment
}

// Attachment returns the value stored under key for this session, storing
// mk() first when there is none. Other packages keep per-session state here
// so it goes away with the session.
func (s *Session) Attachment(key any, mk func() any) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.attached == nil {
		s.attached = map[any]any{}
	}
	v, ok := s.attached[key]
	if !ok {
		v = mk()
		s.attached[key] = v
	}
	return v
}

// Options capture how a DuckDB session should be created.
type Options struct {
	// Path controls the DuckDB database location. Leave empty for in-memory mode.
	Path string
	// CacheDir stores downloaded extensions to avoid repeated fetches.
	CacheDir string
	// QueryLogger is called for each SQL query executed. May be nil.
	QueryLogger QueryLogger
	// QueryExecLogger is called for each query execution with detailed metadata. May be nil.
	QueryExecLogger QueryExecLogger
}

// DefaultOptions returns sensible defaults for the CLI (in-memory DB + user cache).
func DefaultOptions() (Options, error) {
	cache, err := defaultCacheDir()
	if err != nil {
		return Options{}, err
	}

	return Options{CacheDir: cache}, nil
}

// cwdWritableOnce checks the cwd once per process. A var so tests can re-run
// the check.
var cwdWritableOnce = sync.OnceValue(cwdWritable)

// OpenSession bootstraps DuckDB, configures extension caching, and validates connectivity.
// The session gets the built-in functions and the macros set by SetPluginMacros.
func OpenSession(ctx context.Context, opts Options) (*Session, error) {
	return openSession(ctx, opts, true)
}

func openSession(ctx context.Context, opts Options, pluginMacros bool) (*Session, error) {
	if opts.CacheDir == "" {
		cache, err := defaultCacheDir()
		if err != nil {
			return nil, err
		}
		opts.CacheDir = cache
	}

	if err := os.MkdirAll(opts.CacheDir, 0o755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}

	connStr := opts.Path
	// Empty connection string is DuckDB's in-memory mode.
	db, err := sql.Open("duckdb", connStr)
	if err != nil {
		return nil, fmt.Errorf("open duckdb: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close() //nolint:errcheck // best-effort teardown on the init error path
		return nil, fmt.Errorf("ping duckdb: %w", err)
	}

	s := &Session{db: db, cacheDir: opts.CacheDir, queryLogger: opts.QueryLogger, queryExecLogger: opts.QueryExecLogger, loadedExts: make(map[string]struct{}), attachedDBs: make(map[string]string)}
	if err := s.configureExtensionDirectory(ctx); err != nil {
		db.Close() //nolint:errcheck // best-effort teardown on the init error path
		return nil, err
	}

	// An in-memory DB spills to ".tmp" in the cwd by default, which fails on a
	// read-only mount. Each session gets its own random dir: DuckDB instances
	// that share one crash on concurrent spills.
	if opts.Path == "" && !cwdWritableOnce() {
		if err := s.setTempDirectory(ctx, filepath.Join(os.TempDir(), "bino-duckdb-"+rand.Text())); err != nil {
			db.Close() //nolint:errcheck // best-effort teardown on the init error path
			return nil, err
		}
	}

	if err := s.registerBuiltinUDFs(ctx); err != nil {
		db.Close() //nolint:errcheck // best-effort teardown on the init error path
		return nil, err
	}

	if pluginMacros {
		if err := s.trackPluginMacros(ctx); err != nil {
			db.Close() //nolint:errcheck // best-effort teardown on the init error path
			return nil, err
		}
	}

	return s, nil
}

func defaultCacheDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("detect home dir: %w", err)
	}

	return filepath.Join(home, ".bino", "cache", "duckdb", "extensions"), nil
}

func (s *Session) configureExtensionDirectory(ctx context.Context) error {
	escaped := strings.ReplaceAll(s.cacheDir, "'", "''")
	query := fmt.Sprintf("SET extension_directory='%s';", escaped)
	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("set extension directory: %w", err)
	}
	return nil
}

// setTempDirectory points DuckDB's spill files at dir. The dir must not exist
// yet: DuckDB creates it on the first spill and removes it on close.
func (s *Session) setTempDirectory(ctx context.Context, dir string) error {
	escaped := strings.ReplaceAll(dir, "'", "''")
	query := fmt.Sprintf("SET temp_directory='%s';", escaped)
	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("set temp directory: %w", err)
	}
	return nil
}

// ScratchDir returns a private temp dir that lives until Close.
func (s *Session) ScratchDir() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return "", errors.New("scratch dir: session closed")
	}
	if s.scratchDir == "" {
		dir, err := os.MkdirTemp("", "bino-inline-*")
		if err != nil {
			return "", fmt.Errorf("create scratch dir: %w", err)
		}
		s.scratchDir = dir
	}
	return s.scratchDir, nil
}

// Close releases the underlying DuckDB connection and removes the scratch dir.
func (s *Session) Close() error {
	if s == nil {
		return nil
	}
	s.untrackPluginMacros()
	s.mu.Lock()
	dir := s.scratchDir
	s.scratchDir = ""
	s.closed = true
	s.mu.Unlock()

	// Close the DB first: its views may still read files in the scratch dir.
	var dbErr, dirErr error
	if s.db != nil {
		dbErr = s.db.Close()
	}
	if dir != "" {
		dirErr = os.RemoveAll(dir)
	}
	return errors.Join(dbErr, dirErr)
}

// DB exposes the raw sql.DB for downstream components that need advanced access.
func (s *Session) DB() *sql.DB {
	return s.db
}

// LogQuery invokes the QueryLogger if set. This is a no-op when QueryLogger is nil.
func (s *Session) LogQuery(query string) {
	if s != nil && s.queryLogger != nil {
		s.queryLogger(query)
	}
}

// LogQueryExec invokes the QueryExecLogger if set. This is a no-op when QueryExecLogger is nil.
func (s *Session) LogQueryExec(meta QueryExecMeta) {
	if s != nil && s.queryExecLogger != nil {
		s.queryExecLogger(meta)
	}
}

// IsDBAttached reports whether the database with the given attach-name has
// already been ATTACHed in this session with the same key. Used by
// datasource.RegisterViews to skip duplicate ATTACH statements when reusing a
// long-lived session.
func (s *Session) IsDBAttached(name, key string) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.attachedDBs[name] == key
}

// MarkDBAttached records a database that was ATTACHed in this session. key says
// with which values, or is "" when it is no longer attached.
func (s *Session) MarkDBAttached(name, key string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.attachedDBs == nil {
		s.attachedDBs = make(map[string]string)
	}
	s.attachedDBs[name] = key
}

// isExtLoaded reports whether an extension was already loaded in this session.
func (s *Session) isExtLoaded(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.loadedExts[name]
	return ok
}

// markExtLoaded records that an extension has been loaded in this session.
func (s *Session) markExtLoaded(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadedExts == nil {
		s.loadedExts = make(map[string]struct{})
	}
	s.loadedExts[name] = struct{}{}
}

var extensionNamePattern = regexp.MustCompile(`^[a-z0-9_]+$`)

// proxyEnvConfig holds proxy settings read from environment variables.
// These are applied temporarily during extension install only.
type proxyEnvConfig struct {
	proxy    string
	username string
	password string
}

// readProxyEnv reads http_proxy settings from environment variables.
// Only http_proxy is supported (https_proxy is not used by DuckDB).
func readProxyEnv() proxyEnvConfig {
	return proxyEnvConfig{
		proxy:    os.Getenv("http_proxy"),
		username: os.Getenv("http_proxy_username"),
		password: os.Getenv("http_proxy_password"),
	}
}

// setProxySettings applies proxy settings via DuckDB SET statements.
func (s *Session) setProxySettings(ctx context.Context, cfg proxyEnvConfig) error {
	if cfg.proxy == "" {
		return nil
	}

	escaped := strings.ReplaceAll(cfg.proxy, "'", "''")
	if _, err := s.db.ExecContext(ctx, fmt.Sprintf("SET http_proxy='%s';", escaped)); err != nil {
		return fmt.Errorf("set http_proxy: %w", err)
	}

	if cfg.username != "" {
		escaped = strings.ReplaceAll(cfg.username, "'", "''")
		if _, err := s.db.ExecContext(ctx, fmt.Sprintf("SET http_proxy_username='%s';", escaped)); err != nil {
			return fmt.Errorf("set http_proxy_username: %w", err)
		}
	}

	if cfg.password != "" {
		escaped = strings.ReplaceAll(cfg.password, "'", "''")
		if _, err := s.db.ExecContext(ctx, fmt.Sprintf("SET http_proxy_password='%s';", escaped)); err != nil {
			return fmt.Errorf("set http_proxy_password: %w", err)
		}
	}

	return nil
}

// resetProxySettings resets proxy settings to their default (empty) values.
func (s *Session) resetProxySettings(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "RESET http_proxy;"); err != nil {
		return fmt.Errorf("reset http_proxy: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "RESET http_proxy_username;"); err != nil {
		return fmt.Errorf("reset http_proxy_username: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "RESET http_proxy_password;"); err != nil {
		return fmt.Errorf("reset http_proxy_password: %w", err)
	}
	return nil
}

// ExtensionProgress is invoked for each extension as it is installed and
// loaded. `done` is the number of extensions completed so far (1-based once
// the first one finishes), `total` is the total number being processed in this
// call. Implementations must be safe for sequential calls and may be nil.
type ExtensionProgress func(done, total int, name string)

// InstallAndLoadExtensions downloads (if needed) and loads the provided extensions.
// If http_proxy environment variable is set, it is applied temporarily during
// extension download and reset afterwards.
func (s *Session) InstallAndLoadExtensions(ctx context.Context, names []string) error {
	return s.InstallAndLoadExtensionsWithProgress(ctx, names, nil)
}

// InstallAndLoadExtensionsWithProgress is the variant of InstallAndLoadExtensions
// that reports per-extension progress via the supplied callback. The callback
// is invoked twice per extension: once before the install/load (done=i,
// total=N, name="<name>") so the UI can show "loading X" and once after
// (done=i+1) so a progress bar can advance.
func (s *Session) InstallAndLoadExtensionsWithProgress(ctx context.Context, names []string, progress ExtensionProgress) error {
	if s == nil || s.db == nil {
		return errors.New("duckdb session is not initialized")
	}

	// Apply proxy settings from environment for extension download
	proxyCfg := readProxyEnv()
	if err := s.setProxySettings(ctx, proxyCfg); err != nil {
		return err
	}
	defer func() {
		if proxyCfg.proxy != "" {
			_ = s.resetProxySettings(ctx) //nolint:errcheck // best-effort restore of the session's proxy settings
		}
	}()

	total := len(names)
	for i, name := range names {
		if !extensionNamePattern.MatchString(name) {
			return fmt.Errorf("invalid DuckDB extension name: %s", name)
		}

		// Skip if already loaded in this session (avoids repeated INSTALL+LOAD on reuse).
		if s.isExtLoaded(name) {
			if progress != nil {
				progress(i+1, total, name)
			}
			continue
		}

		if progress != nil {
			progress(i, total, name)
		}

		install := fmt.Sprintf("INSTALL %s;", name)
		if _, err := s.db.ExecContext(ctx, install); err != nil {
			return fmt.Errorf("install extension %s: %w", name, err)
		}

		load := fmt.Sprintf("LOAD %s;", name)
		if _, err := s.db.ExecContext(ctx, load); err != nil {
			return fmt.Errorf("load extension %s: %w", name, err)
		}

		s.markExtLoaded(name)
		if progress != nil {
			progress(i+1, total, name)
		}
	}

	return nil
}

// InstallAndLoadCommunityExtensions downloads and loads extensions from the DuckDB community repository.
// These extensions require the "FROM community" syntax for installation.
// If http_proxy environment variable is set, it is applied temporarily during
// extension download and reset afterwards.
func (s *Session) InstallAndLoadCommunityExtensions(ctx context.Context, names []string) error {
	if s == nil || s.db == nil {
		return errors.New("duckdb session is not initialized")
	}

	// Apply proxy settings from environment for extension download
	proxyCfg := readProxyEnv()
	if err := s.setProxySettings(ctx, proxyCfg); err != nil {
		return err
	}
	defer func() {
		if proxyCfg.proxy != "" {
			_ = s.resetProxySettings(ctx) //nolint:errcheck // best-effort restore of the session's proxy settings
		}
	}()

	for _, name := range names {
		if !extensionNamePattern.MatchString(name) {
			return fmt.Errorf("invalid DuckDB extension name: %s", name)
		}

		// Skip if already loaded in this session (avoids repeated INSTALL+LOAD on reuse).
		if s.isExtLoaded(name) {
			continue
		}

		install := fmt.Sprintf("INSTALL %s FROM community;", name) //nolint:gosec // G201: name is validated by extensionNamePattern regex above
		if _, err := s.db.ExecContext(ctx, install); err != nil {
			return fmt.Errorf("install community extension %s: %w", name, err)
		}

		load := fmt.Sprintf("LOAD %s;", name)
		if _, err := s.db.ExecContext(ctx, load); err != nil {
			return fmt.Errorf("load community extension %s: %w", name, err)
		}

		s.markExtLoaded(name)
	}

	return nil
}

// LoadPRQL installs and loads the prql extension. On failure it returns an
// error wrapping ErrPRQLUnavailable that says why, with the install error as
// the cause. A failure is kept for the life of the session, so a preview does
// not retry the download on every refresh.
func (s *Session) LoadPRQL(ctx context.Context) error {
	if s != nil {
		s.mu.Lock()
		err := s.prqlErr
		s.mu.Unlock()
		if err != nil {
			return err
		}
	}
	err := s.InstallAndLoadCommunityExtensions(ctx, []string{PRQLExtension})
	if err == nil {
		return nil
	}
	err = fmt.Errorf("%w: the prql extension could not be installed for DuckDB %s. Use a SQL query instead (cause: %w)",
		ErrPRQLUnavailable, LibraryVersion(), err)
	if s != nil && ctx.Err() == nil {
		s.mu.Lock()
		s.prqlErr = err
		s.mu.Unlock()
	}
	return err
}
