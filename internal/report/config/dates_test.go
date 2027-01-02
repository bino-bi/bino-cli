package config

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func loadManifest(t *testing.T, manifest string) []Document {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	docs, err := LoadDir(context.Background(), dir)
	if err != nil {
		t.Fatalf("load docs: %v", err)
	}
	return docs
}

// TestLoadDir_DateWithoutQuotes checks that a date keeps its text, so it is
// equal to the text of a DATE column in the rows.
func TestLoadDir_DateWithoutQuotes(t *testing.T) {
	const manifest = `
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: src
spec:
  type: inline
  content:
    - date: 2026-01-31
      short: 2026-1-5
      quoted: "2026-01-31"
      env: ${DATES_YEAR}-01-31
      n: 2026
    - {date: 2026-01-31T00:00:00Z, short: 2026-01-31 08:30:00, quoted: "2026-01-31T00:00:00Z", env: null, n: 1}
`
	// The references of a file with params are read in another way.
	const withParams = `
---
apiVersion: bino.bi/v1alpha1
kind: Text
metadata:
  name: note
  params: [{name: DAY, type: date, default: 2026-01-31}]
spec:
  value: ${DAY}
`
	t.Setenv("DATES_YEAR", "2026")
	want := []any{
		map[string]any{"date": "2026-01-31", "short": "2026-01-05", "quoted": "2026-01-31", "env": "2026-01-31", "n": 2026.0},
		map[string]any{"date": "2026-01-31T00:00:00Z", "short": "2026-01-31T08:30:00Z", "quoted": "2026-01-31T00:00:00Z", "env": nil, "n": 1.0},
	}
	for name, text := range map[string]string{"plain file": manifest, "file with params": manifest + withParams} {
		t.Run(name, func(t *testing.T) {
			docs := loadManifest(t, text)
			if got := specOf(t, docs)["content"]; !reflect.DeepEqual(got, want) {
				t.Errorf("content = %v\nwant      %v", got, want)
			}
		})
	}
}

// TestExpandDocParams_Dates checks the text that a date has in a filter, a query
// or a title. The rows have 2026-01-31 in a DATE column and 2026-01-31T00:00:00Z
// in a TIMESTAMP column. So a plain day does not equal a TIMESTAMP: that needs the
// text with the time in quotes, or the type date_time.
func TestExpandDocParams_Dates(t *testing.T) {
	const day, midnight = "2026-01-31", "2026-01-31T00:00:00Z"
	tests := []struct {
		paramType, written string
		want               string
	}{
		{"date", `2026-01-31`, day},
		{"date", `"2026-01-31"`, day},
		{"date", `"2026-01-31T00:00:00Z"`, day},
		{"date", `${DATES_DAY}`, day},
		{"string", `2026-01-31`, day},
		{"string", `"2026-01-31"`, day},
		{"string", `"2026-01-31T00:00:00Z"`, midnight},
		{"", `2026-01-31`, day},
		{"", `"2026-01-31T00:00:00Z"`, midnight},
		{"", `2026-01-31T00:00:00Z`, midnight},
		{"date_time", `2026-01-31`, midnight},
		{"date_time", `"2026-01-31T00:00:00Z"`, midnight},
		{"date_time", `"2026-01-31T08:30"`, "2026-01-31T08:30"},
		{"select\n      options: {items: [{value: 2026-01-31, label: January}]}", `2026-01-31`, day},
	}
	t.Setenv("DATES_DAY", "2026-01-31")
	for _, tt := range tests {
		typeLine := ""
		if tt.paramType != "" {
			typeLine = "\n      type: " + tt.paramType
		}
		t.Run(tt.paramType+" "+tt.written, func(t *testing.T) {
			docs := loadManifest(t, `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
  params:
    - name: DAY`+typeLine+`
      default: `+tt.written+`
spec:
  titleBusinessUnit: "${DAY}"
  children:
    - {kind: Table, spec: {dataset: d, filter: "date >= '${DAY}'"}}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: r}
spec:
  filename: r.pdf
  title: r
  layoutPages:
    - page: page
      params:
        DAY: `+tt.written+`
`)
			var report struct {
				Spec struct {
					LayoutPages LayoutPagesOrRefs `json:"layoutPages"`
				} `json:"spec"`
			}
			if err := json.Unmarshal(docs[1].Raw, &report); err != nil {
				t.Fatal(err)
			}
			ref := report.Spec.LayoutPages[0]
			if _, err := ValidateLayoutPageRefParams(ref, map[string]Document{"page": docs[0]}); err != nil {
				t.Errorf("validate: %v", err)
			}
			for from, params := range map[string]map[string]string{"default": nil, "params": ref.Params} {
				raw, _ := ExpandDocParams(docs[0].Raw, docs[0].Params, params)
				spec := specOf(t, []Document{{Raw: raw}})
				table := spec["children"].([]any)[0].(map[string]any)["spec"].(map[string]any) //nolint:errcheck // the manifest above
				if want := "date >= '" + tt.want + "'"; spec["titleBusinessUnit"] != tt.want || table["filter"] != want {
					t.Errorf("%s: title = %v, filter = %v, want %s", from, spec["titleBusinessUnit"], table["filter"], tt.want)
				}
			}
		})
	}
}

