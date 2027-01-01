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
	"bino.bi/bino/internal/report/spec"
)

// smallMultiple is the spec of a page with a SmallMultiple of structure charts.
func smallMultiple(dataset, base, panels string) string {
	return `{"children": [{"kind": "SmallMultiple", "spec": {"dataset": "` + dataset + `", "unitScaling": 1, "scale": 1, "base": {"kind": "ChartStructure", "spec": ` + base + `}, "panels": ` + panels + `}}]}`
}

const inlineRows = `{"type": "inline", "content": [{"rowGroup": "a", "ac1": 1}]}`

func boundDoc(t *testing.T, dir, kind, name, spec string) config.Document {
	t.Helper()
	doc := usesDoc(kind, name, spec)
	doc.File = filepath.Join(dir, name+".yaml")
	return doc
}

// TestBuild_UndefinedDataset draws components with names that nothing defines.
// What the build does not draw does not count.
func TestBuild_UndefinedDataset(t *testing.T) {
	const notDefined = ` is not defined (dataset-reference-undefined)`
	table := func(name string) string {
		return `{"children": [{"kind": "Table", "spec": {"dataset": "` + name + `"}}]}`
	}
	for _, tt := range []struct {
		name string
		docs []config.Document
		art  string // the spec of the artefact
		want string
	}{
		{"drawn", []config.Document{usesDoc("LayoutPage", "p", table("typo"))}, `{}`, `main.yaml:0:0: DataSet "typo"` + notDefined},
		{"drawn by ref", []config.Document{usesDoc("Table", "t", `{"dataset": "typo"}`), usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "ref": "t"}]}`)}, `{}`, `main.yaml:0:0: DataSet "typo"` + notDefined},
		{"replaced at the ref", []config.Document{usesDoc("Table", "t", `{"dataset": "typo"}`), usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "ref": "t", "spec": {"dataset": "sales"}}]}`)}, `{}`, ""},
		{"not used", []config.Document{usesDoc("Table", "t", `{"dataset": "typo"}`), usesDoc("LayoutPage", "p", table("sales"))}, `{}`, ""},
		{"page of another artefact", []config.Document{usesDoc("LayoutPage", "p", table("sales")), usesDoc("LayoutPage", "q", table("typo"))}, `{"layoutPages": ["p"]}`, ""},
		{"child for the preview only", []config.Document{usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "metadata": {"constraints": ["mode==preview"]}, "spec": {"dataset": "typo"}}]}`)}, `{}`, ""},
		{"name from a parameter", []config.Document{func() config.Document {
			d := usesDoc("LayoutPage", "p", table("${DS}"))
			d.Params = []config.LayoutPageParamSpec{{Name: "DS"}}
			return d
		}()}, `{"layoutPages": [{"page": "p", "params": {"DS": "sales"}}]}`, ""},
		{"undefined name from a parameter", []config.Document{func() config.Document {
			d := usesDoc("LayoutPage", "p", table("${DS}"))
			d.Params = []config.LayoutPageParamSpec{{Name: "DS"}}
			return d
		}()}, `{"layoutPages": [{"page": "p", "params": {"DS": "typo"}}]}`, `main.yaml:0:0: DataSet "typo"` + notDefined},
		{"page parameter without a value", []config.Document{func() config.Document {
			d := usesDoc("LayoutPage", "p", table("${DS}"))
			d.Params = []config.LayoutPageParamSpec{{Name: "DS"}}
			return d
		}()}, `{}`, `main.yaml:0:0: DataSet "${DS}" has no value for the parameter "DS" (dataset-reference-undefined)`},
		{"component parameter without a value", []config.Document{func() config.Document {
			d := usesDoc("Table", "t", `{"dataset": "${DS}"}`)
			d.Params = []config.LayoutPageParamSpec{{Name: "DS"}}
			return d
		}(), usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "ref": "t"}]}`)}, `{}`, `DataSet "${DS}" has no value for the parameter "DS" (dataset-reference-undefined)`},
		{"parameter with an empty value", []config.Document{func() config.Document {
			d := usesDoc("LayoutPage", "p", table("${DS}"))
			d.Params = []config.LayoutPageParamSpec{{Name: "DS"}}
			return d
		}()}, `{"layoutPages": [{"page": "p", "params": {"DS": ""}}]}`, ""},
		{"every panel has its own dataset", []config.Document{usesDoc("LayoutPage", "p", smallMultiple("typo", "{}", `{"items": [{"label": "a", "dataset": "sales"}]}`))}, `{}`, ""},
		{"a panel reads the shared dataset", []config.Document{usesDoc("LayoutPage", "p", smallMultiple("typo", "{}", `{"items": [{"label": "a", "dataset": "sales"}, {"label": "b"}]}`))}, `{}`, `main.yaml:0:0: DataSet "typo"` + notDefined},
		{"no panel without rows", []config.Document{usesDoc("DataSet", "none", `{"query": "SELECT 'a' AS category WHERE false"}`),
			usesDoc("LayoutPage", "p", smallMultiple("none", `{"sumDataset": "sum_${panel.label}"}`, `{"by": "category"}`))}, `{}`, ""},
		{"wrong total of a panel", []config.Document{usesDoc("LayoutPage", "p", smallMultiple("sales", "{}", `{"items": [{"label": "a", "spec": {"sumDataset": "typo"}}]}`))}, `{}`, `DataSet "typo" is not defined (dataset-reference-undefined)`},
		{"only for another artefact", []config.Document{func() config.Document {
			d := usesDoc("DataSet", "draft", `{"query": "SELECT 1 AS ac1"}`)
			c, err := spec.ParseConstraint("mode==preview")
			if err != nil {
				t.Fatal(err)
			}
			d.Constraints = []*spec.Constraint{c}
			return d
		}(), usesDoc("LayoutPage", "p", table("draft"))}, `{}`, ""},
		{"total of a structure chart", []config.Document{usesDoc("LayoutPage", "p", `{"children": [{"kind": "ChartStructure", "spec": {"dataset": "sales", "sumDataset": "typo"}}]}`)}, `{}`, `DataSet "typo" is not defined (dataset-reference-undefined)`},
		{"totals of a time chart", []config.Document{usesDoc("LayoutPage", "p", `{"children": [{"kind": "ChartTime", "spec": {"dataset": "sales", "totals": {"dataset": "typo"}}}]}`)}, `{}`, `DataSet "typo" is not defined (dataset-reference-undefined)`},
		{"from a package", []config.Document{func() config.Document {
			d := usesDoc("Table", "@acme/kpi", `{"dataset": "typo"}`)
			d.File = "/p/.bino/registry/acme/kpi.yaml"
			return d
		}(), usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "ref": "@acme/kpi"}]}`)}, `{}`, `main.yaml:0:0: Table "@acme/kpi" reads DataSet "typo", which is not defined; set spec.dataset here (dataset-reference-undefined)`},
		{"all names at once", []config.Document{usesDoc("LayoutPage", "p", `{"children": [{"kind": "Table", "spec": {"dataset": "typo"}}, {"kind": "Table", "spec": {"dataset": "other"}}]}`)}, `{}`, "main.yaml:0:0: DataSet \"other\"" + notDefined + "\nmain.yaml:0:0: DataSet \"typo\"" + notDefined},
	} {
		t.Run(tt.name, func(t *testing.T) {
			docs := append([]config.Document{usesDoc("DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`)}, tt.docs...)
			art := config.Artifact{Document: usesDoc("ReportArtefact", "r", tt.art)}
			if err := json.Unmarshal([]byte(tt.art), &art.Spec); err != nil {
				t.Fatal(err)
			}
			b := &Builder{Workdir: t.TempDir(), EngineVersion: "v1.0.0", DataChecks: DataChecks{Lint: lint.NewDefaultRunner()}}
			_, err := b.RenderArtefactHTML(context.Background(), docs, art)
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.HasSuffix(err.Error(), tt.want)) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
			b.DataChecks.Lint = nil
			if _, err := b.RenderArtefactHTML(context.Background(), docs, art); err != nil {
				t.Errorf("without lint: %v", err)
			}
		})
	}
}

