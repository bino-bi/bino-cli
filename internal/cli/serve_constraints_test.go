package cli

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

// constrained is serveValueDoc with constraints, a YAML list in one line.
func constrained(kind, name, constraints, spec string) string {
	doc := serveValueDoc(kind, name, spec)
	return strings.Replace(doc, "  name: "+name+"\n", "  name: "+name+"\n  constraints: "+constraints+"\n", 1)
}

// routeError requests a route and returns its error, which the server answers
// with status 500.
func (s *serveTestServer) routeError(path string) error {
	_, _, err := s.routes[path](httpserver.WithRequestInfo(context.Background(), httpserver.RequestInfo{Path: path}))
	return err
}

const rowsTable = "    - kind: Table\n      spec: {dataset: rows}\n"

// TestServeRoutes_ConstraintsPickTheVariant has two DataSets, Texts and pages
// of one name. Both kinds of route must show the ones for serve, each time.
func TestServeRoutes_ConstraintsPickTheVariant(t *testing.T) {
	variants := func(mode string) string {
		return constrained("DataSet", "rows", "[mode=="+mode+"]", "  query: SELECT 'data-"+mode+"' AS region, 1 AS amount") +
			constrained("Text", "note", "[mode=="+mode+"]", "  value: note-"+mode) +
			constrained("LayoutPage", "main", "[mode=="+mode+"]", "  children:\n"+rowsTable+
				"    - {kind: Text, ref: note}\n"+
				"    - {kind: Text, metadata: {name: inline, constraints: [mode=="+mode+"]}, spec: {value: inline-"+mode+"}}")
	}
	for _, order := range [][2]string{{"serve", "build"}, {"build", "serve"}} {
		workdir := writeServeValueProject(t, "[]", "main", variants(order[0])+variants(order[1]))
		for start := range 10 {
			server := newServeTestServer(t, workdir)
			for _, route := range serveValueRoutes {
				page := server.page(t, route, nil)
				for _, part := range []string{"data-", "note-", "inline-"} {
					if !strings.Contains(page, part+"serve") || strings.Contains(page, part+"build") {
						t.Fatalf("%s first, start %d, route %s: want %sserve only in:\n%s", order[0], start+1, route, part, page)
					}
				}
			}
		}
	}
}

// TestServeRoutes_ConstraintsOfTheApp checks constraints against the labels,
// the spec and the kind that a layoutPages route has. What is drawn takes or
// refuses the values of the request, what is left out does not.
func TestServeRoutes_ConstraintsOfTheApp(t *testing.T) {
	unsetServeValueEnv(t)
	const always = "    - {kind: Text, spec: {value: always}}"
	for _, tt := range []struct {
		constraints string
		shown       bool
	}{
		{"[labels.env==prod]", true},
		{"[labels.env==dev]", false},
		{"[spec.title==Dash x]", true}, // the default, not the value of the request
		{"[spec.title==Dash Nord]", false},
		{"[artefactKind==report]", true},
		{"[artefactKind==screenshot]", false},
		{"[mode!=serve]", false},
		// The app has no such label or field.
		{"[labels.customer==a]", true},
		{"[labels.customer!=a]", true},
		{"[spec.format==a4]", true},
		{"[labels.customer==a, mode==build]", false},
		{"[mode==build, labels.customer==a]", false},
		{"[labels.customer==a, mode==serve]", true},
	} {
		t.Run(tt.constraints, func(t *testing.T) {
			server := func(manifests, children string) *serveTestServer {
				workdir := writeServeValueProject(t, textParam, "main", manifests+serveValueDoc("LayoutPage", "main", "  children:\n"+children+always))
				editServeFile(t, workdir, "live.yaml", "  name: dash\nspec:\n  title: Dash\n", "  name: dash\n  labels: {env: prod}\nspec:\n  title: Dash ${NOTE}\n")
				return newServeTestServer(t, workdir)
			}
			rows := func(where string) string {
				return constrained("DataSet", "rows", tt.constraints, "  dependencies: [sales]\n  query: SELECT * FROM sales WHERE "+where)
			}
			table := func(filter string) string {
				return "    - kind: Table\n      metadata: {name: inline, constraints: " + tt.constraints + "}\n      spec: {dataset: $sales, filter: \"" + filter + "\"}\n"
			}
			request := url.Values{"NOTE": {"Nord"}}

			page := server(rows("region = '${NOTE}'")+constrained("Text", "note", tt.constraints, "  value: ref ${NOTE}"),
				rowsTable+"    - {kind: Text, ref: note}\n"+table("region = '${NOTE}'")).page(t, "/pages", request)
			for _, part := range []string{`"region":"Nord"`, "ref Nord", "region = 'Nord'"} {
				if strings.Contains(page, part) != tt.shown {
					t.Errorf("%s shown = %v, want %v", part, !tt.shown, tt.shown)
				}
			}
			if !strings.Contains(page, "always") {
				t.Errorf("missing the child without constraints in:\n%s", page)
			}

			for name, s := range map[string]*serveTestServer{
				"DataSet": server(rows("region IN (${NOTE:1})"), rowsTable),
				"child":   server("", table("region IN (${NOTE:1})")),
			} {
				form, _ := s.get(t, "/pages", request)
				if refused := form == "NOTE"; refused != tt.shown {
					t.Errorf("%s refuses the value = %v, want %v", name, refused, tt.shown)
				}
			}
		})
	}
}

