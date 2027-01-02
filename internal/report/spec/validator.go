package spec

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"bino.bi/bino/internal/report/period"
	"bino.bi/bino/internal/schema"
)

// SchemaError represents a structured schema validation error with improved formatting.
type SchemaError struct {
	Field       string
	Description string
	Value       interface{}
	Context     string
	Line        int // 1-based line number in source YAML (0 = unknown)
	Column      int // 1-based column number in source YAML (0 = unknown)
}

// SchemaValidationError holds multiple schema errors with helpful formatting.
type SchemaValidationError struct {
	Errors      []SchemaError
	File        string // source file path
	DocPosition int    // 1-based document index in multi-doc file
	Source      string // original YAML content (for snippet display)
}

func (e *SchemaValidationError) Error() string {
	if len(e.Errors) == 0 {
		return "schema validation failed"
	}

	var b strings.Builder
	b.WriteString("schema validation failed")
	if e.File != "" {
		fmt.Fprintf(&b, " in %s", e.File)
		if e.DocPosition > 0 {
			fmt.Fprintf(&b, " (document #%d)", e.DocPosition)
		}
	}
	b.WriteString(":\n")

	// Group errors by field path prefix for better readability
	for i, err := range e.Errors {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(formatSchemaError(err))
		if err.Line > 0 && e.Source != "" {
			if snippet := ExtractSourceSnippet(e.Source, err.Line, 2); snippet != "" {
				b.WriteString("\n")
				b.WriteString(snippet)
			}
		}
	}

	return strings.TrimSpace(b.String())
}

// formatSchemaError formats a single schema error with context and suggestions.
func formatSchemaError(err SchemaError) string {
	var b strings.Builder

	// Field path with visual indicator
	if err.Field != "" && err.Field != "(root)" {
		fmt.Fprintf(&b, "  ✗ %s", err.Field)
	} else {
		b.WriteString("  ✗ (document root)")
	}
	if err.Line > 0 {
		fmt.Fprintf(&b, " (line %d, col %d)", err.Line, err.Column)
	}
	b.WriteString("\n")

	// Description
	fmt.Fprintf(&b, "    %s\n", err.Description)

	// Show problematic value if available and small
	if err.Value != nil {
		valStr := fmt.Sprintf("%v", err.Value)
		if len(valStr) <= 50 {
			fmt.Fprintf(&b, "    got: %s\n", valStr)
		}
	}

	// Add suggestions for common issues
	if suggestion := getSuggestion(err); suggestion != "" {
		fmt.Fprintf(&b, "    hint: %s\n", suggestion)
	}

	return b.String()
}

// Hint returns the guidance line for a schema error. It is the same text the
// CLI formatter appends as "hint:" - exported so the structured diagnostic
// path (daemon → LSP/MCP) can carry it as a field.
func Hint(err SchemaError) string { return getSuggestion(err) }

// periodField matches the path of the period or the periods of a DataSet, and of
// a value inside.
var periodField = regexp.MustCompile(`(?:^|\.)(?:spec|dataset(?:\.\d+)?)\.period(s?)(\..+)?$`)

// inlineFieldRE matches the lower case path of a field that takes a name or an
// inline definition.
var inlineFieldRE = regexp.MustCompile(`(?:^|\.)(?:dataset|sumdataset|source|query|prql|dependencies)(?:\.\d+)?$`)

// deriveField matches the path of an entry in the derive of a DataSet, and of a
// field of it.
var deriveField = regexp.MustCompile(`(?:^|\.)(?:spec|dataset(?:\.\d+)?)\.derive\.([^.]+)(?:\.(from|shift|cumulate|rolling|grain))?$`)

