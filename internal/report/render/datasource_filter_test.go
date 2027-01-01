package render

import (
	"context"
	"encoding/json"
	"html"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
)

func makeDoc(kind, name string, raw json.RawMessage) config.Document {
	return config.Document{Kind: kind, Name: name, Raw: raw}
}

func TestCollectReferencedDatasources(t *testing.T) {
	tests := []struct {
		name       string
		docs       []config.Document
		globalDocs []config.Document
		want       map[string]bool
	}{
		{
			name: "component with $ datasource ref",
			docs: []config.Document{
				makeDoc("Table", "t1", json.RawMessage(`{"spec":{"dataset":"$sales"}}`)),
			},
			want: map[string]bool{"sales": true},
		},
		{
			name: "component with dataset ref (no $) is not included",
			docs: []config.Document{
				makeDoc("Table", "t1", json.RawMessage(`{"spec":{"dataset":"myDataset"}}`)),
			},
			want: map[string]bool{},
		},
		{
			name: "mixed refs only includes $ prefixed",
			docs: []config.Document{
				makeDoc("ChartStructure", "c1", json.RawMessage(`{"spec":{"dataset":["myDataset","$revenue"]}}`)),
			},
			want: map[string]bool{"revenue": true},
		},
		{
			name: "multiple components",
			docs: []config.Document{
				makeDoc("Table", "t1", json.RawMessage(`{"spec":{"dataset":"$sales"}}`)),
				makeDoc("Text", "txt1", json.RawMessage(`{"spec":{"dataset":"$labels"}}`)),
				makeDoc("ChartTime", "ct1", json.RawMessage(`{"spec":{"dataset":"regularDS"}}`)),
			},
			want: map[string]bool{"sales": true, "labels": true},
		},
		{
			name: "LayoutPage with inline child having $ ref",
			docs: []config.Document{
				makeDoc("LayoutPage", "page1", json.RawMessage(`{
					"spec":{
						"children":[
							{"kind":"Table","spec":{"dataset":"$inventory"}}
						]
					}
				}`)),
			},
			want: map[string]bool{"inventory": true},
		},
		{
			name: "Tree node with $ ref",
			docs: []config.Document{
				makeDoc("Tree", "tree1", json.RawMessage(`{
					"spec":{
						"nodes":[
							{"id":"n1","kind":"Table","spec":{"dataset":"$treeData"}}
						]
					}
				}`)),
			},
			want: map[string]bool{"treeData": true},
		},
		{
			name: "Grid child with $ ref",
			docs: []config.Document{
				makeDoc("Grid", "grid1", json.RawMessage(`{
					"spec":{
						"children":[
							{"row":"r1","column":"c1","kind":"ChartStructure","spec":{"dataset":"$gridData"}}
						]
					}
				}`)),
			},
			want: map[string]bool{"gridData": true},
		},
		{
			name: "LayoutPage with inline Tree child containing node refs",
			docs: []config.Document{
				makeDoc("LayoutPage", "page1", json.RawMessage(`{
					"spec":{
						"children":[
							{"kind":"Tree","spec":{
								"nodes":[
									{"id":"n1","kind":"Table","spec":{"dataset":"$nestedSrc"}}
								]
							}}
						]
					}
				}`)),
			},
			want: map[string]bool{"nestedSrc": true},
		},
		{
			name: "LayoutPage with inline Grid child containing child refs",
			docs: []config.Document{
				makeDoc("LayoutPage", "page1", json.RawMessage(`{
					"spec":{
						"children":[
							{"kind":"Grid","spec":{
								"children":[
									{"row":"r1","column":"c1","kind":"Table","spec":{"dataset":"$gridSrc"}}
								]
							}}
						]
					}
				}`)),
			},
			want: map[string]bool{"gridSrc": true},
		},
		{
			name: "LayoutPage with inline LayoutCard with nested child",
			docs: []config.Document{
				makeDoc("LayoutPage", "page1", json.RawMessage(`{
					"spec":{
						"children":[
							{"kind":"LayoutCard","spec":{
								"children":[
									{"kind":"Table","spec":{"dataset":"$cardSrc"}}
								]
							}}
						]
					}
				}`)),
			},
			want: map[string]bool{"cardSrc": true},
		},
		{
			name: "globalDocs also scanned",
			docs: []config.Document{
				makeDoc("Table", "t1", json.RawMessage(`{"spec":{"dataset":"$fromDocs"}}`)),
			},
			globalDocs: []config.Document{
				makeDoc("Table", "t2", json.RawMessage(`{"spec":{"dataset":"$fromGlobal"}}`)),
			},
			want: map[string]bool{"fromDocs": true, "fromGlobal": true},
		},
		{
			name: "datasets of totals",
			docs: []config.Document{
				makeDoc("ChartTime", "t", json.RawMessage(`{"spec":{"dataset":"rows","totals":{"dataset":"$year"}}}`)),
				makeDoc("LayoutPage", "page1", json.RawMessage(`{"spec":{"children":[
					{"kind":"ChartStructure","spec":{"dataset":"rows","sumDataset":"$sum"}},
					{"kind":"ChartStructure","spec":{"dataset":"rows","sumDataset":"sumset"}},
					{"kind":"Grid","spec":{"children":[{"kind":"ChartStructure","spec":{"sumDataset":"$cell"}}]}}
				]}}`)),
			},
			want: map[string]bool{"year": true, "sum": true, "cell": true},
		},
		{
			name: "SmallMultiple with totals in the base and in a panel",
			docs: []config.Document{
				makeDoc("SmallMultiple", "sm", json.RawMessage(`{"spec":{"dataset":"$rows","base":{"kind":"ChartStructure","spec":{"sumDataset":"$sum"}}}}`)),
				makeDoc("LayoutPage", "page1", json.RawMessage(`{"spec":{"children":[{"kind":"SmallMultiple","spec":{"dataset":"rows",
					"base":{"kind":"ChartTime","spec":{"totals":{"dataset":"$year"}}},
					"panels":{"items":[{"label":"a","spec":{"totals":{"dataset":"$panel"}}}]}}}]}}`)),
			},
			want: map[string]bool{"rows": true, "sum": true, "year": true, "panel": true},
		},
		{
			name: "plugin component with fields of other types",
			docs: []config.Document{
				makeDoc("LayoutPage", "page1", json.RawMessage(`{"spec":{"children":[{"kind":"AcmeChart","spec":{"dataset":"$src","totals":true,"base":1,"panels":[2]}}]}}`)),
			},
			want: map[string]bool{"src": true},
		},
		{
			name: "no dataset field",
			docs: []config.Document{
				makeDoc("Image", "img1", json.RawMessage(`{"spec":{"source":"test.png"}}`)),
			},
			want: map[string]bool{},
		},
		{
			name: "empty docs",
			docs: nil,
			want: map[string]bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collectReferencedDatasources(tt.docs, tt.globalDocs)
			if len(got) != len(tt.want) {
				t.Errorf("got %d refs, want %d: got=%v want=%v", len(got), len(tt.want), got, tt.want)
				return
			}
			for k := range tt.want {
				if !got[k] {
					t.Errorf("missing expected ref %q", k)
				}
			}
		})
	}
}

