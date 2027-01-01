package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/render"
)

const inlineRows = `{"type": "inline", "content": [{"rowGroup": "a", "ac1": 1}]}`

func boundDoc(t *testing.T, dir, kind, name, spec string) config.Document {
	t.Helper()
	doc := usesDoc(kind, name, spec)
	doc.File = filepath.Join(dir, name+".yaml")
	return doc
}

// TestBuild_UndefinedDataset gives every build a name that lint reported. Only
// a build that draws a component with that name fails.
func TestBuild_UndefinedDataset(t *testing.T) {
	undefined := map[string]error{"typo": errors.New("page.yaml:7: typo is not defined"), "other": errors.New("other is not defined")}
	table := func(name string) string {
		return `{"children": [{"kind": "Table", "spec": {"dataset": "` + name + `"}}]}`
	}
	for _, tt := range []struct {
		name string
		docs []config.Document
		art  string // the spec of the artefact
		want string
	}{
		{"drawn", []config.Document{usesDoc("LayoutPage", "p", table("typo"))}, `{}`, "page.yaml:7: typo is not defined"},
		{"drawn by ref", []config.Document{usesDoc("Table", "t", `{"dataset": "typo"}`), usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "ref": "t"}]}`)}, `{}`, "typo is not defined"},
		{"replaced at the ref", []config.Document{usesDoc("Table", "t", `{"dataset": "typo"}`), usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "ref": "t", "spec": {"dataset": "sales"}}]}`)}, `{}`, ""},
		{"not used", []config.Document{usesDoc("Table", "t", `{"dataset": "typo"}`), usesDoc("LayoutPage", "p", table("sales"))}, `{}`, ""},
		{"page of another artefact", []config.Document{usesDoc("LayoutPage", "p", table("sales")), usesDoc("LayoutPage", "q", table("typo"))}, `{"layoutPages": ["p"]}`, ""},
		{"child for the preview only", []config.Document{usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "metadata": {"constraints": ["mode==preview"]}, "spec": {"dataset": "typo"}}]}`)}, `{}`, ""},
		{"name from a parameter", []config.Document{func() config.Document {
			d := usesDoc("LayoutPage", "p", table("${DS}"))
			d.Params = []config.LayoutPageParamSpec{{Name: "DS"}}
			return d
		}()}, `{"layoutPages": [{"page": "p", "params": {"DS": "sales"}}]}`, ""},
		{"all names at once", []config.Document{usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "spec": {"dataset": "typo"}}, {"kind": "Table", "spec": {"dataset": "other"}}]}`)}, `{}`, "other is not defined\npage.yaml:7: typo is not defined"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			docs := append([]config.Document{usesDoc("DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`)}, tt.docs...)
			art := config.Artifact{Document: usesDoc("ReportArtefact", "r", tt.art)}
			if err := json.Unmarshal([]byte(tt.art), &art.Spec); err != nil {
				t.Fatal(err)
			}
			b := &Builder{Workdir: t.TempDir(), EngineVersion: "v1.0.0", DataChecks: DataChecks{Undefined: undefined}}
			_, err := b.RenderArtefactHTML(context.Background(), docs, art)
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.HasSuffix(err.Error(), tt.want)) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
			b.DataChecks.Undefined = nil
			if _, err := b.RenderArtefactHTML(context.Background(), docs, art); err != nil {
				t.Errorf("without a lint finding: %v", err)
			}
		})
	}
}

