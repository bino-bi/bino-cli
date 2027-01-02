package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/mcp"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/plugin"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	embedkinds "bino.bi/bino/internal/report/embed"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/report/sqlgen"
	"bino.bi/bino/internal/runtimecfg"
	"bino.bi/bino/internal/schema"
	"bino.bi/bino/internal/version"
	"bino.bi/bino/pkg/duckdb"
)

// --- introspect-draft -------------------------------------------------------

type lspIntrospectResult struct {
	Version     string                   `json:"version"`
	Columns     []datasource.ProbeColumn `json:"columns"`
	Sheets      []string                 `json:"sheets,omitempty"`
	SampleRows  []map[string]any         `json:"sampleRows"`
	Truncated   bool                     `json:"truncated"`
	DetectedCSV *datasource.DetectedCSV  `json:"detectedCsv,omitempty"`
	Values      map[string][]string      `json:"values,omitempty"`
	Error       string                   `json:"error,omitempty"`
}

func newLSPIntrospectDraftCommand() *cobra.Command {
	var (
		specFile string
		baseDir  string
		sheet    string
		limit    int
	)
	cmd := &cobra.Command{
		Use:   "introspect-draft <directory>",
		Short: "Introspect a not-yet-registered data source (schema, types, sample rows)",
		Long:  "Reads a DataSource spec (from --spec-file or stdin) and returns its columns, types, a row sample, detected CSV options and Excel sheet names. Used by the DataSource wizard.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			specJSON, err := readFileOrStdin(cmd, specFile)
			if err != nil {
				return outputJSON(cmd.OutOrStdout(), lspIntrospectResult{
					Version: version.Version, Columns: []datasource.ProbeColumn{}, SampleRows: []map[string]any{},
					Error: fmt.Sprintf("read spec: %v", err),
				})
			}
			return runLSPIntrospectDraft(cmd.Context(), args[0], baseDir, specJSON, sheet, limit, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&specFile, "spec-file", "-", "Path to a JSON spec file, or '-' for stdin")
	cmd.Flags().StringVar(&baseDir, "base-dir", "", "Directory to resolve relative paths against (default: project root)")
	cmd.Flags().StringVar(&sheet, "sheet", "", "Excel sheet name to read")
	cmd.Flags().IntVar(&limit, "limit", 100, "Maximum number of sample rows")
	return cmd
}

func runLSPIntrospectDraft(ctx context.Context, dir, baseDir string, specJSON []byte, sheet string, limit int, out io.Writer) error {
	result := lspIntrospectResult{Version: version.Version, Columns: []datasource.ProbeColumn{}, SampleRows: []map[string]any{}}

	absDir, err := resolveProjectRootForLSP(dir)
	if err != nil {
		result.Error = fmt.Sprintf("resolve project root: %v", err)
		return outputJSON(out, result)
	}
	if baseDir == "" {
		baseDir = absDir
	}

	// Sibling documents let database sources resolve their ConnectionSecret.
	docs, _ := config.LoadDirWithOptions(ctx, absDir, config.LoadOptions{Lenient: true}) //nolint:errcheck // lenient load; the wizard works with whatever parses
	docs, _ = config.ResolveForIntrospection(docs)

	opts, err := duckdb.DefaultOptions()
	if err != nil {
		result.Error = err.Error()
		return outputJSON(out, result)
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		result.Error = err.Error()
		return outputJSON(out, result)
	}
	defer session.Close() //nolint:errcheck // teardown of an ephemeral in-memory session

	res, err := datasource.Probe(ctx, session, datasource.ProbeRequest{
		SpecJSON: specJSON,
		BaseDir:  baseDir,
		Docs:     docs,
		Sheet:    sheet,
		Limit:    limit,
	})
	if err != nil {
		result.Error = err.Error()
		return outputJSON(out, result)
	}
	result.Columns = res.Columns
	result.Sheets = res.Sheets
	result.SampleRows = res.SampleRows
	result.Truncated = res.Truncated
	result.DetectedCSV = res.DetectedCSV
	result.Values = res.Values
	return outputJSON(out, result)
}

// --- typed-select -----------------------------------------------------------

type lspTypedSelectResult struct {
	Version string   `json:"version"`
	SQL     string   `json:"sql"`
	Aliases []string `json:"aliases"`
	// YAML is the spec of the DataSet when the request has a mapping.
	YAML  string `json:"yaml,omitempty"`
	Error string `json:"error,omitempty"`
}

func newLSPTypedSelectCommand() *cobra.Command {
	var payloadFile string
	cmd := &cobra.Command{
		Use:   "typed-select",
		Short: "Generate a column-aware SELECT statement",
		Long:  "Reads a request {source, columns, pretty, castMode} or {source, where, mapping} (from --payload-file or stdin) and returns the generated SQL, or the YAML of the mapping. Used by the wizard's live preview as a daemon fallback.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			payloadJSON, err := readFileOrStdin(cmd, payloadFile)
			if err != nil {
				return outputJSON(cmd.OutOrStdout(), lspTypedSelectResult{Version: version.Version, Error: fmt.Sprintf("read payload: %v", err)})
			}
			var req struct {
				Source   string          `json:"source"`
				Columns  []sqlgen.Column `json:"columns"`
				Pretty   bool            `json:"pretty"`
				CastMode string          `json:"castMode"`
				Where    map[string]any  `json:"where"`
				Mapping  map[string]any  `json:"mapping"`
			}
			if err := json.Unmarshal(payloadJSON, &req); err != nil {
				return outputJSON(cmd.OutOrStdout(), lspTypedSelectResult{Version: version.Version, Error: fmt.Sprintf("parse payload: %v", err)})
			}
			if req.Mapping != nil {
				result := lspTypedSelectResult{Version: version.Version}
				if result.YAML, err = schema.MappingYAML(req.Source, req.Where, req.Mapping); err != nil {
					result.Error = err.Error()
				}
				return outputJSON(cmd.OutOrStdout(), result)
			}
			sql, aliases := sqlgen.TypedSelect(req.Source, req.Columns, sqlgen.Options{
				Pretty:   req.Pretty,
				CastMode: sqlgen.ParseCastMode(req.CastMode),
			})
			return outputJSON(cmd.OutOrStdout(), lspTypedSelectResult{Version: version.Version, SQL: sql, Aliases: aliases})
		},
	}
	cmd.Flags().StringVar(&payloadFile, "payload-file", "-", "Path to a JSON payload file, or '-' for stdin")
	return cmd
}