// TestServeRoutes_LabelOfTheRequest has artefacts with a parameter in a label.
// The value of the request picks the DataSet on both kinds of route.
func TestServeRoutes_LabelOfTheRequest(t *testing.T) {
	unsetServeValueEnv(t)
	rows := func(customer string) string {
		return constrained("DataSet", "rows", "[labels.customer=="+customer+"]", "  query: SELECT 'rows-of-"+customer+"' AS region, 1 AS amount")
	}
	manifests := rows("a") + rows("b") + serveValueDoc("LayoutPage", "main", "  children:\n"+rowsTable+"    - {kind: Text, spec: {value: \"for ${NOTE}\"}}")
	project := func(params string, files ...string) *serveTestServer {
		workdir := writeServeValueProject(t, params, "main", manifests)
		for _, file := range files {
			editServeFile(t, workdir, file, "\nspec:\n", "\n  labels: {customer: \"${NOTE}\"}\nspec:\n")
		}
		return newServeTestServer(t, workdir)
	}
	for name, params := range map[string]string{"default": `[{name: NOTE, default: a}]`, "no default": `[{name: NOTE}]`} {
		t.Run(name, func(t *testing.T) {
			server := project(params, "report.yaml", "live.yaml")
			for _, route := range serveValueRoutes {
				for customer, other := range map[string]string{"a": "b", "b": "a"} {
					page := server.page(t, route, url.Values{"NOTE": {customer}})
					for _, want := range []string{"rows-of-" + customer, "for " + customer} {
						if !strings.Contains(page, want) || strings.Contains(page, "rows-of-"+other) {
							t.Errorf("route %s: want %s only in:\n%s", route, want, page)
						}
					}
				}
			}
		})
	}

	// A label takes what a name can be. Only the route that reads it can refuse.
	t.Run("value that is no name", func(t *testing.T) {
		manifests = serveValueText("for ${NOTE}")
		server := project(textParam, "live.yaml")
		if form, _ := server.get(t, "/pages", url.Values{"NOTE": {"R+D"}}); form != "NOTE" {
			t.Errorf("/pages: form = %q, want NOTE", form)
		}
		if page := server.page(t, "/", url.Values{"NOTE": {"R+D"}}); !strings.Contains(page, "for R+D") {
			t.Errorf("/: missing the value in:\n%s", page)
		}
	})
}

