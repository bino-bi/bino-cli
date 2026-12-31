package cli

import (
	"net/http"
	"os"
	"strings"
	"testing"
)

// liveDocsExample is the full example in the reference of the LiveReportArtefact.
// Its Live Artefact has the name dash here.
func liveDocsExample(t *testing.T) string {
	t.Helper()
	const doc = "../../docs/src/content/docs/reference/live-report-artefact.mdx"
	raw, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(string(raw), "\n## Full example\n")
	_, example, _ := strings.Cut(section, "```yaml\n")
	example, _, _ = strings.Cut(example, "```")
	dash := strings.Replace(example, "name: sales-app\n", "name: dash\n", 1)
	if dash == example {
		t.Fatalf("no full example with the name sales-app in %s", doc)
	}
	return dash
}

func TestLiveDocsExample(t *testing.T) {
	workdir := t.TempDir()
	writeFiles(t, workdir, map[string]string{"bino.toml": "report-id = \"docs\"\n", "live.yaml": liveDocsExample(t)})
	if out, err := runLintCommand(t, workdir, "--execute-queries"); err != nil || !strings.Contains(out, "No lint warnings found") {
		t.Errorf("bino lint: %v\n%s", err, out)
	}

	srv, _ := startServeProject(t, workdir)
	for path, want := range map[string][2]string{ // what is in the page, and what is not
		"/":                          {"Revenue in France, Germany, Italy", "Spain"},
		"/?COUNTRY=Spain&MONTHS=3":   {"Revenue in Spain", "Germany"},
		"/countries":                 {"countries-page", "revenue-page"},
		"/products":                  {"products-page", "countries-page"},
		"/products?PRODUCT=O'Hara+1": {"products-page", "countries-page"},
	} {
		got := serveGet(t, srv, path)
		if got.status != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, got.status)
			continue
		}
		page, err := decodeServeContext(got.body)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(page, want[0]) || strings.Contains(page, want[1]) {
			t.Errorf("GET %s: want a page with %q and without %q, got\n%s", path, want[0], want[1], page)
		}
	}
}