func TestFilterDatasourcesByRefs(t *testing.T) {
	results := []datasource.Result{
		{Name: "sales", Data: json.RawMessage(`[]`)},
		{Name: "inventory", Data: json.RawMessage(`[]`)},
		{Name: "unused", Data: json.RawMessage(`[]`)},
	}

	tests := []struct {
		name       string
		referenced map[string]bool
		wantNames  []string
	}{
		{
			name:       "filters to referenced subset",
			referenced: map[string]bool{"sales": true, "inventory": true},
			wantNames:  []string{"sales", "inventory"},
		},
		{
			name:       "single match",
			referenced: map[string]bool{"sales": true},
			wantNames:  []string{"sales"},
		},
		{
			name:       "empty referenced returns nil",
			referenced: map[string]bool{},
			wantNames:  nil,
		},
		{
			name:       "no matches",
			referenced: map[string]bool{"nonexistent": true},
			wantNames:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterDatasourcesByRefs(results, tt.referenced)
			if tt.wantNames == nil {
				if got != nil {
					t.Errorf("expected nil, got %v", got)
				}
				return
			}
			if len(got) != len(tt.wantNames) {
				t.Errorf("got %d results, want %d", len(got), len(tt.wantNames))
				return
			}
			gotNames := make(map[string]bool, len(got))
			for _, r := range got {
				gotNames[r.Name] = true
			}
			for _, name := range tt.wantNames {
				if !gotNames[name] {
					t.Errorf("missing expected result %q", name)
				}
			}
		})
	}
}

