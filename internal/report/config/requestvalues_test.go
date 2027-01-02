package config

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// newTestTemplates loads one manifest file and returns its templates for the
// query params with the given names.
func newTestTemplates(t *testing.T, manifest string, names ...string) *RequestTemplates {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("write a.yaml: %v", err)
	}
	refs := make(map[string]struct{}, len(names))
	for _, name := range names {
		t.Setenv(name, "") // restores the caller's value after the test
		os.Unsetenv(name)
		refs[name] = struct{}{}
	}
	docs, err := LoadDirWithOptions(context.Background(), dir, LoadOptions{})
	if err != nil {
		t.Fatalf("load docs: %v", err)
	}
	templates, err := NewRequestTemplates(docs, refs, nil, nil)
	if err != nil {
		t.Fatalf("new templates: %v", err)
	}
	return templates
}

func sentText(name, value string) QueryValues {
	return QueryValues{Sent: map[string]QueryValue{name: {Text: value}}}
}

// specOf returns the spec of the first document of docs.
func specOf(t *testing.T, docs []Document) map[string]any {
	t.Helper()
	var doc struct {
		Spec map[string]any `json:"spec"`
	}
	if err := json.Unmarshal(docs[0].Raw, &doc); err != nil {
		t.Fatalf("decode %s: %v", docs[0].Raw, err)
	}
	return doc.Spec
}

// TestRequestTemplates_FillTypes checks the type that a filled scalar gets.
func TestRequestTemplates_FillTypes(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: rows
spec:
  type: inline
  content:
    - plain: ${N}
      inlineDefault: ${N:3}
      quoted: "${N}"
      single: '${N}'
      escaped: \${N}
      two: ${N} ${N}
      block: |-
        ${N}
      flow: [${N:1, 2}, z]
      tagged: !!int "${N:4}"
      anchors: [&entry ${N:6}]
      alias: *entry
      params: ${N:p}
      page: a column
`
	templates := newTestTemplates(t, manifest, "N")
	tests := []struct {
		name   string
		values QueryValues
		want   map[string]any
	}{
		{"number", sentText("N", "5"), map[string]any{
			"plain": 5.0, "inlineDefault": 5.0, "quoted": "5", "single": "5", "escaped": "${N}",
			"two": "5 5", "block": "5", "flow": []any{5.0, "z"},
			"tagged": 5.0, "anchors": []any{5.0}, "alias": 5.0, "params": 5.0, "page": "a column",
		}},
		{"text that reads like YAML", sentText("N", "a_b, c"), nil},
		{"text", sentText("N", "a b"), map[string]any{
			"plain": "a b", "inlineDefault": "a b", "quoted": "a b", "single": "a b", "escaped": "${N}",
			"two": "a b a b", "block": "a b", "flow": []any{"a b", "z"},
			"tagged": "a b", "anchors": []any{"a b"}, "alias": "a b", "params": "a b", "page": "a column",
		}},
		{"empty", sentText("N", ""), map[string]any{
			"plain": nil, "inlineDefault": nil, "quoted": "", "single": "", "escaped": "${N}",
			"two": " ", "block": "", "flow": []any{"z"},
			"tagged": nil, "anchors": []any{}, "alias": nil, "params": nil, "page": "a column",
		}},
		{"not sent", QueryValues{}, map[string]any{
			"plain": nil, "inlineDefault": 3.0, "quoted": "", "single": "", "escaped": "${N}",
			"two": nil, "block": "", "flow": []any{1.0, 2.0, "z"},
			"tagged": 4.0, "anchors": []any{6.0}, "alias": 6.0, "params": "p", "page": "a column",
		}},
		{"default", QueryValues{Defaults: map[string]string{"N": "true"}}, map[string]any{
			"plain": true, "inlineDefault": true, "quoted": "true", "single": "true", "escaped": "${N}",
			"two": "true true", "block": "true", "flow": []any{true, "z"},
			"tagged": true, "anchors": []any{true}, "alias": true, "params": true, "page": "a column",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docs, err := templates.Fill(context.Background(), tt.values, "", "")
			if tt.want == nil {
				assertRefused(t, err, "N")
				return
			}
			if err != nil {
				t.Fatalf("fill: %v", err)
			}
			rows, _ := specOf(t, docs)["content"].([]any)
			if len(rows) != 1 || !reflect.DeepEqual(rows[0], tt.want) {
				t.Errorf("content = %v, want %v", rows, tt.want)
			}
		})
	}
}

func assertRefused(t *testing.T, err error, names ...string) {
	t.Helper()
	var refused *RefusedValueError
	if !errors.As(err, &refused) || !slices.Equal(refused.Names, names) {
		t.Errorf("err = %v, want %v refused", err, names)
	}
}

// TestRequestTemplates_DataSourceQuery checks the query of a DataSource. The
// language depends on its type.
func TestRequestTemplates_DataSourceQuery(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: remote
spec:
  type: postgres_query
  connection: {host: localhost, port: 5432, database: db, user: u}
  query: SELECT * FROM t WHERE region = '${REGION}' ORDER BY ${SORT:region}
`
	templates := newTestTemplates(t, manifest, "REGION", "SORT")
	docs, err := templates.Fill(context.Background(), sentText("REGION", "O'Brien"), "", "")
	if err != nil {
		t.Fatalf("fill: %v", err)
	}
	if got, want := specOf(t, docs)["query"], "SELECT * FROM t WHERE region = 'O''Brien' ORDER BY region"; got != want {
		t.Errorf("query = %q, want %q", got, want)
	}
	_, err = templates.Fill(context.Background(), sentText("SORT", "amount"), "", "")
	assertRefused(t, err, "SORT")
}

