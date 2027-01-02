// Package explorer provides a persistent DuckDB session for interactive data
// exploration in preview mode. Unlike the ephemeral sessions used during
// report rendering, this session survives across refresh cycles so users
// can run ad-hoc SQL queries against registered datasource views.
package explorer

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/pkg/duckdb"
)

// Session owns a long-lived DuckDB connection for data exploration.
// HTTP query handlers use WithDB (read lock, concurrent).
// The refresh cycle calls Refresh (write lock, exclusive).
type Session struct {
	mu      sync.RWMutex
	session *duckdb.Session
	tempDir string
	logger  logx.Logger
	docs    []config.Document
}

// NewSession opens a persistent in-memory DuckDB session for exploration.
func NewSession(ctx context.Context, logger logx.Logger) (*Session, error) {
	tmpDir, err := os.MkdirTemp("", "bino-explorer-*")
	if err != nil {
		return nil, fmt.Errorf("explorer: create temp dir: %w", err)
	}

	sess, err := duckdb.OpenSession(ctx, duckdb.Options{})
	if err != nil {
		os.RemoveAll(tmpDir)
		return nil, fmt.Errorf("explorer: open duckdb: %w", err)
	}

	// No eager extension loading: standard extensions autoload on first use
	// (autoload_known_extensions defaults to true), datasource-required ones
	// are loaded by RegisterViews during Refresh, and prql is loaded there
	// only when a dataset actually uses it. Loading everything up front made
	// explorer init slow and pulled in webdavfs, which prints raw noise to
	// stdout on LOAD.

	return &Session{
		session: sess,
		tempDir: tmpDir,
		logger:  logger,
	}, nil
}

// Refresh drops all user views, detaches external databases, and
// re-registers views from the provided documents. Called on each
// file-watcher refresh. Errors are non-fatal and logged.
func (s *Session) Refresh(ctx context.Context, docs []config.Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Duplicate data documents resolve as the artefacts' constraints select
	// them; the explorer must not serve a source the build excludes.
	docs, ambiguous := config.ResolveForIntrospection(docs)
	for _, a := range ambiguous {
		s.logger.Warnf("explorer: %v", a)
	}

	db := s.session.DB()

	// Drop all user views
	if err := dropAll(ctx, db, "VIEW", "SELECT view_name FROM duckdb_views() WHERE NOT internal"); err != nil {
		return fmt.Errorf("explorer: drop views: %w", err)
	}

	// Detach all user databases
	if err := detachUserDatabases(ctx, db); err != nil {
		return fmt.Errorf("explorer: detach databases: %w", err)
	}

	// The rows of a mapping can be in a table
	if err := dropAll(ctx, db, "TABLE", "SELECT table_name FROM duckdb_tables() WHERE starts_with(table_name, '"+dataset.ViewPrefix+"')"); err != nil {
		return fmt.Errorf("explorer: drop tables: %w", err)
	}

	// Clean temp dir for inline sources
	entries, _ := os.ReadDir(s.tempDir) //nolint:errcheck // best-effort temp cleanup; an unreadable dir leaves nothing to remove
	for _, e := range entries {
		os.Remove(fmt.Sprintf("%s/%s", s.tempDir, e.Name()))
	}

	// PRQL cannot autoload (community extension); load it only when a
	// dataset actually uses it.
	if dataset.NeedsPrql(docs) {
		if err := s.session.LoadPRQL(ctx); err != nil {
			s.logger.Warnf("explorer: prql extension: %v", err)
		}
	}

	// Re-register views from documents
	diags, err := datasource.RegisterViews(ctx, s.session, docs, &datasource.ViewsOptions{
		TempDir:           s.tempDir,
		GatewayLookupOnly: true,
		LongLived:         true,
	})
	for _, d := range diags {
		s.logger.Warnf("explorer: %v", d)
	}
	if err != nil {
		return fmt.Errorf("explorer: register views: %w", err)
	}

	// Datasets built on a view (PRQL, derive/assert) publish a query that
	// refers to it; the browser posts that query back, so the view must exist.
	for _, w := range dataset.RegisterDataSetViews(ctx, s.session, docs) {
		s.logger.Warnf("explorer: %v", w)
	}

	s.docs = docs
	return nil
}

// WithDB acquires a read lock and provides the underlying *sql.DB to the
// callback. Multiple callers can hold a read lock concurrently.
func (s *Session) WithDB(fn func(*sql.DB) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	datasource.SyncGatewayViews(context.Background(), s.session)
	return fn(s.session.DB())
}

// Docs returns the latest set of documents used in the last Refresh call.
func (s *Session) Docs() []config.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.docs
}

// Close releases the DuckDB session and removes temp files.
func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	os.RemoveAll(s.tempDir)
	if s.session != nil {
		return s.session.Close()
	}
	return nil
}

// dropAll drops every object of a kind, VIEW or TABLE, whose name the query
// list returns.
func dropAll(ctx context.Context, db *sql.DB, kind, list string) error {
	rows, err := db.QueryContext(ctx, list)
	if err != nil {
		return err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, name := range names {
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`DROP %s IF EXISTS %q`, kind, name)); err != nil {
			return err
		}
	}
	return nil
}

// detachUserDatabases detaches all non-system databases from the session.
func detachUserDatabases(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT database_name FROM duckdb_databases() WHERE NOT internal AND database_name != 'memory'")
	if err != nil {
		return err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, name := range names {
		if _, err := db.ExecContext(ctx, fmt.Sprintf("DETACH %s", name)); err != nil {
			// Log but continue - some databases may fail to detach
			continue
		}
	}
	return nil
}
