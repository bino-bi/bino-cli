// Package mcp exposes bino's introspection, validation, authoring, and build
// surface as a Model Context Protocol server. It is built once against the
// shared in-process daemon.State and served two ways: mounted on `bino daemon`
// over Streamable HTTP, and via the standalone `bino mcp` stdio entrypoint.
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	claudeplugin "bino.bi/bino/claude-plugin"
	"bino.bi/bino/internal/daemon"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/plugin"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	embedkinds "bino.bi/bino/internal/report/embed"
	tmpl "bino.bi/bino/internal/template"
	"bino.bi/bino/internal/version"
)

// Deps bundles everything the MCP server needs to serve a single project.
type Deps struct {
	State    *daemon.State
	Registry *plugin.PluginRegistry
	// ProjectRoot is the project root when State is nil.
	ProjectRoot string
	// Load, when non-nil and State is nil, opens the project State and plugin
	// registry on first use. Standalone `bino mcp` uses it so that starting the
	// server opens no DuckDB session. It returns ErrNotInitialized while the
	// root has no bino.toml.
	Load func(ctx context.Context) (*daemon.State, *plugin.PluginRegistry, error)
	// Authoring, when non-nil, enables the manifest write tools (create_manifest,
	// write_manifest, scaffold_source, init_bundle, edit_manifest). Supplied by
	// the CLI layer.
	Authoring Authoring
	// Annotations, when non-nil, enables plan_annotation, and annotate unless
	// ReadOnly is set. Supplied by the CLI layer.
	Annotations Annotations
	// LoadDraft loads the project with the files in dir on top, as
	// `bino build --overlay` does. problems say why documents are missing.
	// Without it render_draft needs the name of the report.
	LoadDraft func(ctx context.Context, dir string) (docs []config.Document, problems []error, err error)
	// Packages, when non-nil, enables the registry tools (registry_packages,
	// registry_search, registry_info, registry_auth_status, registry_add,
	// registry_update, registry_remove, registry_install) and the
	// bino://packages resource. Supplied by the CLI layer.
	Packages Packages
	// RegistryChanged, when non-nil, is called after a registry write tool has
	// changed bino.toml, bino.lock or .bino/registry/. The daemon uses it to
	// broadcast the registry-changed SSE event to editors; standalone leaves it nil.
	RegistryChanged func()
	// AllowPublish, when true, enables registry_publish, which mints an
	// immutable - possibly public - version on the registry. Off by default;
	// only the human's `bino mcp --allow-publish` / `bino daemon
	// --mcp-allow-publish` flag sets it.
	AllowPublish bool
	// Preview, when non-nil, enables preview_server_start and
	// preview_server_stop. The daemon passes the instance its /preview routes
	// manage, so editor and agent share one preview.
	Preview *daemon.PreviewProcess
	// ReadOnly, when true, serves only tools that change nothing on disk and
	// start no process: no authoring, registry, build, layout, review, publish,
	// preview or introspect_source tools, whatever the other fields hold. For a host
	// that runs bino on a tree it mounts read-only.
	ReadOnly bool
}

