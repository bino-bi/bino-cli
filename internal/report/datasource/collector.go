// Package datasource provides data collection from various sources (files, S3, databases).
//
// # Context and Cancellation
//
// All public functions accept context.Context and respect cancellation:
//   - Collect() propagates context to DuckDB session and individual queries
//   - RegisterViews() creates DuckDB views for all DataSources
//   - Context cancellation stops in-flight database operations
//
// DataSources are conceptually DuckDB views. When collected, each DataSource
// is registered as a view and then queried via SELECT * FROM <name>.
// Inline sources are handled specially - their data is returned directly
// without going through DuckDB.
package datasource

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/runtimecfg"
	"bino.bi/bino/pkg/duckdb"
)

// Result captures the evaluated rows for a datasource manifest.
type Result struct {
	Name string
	Data json.RawMessage
	// DuckDBExpression is a SQL expression to register as a view directly.
	// When set, Data is empty and the caller should create a view from this expression.
	DuckDBExpression string
}

// PluginCollectResult holds the response from a plugin datasource collection.
type PluginCollectResult struct {
	JSONRows         []byte
	ColumnTypes      map[string]string
	Ephemeral        bool
	DuckDBExpression string // SQL expression to register as view directly (overrides JSONRows)
}

// PluginCollector can collect data from a plugin-provided datasource.
type PluginCollector interface {
	CollectDataSource(ctx context.Context, name string, rawSpec []byte, env map[string]string, projectRoot string) (*PluginCollectResult, error)
}

// PluginRouter finds the plugin responsible for a given datasource kind.
type PluginRouter interface {
	DataSourcePlugin(kindName string) (PluginCollector, bool)
}

// CollectOptions configures the Collect function.
type CollectOptions struct {
	// PluginRouter routes plugin datasource kinds to the owning plugin.
	// May be nil when no plugins are loaded.
	PluginRouter PluginRouter

	// ProjectRoot is the project root directory, passed to plugins.
	ProjectRoot string

	// Bound reports which DataSources the caller needs. The others are not
	// read, but for those that the SQL of a bound plugin source names. Nil
	// means all.
	Bound func(name string) bool

	// QueryLimits applies the limits of a DataSet query, BNR_MAX_QUERY_ROWS and
	// BNR_MAX_QUERY_DURATION_MS, to every source that is read from DuckDB.
	QueryLimits bool
}

// pluginExprResult is a plugin result that needs DuckDB to resolve.
type pluginExprResult struct {
	name       string
	expression string
}