// A screenshot draws a component that is no direct child of a page as it is, also
// when the card that has it replaces its dataset.
func TestBuildScreenshot_UndefinedDataset(t *testing.T) {
	docs := []config.Document{
		usesDoc("DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`),
		usesDoc("Table", "q", `{"dataset": "typo"}`),
		usesDoc("LayoutPage", "p", `{"children": [{"kind": "LayoutCard", "metadata": {"name": "card"}, "spec": {"children": [{"kind": "Table", "ref": "q", "spec": {"dataset": "sales"}}]}}]}`),
	}
	b := &Builder{Workdir: t.TempDir(), EngineVersion: "v1.0.0", DataChecks: DataChecks{Lint: lint.NewDefaultRunner()}}
	shot := config.ScreenshotArtefact{Document: usesDoc("ScreenshotArtefact", "s", `{}`)}
	for _, tt := range []struct{ kind, name, want string }{
		{"Table", "q", `DataSet "typo" is not defined`},
		{"LayoutCard", "card", ""},
	} {
		shot.Spec.Refs = []config.ScreenshotRef{{Kind: tt.kind, Name: tt.name}}
		_, err := b.RenderScreenshotHTML(context.Background(), docs, shot)
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%s: error = %v, want %q", tt.name, err, tt.want)
		}
	}
}