const serverInstructions = `bino is "Report-as-Code": pixel-perfect PDF reports defined as YAML manifests.

Schema tools:
  outline_kind(kind)     compact per-field outline of a kind's spec (start here)
  scaffold_kind(kind)    minimal YAML document for a kind, a DataSet with a mapping
  describe_kind(kind)    full JSON Schema (large, only when unclear)

DataSet fields: write source and mapping, not SQL. Left is Bino, right the source:
  source: sales_csv
  mapping:
    category: Region
    date: Month
    ac1: { column: Sales, where: { Version: Actual } }
    pl1: { column: Sales, where: { Version: Plan } }
Bino sums the slots and groups by the rest. If the request and the values do not say which one is the
plan or last year, ask, never guess. query only for averages, ratios, distinct counts, arithmetic
between columns, joins, months as columns of the source, two sources. Never query for a profit and
loss: negative costs add up right as they are. Nor to leave rows out or for month names:
period: ytd drops the months after the last actual, filter: "ac1 IS NOT NULL" on a component
the rows without an actual. Show months in a ChartTime, one per region with filter, or as
columns of a Table with interval: month, not as its rows unless asked. Keep an empty cell in
the middle and say it. German CSV: locale: de in the DataSource.
derive fills a slot from another: shift is an earlier period, cumulate a running total, rolling a
rolling sum. Set period (latest month, ytd) with it, or a Table adds up all periods; only a chart of
several periods has none. A month and its
year to date against last year are ONE DataSet:
  derive:
    pp1: { from: ac1, shift: 1 year, grain: month }
    ac2: { from: ac1, cumulate: year, grain: month }
    pp2: { from: ac2, shift: 1 year, grain: month }
  period: latest month
Table: scenarios: [pp1, ac1, pp2, ac2]. Rename AC2 and PY2 in an Internationalization:
code: <report language>, content: { global.ac2: "_AC", global.pp2: "_PY" }.
Never add up ac2 over months: dateInterval: month in a ChartTime, no period: ytd.

Typical authoring loop: outline_kind(kind) -> scaffold_kind(kind) -> get_columns to
learn a dataset's columns -> draft YAML -> validate_draft. bino's schema and
validation are your guardrails. profile_data on the DataSource shows the values to pick for a
mapping. get_rows on the DataSet shows its warnings: they name the rows that no slot takes.

Data: query_data(sql, limit?) runs one SELECT over the DataSources and DataSets by
name (no table functions, no file access); profile_data(name) gives column statistics, top
values and date gaps.

Resources:
  bino://schema          JSON Schema
  bino://schema/{kind}   spec schema for one kind
  bino://kinds           every manifest kind + its capability category
  bino://documents       project index: every document -> {kind, name, file, position}
  skill://{name}/SKILL.md  the bino/IBCS skills (skills/list, skills/get), also prompts

In a query: one row per month and identity (columns but date and slots) for derive, no WHERE
on the date with derive, and no window function for a running sum: a missing row makes it
wrong. Use bino_cum('cte', 'ac1', 'year', 'month'), bino_rolling('cte', 'ac1', '12 months', 'month').
Both do not work in query_data. bino_num(text) reads a German number, bino_month(text) a
month name.

Annotations: an Annotation document points at a component or one data point of it
(target.point holds raw dataset values) and prints a marker, a frame or an arrow.
plan_annotation(action, target, mark, title, text) checks one against the project and the
data and writes nothing. An AnnotationList child prints the numbered texts. The CLI gives the numbers. Live artefacts never show
annotations.`

// writeInstructions are about the tools that a read-only server does not have.
const writeInstructions = `

A draft that is valid is written with create_manifest or write_manifest, then build.
New data: introspect_source shows the columns of a file and their values, then
scaffold_source writes the DataSource and a DataSet with a mapping. Its todo says what to ask.

Packages: published predefs live in a registry. Before authoring a component from
scratch, registry_search for one; registry_info(spec) describes it;
registry_auth_status says whether the human must run ` + "`bino registry login`" + `.
registry_add(specs) installs packages and records them in bino.toml; registry_update,
registry_remove and registry_install change the lock the same way ` + "`bino registry`" + ` does.
The resource bino://packages lists the packages of the project (bino.lock + bino.toml).

Preview: preview_server_start(name?) starts the live preview (no system browser)
and returns its URL; with name, embedding_url shows that one document without the
preview UI. If you can drive a browser, open the URL there to look at the result;
otherwise give it to the human.

Set an Annotation with annotate(action, target, mark, title, text): it picks the file,
checks the point and says whether the mark is drawn. Do not guess the point:
list_points(component) renders the report and returns the points that component shows.

Review: when a report is ready to look at, call review_report(artefact). The person sees
the pages, clicks what should change and writes to you. This is feedback: a work item for
you, never a manifest and never printed (an Annotation is what prints). Read
list_feedback before you say a report is done. Change the manifests, call review_report
again, and resolve_feedback(id, note) an item only when the new page shows the change.

Checks: before a big change, render_draft(files) shows how the report would look and
writes nothing. Before you say a report is done, call verify_numbers (shown numbers against
the data) and lint_project. After a change, diff_builds says which pages and numbers are
different from the last review_report.`

// ErrNotInitialized is returned by Deps.Load while the project root has no bino.toml.
var ErrNotInitialized = errors.New("not a bino project yet: no bino.toml in the server root; run init_bundle to scaffold one")

