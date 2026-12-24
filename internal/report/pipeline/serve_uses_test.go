package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/pkg/duckdb"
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

// brokenPlugin is a plugin whose DataSource kind Sensor always fails.
type brokenPlugin struct{}

func (p brokenPlugin) DataSourcePlugin(kind string) (datasource.PluginCollector, bool) {
	return p, kind == "Sensor"
}

func (brokenPlugin) CollectDataSource(context.Context, string, []byte, map[string]string, string) (*datasource.PluginCollectResult, error) {
	return nil, errors.New("no answer")
}

// TestServe_DataErr has two DataSources that cannot be read. In serve that is
// an error of the page that binds one of them, preview shows the page.
func TestServe_DataErr(t *testing.T) {
	for _, tt := range []struct {
		mode        RenderMode
		bound, want string
	}{
		{RenderModeServe, "$good", ""},
		{RenderModeServe, "$broken", "DataSource broken (create view)"},
		{RenderModeServe, "$meter", "DataSource meter (plugin): no answer"},
		{RenderModePreview, "$broken", ""},
	} {
		t.Run(string(tt.mode)+" "+tt.bound, func(t *testing.T) {
			docs := []config.Document{
				usesDoc("DataSource", "good", `{"type": "inline", "content": [{"ac1": 1}]}`),
				usesDoc("DataSource", "broken", `{"type": "csv", "path": "/no/such/file.csv"}`),
				usesDoc("Sensor", "meter", `{}`),
				usesDoc("LayoutPage", "main", `{"children": [{"kind": "Table", "spec": {"dataset": "`+tt.bound+`"}}]}`),
			}
			result, err := RenderHTMLFrameAndContext(context.Background(), docs, RenderOptions{Workdir: t.TempDir(), Mode: tt.mode, EngineVersion: "v1.0.0",
				PluginOptions: &render.PluginOptions{CollectOptions: &datasource.CollectOptions{PluginRouter: brokenPlugin{}}}})
			if err != nil {
				t.Fatal(err)
			}
			if tt.want == "" && result.DataErr != nil || tt.want != "" && (result.DataErr == nil || !strings.Contains(result.DataErr.Error(), tt.want)) {
				t.Errorf("DataErr = %v, want %q", result.DataErr, tt.want)
			}
			if len(result.Diagnostics) == 0 || !strings.Contains(string(result.ContextHTML), tt.bound) {
				t.Errorf("want the page and a diagnostic, got %v and:\n%s", result.Diagnostics, result.ContextHTML)
			}
		})
	}
}

// sqlPlugin is a plugin whose DataSource kind View has its SQL in the spec.
type sqlPlugin struct{}

func (p sqlPlugin) DataSourcePlugin(kind string) (datasource.PluginCollector, bool) {
	return p, kind == "View"
}

func (sqlPlugin) CollectDataSource(_ context.Context, _ string, spec []byte, _ map[string]string, _ string) (*datasource.PluginCollectResult, error) {
	var view struct{ SQL string }
	err := json.Unmarshal(spec, &view)
	return &datasource.PluginCollectResult{DuckDBExpression: view.SQL}, err
}

// TestServe_PluginExpression has a plugin that answers with SQL, which can read
// any DataSource of the project. The page that binds it gets the rows, and what
// the page does not need can be broken.
func TestServe_PluginExpression(t *testing.T) {
	t.Setenv("BINO_DATA_URL", "")
	workdir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workdir, "sales.csv"), []byte("category,ac1\nBerlin,1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for bound, want := range map[string]string{ // the error, "" when the page has the rows
		"sales":        "",
		"view":         "",
		"view_of_view": "",
		"no_table":     "DataSource no_table (plugin-expression)",
		"view_orders":  "DataSource orders: gateway nowhere",
	} {
		t.Run(bound, func(t *testing.T) {
			result, err := RenderHTMLFrameAndContext(context.Background(), []config.Document{
				usesDoc("DataSource", "sales", `{"type": "csv", "path": "`+filepath.ToSlash(filepath.Join(workdir, "sales.csv"))+`"}`),
				usesDoc("DataSource", "orders", `{"type": "gateway", "gateway": "nowhere", "query": "SELECT 1"}`),
				usesDoc("DataSet", "unused", `{"query": "SELECT * FROM orders"}`),
				usesDoc("View", "view", `{"sql": "SELECT * FROM sales"}`),
				usesDoc("View", "view_of_view", `{"sql": "SELECT * FROM view"}`),
				usesDoc("View", "view_orders", `{"sql": "SELECT * FROM orders"}`),
				usesDoc("View", "no_table", `{"sql": "SELECT * FROM missing"}`),
				usesDoc("LayoutPage", "main", `{"children": [{"kind": "Table", "spec": {"dataset": "$`+bound+`"}}]}`),
			}, RenderOptions{Workdir: workdir, Mode: RenderModeServe, EngineVersion: "v1.0.0",
				PluginOptions: &render.PluginOptions{CollectOptions: &datasource.CollectOptions{PluginRouter: sqlPlugin{}}}})
			if err == nil {
				err = result.DataErr
			}
			if want != "" {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("error = %v, want %q", err, want)
				}
				return
			}
			if err != nil || len(result.Diagnostics) > 0 {
				t.Errorf("error = %v, diagnostics = %v", err, result.Diagnostics)
			}
			if !strings.Contains(string(result.ContextHTML), "<bn-datasource name='"+bound+"'") {
				t.Errorf("the page has no rows of %s:\n%s", bound, result.ContextHTML)
			}
		})
	}
}

// TestPreview_DataSourceLosesItsFile renders twice on one session, as preview
// does after a change. The second page has no rows, and a message says why.
func TestPreview_DataSourceLosesItsFile(t *testing.T) {
	ctx := context.Background()
	workdir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workdir, "good.csv"), []byte("category,ac1\nBerlin,1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Fatal(err)
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for _, file := range []string{"good.csv", "missing.csv", "good.csv"} {
		result, err := RenderHTMLFrameAndContext(ctx, []config.Document{
			usesDoc("DataSource", "raw", `{"type": "csv", "path": "`+filepath.ToSlash(filepath.Join(workdir, file))+`"}`),
			usesDoc("DataSet", "rows", `{"query": "SELECT * FROM raw", "dependencies": ["raw"]}`),
			usesDoc("LayoutPage", "main", `{"children": [{"kind": "Table", "spec": {"dataset": "rows"}}]}`),
		}, RenderOptions{Workdir: workdir, Mode: RenderModePreview, EngineVersion: "v1.0.0", ContinueOnQueryError: true, Session: session})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(result.ContextHTML), "<bn-table") {
			t.Errorf("%s: no page:\n%s", file, result.ContextHTML)
		}
		good := file == "good.csv"
		if got := strings.Contains(string(result.ContextHTML), "<bn-dataset name='rows'"); got != good {
			t.Errorf("%s: the page has rows = %v", file, got)
		}
		if got := slices.ContainsFunc(result.Diagnostics, func(d datasource.Diagnostic) bool { return strings.Contains(d.Error(), "missing.csv") }); got == good {
			t.Errorf("%s: diagnostics = %v", file, result.Diagnostics)
		}
	}
}