// deriveHint returns the hint for an entry of derive, or an empty text.
func deriveHint(slot, key, desc string) string {
	const from = "'from' is the slot to read, for example ac1"
	const grain = "'grain' is the period that one row stands for: day, week, month, quarter or year"
	switch {
	case key == "shift" && strings.Contains(desc, "additional propert"):
		return "'shift' fills only pp1 to pp4. Use 'cumulate' for a running total or 'rolling' for a rolling sum"
	case key == "from":
		return from
	case key == "shift":
		return "Write a number and a unit in the singular, for example '1 year' or '3 month'"
	case key == "cumulate":
		return "Write where the total starts again: year, quarter, month, or none for never"
	case key == "rolling":
		return "Write a number and a unit, for example '12 months'"
	case key == "grain":
		return grain
	case strings.Contains(desc, "'not' failed"):
		return fmt.Sprintf("'%s' is not a scenario slot. Use ac1 to ac4, pp1 to pp4, fc1 to fc4 or pl1 to pl4", slot)
	case strings.Contains(desc, "missing propert") && strings.Contains(desc, "'from'") && strings.Contains(desc, "'grain'"):
		return from + ". " + grain
	case strings.Contains(desc, "missing propert") && strings.Contains(desc, "'from'"):
		return from
	case strings.Contains(desc, "missing propert") && strings.Contains(desc, "'grain'"):
		return grain
	case strings.Contains(desc, "missing propert"), strings.Contains(desc, "oneof"):
		if strings.HasPrefix(slot, "pp") {
			return "Write exactly one of 'shift', 'cumulate' and 'rolling'"
		}
		return "Write exactly one of 'cumulate' and 'rolling'"
	case strings.HasPrefix(slot, "pp"):
		return "Write for example { from: ac1, shift: 1 year, grain: month }"
	}
	return "Write for example { from: ac1, cumulate: year, grain: month }"
}

// getSuggestion returns a helpful hint for common schema errors.
func getSuggestion(err SchemaError) string {
	desc := strings.ToLower(err.Description)
	field := strings.ToLower(err.Field)

	// Before the hints for a type: "2026-Q3 in quotes" does not help with a day.
	if m := periodField.FindStringSubmatch(err.Field); m != nil {
		switch {
		case strings.Contains(desc, " is after to "): // see checkDataSets
			return ""
		case m[1] == "s" && strings.Contains(desc, "false schema"):
			return "Use 'period' or 'periods', not both"
		case m[1] == "s" && m[2] == "":
			return "Write a name and a period per line, for example 'Month: latest month'"
		}
		return "A period is a year, a quarter or a month, not a day. Write " + period.Forms
	}

	if m := deriveField.FindStringSubmatch(err.Field); m != nil {
		if strings.HasPrefix(desc, "derive") { // see CheckDerive
			return ""
		}
		return deriveHint(m[1], m[2], desc)
	}

	if m := mappingField.FindStringSubmatch(err.Field); m != nil {
		if strings.HasPrefix(desc, "mapping") || strings.HasPrefix(desc, "where") { // see CheckMapping
			return ""
		}
		return mappingHint(m, desc)
	}
	if desc == missingSource && hasMapping(err.Value) {
		return "'mapping' needs 'source', the name of the DataSource"
	}
	if strings.Contains(desc, "'mapping'") && strings.Contains(desc, "missing propert") {
		return "'where' of a DataSet works only next to 'mapping'. With 'query', write WHERE in the SQL"
	}
	if name := err.Field[strings.LastIndex(err.Field, ".")+1:]; strings.Contains(desc, "false schema") && (name == "query" || name == "prql") {
		return fmt.Sprintf("'mapping' writes the SQL, so '%s' does not go with it. Remove one of them", name)
	}

	// A key typed with no value yet ("kind: " → null; see friendlyDescription).
	if strings.Contains(desc, "no value provided") {
		switch {
		case strings.Contains(desc, "expected string"):
			return "Add a value after the colon (quote it to force a string)"
		case strings.Contains(desc, "expected array"):
			return "Add a YAML list under this key: one '- item' per line"
		case strings.Contains(desc, "expected object"):
			return "Add an indented block of 'key: value' pairs under this key"
		case strings.Contains(desc, "expected number"), strings.Contains(desc, "expected integer"):
			return "Add a numeric value after the colon"
		}
		return "Add a value after the colon"
	}

	// Missing required field
	if strings.Contains(desc, "missing propert") {
		if strings.Contains(field, "kind") {
			return "Add 'kind: <DocumentType>' to specify the document type"
		}
		if strings.Contains(field, "metadata") {
			return "Add 'metadata:' section with required fields"
		}
		if strings.Contains(field, "name") {
			return "Add 'name: <unique-identifier>' under metadata"
		}
		return "This field is required by the schema"
	}

	// Invalid enum value
	if strings.Contains(desc, "must be one of") {
		return "Check the allowed values in the schema documentation"
	}

	// An inline definition with a mistake inside, which has an error of its own.
	if inlineFieldRE.MatchString(field) && (strings.HasPrefix(desc, "got object") || strings.HasPrefix(desc, "got array")) {
		return ""
	}

	// Type mismatch
	if strings.Contains(desc, ", want ") {
		if strings.Contains(desc, "want string") {
			return "Wrap the value in quotes to make it a string"
		}
		if strings.Contains(desc, "want array") {
			return "Use YAML list syntax with '- ' prefix for each item"
		}
		if strings.Contains(desc, "want object") {
			return "Use YAML mapping syntax with 'key: value' pairs"
		}
	}

	// DataSource reader options
	if strings.Contains(desc, "'columnnames' required") {
		return "'columns' has only the types; without a header row 'columnNames' must list the names in the order of the file"
	}
	if strings.Contains(desc, "'header' required, if 'columns'") {
		return "Write 'header: false' when the file has no header row, or 'header: true' when 'columnNames' replaces the names in it"
	}
	if strings.HasSuffix(field, "range") && strings.Contains(desc, "pattern") {
		return "Write the cells as A4:D7, or as A4:D to read to the end of the sheet"
	}
	if strings.HasSuffix(field, "skiprows") && strings.Contains(desc, "must be 0") {
		return "'skipRows' does not go together with 'range': start the range at the header row"
	}

	// Additional properties
	if strings.Contains(desc, "additional propert") {
		// Extract property name from description
		re := regexp.MustCompile(`'([^']+)'`)
		if matches := re.FindStringSubmatch(err.Description); len(matches) > 1 {
			return fmt.Sprintf("'%s' is not a valid field; check for typos", matches[1])
		}
		return "Remove unknown fields or check for typos in field names"
	}

	return ""
}