// NewServer constructs the MCP server. One of deps.State or deps.Load must be
// set; deps.Registry may be nil (no plugins).
func NewServer(deps Deps) *mcpsdk.Server {
	instructions := serverInstructions
	if !deps.ReadOnly {
		instructions += writeInstructions
	}
	srv := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:    "bino",
		Title:   "bino - Report-as-Code",
		Version: version.Version,
	}, &mcpsdk.ServerOptions{
		Instructions: instructions,
		Capabilities: Capabilities(!deps.ReadOnly),
	})

	if deps.ReadOnly {
		deps.Authoring = nil
		deps.Packages = nil
		deps.Preview = nil
		deps.AllowPublish = false
	}
	h := &handlers{deps: deps}
	h.registerResources(srv)
	h.registerSkills(srv)
	h.registerReadTools(srv)
	h.registerDataTools(srv)
	h.registerSchemaTools(srv)
	h.registerAuthoringTools(srv)
	h.registerPackagesTools(srv)
	h.registerPreviewTools(srv)
	h.registerPlanAnnotationTool(srv)
	if !deps.ReadOnly {
		h.registerIntrospectTool(srv)
		h.registerBuildTool(srv)
		h.registerLayoutTool(srv)
		h.registerPointsTool(srv)
		h.registerReviewTools(srv)
		h.registerCheckTools(srv)
		h.registerAnnotateTool(srv)
		h.registerPublishTool(srv)
	}
	return srv
}

// handlers carries the shared dependencies for every resource/tool handler.
type handlers struct {
	deps Deps
}

// root returns the project root without loading the project State.
func (h *handlers) root() string {
	if h.deps.State != nil {
		return h.deps.State.ProjectRoot()
	}
	return h.deps.ProjectRoot
}

// state returns the project State, loading it on first use.
func (h *handlers) state(ctx context.Context) (*daemon.State, error) {
	if h.deps.State != nil {
		return h.deps.State, nil
	}
	st, _, err := h.deps.Load(ctx)
	return st, err
}

// draftState returns the project State. While the root has no bino.toml it
// returns a bare State without a DuckDB session instead: draft validation and
// source probes need no project, and there are no plugins yet. Call release
// when done.
func (h *handlers) draftState(ctx context.Context) (st *daemon.State, release func(), err error) {
	st, err = h.state(ctx)
	if !errors.Is(err, ErrNotInitialized) {
		return st, func() {}, err
	}
	st, err = daemon.NewState(h.root(), nil, logx.Nop())
	if err != nil {
		return nil, nil, err
	}
	return st, st.Close, nil
}

// registry returns the plugin registry, loading the project on first use. A
// folder without bino.toml has no plugins, so it yields nil there.
func (h *handlers) registry(ctx context.Context) (*plugin.PluginRegistry, error) {
	if h.deps.Load == nil || h.deps.State != nil {
		return h.deps.Registry, nil
	}
	_, reg, err := h.deps.Load(ctx)
	if errors.Is(err, ErrNotInitialized) {
		return nil, nil
	}
	return reg, err
}

// --- Resources ---

func (h *handlers) registerResources(srv *mcpsdk.Server) {
	srv.AddResource(&mcpsdk.Resource{
		Name:        "schema",
		URI:         "bino://schema",
		Title:       "Merged JSON Schema",
		Description: "The full merged JSON Schema for all manifest kinds (built-in + plugin).",
		MIMEType:    "application/json",
	}, h.readSchema)

	srv.AddResourceTemplate(&mcpsdk.ResourceTemplate{
		Name:        "schema-for-kind",
		URITemplate: "bino://schema/{kind}",
		Title:       "Schema for a kind",
		Description: "The self-contained spec schema for a single manifest kind.",
		MIMEType:    "application/json",
	}, h.readSchemaForKind)

	srv.AddResource(&mcpsdk.Resource{
		Name:        "kinds",
		URI:         "bino://kinds",
		Title:       "Manifest kinds",
		Description: "Every manifest kind and its capability category (data/layout/embeddable/artefact/config).",
		MIMEType:    "application/json",
	}, h.readKinds)

	srv.AddResource(&mcpsdk.Resource{
		Name:        "documents",
		URI:         "bino://documents",
		Title:       "Project index",
		Description: "Every document in the project: kind, name, file, and document position.",
		MIMEType:    "application/json",
	}, h.readDocuments)

	if h.deps.Packages != nil {
		srv.AddResource(&mcpsdk.Resource{
			Name:        "packages",
			URI:         "bino://packages",
			Title:       "Package dependencies",
			Description: "The project's registry packages: bino.lock merged with bino.toml [dependencies], install state, and declared params (same payload as registry_packages).",
			MIMEType:    "application/json",
		}, h.readPackages)
	}

	srv.AddResource(&mcpsdk.Resource{
		Name:        "templates",
		URI:         "bino://templates",
		Title:       "Available templates",
		Description: "Built-in and curated templates that init_bundle can scaffold from.",
		MIMEType:    "application/json",
	}, h.readTemplates)
}