// The engine finds the rows of a total under the name without "$".
func TestGenerateHTML_TotalsFromDatasource(t *testing.T) {
	source := func(name string) config.Document {
		return specDoc("DataSource", name, `{"type": "inline", "content": [{"date": "2024-12-31", "ac1": 7777}]}`)
	}
	docs := []config.Document{
		source("tot"), source("year"), source("unused"),
		pageDoc(`{"children": [
			{"kind": "ChartStructure", "spec": {"dataset": "rows", "unitScaling": 1, "sums": "total", "sumDataset": "$tot"}},
			{"kind": "ChartTime", "spec": {"dataset": "rows", "unitScaling": 1, "totals": {"by": "all", "dataset": "$year"}}},
			{"kind": "ChartTime", "spec": {"dataset": "rows", "unitScaling": 1, "totals": {"dataset": "rows", "by": "all"}}}
		]}`),
	}
	res, _, err := GenerateHTMLFromDocumentsWithDatasets(context.Background(), docs, datasetResults("rows"), "en", "", "", ModeBuild, nil, nil, "v1.0.0", nil, nil, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	page := html.UnescapeString(string(res.HTML))
	for _, want := range []string{"<bn-datasource name='tot'", "<bn-datasource name='year'", "sum-dataset='tot'", `totals='{"by":"all","dataset":"year"}'`, `totals='{"dataset":"rows","by":"all"}'`} {
		if !strings.Contains(page, want) {
			t.Errorf("no %s in the page", want)
		}
	}
	if strings.Contains(page, "name='unused'") {
		t.Error("a source that nothing binds is in the page")
	}
}

const inlineSource = `{"type": "inline", "content": [{"category": "a", "ac1": 1}]}`

// The rows of a DataSource are in the page when only the value of a parameter or
// a card in a Tree node names it.
func TestGenerateHTML_SourcesThatOnlyTheRenderKnows(t *testing.T) {
	value := "$src"
	withParam := func(kind, spec string, def *string) config.Document {
		d := specDoc(kind, "c", spec)
		d.Params = []config.LayoutPageParamSpec{{Name: "DS", Default: def}}
		return d
	}
	const table, card = `{"dataset": "${DS}", "scenarios": ["ac1"]}`, `{"children": [{"kind": "Table", "spec": {"dataset": "${DS}"}}]}`
	for name, docs := range map[string][]config.Document{
		"parameter": {withParam("Table", table, nil), pageDoc(`{"children": [{"kind": "Table", "ref": "c", "params": {"DS": "$src"}}]}`)},
		"default":   {withParam("Table", table, &value), pageDoc(`{"children": [{"kind": "Table", "ref": "c"}]}`)},
		"card":      {withParam("LayoutCard", card, nil), pageDoc(`{"children": [{"kind": "LayoutCard", "ref": "c", "params": {"DS": "$src"}}]}`)},
		"tree":      {pageDoc(`{"children": [{"kind": "Tree", "spec": {"edges": [], "nodes": [{"id": "a", "kind": "LayoutCard", "spec": {"children": [{"kind": "Table", "spec": {"dataset": "$src"}}]}}]}}]}`)},
	} {
		docs = append(docs, specDoc("DataSource", "src", inlineSource), specDoc("DataSource", "unused", inlineSource))
		pages := map[string][]byte{}
		res, _, err := GenerateHTMLFromDocumentsWithDatasets(context.Background(), docs, nil, "en", "", "", ModeBuild, nil, nil, "v1.0.0", nil, nil, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		pages["build"] = res.HTML
		frame, _, err := GenerateFrameAndContext(context.Background(), docs, nil, "en", "", "", ModePreview, nil, nil, "v1.0.0", nil, nil, "", "")
		if err != nil {
			t.Fatal(err)
		}
		pages["preview"] = frame.ContextHTML
		slides, _, err := GeneratePresentationHTML(context.Background(), docs, nil, config.Artifact{}, config.PresentationConfig{}, nil, nil, "v1.0.0", nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		pages["slides"] = slides.HTML
		slidesFrame, _, err := GeneratePresentationFrameAndContext(context.Background(), docs, nil, config.Artifact{}, config.PresentationConfig{}, nil, nil, "v1.0.0", nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		pages["slides in the preview"] = slidesFrame.ContextHTML
		for where, page := range pages {
			if !strings.Contains(string(page), "<bn-datasource name='src'") || strings.Contains(string(page), "name='unused'") {
				t.Errorf("%s, %s: the sources in the page are wrong", name, where)
			}
		}
	}
}