// --- preview-dataset --------------------------------------------------------

type lspPreviewDataSetResult struct {
	Version   string                   `json:"version"`
	Columns   []datasource.ProbeColumn `json:"columns"`
	Rows      []map[string]any         `json:"rows"`
	Truncated bool                     `json:"truncated"`
	Warnings  []string                 `json:"warnings,omitempty"`
	Error     string                   `json:"error,omitempty"`
}

func newLSPPreviewDataSetCommand() *cobra.Command {
	var payloadFile string
	cmd := &cobra.Command{
		Use:   "preview-dataset <directory>",
		Short: "Run a draft DataSet SQL or mapping against a not-yet-registered DataSource",
		Long:  "Reads a request {spec, sourceName, sql, baseDir, sheet, limit}, or with where and mapping instead of sql (from --payload-file or stdin), registers the draft DataSource as a view, runs the query, and returns a sample of result rows. Used by the wizard's \"Preview dataset\" action as a daemon fallback.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payloadJSON, err := readFileOrStdin(cmd, payloadFile)
			if err != nil {
				return outputJSON(cmd.OutOrStdout(), lspPreviewDataSetResult{Version: version.Version, Columns: []datasource.ProbeColumn{}, Rows: []map[string]any{}, Error: fmt.Sprintf("read payload: %v", err)})
			}
			return runLSPPreviewDataSet(cmd.Context(), args[0], payloadJSON, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&payloadFile, "payload-file", "-", "Path to a JSON payload file, or '-' for stdin")
	return cmd
}

func runLSPPreviewDataSet(ctx context.Context, dir string, payloadJSON []byte, out io.Writer) error {
	result := lspPreviewDataSetResult{Version: version.Version, Columns: []datasource.ProbeColumn{}, Rows: []map[string]any{}}

	var req struct {
		Spec       json.RawMessage `json:"spec"`
		SourceName string          `json:"sourceName"`
		SQL        string          `json:"sql"`
		Where      map[string]any  `json:"where"`
		Mapping    map[string]any  `json:"mapping"`
		BaseDir    string          `json:"baseDir"`
		Sheet      string          `json:"sheet"`
		Limit      int             `json:"limit"`
	}
	if err := json.Unmarshal(payloadJSON, &req); err != nil {
		result.Error = fmt.Sprintf("parse payload: %v", err)
		return outputJSON(out, result)
	}

	absDir, err := resolveProjectRootForLSP(dir)
	if err != nil {
		result.Error = fmt.Sprintf("resolve project root: %v", err)
		return outputJSON(out, result)
	}
	baseDir := req.BaseDir
	if baseDir == "" {
		baseDir = absDir
	}

	// The plugins bring their DuckDB macros, which a DataSet query may call.
	_, stopPlugins := loadLSPKindProvider(ctx, absDir)
	defer stopPlugins()

	// Sibling documents let database sources resolve their ConnectionSecret.
	docs, _ := config.LoadDirWithOptions(ctx, absDir, config.LoadOptions{Lenient: true}) //nolint:errcheck // lenient load; the wizard works with whatever parses
	docs, _ = config.ResolveForIntrospection(docs)

	opts, err := duckdb.DefaultOptions()
	if err != nil {
		result.Error = err.Error()
		return outputJSON(out, result)
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		result.Error = err.Error()
		return outputJSON(out, result)
	}
	defer session.Close() //nolint:errcheck // teardown of an ephemeral in-memory session

	preview := datasource.PreviewRequest{
		SpecJSON:   req.Spec,
		SourceName: req.SourceName,
		SQL:        req.SQL,
		BaseDir:    baseDir,
		Docs:       docs,
		Sheet:      req.Sheet,
		Limit:      req.Limit,
	}
	var res *datasource.PreviewResult
	if req.Mapping != nil {
		res, err = dataset.PreviewMapping(ctx, session, preview, req.Where, req.Mapping)
	} else {
		res, err = datasource.PreviewDataSet(ctx, session, preview)
	}
	if err != nil {
		result.Error = err.Error()
		return outputJSON(out, result)
	}
	result.Columns = res.Columns
	result.Rows = res.Rows
	result.Truncated = res.Truncated
	result.Warnings = res.Warnings
	return outputJSON(out, result)
}

// --- dataset-schema ---------------------------------------------------------

type lspDatasetSchemaResult struct {
	Version string                   `json:"version"`
	Columns []dataset.StandardColumn `json:"columns"`
	// Mapping says that this build takes a mapping. Older ones know only SQL.
	Mapping bool `json:"mapping"`
}

func newLSPDatasetSchemaCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "dataset-schema",
		Short: "Print the canonical dataset schema (standard columns)",
		Long:  "Returns the standard dataset columns (name, kind, group, pair) the wizard maps source columns onto. Static; needs no project directory.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return outputJSON(cmd.OutOrStdout(), lspDatasetSchemaResult{Version: version.Version, Columns: dataset.StandardColumns(), Mapping: true})
		},
	}
}