// --- Skills (prompts + resources) ---

// mcpSkills lists the plugin skills served over MCP, in display order.
// bino-orchestration and bino-requirements are left out: they drive Claude
// Code specifics (subagents, AskUserQuestion) and mean nothing to other clients.
var mcpSkills = []string{"bino-concepts", "bino-authoring", "bino-ibcs", "bino-data-modeling", "bino-validation-loop", "bino-packaging"}

// registerSkills serves each skill in mcpSkills twice: as a prompt (one user
// message carrying the body, references appended) and through the MCP Skills
// extension, every file a skill:// resource with skills/list and skills/get.
// The skills are embedded, so a parse failure is a build defect and panics
// rather than silently serving fewer.
func (h *handlers) registerSkills(srv *mcpsdk.Server) {
	all, err := claudeplugin.Skills()
	if err != nil {
		panic(fmt.Sprintf("mcp: embedded plugin skills: %v", err))
	}
	byName := make(map[string]claudeplugin.Skill, len(all))
	for _, s := range all {
		byName[s.Name] = s
	}
	for _, name := range mcpSkills {
		s, ok := byName[name]
		if !ok {
			panic(fmt.Sprintf("mcp: embedded plugin skill %q not found", name))
		}
		title := strings.TrimPrefix(strings.SplitN(s.Body, "\n", 2)[0], "# ")
		srv.AddPrompt(&mcpsdk.Prompt{
			Name:        s.Name,
			Title:       title,
			Description: s.Description,
		}, func(_ context.Context, _ *mcpsdk.GetPromptRequest) (*mcpsdk.GetPromptResult, error) {
			return &mcpsdk.GetPromptResult{
				Description: s.Description,
				Messages:    []*mcpsdk.PromptMessage{{Role: "user", Content: &mcpsdk.TextContent{Text: s.Body}}},
			}, nil
		})
	}
	entries, err := SkillCatalog()
	if err != nil {
		panic(fmt.Sprintf("mcp: skill catalog: %v", err))
	}
	if err := RegisterSkills(srv, entries); err != nil {
		panic(fmt.Sprintf("mcp: skills extension: %v", err))
	}
}

