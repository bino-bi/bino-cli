package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/httpserver"
)

// spec.language of the LiveReportArtefact is the language of the layoutPages
// routes. A route with an artefact keeps the language of its artefact.
func TestServeRoutes_Language(t *testing.T) {
	tests := []struct {
		name, language, pages, artefact string
	}{
		{"not set", "", "de", "de"},
		{"en", "  language: en\n", "en", "de"},
		{"de", "  language: de\n", "de", "de"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workdir := t.TempDir()
			manifests := serveValueText("Hello") +
				serveValueDoc("ReportArtefact", "report", "  filename: report.pdf\n  title: Report\n  language: de") +
				serveValueDoc("LiveReportArtefact", "dash", "  title: Dash\n"+tt.language+"  routes:\n    /: { layoutPages: main }\n    /report: { artefact: report }")
			if err := os.WriteFile(filepath.Join(workdir, "main.yaml"), []byte(manifests), 0o644); err != nil {
				t.Fatal(err)
			}
			routes := newServeTestServer(t, workdir).routes
			for path, want := range map[string]string{"/": tt.pages, "/report": tt.artefact} {
				raw, _, err := routes[path](httpserver.WithRequestInfo(context.Background(), httpserver.RequestInfo{Path: path}))
				if err != nil {
					t.Fatalf("request %s: %v", path, err)
				}
				contextHTML, err := decodeServeContext(string(raw))
				if err != nil {
					t.Fatalf("request %s: %v", path, err)
				}
				if !strings.Contains(string(raw), "<html dir='ltr' lang='"+want+"'>") {
					t.Errorf("%s: the page has no lang %q", path, want)
				}
				if !strings.Contains(contextHTML, " locale='"+want+"'") {
					t.Errorf("%s: the context has no locale %q:\n%s", path, want, contextHTML)
				}
			}
		})
	}
}
