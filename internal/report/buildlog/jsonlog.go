package buildlog

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"bino.bi/bino/pkg/duckdb"
)

// JSONBuildLog represents the complete JSON build log structure.
type JSONBuildLog struct {
	RunID         string            `json:"run_id"`
	ReportID      string            `json:"report_id,omitempty"`
	EngineVersion string            `json:"engine_version,omitempty"`
	Started       time.Time         `json:"started"`
	Completed     time.Time         `json:"completed"`
	DurationMs    int64             `json:"duration_ms"`
	Workdir       string            `json:"workdir"`
	Documents     []DocumentEntry   `json:"documents"`
	Artifacts     []ArtefactEntry   `json:"artefacts"`
	Screenshots   []ScreenshotEntry `json:"screenshots,omitempty"`
	Queries       []QueryEntry      `json:"queries"`
	ExecutionPlan []ExecutionStep   `json:"execution_plan,omitempty"`
	Lint          []LintEntry       `json:"lint,omitempty"`
	Warnings      []string          `json:"warnings,omitempty"`
}

// LintEntry represents a lint finding in the build log.
type LintEntry struct {
	RuleID   string `json:"rule_id"`             // Unique rule identifier.
	Severity string `json:"severity"`            // Always "warning" for now.
	Message  string `json:"message"`             // Human-readable description.
	File     string `json:"file"`                // Absolute path to the file.
	DocIdx   int    `json:"doc_index,omitempty"` // 1-based document index (0 if unknown).
	Path     string `json:"path,omitempty"`      // JSON path within the document.
	Line     int    `json:"line,omitempty"`      // 1-based line number (0 if unknown).
	Column   int    `json:"column,omitempty"`    // 1-based column number (0 if unknown).
}

// DocumentEntry represents a document in the build log.
type DocumentEntry struct {
	File     string `json:"file"`
	Position int    `json:"position"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
}

// ArtefactEntry represents a generated artifact in the build log.
type ArtefactEntry struct {
	Name  string `json:"name"`
	PDF   string `json:"pdf"`
	Graph string `json:"graph,omitempty"`
	// LayoutState is the layout snapshot of the render, with --layout-state.
	LayoutState string `json:"layout_state,omitempty"`
	// Values is the file of shown numbers, with --number-values.
	Values string `json:"values,omitempty"`
	// NumberCheck counts the shown numbers checked against the DataSet rows,
	// with --verify-numbers.
	NumberCheck *NumberCheck `json:"number_check,omitempty"`
}

// NumberCheck is the outcome of --verify-numbers for one artefact. Every
// shown value is counted once: matched, unmatched (no DataSet row or column
// to compare it with) or a difference.
type NumberCheck struct {
	Values      int `json:"values"`
	Matched     int `json:"matched"`
	Unmatched   int `json:"unmatched"`
	Differences int `json:"differences"`
}

// ScreenshotEntry is one PNG written by the build: from `bino build
// --screenshot`, or from a ScreenshotArtefact.
type ScreenshotEntry struct {
	// Ref is what was asked for, as Kind/Name (e.g. "LayoutPage/sales").
	Ref string `json:"ref"`
	// Artefact is the ScreenshotArtefact name; empty for --screenshot.
	Artefact string `json:"artefact,omitempty"`
	// Page is the 1-based page number when a ref shows more than one page.
	Page int `json:"page,omitempty"`
	// LayoutPage is the page shown, for page screenshots.
	LayoutPage string `json:"layout_page,omitempty"`
	Path       string `json:"path"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	// LayoutState is the layout snapshot of the render, with --layout-state.
	LayoutState string `json:"layout_state,omitempty"`
	// ReviewMap is the map of what is where on the PNG, with --review-map.
	ReviewMap string `json:"review_map,omitempty"`
}

// QueryEntry represents a query execution in the build log.
type QueryEntry struct {
	ID         string     `json:"id"`
	Query      string     `json:"query"`
	QueryType  string     `json:"query_type"`
	Dataset    string     `json:"dataset,omitempty"`
	Datasource string     `json:"datasource,omitempty"`
	Gateway    string     `json:"gateway,omitempty"`
	QueryID    string     `json:"query_id,omitempty"`
	StartTime  time.Time  `json:"start_time"`
	DurationMs int64      `json:"duration_ms"`
	RowCount   int        `json:"row_count"`
	Columns    []string   `json:"columns,omitempty"`
	CSV        *CSVResult `json:"csv,omitempty"`
	Error      string     `json:"error,omitempty"`
}

// queryIDCounter is used to generate unique query IDs.
var queryIDCounter int

// BuildQueryEntry converts a QueryExecMeta to a QueryEntry.
// If embedOpts.Enable is true and rows are available, CSV data is embedded.
func BuildQueryEntry(meta duckdb.QueryExecMeta, embedOpts EmbedOptions) QueryEntry {
	queryIDCounter++
	id := fmt.Sprintf("query-%03d", queryIDCounter)

	entry := QueryEntry{
		ID:         id,
		Query:      meta.Query,
		QueryType:  meta.QueryType,
		Dataset:    meta.Dataset,
		Datasource: meta.Datasource,
		Gateway:    meta.Gateway,
		QueryID:    meta.GatewayQueryID,
		StartTime:  meta.StartTime,
		DurationMs: meta.DurationMs,
		RowCount:   meta.RowCount,
		Columns:    meta.Columns,
		Error:      meta.Error,
	}

	// Build CSV if embedding is enabled and rows are available
	if embedOpts.Enable && len(meta.Columns) > 0 && len(meta.Rows) > 0 {
		entry.CSV = BuildCSV(meta.Columns, meta.Rows, embedOpts)
	}

	return entry
}

// BuildLintEntry creates a LintEntry from individual fields.
// This is used to convert lint.Finding to LintEntry without importing the lint package.
// An empty severity is recorded as "warning", which is what a finding means
// when the project sets no [lint] severity for its rule.
func BuildLintEntry(ruleID, severity, message, file string, docIdx int, path string, line, column int) LintEntry {
	if severity == "" {
		severity = "warning"
	}
	return LintEntry{
		RuleID:   ruleID,
		Severity: severity,
		Message:  message,
		File:     file,
		DocIdx:   docIdx,
		Path:     path,
		Line:     line,
		Column:   column,
	}
}

// WriteJSONBuildLog marshals the log to indented JSON and writes it to the specified path.
func WriteJSONBuildLog(path string, log *JSONBuildLog) error {
	if log == nil {
		return fmt.Errorf("log is nil")
	}

	data, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON build log: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil { //nolint:gosec // G306: build log files need standard read perms
		return fmt.Errorf("write JSON build log to %s: %w", path, err)
	}

	return nil
}