// --- kinds ------------------------------------------------------------------

type lspKindInfo struct {
	Name       string `json:"name"`
	Category   string `json:"category"`
	Embeddable bool   `json:"embeddable"`
}

type lspKindsResult struct {
	Version string        `json:"version"`
	Kinds   []lspKindInfo `json:"kinds"`
}

func newLSPKindsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "kinds",
		Short: "Print every manifest kind with its capability category and render-embeddable flag",
		Long:  "Returns each built-in manifest kind, its capability category, and whether it renders standalone as a component (the single authority, internal/report/embed). The extension derives category and render-embeddable membership from these served fields. Subprocess fallback for the daemon's /kinds endpoint; needs no project directory.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			reg := plugin.NewRegistry()
			agg := plugin.NewSchemaAggregator(reg)
			if err := agg.Build(cmd.Context()); err != nil {
				return fmt.Errorf("building schema: %w", err)
			}
			names := agg.KindNames()
			kinds := make([]lspKindInfo, 0, len(names))
			for _, n := range names {
				category, ok := embedkinds.BuiltinCategory(n)
				if !ok {
					category = reg.CategorizeKind(n).CapabilityCategory()
				}
				kinds = append(kinds, lspKindInfo{Name: n, Category: category, Embeddable: embedkinds.IsEmbeddable(n)})
			}
			return outputJSON(cmd.OutOrStdout(), lspKindsResult{Version: version.Version, Kinds: kinds})
		},
	}
}

// --- create -----------------------------------------------------------------

// lspCreateResult reports the outcome of `lsp-helper create`. On success it
// names the file written (and whether it was created or appended); on a schema
// failure it carries the per-issue diagnostics and writes nothing - mirroring
// the edit command so the GUI can surface the diagnostics instead of opening a
// non-existent file.
type lspCreateResult struct {
	OK          bool                `json:"ok"`
	File        string              `json:"file,omitempty"`
	Action      string              `json:"action,omitempty"`
	Diagnostics []lspEditDiagnostic `json:"diagnostics"`
	Error       string              `json:"error,omitempty"`
	Version     string              `json:"version"`
}

func newLSPCreateCommand() *cobra.Command {
	var payloadFile string
	cmd := &cobra.Command{
		Use:   "create <directory>",
		Short: "Create a new manifest of any kind from a spec object",
		Long:  "Reads a request {kind, name, spec, description?, file?} (from --payload-file or stdin), builds the apiVersion/kind/metadata/spec envelope, validates it against the schema, and writes it atomically - auto-placing the file by project convention unless `file` is given. A non-empty diagnostics list means the manifest was rejected and nothing was written. Used by the Design-mode Add-element palette.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payloadJSON, err := readFileOrStdin(cmd, payloadFile)
			if err != nil {
				return outputJSON(cmd.OutOrStdout(), lspCreateResult{Version: version.Version, Diagnostics: []lspEditDiagnostic{}, Error: fmt.Sprintf("read payload: %v", err)})
			}
			return runLSPCreate(cmd.Context(), args[0], payloadJSON, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&payloadFile, "payload-file", "-", "Path to a JSON payload file, or '-' for stdin")
	return cmd
}

func runLSPCreate(ctx context.Context, dir string, payloadJSON []byte, out io.Writer) error {
	result := lspCreateResult{Version: version.Version, Diagnostics: []lspEditDiagnostic{}}

	var in mcp.CreateManifestInput
	if err := json.Unmarshal(payloadJSON, &in); err != nil {
		result.Error = fmt.Sprintf("parse payload: %v", err)
		return outputJSON(out, result)
	}

	absDir, err := resolveProjectRootForLSP(dir)
	if err != nil {
		result.Error = fmt.Sprintf("resolve project root: %v", err)
		return outputJSON(out, result)
	}

	res, err := newCLIAuthoring(absDir, nil).CreateManifest(ctx, in)
	if err != nil {
		// A schema failure is reported as per-issue diagnostics (nothing was
		// written); any other error (e.g. duplicate name) is surfaced verbatim.
		if issues := schema.GetValidationIssues(err); len(issues) > 0 {
			for _, issue := range issues {
				msg := issue.Message
				if issue.Path != "" && issue.Path != "(root)" {
					msg = issue.Path + ": " + issue.Message
				}
				result.Diagnostics = append(result.Diagnostics, lspEditDiagnostic{Message: msg, Severity: "error"})
			}
		} else {
			result.Error = err.Error()
		}
		return outputJSON(out, result)
	}

	result.OK = true
	result.File = res.File
	result.Action = res.Action
	return outputJSON(out, result)
}

// --- scaffold ---------------------------------------------------------------

type scaffoldConnection struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Schema   string `json:"schema"`
	User     string `json:"user"`
	Secret   string `json:"secret"`
}