// TestBuild_BrokenSource has a csv DataSource whose file is missing.
func TestBuild_BrokenSource(t *testing.T) {
	table := func(name string) string {
		return `{"children": [{"kind": "Table", "spec": {"dataset": "` + name + `"}}]}`
	}
	for _, tt := range []struct {
		name string
		docs func(dir string) []config.Document
		tolerant,
		fails bool
	}{
		{"bound", func(dir string) []config.Document {
			return []config.Document{boundDoc(t, dir, "LayoutPage", "p", table("$sales"))}
		}, false, true},
		{"bound, query errors are warnings", func(dir string) []config.Document {
			return []config.Document{boundDoc(t, dir, "LayoutPage", "p", table("$sales"))}
		}, true, false},
		{"not used", func(dir string) []config.Document {
			return []config.Document{boundDoc(t, dir, "LayoutPage", "p", table("$good")), boundDoc(t, dir, "Table", "t", `{"dataset": "$sales"}`)}
		}, false, false},
		{"a DataSet has the same name", func(dir string) []config.Document {
			return []config.Document{boundDoc(t, dir, "LayoutPage", "p", table("sales")), boundDoc(t, dir, "DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`)}
		}, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			source := boundDoc(t, dir, "DataSource", "sales", `{"type": "csv", "path": "missing.csv"}`)
			docs := append([]config.Document{source, boundDoc(t, dir, "DataSource", "good", inlineRows)}, tt.docs(dir)...)
			b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", ContinueOnQueryError: tt.tolerant}
			var findings []lint.Finding
			b.DataChecks.OnFinding = func(f lint.Finding) { findings = append(findings, f) }
			res, err := b.RenderArtefactHTML(context.Background(), docs, config.Artifact{Document: usesDoc("ReportArtefact", "r", `{}`)})
			if len(res.Diagnostics) == 0 {
				t.Error("the log line of the source is gone")
			}
			if tt.fails {
				var at *config.SourceError
				if err == nil || !strings.Contains(err.Error(), `DataSource "sales"`) || !errors.As(err, &at) || at.File != source.File {
					t.Fatalf("error = %v, want one of the DataSource", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tt.tolerant != (len(findings) == 1 && findings[0].File == source.File && findings[0].Severity == "warning") {
				t.Errorf("findings = %+v", findings)
			}
		})
	}
}

// viewPlugin has the DataSource kind View, and it draws every other kind.
type viewPlugin struct{ sqlPlugin }

func (viewPlugin) RenderComponent(context.Context, render.PluginRenderRequest) (string, []string, error) {
	return "<acme-chart></acme-chart>", nil, nil
}

// TestBuild_PluginData builds with the findings of the real lint rule. Rows that
// a plugin collects are data like any other.
func TestBuild_PluginData(t *testing.T) {
	for _, tt := range []struct{ name, kind, dataset, want string }{
		{"built-in component", "Table", "$feed", ""},
		{"plugin component", "AcmeChart", "$feed", ""},
		{"DataSet in a plugin component", "AcmeChart", "sales", ""},
		{"typo in a plugin component", "AcmeChart", "slaes", `DataSet "slaes" is not defined`},
		{"broken plugin source", "AcmeChart", "$broken", `DataSource "broken" cannot be read`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			docs := []config.Document{
				boundDoc(t, dir, "View", "feed", `{"sql": "SELECT 'a' AS category, 1 AS ac1"}`),
				boundDoc(t, dir, "View", "broken", `{"sql": "SELECT nope"}`),
				boundDoc(t, dir, "DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`),
				boundDoc(t, dir, "LayoutPage", "p", `{"children": [{"kind": "`+tt.kind+`", "spec": {"dataset": "`+tt.dataset+`", "scenarios": ["ac1"]}}]}`),
			}
			b := &Builder{
				Workdir: dir, EngineVersion: "v1.0.0", DataChecks: DataChecks{Undefined: map[string]error{}},
				PluginOptions: &render.PluginOptions{CollectOptions: &datasource.CollectOptions{PluginRouter: sqlPlugin{}}, ComponentRenderer: viewPlugin{}, HasComponentKinds: true},
			}
			for _, f := range lint.NewRunner(lint.DefaultRules()).Run(context.Background(), lint.DocumentsFromConfig(docs)) {
				if f.RuleID == lint.RuleDatasetReference {
					b.DataChecks.Undefined[f.Dataset] = FindingError(dir, f)
				}
			}
			b.DataChecks.OnFinding = func(f lint.Finding) { t.Errorf("finding %+v", f) }
			_, err := b.RenderArtefactHTML(context.Background(), docs, config.Artifact{Document: usesDoc("ReportArtefact", "r", `{}`)})
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

// A DocumentArtefact draws the components that its Markdown names.
func TestBuildDocument_BoundData(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doc.md"), []byte(":ref[Table:used]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ name, used, unused, want string }{
		{"undefined", "typo", "sales", "typo is not defined"},
		{"broken source", "$csv", "sales", `DataSource "csv"`},
		{"not in the Markdown", "sales", "typo", ""},
		{"broken source not in the Markdown", "sales", "$csv", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			docs := []config.Document{
				boundDoc(t, dir, "DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`),
				boundDoc(t, dir, "DataSource", "csv", `{"type": "csv", "path": "missing.csv"}`),
				boundDoc(t, dir, "Table", "used", `{"dataset": "`+tt.used+`"}`),
				boundDoc(t, dir, "Table", "unused", `{"dataset": "`+tt.unused+`"}`),
				boundDoc(t, dir, "DocumentArtefact", "doc", `{"sources": ["doc.md"]}`),
			}
			art := config.DocumentArtefact{Document: docs[4]}
			art.Spec.Sources = []string{"doc.md"}
			b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", DataChecks: DataChecks{Undefined: map[string]error{"typo": errors.New("typo is not defined")}}}
			_, err := b.RenderDocumentHTML(context.Background(), docs, art, DocumentArtefactRenderOptions{})
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
			if tt.used != "$csv" {
				return
			}
			b.ContinueOnQueryError = true
			if _, err := b.RenderDocumentHTML(context.Background(), docs, art, DocumentArtefactRenderOptions{}); err != nil {
				t.Errorf("query errors are warnings: %v", err)
			}
		})
	}
}
