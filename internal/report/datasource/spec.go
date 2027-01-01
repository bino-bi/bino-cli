package datasource

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"bino.bi/bino/internal/pathutil"
)

var (
	sampleSizeRe   = regexp.MustCompile(`^\d+%?$`)
	sampleMethodRe = regexp.MustCompile(`^(system|bernoulli|reservoir)$`)
)

// sampleSpec represents a DuckDB USING SAMPLE configuration.
// It can be unmarshaled from:
//   - a number (row count): sample: 1000
//   - a string (percentage): sample: "10%"
//   - an object: sample: { size: 1000, method: "reservoir" }
type sampleSpec struct {
	Size   string // row count (e.g. "1000") or percentage (e.g. "10%")
	Method string // bernoulli, reservoir, system (optional)
}

func (s *sampleSpec) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}

	// Try number (row count)
	var n float64
	if err := json.Unmarshal(data, &n); err == nil {
		s.Size = fmt.Sprintf("%d", int(n))
		return nil
	}

	// Try string (percentage like "10%")
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		s.Size = str
		return nil
	}

	// Try object { size, method }
	var obj struct {
		Size   json.RawMessage `json:"size"`
		Method string          `json:"method"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return fmt.Errorf("sample must be a number, string, or object: %w", err)
	}

	s.Method = strings.ToLower(strings.TrimSpace(obj.Method))

	// Parse size (number or string)
	var sizeNum float64
	if err := json.Unmarshal(obj.Size, &sizeNum); err == nil {
		s.Size = fmt.Sprintf("%d", int(sizeNum))
		return nil
	}
	var sizeStr string
	if err := json.Unmarshal(obj.Size, &sizeStr); err == nil {
		s.Size = sizeStr
		return nil
	}

	return fmt.Errorf("sample.size must be a number or string")
}

// buildSampleClause returns the DuckDB USING SAMPLE clause for this sample config.
// Returns an empty string if sample is nil or has no size.
// Returns an error if sample.Size or sample.Method contain invalid values.
func buildSampleClause(sample *sampleSpec) (string, error) {
	if sample == nil || sample.Size == "" {
		return "", nil
	}

	if !sampleSizeRe.MatchString(sample.Size) {
		return "", fmt.Errorf("invalid sample size %q: must be a number or number with %% suffix", sample.Size)
	}

	if sample.Method != "" && !sampleMethodRe.MatchString(sample.Method) {
		return "", fmt.Errorf("invalid sample method %q: must be system, bernoulli, or reservoir", sample.Method)
	}

	if sample.Method == "" {
		return fmt.Sprintf(" USING SAMPLE %s", sample.Size), nil
	}

	return fmt.Sprintf(" USING SAMPLE %s (%s)", sample.Size, sample.Method), nil
}

// Supported DataSource types.
const (
	sourceTypeInline        = "inline"
	sourceTypeExcel         = "excel"
	sourceTypeCSV           = "csv"
	sourceTypeParquet       = "parquet"
	sourceTypePostgresQuery = "postgres_query"
	sourceTypeMySQLQuery    = "mysql_query"
)

// sourceSpec represents the parsed specification for a DataSource manifest.
// The type field determines which other fields are required:
//   - inline: requires Content or Inline block
//   - excel, csv, parquet: requires Path (local, http(s)://, s3://)
//   - postgres_query, mysql_query: requires Connection and Query
//   - gateway: requires Gateway and Query
//
// Each DataSource is registered as a DuckDB view named by metadata.name.
type sourceSpec struct {
	Type    string          `json:"type"`
	Inline  *inlineSpec     `json:"inline"`
	Content json.RawMessage `json:"content"`

	// Path is used for file-based sources (excel, csv, parquet).
	// Supports local paths, globs, http(s)://, and s3:// URLs.
	Path string `json:"path"`

	// Sheet selects the worksheet to read for excel sources (by name).
	// When empty, DuckDB reads the first sheet.
	Sheet string `json:"sheet,omitempty"`

	// Range is the cell range to read for excel sources, for example A4:D7.
	// A4:D has no last row.
	Range string `json:"range,omitempty"`

	// Connection holds all non-credential SQL database connection parameters (postgres_query, mysql_query).
	// This includes host, port, database, user, and an optional reference to a ConnectionSecret.
	// The ConnectionSecret contains only credentials (password), not connection details.
	Connection *sqlConnection `json:"connection"`
	// Query is the SQL query to execute against the remote database.
	// The query result is used to populate the DuckDB view.
	Query string `json:"query"`

	// Gateway names the data gateway a gateway source sends Query to.
	// Where the gateway is comes from the environment or bino.toml.
	Gateway string `json:"gateway"`

	// Locale fills the CSV reader options of a country that are not set (see
	// applyLocale).
	Locale string `json:"locale,omitempty"`

	// CSV reader options. Excel sources use Header and SkipRows too.
	Delimiter        string            `json:"delimiter,omitempty"`
	Header           *bool             `json:"header,omitempty"`
	SkipRows         int               `json:"skipRows,omitempty"`
	Thousands        string            `json:"thousands,omitempty"`
	DecimalSeparator string            `json:"decimalSeparator,omitempty"`
	ColumnNames      []string          `json:"columnNames,omitempty"`
	DateFormat       string            `json:"dateFormat,omitempty"`
	Columns          map[string]string `json:"columns,omitempty"`

	// Not declared: how to read the files of a CSV glob, and ViewsOptions.LongLived.
	glob      csvGlob
	longLived bool

	// Ephemeral controls whether the datasource should be refetched on every build.
	// If nil (not set), ephemeral status is auto-detected based on source type:
	//   - postgres_query, mysql_query, gateway: always ephemeral (data may change)
	//   - http/https/s3 URLs: always ephemeral (remote content may change)
	//   - Local files inside workdir: not ephemeral (file watcher detects changes)
	//   - Local files outside workdir: ephemeral (can't detect changes)
	// Set explicitly to false to cache remote/database sources.
	Ephemeral *bool `json:"ephemeral,omitempty"`

	// Sample configures DuckDB's USING SAMPLE clause to limit the number of rows
	// returned by this datasource. Useful for working with large datasets during
	// preview and development.
	Sample *sampleSpec `json:"sample,omitempty"`

	// Internal fields set by the loader.
	Name    string `json:"-"`
	BaseDir string `json:"-"`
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

func parseSpec(raw json.RawMessage) (sourceSpec, error) {
	var payload struct {
		Spec sourceSpec `json:"spec"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return sourceSpec{}, fmt.Errorf("decode spec: %w", err)
	}
	payload.Spec.Type = strings.ToLower(strings.TrimSpace(payload.Spec.Type))
	if payload.Spec.Type == "" {
		return sourceSpec{}, fmt.Errorf("spec.type is required")
	}
	if err := payload.Spec.applyLocale(); err != nil {
		return sourceSpec{}, err
	}
	return payload.Spec, nil
}