type scaffoldDataSource struct {
	Name             string              `json:"name"`
	Description      string              `json:"description"`
	Type             string              `json:"type"`
	Path             string              `json:"path"`
	Sheet            string              `json:"sheet"`
	Range            string              `json:"range"`
	Locale           string              `json:"locale"`
	Delimiter        string              `json:"delimiter"`
	Header           *bool               `json:"header"`
	SkipRows         int                 `json:"skipRows"`
	Thousands        string              `json:"thousands"`
	DecimalSeparator string              `json:"decimalSeparator"`
	DateFormat       string              `json:"dateFormat"`
	ColumnNames      []string            `json:"columnNames"`
	Columns          map[string]string   `json:"columns"`
	Ephemeral        *bool               `json:"ephemeral"`
	Connection       *scaffoldConnection `json:"connection"`
	Query            string              `json:"query"`
	Gateway          string              `json:"gateway"`
}

type scaffoldDataSet struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	CastMode    string          `json:"castMode"`
	Pretty      bool            `json:"pretty"`
	Columns     []sqlgen.Column `json:"columns"`
	// SQL, when non-empty, is the user-edited query to write verbatim; the
	// column-based typed SELECT is only generated when it is blank.
	SQL string `json:"sql"`
	// Where and Mapping are those of the DataSet. They go without SQL and Columns.
	Where   map[string]any `json:"where"`
	Mapping map[string]any `json:"mapping"`
	// The other fields of a DataSet are written as they are.
	Derive    map[string]schema.DeriveDeclaration `json:"derive"`
	Assert    map[string]schema.ShiftDeclaration  `json:"assert"`
	Period    any                                 `json:"period"`
	Periods   map[string]any                      `json:"periods"`
	Constants map[string]any                      `json:"constants"`
}

// UnmarshalJSON refuses a field that nothing writes, so it is not lost in silence.
func (ds *scaffoldDataSet) UnmarshalJSON(data []byte) error {
	type fields scaffoldDataSet
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode((*fields)(ds)); err != nil {
		return fmt.Errorf("dataSet: %w. Write a DataSet with other fields with create_manifest", err)
	}
	return nil
}

type scaffoldPayload struct {
	DataSource scaffoldDataSource `json:"dataSource"`
	DataSet    *scaffoldDataSet   `json:"dataSet"`
}

type scaffoldFileResult struct {
	Path     string `json:"path"`
	Appended bool   `json:"appended"`
}

type lspScaffoldResult struct {
	OK    bool                 `json:"ok"`
	Files []scaffoldFileResult `json:"files"`
	// Warnings are about the source of a mapping.
	Warnings []string `json:"warnings,omitempty"`
	// Todo says why the DataSet is not written and what to ask the author.
	Todo    string `json:"todo,omitempty"`
	Error   string `json:"error,omitempty"`
	Version string `json:"version"`
}

func newLSPScaffoldCommand() *cobra.Command {
	var payloadFile string
	cmd := &cobra.Command{
		Use:   "scaffold <directory>",
		Short: "Create DataSource and DataSet manifests from a wizard payload",
		Long:  "Reads a scaffold payload (from --payload-file or stdin) and writes a DataSource (and optionally a typed-SELECT DataSet) manifest into the project.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payloadJSON, err := readFileOrStdin(cmd, payloadFile)
			if err != nil {
				return outputJSON(cmd.OutOrStdout(), lspScaffoldResult{Version: version.Version, Files: []scaffoldFileResult{}, Error: fmt.Sprintf("read payload: %v", err)})
			}
			return runLSPScaffold(cmd.Context(), args[0], payloadJSON, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&payloadFile, "payload-file", "-", "Path to a JSON payload file, or '-' for stdin")
	return cmd
}

func runLSPScaffold(ctx context.Context, dir string, payloadJSON []byte, out io.Writer) error {
	absDir, err := resolveProjectRootForLSP(dir)
	if err != nil {
		return outputJSON(out, lspScaffoldResult{Version: version.Version, Files: []scaffoldFileResult{}, Error: fmt.Sprintf("resolve project root: %v", err)})
	}

	var payload scaffoldPayload
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		return outputJSON(out, lspScaffoldResult{Version: version.Version, Files: []scaffoldFileResult{}, Error: fmt.Sprintf("parse payload: %v", err)})
	}

	return outputJSON(out, scaffoldManifests(ctx, absDir, payload, false))
}