func (h *handlers) readTemplates(_ context.Context, _ *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	payload := map[string]any{
		"builtin": tmpl.BuiltinNames(),
		"curated": tmpl.CuratedNames(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return rawJSONResource("bino://templates", raw), nil
}

func (h *handlers) readSchema(ctx context.Context, _ *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	agg, err := h.aggregator(ctx)
	if err != nil {
		return nil, err
	}
	return rawJSONResource("bino://schema", agg.MergedSchema()), nil
}

func (h *handlers) readSchemaForKind(ctx context.Context, req *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	kind := strings.TrimPrefix(req.Params.URI, "bino://schema/")
	if kind == "" || kind == req.Params.URI {
		return nil, mcpsdk.ResourceNotFoundError(req.Params.URI)
	}
	raw, ok, err := h.specSchemaForKind(ctx, kind)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, mcpsdk.ResourceNotFoundError(req.Params.URI)
	}
	return rawJSONResource(req.Params.URI, raw), nil
}

func (h *handlers) readKinds(ctx context.Context, _ *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	kinds, err := h.listKinds(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResource("bino://kinds", map[string]any{"kinds": kinds})
}

func (h *handlers) readDocuments(ctx context.Context, _ *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	st, err := h.state(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResource("bino://documents", st.Index())
}

func (h *handlers) readPackages(ctx context.Context, _ *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	pkgs, err := h.deps.Packages.Packages(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResource("bino://packages", registryPackagesOutput{Packages: pkgs})
}

// --- Read tools ---

// emptyInput is the input type for tools that take no arguments.
type emptyInput struct{}

// KindInfo describes a manifest kind, its capability category, and whether it
// renders standalone as a component (the designer's live canvas and the preview
// read this flag from the same authority as the render layer).
type KindInfo struct {
	Name       string `json:"name"`
	Category   string `json:"category"`
	Embeddable bool   `json:"embeddable"`
}

func (h *handlers) registerReadTools(srv *mcpsdk.Server) {
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "list_kinds",
		Title:       "List manifest kinds",
		Annotations: readOnlyTool("List manifest kinds"),
		Description: "List every manifest kind (built-in + plugin) with its capability category.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ emptyInput) (*mcpsdk.CallToolResult, listKindsOutput, error) {
		kinds, err := h.listKinds(ctx)
		if err != nil {
			return nil, listKindsOutput{}, err
		}
		return nil, listKindsOutput{Kinds: kinds}, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "describe_kind",
		Title:       "Describe a kind schema",
		Annotations: readOnlyTool("Describe a kind schema"),
		Description: "Full spec JSON Schema for one manifest kind (self-contained, with $defs). Large - up to ~20k tokens for layout kinds. Prefer outline_kind first and scaffold_kind to start a document; use this only for a shape the outline leaves ambiguous.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in describeKindInput) (*mcpsdk.CallToolResult, describeKindOutput, error) {
		raw, ok, err := h.specSchemaForKind(ctx, in.Kind)
		if err != nil {
			return nil, describeKindOutput{}, err
		}
		out := describeKindOutput{Kind: in.Kind, Found: ok}
		if ok {
			if err := json.Unmarshal(raw, &out.Schema); err != nil {
				return nil, describeKindOutput{}, fmt.Errorf("decode schema: %w", err)
			}
		}
		return nil, out, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "describe_project",
		Title:       "Describe project documents",
		Annotations: readOnlyTool("Describe project documents"),
		Description: "List every document in the project: kind, name, file, and document position.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ emptyInput) (*mcpsdk.CallToolResult, daemon.IndexResult, error) {
		st, err := h.state(ctx)
		if err != nil {
			return nil, daemon.IndexResult{}, err
		}
		return nil, st.Index(), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "describe_document",
		Title:       "Describe documents in a file",
		Annotations: readOnlyTool("Describe documents in a file"),
		Description: "List the documents (kind, name, position) declared in a single manifest file.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in describeDocumentInput) (*mcpsdk.CallToolResult, describeDocumentOutput, error) {
		st, err := h.state(ctx)
		if err != nil {
			return nil, describeDocumentOutput{}, err
		}
		idx := st.Index()
		out := describeDocumentOutput{File: in.File, Documents: []daemon.IndexDocument{}}
		for _, doc := range idx.Documents {
			if doc.File == in.File {
				out.Documents = append(out.Documents, doc)
			}
		}
		return nil, out, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "validate_project",
		Title:       "Validate project",
		Annotations: readOnlyTool("Validate project"),
		Description: "Validate the project on disk and return diagnostics. Set execute_queries to also run datasets and report data-validation warnings.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in validateProjectInput) (*mcpsdk.CallToolResult, daemon.ValidateResult, error) {
		st, err := h.state(ctx)
		if err != nil {
			return nil, daemon.ValidateResult{}, err
		}
		return nil, st.Validate(ctx, in.ExecuteQueries), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "get_columns",
		Title:       "Get dataset columns",
		Annotations: readOnlyTool("Get dataset columns"),
		Description: "Return the column names of a DataSet or DataSource. Prefix the name with '$' to force a DataSource lookup.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in getColumnsInput) (*mcpsdk.CallToolResult, daemon.ColumnsResult, error) {
		st, err := h.state(ctx)
		if err != nil {
			return nil, daemon.ColumnsResult{}, err
		}
		return nil, st.Columns(ctx, in.Name), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "get_rows",
		Title:       "Get sample rows",
		Annotations: readOnlyTool("Get sample rows"),
		Description: "Return a sample of rows from a DataSet or DataSource (default limit 100). Prefix the name with '$' to force a DataSource lookup. warnings names the rows that a mapping leaves out.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in getRowsInput) (*mcpsdk.CallToolResult, daemon.RowsResult, error) {
		limit := in.Limit
		if limit <= 0 {
			limit = 100
		}
		st, err := h.state(ctx)
		if err != nil {
			return nil, daemon.RowsResult{}, err
		}
		return nil, st.Rows(ctx, in.Name, limit), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "graph_deps",
		Title:       "Get dependency graph",
		Annotations: readOnlyTool("Get dependency graph"),
		Description: "Traverse the dependency graph from a node. direction: 'out' (dependencies), 'in' (dependents), or 'both' (default). Component nodes list the dataset columns they read in `columns` (dataset, column, role, field); column 'auto' means the engine picks it from the data.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in graphDepsInput) (*mcpsdk.CallToolResult, daemon.GraphDepsResult, error) {
		st, err := h.state(ctx)
		if err != nil {
			return nil, daemon.GraphDepsResult{}, err
		}
		return nil, st.GraphDeps(ctx, in.Kind, in.Name, in.Direction, in.MaxDepth), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "validate_draft",
		Title:       "Validate draft YAML",
		Annotations: readOnlyTool("Validate draft YAML"),
		Description: "Validate manifest YAML in memory (no disk write) and return schema/constraint diagnostics. Use this to check a draft before you write it.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in validateDraftInput) (*mcpsdk.CallToolResult, daemon.ValidateResult, error) {
		st, release, err := h.draftState(ctx)
		if err != nil {
			return nil, daemon.ValidateResult{}, err
		}
		defer release()
		diags, err := st.ValidateDraft(ctx, []byte(in.YAML))
		if err != nil {
			return nil, daemon.ValidateResult{}, err
		}
		if diags == nil {
			diags = []daemon.Diagnostic{}
		}
		return nil, daemon.ValidateResult{Valid: len(diags) == 0, Diagnostics: diags}, nil
	})
}

func (h *handlers) registerIntrospectTool(srv *mcpsdk.Server) {
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "introspect_source",
		Title:       "Probe a data source",
		Annotations: readOnlyTool("Probe a data source"),
		Description: "Probe a not-yet-registered data source (CSV/Excel/database) and return its columns, sample rows, Excel sheet names, and detected CSV options. For a file, values has all values of the columns with at most 20 of them: when they name scenarios (Actual, Plan), show them to the author and ask which one goes into which slot of the mapping. Pass the bare DataSource spec object (no apiVersion/kind/metadata).",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in introspectSourceInput) (*mcpsdk.CallToolResult, introspectSourceOutput, error) {
		st, release, err := h.draftState(ctx)
		if err != nil {
			return nil, introspectSourceOutput{}, err
		}
		defer release()
		specJSON, err := json.Marshal(in.Spec)
		if err != nil {
			return nil, introspectSourceOutput{}, fmt.Errorf("encode spec: %w", err)
		}
		out := introspectSourceOutput{Columns: []datasource.ProbeColumn{}, SampleRows: []map[string]any{}}
		res, err := st.IntrospectSource(ctx, specJSON, in.Sheet, in.Limit)
		if err != nil {
			// Surface probe failures (bad path, unknown type, ...) as structured
			// output so the agent can read and fix them, not as a protocol error.
			out.Error = err.Error()
			return nil, out, nil //nolint:nilerr // probe error reported in out.Error
		}
		out.Columns = res.Columns
		out.Sheets = res.Sheets
		out.SampleRows = res.SampleRows
		out.Truncated = res.Truncated
		out.DetectedCSV = res.DetectedCSV
		out.Values = res.Values
		if out.Columns == nil {
			out.Columns = []datasource.ProbeColumn{}
		}
		if out.SampleRows == nil {
			out.SampleRows = []map[string]any{}
		}
		return nil, out, nil
	})
}

