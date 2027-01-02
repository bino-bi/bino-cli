package spec

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestFriendlyDescription(t *testing.T) {
	cases := []struct{ in, want string }{
		{"got null, want string", "no value provided (expected string)"},
		{"got null, want array", "no value provided (expected array)"},
		{"got null, want object", "no value provided (expected object)"},
		// Everything else passes through verbatim - downstream parsers depend on it.
		{"missing property 'spec'", "missing property 'spec'"},
		{"got number, want string", "got number, want string"},
		{"additional properties 'foo' not allowed", "additional properties 'foo' not allowed"},
	}
	for _, tc := range cases {
		if got := friendlyDescription(tc.in); got != tc.want {
			t.Errorf("friendlyDescription(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestHint(t *testing.T) {
	cases := []struct {
		name     string
		err      SchemaError
		contains string
	}{
		{
			name:     "null string value",
			err:      SchemaError{Field: "kind", Description: "no value provided (expected string)"},
			contains: "after the colon",
		},
		{
			name:     "null array value",
			err:      SchemaError{Field: "spec.scenarios", Description: "no value provided (expected array)"},
			contains: "- item",
		},
		{
			name:     "null object value",
			err:      SchemaError{Field: "spec", Description: "no value provided (expected object)"},
			contains: "key: value",
		},
		{
			name:     "missing kind",
			err:      SchemaError{Field: "kind", Description: "missing property 'kind'"},
			contains: "kind: <DocumentType>",
		},
		{
			name:     "missing other property",
			err:      SchemaError{Field: "spec.dataset", Description: "missing property 'dataset'"},
			contains: "required by the schema",
		},
		{
			name:     "non-null type mismatch",
			err:      SchemaError{Field: "spec.limit", Description: "got string, want number"},
			contains: "",
		},
		{
			name:     "want string mismatch",
			err:      SchemaError{Field: "spec.title", Description: "got number, want string"},
			contains: "quotes",
		},
		{
			name:     "day as a period",
			err:      SchemaError{Field: "spec.period", Description: "'2026-09-01' does not match pattern '^...$'"},
			contains: "not a day. Write 2026, 2026-Q3, 2026-09, latest month",
		},
		{
			name:     "period in a list of an inline dataset",
			err:      SchemaError{Field: "spec.children.0.spec.dataset.1.period.0", Description: "got boolean, want string"},
			contains: "Write 2026, 2026-Q3",
		},
		{
			name:     "periods without a name",
			err:      SchemaError{Field: "spec.periods", Description: "got string, want object"},
			contains: "Month: latest month",
		},
		{
			name:     "text with a colon is a map",
			err:      SchemaError{Field: "spec.title", Description: "got object, want string"},
			contains: "quotes",
		},
		{
			name:     "constant with the name period",
			err:      SchemaError{Field: "spec.constants.period", Description: "got number, want string"},
			contains: "quotes",
		},
		{
			name:     "additional property",
			err:      SchemaError{Field: "spec.bogus", Description: "additional properties 'bogus' not allowed"},
			contains: "check for typos",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Hint(tc.err)
			if tc.contains == "" {
				return // no assertion on wording, only that Hint doesn't panic
			}
			if !strings.Contains(got, tc.contains) {
				t.Errorf("Hint(%q) = %q, want it to mention %q", tc.err.Description, got, tc.contains)
			}
		})
	}
}

// The dataset is an object where a name or a list fits too. Quotes do not help
// then, the mistake is inside.
func TestHint_InlineDataSet(t *testing.T) {
	err := ValidateDocument([]byte(`{"apiVersion":"bino.bi/v1alpha1","kind":"Table","metadata":{"name":"a"},"spec":{"dataset":{"query":"x","period":"2026-09-01"}}}`))
	if err == nil || strings.Count(err.Error(), "hint: ") != 1 || !strings.Contains(err.Error(), "hint: A period is") {
		t.Errorf("got %v, want the one hint for the period", err)
	}
}

// TestHintDataSourceOptions runs the schema, so that the hints follow its words.
func TestHintDataSourceOptions(t *testing.T) {
	for _, tc := range []struct{ spec, want string }{
		{`{"type": "csv", "path": "a.csv", "header": false, "columns": {"a": "INTEGER"}}`, "in the order of the file"},
		{`{"type": "csv", "path": "a.csv", "columnNames": ["a"], "columns": {"a": "INTEGER"}}`, "header: false"},
		{`{"type": "excel", "path": "a.xlsx", "range": "a4:d7"}`, "A4:D"},
		{`{"type": "excel", "path": "a.xlsx", "range": "A4:D7", "skipRows": 3}`, "start the range at the header row"},
	} {
		err := ValidateDocument([]byte(`{"apiVersion": "bino.bi/v1alpha1", "kind": "DataSource", "metadata": {"name": "src"}, "spec": ` + tc.spec + `}`))
		var invalid *SchemaValidationError
		if !errors.As(err, &invalid) {
			t.Errorf("%s: error = %v, want a schema error", tc.spec, err)
			continue
		}
		hints := ""
		for _, e := range invalid.Errors {
			hints += Hint(e) + "\n"
		}
		if !strings.Contains(hints, tc.want) {
			t.Errorf("%s: errors = %v, hints = %q, want %q in them", tc.spec, err, hints, tc.want)
		}
	}
}

func TestInlineDataSourceKeepsLocale(t *testing.T) {
	const in = `{"type":"csv","path":"a.csv","locale":"de","decimalSeparator":"."}`
	var ds InlineDataSource
	if err := json.Unmarshal([]byte(in), &ds); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(ds)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != in {
		t.Errorf("spec = %s, want %s", out, in)
	}
}

func TestInlineDataSourceKeepsRange(t *testing.T) {
	const in = `{"type":"excel","path":"a.xlsx","sheet":"S","range":"A4:D7"}`
	var ds InlineDataSource
	if err := json.Unmarshal([]byte(in), &ds); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(ds)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != in {
		t.Errorf("spec = %s, want %s", out, in)
	}
}

// The hint hangs on the message of the schema library.
func TestHint_PeriodAndPeriods(t *testing.T) {
	err := ValidateDocument([]byte(`{"apiVersion":"bino.bi/v1alpha1","kind":"DataSet","metadata":{"name":"a"},"spec":{"query":"x","period":2026,"periods":{"A":2026}}}`))
	if err == nil || !strings.Contains(err.Error(), "Use 'period' or 'periods', not both") {
		t.Errorf("got %v", err)
	}
}

// A range that ends before it starts fits the schema. It needs no data to see it.
func TestValidateDocument_PeriodRange(t *testing.T) {
	const doc = `{"apiVersion":"bino.bi/v1alpha1","kind":%q,"metadata":{"name":"a"},"spec":%s}`
	for _, tt := range []struct{ kind, spec, field string }{
		{"DataSet", `{"query":"x","period":{"from":"2026-09","to":"2026-01"}}`, "spec.period"},
		{"DataSet", `{"query":"x","period":[2025,{"from":2026,"to":"2025-Q4"}]}`, "spec.period"},
		{"DataSet", `{"query":"x","periods":{"A":2026,"B":{"from":"2026-02","to":"2026-Q1"},"C":{"from":"2026-02","to":"2026-01"}}}`, "spec.periods.C"},
		{"Table", `{"dataset":{"query":"x","period":{"from":"2026-09","to":"2026-01"}}}`, "spec.dataset.period"},
		{"LayoutPage", `{"children":[{"kind":"Table","spec":{"dataset":{"query":"x","period":{"from":"2026-09","to":"2026-01"}}}}]}`, "spec.children.0.spec.dataset.period"},
		{"DataSet", `{"query":"x","period":{"from":"2026-Q3","to":"2026-09"},"constants":{"period":{"from":"2026-09","to":"2026-01"}}}`, ""},
	} {
		err := ValidateDocument(fmt.Appendf(nil, doc, tt.kind, tt.spec))
		if tt.field == "" {
			if err != nil {
				t.Errorf("%s: %v", tt.spec, err)
			}
			continue
		}
		var invalid *SchemaValidationError
		if !errors.As(err, &invalid) || len(invalid.Errors) != 1 || invalid.Errors[0].Field != tt.field ||
			!strings.Contains(invalid.Errors[0].Description, " is after to ") || Hint(invalid.Errors[0]) != "" {
			t.Errorf("%s: error %v, want one at %s", tt.spec, err, tt.field)
		}
	}
}

// A mistake inside an inline definition has an error of its own, so the errors
// about the other forms of the field get no hint.
func TestHint_NoneForInlineDefinition(t *testing.T) {
	for _, field := range []string{"spec.source", "spec.dependencies.0", "spec.query", "spec.children.0.spec.dataset", "spec.children.0.spec.dataset.1", "spec.sumDataset"} {
		for _, got := range []string{"got object, want string", "got array, want object"} {
			if hint := Hint(SchemaError{Field: field, Description: got}); hint != "" {
				t.Errorf("%s: %s: hint %q", field, got, hint)
			}
		}
	}
}
