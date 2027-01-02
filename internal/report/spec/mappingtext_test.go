package spec

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// decodeTexts reads a document as the loader does.
func decodeTexts(t *testing.T, doc string) string {
	t.Helper()
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(doc), &node); err != nil {
		t.Fatal(err)
	}
	MappingTexts(&node, isSource)
	var out map[string]any
	if err := node.Decode(&out); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func isSource(kind string) bool { return kind == "DataSource" || kind == "Crm" }

func TestMappingTexts(t *testing.T) {
	for _, tt := range []struct{ name, doc, want string }{
		{"where", "kind: DataSet\nspec:\n  where: {Konto: 0400, Preis: [1.10, 1e3, ~], 2024: 0x10, Tag: {from: 2026-1-5, to: 1_000}, Aktiv: {not: true}, Leer: null, Auch: , T: 'x', N: 'null'}",
			`{"kind":"DataSet","spec":{"where":{"2024":"0x10","Aktiv":{"not":"true"},"Auch":null,"Konto":"0400","Leer":null,"N":"null","Preis":["1.10","1e3",null],"T":"x","Tag":{"from":"2026-1-5","to":"1_000"}}}}`},
		{"mapping", "kind: DataSet\nspec:\n  mapping:\n    ac1: {column: 2024, count: true, negate: true, where: {Konto: 0400}}\n    ac2: {negate: {007: 08}}\n    ac3: 2025\n    category: {value: 010, order: [01, 1.0]}\n    date: {column: 5, year: 2026, grain: month}",
			`{"kind":"DataSet","spec":{"mapping":{"ac1":{"column":"2024","count":true,"negate":true,"where":{"Konto":"0400"}},"ac2":{"negate":{"007":"08"}},"ac3":"2025","category":{"order":["01","1.0"],"value":"010"},"date":{"column":"5","grain":"month","year":"2026"}}}}`},
		{"inline", "kind: LayoutPage\nspec:\n  children:\n    - kind: Table\n      spec:\n        dataset: [a, {source: s, where: {K: 01}, mapping: {ac1: {column: U, where: {K: 02}}}, constants: {where: {K: 03}}}]\n        where: {K: 04}",
			`{"kind":"LayoutPage","spec":{"children":[{"kind":"Table","spec":{"dataset":["a",{"constants":{"where":{"K":3}},"mapping":{"ac1":{"column":"U","where":{"K":"02"}}},"source":"s","where":{"K":"01"}}],"where":{"K":4}}}]}}`},
		{"alias", "kind: DataSet\nspec:\n  constants: {a: &a 0400, b: &b [01, *a], c: &c {column: 07, <<: {where: {K: *a}}}}\n  where: {K: *a, L: *b}\n  mapping: {ac1: *c, ac2: {<<: *c, column: 08}}",
			`{"kind":"DataSet","spec":{"constants":{"a":256,"b":[1,256],"c":{"column":7,"where":{"K":256}}},"mapping":{"ac1":{"column":"07","where":{"K":"0400"}},"ac2":{"column":"08","where":{"K":"0400"}}},"where":{"K":"0400","L":["01","0400"]}}}`},
		{"data of a source", "kind: DataSource\nspec:\n  content: [{dataset: {where: {K: 01}}}]",
			`{"kind":"DataSource","spec":{"content":[{"dataset":{"where":{"K":1}}}]}}`},
		{"source of a plugin", "kind: Crm\nspec: {dataset: {where: {active: true, top: 5}}}",
			`{"kind":"Crm","spec":{"dataset":{"where":{"active":true,"top":5}}}}`},
		{"no mapping", "kind: DataSet\nspec:\n  query: 0400\n  constants: {where: 01, mapping: {ac1: 02}}",
			`{"kind":"DataSet","spec":{"constants":{"mapping":{"ac1":2},"where":1},"query":256}}`},
	} {
		if got := decodeTexts(t, tt.doc); got != tt.want {
			t.Errorf("%s:\n got %s\nwant %s", tt.name, got, tt.want)
		}
	}
}

// Every level refers to the level below it ten times. The text rule must not
// write that out.
func TestMappingTexts_ManyAliases(t *testing.T) {
	doc := "kind: DataSet\nspec:\n  constants:\n    a0: &a0 {K: 01}\n"
	for i := range 30 {
		doc += fmt.Sprintf("    a%d: &a%d [%s]\n", i+1, i+1, strings.TrimSuffix(strings.Repeat(fmt.Sprintf("*a%d, ", i), 10), ", "))
	}
	doc += "  where: {K: *a30}\n"
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(doc), &node); err != nil {
		t.Fatal(err)
	}
	MappingTexts(&node, isSource)
	var out any
	if node.Decode(&out) == nil {
		t.Error("the decoder must refuse the aliases")
	}
}
