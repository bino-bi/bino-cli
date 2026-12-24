package pipeline

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/render"
)

func usesDoc(kind, name, spec string) config.Document {
	return config.Document{File: "main.yaml", Position: 1, Kind: kind, Name: name,
		Raw: json.RawMessage(`{"apiVersion":"bino.bi/v1","kind":"` + kind + `","metadata":{"name":"` + name + `"},"spec":` + spec + `}`)}
}

// TestServe_RunsTheDataSetsOfThePages checks which DataSets run for a page
// with one Table. A plugin can read every DataSet, and nothing says which.
func TestServe_RunsTheDataSetsOfThePages(t *testing.T) {
	const gauge = `, {"kind": "Grid", "spec": {"rowHeaders": ["a"], "columnHeaders": ["b"], "children": [{"row": "a", "column": "b", "kind": "Gauge", "spec": {}}]}}`
	for _, tt := range []struct {
		name     string
		mode     RenderMode
		children string
		reads    bool // the plugin gets the rows
		want     []string
	}{
		{"serve", RenderModeServe, "", false, []string{"bound"}},
		{"component of a plugin", RenderModeServe, gauge, false, []string{"bound", "other"}},
		{"plugin that gets the rows", RenderModeServe, "", true, []string{"bound", "other"}},
		{"preview", RenderModePreview, "", false, []string{"bound", "other"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			docs := []config.Document{
				usesDoc("DataSet", "bound", `{"query": "SELECT 1 AS ac1"}`),
				usesDoc("DataSet", "other", `{"query": "SELECT 2 AS ac1"}`),
				usesDoc("LayoutPage", "main", `{"children": [{"kind": "Table", "spec": {"dataset": "bound"}}`+tt.children+`]}`),
			}
			plugin := &recordingPluginRenderer{}
			var ran []string
			_, err := RenderHTMLFrameAndContext(context.Background(), docs, RenderOptions{
				Workdir:       t.TempDir(),
				Mode:          tt.mode,
				EngineVersion: "v1.0.0",
				PluginOptions: &render.PluginOptions{ComponentRenderer: plugin, ReadsDatasets: tt.reads},
				PostDatasetHook: func(_ context.Context, datasets []DatasetPayload) error {
					for _, d := range datasets {
						ran = append(ran, d.Name)
					}
					return nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			slices.Sort(ran)
			if !slices.Equal(ran, tt.want) {
				t.Errorf("DataSets = %v, want %v", ran, tt.want)
			}
			if want := strings.Count(tt.children, "Gauge"); len(plugin.modes) != want {
				t.Errorf("the plugin was called %d times, want %d", len(plugin.modes), want)
			}
		})
	}
}

// TestServe_UsesOnly has a page with a component of a plugin. The page does not
// say that it uses the other DataSet, so it is not in the result.
func TestServe_UsesOnly(t *testing.T) {
	docs := []config.Document{
		usesDoc("DataSource", "raw", `{"type": "inline", "content": [{"ac1": 1}]}`),
		usesDoc("DataSource", "unread", `{"type": "inline", "content": [{"ac1": 1}]}`),
		usesDoc("DataSet", "bound", `{"query": "SELECT * FROM raw"}`),
		usesDoc("DataSet", "other", `{"query": "SELECT * FROM unread"}`),
		usesDoc("Text", "note", `{"value": "x"}`),
		usesDoc("LayoutPage", "main", `{"children": [{"kind": "Table", "spec": {"dataset": "bound"}}, {"kind": "Text", "ref": "note"}, {"kind": "Gauge", "spec": {}}]}`),
	}
	result, err := RenderHTMLFrameAndContext(context.Background(), docs, RenderOptions{Mode: RenderModeServe, UsesOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	used := make([]string, 0, len(result.Uses))
	for _, doc := range result.Uses {
		used = append(used, doc.Kind+" "+doc.Name)
	}
	slices.Sort(used)
	if want := []string{"DataSet bound", "DataSource raw", "LayoutPage main", "Text note"}; !slices.Equal(used, want) {
		t.Errorf("uses = %v, want %v", used, want)
	}
}

// TestServe_ReadsTheDataSourcesOfThePages has a DataSource without its file. It
// is only a problem for a page that binds it.
func TestServe_ReadsTheDataSourcesOfThePages(t *testing.T) {
	for _, tt := range []struct {
		mode  RenderMode
		bound string
		want  bool
	}{
		{RenderModeServe, "$good", false},
		{RenderModeServe, "$broken", true},
		{RenderModeServe, "broken", false}, // a DataSet
		{RenderModePreview, "$good", true},
	} {
		t.Run(string(tt.mode)+" "+tt.bound, func(t *testing.T) {
			docs := []config.Document{
				usesDoc("DataSource", "good", `{"type": "inline", "content": [{"ac1": 1}]}`),
				usesDoc("DataSource", "broken", `{"type": "csv", "path": "/no/such/file.csv"}`),
				usesDoc("LayoutPage", "main", `{"children": [{"kind": "Table", "spec": {"dataset": "`+tt.bound+`"}}]}`),
			}
			result, err := RenderHTMLFrameAndContext(context.Background(), docs, RenderOptions{Workdir: t.TempDir(), Mode: tt.mode, EngineVersion: "v1.0.0"})
			if err != nil {
				t.Fatal(err)
			}
			if got := len(result.Diagnostics) > 0; got != tt.want {
				t.Errorf("diagnostics = %v, want some: %v", result.Diagnostics, tt.want)
			}
			if has := strings.Contains(string(result.ContextHTML), "<bn-datasource name='good'"); has != (tt.bound == "$good") {
				t.Errorf("page has the rows of good: %v", has)
			}
		})
	}
}
