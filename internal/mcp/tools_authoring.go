package mcp

import (
	"context"
	"encoding/json"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// scaffoldSourceInput is the scaffold_source tool input. Its JSON shape matches
// the scaffold payload the CLI consumes ({dataSource, dataSet}).
type scaffoldSourceInput struct {
	DataSource map[string]any `json:"dataSource" jsonschema:"DataSource fields: name (required), type (csv/excel/parquet/json/postgres_query/gateway/...), path (from the project root), connection or gateway and query, plus options"`
	DataSet    map[string]any `json:"dataSet,omitempty" jsonschema:"optional DataSet: name, mapping (by column of Bino, e.g. {category: Region, date: Month, ac1: {column: Sales, where: {Version: Actual}}, pl1: {column: Sales, where: {Version: Plan}}}), where next to mapping to leave out rows, and derive, assert, period, periods and constants as in a manifest. Write values as strings. Ask the author which column or value is plan or a previous period, never guess it. sql (verbatim) only for what a mapping cannot do"`
}

func (h *handlers) registerAuthoringTools(srv *mcpsdk.Server) {
	a := h.deps.Authoring
	if a == nil {
		return
	}

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "create_manifest",
		Title:       "Create manifest",
		Annotations: writeTool("Create manifest"),
		Description: "Create a new manifest of any kind from a spec object: builds the apiVersion/kind/metadata/spec envelope, validates it against the schema, and writes it atomically (auto-placing the file by project convention unless `file` is given). Read bino://schema/{kind} for the spec shape; validate_draft first if unsure.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in CreateManifestInput) (*mcpsdk.CallToolResult, WriteResult, error) {
		res, err := a.CreateManifest(ctx, in)
		if err != nil {
			return errorResult(err), WriteResult{}, nil
		}
		return nil, res, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "write_manifest",
		Title:       "Write manifest file",
		Annotations: destructiveTool("Write manifest file"),
		Description: "Persist a full manifest document (one apiVersion/kind/metadata/spec YAML document), validated against the schema before writing. Set append=true to add it to an existing multi-document file. Writes are atomic.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in WriteManifestInput) (*mcpsdk.CallToolResult, WriteResult, error) {
		res, err := a.WriteManifest(ctx, in)
		if err != nil {
			return errorResult(err), WriteResult{}, nil
		}
		return nil, res, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "edit_manifest",
		Title:       "Edit manifest",
		Annotations: destructiveTool("Edit manifest"),
		Description: "Edit one document in an existing manifest file in place, preserving comments and key order. Applies dotted-path edits (e.g. spec.title, spec.columns[0]) to document `position` (1-based, default 1). The edited document is validated against the schema before the file is written atomically. Set dryRun=true to validate and return the rewritten file (in the result's `content`) without writing.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in EditManifestInput) (*mcpsdk.CallToolResult, WriteResult, error) {
		res, err := a.EditManifest(ctx, in)
		if err != nil {
			return errorResult(err), WriteResult{}, nil
		}
		return nil, res, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "remove_manifest_fields",
		Title:       "Remove manifest fields",
		Annotations: destructiveTool("Remove manifest fields"),
		Description: "Delete one or more dotted paths from one document in a manifest file in place, preserving comments and key order. A trailing [index] removes a sequence element (e.g. spec.columns[2]); otherwise the mapping key and its value are removed. The edited document is validated against the schema before the file is written atomically. Set dryRun=true to validate and return the rewritten file (in the result's `content`) without writing.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in RemoveManifestPathsInput) (*mcpsdk.CallToolResult, WriteResult, error) {
		res, err := a.RemoveManifestPaths(ctx, in)
		if err != nil {
			return errorResult(err), WriteResult{}, nil
		}
		return nil, res, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "reorder_manifest_sequence",
		Title:       "Reorder manifest sequence",
		Annotations: destructiveTool("Reorder manifest sequence"),
		Description: "Move an element within a sequence in one document of a manifest file in place, preserving comments and key order. `path` addresses the sequence (e.g. spec.columns); the element at `from` (0-based) is moved so it ends up at `to`. The edited document is validated against the schema before the file is written atomically. Set dryRun=true to validate and return the rewritten file (in the result's `content`) without writing.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in ReorderManifestSequenceInput) (*mcpsdk.CallToolResult, WriteResult, error) {
		res, err := a.ReorderManifestSequence(ctx, in)
		if err != nil {
			return errorResult(err), WriteResult{}, nil
		}
		return nil, res, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "scaffold_source",
		Title:       "Scaffold data source",
		Annotations: writeTool("Scaffold data source"),
		Description: "Scaffold a DataSource and optionally a DataSet with a mapping of its columns in one step, choosing file placement by project convention. The mapping runs on the source first: a fault stops the write, and warnings name the rows that are in no slot. With only the name of the DataSet, just the DataSource is written, and todo has the columns and values to show the author. A CSV with German numbers (1.234,56) needs locale: de.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in scaffoldSourceInput) (*mcpsdk.CallToolResult, ScaffoldResult, error) {
		payload, err := json.Marshal(in)
		if err != nil {
			return errorResult(err), ScaffoldResult{}, nil
		}
		res, err := a.ScaffoldSource(ctx, payload)
		if err != nil {
			return errorResult(err), ScaffoldResult{}, nil
		}
		return nil, res, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "init_bundle",
		Title:       "Create report bundle",
		Annotations: destructiveTool("Create report bundle"),
		Description: "Bootstrap a new bino report bundle (bino.toml + sample manifests + ignore files) in a target directory, so the project can be built or previewed immediately.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in InitBundleInput) (*mcpsdk.CallToolResult, InitResult, error) {
		res, err := a.InitBundle(ctx, in)
		if err != nil {
			return errorResult(err), InitResult{}, nil
		}
		return nil, res, nil
	})
}

// errorResult wraps an error as a tool result with IsError set, so the agent
// sees the message and can self-correct rather than receiving a protocol error.
func errorResult(err error) *mcpsdk.CallToolResult {
	return &mcpsdk.CallToolResult{
		IsError: true,
		Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: err.Error()}},
	}
}

// errorResultWith is errorResult plus structured output. go-sdk >= 1.9 drops a
// typed handler's output on error results, so set it here when the agent
// needs it, e.g. an exit code.
func errorResultWith(err error, out any) *mcpsdk.CallToolResult {
	res := errorResult(err)
	res.StructuredContent = out
	return res
}
