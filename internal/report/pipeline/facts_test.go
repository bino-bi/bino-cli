package pipeline

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/render"
)

func factsDoc(t *testing.T, kind, name string, spec map[string]any, constraints ...string) config.Document {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"apiVersion": "bino.bi/v1",
		"kind":       kind,
		"metadata":   map[string]any{"name": name},
		"spec":       spec,
	})
	if err != nil {
		t.Fatal(err)
	}
	return config.Document{File: name + ".yaml", Position: 1, Kind: kind, Name: name, Constraints: parseConstraints(t, constraints...), Raw: raw}
}

func renderFacts(t *testing.T, docs []config.Document, refs config.LayoutPagesOrRefs) *render.Facts {
	t.Helper()
	result, err := RenderArtefactHTML(context.Background(), t.TempDir(), docs, dupNameArtefact(refs), RenderArtefactOptions{EngineVersion: "v1.0.0"})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if result.Facts == nil {
		t.Fatal("no facts from a build render")
	}
	return result.Facts
}

func TestRenderFacts_ComponentsAsDrawn(t *testing.T) {
	text := func(name, value string, constraints ...any) map[string]any {
		c := map[string]any{"kind": "Text", "metadata": map[string]any{"name": name}, "spec": map[string]any{"value": value}}
		if len(constraints) > 0 {
			c["metadata"].(map[string]any)["constraints"] = constraints
		}
		return c
	}
	docs := []config.Document{
		factsDoc(t, "Text", "shared", map[string]any{"value": "base", "selectedStyle": "brand"}),
		factsDoc(t, "LayoutPage", "main", map[string]any{
			"titleScenarios": []any{"ac1", "pp1"},
			"children": []any{
				text("shown", "a"),
				text("hidden", "b", "mode==preview"),
				map[string]any{"kind": "Text", "ref": "shared", "spec": map[string]any{"value": "override"}},
				map[string]any{"kind": "LayoutCard", "metadata": map[string]any{"name": "card"}, "spec": map[string]any{
					"children": []any{text("inCard", "c")},
				}},
			},
		}),
		factsDoc(t, "LayoutPage", "a4page", map[string]any{"pageFormat": "a4", "children": []any{text("a4text", "d")}}),
		factsDoc(t, "LayoutPage", "previewOnly", map[string]any{"children": []any{text("p", "e")}}, "mode==preview"),
	}

	facts := renderFacts(t, docs, nil)

	got := make([]string, 0, len(facts.Components))
	for _, c := range facts.Components {
		got = append(got, c.Kind+"/"+c.Name+"/"+c.Ref+"@"+c.Page)
	}
	want := []string{"Text/shown/@main", "Text//shared@main", "LayoutCard/card/@main", "Text/inCard/@main"}
	if !slices.Equal(got, want) {
		t.Fatalf("components = %v, want %v", got, want)
	}
	ref := facts.Components[1]
	if ref.ID != "bino-text-shared" || ref.PageIndex != 1 {
		t.Errorf("ref row = %+v", ref)
	}
	if inCard := facts.Components[3]; len(inCard.Containers) != 2 {
		t.Errorf("component in card has %d containers, want page and card", len(inCard.Containers))
	}

	if len(facts.Pages) != 1 || facts.Pages[0].Name != "main" || facts.Pages[0].Format != "xga" {
		t.Errorf("pages = %+v", facts.Pages)
	}
	skipped := map[string]string{}
	for _, s := range facts.SkippedPages {
		skipped[s.Name] = s.Reason
	}
	if !maps.Equal(skipped, map[string]string{"a4page": render.SkipFormatMismatch, "previewOnly": render.SkipConstraint}) {
		t.Errorf("skipped = %v", skipped)
	}
	if !slices.Contains(facts.Resources, render.ResourceFact{Kind: "ComponentStyle", Name: "brand", UsedBy: "Text/shared"}) {
		t.Errorf("resources = %+v", facts.Resources)
	}
}

func TestRenderFacts_PageParams(t *testing.T) {
	page := factsDoc(t, "LayoutPage", "region", map[string]any{
		"children": []any{map[string]any{"kind": "Text", "metadata": map[string]any{"name": "t"}, "spec": map[string]any{"value": "${REGION}"}}},
	})
	page.Params = []config.LayoutPageParamSpec{{Name: "REGION", Default: new("EU")}}

	facts := renderFacts(t, []config.Document{page}, config.LayoutPagesOrRefs{{Page: "region", Params: map[string]string{"REGION": "US"}}})

	if len(facts.Pages) != 1 {
		t.Fatalf("pages = %+v", facts.Pages)
	}
	p := facts.Pages[0]
	if p.Page != "region" || p.Name != "region#REGION=US" || p.Params["REGION"] != "US" {
		t.Errorf("page = %+v", p)
	}
}

func TestRenderFacts_GridCellCoveredBySpan(t *testing.T) {
	cell := func(name string, row, col, span int) map[string]any {
		return map[string]any{"row": row, "column": col, "columnSpan": span, "kind": "Text",
			"metadata": map[string]any{"name": name}, "spec": map[string]any{"value": name}}
	}
	docs := []config.Document{factsDoc(t, "LayoutPage", "main", map[string]any{
		"children": []any{map[string]any{"kind": "Grid", "metadata": map[string]any{"name": "grid"}, "spec": map[string]any{
			"rowHeaders": []any{"a"}, "columnHeaders": []any{"x", "y"},
			"children": []any{cell("wide", 0, 0, 2), cell("covered", 0, 1, 1)},
		}}},
	})}

	facts := renderFacts(t, docs, nil)

	got := make([]string, 0, len(facts.Components))
	for _, c := range facts.Components {
		got = append(got, c.Name)
		if c.Name == "wide" && !c.Nested {
			t.Error("grid cell not marked nested")
		}
	}
	if !slices.Equal(got, []string{"grid", "wide"}) {
		t.Errorf("components = %v, want the covered cell left out", got)
	}
}