// TestRequestTemplates_ValueOrder checks which value a reference gets: the
// request, the default of the query param, the environment, the inline default.
func TestRequestTemplates_ValueOrder(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: Text
metadata:
  name: note
spec:
  value: "${N:inline}"
`
	templates := newTestTemplates(t, manifest, "N", "BINO_DATA_TOKEN_N")
	check := func(values QueryValues, want string) {
		t.Helper()
		docs, err := templates.Fill(context.Background(), values, "", "")
		if err != nil {
			t.Fatalf("fill: %v", err)
		}
		if got := specOf(t, docs)["value"]; got != want {
			t.Errorf("value = %q, want %q", got, want)
		}
	}
	check(QueryValues{}, "inline")
	t.Setenv("N", "environment")
	check(QueryValues{}, "environment")
	withDefault := QueryValues{Defaults: map[string]string{"N": "default"}}
	check(withDefault, "default")
	withDefault.Sent = map[string]QueryValue{"N": {Text: "${N}"}}
	check(withDefault, "${N}")
}

// TestRequestTemplates_ValueIsNoKey sends a value to a mapping key.
func TestRequestTemplates_ValueIsNoKey(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: rows
spec:
  type: inline
  content:
    - "${N:region}": EU
    - {a: &column "${N:region}", *column : EU}
`
	templates := newTestTemplates(t, manifest, "N")
	docs, err := templates.Fill(context.Background(), QueryValues{}, "", "")
	if err != nil {
		t.Fatalf("fill: %v", err)
	}
	if got, want := specOf(t, docs)["content"], []any{map[string]any{"region": "EU"}, map[string]any{"a": "region", "region": "EU"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("content = %v, want %v", got, want)
	}
	_, err = templates.Fill(context.Background(), sentText("N", "amount"), "", "")
	assertRefused(t, err, "N")
}

// TestExpandDocument_AuthorText checks that param values of the author mean the
// same in serve, where the markers are filled late, and in a build.
func TestExpandDocument_AuthorText(t *testing.T) {
	const page = `apiVersion: bino.bi/v1alpha1
kind: Text
metadata:
  name: note
  params:
    - name: TITLE
      default: %s
spec:
  value: "A=${TITLE};"
`
	tests := []struct{ name, value, want string }{
		{"text", `EU`, "A=EU;"},
		{"escaped quote", `'a \"b\"'`, `A=a "b";`},
		{"escaped line break", `'a\nb'`, "A=a\nb;"},
		{"inline default with quotes", `${N:"EU"}`, "A=EU;"},
		{"inline default in a longer text", `x ${N:"EU"}`, `A=x "EU";`},
		{"quoted reference", `"${N:EU}"`, "A=EU;"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docs, err := newTestTemplates(t, strings.Replace(page, "%s", tt.value, 1), "N").Fill(context.Background(), QueryValues{}, "", "")
			if err != nil {
				t.Fatalf("fill: %v", err)
			}
			raw, _, err := ExpandDocument(docs[0], nil)
			if err != nil {
				t.Fatalf("expand: %v", err)
			}
			if got := specOf(t, []Document{{Raw: raw}})["value"]; got != tt.want {
				t.Errorf("value = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestWithValues checks the documents for a reader that does not expand them.
func TestWithValues(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: main
  params:
    - {name: TITLE, default: "${N}"}
spec:
  children:
    - {kind: Text, ref: note, params: {MSG: "a ${N}"}}
`
	values := sentText("N", `O'Brien "b" ${N}`)
	docs, err := newTestTemplates(t, manifest, "N").Fill(context.Background(), values, "", "")
	if err != nil {
		t.Fatalf("fill: %v", err)
	}
	filled, err := WithValues(docs, values)
	if err != nil {
		t.Fatalf("with values: %v", err)
	}
	child := map[string]any{"kind": "Text", "ref": "note", "params": map[string]any{"MSG": `a O'Brien "b" ${N}`}}
	if got, want := specOf(t, filled)["children"], []any{child}; !reflect.DeepEqual(got, want) {
		t.Errorf("children = %v, want %v", got, want)
	}
	if raw := string(filled[0].Raw); strings.ContainsAny(raw, markerRunes) {
		t.Errorf("marker in %s", raw)
	}
	if raw := string(docs[0].Raw); !strings.Contains(raw, markerStart) {
		t.Errorf("the documents of the request lost their markers: %s", raw)
	}
}

// TestRequestTemplates_LiveReportArtefact fills an app. A request changes only
// its labels, and only on a route that reads them.
func TestRequestTemplates_LiveReportArtefact(t *testing.T) {
	templates := newTestTemplates(t, `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata:
  name: app-${N:a}
  labels: {customer: "${N:a}"}
spec:
  title: App ${N:a}
  routes: {/: {layoutPages: [main]}}
`, "N")
	for kind, want := range map[string]string{"LiveReportArtefact": "b", "ReportArtefact": "a"} {
		docs, err := templates.Fill(context.Background(), sentText("N", "b"), kind, "app-a")
		if err != nil {
			t.Fatal(err)
		}
		if got := docs[0].Labels["customer"]; got != want {
			t.Errorf("route with a %s: label = %q, want %q", kind, got, want)
		}
		if name, title := docs[0].Name, specOf(t, docs)["title"]; name != "app-a" || title != "App a" {
			t.Errorf("route with a %s: name = %q and title = %q, want the default of the author", kind, name, title)
		}
	}
}

func TestQueryParamNames(t *testing.T) {
	spec := LiveReportArtefactSpec{Routes: map[string]LiveRouteSpec{"/": {QueryParams: []LiveQueryParamSpec{
		{Name: "TEXT"},
		{Name: "PRICE", Type: "number_range"},
		{Name: "REGION", Type: "select", Options: &LiveQueryParamOptions{Items: []LiveQueryParamOptionItem{{Value: "EU"}}}},
		{Name: "CITY", Type: "select", Options: &LiveQueryParamOptions{Dataset: "cities"}},
	}}}}
	want := map[string]struct{}{"TEXT": {}, "PRICE": {}, "PRICE_max": {}, "REGION": {}, "REGION_LABEL": {}, "CITY": {}}
	if got := spec.QueryParamNames(); !reflect.DeepEqual(got, want) {
		t.Errorf("QueryParamNames() = %v, want %v", got, want)
	}
}

// TestFillText_ListPlaces checks that a list goes only into places that show it.
func TestFillText_ListPlaces(t *testing.T) {
	for at := range placeFilter + 1 {
		for _, list := range [][]string{{"5"}, {"5", "6"}} {
			filled, refused := fillText(QueryReference("X"), at, func(reference) resolvedValue {
				return resolvedValue{QueryValue: ListValue(list, true), sent: true, found: true}
			})
			if want := at == placeText || at == placeConstants; want != (len(refused) == 0) || want && filled != strings.Join(list, ", ") {
				t.Errorf("place %d, %q: got %q, refused %v", at, list, filled, refused)
			}
		}
	}
}

// TestRequestTemplates_List checks the fields that take a list and those that do not.
func TestRequestTemplates_List(t *testing.T) {
	const component = "kind: %s\nmetadata: {name: a}\nspec:\n  "
	table := strings.Replace(component, "%s", "Table", 1) + "dataset: d\n  "
	page := strings.Replace(component, "%s", "LayoutPage", 1) + "pageFormat: a4\n  children: []\n  "
	artefact := strings.Replace(component, "%s", "ReportArtefact", 1) + "filename: a.pdf\n  title: a\n  layoutPages: [a]\n  "
	dataSet := strings.Replace(component, "%s", "DataSet", 1)
	catalog := strings.Replace(component, "%s", "Internationalization", 1)
	tests := []struct {
		name, manifest string
		want           map[string]any // of the spec, nil when the list is refused
	}{
		{"value of a Text", strings.Replace(component, "%s", "Text", 1) + "value: Regions ${X}", map[string]any{"value": "Regions a, 5"}},
		{"value of a Text, a list in JSON", strings.Replace(component, "%s", "Text", 1) + `value: '["${X}"]'`, map[string]any{"value": `["a, 5"]`}},
		{"title without quotes", artefact + "subject: ${X}", map[string]any{"subject": "a, 5"}},
		{"author", artefact + `author: "${X}"`, map[string]any{"author": "a, 5"}},
		{"keywords", artefact + `keywords: [report, "${X}"]`, map[string]any{"keywords": []any{"report", "a, 5"}}},
		{"keywords, no quotes", artefact + `keywords: [report, ${X}]`, map[string]any{"keywords": []any{"report", "a, 5"}}},
		{"titleBusinessUnit", page + "titleBusinessUnit: ${X}", map[string]any{"titleBusinessUnit": "a, 5"}},
		{"footerText", page + "footerText: ${X}", map[string]any{"footerText": "a, 5"}},
		{"messageText", page + "messageText: ${X}", map[string]any{"messageText": "a, 5"}},
		{"sumTitle", table + "sumTitle: ${X}", map[string]any{"sumTitle": "a, 5"}},
		{"filter", table + "filter: region IN ('${X}')", map[string]any{"filter": "region IN ('a','5')"}},
		{"query", dataSet + "query: SELECT 1 WHERE region IN ('${X}')", map[string]any{"query": "SELECT 1 WHERE region IN ('a','5')"}},
		{"constants", dataSet + "query: SELECT 1\n  constants: {note: ${X}}", map[string]any{"constants": map[string]any{"note": "a, 5"}}},
		{"title in the constants", dataSet + "query: SELECT 1\n  constants: {spec: {table: {sumTitle: ${X}}}}",
			map[string]any{"constants": map[string]any{"spec": map[string]any{"table": map[string]any{"sumTitle": "a, 5"}}}}},
		{"translation", catalog + "code: en\n  content: {my.key: ${X}}", map[string]any{"content": map[string]any{"my.key": "a, 5"}}},

		{"filter, equals", table + "filter: region = '${X}'", nil},
		{"query, equals", dataSet + "query: SELECT 1 WHERE region = '${X}'", nil},
		{"prql", dataSet + "prql: from t | filter region == '${X}'", nil},
		{"setting in the constants", dataSet + "query: SELECT 1\n  constants: {spec: {table: {unit: ${X}}}}", nil},
		{"thereof", table + `thereof: "${X}"`, nil},
		{"partof", table + `partof: "${X}"`, nil},
		{"ratios", table + `ratios: [{name: a, numerator: "${X}", denominator: b}]`, nil},
		{"rowHeaders", strings.Replace(component, "%s", "Grid", 1) + `{rowHeaders: ["${X}"], columnHeaders: [a], children: [{row: "0", column: "0", kind: Text, spec: {value: a}}]}`, nil},
		{"titleDateStart", page + `titleDateStart: "${X:2024-01-01}"`, nil},
		{"titleMeasures", page + `titleMeasures: [{name: a, unit: "${X}"}]`, nil},
		{"page format", page + `pageOrientation: "${X:landscape}"`, nil},
		{"name of a dataset", strings.Replace(component, "%s", "Table", 1) + `dataset: "${X}"`, nil},
		{"period", dataSet + "query: SELECT 1\n  period: ${X:2026}", nil},
		{"period in a list", dataSet + "query: SELECT 1\n  period: [2025, \"${X:2026}\"]", nil},
		{"periods", dataSet + "query: SELECT 1\n  periods: {A: \"${X:2026}\"}", nil},
		{"path of a DataSource", strings.Replace(component, "%s", "DataSource", 1) + `{type: csv, path: "${X}.csv"}`, nil},
		{"key", dataSet + `query: SELECT 1` + "\n  constants: {\"${X}\": 1}", nil},
		{"group separator", catalog + "code: en\n  groupSeparator: ${X}\n  content: {}", nil},
		{"constraint", "kind: Text\nmetadata: {name: a, constraints: ['mode==${X:build}']}\nspec: {value: a}", nil},
		{"label of a document", "kind: Text\nmetadata: {name: a, labels: {region: ${X}}}\nspec: {value: a}", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest := strings.ReplaceAll(tt.manifest, "${X}", "${X:start}") // the load needs a value
			templates := newTestTemplates(t, "apiVersion: bino.bi/v1alpha1\n"+manifest+"\n", "X")
			if tt.want == nil {
				for _, list := range [][]string{{"a"}, {"a", "5"}, {""}} {
					for _, limited := range []bool{false, true} {
						docs, err := templates.Fill(t.Context(), QueryValues{Sent: map[string]QueryValue{"X": ListValue(list, limited)}}, "", "")
						if err == nil {
							err = docs[0].RefusedValues()
						}
						assertRefused(t, err, "X")
					}
				}
				return
			}
			docs, err := templates.Fill(t.Context(), QueryValues{Sent: map[string]QueryValue{"X": ListValue([]string{"a", "5"}, false)}}, "", "")
			if err == nil {
				err = docs[0].RefusedValues()
			}
			if err != nil {
				t.Fatal(err)
			}
			spec := specOf(t, docs)
			for key, want := range tt.want {
				if !reflect.DeepEqual(spec[key], want) {
					t.Errorf("%s = %#v, want %#v", key, spec[key], want)
				}
			}
		})
	}
}

// TestRequestTemplates_ListIsText checks that one number does not become a YAML number.
func TestRequestTemplates_ListIsText(t *testing.T) {
	templates := newTestTemplates(t, `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: a}
spec:
  query: SELECT 1
  constants: {year: ${X}}
`, "X")
	for want, list := range map[string][]string{"2024": {"2024"}, "2024, 2025": {"2024", "2025"}, "": {""}} {
		docs, err := templates.Fill(t.Context(), QueryValues{Sent: map[string]QueryValue{"X": ListValue(list, true)}}, "", "")
		if err != nil {
			t.Fatal(err)
		}
		if got := specOf(t, docs)["constants"]; !reflect.DeepEqual(got, map[string]any{"year": want}) {
			t.Errorf("constants = %#v, want %q", got, want)
		}
	}
}

// TestExpandDocument_List passes a list on to the params of a document.
func TestExpandDocument_List(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: Table
metadata:
  name: a
  params:
    - {name: R, type: select, options: {items: [{value: DE, label: Germany}, {value: FR}, {value: IT, label: It's Italy}]}}
    - {name: T, default: "x-${X}"}
spec:
  dataset: d
  filter: region IN ('${R}') AND label IN ('${R_LABEL}')
  sumTitle: ${R} is ${R_LABEL}, ${T}
`
	values := QueryValues{Sent: map[string]QueryValue{"X": ListValue([]string{"DE", "FR", "IT"}, false)}}
	params := map[string]string{"R": QueryReference("X")}
	docs, err := newTestTemplates(t, manifest, "X").Fill(t.Context(), values, "", "")
	if err != nil {
		t.Fatal(err)
	}
	raw, effective, err := ExpandDocument(docs[0], params)
	if err != nil {
		t.Fatal(err)
	}
	docs[0].Raw = raw
	want := map[string]any{
		"dataset":  "d",
		"filter":   "region IN ('DE','FR','IT') AND label IN ('Germany','FR','It''s Italy')",
		"sumTitle": "DE, FR, IT is Germany, FR, It's Italy, x-DE, FR, IT",
	}
	if got := specOf(t, docs); !reflect.DeepEqual(got, want) {
		t.Errorf("spec = %v, want %v", got, want)
	}
	if got, want := effective["R"], "DE, FR, IT"; got != want {
		t.Errorf("effective value = %q, want %q", got, want)
	}

	for name, filter := range map[string]string{
		"equals":          "region = '${R}'",
		"label, equals":   "region = '${R_LABEL}'",
		"text in a param": "region IN ('${T}')",
	} {
		docs, err := newTestTemplates(t, strings.Replace(manifest, "region IN ('${R}') AND label IN ('${R_LABEL}')", filter, 1), "X").Fill(t.Context(), values, "", "")
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = ExpandDocument(docs[0], params)
		t.Run(name, func(t *testing.T) { assertRefused(t, err, "X") })
	}
}

// A period takes the values that the grammar of a period takes, and nothing
// else, also when the type of the parameter limits the value.
func TestRequestTemplates_Period(t *testing.T) {
	tests := []struct {
		spec  string
		takes map[string]any // the filled field, by value
		not   []string
	}{
		{"period: ${X:latest month}",
			map[string]any{"2026": 2026.0, "2026-Q3": "2026-Q3", "2026-09": "2026-09", "ytd": "ytd", "latest 3 months": "latest 3 months", "ytd 2026-09": "ytd 2026-09"},
			[]string{"2026-09-01", "26", "latest", "Q3-2026", "[2026]", "2026, 2025", "{ytd: 2026-09}", "2026'); DROP TABLE t; --", "2026' OR '1'='1", "true", "null", "~", "${Y}"}},
		{`period: "${X:latest month}"`, map[string]any{"2026": "2026"}, []string{"2026 ", "sales"}},
		{"period: latest ${X:3} months", map[string]any{"12": "latest 12 months"}, []string{"0", "3 years or", "99999", "-1"}},
		{"period: {ytd: ${X:2026-09}}", map[string]any{"2026-01": map[string]any{"ytd": "2026-01"}}, []string{"2026", "2026-Q1", "ytd"}},
		{"period: {from: ${X:2026-01}, to: 2026-09}", map[string]any{"2025": map[string]any{"from": 2025.0, "to": "2026-09"}}, []string{"2026-10", "latest month", "x"}},
		{"period: [2024, ${X:2025}]", map[string]any{"2026-Q1": []any{2024.0, "2026-Q1"}}, []string{"x", "2025, 2026"}},
		{"periods: {Month: ${X:latest month}, Year: 2026}", map[string]any{"2026-02": map[string]any{"Month": "2026-02", "Year": 2026.0}}, []string{"x"}},
	}
	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			templates := newTestTemplates(t, "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: {name: a}\nspec:\n  query: SELECT 1\n  "+tt.spec+"\n", "X")
			key, _, _ := strings.Cut(tt.spec, ":")
			for _, limited := range []bool{false, true} {
				fill := func(text string) ([]Document, error) {
					return templates.Fill(t.Context(), QueryValues{Sent: map[string]QueryValue{"X": {Text: text, Limited: limited}}}, "", "")
				}
				for text, want := range tt.takes {
					docs, err := fill(text)
					if err != nil {
						t.Errorf("%q: %v", text, err)
						continue
					}
					if got := specOf(t, docs)[key]; !reflect.DeepEqual(got, want) {
						t.Errorf("%q: %#v, want %#v", text, got, want)
					}
				}
				for _, text := range tt.not {
					_, err := fill(text)
					assertRefused(t, err, "X")
				}
			}
		})
	}
}

// Only the whole entry shows that a window does not fit the grain, or that a sum
// is in the wrong slot. That is a fault of the value too.
func TestRequestTemplates_Derive(t *testing.T) {
	inline := "apiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata: {name: a}\nspec:\n  dataset:\n    query: SELECT 1\n    "
	named := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: {name: a}\nspec:\n  query: SELECT 1\n  "
	for entry, values := range map[string]struct{ takes, not []string }{
		"derive: {ac2: {from: ac1, cumulate: \"${X:year}\", grain: month}}":                                                 {[]string{"quarter", "none"}, []string{"week", "year') --", "0"}},
		"derive: {ac2: {from: ac1, rolling: \"${X:12} months\", grain: month}}":                                             {[]string{"3", "24"}, []string{"0", "a", "1 year 2"}},
		"derive: {ac2: {from: ac1, rolling: \"${X:12} months\", grain: quarter}}":                                           {[]string{"6"}, []string{"5"}},
		"derive: {ac2: {from: \"${X:ac1}\", cumulate: year, grain: month}}":                                                 {[]string{"ac3"}, []string{"pl1", "ac2", "revenue"}},
		"derive: {pp1: {from: ac1, shift: \"${X:1 year}\", grain: month}}":                                                  {[]string{"2 quarter"}, []string{"1 years", "1 year'); --"}},
		"derive: {ac3: {from: ac2, cumulate: year, grain: month}, ac2: {from: \"${X:ac1}\", cumulate: year, grain: month}}": {[]string{"ac4"}, []string{"ac3"}},
	} {
		for _, head := range []string{named, inline} {
			templates := newTestTemplates(t, head+entry+"\n", "X")
			fill := func(text string) error {
				_, err := templates.Fill(t.Context(), QueryValues{Sent: map[string]QueryValue{"X": {Text: text, Limited: true}}}, "", "")
				return err
			}
			for _, text := range values.takes {
				if err := fill(text); err != nil {
					t.Errorf("%s: %q: %v", entry, text, err)
				}
			}
			for _, text := range values.not {
				assertRefused(t, fill(text), "X")
			}
		}
	}
}

// A request value in the where or the negate of a DataSet is a value of the data.
// It stays one text, whatever is in it, and no other part of a mapping takes one.
func TestRequestTemplates_FillMapping(t *testing.T) {
	const named = "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: {name: rows}\nspec:\n  source: s\n  "
	const inline = "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata: {name: p}\nspec:\n  children:\n    - kind: Table\n      spec:\n        dataset:\n          source: s\n          "
	attacks := []string{"x", "", "null", "0400", "true", "[a]", "{not: a}", `a' OR '1'='1`, `"; DROP TABLE s; --`, "a */ b /* c", "${X}", "2026-01-31"}
	dataSet := func(t *testing.T, templates *RequestTemplates, values QueryValues) (map[string]any, error) {
		t.Helper()
		docs, err := templates.Fill(t.Context(), values, "", "")
		if err != nil {
			return nil, err
		}
		for _, doc := range docs {
			if doc.Kind == "DataSet" {
				return specOf(t, []Document{doc}), nil
			}
		}
		t.Fatal("no DataSet")
		return nil, nil
	}
	send := func(text string) QueryValues { return sentText("X", text) }
	for _, head := range []string{named, inline} {
		for form, want := range map[string]func(text string) any{
			"${X:0400}":                    func(text string) any { return text },
			`"${X:0400}"`:                  func(text string) any { return text },
			"[a, ${X:0400}]":               func(text string) any { return []any{"a", text} },
			"{not: ${X:0400}}":             func(text string) any { return map[string]any{"not": text} },
			"{not: [\"${X:0400}\", b]}":    func(text string) any { return map[string]any{"not": []any{text, "b"}} },
			"{from: ${X:0400}}":            func(text string) any { return map[string]any{"from": text} },
			"{from: 1, to: \"${X:0400}\"}": func(text string) any { return map[string]any{"from": "1", "to": text} },
		} {
			for place, entry := range map[string]string{
				"where":    "mapping: {ac1: U}\n  where: {K: %s}\n",
				"slot":     "mapping: {ac1: {column: U, where: {K: %s}}}\n",
				"negation": "mapping: {ac1: {column: U, negate: {K: %s}}}\n",
			} {
				if head == inline {
					entry = strings.Replace(entry, "\n  where", "\n          where", 1)
				}
				templates := newTestTemplates(t, head+strings.Replace(entry, "%s", form, 1), "X")
				condition := func(spec map[string]any) any {
					mapping, _ := spec["mapping"].(map[string]any)
					slot, _ := mapping["ac1"].(map[string]any)
					where := map[string]any{"where": spec["where"], "slot": slot["where"], "negation": slot["negate"]}[place]
					return where.(map[string]any)["K"]
				}
				for _, text := range append(attacks, "") {
					spec, err := dataSet(t, templates, send(text))
					if text == "" && (strings.Contains(form, "from") || strings.Contains(form, "to:")) {
						assertRefused(t, err, "X")
						continue
					}
					if err != nil {
						t.Errorf("%s %s: %q: %v", place, form, text, err)
					} else if got := condition(spec); !reflect.DeepEqual(got, want(text)) {
						t.Errorf("%s %s: %q gives %v, want %v", place, form, text, got, want(text))
					}
				}
				spec, err := dataSet(t, templates, QueryValues{})
				if err != nil {
					t.Errorf("%s %s: default: %v", place, form, err)
				} else if got := condition(spec); !reflect.DeepEqual(got, want("0400")) {
					t.Errorf("%s %s: default gives %v, want %v", place, form, got, want("0400"))
				}
			}
		}

		// More chosen values are one of a list. A range takes one value.
		chosen := QueryValues{Sent: map[string]QueryValue{"X": ListValue([]string{"a, b", "c'"}, false)}}
		for form, want := range map[string]any{
			"${X}":                  []any{"a, b", "c'"},
			`"${X}"`:                []any{"a, b", "c'"},
			"[z, ${X:1}]":           []any{"z", "a, b", "c'"},
			"{not: ${X:1}}":         map[string]any{"not": []any{"a, b", "c'"}},
			"{not: [${X:1}, null]}": map[string]any{"not": []any{"a, b", "c'", nil}},
			"${X:1}-1":              nil,
			"{from: ${X:1}}":        nil,
			"{to: ${X:1}}":          nil,
		} {
			spec, err := dataSet(t, newTestTemplates(t, head+"mapping: {ac1: {column: U, where: {K: "+form+"}}}\n", "X"), chosen)
			if want == nil {
				assertRefused(t, err, "X")
				continue
			}
			if err != nil {
				t.Errorf("list in %s: %v", form, err)
				continue
			}
			got := spec["mapping"].(map[string]any)["ac1"].(map[string]any)["where"].(map[string]any)["K"]
			if !reflect.DeepEqual(got, want) {
				t.Errorf("list in %s gives %v, want %v", form, got, want)
			}
		}

		// The author's value stays in all other fields, also when the parameter has
		// a closed list of values.
		for _, entry := range []string{
			"mapping: {ac1: \"${X:U}\"}",
			"mapping: {ac1: {column: \"${X:U}\"}}",
			"mapping: {\"${X:ac1}\": U}",
			"mapping: {ac1: {column: U, where: {\"${X:K}\": a}}}",
			"mapping: {ac1: {column: U, negate: {\"${X:K}\": a}}}",
			"mapping: {ac1: {column: U, negate: ${X:true}}}",
			"mapping: {ac1: {count: ${X:true}}}",
			"mapping: {category: {column: K, order: [a, \"${X:b}\"]}}",
			"mapping: {category: {value: \"${X:b}\"}}",
			"mapping: {date: {column: K, format: \"${X:%d}\"}}",
			"mapping: {date: {column: K, year: ${X:2026}}}",
			"mapping: {date: {column: K, grain: \"${X:month}\"}}",
		} {
			templates := newTestTemplates(t, head+entry+"\n", "X")
			if _, err := dataSet(t, templates, QueryValues{}); err != nil {
				t.Errorf("%s: default: %v", entry, err)
			}
			for _, text := range []string{"ac2", "true", "month"} {
				_, err := dataSet(t, templates, QueryValues{Sent: map[string]QueryValue{"X": {Text: text, Limited: true}}})
				assertRefused(t, err, "X")
			}
		}
	}
	if ValidRequestText("a\x00b") {
		t.Error("a request value must not have a NUL character")
	}
}
