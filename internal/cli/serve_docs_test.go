package cli

import (
	"net/http"
	"os"
	"strings"
	"testing"
)

// liveDocsExample is the full example in the reference of the LiveReportArtefact,
// its bino.toml and its manifests. The Live Artefact has the name dash here.
func liveDocsExample(t *testing.T) (toml, manifests string) {
	t.Helper()
	const doc = "../../docs/src/content/docs/reference/live-report-artefact.mdx"
	raw, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(string(raw), "\n## Full example\n")
	block := func(language string) string {
		_, code, _ := strings.Cut(section, "```"+language+"\n")
		code, _, _ = strings.Cut(code, "```")
		return code
	}
	toml, example := block("toml"), block("yaml")
	manifests = strings.Replace(example, "name: sales-app\n", "name: dash\n", 1)
	if toml == "" || manifests == example {
		t.Fatalf("no full example with a bino.toml and the name sales-app in %s", doc)
	}
	return toml, manifests
}

func TestLiveDocsExample(t *testing.T) {
	workdir := t.TempDir()
	toml, manifests := liveDocsExample(t)
	writeFiles(t, workdir, map[string]string{"bino.toml": toml, "live.yaml": manifests})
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
