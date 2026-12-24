package cli

import (
	"encoding/json"
	"html"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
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
		body := server.body(t, path, nil)
		titles := serveTitleRe.FindAllStringSubmatch(body, -1)
		if len(titles) != 1 || html.UnescapeString(titles[0][1]) != title+" | Dash <1>" {
			t.Errorf("%s: titles %q, want one %q", path, titles, title+" | Dash <1>")
		}
		var menu map[string]string
		if m := serveRoutesRe.FindStringSubmatch(body); m == nil || json.Unmarshal([]byte(m[1]), &menu) != nil || !maps.Equal(menu, want) {
			t.Errorf("%s: menu %v, want %v", path, menu, want)
		}
	}
}

// TestServeRoutes_ParamLabel sends the label of a query parameter to the panel.
func TestServeRoutes_ParamLabel(t *testing.T) {
	server := newServeTestServer(t, writeServeValueProject(t, `[{name: NOTE, label: Your note, default: x}, {name: TITLE, default: x}]`, "main", serveValueText("Hello")))
	body := server.body(t, "/", nil)
	for _, want := range []string{`{"name":"NOTE","label":"Your note","type"`, `{"name":"TITLE","type"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the page has no %s", want)
		}
	}
}