// applyLocale sets the CSV reader options of the locale. An option of the
// manifest stays.
func (s *sourceSpec) applyLocale() error {
	if s.Type != sourceTypeCSV || s.Locale == "" {
		return nil
	}
	if s.Locale != "de" {
		return fmt.Errorf("locale %q is not supported, use \"de\"", s.Locale)
	}
	s.Delimiter = cmp.Or(s.Delimiter, ";")
	s.DateFormat = cmp.Or(s.DateFormat, "%d.%m.%Y")
	// DuckDB refuses the same character for both separators, so the locale gives
	// none that the manifest uses for the other one.
	if s.DecimalSeparator != "." {
		s.Thousands = cmp.Or(s.Thousands, ".")
	}
	if s.Thousands != "," {
		s.DecimalSeparator = cmp.Or(s.DecimalSeparator, ",")
	}
	return nil
}

func (s sourceSpec) inlinePayload() (json.RawMessage, error) {
	content, err := s.inlineContent()
	if err != nil {
		return nil, err
	}
	canonical, err := normalizeInlineArray(content)
	if err != nil {
		return nil, err
	}
	return canonical, nil
}

func (s sourceSpec) inlineContent() (json.RawMessage, error) {
	switch {
	case s.Inline != nil && len(s.Inline.Content) > 0:
		return s.Inline.Content, nil
	case len(s.Content) > 0:
		return s.Content, nil
	default:
		return nil, fmt.Errorf("inline content is missing")
	}
}

func normalizeInlineArray(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("inline content cannot be empty")
	}
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return nil, fmt.Errorf("decode inline JSON string: %w", err)
		}
		trimmed = bytes.TrimSpace([]byte(text))
		if len(trimmed) == 0 {
			return nil, fmt.Errorf("inline JSON string cannot be empty")
		}
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(trimmed, &arr); err != nil {
		return nil, fmt.Errorf("inline content must be a JSON array: %w", err)
	}
	data, err := json.Marshal(arr)
	if err != nil {
		return nil, fmt.Errorf("encode inline rows: %w", err)
	}
	return json.RawMessage(data), nil
}

// IsEphemeral determines whether this datasource should be treated as ephemeral
// (refetched on every build). The workdir parameter is used to determine if
// local files are inside the watchable directory tree.
//
// Auto-detection rules when Ephemeral is not explicitly set:
//   - postgres_query, mysql_query, gateway: always ephemeral (database data may change)
//   - http/https/s3 URLs: always ephemeral (remote content may change)
//   - Local files inside workdir: not ephemeral (file watcher detects changes)
//   - Local files outside workdir: ephemeral (changes cannot be detected)
//   - inline: not ephemeral (content is embedded in the manifest)
func (s sourceSpec) IsEphemeral(workdir string) bool {
	// If explicitly set, use that value
	if s.Ephemeral != nil {
		return *s.Ephemeral
	}

	sourceType := strings.ToLower(strings.TrimSpace(s.Type))

	// Database sources are always ephemeral by default
	switch sourceType {
	case "postgres_query", "mysql_query", sourceTypeGateway:
		return true
	case "inline":
		return false
	}

	// For file-based sources, check if path is a URL or outside workdir
	path := strings.TrimSpace(s.Path)
	if path == "" {
		return false
	}

	// URLs (http, https, s3) are always ephemeral
	if pathutil.IsURL(path) {
		return true
	}

	// Local file: check if it's inside the workdir (watchable)
	// If workdir is empty, treat as ephemeral to be safe
	if workdir == "" {
		return true
	}

	// Resolve the path relative to the datasource's base directory
	resolved, err := pathutil.Resolve(s.BaseDir, path)
	if err != nil {
		// Can't resolve path, treat as ephemeral to be safe
		return true
	}

	// Check if resolved path is inside workdir
	rel, err := filepath.Rel(workdir, resolved)
	if err != nil {
		return true
	}

	// If relative path starts with "..", it's outside workdir
	if strings.HasPrefix(rel, "..") {
		return true
	}

	// Local file inside workdir - not ephemeral (file watcher handles it)
	return false
}
