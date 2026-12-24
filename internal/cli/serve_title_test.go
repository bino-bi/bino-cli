package cli

import (
	"context"
	"encoding/json"
	"html"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"bino.bi/bino/internal/httpserver"
)

var (
	serveTitleRe  = regexp.MustCompile(`<title>([^<]*)</title>`)
	serveRoutesRe = regexp.MustCompile(`"routes":(\{[^}]*\})`)
)

// TestServeRoutes_Titles checks the title that the browser shows for each
// route, and that the menu has the same names.
func TestServeRoutes_Titles(t *testing.T) {
	workdir := t.TempDir()
	manifests := serveValueText("Hello") +
		serveValueDoc("ReportArtefact", "sales", "  filename: sales.pdf\n  title: Sales & Costs\n  layoutPages: [main]") +
		serveValueDoc("LiveReportArtefact", "dash", `  title: Dash <1>
  routes:
    /: {title: Home, layoutPages: main}
    /titled: {title: Own title, artefact: sales}
    /sales: {artefact: sales}
    /years/all: {layoutPages: main}
    /form: {title: Form, layoutPages: main, queryParams: [{name: NEEDED}]}`)
	if err := os.WriteFile(filepath.Join(workdir, "main.yaml"), []byte(manifests), 0o644); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"/":          "Home",
		"/titled":    "Own title",
		"/sales":     "Sales & Costs",
		"/years/all": "/years/all",
		"/form":      "Form",
	}

	server := newServeTestServer(t, workdir)
	for path, title := range want {
		raw, _, err := server.routes[path](httpserver.WithRequestInfo(context.Background(), httpserver.RequestInfo{Path: path}))
		if err != nil {
			t.Fatalf("request %s: %v", path, err)
		}
		titles := serveTitleRe.FindAllStringSubmatch(string(raw), -1)
		if len(titles) != 1 || html.UnescapeString(titles[0][1]) != title+" | Dash <1>" {
			t.Errorf("%s: titles %q, want one %q", path, titles, title+" | Dash <1>")
		}
		var menu map[string]string
		if m := serveRoutesRe.FindSubmatch(raw); m == nil || json.Unmarshal(m[1], &menu) != nil || !maps.Equal(menu, want) {
			t.Errorf("%s: menu %v, want %v", path, menu, want)
		}
	}
}