// Collect evaluates all DataSource documents. Inline sources are returned
// directly, while external sources (files, databases) are registered as
// DuckDB views and queried via SELECT * FROM <name>.
//
// Non-fatal errors are returned as diagnostics so the preview can stay responsive.
//
// Context cancellation is checked:
//   - At function entry
//   - Before opening the DuckDB session
//   - Before each query execution
//
// The DuckDB session is closed when the function returns, regardless of
// whether it completed normally or was canceled.
func Collect(ctx context.Context, docs []config.Document, opts *CollectOptions) ([]Result, []Diagnostic, error) {
	// Check for cancellation at entry
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	var (
		diags        []Diagnostic
		results      []Result
		externalDocs []datasourceItem
	)

	var pluginExprResults []pluginExprResult

	bound, gatewayRead := func(string) bool { return true }, gatewayReadBy(docs)
	if opts != nil && opts.Bound != nil {
		bound, gatewayRead = opts.Bound, opts.Bound
	}

	// Collect all DataSource documents and separate inline from external
	for _, doc := range docs {
		// Route plugin datasource kinds to their owning plugin.
		if doc.Kind != "DataSource" {
			if opts != nil && opts.PluginRouter != nil {
				if p, ok := opts.PluginRouter.DataSourcePlugin(doc.Kind); ok {
					result, err := collectFromPlugin(ctx, p, doc, opts.ProjectRoot)
					if err != nil {
						diags = append(diags, diagnostic(doc.Name, "plugin", err))
						continue
					}
					if result.DuckDBExpression != "" {
						// Plugin returned a SQL expression - needs DuckDB to resolve.
						pluginExprResults = append(pluginExprResults, pluginExprResult{
							name:       result.Name,
							expression: result.DuckDBExpression,
						})
					} else {
						results = append(results, result)
					}
				}
			}
			continue
		}
		if !bound(doc.Name) {
			continue
		}

		spec, err := parseSpec(doc.Raw)
		if err != nil {
			diags = append(diags, diagnostic(doc.Name, "spec", err))
			continue
		}

		baseDir := filepath.Dir(doc.File)
		spec.Name = doc.Name
		spec.BaseDir = baseDir

		// Handle inline sources directly - no DuckDB needed
		if spec.Type == sourceTypeInline {
			data, err := spec.inlinePayload()
			if err != nil {
				diags = append(diags, diagnostic(doc.Name, "inline", err))
				continue
			}
			results = append(results, Result{Name: doc.Name, Data: data})
			continue
		}

		// A gateway source nothing reads gets no view (see RegisterViews).
		if spec.Type == sourceTypeGateway && !gatewayRead(doc.Name) {
			continue
		}

		// External source - will need DuckDB
		externalDocs = append(externalDocs, datasourceItem{
			name: doc.Name,
			spec: spec,
			doc:  doc,
		})
	}

	docs, pluginExprResults = readFor(bound, docs, pluginExprResults)

	// If no external sources, we're done
	if len(externalDocs) == 0 && len(pluginExprResults) == 0 {
		return results, diags, nil
	}

	// Check for cancellation before opening database session
	if err := ctx.Err(); err != nil {
		return results, diags, err
	}

	dbOpts, err := duckdb.DefaultOptions()
	if err != nil {
		return results, diags, fmt.Errorf("duckdb options: %w", err)
	}

	session, err := duckdb.OpenSession(ctx, dbOpts)
	if err != nil {
		return results, diags, fmt.Errorf("duckdb open: %w", err)
	}
	defer session.Close() //nolint:errcheck // teardown of an ephemeral in-memory session

	// Register external DataSources as views
	// Note: inline sources are handled directly above and don't need views here
	viewDiags, err := RegisterViews(ctx, session, docs, viewOptions(opts, pluginExprResults))
	if err != nil {
		return results, append(diags, viewDiags...), err
	}

	// Track which datasources failed view creation
	failedViews := make(map[string]bool)
	for _, d := range viewDiags {
		failedViews[d.Datasource] = true
	}
	diags = append(diags, viewDiags...)

	var limits runtimecfg.Config // the zero value has no limits
	if opts != nil && opts.QueryLimits {
		limits = runtimecfg.Current()
	}

	// Query each view to get the data (skip ones that failed to create)
	db := session.DB()

	for _, ds := range externalDocs {
		// Skip if view creation failed
		if failedViews[ds.name] {
			continue
		}

		// Check for cancellation before each query
		if err := ctx.Err(); err != nil {
			return results, diags, err
		}

		data, err := queryViewWithin(ctx, db, session, ds.name, limits)
		if err != nil {
			diags = append(diags, diagnostic(ds.name, "query", err))
			continue
		}

		results = append(results, Result{Name: ds.name, Data: data})
	}

	// Register and query plugin DuckDB expression views.
	for _, pe := range pluginExprResults {
		if err := ctx.Err(); err != nil {
			return results, diags, err
		}
		viewSQL := fmt.Sprintf("CREATE OR REPLACE VIEW %q AS SELECT * FROM (%s)", pe.name, pe.expression) //nolint:gosec // G201: expression is from trusted plugin, not user input
		if _, err := db.ExecContext(ctx, viewSQL); err != nil {
			diags = append(diags, diagnostic(pe.name, "plugin-expression", err))
			continue
		}
		if !bound(pe.name) {
			continue
		}
		data, err := queryViewWithin(ctx, db, session, pe.name, limits)
		if err != nil {
			diags = append(diags, diagnostic(pe.name, "plugin-expression-query", err))
			continue
		}
		results = append(results, Result{Name: pe.name, Data: data})
	}

	return results, diags, nil
}

// viewOptions returns the options for the views of a Collect call. exprs is the
// SQL of the plugin sources that run after them.
func viewOptions(opts *CollectOptions, exprs []pluginExprResult) *ViewsOptions {
	if opts == nil || opts.Bound == nil {
		return nil
	}
	return &ViewsOptions{GatewayAll: true, Secrets: len(exprs) > 0}
}

// readFor returns docs and exprs without the sources that neither are bound nor
// have their name in the SQL of a plugin source that is needed.
func readFor(bound func(name string) bool, docs []config.Document, exprs []pluginExprResult) ([]config.Document, []pluginExprResult) {
	var texts []string
	read := func(name string) bool { return bound(name) || namedIn(texts, name) }
	for i, pe := range slices.Backward(exprs) { // the SQL can only read the ones before it
		if read(pe.name) {
			texts = append(texts, pe.expression)
		} else {
			exprs = slices.Delete(exprs, i, i+1)
		}
	}
	return slices.DeleteFunc(slices.Clone(docs), func(doc config.Document) bool {
		return doc.Kind == "DataSource" && !read(doc.Name)
	}), exprs
}

type datasourceItem struct {
	name string
	spec sourceSpec
	doc  config.Document
}

// collectFromPlugin calls a plugin's CollectDataSource RPC and returns the result.
func collectFromPlugin(ctx context.Context, p PluginCollector, doc config.Document, projectRoot string) (Result, error) {
	var parsed struct {
		Spec json.RawMessage `json:"spec"`
	}
	if err := json.Unmarshal(doc.Raw, &parsed); err != nil {
		return Result{}, fmt.Errorf("extracting spec: %w", err)
	}

	collectResult, err := p.CollectDataSource(ctx, doc.Name, parsed.Spec, nil, projectRoot)
	if err != nil {
		return Result{}, err
	}

	// If the plugin returned a DuckDB expression, execute it to get rows.
	if collectResult.DuckDBExpression != "" {
		return Result{
			Name:             doc.Name,
			DuckDBExpression: collectResult.DuckDBExpression,
		}, nil
	}

	return Result{
		Name: doc.Name,
		Data: json.RawMessage(collectResult.JSONRows),
	}, nil
}