// scaffoldManifests writes a DataSource (and optional DataSet) from a parsed
// payload into absDir, choosing file placement by project convention. It is
// shared by the lsp-helper `scaffold` command and the MCP scaffold_source tool.
// With contain set (the MCP tool) it refuses a target that a symlink takes
// out of absDir.
func scaffoldManifests(ctx context.Context, absDir string, payload scaffoldPayload, contain bool) lspScaffoldResult {
	result := lspScaffoldResult{Version: version.Version, Files: []scaffoldFileResult{}}

	if payload.DataSource.Name == "" {
		result.Error = "dataSource.name is required"
		return result
	}

	manifests, _ := ScanManifests(ctx, absDir) //nolint:errcheck // best-effort listing; an unreadable tree yields no matches

	// --- DataSource ---
	dsPattern := DetectFilePattern(manifests, schema.KindDataSource)
	dsPath := SuggestOutputPath(absDir, dsPattern, payload.DataSource.Name, schema.KindDataSource)
	dsAppended := dsPattern.Mode == "multi-document"
	if contain {
		if _, err := pathutil.ResolveInRoot(absDir, dsPath); err != nil {
			result.Error = fmt.Sprintf("write datasource: %v", err)
			return result
		}
	}
	dsDir := filepath.Dir(filepath.Join(absDir, dsPath))
	payload.DataSource.Path = fromProjectRoot(absDir, dsDir, payload.DataSource.Path)
	dsDoc := buildDataSourceDocument(dataSourceManifestFromPayload(payload.DataSource, dsDir))

	// A DataSet with a fault stops here, before the DataSource is written.
	var dsetDoc *schema.Document
	if payload.DataSet != nil {
		var err error
		if dsetDoc, err = scaffoldedDataSet(payload.DataSource.Name, *payload.DataSet); err != nil {
			result.Error = err.Error()
			return result
		}
		if dsetDoc == nil {
			result.Todo = mappingTodo(ctx, absDir, dsDir, dsDoc, payload.DataSet.Name)
		} else if len(payload.DataSet.Mapping) > 0 {
			if result.Warnings, err = checkScaffoldedMapping(ctx, absDir, dsDir, dsDoc, *payload.DataSet); err != nil {
				result.Error = err.Error()
				return result
			}
		}
	}

	if err := WriteSchemaDocument(dsDoc, absDir, dsPath, dsAppended, io.Discard); err != nil {
		result.Error = fmt.Sprintf("write datasource: %v", err)
		return result
	}
	result.Files = append(result.Files, scaffoldFileResult{Path: dsPath, Appended: dsAppended})

	// --- DataSet (optional) ---
	if dsetDoc != nil {
		dsetPattern := DetectFilePattern(manifests, schema.KindDataSet)
		dsetPath := SuggestOutputPath(absDir, dsetPattern, payload.DataSet.Name, schema.KindDataSet)
		dsetAppended := dsetPattern.Mode == "multi-document"
		if contain {
			if _, err := pathutil.ResolveInRoot(absDir, dsetPath); err != nil {
				result.Error = fmt.Sprintf("write dataset: %v", err)
				return result
			}
		}
		if err := WriteSchemaDocument(dsetDoc, absDir, dsetPath, dsetAppended, io.Discard); err != nil {
			// The DataSource was written successfully; surface the error but keep it.
			result.Error = fmt.Sprintf("write dataset: %v", err)
			return result
		}
		result.Files = append(result.Files, scaffoldFileResult{Path: dsetPath, Appended: dsetAppended})
	}

	result.OK = true
	return result
}

// scaffoldedDataSet returns the DataSet of a payload, or nil when the payload
// does not say how to fill it.
func scaffoldedDataSet(source string, ds scaffoldDataSet) (*schema.Document, error) {
	data := DataSetManifestData{Name: ds.Name, Description: ds.Description}
	query := strings.TrimSpace(ds.SQL)
	switch {
	case len(ds.Mapping) > 0 || ds.Where != nil:
		if query != "" || len(ds.Columns) > 0 {
			return nil, fmt.Errorf("dataSet: use either mapping or sql and columns, not both")
		}
		data.Source, data.Where, data.Mapping = source, ds.Where, ds.Mapping
	case query == "" && len(ds.Columns) == 0:
		return nil, ValidateName(ds.Name)
	default:
		// Honor an explicitly edited SQL from the wizard; otherwise regenerate
		// the typed SELECT from the column selection.
		if query == "" {
			query, _ = sqlgen.TypedSelect(source, ds.Columns, sqlgen.Options{
				Pretty:   ds.Pretty,
				CastMode: sqlgen.ParseCastMode(ds.CastMode),
			})
		}
		data.Query, data.Dependencies = query, []string{source}
	}
	doc := buildDataSetDocument(data)
	if set, ok := doc.Spec.(*schema.DataSetSpec); ok {
		set.Derive, set.Assert, set.Period, set.Periods, set.Constants = ds.Derive, ds.Assert, ds.Period, ds.Periods, ds.Constants
	}
	_, err := renderValidDocument(doc)
	return doc, err
}

