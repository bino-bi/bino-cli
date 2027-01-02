package graph

import (
	"encoding/json"
	"fmt"
	"strings"

	reportspec "bino.bi/bino/internal/report/spec"
)

// dataSourceSpec represents the parsed specification for a DataSource manifest.
// The type field determines which other fields are required:
//   - inline: requires Content or Inline block
//   - excel, csv, parquet: requires Path (local, http(s)://, s3://)
//   - postgres_query, mysql_query: requires Connection and Query
//   - gateway: requires Gateway and Query
//
// All types support an optional Filter field for SQL filtering.
type dataSourceSpec struct {
	Type    string          `json:"type"`
	Inline  *inlineSpec     `json:"inline"`
	Content json.RawMessage `json:"content"`

	// Path is used for file-based sources (excel, csv, parquet).
	// Supports local paths, globs, http(s)://, and s3:// URLs.
	Path string `json:"path"`

	// Connection holds all non-credential SQL database connection parameters (postgres_query, mysql_query).
	// This includes host, port, database, user, and an optional reference to a ConnectionSecret.
	// The ConnectionSecret contains only credentials (password), not connection details.
	Connection *sqlConnection `json:"connection"`
	// Query is the SQL query to execute against the remote database or gateway.
	Query string `json:"query"`

	// Gateway names the data gateway of a gateway source.
	Gateway string `json:"gateway"`

	// Filter is an optional SQL SELECT statement applied to all source types.
	Filter string `json:"filter"`
}

type inlineSpec struct {
	Content json.RawMessage `json:"content"`
}

// sqlConnection holds all non-credential connection parameters for SQL databases.
// Connection details (host, port, database, user) are defined here.
// Credentials (password) must be provided via a ConnectionSecret referenced by Secret.
// The ConnectionSecret contains only authentication credentials, not connection details.
type sqlConnection struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Schema   string `json:"schema"`
	User     string `json:"user"`
	// Secret references a ConnectionSecret manifest (kind: ConnectionSecret) by name.
	// The secret must have type matching the datasource (postgres or mysql) and
	// contains only credentials (password/passwordFromEnv), not connection details.
	// When set, DuckDB uses the named secret for authentication.
	Secret string `json:"secret"`
}

// dataSetSpec represents the parsed specification for a DataSet manifest.
// A DataSet executes a SQL query against DuckDB, optionally depending on
// one or more DataSource manifests which are materialized as tables.
// The Source field allows direct pass-through to a DataSource without a query.
type dataSetSpec struct {
	Query        reportspec.QueryField `json:"query"`
	Prql         reportspec.QueryField `json:"prql"`
	Source       string                `json:"source"`
	Dependencies []string              `json:"dependencies"`

	// The graph does not look into these. They count through the hash of the
	// whole document.
	Where     json.RawMessage `json:"where"`
	Mapping   json.RawMessage `json:"mapping"`
	Derive    json.RawMessage `json:"derive"`
	Assert    json.RawMessage `json:"assert"`
	Period    json.RawMessage `json:"period"`
	Periods   json.RawMessage `json:"periods"`
	Constants json.RawMessage `json:"constants"`
}

// layoutSpec represents the layout structure containing children.
type layoutSpec struct {
	Children []layoutChild `json:"children"`
}

// layoutChild represents a single child element within a layout.
// It can be either an inline child (with spec) or a reference to a standalone document (with ref).
// When ref is set, the referenced document's spec is used as the base,
// and any spec fields provided here act as overrides.
// When optional is true and the ref is missing, the child is skipped gracefully instead of erroring.
type layoutChild struct {
	Kind     string            `json:"kind"`
	Ref      string            `json:"ref,omitempty"`
	Optional bool              `json:"optional,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
	Spec     json.RawMessage   `json:"spec,omitempty"`
}

// parseDataSourceSpec extracts the spec from a DataSource manifest.
func parseDataSourceSpec(raw json.RawMessage) (dataSourceSpec, error) {
	var payload struct {
		Spec dataSourceSpec `json:"spec"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return dataSourceSpec{}, err
	}
	payload.Spec.Type = strings.TrimSpace(strings.ToLower(payload.Spec.Type))
	if payload.Spec.Type == "" {
		return dataSourceSpec{}, fmt.Errorf("spec.type is required")
	}
	return payload.Spec, nil
}