// --- Tool input/output types (schemas inferred from these via jsonschema tags) ---

type listKindsOutput struct {
	Kinds []KindInfo `json:"kinds"`
}

type describeKindInput struct {
	Kind string `json:"kind" jsonschema:"the manifest kind to describe, e.g. Table or DataSet"`
}

type describeKindOutput struct {
	Kind   string         `json:"kind"`
	Found  bool           `json:"found"`
	Schema map[string]any `json:"schema,omitempty"`
}

type describeDocumentInput struct {
	File string `json:"file" jsonschema:"path to the manifest file, relative to the project root or absolute"`
}

type describeDocumentOutput struct {
	File      string                 `json:"file"`
	Documents []daemon.IndexDocument `json:"documents"`
}

type validateProjectInput struct {
	ExecuteQueries bool `json:"execute_queries,omitempty" jsonschema:"also execute datasets and report data-validation warnings (slower)"`
}

type getColumnsInput struct {
	Name string `json:"name" jsonschema:"DataSet or DataSource name; prefix with '$' to force a DataSource"`
}

type getRowsInput struct {
	Name  string `json:"name" jsonschema:"DataSet or DataSource name; prefix with '$' to force a DataSource"`
	Limit int    `json:"limit,omitempty" jsonschema:"maximum rows to return (default 100)"`
}

