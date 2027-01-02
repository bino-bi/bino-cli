package schema

import (
	"encoding/json"
	"testing"

	"gopkg.in/yaml.v3"
)

// A written mapping has the columns in the order of reading, a word for a
// beginner, and each value as a text, so that no reader changes it.
func TestMappingYAML(t *testing.T) {
	const spec = `{"where": {"Version": ["Ist", "Plan", null], "Konto": {"not": 4000000}},
		"mapping": {
			"pl1": {"where": {"Version": "Plan"}, "column": "Umsatz"},
			"ac2": {"count": true}, "ac1": {"negate": true, "column": "Umsatz", "where": {"Tag": {"to": "0400", "from": "1.10"}}},
			"_Ort": "Ort", "operation": {"value": "-"}, "date": {"format": "%d.%m.%Y", "column": "Monat: neu"},
			"categoryIndex": "Nr", "category": {"order": ["Süd", "on", "a, b\nc"], "column": "Region"}}}`
	var ds DataSetSpec
	if err := json.Unmarshal([]byte(spec), &ds); err != nil {
		t.Fatal(err)
	}
	ds.Source = &DataSourceRef{Ref: "sales_csv"}
	doc := NewDocument(KindDataSet, "sales")
	doc.Spec = ds
	got, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	const want = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
    name: sales
spec:
    source: sales_csv
    where:
        # Only these rows of the source count.
        Konto: {not: "4000000"}
        Version: [Ist, Plan, null]
    mapping:
        # Left is a column of Bino, right a column of the source.
        category: {column: Region, order: [Süd, "on", "a, b\nc"]}
        categoryIndex: Nr
        date: {column: 'Monat: neu', format: '%d.%m.%Y'}
        operation: {value: '-'}
        _Ort: Ort
        # Numbers: ac is actual, pp a previous period, fc forecast, pl plan.
        # Bino adds up the rows with the same values in the columns above.
        # where picks the rows that count for one number.
        ac1: {column: Umsatz, where: {Tag: {from: "1.10", to: "0400"}}, negate: true}
        ac2: {count: true}
        pl1: {column: Umsatz, where: {Version: Plan}}
`
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if err := Validate(got); err != nil {
		t.Error(err)
	}
}