// parseDataSetSpec extracts the spec from a DataSet manifest.
func parseDataSetSpec(raw json.RawMessage) (dataSetSpec, error) {
	var payload struct {
		Spec dataSetSpec `json:"spec"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return dataSetSpec{}, err
	}
	return payload.Spec, nil
}

// extractPluginDatasets reads only spec.dataset of a plugin component. The rest
// of a plugin spec is owned by the plugin, and a dataset field of another shape
// gives no edges instead of an error. Like extractDatasets it accepts a bare
// spec (layout children) or a full manifest (standalone documents).
func extractPluginDatasets(raw json.RawMessage) []string {
	var manifest struct {
		Kind string          `json:"kind"`
		Spec json.RawMessage `json:"spec"`
	}
	if json.Unmarshal(raw, &manifest) == nil && manifest.Kind != "" && len(manifest.Spec) > 0 {
		raw = manifest.Spec
	}
	var payload struct {
		Dataset reportspec.DatasetList `json:"dataset"`
	}
	if json.Unmarshal(raw, &payload) != nil {
		return nil
	}
	return payload.Dataset.Strings()
}

// extractDatasets parses the dataset field from a component spec. It accepts
// either a bare spec fragment (layout children pass the resolved spec) or a
// full manifest with a spec wrapper (standalone component documents pass
// doc.Raw) - before the wrapper was handled, standalone component nodes
// silently carried no data edges at all.
// For Tree components, it also extracts datasets from nodes.
// For Grid components, it also extracts datasets from children.
func extractDatasets(raw json.RawMessage) ([]string, error) {
	var payload struct {
		Spec     json.RawMessage        `json:"spec"`
		Dataset  reportspec.DatasetList `json:"dataset"`
		Nodes    []treeNodeSpec         `json:"nodes"`
		Children []gridChildSpec        `json:"children"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("dataset field: %w", err)
	}

	// Full manifest form: the data bindings live one level down in spec.
	if len(payload.Dataset.Strings()) == 0 && len(payload.Nodes) == 0 && len(payload.Children) == 0 && len(payload.Spec) > 0 {
		return extractDatasets(payload.Spec)
	}

	datasets := payload.Dataset.Strings()

	// Also extract datasets from Tree nodes
	for _, node := range payload.Nodes {
		if len(node.Spec) == 0 {
			continue
		}
		var nodePayload struct {
			Dataset reportspec.DatasetList `json:"dataset"`
		}
		if err := json.Unmarshal(node.Spec, &nodePayload); err != nil {
			continue
		}
		datasets = append(datasets, nodePayload.Dataset.Strings()...)
	}

	// Also extract datasets from Grid children
	for _, child := range payload.Children {
		if len(child.Spec) == 0 {
			continue
		}
		var childPayload struct {
			Dataset reportspec.DatasetList `json:"dataset"`
		}
		if err := json.Unmarshal(child.Spec, &childPayload); err != nil {
			continue
		}
		datasets = append(datasets, childPayload.Dataset.Strings()...)
	}

	return datasets, nil
}

// treeNodeSpec represents a node in a Tree for dataset extraction.
type treeNodeSpec struct {
	ID   string          `json:"id"`
	Kind string          `json:"kind"`
	Ref  string          `json:"ref,omitempty"`
	Spec json.RawMessage `json:"spec,omitempty"`
}

// gridChildSpec represents a child in a Grid for graph building and dataset extraction.
type gridChildSpec struct {
	Row      json.RawMessage   `json:"row"`
	Column   json.RawMessage   `json:"column"`
	Kind     string            `json:"kind"`
	Ref      string            `json:"ref,omitempty"`
	Optional bool              `json:"optional,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
	Spec     json.RawMessage   `json:"spec,omitempty"`
}

// reportArtefactSpec represents the parsed specification for a ReportArtefact manifest.
type reportArtefactSpec struct {
	LayoutPages []layoutPageRef `json:"layoutPages"`
}

// layoutPageRef represents a layout page reference with optional params.
// Used for graph building to track parameterized page instances.
type layoutPageRef struct {
	Page   string            `json:"page,omitempty"`
	Params map[string]string `json:"params,omitempty"`
}

// UnmarshalJSON implements custom unmarshaling for layoutPageRef.
// It handles both string values (just page name) and object values (page + params).
func (r *layoutPageRef) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as a string first
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		r.Page = str
		return nil
	}

	// Try to unmarshal as an object with page and params
	var obj struct {
		Page   string            `json:"page"`
		Params map[string]string `json:"params"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return fmt.Errorf("layoutPages item must be string or {page, params}: %w", err)
	}
	r.Page = obj.Page
	r.Params = obj.Params
	return nil
}

// parseReportArtefactSpec extracts the spec from a ReportArtefact manifest.
func parseReportArtefactSpec(raw json.RawMessage) (reportArtefactSpec, error) {
	var payload struct {
		Spec reportArtefactSpec `json:"spec"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return reportArtefactSpec{}, err
	}
	return payload.Spec, nil
}