type graphDepsInput struct {
	Kind      string `json:"kind" jsonschema:"manifest kind of the root node, e.g. DataSet or ReportArtefact"`
	Name      string `json:"name" jsonschema:"name of the root node"`
	Direction string `json:"direction,omitempty" jsonschema:"'out' (dependencies), 'in' (dependents), or 'both' (default)"`
	MaxDepth  int    `json:"max_depth,omitempty" jsonschema:"limit traversal depth (0 = unlimited)"`
}

type validateDraftInput struct {
	YAML string `json:"yaml" jsonschema:"the manifest YAML to validate, one or more documents separated by ---"`
}

type introspectSourceInput struct {
	Spec  map[string]any `json:"spec" jsonschema:"the DataSource spec object without the apiVersion/kind/metadata envelope, e.g. {type: csv, path: data/sales.csv}"`
	Sheet string         `json:"sheet,omitempty" jsonschema:"Excel sheet name to read (optional)"`
	Limit int            `json:"limit,omitempty" jsonschema:"maximum sample rows (default 100)"`
}

type introspectSourceOutput struct {
	Columns     []datasource.ProbeColumn `json:"columns"`
	Sheets      []string                 `json:"sheets,omitempty"`
	SampleRows  []map[string]any         `json:"sampleRows"`
	Truncated   bool                     `json:"truncated"`
	DetectedCSV *datasource.DetectedCSV  `json:"detectedCsv,omitempty"`
	Values      map[string][]string      `json:"values,omitempty" jsonschema:"all values of each column that has at most 20, by column"`
	Error       string                   `json:"error,omitempty"`
}

// --- Schema helpers ---

// aggregator builds a fresh schema aggregator over the (possibly empty) plugin
// registry. Building is cheap when no plugins are registered.
func (h *handlers) aggregator(ctx context.Context) (*plugin.SchemaAggregator, error) {
	reg, err := h.registry(ctx)
	if err != nil {
		return nil, err
	}
	if reg == nil {
		reg = plugin.NewRegistry()
	}
	agg := plugin.NewSchemaAggregator(reg)
	if err := agg.Build(ctx); err != nil {
		return nil, fmt.Errorf("build schema: %w", err)
	}
	return agg, nil
}

// specSchemaForKind returns a self-contained spec schema for a kind. Plugin
// kinds come straight from the aggregator; built-in kinds are extracted from the
// merged schema's allOf if/then block and wrapped with the merged $defs so the
// returned schema resolves on its own.
func (h *handlers) specSchemaForKind(ctx context.Context, kind string) (schema json.RawMessage, found bool, err error) {
	agg, err := h.aggregator(ctx)
	if err != nil {
		return nil, false, err
	}
	if raw, ok := agg.SchemaForKind(kind); ok {
		return raw, true, nil
	}
	raw, ok := extractSpecSchema(agg.MergedSchema(), kind)
	return raw, ok, nil
}

// extractSpecSchema pulls then.properties.spec for the given kind out of the
// merged schema's allOf blocks and makes it self-contained by attaching $defs.
func extractSpecSchema(merged json.RawMessage, kind string) (json.RawMessage, bool) {
	var doc map[string]any
	if json.Unmarshal(merged, &doc) != nil {
		return nil, false
	}
	allOf, _ := doc["allOf"].([]any)
	for _, raw := range allOf {
		block, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		ifClause, ok := block["if"].(map[string]any)
		if !ok {
			continue
		}
		props, ok := ifClause["properties"].(map[string]any)
		if !ok {
			continue
		}
		kindProp, ok := props["kind"].(map[string]any)
		if !ok {
			continue
		}
		if c, _ := kindProp["const"].(string); c != kind {
			continue
		}
		then, ok := block["then"].(map[string]any)
		if !ok {
			return nil, false
		}
		thenProps, ok := then["properties"].(map[string]any)
		if !ok {
			return nil, false
		}
		spec, ok := thenProps["spec"].(map[string]any)
		if !ok {
			return nil, false
		}
		out := make(map[string]any)
		maps.Copy(out, spec)
		if defs, ok := doc["$defs"]; ok {
			out["$defs"] = dropAllOfRefs(defs)
		}
		if sc, ok := doc["$schema"]; ok {
			out["$schema"] = sc
		}
		b, err := json.Marshal(out)
		if err != nil {
			return nil, false
		}
		return b, true
	}
	return nil, false
}