// friendlyDescription rewrites the one raw jsonschema message that reads as
// gibberish while typing: a key with no value yet unmarshals to null, and
// "got null, want string" says nothing about the fix. Every other message
// passes through verbatim - "missing property 'x'" in particular is parsed
// downstream by the editor's quick-fix pipeline.
func friendlyDescription(msg string) string {
	if rest, ok := strings.CutPrefix(msg, "got null, want "); ok {
		return "no value provided (expected " + rest + ")"
	}
	return msg
}

// ValidateDocument verifies that the provided JSON manifest matches the report
// bundle schema. Delegates to schema.ValidateJSON for actual validation, and
// looks at the periods and the derive of each DataSet after it.
func ValidateDocument(doc []byte) error {
	if err := schema.ValidateJSON(doc); err != nil {
		return toSchemaValidationError(err)
	}
	return checkDataSets(doc)
}

// ValidateDocumentWith is ValidateDocument against a compiled schema, e.g. one
// that includes plugin kinds.
func ValidateDocumentWith(v *schema.Validator, doc []byte) error {
	if err := v.ValidateJSON(doc); err != nil {
		return toSchemaValidationError(err)
	}
	return checkDataSets(doc)
}

const missingSource = "missing property 'source'"

// hasMapping reports whether the value of an error is a DataSet with a mapping.
func hasMapping(value any) bool {
	fields, _ := value.(map[string]any) //nolint:errcheck // any other value has none
	return fields["mapping"] != nil
}

func toSchemaValidationError(err error) error {
	if err == nil {
		return nil
	}

	// Convert schema.ValidationError to spec.SchemaValidationError for
	// backwards compatibility and enhanced error formatting with suggestions.
	issues := schema.GetValidationIssues(err)
	if issues == nil {
		// Not a validation error, return as-is
		return err
	}

	errors := make([]SchemaError, 0, len(issues))
	for i, issue := range issues {
		if hasMapping(issue.Value) {
			// A DataSet needs one of query, prql and source, and a mapping needs source.
			same := func(other schema.ValidationIssue) bool {
				return other.Path == issue.Path && other.Message == issue.Message
			}
			if issue.Message == "missing property 'query'" || issue.Message == "missing property 'prql'" ||
				issue.Message == missingSource && slices.ContainsFunc(issues[:i], same) {
				continue
			}
		}
		errors = append(errors, SchemaError{
			Field:       issue.Path,
			Description: friendlyDescription(issue.Message),
			Value:       issue.Value,
			Context:     issue.Path,
		})
	}

	// Sort errors by field path for consistent output
	sort.Slice(errors, func(i, j int) bool {
		return errors[i].Field < errors[j].Field
	})

	return &SchemaValidationError{Errors: errors}
}
