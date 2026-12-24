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