// dropAllOfRefs replaces {"$ref": "#/allOf/..."} with a plain object schema.
// Plugin layout children point into the root allOf, which the extracted schema
// does not carry; describe_kind on the plugin kind gives its fields.
func dropAllOfRefs(node any) any {
	switch n := node.(type) {
	case map[string]any:
		if ref, ok := n["$ref"].(string); ok && strings.HasPrefix(ref, "#/allOf/") {
			return map[string]any{"type": "object"}
		}
		for k, v := range n {
			n[k] = dropAllOfRefs(v)
		}
	case []any:
		for i, v := range n {
			n[i] = dropAllOfRefs(v)
		}
	}
	return node
}

// listKinds enumerates kinds from the merged schema's kind enum and categorizes them.
func (h *handlers) listKinds(ctx context.Context) ([]KindInfo, error) {
	agg, err := h.aggregator(ctx)
	if err != nil {
		return nil, err
	}
	reg, err := h.registry(ctx)
	if err != nil {
		return nil, err
	}
	names := kindEnum(agg.MergedSchema())
	out := make([]KindInfo, 0, len(names))
	for _, n := range names {
		out = append(out, KindInfo{Name: n, Category: categoryFor(reg, n), Embeddable: embedkinds.IsEmbeddable(n)})
	}
	return out, nil
}

// kindEnum extracts properties.kind.enum from the merged schema.
func kindEnum(merged json.RawMessage) []string {
	var doc struct {
		Properties struct {
			Kind struct {
				Enum []string `json:"enum"`
			} `json:"kind"`
		} `json:"properties"`
	}
	if json.Unmarshal(merged, &doc) != nil {
		return nil
	}
	return doc.Properties.Kind.Enum
}

// categoryFor returns the capability category for a kind. Built-in kinds resolve
// from the single authority (internal/report/embed); plugin-provided kinds fall
// back to the registry's categorization.
func categoryFor(reg *plugin.PluginRegistry, kind string) string {
	if c, ok := embedkinds.BuiltinCategory(kind); ok {
		return c
	}
	if reg != nil {
		return reg.CategorizeKind(kind).CapabilityCategory()
	}
	return "embeddable"
}

// --- Resource result helpers ---

func jsonResource(uri string, v any) (*mcpsdk.ReadResourceResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return rawJSONResource(uri, b), nil
}

func rawJSONResource(uri string, raw json.RawMessage) *mcpsdk.ReadResourceResult {
	return &mcpsdk.ReadResourceResult{
		Contents: []*mcpsdk.ResourceContents{{
			URI:      uri,
			MIMEType: "application/json",
			Text:     string(raw),
		}},
	}
}

// readOnlyTool marks a tool that changes nothing.
func readOnlyTool(title string) *mcpsdk.ToolAnnotations {
	return &mcpsdk.ToolAnnotations{Title: title, ReadOnlyHint: true}
}

// writeTool marks a tool that changes files or state but only adds to it.
func writeTool(title string) *mcpsdk.ToolAnnotations {
	return &mcpsdk.ToolAnnotations{Title: title, DestructiveHint: new(false)}
}

// destructiveTool marks a tool that can overwrite or delete.
func destructiveTool(title string) *mcpsdk.ToolAnnotations {
	return &mcpsdk.ToolAnnotations{Title: title, DestructiveHint: new(true)}
}

// ListTools returns the tools srv serves, in the order a client sees them.
func ListTools(ctx context.Context, srv *mcpsdk.Server) ([]*mcpsdk.Tool, error) {
	ct, st := mcpsdk.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		return nil, fmt.Errorf("connect server: %w", err)
	}
	defer ss.Close() //nolint:errcheck // in-memory session teardown
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "bino-list-tools", Version: version.Version}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		return nil, fmt.Errorf("connect client: %w", err)
	}
	defer cs.Close() //nolint:errcheck // in-memory session teardown
	var tools []*mcpsdk.Tool
	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return nil, fmt.Errorf("list tools: %w", err)
		}
		tools = append(tools, t)
	}
	return tools, nil
}
