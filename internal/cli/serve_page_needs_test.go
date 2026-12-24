package cli

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeServeRoutes writes a project of manifests whose app has the given
// routes, YAML indented by four spaces.
func writeServeRoutes(t *testing.T, routes, manifests string) string {
	t.Helper()
	workdir := writeServeValueProject(t, "[]", "main", manifests)
	live := serveValueDoc("LiveReportArtefact", "dash", "  title: Dash\n  routes:\n"+routes)
	if err := os.WriteFile(filepath.Join(workdir, "live.yaml"), []byte(live), 0o644); err != nil {
		t.Fatal(err)
	}
	return workdir
}

// TestServeRoutes_BrokenDataSet has a DataSet that fails. Only the routes that
// use it are an error, wherever the page names it.
func TestServeRoutes_BrokenDataSet(t *testing.T) {
	const (
		broken = "{dataset: broken}"
		row    = "SELECT 'a' AS category, 1 AS ac1"
		chart  = "    - {kind: ChartStructure, spec: {dataset: named}}\n"
	)
	for _, tt := range []struct{ name, children, manifests string }{
		{"child", "    - {kind: Table, spec: " + broken + "}\n", ""},
		{"second in a list", "    - {kind: Text, spec: {value: x, dataset: [good, broken]}}\n", ""},
		{"ref", "    - {kind: Table, ref: table}\n", serveValueDoc("Table", "table", "  dataset: broken")},
		{"spec of a ref", "    - {kind: Table, ref: table, spec: " + broken + "}\n", serveValueDoc("Table", "table", "  dataset: good")},
		{"param of a ref", "    - {kind: Table, ref: table, params: {DS: broken}}\n",
			strings.Replace(serveValueDoc("Table", "table", "  dataset: ${DS}"), "  name: table\n", "  name: table\n  params: [{name: DS}]\n", 1)},
		{"card", "    - {kind: LayoutCard, spec: {children: [{kind: Table, spec: " + broken + "}]}}\n", ""},
		{"grid", "    - {kind: Grid, spec: {rowHeaders: [a], columnHeaders: [b], children: [{row: a, column: b, kind: Table, spec: " + broken + "}]}}\n", ""},
		{"tree", "    - {kind: Tree, spec: {nodes: [{id: a, kind: Table, spec: " + broken + "}], edges: []}}\n", ""},
		{"tree in a grid", "    - {kind: Grid, spec: {rowHeaders: [a], columnHeaders: [b], children: [{row: a, column: b, kind: Tree, ref: tree}]}}\n",
			serveValueDoc("Tree", "tree", "  nodes: [{id: a, kind: Label, spec: {value: x, dataset: broken}}]\n  edges: []")},
		{"small multiple", "    - {kind: SmallMultiple, spec: {dataset: broken, scale: 1, unitScaling: 1, base: {kind: Table, spec: {}}, panels: {by: category}}}\n", ""},
		{"panel", "    - {kind: SmallMultiple, spec: {dataset: good, scale: 1, unitScaling: 1, base: {kind: Table, spec: {}}, panels: {items: [{label: x, dataset: broken}]}}}\n", ""},
		{"base of a small multiple", "    - {kind: SmallMultiple, spec: {dataset: good, scale: 1, unitScaling: 1, base: {kind: ChartStructure, ref: chart}, panels: {by: category}}}\n",
			serveValueDoc("ChartStructure", "chart", "  dataset: good\n  sumDataset: broken")},
		{"name made of a panel", "    - {kind: SmallMultiple, spec: {dataset: named, scale: 1, unitScaling: 1, base: {kind: ChartStructure, spec: {sumDataset: \"${panel.label}\"}}, panels: {by: category}}}\n",
			serveValueDoc("DataSet", "named", "  query: SELECT 'broken' AS category, 1 AS ac1")},
		{"sumDataset", "    - {kind: ChartStructure, spec: {dataset: good, sumDataset: broken}}\n", ""},
		{"totals", "    - {kind: ChartTime, spec: {dataset: good, unitScaling: 1, totals: {dataset: broken}}}\n", ""},
		{"DataSet of a $name", "    - {kind: Table, spec: {dataset: $broken}}\n", ""},
		{"_spec_ column", chart, serveValueDoc("DataSet", "named", "  query: "+row+", 'broken' AS _spec_chartstructure_sumDataset")},
		{"constants", chart, serveValueDoc("DataSet", "named", "  query: "+row+"\n  constants: {spec: {chartstructure: {sumDataset: broken}}}")},
		{"inline DataSet", "    - {kind: Table, spec: {dataset: {query: SELECT * FROM missing}}}\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			manifests := serveValueDoc("DataSet", "good", "  query: "+row) +
				serveValueDoc("DataSet", "broken", "  query: SELECT * FROM missing") +
				serveValueDoc("LayoutPage", "main", "  children:\n    - {kind: Table, spec: {dataset: good}}") +
				serveValueDoc("LayoutPage", "bad", "  children:\n"+tt.children) +
				serveValueDoc("ReportArtefact", "bad-report", "  filename: bad.pdf\n  title: Bad\n  layoutPages: [bad]") + tt.manifests
			server := newServeTestServer(t, writeServeRoutes(t, "    /: {artefact: report}\n    /pages: {layoutPages: [main]}\n"+
				"    /bad: {artefact: bad-report}\n    /bad-pages: {layoutPages: [bad]}\n", manifests))
			for _, route := range serveValueRoutes {
				if err := server.routeError(route); err != nil {
					t.Errorf("route %s does not use the DataSet: %v", route, err)
				}
			}
			for _, route := range []string{"/bad", "/bad-pages"} {
				if err := server.routeError(route); err == nil || !strings.Contains(err.Error(), "missing") {
					t.Errorf("route %s uses the DataSet: error = %v", route, err)
				}
			}
		})
	}
}