// A ScreenshotArtefact gives a page parameter no value, so a name with one is a
// warning. The component can be next to the captured one.
func TestBuildScreenshot_ParameterWithoutValue(t *testing.T) {
	param := func(kind, name, spec string) config.Document {
		d := usesDoc(kind, name, spec)
		d.Params = []config.LayoutPageParamSpec{{Name: "DS"}}
		return d
	}
	value := "sales"
	page := func(next string) config.Document {
		d := param("LayoutPage", "p", `{"children": [{"kind": "Table", "metadata": {"name": "shot"}, "spec": {"dataset": "sales"}}, `+next+`]}`)
		d.Params[0].Default = &value
		return d
	}
	for _, tt := range []struct {
		name, next string
		fails      bool
		want       string
	}{
		{"page parameter", `{"kind": "Table", "spec": {"dataset": "${DS}"}}`, false, `DataSet "${DS}" has no value for the parameter "DS"; a ScreenshotArtefact sets no page parameter`},
		{"part of a name", `{"kind": "Table", "spec": {"dataset": "sales_${DS}"}}`, false, `DataSet "sales_${DS}" has no value`},
		{"total", `{"kind": "ChartStructure", "spec": {"dataset": "sales", "sumDataset": "sum_${DS}"}}`, false, `DataSet "sum_${DS}" has no value`},
		{"parameter of a component", `{"kind": "Table", "ref": "t"}`, false, `DataSet "${DS}" has no value`},
		{"part of a name in a component", `{"kind": "Table", "ref": "u"}`, false, `DataSet "sales_" is not defined`},
		{"page parameter for a component", `{"kind": "Table", "ref": "u", "params": {"DS": "${DS}"}}`, false, `DataSet "sales_" is not defined`},
		{"typo", `{"kind": "Table", "spec": {"dataset": "typo"}}`, true, `DataSet "typo" is not defined`},
		{"typo in a value", `{"kind": "Table", "ref": "t", "params": {"DS": "typo"}}`, true, `DataSet "typo" is not defined`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			docs := []config.Document{
				usesDoc("DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`),
				param("Table", "t", `{"dataset": "${DS}"}`), param("Table", "u", `{"dataset": "sales_${DS}"}`), page(tt.next),
			}
			shot := config.ScreenshotArtefact{Document: usesDoc("ScreenshotArtefact", "s", `{}`)}
			shot.Spec.Refs = []config.ScreenshotRef{{Kind: "Table", Name: "shot"}}
			var got []lint.Finding
			b := &Builder{Workdir: t.TempDir(), EngineVersion: "v1.0.0", DataChecks: DataChecks{Lint: lint.NewDefaultRunner(), OnFinding: func(f lint.Finding) { got = append(got, f) }}}
			_, err := b.RenderScreenshotHTML(context.Background(), docs, shot)
			if tt.fails {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Errorf("error = %v, want %q", err, tt.want)
				}
				return
			}
			if err != nil || len(got) != 1 || got[0].Severity != "warning" || !strings.Contains(got[0].Message, tt.want) {
				t.Errorf("findings = %+v, error = %v, want %q", got, err, tt.want)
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
		{"no panel reads it", func(dir string) []config.Document {
			return []config.Document{boundDoc(t, dir, "LayoutPage", "p", smallMultiple("$sales", "{}", `{"items": [{"label": "a", "dataset": "$good"}]}`))}
		}, false, false},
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

// An inline DataSource has a generated name, which a message does not show. A
// warning goes to the fact sheet, so it has no reason: that can hold a secret.
func TestBuild_BrokenInlineSource(t *testing.T) {
	dir := t.TempDir()
	docs := []config.Document{
		boundDoc(t, dir, "DataSource", "_inline_datasource_1", `{"type": "csv", "path": "missing.csv"}`),
		boundDoc(t, dir, "LayoutPage", "p", `{"children": [{"kind": "Table", "spec": {"dataset": "$_inline_datasource_1"}}]}`),
	}
	art := config.Artifact{Document: usesDoc("ReportArtefact", "r", `{}`)}
	b := &Builder{Workdir: dir, EngineVersion: "v1.0.0"}
	if _, err := b.RenderArtefactHTML(context.Background(), docs, art); err == nil || !strings.Contains(err.Error(), ": the inline DataSource cannot be read: ") {
		t.Errorf("error = %v", err)
	}
	var got []string
	b.ContinueOnQueryError = true
	b.DataChecks.OnFinding = func(f lint.Finding) { got = append(got, f.Message) }
	if _, err := b.RenderArtefactHTML(context.Background(), docs, art); err != nil || len(got) != 1 || got[0] != "the inline DataSource cannot be read" {
		t.Errorf("findings = %q, error = %v", got, err)
	}
}

// viewPlugin has the DataSource kind View, and it draws every other kind.
type viewPlugin struct{ sqlPlugin }

func (viewPlugin) RenderComponent(context.Context, render.PluginRenderRequest) (string, []string, error) {
	return "<acme-chart></acme-chart>", nil, nil
}

// TestBuild_PluginData has rows that a plugin collects. They are data like any
// other.
func TestBuild_PluginData(t *testing.T) {
	// A plugin can have a sumDataset and totals of its own.
	const other = `, "sumDataset": "text", "totals": {"dataset": "text"}`
	for _, tt := range []struct{ name, kind, dataset, more, want string }{
		{"built-in component", "Table", "$feed", "", ""},
		{"plugin component", "AcmeChart", "$feed", "", ""},
		{"DataSet in a plugin component", "AcmeChart", "sales", other, ""},
		{"typo in a plugin component", "AcmeChart", "slaes", other, `p.yaml:0:0: DataSet "slaes" is not defined; did you mean "sales"? (dataset-reference-undefined)`},
		{"typo next to totals of another type", "AcmeChart", "slaes", `, "totals": true`, `DataSet "slaes" is not defined`},
		{"broken plugin source", "AcmeChart", "$broken", "", `DataSource "broken" cannot be read`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			docs := []config.Document{
				boundDoc(t, dir, "View", "feed", `{"sql": "SELECT 'a' AS category, 1 AS ac1"}`),
				boundDoc(t, dir, "View", "broken", `{"sql": "SELECT nope"}`),
				boundDoc(t, dir, "DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`),
				boundDoc(t, dir, "LayoutPage", "p", `{"children": [{"kind": "`+tt.kind+`", "spec": {"dataset": "`+tt.dataset+`", "scenarios": ["ac1"]`+tt.more+`}}]}`),
			}
			b := &Builder{
				Workdir: dir, EngineVersion: "v1.0.0", DataChecks: DataChecks{Lint: lint.NewDefaultRunner()},
				PluginOptions: &render.PluginOptions{CollectOptions: &datasource.CollectOptions{PluginRouter: sqlPlugin{}}, ComponentRenderer: viewPlugin{}, HasComponentKinds: true},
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
		{"undefined", "typo", "sales", `DataSet "typo" is not defined`},
		{"broken source", "$csv", "sales", `DataSource "csv"`},
		{"broken source without its sign", "csv", "sales", `DataSource "csv" cannot be read`},
		{"parameter", "${DS}", "sales", `DataSet "${DS}" has no value for the parameter "DS"; a :ref in Markdown sets no parameter, also not to its default`},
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
			b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", DataChecks: DataChecks{Lint: lint.NewDefaultRunner()}}
			_, err := b.RenderDocumentHTML(context.Background(), docs, art, DocumentArtefactRenderOptions{})
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
			if tt.used != "$csv" && tt.used != "csv" {
				return
			}
			b.ContinueOnQueryError = true
			if _, err := b.RenderDocumentHTML(context.Background(), docs, art, DocumentArtefactRenderOptions{}); err != nil {
				t.Errorf("query errors are warnings: %v", err)
			}
		})
	}
}

// TestBuildDocument_Components draws components as they are, whatever the pages
// of the project do with them.
func TestBuildDocument_Components(t *testing.T) {
	const bound = `"dataset": "sales", "scenarios": ["ac1"]`
	for _, tt := range []struct{ name, kind, spec, markdown, want string }{
		{"every page replaces the dataset", "Table", `{"dataset": "typo"}`, ":ref[Table:c]", `DataSet "typo" is not defined (dataset-reference-undefined)`},
		{"not drawn", "Table", `{"dataset": "typo"}`, "No component", ""},
		{"in a code block", "Table", `{"dataset": "typo"}`, "```\n:ref[Table:c]\n```", ""},
		{"wrong total", "ChartStructure", `{` + bound + `, "sumDataset": "typo"}`, ":ref[ChartStructure:c]", `DataSet "typo" is not defined`},
		{"total", "ChartStructure", `{` + bound + `, "sumDataset": "sums"}`, ":ref[ChartStructure:c]", ""},
		{"broken source of a total", "ChartStructure", `{` + bound + `, "sumDataset": "$csv"}`, ":ref[ChartStructure:c]", `DataSource "csv" cannot be read`},
		{"wrong totals", "ChartTime", `{` + bound + `, "totals": {"dataset": "typo"}}`, ":ref[ChartTime:c]", `DataSet "typo" is not defined`},
		{"totals", "ChartTime", `{` + bound + `, "totals": {"dataset": "sums"}}`, ":ref[ChartTime:c]", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "doc.md"), []byte(tt.markdown+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			docs := []config.Document{
				boundDoc(t, dir, "DataSet", "sales", `{"query": "SELECT 1 AS ac1"}`),
				boundDoc(t, dir, "DataSource", "numbers", inlineRows),
				boundDoc(t, dir, "DataSet", "sums", `{"query": "SELECT ac1 FROM numbers", "dependencies": ["numbers"]}`),
				boundDoc(t, dir, "DataSource", "csv", `{"type": "csv", "path": "missing.csv"}`),
				boundDoc(t, dir, tt.kind, "c", tt.spec),
				boundDoc(t, dir, "LayoutPage", "p", `{"children": [{"kind": "`+tt.kind+`", "ref": "c", "spec": {"dataset": "sales", "sumDataset": "", "totals": {}}}]}`),
				boundDoc(t, dir, "DocumentArtefact", "doc", `{"sources": ["doc.md"]}`),
			}
			art := config.DocumentArtefact{Document: docs[len(docs)-1]}
			art.Spec.Sources = []string{"doc.md"}
			b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", DataChecks: DataChecks{Lint: lint.NewDefaultRunner()}}
			res, err := b.RenderDocumentHTML(context.Background(), docs, art, DocumentArtefactRenderOptions{})
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
			if strings.HasPrefix(tt.name, "total") && !strings.Contains(string(res.HTML), `name='sums'`) {
				t.Errorf("the page has no rows of the DataSet of the total: %s", res.HTML)
			}
		})
	}
}