// onDraftSource calls read with the spec of a DataSource that is not written yet
// and a session that only it uses.
func onDraftSource(ctx context.Context, absDir string, source *schema.Document, read func(ctx context.Context, session *duckdb.Session, specJSON []byte, docs []config.Document) error) error {
	specJSON, err := specJSONOf(source)
	if err != nil {
		return err
	}
	if limit := runtimecfg.Current().MaxQueryDuration; limit > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	// Sibling documents let database sources resolve their ConnectionSecret.
	docs, _ := config.LoadDirWithOptions(ctx, absDir, config.LoadOptions{Lenient: true}) //nolint:errcheck // lenient load; the wizard works with whatever parses
	docs, _ = config.ResolveForIntrospection(docs)
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		return err
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		return err
	}
	defer session.Close() //nolint:errcheck // teardown of an ephemeral in-memory session
	return read(ctx, session, specJSON, docs)
}

// specJSONOf returns the spec of a document as JSON, as a reader of its file
// gets it.
func specJSONOf(doc *schema.Document) ([]byte, error) {
	text, err := yaml.Marshal(doc.Spec)
	if err != nil {
		return nil, err
	}
	var fields any
	if err := yaml.Unmarshal(text, &fields); err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}

// checkScaffoldedMapping runs a mapping on its source and returns the warnings. A
// fault of the mapping is an error. When the source cannot be read now, for
// example without access to the database, this is only a warning.
func checkScaffoldedMapping(ctx context.Context, absDir, dsDir string, source *schema.Document, ds scaffoldDataSet) (warnings []string, err error) {
	err = onDraftSource(ctx, absDir, source, func(ctx context.Context, session *duckdb.Session, specJSON []byte, docs []config.Document) error {
		res, err := dataset.PreviewMapping(ctx, session, datasource.PreviewRequest{
			SpecJSON: specJSON, SourceName: source.Metadata.Name, BaseDir: dsDir, Docs: docs, Limit: 1,
		}, ds.Where, ds.Mapping)
		if err == nil {
			warnings = res.Warnings
		}
		return err
	})
	return mappingCheckResult(warnings, err)
}

// mappingTodo says what is missing for the DataSet name, with the columns and the
// values of the source to pick from. Nobody guesses which of them is the plan: a
// wrong guess gives a wrong variance.
func mappingTodo(ctx context.Context, absDir, dsDir string, source *schema.Document, name string) string {
	columns := "Look at the columns of the source."
	err := onDraftSource(ctx, absDir, source, func(ctx context.Context, session *duckdb.Session, specJSON []byte, docs []config.Document) error {
		res, err := datasource.Probe(ctx, session, datasource.ProbeRequest{SpecJSON: specJSON, BaseDir: dsDir, Docs: docs, Limit: 1})
		if err != nil {
			return err
		}
		texts := make([]string, len(res.Columns))
		for i, c := range res.Columns {
			texts[i] = c.Name
			if values := res.Values[c.Name]; len(values) > 0 {
				texts[i] += " (" + strings.Join(values, ", ") + ")"
			}
		}
		columns = "The source has the columns " + strings.Join(texts, ", ") + "."
		return nil
	})
	if err != nil {
		columns = fmt.Sprintf("The source cannot be read now: %v.", err)
	}
	return fmt.Sprintf("The DataSet %s is not written, because it has no mapping. %s Ask the author which column has the numbers, and which column or which value of a column is the actual (ac1), the plan (pl1), the forecast (fc1) or a previous period (pp1). "+
		"Do not guess it from a name. Then write it with create_manifest: kind DataSet, spec: { source: %s, mapping: { category: <column>, date: <column>, ac1: { column: <column>, where: { <column>: <value> } } } }.", name, columns, source.Metadata.Name)
}

// fromProjectRoot returns path as an absolute path when it counts from the project
// root and names no file next to the manifest. An agent that has probed the source
// with a path from the root sends the same path here, and the file can come later.
// A variable at the start can have an absolute path as its value.
func fromProjectRoot(absDir, manifestDir, path string) string {
	if path == "" || filepath.IsAbs(path) || pathutil.IsURL(path) || strings.HasPrefix(path, "${") {
		return path
	}
	exists := func(dir string) bool {
		found, err := filepath.Glob(filepath.Join(dir, filepath.FromSlash(path)))
		return err == nil && len(found) > 0
	}
	if !exists(manifestDir) && (exists(absDir) || !strings.HasPrefix(path, "..")) {
		return filepath.Join(absDir, filepath.FromSlash(path))
	}
	return path
}

