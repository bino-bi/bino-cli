package pipeline

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/spec"
)

// The orientation of the artefact counts for a page that sets none itself.
func TestRenderArtefactFrameAndContext_Orientation(t *testing.T) {
	page := func(name, orientation string) config.Document {
		pageSpec := map[string]any{"children": []any{}}
		if orientation != "" {
			pageSpec["pageOrientation"] = orientation
		}
		raw, err := json.Marshal(map[string]any{"kind": "LayoutPage", "metadata": map[string]any{"name": name}, "spec": pageSpec})
		if err != nil {
			t.Fatal(err)
		}
		return config.Document{Kind: "LayoutPage", Name: name, Raw: raw}
	}
	docs := []config.Document{page("plain", ""), page("wide", "landscape")}

	tests := []struct {
		name, orientation, page, want string
	}{
		{"artefact portrait", "portrait", "plain", "portrait"},
		{"artefact landscape", "landscape", "plain", "landscape"},
		{"page sets its own", "portrait", "wide", "landscape"},
	}
	for _, mode := range []spec.Mode{spec.ModeServe, spec.ModePreview} {
		for _, tt := range tests {
			t.Run(string(mode)+"/"+tt.name, func(t *testing.T) {
				artefact := dupNameArtefact(config.LayoutPagesOrRefs{{Page: tt.page}})
				artefact.Spec.Orientation = tt.orientation
				result, err := RenderArtefactFrameAndContextWithModeAndOptions(context.Background(), t.TempDir(), docs, artefact, mode, FrameRenderOptions{EngineVersion: "v1.0.0"})
				if err != nil {
					t.Fatalf("render: %v", err)
				}
				if want := "page-orientation='" + tt.want + "'"; !strings.Contains(string(result.ContextHTML), want) {
					t.Errorf("no %s in:\n%s", want, result.ContextHTML)
				}
				if strings.Contains(string(result.ContextHTML), "render-orientation") {
					t.Error("render-orientation is only for a build")
				}
			})
		}
	}
}
