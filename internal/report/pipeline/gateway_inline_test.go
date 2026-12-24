package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

// TestInlineGatewaySource has a DataSet with an inline gateway source that is
// not set up. It is an error of the build and the preview, but not when the
// constraints leave the DataSet out.
func TestInlineGatewaySource(t *testing.T) {
	t.Setenv("BINO_DATA_URL", "")
	for constraint, wantErr := range map[string]bool{"mode==serve": false, "mode!=serve": true} {
		t.Run(constraint, func(t *testing.T) {
			workdir := t.TempDir()
			if err := os.WriteFile(filepath.Join(workdir, "main.yaml"), []byte(`apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: main}
spec: {children: [{kind: Text, spec: {value: shown}}]}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: orders, constraints: ["`+constraint+`"]}
spec: {source: {type: gateway, gateway: nowhere, query: SELECT 1}}
`), 0o600); err != nil {
				t.Fatal(err)
			}
			docs, err := config.LoadDir(t.Context(), workdir)
			if err != nil {
				t.Fatal(err)
			}
			artefact := dupNameArtefact(config.LayoutPagesOrRefs{{Page: "main"}})
			_, build := RenderArtefactHTML(t.Context(), workdir, docs, artefact, RenderArtefactOptions{EngineVersion: "v1.0.0"})
			_, preview := RenderArtefactFrameAndContextWithOptions(t.Context(), workdir, docs, artefact, FrameRenderOptions{EngineVersion: "v1.0.0"})
			for name, err := range map[string]error{"build": build, "preview": preview} {
				if (err != nil) != wantErr || wantErr && !strings.Contains(err.Error(), "nowhere is not configured") {
					t.Errorf("%s: error = %v, want one: %v", name, err, wantErr)
				}
			}
		})
	}
}