// editServeFile replaces old by text in a file of the project.
func editServeFile(t *testing.T, workdir, name, old, text string) {
	t.Helper()
	path := filepath.Join(workdir, name)
	content, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(content), old) {
		t.Fatalf("%s has no %q (%v)", name, old, err)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(content), old, text)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestServeRoutes_UnknownConstraint has constraints on a label that no
// artefact has. Two documents of one name are an error of a layoutPages route
// only when its page uses the name. The artefact route keeps its error.
func TestServeRoutes_UnknownConstraint(t *testing.T) {
	// both returns two documents of one name for two customers.
	both := func(kind, name, spec string) string {
		return constrained(kind, name, "[labels.customer==a]", spec) + constrained(kind, name, "[labels.customer==b]", spec)
	}
	page := func(children string) string { return serveValueDoc("LayoutPage", "main", "  children:\n"+children) }
	rows := func(spec string) string { return serveValueDoc("DataSet", "rows", spec) }
	const (
		text  = "    - {kind: Text, spec: {value: shown}}\n"
		names = "SELECT 'a' AS region, 1 AS amount"
	)
	inline := "  type: inline\n  content: [{region: a, amount: 1}]"
	logo := both("Asset", "logo", "  type: image\n  mediaType: image/png\n  source: {remoteURL: 'https://example.com/logo.png'}")
	defaultStyle, defaultRules := both("ComponentStyle", "_default", "  content: {}"), both("RuleSet", "_default", "  content: {}")
	for _, tt := range []struct {
		name, entry, manifests string
		wantErr                string // of /pages, "" when the page renders
	}{
		{"unused", "main", page(text) + both("DataSet", "other", "  query: "+names) + both("DataSource", "raw", inline) + both("Text", "note", "  value: x") +
			both("LayoutPage", "cover", "  children:\n"+text) + both("Tree", "tree", "  nodes: []\n  edges: []") + both("ComponentStyle", "brand", "  content: {}"), ""},
		{"same name as something used", "main", page(rowsTable+text) + rows("  query: "+names) + both("Text", "rows", "  value: x") + both("DataSource", "region", inline), ""},
		{"child", "main", page(strings.Replace(text, "kind: Text,", "kind: Text, metadata: {name: x, constraints: [labels.customer==a]},", 1)), ""},
		{"child with a constraint that has no list", "main", page(strings.Replace(text, "kind: Text,", "kind: Text, metadata: {name: x, constraints: [mode in serve]},", 1)), ""},
		{"DataSet", "main", page(rowsTable+text) + both("DataSet", "rows", "  query: "+names), `DataSet "rows"`},
		{"one DataSet without constraints", "main", page(rowsTable+text) + rows("  query: "+names) + constrained("DataSet", "rows", "[labels.customer==b]", "  query: "+names), `DataSet "rows"`},
		{"DataSource", "main", page("    - kind: Table\n      spec: {dataset: $raw}\n"+text) + both("DataSource", "raw", inline), `DataSource "raw"`},
		{"DataSource of the DataSet", "main", page(rowsTable+text) + rows("  source: raw") + both("DataSource", "raw", inline), `DataSource "raw"`},
		{"DataSource in dependencies", "main", page(rowsTable+text) + rows("  dependencies: [raw]\n  query: SELECT * FROM query_table('raw')") + both("DataSource", "raw", inline), `DataSource "raw"`},
		{"DataSource in the query only", "main", page(rowsTable+text) + rows("  query: SELECT * FROM raw") + both("DataSource", "raw", inline), `DataSource "raw"`},
		{"ref", "main", page("    - {kind: Text, ref: note}\n") + both("Text", "note", "  value: x"), `Text "note"`},
		{"ref in a card", "main", page("    - kind: LayoutCard\n      spec: {children: [{kind: Text, ref: note}]}\n") + both("Text", "note", "  value: x"), `Text "note"`},
		{"ref in a grid", "main", page("    - kind: Grid\n      spec: {rowHeaders: [a], columnHeaders: [b], children: [{row: a, column: b, kind: Text, ref: note}]}\n") + both("Text", "note", "  value: x"), `Text "note"`},
		{"style", "main", page("    - {kind: Text, spec: {value: shown, selectedStyle: brand}}\n") + both("ComponentStyle", "brand", "  content: {}"), `ComponentStyle "brand"`},
		{"scaling group of the bars", "main", page("    - {kind: ChartStructure, spec: {dataset: rows, unitScaling: size}}\n") + rows("  query: "+names) + both("ScalingGroup", "size", "  value: 1"), `ScalingGroup "size"`},
		{"scaling group of the pins", "main", page("    - {kind: ChartStructure, spec: {dataset: rows, percentageScaling: size}}\n") + rows("  query: "+names) + both("ScalingGroup", "size", "  value: 1"), `ScalingGroup "size"`},
		{"scaling group of the bubbles", "main", page("    - {kind: ChartBubble, spec: {dataset: rows, x: ac1, y: ac2, size: {measure: ac3, group: size}}}\n") + rows("  query: "+names) + both("ScalingGroup", "size", "  value: 1"), `ScalingGroup "size"`},
		{"rule set", "main", page("    - {kind: Table, spec: {dataset: rows, ruleset: marks}}\n") + rows("  query: "+names) + both("RuleSet", "marks", "  content: {}"), `RuleSet "marks"`},
		{"style of the page", "main", page(text+"  selectedStyle: brand\n") + both("ComponentStyle", "brand", "  content: {}"), `ComponentStyle "brand"`},
		{"rule set of the page", "main", page(text+"  ruleset: marks\n") + both("RuleSet", "marks", "  content: {}"), `RuleSet "marks"`},
		{"default style", "main", page(text) + defaultStyle, `ComponentStyle "_default"`},
		{"default style below a style", "main", page("    - {kind: Text, spec: {value: shown, selectedStyle: brand}}\n  selectedStyle: brand\n") + serveValueDoc("ComponentStyle", "brand", "  content: {}") + defaultStyle, `ComponentStyle "_default"`},
		{"default rule set without a use", "main", page(text+"    - {kind: LayoutCard, spec: {titleBusinessUnit: x, children: [{kind: Text, spec: {value: shown}}]}}\n") + defaultRules, ""},
		{"default rule set of a table", "main", page(rowsTable+text) + rows("  query: "+names) + defaultRules, `RuleSet "_default"`},
		{"default rule set below a rule set", "main", page("    - {kind: Table, spec: {dataset: rows, ruleset: marks}}\n") + rows("  query: "+names) + serveValueDoc("RuleSet", "marks", "  content: {}") + defaultRules, `RuleSet "_default"`},
		{"default rule set of a chart", "main", page("    - {kind: ChartTime, spec: {dataset: rows}}\n") + rows("  query: "+names) + defaultRules, `RuleSet "_default"`},
		{"default rule set of a panel", "main", page("    - {kind: SmallMultiple, spec: {dataset: rows, panels: {by: region}, scale: none, unitScaling: 1, base: {kind: ChartStructure, spec: {}}}}\n") + rows("  query: "+names) + defaultRules, `RuleSet "_default"`},
		{"default rule set of the page title", "main", page(text+"  titleScenarios: [ac1]\n") + defaultRules, `RuleSet "_default"`},
		{"default rule set of a card title", "main", page("    - {kind: LayoutCard, spec: {titleVariances: [dpp1_ac1_neutral], children: [{kind: Text, spec: {value: shown}}]}}\n") + defaultRules, `RuleSet "_default"`},
		{"asset without a use", "main", page(text+"  messageText: logo\n") + logo, ""},
		{"asset of an image", "main", page("    - {kind: Image, spec: {source: logo}}\n") + logo, `Asset "logo"`},
		{"asset of an image with a prefix", "main", page("    - {kind: Image, spec: {source: 'asset:logo'}}\n") + logo, `Asset "logo"`},
		{"asset in a text", "main", page("    - {kind: Text, spec: {value: 'shown ![](asset:logo)'}}\n") + logo, `Asset "logo"`},
		{"asset of the message", "main", page(text+"  messageImage: logo\n") + logo, `Asset "logo"`},
		{"asset in the message text", "main", page(text+"  messageText: '![](asset:logo)'\n") + logo, `Asset "logo"`},
		{"asset in the page title", "main", page(text+"  titleBusinessUnit: '![](asset:logo)'\n") + logo, `Asset "logo"`},
		{"asset of a card title", "main", page("    - {kind: LayoutCard, spec: {titleImage: logo, children: [{kind: Text, spec: {value: shown}}]}}\n") + logo, `Asset "logo"`},
		{"asset in a card title", "main", page("    - {kind: LayoutCard, spec: {titleBusinessUnit: '![](asset:logo)', children: [{kind: Text, spec: {value: shown}}]}}\n") + logo, `Asset "logo"`},
		{"page by name", "cover", both("LayoutPage", "cover", "  children:\n"+text), `LayoutPage "cover"`},
		{"page by pattern", `"cov*"`, both("LayoutPage", "cover", "  children:\n"+text), `LayoutPage "cover"`},
		{"every page", `"*"`, both("LayoutPage", "cover", "  children:\n"+text), `LayoutPage "cover"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := newServeTestServer(t, writeServeValueProject(t, "[]", tt.entry, tt.manifests))
			err := server.routeError("/pages")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("/pages: %v", err)
				}
				if got := server.page(t, "/pages", nil); !strings.Contains(got, "shown") {
					t.Errorf("missing the text in:\n%s", got)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), "main.yaml #") {
				t.Errorf("/pages: error = %v, want one with %s and the files", err, tt.wantErr)
			}
			if err := server.routeError("/"); err == nil {
				t.Error("the artefact route must keep its error")
			}
		})
	}
}

// TestServeRoutes_DoubleName has two documents of one name that nothing keeps
// apart. Both kinds of route refuse them, also when no page uses them.
func TestServeRoutes_DoubleName(t *testing.T) {
	other := func(constraints string) string {
		return constrained("DataSet", "other", constraints, "  query: SELECT 1 AS amount")
	}
	server := newServeTestServer(t, writeServeValueProject(t, "[]", "main",
		serveValueText("shown")+other("[mode==serve]")+other("[mode!=build]")))
	for _, route := range serveValueRoutes {
		if err := server.routeError(route); err == nil || !strings.Contains(err.Error(), `duplicate DataSet name "other"`) {
			t.Errorf("route %s: error = %v, want a duplicate DataSet name", route, err)
		}
	}
}

// TestServeRoutes_SelectOptionsUseConstraints has two DataSets of one name
// behind a select. The options are those of the DataSet for serve.
func TestServeRoutes_SelectOptionsUseConstraints(t *testing.T) {
	unsetServeValueEnv(t)
	const params = `[{name: NOTE, type: select, default: "x", options: {dataset: cities, valueColumn: id}}, {name: N, type: number, default: "1"}]`
	cities := func(constraint, id string) string {
		return constrained("DataSet", "cities", "["+constraint+"]", "  query: SELECT '"+id+"' AS id")
	}
	answers := []struct {
		name  string
		query url.Values
	}{
		{"first render", nil},
		{"cached page", nil},
		{"form", url.Values{"N": {"abc"}}},
	}
	for name, manifests := range map[string]string{
		"serve first": cities("mode==serve", "for-serve") + cities("mode==build", "for-build"),
		"build first": cities("mode==build", "for-build") + cities("mode==serve", "for-serve"),
	} {
		t.Run(name, func(t *testing.T) {
			server := newServeTestServer(t, writeServeValueProject(t, params, "main", serveValueText("shown")+manifests))
			for _, route := range serveValueRoutes {
				for _, answer := range answers {
					body := server.body(t, route, answer.query)
					if !strings.Contains(body, `"value":"for-serve"`) || strings.Contains(body, "for-build") {
						t.Errorf("route %s, %s: want the option for-serve only", route, answer.name)
					}
				}
			}
		})
	}

	// No page uses the DataSet, so only the options fail.
	t.Run("label that the app does not have", func(t *testing.T) {
		server := newServeTestServer(t, writeServeValueProject(t, params, "main", serveValueText("shown")+cities("labels.customer==a", "of-a")+cities("labels.customer==b", "of-b")))
		for _, answer := range answers {
			body := server.body(t, "/pages", answer.query)
			if !strings.Contains(body, `"optionsFailed":true`) || strings.Contains(body, "of-a") || strings.Contains(body, "of-b") {
				t.Errorf("%s: want failed options", answer.name)
			}
		}
		if body := server.body(t, "/", url.Values{"N": {"abc"}}); !strings.Contains(body, `"optionsFailed":true`) {
			t.Error("form of the artefact route: want failed options")
		}
	})
}

// body requests a route and returns the whole answer.
func (s *serveTestServer) body(t *testing.T, path string, query url.Values) string {
	t.Helper()
	body, _, err := s.routes[path](httpserver.WithRequestInfo(context.Background(), httpserver.RequestInfo{Path: path, RawQuery: query.Encode(), Query: query}))
	if err != nil {
		t.Fatalf("request %s %v: %v", path, query, err)
	}
	return string(body)
}

// TestCollectServeAssets_Constraints has an Asset of one name for build and
// one for serve. The server must hand out the file of the page.
func TestCollectServeAssets_Constraints(t *testing.T) {
	logo := func(mode string) string {
		return constrained("Asset", "logo", "[mode=="+mode+"]", "  type: image\n  mediaType: image/svg+xml\n  source: {localPath: ./"+mode+".svg}")
	}
	other := constrained("LayoutPage", "other", "[labels.customer==a]", "  children: [{kind: Text, ref: note}]") +
		constrained("Text", "note", "[labels.customer==a]", "  value: a") + constrained("Text", "note", "[labels.customer==b]", "  value: b")
	for _, manifests := range []string{logo("serve") + logo("build"), logo("build") + logo("serve")} {
		workdir := writeServeValueProject(t, "[]", "main", serveValueText(`"![](asset:logo)"`)+manifests+other)
		for _, mode := range []string{"serve", "build"} {
			if err := os.WriteFile(filepath.Join(workdir, mode+".svg"), []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		editServeFile(t, workdir, "live.yaml", "    /:\n      artefact: report\n", "    /:\n      layoutPages: [main]\n")

		files := serveAssetFiles(t, workdir)
		if len(files) == 0 || slices.Contains(files, "build.svg") {
			t.Errorf("assets = %v, want serve.svg only", files)
		}
	}
}

// serveAssetFiles returns the names of the files that serve hands out.
func serveAssetFiles(t *testing.T, workdir string) []string {
	t.Helper()
	ctx := context.Background()
	docs, err := config.LoadDirWithOptions(ctx, workdir, config.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	live, err := config.CollectLiveArtefacts(docs)
	if err != nil {
		t.Fatal(err)
	}
	reports, err := config.CollectArtefacts(docs)
	if err != nil {
		t.Fatal(err)
	}
	artefacts := map[string]config.Artifact{}
	for _, report := range reports {
		artefacts[report.Document.Name] = report
	}
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Fatal(err)
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	assets := collectServeAssets(ctx, logx.Nop(), live[0], artefacts, workdir, docs, "v1.0.0", session, nil, nil, nil)
	files := make([]string, 0, len(assets))
	for _, asset := range assets {
		files = append(files, filepath.Base(asset.FilePath))
	}
	return files
}