// dataSourceManifestFromPayload converts a wizard payload into DataSourceManifestData,
// rewriting an absolute file path to be relative to the target manifest directory.
func dataSourceManifestFromPayload(ds scaffoldDataSource, manifestDir string) DataSourceManifestData {
	data := DataSourceManifestData{
		Name:                ds.Name,
		Description:         ds.Description,
		Type:                parseScaffoldType(ds.Type),
		Path:                relativeManifestPath(manifestDir, ds.Path),
		Sheet:               ds.Sheet,
		Range:               ds.Range,
		CSVLocale:           ds.Locale,
		CSVDelimiter:        ds.Delimiter,
		CSVHeader:           ds.Header,
		CSVSkipRows:         ds.SkipRows,
		CSVThousands:        ds.Thousands,
		CSVDecimalSeparator: ds.DecimalSeparator,
		CSVDateFormat:       ds.DateFormat,
		CSVColumnNames:      ds.ColumnNames,
		Columns:             ds.Columns,
		Ephemeral:           ds.Ephemeral,
		DBQuery:             ds.Query,
		Gateway:             ds.Gateway,
	}
	if ds.Connection != nil {
		data.DBHost = ds.Connection.Host
		data.DBPort = ds.Connection.Port
		data.DBDatabase = ds.Connection.Database
		data.DBSchema = ds.Connection.Schema
		data.DBUser = ds.Connection.User
		data.DBSecret = ds.Connection.Secret
	}
	return data
}

// relativeManifestPath makes an absolute file path relative to the manifest
// directory so the written spec.path is portable. Non-absolute paths and URLs
// are returned unchanged.
func relativeManifestPath(manifestDir, path string) string {
	if path == "" || !filepath.IsAbs(path) {
		return path
	}
	if rel, err := filepath.Rel(manifestDir, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return path
}

func parseScaffoldType(s string) DataSourceType {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "postgres_query":
		return DataSourceTypePostgres
	case "mysql_query":
		return DataSourceTypeMySQL
	default:
		return ParseDataSourceType(s)
	}
}

// --- edit -------------------------------------------------------------------

// lspEditDiagnostic is a single schema-validation diagnostic for an edit. It
// mirrors the GUI-facing shape consumed by the Design-mode authoring client
// ({message, line, col, severity}). schema.Validate operates on the edited
// document text without source positions, so line/col are 0 (unknown).
type lspEditDiagnostic struct {
	Message  string `json:"message"`
	Line     int    `json:"line"`
	Column   int    `json:"col"`
	Severity string `json:"severity"`
}

// lspEditResult is the JSON output for the edit command. In compute mode it
// carries the rewritten file (full) and the edited document; in write mode it
// reports the written file. A non-empty diagnostics list means the edit was
// rejected and nothing was written.
type lspEditResult struct {
	OK          bool                `json:"ok"`
	Full        string              `json:"full,omitempty"`
	Edited      string              `json:"edited,omitempty"`
	File        string              `json:"file,omitempty"`
	Diagnostics []lspEditDiagnostic `json:"diagnostics"`
	Error       string              `json:"error,omitempty"`
	Version     string              `json:"version"`
}

