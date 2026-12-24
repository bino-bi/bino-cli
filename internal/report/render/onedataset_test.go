package render

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
)

func renderOneDataset(rootComponent string, plugin PluginComponentRenderer, docs ...config.Document) (Result, error) {
	rows := json.RawMessage(`[{"category":"A","categoryIndex":1,"ac1":10}]`)
	results := []dataset.Result{{Name: "a", Data: rows}, {Name: "b", Data: rows}}
	res, _, err := GenerateHTMLFromDocumentsWithDatasets(context.Background(), docs, results, "en", "", "", ModeBuild, nil, nil, "v1.0.0", nil, &PluginOptions{ComponentRenderer: plugin}, rootComponent, "", "")
	return res, err
}

// The engine draws one dataset of the list and which one is random, so the
// build must stop instead of printing numbers that change.
func TestOneDataset_SeveralFail(t *testing.T) {
	const sm = `"base": {"kind": "ChartTime", "spec": {}}, "unitScaling": 1, "scale": "0.5", "panels": {"by": "category"}`
	doc := makeTestDoc("Table", "t", json.RawMessage(`{"metadata":{"name":"t"},"spec":{"dataset":["a","b"]}}`))
	one := makeTestDoc("Table", "t", json.RawMessage(`{"metadata":{"name":"t"},"spec":{"dataset":"a"}}`))
	tests := []struct {
		name string
		docs []config.Document
		root string
		want string
	}{
		{"Table", []config.Document{tablePage(`{"dataset": ["a", "b"]}`)}, "", `Table "t": dataset lists 2 datasets (a, b)`},
		{"ChartStructure", []config.Document{pageDoc(`{"children": [{"kind": "ChartStructure", "metadata": {"name": "c"}, "spec": {"dataset": ["a", "b"]}}]}`)}, "", `ChartStructure "c": dataset lists 2 datasets (a, b)`},
		{"ChartTime", []config.Document{pageDoc(`{"children": [{"kind": "ChartTime", "metadata": {"name": "c"}, "spec": {"dataset": ["b", "a"]}}]}`)}, "", `ChartTime "c": dataset lists 2 datasets (b, a)`},
		{"ChartScatter", []config.Document{pageDoc(`{"children": [{"kind": "ChartScatter", "metadata": {"name": "c"}, "spec": {"dataset": ["a", "b"]}}]}`)}, "", `ChartScatter "c"`},
		{"ChartBubble", []config.Document{pageDoc(`{"children": [{"kind": "ChartBubble", "metadata": {"name": "c"}, "spec": {"dataset": ["a", "$b"]}}]}`)}, "", `ChartBubble "c": dataset lists 2 datasets (a, $b)`},
		{"ChartBullet", []config.Document{pageDoc(`{"children": [{"kind": "ChartBullet", "metadata": {"name": "c"}, "spec": {"dataset": ["a", "b"]}}]}`)}, "", `ChartBullet "c"`},
		{"SmallMultiple", []config.Document{pageDoc(`{"children": [{"kind": "SmallMultiple", "metadata": {"name": "sm"}, "spec": {"dataset": ["a", "b"], ` + sm + `}}]}`)}, "", `SmallMultiple "sm": dataset lists 2 datasets (a, b)`},
		{"the engine splits a name at the comma", []config.Document{tablePage(`{"dataset": "a,b"}`)}, "", `Table "t": dataset lists 2 datasets (a, b)`},
		{"ref to a document", []config.Document{doc, pageDoc(`{"children": [{"kind": "Table", "ref": "t"}]}`)}, "", `Table "t"`},
		{"ref with a list in the override", []config.Document{one, pageDoc(`{"children": [{"kind": "Table", "ref": "t", "spec": {"dataset": ["a", "b"]}}]}`)}, "", `Table "t"`},
		{"card child", []config.Document{pageDoc(`{"children": [{"kind": "LayoutCard", "spec": {"children": [{"kind": "Table", "metadata": {"name": "t"}, "spec": {"dataset": ["a", "b"]}}]}}]}`)}, "", `Table "t"`},
		{"grid child", []config.Document{pageDoc(`{"children": [{"kind": "Grid", "spec": {"rowHeaders": ["r"], "columnHeaders": ["c"], "children": [{"row": "r", "column": "c", "kind": "Table", "metadata": {"name": "t"}, "spec": {"dataset": ["a", "b"]}}]}}]}`)}, "", `Table "t"`},
		{"tree node", []config.Document{pageDoc(`{"children": [{"kind": "Tree", "spec": {"nodes": [{"id": "n1", "kind": "Table", "spec": {"dataset": ["a", "b"]}}]}}]}`)}, "", `Table "n1"`},
		{"document rendered alone", []config.Document{doc}, "t", `Table "t"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := renderOneDataset(tt.root, nil, tt.docs...)
			if err == nil {
				t.Fatal("render succeeded, want an error")
			}
			if !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "one DataSet with SQL") {
				t.Errorf("error = %v, want %q and the way out", err, tt.want)
			}
		})
	}
}

func TestOneDataset_PreviewFails(t *testing.T) {
	_, _, err := GenerateFrameAndContext(context.Background(), []config.Document{tablePage(`{"dataset": ["a", "b"]}`)}, nil, "en", "", "", ModeServe, nil, nil, "v1.0.0", nil, nil, "", "")
	if err == nil || !strings.Contains(err.Error(), `Table "t": dataset lists 2 datasets (a, b)`) {
		t.Errorf("error = %v", err)
	}
}

func TestOneDataset_PresentationFails(t *testing.T) {
	docs := []config.Document{tablePage(`{"dataset": ["a", "b"]}`)}
	_, _, err := GeneratePresentationHTML(context.Background(), docs, nil, config.Artifact{}, config.PresentationConfig{}, nil, nil, "v1.0.0", nil, nil, nil)
	if err == nil || !strings.Contains(err.Error(), `Table "t": dataset lists 2 datasets (a, b)`) {
		t.Errorf("error = %v", err)
	}
}

func TestOneDataset_StillFine(t *testing.T) {
	doc := makeTestDoc("Table", "t", json.RawMessage(`{"metadata":{"name":"t"},"spec":{"dataset":["a","b"]}}`))
	tests := []struct {
		name string
		docs []config.Document
	}{
		{"a list with one entry", []config.Document{tablePage(`{"dataset": ["a"]}`)}},
		{"the same dataset twice", []config.Document{tablePage(`{"dataset": ["a", "a"]}`)}},
		{"a blank second entry", []config.Document{tablePage(`{"dataset": ["a", " "]}`)}},
		{"no dataset", []config.Document{tablePage(`{}`)}},
		{"Text", []config.Document{pageDoc(`{"children": [{"kind": "Text", "spec": {"value": "x", "dataset": ["a", "b"]}}]}`)}},
		{"Tree label", []config.Document{pageDoc(`{"children": [{"kind": "Tree", "spec": {"nodes": [{"id": "n1", "kind": "Label", "spec": {"value": "x", "dataset": ["a", "b"]}}]}}]}`)}},
		{"plugin kind", []config.Document{pageDoc(`{"children": [{"kind": "Gauge", "spec": {"dataset": ["a", "b"]}}]}`)}},
		{"a document nobody draws", []config.Document{doc, tablePage(`{"dataset": "a"}`)}},
		{"the ref picks one dataset", []config.Document{doc, pageDoc(`{"children": [{"kind": "Table", "ref": "t", "spec": {"dataset": "a"}}]}`)}},
		{"a SmallMultiple replaces the dataset of its base", []config.Document{pageDoc(`{"children": [{"kind": "SmallMultiple", "metadata": {"name": "sm"}, "spec": {"dataset": "a", "base": {"kind": "ChartTime", "spec": {"dataset": ["a", "b"]}}, "unitScaling": 1, "scale": "0.5", "panels": {"by": "category"}}}]}`)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := renderOneDataset("", &recordingPluginRenderer{}, tt.docs...); err != nil {
				t.Errorf("render: %v", err)
			}
		})
	}
}