// TestServeRoutes_UndeclaredDataSource reads a file whose path takes a
// parameter, with DataSets that do not list the DataSource. Each request must
// get the rows of its own file: in the page, in a DataSet that only a _spec_
// column names, and in the options of a select.
func TestServeRoutes_UndeclaredDataSource(t *testing.T) {
	unsetServeValueEnv(t)
	const params = `queryParams: [{name: REGION, default: EU}, {name: CITY, type: select, optional: true, options: {dataset: cities, valueColumn: category}}]`
	workdir := writeServeRoutes(t, "    /: {artefact: report, "+params+"}\n    /pages: {layoutPages: [main], "+params+"}\n",
		serveValueDoc("DataSource", "regional", "  type: csv\n  path: ./${REGION}.csv")+
			serveValueDoc("DataSet", "rows", "  query: SELECT category, ac1, 'sums' AS _spec_chartstructure_sumDataset FROM regional")+
			serveValueDoc("DataSet", "sums", "  query: SELECT 'sum of ' || category AS category, ac1 FROM regional")+
			serveValueDoc("DataSet", "cities", "  query: SELECT 'option ' || category AS category FROM regional")+
			serveValueDoc("LayoutPage", "main", "  children:\n    - {kind: ChartStructure, spec: {dataset: rows}}"))
	for name, city := range map[string]string{"EU": "Berlin", "US": "Boston"} {
		if err := os.WriteFile(filepath.Join(workdir, name+".csv"), []byte("category,ac1\n"+city+",1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	server := newServeTestServer(t, workdir)
	for _, route := range serveValueRoutes {
		for _, tt := range []struct{ region, own, other string }{{"EU", "Berlin", "Boston"}, {"US", "Boston", "Berlin"}} {
			query := url.Values{"REGION": {tt.region}}
			page := server.page(t, route, query)
			for _, want := range []string{`"category":"` + tt.own + `"`, `"category":"sum of ` + tt.own + `"`} {
				if !strings.Contains(page, want) {
					t.Errorf("route %s, %s: missing %s in:\n%s", route, tt.region, want, page)
				}
			}
			body := server.body(t, route, query)
			if !strings.Contains(body, `"value":"option `+tt.own) {
				t.Errorf("route %s, %s: missing the option of %s", route, tt.region, tt.own)
			}
			if strings.Contains(page+body, tt.other) {
				t.Errorf("route %s, %s: has rows of the other region", route, tt.region)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(workdir, ".bino", "cache", "datasets")); !os.IsNotExist(err) {
		t.Errorf("the DataSet cache is in use: %v", err)
	}
}

// TestServeRoutes_BrokenGateway has a gateway DataSource that is not set up.
// Only the route that reads it is an error. The other pages and the options of
// their select do not need it.
func TestServeRoutes_BrokenGateway(t *testing.T) {
	t.Setenv("BINO_DATA_URL", "")
	const (
		gateway = "type: gateway, gateway: nowhere, query: SELECT 1"
		bound   = "    - {kind: Table, spec: {dataset: $orders}}\n"
		options = ", queryParams: [{name: CATEGORY, type: select, optional: true, options: {dataset: good, valueColumn: category}}]}\n"
	)
	orders := "---\napiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: {name: orders}\nspec: {" + gateway + "}\n"
	for _, tt := range []struct{ name, children, manifests, main string }{
		{"child", bound, orders, ""},
		{"name in a text of the other page", bound, orders, "    - {kind: Text, spec: {value: Our orders of 2025}}\n"},
		{"ref", "    - {kind: Table, ref: table}\n", orders + serveValueDoc("Table", "table", "  dataset: $orders"), ""},
		{"DataSet", "    - {kind: Table, spec: {dataset: other}}\n", orders + serveValueDoc("DataSet", "other", "  query: SELECT * FROM orders"), ""},
		{"inline source", "    - {kind: Table, spec: {dataset: other}}\n", serveValueDoc("DataSet", "other", "  source: {"+gateway+"}"), ""},
		{"inline DataSet", "    - {kind: Table, spec: {dataset: {source: {" + gateway + "}}}}\n", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := newServeTestServer(t, writeServeRoutes(t, "    /: {artefact: report"+options+"    /pages: {layoutPages: [main]"+options+"    /bad: {layoutPages: [bad]}\n",
				serveValueDoc("DataSet", "good", "  query: SELECT 'a' AS category, 1 AS ac1")+
					serveValueDoc("LayoutPage", "main", "  children:\n    - {kind: Table, spec: {dataset: good}}\n"+tt.main)+
					serveValueDoc("LayoutPage", "bad", "  children:\n"+tt.children)+tt.manifests))
			for _, route := range serveValueRoutes {
				if err := server.routeError(route); err != nil {
					t.Errorf("route %s does not read the gateway: %v", route, err)
				} else if got := server.body(t, route, nil); !strings.Contains(got, `"value":"a"`) {
					t.Errorf("route %s: missing the option", route)
				}
			}
			if err := server.routeError("/bad"); err == nil || !strings.Contains(err.Error(), "nowhere") {
				t.Errorf("the route that reads the gateway: error = %v", err)
			}
		})
	}
}