func newLSPEditCommand() *cobra.Command {
	var payloadFile string
	cmd := &cobra.Command{
		Use:   "edit <directory>",
		Short: "Compute or write a fidelity-preserving edit, removal, or reorder of a manifest document",
		Long:  "Reads a request {file, position, op, mode, ...} (from --payload-file or stdin). op=edit applies dotted-path `patch` edits (default); op=remove deletes `paths`; op=reorder moves element `from`->`to` within the sequence at `path`. mode=compute validates and returns the rewritten file without writing; mode=write applies it atomically. Comments and key order are preserved. Used by the Design-mode authoring client.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payloadJSON, err := readFileOrStdin(cmd, payloadFile)
			if err != nil {
				return outputJSON(cmd.OutOrStdout(), lspEditResult{Version: version.Version, Diagnostics: []lspEditDiagnostic{}, Error: fmt.Sprintf("read payload: %v", err)})
			}
			return runLSPEdit(cmd.Context(), args[0], payloadJSON, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&payloadFile, "payload-file", "-", "Path to a JSON payload file, or '-' for stdin")
	return cmd
}

func runLSPEdit(ctx context.Context, dir string, payloadJSON []byte, out io.Writer) error {
	result := lspEditResult{Version: version.Version, Diagnostics: []lspEditDiagnostic{}}

	// Patch values and the append value are kept as raw JSON so object key order
	// survives into the engine (decoding into map[string]any would alphabetize it);
	// they are decoded into order-preserving yaml.Node values below.
	var req struct {
		File     string                     `json:"file"`
		Position int                        `json:"position"`
		Op       string                     `json:"op"`   // "edit" (default), "remove", "reorder", "append"
		Mode     string                     `json:"mode"` // "compute" (default) or "write"
		Content  *string                    `json:"content"`
		Patch    map[string]json.RawMessage `json:"patch"`
		Paths    []string                   `json:"paths"`
		Path     string                     `json:"path"`
		Value    json.RawMessage            `json:"value"`
		From     int                        `json:"from"`
		To       int                        `json:"to"`
	}
	if err := json.Unmarshal(payloadJSON, &req); err != nil {
		result.Error = fmt.Sprintf("parse payload: %v", err)
		return outputJSON(out, result)
	}
	if req.File == "" {
		result.Error = "file is required"
		return outputJSON(out, result)
	}
	op := req.Op
	if op == "" {
		op = "edit"
	}
	if op != "edit" && op != "remove" && op != "reorder" && op != "append" {
		result.Error = fmt.Sprintf("unknown op %q (want \"edit\", \"remove\", \"reorder\", or \"append\")", op)
		return outputJSON(out, result)
	}
	mode := req.Mode
	if mode == "" {
		mode = "compute"
	}
	if mode != "compute" && mode != "write" {
		result.Error = fmt.Sprintf("unknown mode %q (want \"compute\" or \"write\")", mode)
		return outputJSON(out, result)
	}
	pos := req.Position
	if pos == 0 {
		pos = 1
	}

	absDir, err := resolveProjectRootForLSP(dir)
	if err != nil {
		result.Error = fmt.Sprintf("resolve project root: %v", err)
		return outputJSON(out, result)
	}
	abs := req.File
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(absDir, abs)
	}
	// When the IDE has the manifest open with unsaved edits, it passes the live
	// buffer text in `content`; compute against that so the rewrite is derived
	// from what the user sees, not stale disk (no-clobber). Absent content falls
	// back to reading the file (closed-file writes, remove/reorder/append).
	var content []byte
	if req.Content != nil {
		content = []byte(*req.Content)
	} else {
		content, err = os.ReadFile(abs) //nolint:gosec // G304: path under the project root, supplied by the local IDE client
		if err != nil {
			result.Error = fmt.Sprintf("read %s: %v", req.File, err)
			return outputJSON(out, result)
		}
	}

	var full, edited string
	switch op {
	case "remove":
		if len(req.Paths) == 0 {
			result.Error = "paths is required for op=remove"
			return outputJSON(out, result)
		}
		full, edited, err = spec.RemoveYAMLPaths(string(content), pos, req.Paths)
	case "reorder":
		if req.Path == "" {
			result.Error = "path is required for op=reorder"
			return outputJSON(out, result)
		}
		full, edited, err = spec.ReorderYAMLSequence(string(content), pos, req.Path, req.From, req.To)
	case "append":
		if req.Path == "" {
			result.Error = "path is required for op=append"
			return outputJSON(out, result)
		}
		value, derr := spec.DecodeJSONValue(req.Value)
		if derr != nil {
			result.Error = fmt.Sprintf("decode value: %v", derr)
			return outputJSON(out, result)
		}
		full, edited, err = spec.AppendYAMLSequence(string(content), pos, req.Path, value)
	default:
		if len(req.Patch) == 0 {
			result.Error = "patch is required for op=edit"
			return outputJSON(out, result)
		}
		patch := make(map[string]any, len(req.Patch))
		for k, raw := range req.Patch {
			node, derr := spec.DecodeJSONValue(raw)
			if derr != nil {
				result.Error = fmt.Sprintf("decode patch %q: %v", k, derr)
				return outputJSON(out, result)
			}
			patch[k] = node
		}
		full, edited, err = spec.EditYAMLDocument(string(content), pos, patch)
	}
	if err != nil {
		result.Error = err.Error()
		return outputJSON(out, result)
	}

	// Validate the edited document; on failure return diagnostics and write nothing.
	kindProvider, stopPlugins := loadLSPKindProvider(ctx, absDir)
	defer stopPlugins()
	if verr := config.ValidateManifest(ctx, kindProvider, []byte(edited)); verr != nil {
		for _, issue := range schema.GetValidationIssues(verr) {
			msg := issue.Message
			if issue.Path != "" && issue.Path != "(root)" {
				msg = issue.Path + ": " + issue.Message
			}
			result.Diagnostics = append(result.Diagnostics, lspEditDiagnostic{Message: msg, Severity: "error"})
		}
		if len(result.Diagnostics) == 0 {
			// Non-ValidationError (e.g. schema load failure): surface verbatim.
			result.Diagnostics = append(result.Diagnostics, lspEditDiagnostic{Message: verr.Error(), Severity: "error"})
		}
		return outputJSON(out, result)
	}

	if mode == "write" {
		if err := atomicWriteFile(abs, []byte(full)); err != nil {
			result.Error = fmt.Sprintf("write %s: %v", req.File, err)
			return outputJSON(out, result)
		}
		result.OK = true
		result.File = req.File
		return outputJSON(out, result)
	}

	// compute mode: return the rewritten text without touching disk.
	result.OK = true
	result.Full = full
	result.Edited = edited
	return outputJSON(out, result)
}

// readFileOrStdin reads from path, or from the command's stdin when path is "-".
func readFileOrStdin(cmd *cobra.Command, path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(cmd.InOrStdin())
	}
	return os.ReadFile(path) //nolint:gosec // G304: path supplied by the local IDE client
}