// TestRequestTemplates_Dates checks a date that comes into an unquoted scalar
// with a request, its default or an inline default.
func TestRequestTemplates_Dates(t *testing.T) {
	templates := newTestTemplates(t, `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: rows
spec:
  type: inline
  content:
    - {day: "${D}", list: [x]}
    - day: ${D}
      list: [${D:2026-01-31}]
      inline: ${D:2026-01-31}
`, "D")
	for name, values := range map[string]QueryValues{
		"sent": sentText("D", "2026-01-31"), "default": {Defaults: map[string]string{"D": "2026-01-31"}}, "inline": {},
	} {
		docs, err := templates.Fill(context.Background(), values, "", "")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want := map[string]any{"day": "2026-01-31", "list": []any{"2026-01-31"}, "inline": "2026-01-31"}
		if name == "inline" {
			want["day"] = nil
		}
		if got := specOf(t, docs)["content"].([]any)[1]; !reflect.DeepEqual(got, want) { //nolint:errcheck // the manifest above
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
}

// The where and the mapping of a DataSet keep the values as they are written, in
// a build and in the documents of a request.
func TestLoad_MappingTexts(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: rows
spec:
  source: sales
  where: {Konto: 0400, Version: [1.10, null], Tag: {from: 2026-01-05}, X: ${X:0x10}}
  mapping:
    category: {column: 2024, order: [01, 02]}
    ac1: {column: Umsatz, where: {Konto: 1e3}, negate: true}
  constants: {konto: 0400, tag: 2026-01-05}
`
	want := map[string]any{
		"source": "sales",
		"where": map[string]any{
			"Konto": "0400", "Version": []any{"1.10", nil}, "Tag": map[string]any{"from": "2026-01-05"}, "X": "0x10",
		},
		"mapping": map[string]any{
			"category": map[string]any{"column": "2024", "order": []any{"01", "02"}},
			"ac1":      map[string]any{"column": "Umsatz", "where": map[string]any{"Konto": "1e3"}, "negate": true},
		},
		"constants": map[string]any{"konto": 256.0, "tag": "2026-01-05"},
	}
	templates := newTestTemplates(t, manifest, "X")
	if got := specOf(t, []Document{templates.docs[0].doc}); !reflect.DeepEqual(got, want) {
		t.Errorf("loaded %v\nwant   %v", got, want)
	}
	docs, err := templates.Fill(t.Context(), QueryValues{}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := specOf(t, docs); !reflect.DeepEqual(got, want) {
		t.Errorf("filled %v\nwant   %v", got, want)
	}
}

// The loader knows the sources of a plugin by their kind, whatever its name is.
func TestLoad_MappingTextsNotInPluginSource(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(`apiVersion: bino.bi/v1alpha1
kind: Crm
metadata: { name: crm }
spec: { dataset: { where: { top: 5, name: "${N:x}" } } }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	provider := &mockKindProvider{kinds: map[string]KindInfo{"Crm": {KindName: "Crm", Category: KindCategoryDataSource}}}
	docs, err := LoadDirWithOptions(t.Context(), dir, LoadOptions{KindProvider: provider})
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]struct{}{"N": {}}
	templates, err := NewRequestTemplates(docs, names, nil, provider)
	if err != nil {
		t.Fatal(err)
	}
	filled, err := templates.Fill(t.Context(), QueryValues{}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"dataset": map[string]any{"where": map[string]any{"top": 5.0, "name": "x"}}}
	for _, docs := range [][]Document{docs, filled} {
		if got := specOf(t, docs); !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}
