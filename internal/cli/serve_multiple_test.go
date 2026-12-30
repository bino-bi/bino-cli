package cli

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/pipeline"
)

// multipleParam is a select with multiple. more are fields in flow YAML.
func multipleParam(more string) string {
	return "[{name: NOTE, type: select, multiple: true, " + more + "options: {dataset: regions, valueColumn: region}}]"
}

const regionsDoc = "---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: regions\nspec:\n  dependencies: [sales]\n  query: SELECT region FROM sales\n"

// TestMultiple_Misplaced has a parameter with multiple in places that do not
// take a list. The start, lint and a request refuse each of them, a request
// with one value as well as one with two.
func TestMultiple_Misplaced(t *testing.T) {
	unsetServeValueEnv(t)
	const write, one = "write IN ('${NOTE}')", "takes one value only"
	page := func(children string) string { return serveValueDoc("LayoutPage", "main", "  children:\n"+children) }
	rows := serveValueDoc("DataSet", "rows", "  source: sales")
	table := func(fields string) string {
		return page("    - {kind: Table, spec: {dataset: rows, "+fields+"}}") + rows
	}
	filtered := func(params, filter string) string {
		return withParams(serveValueDoc("Table", "filtered", "  dataset: rows\n  filter: \""+filter+"\""), params)
	}
	throughRef := rows + page(`    - {kind: Table, ref: filtered, params: {RULE: "${NOTE}"}}`)

	const writeTitle, writeRule = "write IN ('${TITLE}')", "write IN ('${RULE}')"
	type misplaced struct{ name, entry, manifests, doc, path, hint string }
	sql := func(query string) misplaced {
		return misplaced{query, "main", serveValueQuery(query), `DataSet "rows"`, "spec.query", write}
	}
	where := func(condition string) misplaced { return sql("SELECT * FROM sales WHERE " + condition) }
	for _, tt := range []misplaced{
		{"PRQL", "main", serveValueTable("  prql: |-\n    from sales\n    filter region == '${NOTE}'"), `DataSet "rows"`, "spec.prql", one},
		{"query that sets a filter column", "main", serveValueQuery("SELECT region, '1=1' AS _spec_table_filter FROM sales WHERE region IN ('${NOTE}')"), `DataSet "rows"`, "spec.query", write},
		{"DataSet that no page uses", "main", serveValueText("x") + serveValueDoc("DataSet", "rows", "  query: SELECT 1 AS a WHERE '${NOTE}' = 'x'"), `DataSet "rows"`, "spec.query", write},
		{"inline DataSet", "main", page("    - {kind: Table, spec: {dataset: {query: \"SELECT 1 AS a WHERE '${NOTE}' = 'x'\"}}}"), `LayoutPage "main"`, "spec.children.0.spec.dataset.query", write},
		{"DataSource", "main", serveValueText("x") + serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./${NOTE}.csv"), `DataSource "raw"`, "spec.path", one},
		{"filter", "main", table(`filter: "region = '${NOTE}'"`), `LayoutPage "main"`, "spec.children.0.spec.filter", write},
		{"filter with a function", "main", table(`filter: "region IN (upper('${NOTE}'))"`), `LayoutPage "main"`, "spec.children.0.spec.filter", write},
		{"field that sets rows", "main", table(`thereof: "[{\"rowGroup\": \"${NOTE}\"}]"`), `LayoutPage "main"`, "spec.children.0.spec.thereof", one},
		{"number", "main", table("limit: ${NOTE:3}"), `LayoutPage "main"`, "spec.children.0.spec.limit", one},
		{"name of a DataSet", "main", rows + page("    - {kind: Table, spec: {dataset: \"${NOTE:rows}\"}}"), `LayoutPage "main"`, "spec.children.0.spec.dataset", one},

		{"page with a param of the name", "main", withParams(table(`filter: "region = '${NOTE}'"`), "[{name: NOTE}]"), `LayoutPage "main"`, "spec.children.0.spec.filter", write},
		{"page with params", `{page: main, params: {TITLE: "${NOTE}"}}`, withParams(table(`filter: "region = '${TITLE}'"`), "[{name: TITLE}]"), `LayoutPage "main"`, "spec.children.0.spec.filter", writeTitle},
		{"params with more text", `{page: main, params: {TITLE: "x-${NOTE}"}}`, withParams(table(`filter: "region IN ('${TITLE}')"`), "[{name: TITLE}]"), `LayoutPage "main"`, "spec.children.0.spec.filter", writeTitle},
		{"ref with params", "main", throughRef + filtered("[{name: RULE}]", "region = '${RULE}'"), `Table "filtered"`, "spec.filter", writeRule},
		{"default of a param", "main", rows + page("    - {kind: Table, ref: filtered}") + filtered(`[{name: RULE, default: "${NOTE}"}]`, "region = '${RULE}'"), `Table "filtered"`, "spec.filter", writeRule},
		{"document with params of its own", "main", rows + page("    - {kind: Table, ref: filtered}") + filtered("[{name: RULE, default: x}]", "region = '${NOTE}' OR region = '${RULE}'"), `Table "filtered"`, "spec.filter", write},

		where("region = '${NOTE}'"),
		where("region <> '${NOTE}'"),
		where("region LIKE '%${NOTE}%'"),
		where("region = '${NOTE}' || 'a'"),
		where("region IN (${NOTE:'x'})"),
		where(`region IN ("${NOTE}")`),
		where("region IN ('x${NOTE}')"),
		where("region IN ('${NOTE}${NOTE}')"),
		where("region IN ('${PRE}${NOTE}')"),
		where("region IN ('${NOTE}${PRE}')"),
		where("region IN ('x' || '${NOTE}')"),
		where("region IN ('${NOTE}' || 'x')"),
		where("region IN ('${NOTE}'::VARCHAR)"),
		where("region IN (coalesce('${NOTE}','z'))"),
		where("region IN (lower('${NOTE}'))"),
		where("region IN (('${NOTE}'))"),
		where("region IN ['${NOTE}']"),
		where("region IN ((SELECT '${NOTE}'))"),
		where("region IN (SELECT 'a', '${NOTE}')"),
		where("(region, amount) IN (('${NOTE}', 1))"),
		where("position('a' IN ('${NOTE}')) > 0"),
		where("t.in('${NOTE}')"),
		where("region = ANY(['${NOTE}'])"),
		sql("SELECT '${NOTE}' AS region, 1 AS amount"),
		sql("PIVOT sales ON region IN ('${NOTE}') USING sum(amount)"),
		sql("SELECT * FROM sales PIVOT (sum(amount) FOR region IN ('${NOTE}'))"),
		sql("SELECT * FROM sales UNPIVOT (v FOR k IN ('${NOTE}'))"),
		sql("SELECT COLUMNS(c -> c IN ('${NOTE}')) FROM sales"),
		sql("SELECT * FROM read_csv(['${NOTE}'])"),
		sql("SELECT * FROM query('SELECT * FROM sales WHERE region IN (''${NOTE}'')')"),
	} {
		t.Run(tt.name, func(t *testing.T) {
			routes := serveValueRoutes
			if tt.name == "page with a param of the name" {
				routes = []string{"/pages"} // a ReportArtefact does not give it the query parameter
			}
			workdir := writeServeValueProject(t, "[{name: PRE, optional: true}, "+multipleParam("optional: true, ")[1:], tt.entry, tt.manifests+regionsDoc)
			problem := "uses ${NOTE} in " + tt.path + ", "
			if _, param, ok := strings.Cut(strings.TrimSuffix(tt.hint, "')"), "'"); ok && param != "${NOTE}" {
				problem = "uses " + param + ", which has the values of ${NOTE}, in " + tt.path + ", "
			}
			err := startError(t, workdir)
			if err == nil {
				t.Fatal("the start has no error")
			}
			for _, route := range routes {
				if want := `route "` + route + `": ` + tt.doc + " ("; strings.Count(err.Error(), want) != 1 {
					t.Errorf("want one line with %s in:\n%v", want, err)
				}
			}
			if !strings.Contains(err.Error(), problem) || !strings.Contains(err.Error(), tt.hint) {
				t.Errorf("want %q and %q in:\n%v", problem, tt.hint, err)
			}

			if err := os.WriteFile(filepath.Join(workdir, "bino.toml"), []byte("report-id = \"t\"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			out, err := runLintCommand(t, workdir)
			if err != nil {
				t.Fatalf("lint: %v\n%s", err, out)
			}
			var found int
			for _, line := range strings.Split(out, "\n") {
				if strings.Contains(line, "[live-artefact-invalid]") && strings.Contains(line, tt.doc+" "+problem) && strings.Contains(line, tt.hint) && strings.Contains(line, tt.path) {
					found++
				}
			}
			if found != len(routes) {
				t.Errorf("lint has %d findings, want one for each route:\n%s", found, out)
			}

			server := newServeTestServer(t, workdir)
			for _, route := range routes {
				for _, values := range [][]string{{"Nord"}, {"Nord", "EU"}, {""}} {
					if form, page := server.get(t, route, url.Values{"NOTE": values}); form != "NOTE" {
						t.Errorf("route %s with %q: the form asks for %q, want NOTE:\n%s", route, values, form, page)
					}
				}
			}
		})
	}
}

// sales.csv of the test project has the regions O'Brien, Nord and EU.
func wantRegions(t *testing.T, page string, want ...string) {
	t.Helper()
	for _, region := range []string{"O'Brien", "Nord", "EU"} {
		if got := strings.Contains(page, `"region":"`+region+`"`); got != slices.Contains(want, region) {
			t.Errorf("region %s is there: %v, want the regions %q in:\n%s", region, got, want, page)
		}
	}
}

// TestServeRoutes_MultipleRows chooses values in the forms of an IN that are
// allowed, in all of them the DataSet has the rows of the chosen values.
func TestServeRoutes_MultipleRows(t *testing.T) {
	unsetServeValueEnv(t)
	for _, query := range []string{
		"SELECT * FROM sales WHERE region IN ('${NOTE}')",
		"SELECT * FROM sales WHERE region in('${NOTE}')",
		"SELECT * FROM sales WHERE region IN ( 'a', 'b', /* and */ '${NOTE}' , 'c')",
		"SELECT * FROM sales WHERE region IN ('${NOTE:x}')",
		"SELECT * FROM sales WHERE NOT region NOT IN ('${NOTE}')",
		"SELECT * FROM (PIVOT (SELECT * FROM sales WHERE region IN ('${NOTE}')) ON amount USING count(*) GROUP BY region)",
	} {
		server := newServeTestServer(t, writeServeValueProject(t, multipleParam("optional: true, "), "main", serveValueQuery(query)+regionsDoc))
		for _, route := range serveValueRoutes {
			for _, chosen := range [][]string{{"O'Brien", "EU"}, {"EU"}, {"EU", "Nord", "O'Brien"}} {
				wantRegions(t, server.page(t, route, url.Values{"NOTE": chosen}), chosen...)
			}
			wantRegions(t, server.page(t, route, url.Values{"NOTE": {""}}))
		}
	}
}

// TestServeRoutes_MultipleNothingChosen has the pattern that shows all rows
// when nothing is chosen, on a text, a number and a date.
func TestServeRoutes_MultipleNothingChosen(t *testing.T) {
	unsetServeValueEnv(t)
	for column, value := range map[string]string{"region": "Nord", "amount::VARCHAR": "2", "(DATE '2024-01-01' + amount::INTEGER)::VARCHAR": "2024-01-03"} {
		query := "SELECT * FROM sales WHERE ('' IN ('${NOTE}') OR " + column + " IN ('${NOTE}'))"
		server := newServeTestServer(t, writeServeValueProject(t, `[{name: NOTE, type: select, multiple: true, optional: true}]`, "main", serveValueQuery(query)))
		for _, route := range serveValueRoutes {
			wantRegions(t, server.page(t, route, nil), "O'Brien", "Nord", "EU")
			wantRegions(t, server.page(t, route, url.Values{"NOTE": {""}}), "O'Brien", "Nord", "EU")
			wantRegions(t, server.page(t, route, url.Values{"NOTE": {value}}), "Nord")
		}
	}
}

// TestServeRoutes_MultipleOptions chooses each option that the panel gets from a
// DataSet, for columns that are no text. The query and the DataSet of the
// options cast the column in the same way.
func TestServeRoutes_MultipleOptions(t *testing.T) {
	unsetServeValueEnv(t)
	option := regexp.MustCompile(`"value":"([^"]*)"`)
	for column, want := range map[string][]string{
		"(DATE '2024-01-01' + amount::INTEGER)":     {"2024-01-02", "2024-01-03", "2024-01-06"},
		"make_timestamp(2024, amount, 1, 8, 30, 0)": {"2024-01-01 08:30:00", "2024-02-01 08:30:00", "2024-05-01 08:30:00"},
		"amount::DECIMAL(10,2)":                     {"1.00", "2.00", "5.00"},
		"amount::DOUBLE":                            {"1.0", "2.0", "5.0"},
	} {
		manifests := serveValueQuery("SELECT * FROM sales WHERE ('' IN ('${NOTE}') OR "+column+"::VARCHAR IN ('${NOTE}'))") +
			serveValueDoc("DataSet", "regions", "  dependencies: [sales]\n  query: SELECT "+column+"::VARCHAR AS region FROM sales ORDER BY amount")
		server := newServeTestServer(t, writeServeValueProject(t, multipleParam("optional: true, "), "main", manifests))
		raw, _, err := server.routes["/"](t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var options []string
		for _, m := range option.FindAllSubmatch(raw, -1) {
			options = append(options, string(m[1]))
		}
		if !slices.Equal(options, want) {
			t.Fatalf("%s: options = %q, want %q", column, options, want)
		}
		for i, region := range []string{"O'Brien", "Nord", "EU"} {
			wantRegions(t, server.page(t, "/", url.Values{"NOTE": {options[i]}}), region)
		}
		wantRegions(t, server.page(t, "/", url.Values{"NOTE": options[1:]}), "Nord", "EU")
	}
}

// TestServeRoutes_MultipleDefault has a list of defaults, one of them with a
// quote. An empty value of a parameter that is not optional counts as not sent.
func TestServeRoutes_MultipleDefault(t *testing.T) {
	unsetServeValueEnv(t)
	manifests := strings.Replace(serveValueQuery("SELECT * FROM sales WHERE region IN ('${NOTE}')"), "dataset: rows", "dataset: rows\n        sumTitle: \"A=${NOTE};\"", 1) + regionsDoc
	workdir := writeServeValueProject(t, multipleParam(`default: ["O'Brien", EU], `), "main", manifests)
	if err := startError(t, workdir); err != nil {
		t.Fatal(err)
	}
	server := newServeTestServer(t, workdir)
	for _, route := range serveValueRoutes {
		for _, query := range []url.Values{nil, {"NOTE": {""}}, {"NOTE": {"O'Brien", "EU", "O'Brien"}}} {
			page := server.page(t, route, query)
			wantRegions(t, page, "O'Brien", "EU")
			if !strings.Contains(page, "A=EU, O'Brien;") {
				t.Errorf("route %s with %v: missing the values in the text:\n%s", route, query, page)
			}
		}
	}
}

// TestServeRoutes_MultiplePage gives the values to a page, by the name of its
// param and through an entry, and from there to a component.
func TestServeRoutes_MultiplePage(t *testing.T) {
	unsetServeValueEnv(t)
	const items = `[{name: NOTE, type: select, multiple: true, options: {items: [{value: Nord, label: North}, {value: "O'Brien", label: "The O'Briens"}, {value: EU}]}}]`
	rows := serveValueDoc("DataSet", "rows", "  source: sales")
	table := func(name string) string {
		return "  children:\n    - {kind: Table, spec: {dataset: rows, sumTitle: \"A=${" + name + "};\", filter: \"region IN ('${" + name + "}')\"}}\n" +
			"    - {kind: Table, ref: filtered, params: {RULE: \"${" + name + "}\"}}"
	}
	filtered := withParams(serveValueDoc("Table", "filtered", "  dataset: rows\n  filter: \"region NOT IN ('x', '${RULE}')\"\n  sumTitle: \"B=${RULE};\""), "[{name: RULE}]")
	for _, tt := range []struct {
		name, entry, page string
		routes            []string
	}{
		{"no params", "main", serveValueDoc("LayoutPage", "main", table("NOTE")), serveValueRoutes},
		{"by the name", "main", withParams(serveValueDoc("LayoutPage", "main", table("NOTE")), "[{name: NOTE}]"), []string{"/pages"}},
		{"by the name, with a default", "main", withParams(serveValueDoc("LayoutPage", "main", table("NOTE")), "[{name: NOTE, default: x}]"), []string{"/pages"}},
		{"with params", `{page: main, params: {TITLE: "${NOTE}"}}`, withParams(serveValueDoc("LayoutPage", "main", table("TITLE")), "[{name: TITLE}]"), serveValueRoutes},
		{"default of a param", "main", withParams(serveValueDoc("LayoutPage", "main", table("TITLE")), `[{name: TITLE, default: "${NOTE}"}]`), serveValueRoutes},
	} {
		t.Run(tt.name, func(t *testing.T) {
			workdir := writeServeValueProject(t, items, tt.entry, tt.page+filtered+rows)
			if err := startError(t, workdir); err != nil {
				t.Fatal(err)
			}
			server := newServeTestServer(t, workdir)
			for _, route := range tt.routes {
				got := server.page(t, route, url.Values{"NOTE": {"O'Brien", "Nord"}})
				for _, want := range []string{"region IN ('Nord','O''Brien')", "region NOT IN ('x', 'Nord','O''Brien')", "A=Nord, O'Brien;", "B=Nord, O'Brien;"} {
					if !strings.Contains(got, want) {
						t.Errorf("route %s: missing %s in:\n%s", route, want, got)
					}
				}
			}
		})
	}

	t.Run("label", func(t *testing.T) {
		page := withParams(serveValueText("A=${NOTE_LABEL}; B=${TITLE};"), "[{name: TITLE}]")
		server := newServeTestServer(t, writeServeValueProject(t, items, `{page: main, params: {TITLE: "${NOTE_LABEL}"}}`, page))
		for _, route := range serveValueRoutes {
			const north, all = "North, The O'Briens", "North, The O'Briens, EU"
			for want, values := range map[string][]string{north: {"O'Brien", "Nord"}, all: {"EU", "O'Brien", "Nord"}} {
				if got := server.page(t, route, url.Values{"NOTE": values}); !strings.Contains(got, "A="+want+"; B="+want+";") {
					t.Errorf("route %s: missing %s in:\n%s", route, want, got)
				}
			}
		}
	})
}

// TestServeRoutes_MultipleCache asks for the same choice in another order. It
// is the same page, another choice is not.
func TestServeRoutes_MultipleCache(t *testing.T) {
	unsetServeValueEnv(t)
	var renders int
	server := newServeTestServer(t, writeServeValueProject(t, `[{name: NOTE, type: select, multiple: true, optional: true}]`, "main",
		serveValueQuery("SELECT * FROM sales WHERE region IN ('${NOTE}')")), func(cfg *serveRouteConfig) {
		cfg.CacheTTL = time.Hour
		cfg.PostDatasetHook = func(context.Context, []pipeline.DatasetPayload) error { renders++; return nil }
	})
	for i, tt := range []struct {
		values []string
		want   int
	}{
		{[]string{"Nord", "EU"}, 1}, {[]string{"EU", "Nord"}, 1}, {[]string{"EU", "Nord", "EU", ""}, 1},
		{[]string{"EU"}, 2}, {[]string{"EU, Nord"}, 3}, {[]string{"EU,Nord"}, 4}, {[]string{""}, 5}, {nil, 6},
	} {
		server.page(t, "/", url.Values{"NOTE": tt.values})
		if renders != tt.want {
			t.Errorf("request %d with %q: %d renders, want %d", i, tt.values, renders, tt.want)
		}
	}
}

// TestServeRoutes_MultipleRefused has values that the parameter does not take.
// The form shows again, and the page does when they are taken away.
func TestServeRoutes_MultipleRefused(t *testing.T) {
	unsetServeValueEnv(t)
	server := newServeTestServer(t, writeServeValueProject(t, multipleParam("optional: true, "), "main",
		serveValueQuery("SELECT * FROM sales WHERE region IN ('${NOTE}')")+regionsDoc))
	many := make([]string, 201)
	for i := range many {
		many[i] = strconv.Itoa(i)
	}
	for _, route := range serveValueRoutes {
		for _, values := range [][]string{many, {"Nord", "a\x00b"}} {
			if form, _ := server.get(t, route, url.Values{"NOTE": values}); form != "NOTE" {
				t.Errorf("route %s with %d values: the form asks for %q, want NOTE", route, len(values), form)
			}
		}
		server.page(t, route, url.Values{"NOTE": many[1:]})
	}
}

// TestServeRoutes_MultipleFilter has values that the filter of a component does
// not take in an IN, from a parameter with multiple and from one without.
func TestServeRoutes_MultipleFilter(t *testing.T) {
	unsetServeValueEnv(t)
	params := "[{name: PRE, optional: true}, " + multipleParam("optional: true, ")[1:]
	server := newServeTestServer(t, writeServeValueProject(t, params, "main", regionsDoc+serveValueDoc("DataSet", "rows", "  source: sales")+
		serveValueDoc("LayoutPage", "main", "  children: [{kind: Table, spec: {dataset: rows, filter: \"region IN ('${NOTE}') OR region IN ('${PRE}')\"}}]")))
	for _, route := range serveValueRoutes {
		want := "region IN ('O''Brien','Smith, John') OR region IN ('Bolts,Nuts')"
		if got := server.page(t, route, url.Values{"NOTE": {"Smith, John", "O'Brien"}, "PRE": {"Bolts,Nuts"}}); !strings.Contains(got, want) {
			t.Errorf("route %s: missing %s in:\n%s", route, want, got)
		}
		for _, tt := range []struct{ name, value string }{{"NOTE", `19" Monitor`}, {"NOTE", "a\nb"}, {"NOTE", "Bolts,Nuts"}, {"PRE", `19" Monitor`}} {
			if form, _ := server.get(t, route, url.Values{tt.name: {tt.value}}); form != tt.name {
				t.Errorf("route %s with %q: the form asks for %q, want %s", route, tt.value, form, tt.name)
			}
		}
	}
}

// TestServeStart_MultipleDefault has a default with a backslash, which a query
// of DuckDB takes and a filter does not.
func TestServeStart_MultipleDefault(t *testing.T) {
	unsetServeValueEnv(t)
	param := `[{name: NOTE, type: select, multiple: true, default: ['a\b', EU]}]`
	if err := startError(t, writeServeValueProject(t, param, "main", serveValueQuery("SELECT * FROM sales WHERE region IN ('${NOTE}')"))); err != nil {
		t.Errorf("query: %v", err)
	}
	filter := serveValueDoc("LayoutPage", "main", "  children: [{kind: Table, spec: {dataset: rows, filter: \"region IN ('${NOTE}')\"}}]") + serveValueDoc("DataSet", "rows", "  source: sales")
	err := startError(t, writeServeValueProject(t, param, "main", filter))
	if err == nil || strings.Count(err.Error(), `LayoutPage "main" (`) != 2 || !strings.Contains(err.Error(), "uses ${NOTE} in spec.children.0.spec.filter, which does not take a character in its default") {
		t.Errorf("filter: error = %v", err)
	}
}

// TestServe_MultipleWithRequired has a required parameter next to a list. The
// start takes what the requests take.
func TestServe_MultipleWithRequired(t *testing.T) {
	unsetServeValueEnv(t)
	for _, tt := range []struct {
		param, condition string
		query            url.Values
		want             []string // regions, nil when the list is refused
	}{
		{"{name: N, type: number}", "amount IN (${N}, '${NOTE}')", url.Values{"N": {"2"}, "NOTE": {"5"}}, []string{"Nord", "EU"}},
		{"{name: N, type: number}", "amount IN (${N}, '${NOTE}')", url.Values{"N": {"-2"}, "NOTE": {"5"}}, []string{"EU"}},
		{"{name: N, type: number_range}", "amount IN (${N}, '${NOTE}')", url.Values{"N": {"2"}, "NOTE": {"5"}}, []string{"Nord", "EU"}},
		{"{name: N, type: select, options: {items: [{value: IN}, {value: NOT IN}]}}", "region ${N} ('${NOTE}')", url.Values{"N": {"NOT IN"}, "NOTE": {"EU"}}, []string{"O'Brien", "Nord"}},
		{`{name: N, type: select, options: {items: [{value: "O'Brien"}, {value: Nord}]}}`, "region = '${N}' AND amount IN ('${NOTE}')", url.Values{"N": {"O'Brien"}, "NOTE": {"1", "2"}}, []string{"O'Brien"}},
		{`{name: N, type: select, options: {items: [{value: "O'Brien"}]}}`, "region = '${N}' AND amount IN ('${NOTE}')", url.Values{"N": {"O'Brien"}, "NOTE": {"1", "2"}}, []string{"O'Brien"}},
		{"{name: N}", "region IN ('${N}', '${NOTE}')", url.Values{"N": {"Nord"}, "NOTE": {"EU"}}, []string{"Nord", "EU"}},
		{"{name: N}", "region IN ('${N}${NOTE}')", url.Values{"N": {"x"}, "NOTE": {"EU"}}, nil},
		{"{name: N, type: number}", "region IN ('a'${N}, '${NOTE}')", url.Values{"N": {"2"}, "NOTE": {"EU"}}, nil},
	} {
		workdir := writeServeValueProject(t, "["+tt.param+", "+multipleParam("")[1:], "main",
			serveValueQuery("SELECT * FROM sales WHERE "+tt.condition)+regionsDoc)
		if err := startError(t, workdir); (err == nil) != (tt.want != nil) {
			t.Errorf("%s: start error %v", tt.condition, err)
		}
		server := newServeTestServer(t, workdir)
		for _, route := range serveValueRoutes {
			if tt.want != nil {
				wantRegions(t, server.page(t, route, tt.query), tt.want...)
			} else if form, _ := server.get(t, route, tt.query); form != "NOTE" {
				t.Errorf("%s: the form asks for %q, want NOTE", tt.condition, form)
			}
		}
	}
}

// TestServeStart_MultipleLabel has the label of a parameter in a filter. Only a
// select with static items has one, for another the inline default counts.
func TestServeStart_MultipleLabel(t *testing.T) {
	unsetServeValueEnv(t)
	manifests := serveValueDoc("LayoutPage", "main", "  children: [{kind: Table, spec: {dataset: rows, filter: \"region = '${NOTE_LABEL:EU}'\"}}]") +
		serveValueDoc("DataSet", "rows", "  source: sales") + regionsDoc
	workdir := writeServeValueProject(t, multipleParam("optional: true, "), "main", manifests)
	if err := startError(t, workdir); err != nil {
		t.Errorf("options from a DataSet: %v", err)
	}
	if got := newServeTestServer(t, workdir).page(t, "/", url.Values{"NOTE": {"Nord", "EU"}}); !strings.Contains(got, "region = 'EU'") {
		t.Errorf("options from a DataSet: the page does not have the inline default:\n%s", got)
	}
	err := startError(t, writeServeValueProject(t, `[{name: NOTE, type: select, multiple: true, optional: true, options: {items: [{value: EU}]}}]`, "main", manifests))
	if err == nil || !strings.Contains(err.Error(), "uses ${NOTE_LABEL} in spec.children.0.spec.filter, write IN ('${NOTE_LABEL}')") {
		t.Errorf("static items: error = %v", err)
	}
}
