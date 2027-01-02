package spec

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseMapping(t *testing.T) {
	const in = `{
		"where": {"Version": ["Ist", "Plan", null], "Jahr": {"from": "2025"}, "Test": {"not": null}},
		"mapping": {
			"_note": {"value": "x"},
			"category": {"column": "Region", "order": ["Süd", "Nord"]},
			"categoryIndex": "Nr",
			"date": {"column": "Monat", "year": "2026", "grain": "month"},
			"ac1": {"column": "Umsatz", "where": {"Version": "Ist", "Betrag": {"from": "1", "to": "4999"}}, "negate": {"Konto": {"not": ["a", "b"]}}},
			"pl1": "Plan", "ac2": {"count": true}, "pl2": {"column": "Plan", "negate": true}
		}}`
	var ds InlineDataSet
	if err := json.Unmarshal([]byte(in), &ds); err != nil {
		t.Fatal(err)
	}
	got, faults := ParseMapping(ds.Mapping, ds.Where)
	if len(faults) > 0 {
		t.Fatal(faults)
	}
	want := Mapping{
		Where: []Condition{{Column: "Jahr", From: "2025"}, {Column: "Test", Not: true, Null: true}, {Column: "Version", Values: []string{"Ist", "Plan"}, Null: true}},
		Slots: []SlotMapping{
			{
				Name: "ac1", Column: "Umsatz",
				Where:       []Condition{{Column: "Betrag", From: "1", To: "4999"}, {Column: "Version", Values: []string{"Ist"}}},
				NegateWhere: []Condition{{Column: "Konto", Not: true, Values: []string{"a", "b"}}},
			},
			{Name: "ac2", Count: true},
			{Name: "pl1", Column: "Plan"},
			{Name: "pl2", Column: "Plan", Negate: true},
		},
		Columns: []ColumnMapping{
			{Name: "category", Column: "Region", Order: []string{"Süd", "Nord"}},
			{Name: "categoryIndex", Column: "Nr"},
			{Name: "date", Column: "Monat", Year: "2026", Grain: "month"},
			{Name: "_note", Value: "x"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// The schema cannot see these faults, and they need no data. A fault has the
// field it is in, and its text is the help, so there is no other hint.
func TestValidateDocument_Mapping(t *testing.T) {
	const doc = `{"apiVersion":"bino.bi/v1alpha1","kind":%q,"metadata":{"name":"a"},"spec":%s}`
	for _, tt := range []struct{ kind, spec, field, message string }{
		{"DataSet", `{"source":"s","where":{"A":["b",null]},"mapping":{"category":"R","date":"M","ac1":{"column":"U","where":{"A":{"from":"1"}},"negate":{"K":"x"}},"pp2":"V"},"derive":{"pp1":{"from":"ac1","shift":"1 year","grain":"month"}},"assert":{"pp2":{"from":"ac1","shift":"1 year","grain":"month"}},"period":"latest month"}`, "", ""},
		{"DataSet", `{"source":"s","mapping":{"date":"M","ac1":"U","pp1":"V"},"derive":{"pp1":{"from":"ac1","shift":"1 year","grain":"month"}}}`, "spec.mapping.pp1", "pp1 is in mapping and in derive"},
		{"DataSet", `{"source":"s","mapping":{"date":"M","ac1":"U"},"derive":{"pl2":{"from":"pl1","cumulate":"year","grain":"month"}}}`, "spec.derive.pl2.from", "pl1 is not in mapping"},
		{"DataSet", `{"source":"s","mapping":{"date":"M","ac1":"U"},"assert":{"pp1":{"from":"ac1","shift":"1 year","grain":"month"}}}`, "spec.assert.pp1", "pp1 is not in mapping"},
		{"DataSet", `{"source":"s","mapping":{"date":"M","pp1":"U"},"assert":{"pp1":{"from":"ac1","shift":"1 year","grain":"month"}}}`, "spec.assert.pp1.from", "ac1 is not in mapping"},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U"},"derive":{"pp1":{"from":"ac1","shift":"1 year","grain":"month"}}}`, "spec.mapping", "derive needs the column date"},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U"},"period":2026}`, "spec.mapping", "period needs the column date"},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U","date":"M","setname":"S"},"periods":{"A":2026}}`, "spec.mapping.setname", "periods writes its names into setname"},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U","categoryIndex":"Nr"}}`, "spec.mapping.categoryIndex", "needs category"},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U","setnameIndex":"Nr"}}`, "spec.mapping.setnameIndex", "needs setname"},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U","category":{"column":"R","order":["A","B","A"]}}}`, "spec.mapping.category.order", `order has "A" twice`},
		{"DataSet", `{"source":"s","mapping":{"ac1":{"column":"U","where":{"A":"a\u0000b"}}}}`, "spec.mapping.ac1.where.A", "NUL"},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U","_Note":"A","_note":"B"}}`, "spec.mapping._note", `"_note" and "_Note" are the same column`},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U","_Ä":"A","_ä":"B"}}`, "", ""},
		{"DataSet", `{"source":"s","mapping":{"ac1":"U","_a\u0000b":"A"}}`, "spec.mapping._a\x00b", "NUL"},
		{"Table", `{"dataset":["sales",{"source":"s","mapping":{"ac1":"U","categoryIndex":"Nr"}}]}`, "spec.dataset.1.mapping.categoryIndex", "needs category"},
		{"DataSet", `{"query":"x","constants":{"mapping":{"categoryIndex":"Nr"}}}`, "", ""},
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
			!strings.Contains(invalid.Errors[0].Description, tt.message) || Hint(invalid.Errors[0]) != "" {
			t.Errorf("%s: error %v, want one at %s with %q", tt.spec, err, tt.field, tt.message)
		}
	}
}

// The schema finds these. The hint says what to write.
func TestHint_Mapping(t *testing.T) {
	const condition = "a value, a list, null, { from: 1, to: 9 } or { not: ... }"
	for _, tt := range []struct{ spec, field, want string }{
		{`{"query":"x","source":"s","mapping":{"ac1":"U"}}`, "spec.query", "'mapping' writes the SQL, so 'query' does not go with it"},
		{`{"prql":"x","source":"s","mapping":{"ac1":"U"}}`, "spec.prql", "'prql' does not go with it"},
		{`{"source":"s","where":{"A":"b"}}`, "spec", "'where' of a DataSet works only next to 'mapping'"},
		{`{"source":"s","mapping":{}}`, "spec.mapping", "for example ac1: Sales"},
		{`{"source":"s","mapping":"U"}`, "spec.mapping", "for example ac1: Sales"},
		{`{"source":"s","mapping":{"ac9":"U"}}`, "spec.mapping.ac9", "'ac9' is no column of Bino"},
		{`{"source":"s","mapping":{"Category":"U"}}`, "spec.mapping.Category", "'Category' is no column of Bino, did you mean category?"},
		{`{"source":"s","mapping":{"AC1":"U"}}`, "spec.mapping.AC1", "did you mean ac1?"},
		{`{"source":"s","mapping":{"row_group":"U"}}`, "spec.mapping.row_group", "did you mean rowGroup?"},
		{`{"source":"s","mapping":{"ac5":"U"}}`, "spec.mapping.ac5", "Use a slot (ac1 to ac4"},
		{`{"source":"s","mapping":{"ac1":"U","where":{"A":"b"}}}`, "spec.mapping.where", "'where' goes next to 'mapping', or into the object of a slot"},
		{`{"source":"s","mapping":{"ac1":"U","source":"s"}}`, "spec.mapping.source", "'source' goes next to 'mapping'"},
		{`{"source":"s","mapping":{"ac1":"U","derive":{}}}`, "spec.mapping.derive", "'derive' goes next to 'mapping'"},
		{`{"source":"s","mapping":{"ac1":"U","order":["A"]}}`, "spec.mapping.order", "'order' goes into the object of a column, for example category: { column: Region, order: [South, North] }"},
		{`{"source":"s","mapping":{"category":{"column":["R","V"]}}}`, "spec.mapping.category.column", "Write the name of one column of the source"},
		{`{"source":"s","mapping":{"ac1":{"column":["U","K"]}}}`, "spec.mapping.ac1.column", "Write the name of one column of the source"},
		{`{"source":"s","mapping":{"ac1":{"column":null}}}`, "spec.mapping.ac1.column", "Write the name of one column of the source"},
		{`{"source":"s","mapping":{"date":{"column":["U","K"]}}}`, "spec.mapping.date.column", "Write the name of one column of the source"},
		{`{"source":"s","mapping":{"category":{"value":["A","B"]}}}`, "spec.mapping.category.value", "Write one text"},
		{`{"source":"s","mapping":{"ac1":["U","V"]}}`, "spec.mapping.ac1", "the name of one column of the source"},
		{`{"source":"s","mapping":{"ac1":{}}}`, "spec.mapping.ac1", "'column' or 'count: true'"},
		{`{"source":"s","mapping":{"ac1":{"column":"U","count":true}}}`, "spec.mapping.ac1.column", "'column' or 'count: true'"},
		{`{"source":"s","mapping":{"ac1":{"column":"U","sum":true}}}`, "spec.mapping.ac1.sum", "'column', 'count', 'where' and 'negate'"},
		{`{"source":"s","mapping":{"ac1":{"column":"U","negate":"yes"}}}`, "spec.mapping.ac1.negate", "'true'"},
		{`{"source":"s","mapping":{"ac1":{"column":"U","where":"A = 1"}}}`, "spec.mapping.ac1.where", "{ Version: Actual }"},
		{`{"source":"s","mapping":{"ac1":{"column":"U","where":{"A":{"gt":1}}}}}`, "spec.mapping.ac1.where.A.gt", condition},
		{`{"source":"s","mapping":{"ac1":{"column":"U","where":{"A":{"not":{"not":1}}}}}}`, "spec.mapping.ac1.where.A.not", condition},
		{`{"source":"s","mapping":{"ac1":{"column":"U","where":{"A":{"not":1,"from":2}}}}}`, "spec.mapping.ac1.where.A", condition},
		{`{"source":"s","mapping":{"ac1":"U"},"where":"Version = 'Ist'"}`, "spec.where", "{ Version: Actual }"},
		{`{"source":"s","mapping":{"ac1":"U"},"where":["Ist"]}`, "spec.where", "{ Version: Actual }"},
		{`{"source":"s","mapping":{"ac1":"U"},"where":{}}`, "spec.where", "{ Version: Actual }"},
		{`{"source":"s","mapping":{"ac1":"U"},"where":null}`, "spec.where", "{ Version: Actual }"},
		{`{"source":"s","mapping":{"ac1":"U"},"where":{"A":[]}}`, "spec.where.A", condition},
		{`{"source":"s","mapping":{"ac1":{"column":"U","negate":{"A":{}}}}}`, "spec.mapping.ac1.negate.A", condition},
		{`{"source":"s","mapping":{"ac1":{"column":"U","where":{"A":{"from":null}}}}}`, "spec.mapping.ac1.where.A.from", "leave the side out"},
		{`{"source":"s","mapping":{"category":{"order":["x"]}}}`, "spec.mapping.category", "'column' or 'value'"},
		{`{"source":"s","mapping":{"category":{"column":"U","value":"x"}}}`, "spec.mapping.category.column", "'column' or 'value'"},
		{`{"source":"s","mapping":{"category":{"column":"U","order":"A"}}}`, "spec.mapping.category.order", "[South, North]"},
		{`{"source":"s","mapping":{"operation":{"column":"U","order":["+"]}}}`, "spec.mapping.operation.order", "'column' and 'value'"},
		{`{"source":"s","mapping":{"categoryIndex":{"value":1}}}`, "spec.mapping.categoryIndex.value", "only 'column'"},
		{`{"source":"s","mapping":{"date":{"column":"U","grain":"months"}}}`, "spec.mapping.date.grain", "day, week, month, quarter or year"},
		{`{"source":"s","mapping":{"date":{"column":"U","year":2026,"format":"%d"}}}`, "spec.mapping.date.format", "'format' does not go with 'year'"},
		{`{"source":"s","mapping":{"date":{"year":2026}}}`, "spec.mapping.date", "'column' is the column"},
	} {
		for _, doc := range []string{
			`{"apiVersion":"bino.bi/v1alpha1","kind":"DataSet","metadata":{"name":"a"},"spec":` + tt.spec + `}`,
			`{"apiVersion":"bino.bi/v1alpha1","kind":"Table","metadata":{"name":"a"},"spec":{"dataset":[` + tt.spec + `]}}`,
		} {
			field := tt.field
			if strings.Contains(doc, `"Table"`) {
				field = strings.Replace(field, "spec", "spec.dataset.0", 1)
			}
			var invalid *SchemaValidationError
			if err := ValidateDocument([]byte(doc)); !errors.As(err, &invalid) {
				t.Errorf("%s: error %v, want a schema error", doc, err)
				continue
			}
			found := false
			for _, e := range invalid.Errors {
				found = found || e.Field == field && strings.Contains(Hint(e), tt.want)
			}
			if !found {
				t.Errorf("%s: %v\nwant at %s: %q", doc, invalid, field, tt.want)
			}
		}
	}
}

// Without source there is one error, and it does not ask for a query.
func TestValidateDocument_MappingWithoutSource(t *testing.T) {
	for _, doc := range []string{
		`{"apiVersion":"bino.bi/v1alpha1","kind":"DataSet","metadata":{"name":"a"},"spec":{"mapping":{"ac1":"U"}}}`,
		`{"apiVersion":"bino.bi/v1alpha1","kind":"DataSet","metadata":{"name":"a"},"spec":{"dependencies":["s"],"mapping":{"ac1":"U"}}}`,
	} {
		var invalid *SchemaValidationError
		if err := ValidateDocument([]byte(doc)); !errors.As(err, &invalid) || len(invalid.Errors) != 1 {
			t.Errorf("%s: %v, want one error", doc, err)
			continue
		}
		e := invalid.Errors[0]
		if e.Field != "spec" || e.Description != "missing property 'source'" || Hint(e) != "'mapping' needs 'source', the name of the DataSource" {
			t.Errorf("%s: %+v, hint %q", doc, e, Hint(e))
		}
	}
}
