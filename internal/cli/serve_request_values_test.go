package cli

import (
	"context"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"bino.bi/bino/internal/hooks"
	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

// serveTestServer answers requests to the routes of the LiveReportArtefact
// "dash" of a project.
type serveTestServer struct {
	routes map[string]httpserver.ContentFunc
	setup  *serveRouteSetup
	visits sync.WaitGroup // see visit
}

func newServeTestServer(t *testing.T, workdir string, edits ...func(*serveRouteConfig)) *serveTestServer {
	t.Helper()
	ctx := context.Background()
	docs, err := config.LoadDirWithOptions(ctx, workdir, config.LoadOptions{})
	if err != nil {
		t.Fatalf("load docs: %v", err)
	}
	liveArtefacts, err := config.CollectLiveArtefacts(docs)
	if err != nil {
		t.Fatalf("collect live artefacts: %v", err)
	}
	live := config.FindLiveArtefact(liveArtefacts, "dash")
	if live == nil {
		t.Fatal("live artefact dash not found")
	}
	artefacts, err := config.CollectArtefacts(docs)
	if err != nil {
		t.Fatalf("collect artefacts: %v", err)
	}
	if err := validateLiveArtefact(*live, artefacts, docs); err != nil {
		t.Fatalf("serve does not start: %v", err)
	}
	artefactMap := make(map[string]config.Artifact, len(artefacts))
	for _, a := range artefacts {
		artefactMap[a.Document.Name] = a
	}

	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Fatalf("duckdb options: %v", err)
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		t.Fatalf("open duckdb session: %v", err)
	}
	t.Cleanup(func() { session.Close() })

	logger := logx.Nop()
	cfg := serveRouteConfig{
		LiveArtefact:  *live,
		ArtefactMap:   artefactMap,
		HookRunner:    hooks.NewRunner(hooks.Resolve(nil, nil, logger), logger, workdir),
		HookEnv:       hooks.HookEnv{Mode: "serve", Workdir: workdir},
		Logger:        logger,
		Workdir:       workdir,
		BaseDocs:      docs,
		EngineVersion: "v1.0.0",
		Session:       session,
		CacheTTL:      defaultServeCacheTTL,
	}
	for _, edit := range edits {
		edit(&cfg)
	}
	setup, err := setupServeRoutes(cfg)
	if err != nil {
		t.Fatalf("setup serve routes: %v", err)
	}
	return &serveTestServer{routes: setup.RouteMap, setup: setup}
}

var (
	serveMissingParamsRe = regexp.MustCompile(`"missingParams":\[([^\]]*)\]`)
	serveAnyDatasetRe    = regexp.MustCompile(`<bn-data(?:set|source)[^>]*>([^<]*)</bn-data(?:set|source)>`)
)

// get requests a route. form lists the params that the parameter form asks
// for, and is empty when the page renders. page is the content of the page as
// the browser reads it, with the rows of its data at the end.
func (s *serveTestServer) get(t *testing.T, path string, query url.Values) (form, page string) {
	t.Helper()
	route := s.routes[path]
	if route == nil {
		t.Fatalf("route %s not registered", path)
	}
	raw, _, err := route(httpserver.WithRequestInfo(context.Background(), httpserver.RequestInfo{
		Path:     path,
		RawQuery: query.Encode(),
		Query:    query,
	}))
	if err != nil {
		t.Fatalf("request %s %v: %v", path, query, err)
	}
	missing := serveMissingParamsRe.FindStringSubmatch(string(raw))
	if missing == nil {
		t.Fatalf("request %s %v: response has no missingParams", path, query)
	}
	contextHTML, err := decodeServeContext(string(raw))
	if err != nil {
		t.Fatalf("request %s %v: %v", path, query, err)
	}
	if missing[1] != "" && contextHTML != "" {
		t.Errorf("request %s %v: the parameter form has report content:\n%s", path, query, contextHTML)
	}
	page = html.UnescapeString(contextHTML)
	for _, m := range serveAnyDatasetRe.FindAllStringSubmatch(contextHTML, -1) {
		rows, err := decodeServeInlinePayload(m[1])
		if err != nil {
			t.Fatalf("request %s %v: %v", path, query, err)
		}
		page += "\n" + rows
	}
	return strings.ReplaceAll(missing[1], `"`, ""), page
}

// page requests a route that must render.
func (s *serveTestServer) page(t *testing.T, path string, query url.Values) string {
	t.Helper()
	form, page := s.get(t, path, query)
	if form != "" {
		t.Fatalf("request %s %v: got the parameter form for %s", path, query, form)
	}
	return page
}

// serveValueRoutes are the routes of writeServeValueProject.
var serveValueRoutes = []string{"/", "/pages"}

// writeServeValueProject writes a project whose two routes show the same
// layoutPages entry, one through a ReportArtefact and one directly. queryParams
// and entry are YAML in one line, manifests are the documents of the case.
func writeServeValueProject(t *testing.T, queryParams, entry, manifests string) string {
	t.Helper()
	workdir := t.TempDir()
	for name, content := range map[string]string{
		"main.yaml": manifests,
		"sales.csv": "region,amount\nO'Brien,1\nNord,2\nEU,5\n",
		"nord.csv":  "region,amount\nNORDFILE,7\n",
		"data.yaml": `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales
spec:
  type: csv
  path: ./sales.csv
`,
		"report.yaml": `apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata:
  name: report
spec:
  filename: report.pdf
  title: Report
  language: en
  layoutPages: [` + entry + `]
`,
		"live.yaml": `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata:
  name: dash
spec:
  title: Dash
  language: en
  routes:
    /:
      artefact: report
      queryParams: ` + queryParams + `
    /pages:
      layoutPages: [` + entry + `]
      queryParams: ` + queryParams + `
`,
	} {
		if err := os.WriteFile(filepath.Join(workdir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return workdir
}

// serveValueDoc returns a document. spec is indented by two spaces.
func serveValueDoc(kind, name, spec string) string {
	return "---\napiVersion: bino.bi/v1alpha1\nkind: " + kind + "\nmetadata:\n  name: " + name + "\nspec:\n" + spec + "\n"
}

// serveValueText is a page with one Text of the given value, a YAML scalar.
func serveValueText(value string) string {
	return serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Text\n      spec:\n        value: "+value)
}

// serveValueTable is a page with a Table on the DataSet rows with the given spec.
func serveValueTable(datasetSpec string) string {
	return serveValueDoc("DataSet", "rows", datasetSpec) +
		serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Table\n      spec:\n        dataset: rows")
}

// serveValueQuery is serveValueTable for a DataSet with a query.
func serveValueQuery(query string) string {
	return serveValueTable("  dependencies: [sales]\n  query: |-\n    " + query)
}

const (
	textParam   = `[{name: NOTE, default: "x"}]`
	numberParam = `[{name: NOTE, type: number, default: "0"}]`
)

// TestServeRoutes_RequestValueIsText sends values that read like YAML, SQL or
// a variable reference. The page shows them as they are.
func TestServeRoutes_RequestValueIsText(t *testing.T) {
	unsetServeValueEnv(t)
	t.Setenv("BINO_TEST_SERVER_VALUE", "from-server")
	const reference, bracket = "${BINO_TEST_SERVER_VALUE}", "{BINO_TEST_SERVER_VALUE}"

	// The sumTitle of a Table is plain text, the value of a Text is Markdown.
	rows := serveValueDoc("DataSet", "rows", "  source: sales")
	page := rows + serveValueDoc("LayoutPage", "main", "  children:")
	pageWithParam := rows + "---\napiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata:\n  name: main\n  params:\n    - {name: TITLE, default: \"${NOTE}\"}\nspec:\n  children:\n"
	table := "---\napiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata:\n  name: note\n  params:\n    - {name: MSG, default: \"none\"}\nspec:\n  dataset: rows\n  sumTitle: \"A=${MSG}; B=$${MSG};\"\n"
	inline := func(name string) string {
		return "    - kind: Table\n      spec: {dataset: rows, sumTitle: \"A=${" + name + "}; B=$${" + name + "};\"}\n"
	}
	throughRef := func(name string) string {
		return "    - kind: Table\n      ref: note\n      params: {MSG: \"${" + name + "}\"}\n"
	}
	oneLine := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	tests := []struct {
		name, entry, manifests string
	}{
		{"component", "main", page + inline("NOTE")},
		{"page with params", "main", pageWithParam + inline("TITLE")},
		{"ref with params", "main", page + throughRef("NOTE") + table},
		{"page and ref with params", "main", pageWithParam + throughRef("TITLE") + table},
		{"entry with params", `{page: main, params: {TITLE: "${NOTE}"}}`, pageWithParam + inline("TITLE")},
		{"entry, page and ref with params", `{page: main, params: {TITLE: "${NOTE}"}}`, pageWithParam + throughRef("TITLE") + table},
	}
	values := []string{
		reference, bracket, "$", "\\" + reference, "O'Brien", `a "b" \c`, "100% #1: [x] {y}", "- a\n- b",
		"a\"\n---\napiVersion: bino.bi/v1alpha1\nkind: Text\nmetadata:\n  name: second\nspec:\n  value: \"b",
		"a'\u2028---\u2028kind: Text",
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newServeTestServer(t, writeServeValueProject(t, textParam, tt.entry, tt.manifests))
			for _, route := range serveValueRoutes {
				for _, value := range values {
					// The page indents the lines of a value.
					got := oneLine(server.page(t, route, url.Values{"NOTE": {value}}))
					if want := oneLine("A=" + value + "; B=$" + value + ";"); !strings.Contains(got, want) {
						t.Errorf("route %s: missing %q in:\n%s", route, want, got)
					}
					if n := strings.Count(got, "data-bino-kind="); n != 1 {
						t.Errorf("route %s, value %q: %d components, want 1", route, value, n)
					}
				}
				if got := server.page(t, route, nil); !strings.Contains(got, "A=x; B=$x;") {
					t.Errorf("route %s: missing the default in:\n%s", route, got)
				}
			}
		})
	}
}

// unsetServeValueEnv removes the variables that the cases use as names.
func unsetServeValueEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{"NOTE", "NOTE_max", "NOTE_LABEL", "TITLE", "MSG", "RULE"} {
		t.Setenv(name, "") // restores the caller's value after the test
		os.Unsetenv(name)
	}
}

// TestServeRoutes_RequestValuePlaces sends values to the places of a manifest
// that do more than show text.
func TestServeRoutes_RequestValuePlaces(t *testing.T) {
	unsetServeValueEnv(t)
	filterRef := serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Table\n      ref: filtered\n      params: {RULE: \"${NOTE}\"}") +
		serveValueDoc("DataSet", "rows", "  source: sales") +
		"---\napiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata:\n  name: filtered\n  params:\n    - {name: RULE}\nspec:\n  dataset: rows\n  filter: \"region = '${RULE}'\"\n"
	selectParam := func(options string) string {
		return `[{name: NOTE, type: select, default: "region", options: {` + options + `}}]`
	}
	// table is a page with a Table on the DataSet rows and more fields.
	table := func(dataset, fields string) string {
		return serveValueDoc("DataSet", "rows", dataset) +
			serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Table\n      spec:\n        dataset: rows\n        "+fields)
	}
	chart := func(kind, fields string) string {
		return serveValueDoc("DataSet", "rows", "  source: sales") +
			serveValueDoc("LayoutPage", "main", "  children:\n    - kind: "+kind+"\n      spec: {dataset: rows, "+fields+"}")
	}
	panels := func(dataset, base string) string {
		return serveValueDoc("DataSet", "rows", dataset) +
			serveValueDoc("LayoutPage", "main", "  children:\n    - kind: SmallMultiple\n      spec:\n        dataset: rows\n        scale: none\n        unitScaling: 1\n        panels: {by: rowGroup}\n        base: {kind: Table, spec: "+base+"}")
	}
	// items is a page with a SmallMultiple with one panel that takes the value as its label.
	items := func(fields string) string {
		return serveValueDoc("DataSet", "rows", "  source: sales") +
			serveValueDoc("LayoutPage", "main", "  children:\n    - kind: SmallMultiple\n      spec:\n        dataset: rows\n        scale: none\n        unitScaling: 1\n        "+fields)
	}
	const (
		badNumber  = "1 OR 1=1"
		labelItem  = `panels: {items: [{label: "${NOTE}", filter: "amount > 0"}]}`
		labelTable = labelItem + "\n        base: {kind: Table, spec: "
		labelImage = labelItem + "\n        base: {kind: Table, spec: {}}\n        card: {titleImage: \"${panel.value}\"}"
	)
	labelParam := items(`panels: {param: MIN, items: [{label: "${NOTE}", filter: "amount > 0"}]}`+"\n        base: {kind: Table, ref: filtered}") +
		"---\napiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata:\n  name: filtered\n  params:\n    - {name: MIN}\nspec:\n  dataset: rows\n  filter: \"amount > ${MIN}\"\n"
	tests := []struct {
		name, params, manifests string
		value                   string
		want, notWant           string // on the page; the parameter form when both are empty
	}{
		{"filter through params", textParam, filterRef, "O'Brien", `region = 'O''Brien'`, ""},
		{"filter through params, backslash", textParam, filterRef, `a\'`, "", ""},
		{"string", textParam, serveValueQuery("SELECT * FROM sales WHERE region = '${NOTE}'"), "O'Brien", "O'Brien", "Nord"},
		{"no quotes, number", textParam, serveValueQuery("SELECT * FROM sales WHERE amount = ${NOTE}"), "5", "EU", "Nord"},
		{"no quotes, text", textParam, serveValueQuery("SELECT * FROM sales WHERE amount = ${NOTE}"), badNumber, "", ""},
		{"minus before a negative number", numberParam, serveValueQuery("SELECT 20 -${NOTE} AS amount"), "-1", "21", ""},
		{"minus before a negative number in query()", numberParam, serveValueQuery("SELECT * FROM query('SELECT 20 -${NOTE} AS amount')"), "-1", "21", ""},
		{"no quotes, empty", textParam, serveValueQuery("SELECT * FROM sales LIMIT ${NOTE}"), "", "", ""},
		{"string next to a column with execute in its name", textParam, serveValueQuery("SELECT region, 1 AS executed_at FROM sales WHERE region = '${NOTE}'"), "EU", `"region":"EU"`, "Nord"},
		{"column that sets a filter", textParam, serveValueQuery("SELECT *, 'region = ''${NOTE}''' AS _spec_table_filter FROM sales"), "O'Brien", "", ""},
		{"filter with a quoted name", textParam, table("  source: sales", "filter: \"[net-sales] > 0 AND region = '${NOTE}'\""), "O'Brien", `region = 'O''Brien'`, ""},
		{"constant", textParam, serveValueTable("  source: sales\n  constants: {note: \"${NOTE}\"}"), "O'Brien & Co", `"_note":"O'Brien \u0026 Co"`, ""},
		{"constant with the name filter", textParam, serveValueTable("  source: sales\n  constants: {filter: \"Region ${NOTE}\"}"), "EU", `"_filter":"Region EU"`, ""},
		{"filter in the constants", textParam, serveValueTable("  source: sales\n  constants: {spec: {table: {filter: \"region = '${NOTE}'\"}}}"), `a\'`, "", ""},
		{"default sent back", `[{name: NOTE, default: "region DESC"}]`, serveValueQuery("SELECT * FROM sales ORDER BY ${NOTE}"), "region DESC", "Nord", ""},
		{"no default", `[{name: NOTE, default: "region DESC"}]`, serveValueQuery("SELECT * FROM sales ORDER BY ${NOTE}"), "amount DESC", "", ""},
		{"quoted name", textParam, serveValueQuery(`SELECT "${NOTE}" FROM sales`), "region", "", ""},
		{"escape string", textParam, serveValueQuery("SELECT * FROM sales WHERE region = E'${NOTE}'"), "EU", "", ""},
		{"line comment", textParam, serveValueQuery("SELECT * FROM sales -- ${NOTE}"), "EU", "", ""},
		{"block comment", textParam, serveValueQuery("SELECT * FROM sales /* /* */ ${NOTE} */"), "EU", "", ""},
		{"dollar string", textParam, serveValueQuery("SELECT * FROM sales WHERE region = $$${NOTE}$$"), "EU", "", ""},
		{"dollar string with a tag", textParam, serveValueQuery("SELECT * FROM sales WHERE region = $a$${NOTE}$a$"), "EU", "", ""},
		{"query function", textParam, serveValueQuery("SELECT * FROM query('SELECT ''${NOTE}''')"), "EU", "", ""},
		{"path after a comma", textParam, serveValueQuery("SELECT * FROM sales, './${NOTE}.csv'"), "../nord", "", ""},
		{"path in a function", textParam, serveValueQuery("SELECT * FROM read_csv('./${NOTE}.csv')"), "../nord", "", ""},
		{"path in a function, absolute", textParam, serveValueQuery("SELECT * FROM read_csv('${NOTE}.csv')"), "/nord", "", ""},
		{"PRQL string with a prefix", textParam, serveValueTable("  prql: \"from s'SELECT ${NOTE}'\""), "EU", "", ""},
		{"select with items", selectParam("items: [{value: region}, {value: amount}]"), serveValueQuery("SELECT ${NOTE} FROM sales"), "amount", `"amount":5`, "Nord"},
		{"select with items and a dataset", selectParam("items: [{value: region}, {value: amount}], dataset: rows, valueColumn: region"), serveValueQuery("SELECT ${NOTE} FROM sales"), "amount", "", ""},

		{"DataSource path, name", textParam, serveValueDoc("DataSource", "files", "  type: csv\n  path: ./${NOTE}.csv") + serveValueTable("  source: files"), "nord", "NORDFILE", ""},
		{"DataSource path", textParam, serveValueDoc("DataSource", "files", "  type: csv\n  path: ./${NOTE}.csv") + serveValueTable("  source: files"), "../nord", "", ""},
		{"DataSource path, absolute", textParam, serveValueDoc("DataSource", "files", "  type: csv\n  path: \"${NOTE}\"") + serveValueTable("  source: files"), "/nord.csv", "", ""},
		{"inline DataSource as source", textParam, serveValueTable("  source: {type: csv, path: \"./${NOTE}.csv\"}"), "../nord", "", ""},
		{"inline DataSource as source, absolute", textParam, serveValueTable("  source: {type: csv, path: \"${NOTE}.csv\"}"), "/nord", "", ""},
		{"inline DataSource as source, name", textParam, serveValueTable("  source: {type: csv, path: \"./${NOTE}.csv\"}"), "nord", "NORDFILE", ""},
		{"inline DataSource as dependency", textParam, serveValueTable("  query: SELECT * FROM @inline(0)\n  dependencies: [{type: csv, path: \"./${NOTE}.csv\"}]"), "../nord", "", ""},
		{"inline DataSet of a component", textParam, serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Table\n      spec:\n        dataset: {source: {type: csv, path: \"./${NOTE}.csv\"}}"), "../nord", "", ""},
		{"inline DataSet of a component, name", textParam, serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Table\n      spec:\n        dataset: {source: {type: csv, path: \"./${NOTE}.csv\"}}"), "nord", "NORDFILE", ""},
		{"DataSource connection", textParam, serveValueDoc("DataSource", "remote", "  type: postgres_query\n  connection: {host: \"${NOTE}\", port: 5432, database: db, user: u}\n  query: SELECT 1") + serveValueText("a"), "db.example.com", "", ""},
		{"DataSource query", textParam, serveValueDoc("DataSource", "remote", "  type: postgres_query\n  connection: {host: localhost, port: 5432, database: db, user: u}\n  query: SELECT * FROM t WHERE region = '${NOTE}'") + serveValueText("shown"), "O'Brien", "shown", ""},
		{"DataSource query, no quotes", textParam, serveValueDoc("DataSource", "remote", "  type: postgres_query\n  connection: {host: localhost, port: 5432, database: db, user: u}\n  query: SELECT ${NOTE} FROM t") + serveValueText("a"), "region", "", ""},
		{"source", textParam, serveValueTable("  source: \"${NOTE:sales}\""), "../sales", "", ""},
		{"source, absolute", textParam, serveValueTable("  source: \"${NOTE:sales}\""), "/sales", "", ""},
		{"query file", textParam, serveValueTable("  query: {$file: \"./${NOTE}.sql\"}"), "../q", "", ""},
		{"query file, absolute", textParam, serveValueTable("  query: {$file: \"${NOTE}.sql\"}"), "/q", "", ""},
		{"Asset", textParam, serveValueDoc("Asset", "logo", "  type: image\n  mediaType: image/png\n  source: {localPath: \"./${NOTE}.png\"}") + serveValueText("a"), "../logo", "", ""},
		{"Asset, absolute", textParam, serveValueDoc("Asset", "logo", "  type: image\n  mediaType: image/png\n  source: {localPath: \"${NOTE}.png\"}") + serveValueText("a"), "/logo", "", ""},

		{"setting, list", textParam, table("  source: sales", "scenarios: \"${NOTE:ac1}\""), "ac1,pp1", "scenarios='ac1,pp1'", ""},
		{"setting, number", textParam, table("  source: sales", "scale: ${NOTE:1}"), "1.5", "scale='1.5'", ""},
		{"setting, path", textParam, table("  source: sales", "scenarios: \"${NOTE:ac1}\""), "../a", "", ""},
		{"entry of a list, empty", textParam, table("  source: sales", "scenarios: [${NOTE:ac1}]"), "", "<bn-table", ""},
		{"text of a row", textParam, table("  source: sales", "ratios: [{name: \"A ${NOTE}\", numerator: a, denominator: b}]"), "O'Brien, net", "A O'Brien, net", ""},
		{"value of the data", textParam, table("  source: sales", "thereof: [{rowGroup: \"${NOTE}\"}]"), "Food & O'Brien", `"rowGroup":"Food \u0026 O'Brien"`, ""},
		{"value of the data in a JSON text", textParam, table("  source: sales", `partof: '[{"rowGroup": "${NOTE}"}]'`), `a "b"`, `"rowGroup":"a \"b\""`, ""},
		{"value of the data, a list", textParam, table("  source: sales", `partof: "${NOTE}"`), `[{"rowGroup": "Nord"}]`, "", ""},
		{"rows in italics", textParam, chart("ChartStructure", "level: category, italicCategories: [\"${NOTE}\"]"), "St. Gallen", `italic-categories='["St. Gallen"]'`, ""},
		{"series without a legend entry", textParam, chart("ChartScatter", "x: {measure: ac1}, y: {measure: pp1}, legend: {exclude: [\"${NOTE}\"]}"), "St. Gallen", `"exclude":["St. Gallen"]`, ""},
		{"points with a share label", textParam, chart("ChartBubble", "x: {measure: ac1}, y: {measure: pp1}, size: {measure: ac1}, share: {measure: ac1, labels: [\"${NOTE}\"]}"), "St. Gallen", `"labels":["St. Gallen"]`, ""},
		{"value of the data in a ratio", textParam, table("  source: sales", "ratios: [{name: a, numerator: \"${NOTE:a}\", denominator: b}]"), "St. Gallen", `"numerator":"St. Gallen"`, ""},
		{"text in a JSON text", textParam, serveValueDoc("LayoutPage", "main", "  titleMeasures: '[{\"name\": \"${NOTE}\", \"unit\": \"EUR\"}]'\n  children: []"), `a "b"`, `"name":"a \"b\""`, ""},
		{"panel placeholder in a text", textParam, panels("  query: SELECT region AS rowGroup, amount AS ac1 FROM sales\n  dependencies: [sales]", `{sumTitle: "A=${NOTE}; ${panel.label}"}`), "${panel.label}", "", ""},
		{"panel placeholder in a filter", textParam, panels("  query: SELECT region AS rowGroup, amount AS ac1 FROM sales\n  dependencies: [sales]", `{filter: "rowGroup = '$${NOTE}'"}`), "{panel.label}", "", ""},
		{"text of a panel", textParam, panels("  query: SELECT region AS rowGroup, amount AS ac1 FROM sales\n  dependencies: [sales]", `{sumTitle: "A=${NOTE}; ${panel.label}"}`), "O'Brien", "A=O'Brien; Nord", ""},
		{"label of an item", textParam, items(labelTable + `{sumTitle: "A=${panel.label}"}}`), "O'Brien & Co", "A=O'Brien & Co", ""},
		{"label of an item in a filter", textParam, items(labelTable + `{filter: "region = '${panel.label}'"}}`), "O'Brien", `region = 'O''Brien'`, ""},
		{"label of an item in a filter, number", textParam, items(labelTable + `{filter: "amount > ${panel.label}"}}`), "5", "(amount > 5)", ""},
		{"label of an item in a filter, no number", textParam, items(labelTable + `{filter: "amount > ${panel.label}"}}`), badNumber, "", ""},
		{"label of an item as a param, number", textParam, labelParam, "5", "(amount > 5)", ""},
		{"label of an item as a param, no number", textParam, labelParam, badNumber, "", ""},
		{"label of an item in a card", textParam, items(labelImage), "../logo.png", "", ""},
		{"label of a panel, backslash", textParam, panels("  query: SELECT '${NOTE}' AS rowGroup, 1 AS ac1", `{filter: "rowGroup IN ('${panel.label}')"}`), `Nord\Ost`, `rowGroup IN ('Nord\Ost')`, "CHAR"},
		{"label of a panel", textParam, panels("  query: SELECT '${NOTE}' AS rowGroup, 1 AS ac1", `{}`), `a\'b`, `[rowGroup] = 'a' + CHAR(92) + '''b'`, ""},

		{"number field", textParam, serveValueTable("  source: sales") + serveValueLimit, "2", "limit='2'", ""},
		{"number field, text", textParam, serveValueTable("  source: sales") + serveValueLimit, "abc", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := "main"
			if strings.Contains(tt.manifests, "name: limited") {
				entry = "limited"
			}
			server := newServeTestServer(t, writeServeValueProject(t, tt.params, entry, tt.manifests))
			for _, route := range serveValueRoutes {
				form, page := server.get(t, route, url.Values{"NOTE": {tt.value}})
				if tt.want == "" {
					if form != "NOTE" {
						t.Errorf("route %s: want the parameter form for NOTE, got %q and:\n%s", route, form, page)
					}
					continue
				}
				if form != "" || !strings.Contains(page, tt.want) {
					t.Errorf("route %s: form %q, missing %q in:\n%s", route, form, tt.want, page)
				}
				if tt.notWant != "" && strings.Contains(page, tt.notWant) {
					t.Errorf("route %s: must not contain %q:\n%s", route, tt.notWant, page)
				}
			}
		})
	}
}

// serveValueLimit is a page with a reference in a number field.
const serveValueLimit = `---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: limited
spec:
  children:
    - kind: Table
      spec:
        dataset: rows
        limit: ${NOTE:3}
`

// TestServeRoutes_RefusedInOtherDocument sends a value that a page and a Table
// do not take. That counts only for a route that shows them.
func TestServeRoutes_RefusedInOtherDocument(t *testing.T) {
	unsetServeValueEnv(t)
	other := serveValueDoc("DataSet", "rows", "  source: sales") +
		serveValueDoc("LayoutPage", "other", "  children:\n    - kind: Table\n      ref: filtered") +
		serveValueDoc("Table", "filtered", "  dataset: rows\n  filter: \"amount > ${NOTE}\"")
	limit := serveValueDoc("DataSet", "rows", "  source: sales") + strings.Replace(serveValueLimit, "limited", "other", 1)
	inline := serveValueDoc("LayoutPage", "other", "  children:\n    - kind: Table\n      spec: {dataset: {query: \"SELECT ${NOTE:1} AS a\"}}")
	for _, tt := range []struct {
		name, entry, manifests string
		refused                bool
	}{
		{"not shown", "main", other, false},
		{"shown", "main, other", other, true},
		{"shown through a glob", `"*"`, other, true},
		{"number field, not shown", "main", limit, false},
		{"number field, shown", "main, other", limit, true},
		{"a DataSet always runs", "main", inline, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := newServeTestServer(t, writeServeValueProject(t, textParam, tt.entry, serveValueText(`"MAIN=${NOTE};"`)+tt.manifests))
			for _, route := range serveValueRoutes {
				form, page := server.get(t, route, url.Values{"NOTE": {"EU"}})
				if tt.refused && form != "NOTE" || !tt.refused && !strings.Contains(page, "MAIN=EU;") {
					t.Errorf("route %s: form %q and page:\n%s", route, form, page)
				}
			}
		})
	}
}

// TestServeRoutes_RefusedInLeftOutDocument sends a value that a document does
// not take. On the route with an artefact it counts only when the constraints
// of the document let it in.
func TestServeRoutes_RefusedInLeftOutDocument(t *testing.T) {
	unsetServeValueEnv(t)
	dataSet := func(constraint, query string) string {
		return "---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: rows\n  constraints: [\"" + constraint + "\"]\nspec:\n  dependencies: [sales]\n  query: SELECT * FROM sales WHERE " + query + "\n"
	}
	page := serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Table\n      spec: {dataset: rows}")
	pageWithParam := strings.Replace(page, "  name: main\n", "  name: main\n  params: [{name: TITLE}]\n", 1)
	child := func(constraint, filter string) string {
		return "    - kind: Table\n      metadata: {name: " + constraint[len(constraint)-5:] + ", constraints: [\"" + constraint + "\"]}\n      spec: {dataset: rows, filter: \"" + filter + "\"}\n"
	}
	for _, tt := range []struct {
		name, title, manifests, want string
	}{
		{"label of an artefact with a value", "Report ${NOTE}", dataSet("labels.env==dev", "region IN (${NOTE:1})") + dataSet("labels.env==prod", "region = '${NOTE}'") + page, `"region":"Nord"`},
		{"label of an artefact with a value in an entry", "Report", dataSet("labels.env==dev", "region IN (${NOTE:1})") + dataSet("labels.env==prod", "region = '${NOTE}'") + pageWithParam, `"region":"Nord"`},
		{"mode", "Report", dataSet("mode==build", "region IN (${NOTE:1})") + dataSet("mode==serve", "region = '${NOTE}'") + page, `"region":"Nord"`},
		{"field of the artefact", "Report", dataSet("spec.title==Other", "region IN (${NOTE:1})") + dataSet("spec.title==Report", "region = '${NOTE}'") + page, `"region":"Nord"`},
		{"artefact with a value", "Report ${NOTE}", dataSet("spec.filename==other.pdf", "region IN (${NOTE:1})") + dataSet("spec.filename==report.pdf", "region = '${NOTE}'") + page, `"region":"Nord"`},
		{"value in the field of the artefact", "Report ${NOTE}", dataSet("spec.title==Report EU", "region IN (${NOTE:1})") + dataSet("spec.title==Report Nord", "region = '${NOTE}'") + page, `"region":"Nord"`},
		{"value in the field of the artefact, not left out", "Report ${NOTE}", dataSet("spec.title==Report Nord", "region IN (${NOTE:1})") + page, ""},
		{"value in the constraint", "Report", dataSet("spec.title==${NOTE:x}", "region IN (${NOTE:1})") + dataSet("mode==serve", "region = '${NOTE}'") + page, ""},
		{"child of a page", "Report", serveValueDoc("DataSet", "rows", "  source: sales") + serveValueDoc("LayoutPage", "main", "  children:\n"+child("mode==build", "amount > ${NOTE:1}")+child("mode==serve", "region = '${NOTE}'")), "region = 'Nord'"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entry := "main"
			if strings.Contains(tt.manifests, pageWithParam) {
				entry = `{page: main, params: {TITLE: "${NOTE}"}}`
			}
			workdir := writeServeValueProject(t, textParam, entry, tt.manifests)
			report := filepath.Join(workdir, "report.yaml")
			content, err := os.ReadFile(report)
			if err == nil {
				err = os.WriteFile(report, []byte(strings.NewReplacer("title: Report", "title: "+tt.title, "  name: report\n", "  name: report\n  labels: {env: prod}\n").Replace(string(content))), 0o644)
			}
			if err != nil {
				t.Fatalf("change report.yaml: %v", err)
			}
			server := newServeTestServer(t, workdir)
			form, page := server.get(t, "/", url.Values{"NOTE": {"Nord"}})
			if tt.want == "" && form != "NOTE" || !strings.Contains(page, tt.want) {
				t.Errorf("form %q, missing %q in:\n%s", form, tt.want, page)
			}
		})
	}
}

// TestServeRoutes_EntryParamsWithoutQuotes has a page and the routes in one
// file, and the params of the entries are no strings in YAML.
func TestServeRoutes_EntryParamsWithoutQuotes(t *testing.T) {
	const manifest = `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: main
  params:
    - {name: TITLE, type: number, default: "2023"}
    - {name: MSG}
spec:
  children:
    - kind: Text
      spec: {value: "TITLE=${TITLE}; MSG=${MSG};"}
---
apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata:
  name: dash
spec:
  title: Dash
  routes:
    /:
      layoutPages:
        - page: main
          params:
            TITLE: ${TITLE}
            MSG: ${MSG}
      queryParams:
        - {name: TITLE, type: number, default: "2024"}
        - {name: MSG}
`
	for _, tt := range []struct{ name, title, env string }{
		{"reference", "${TITLE}", ""},
		{"inline default", "${TITLE:2022}", ""},
		{"environment", "${TITLE}", "2022"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			unsetServeValueEnv(t)
			if tt.env != "" {
				t.Setenv("TITLE", tt.env)
			}
			workdir := t.TempDir()
			if err := os.WriteFile(filepath.Join(workdir, "report.yaml"), []byte(strings.Replace(manifest, "TITLE: ${TITLE}", "TITLE: "+tt.title, 1)), 0o644); err != nil {
				t.Fatalf("write report.yaml: %v", err)
			}
			server := newServeTestServer(t, workdir)
			if form, page := server.get(t, "/", nil); form != "MSG" {
				t.Errorf("form = %q, want MSG, page:\n%s", form, page)
			}
			for want, query := range map[string]url.Values{
				"TITLE=2024; MSG=EU;": {"MSG": {"EU"}},
				"TITLE=2025; MSG=5;":  {"TITLE": {"2025"}, "MSG": {"5"}},
			} {
				if page := server.page(t, "/", query); !strings.Contains(page, want) {
					t.Errorf("missing %s in:\n%s", want, page)
				}
			}
		})
	}
}

// TestServeRoutes_DefaultOfOtherRoute has two routes with one artefact. The
// default of the first one is text of the author, the same text in a request
// to the second one is a value.
func TestServeRoutes_DefaultOfOtherRoute(t *testing.T) {
	unsetServeValueEnv(t)
	workdir := writeServeValueProject(t, "[]", "main", serveValueQuery("SELECT * FROM sales ORDER BY ${NOTE}"))
	live := `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata:
  name: dash
spec:
  title: Dash
  routes:
    /:
      artefact: report
      queryParams: [{name: NOTE, default: "region DESC"}]
    /b:
      artefact: report
      queryParams: [{name: NOTE}, {name: AREA, type: select, optional: true, options: {dataset: rows, valueColumn: region}}]
`
	if err := os.WriteFile(filepath.Join(workdir, "live.yaml"), []byte(live), 0o644); err != nil {
		t.Fatalf("write live.yaml: %v", err)
	}
	server := newServeTestServer(t, workdir)
	server.page(t, "/", nil)
	if form, page := server.get(t, "/b", url.Values{"NOTE": {"region DESC"}}); form != "NOTE" {
		t.Errorf("form = %q, want NOTE, page:\n%s", form, page)
	}
}

// TestServeRoutes_DefaultsStart starts a report with a date that YAML reads as
// a time, with defaults that have no value and with spaces around a default.
func TestServeRoutes_DefaultsStart(t *testing.T) {
	params := `[{name: DAY, type: date, default: 2024-12-31}, {name: TOP, type: number, default: ""}, {name: R, type: select, default: "", options: {items: [{value: EU}]}}, ` +
		`{name: MIN, type: number, default: "4 "}, {name: AREA, type: select, default: "EU\n", options: {items: [{value: EU}, {value: US}]}}]`
	srv := newServeTestServer(t, writeServeValueProject(t, params, "main", serveValueText(`"Day ${DAY}, top [${TOP}], region [${R}], min [${MIN}], area [${AREA}]"`)))
	for _, route := range serveValueRoutes {
		for _, query := range []url.Values{nil, {"MIN": {"4"}, "AREA": {"EU"}}} {
			if page := srv.page(t, route, query); !strings.Contains(page, "Day 2024-12-31, top [], region [], min [4], area [EU]") {
				t.Errorf("route %s %v does not show the defaults:\n%s", route, query, page)
			}
		}
	}
}

// TestServeRoutes_ParamOfOtherPageInFile has two pages in one file, and one
// declares a param with the name of the query param.
func TestServeRoutes_ParamOfOtherPageInFile(t *testing.T) {
	unsetServeValueEnv(t)
	other := "---\napiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata:\n  name: other\n  params:\n    - {name: NOTE, default: \"own\"}\nspec:\n  children:\n    - kind: Text\n      spec: {value: \"OTHER=${NOTE};\"}\n"
	server := newServeTestServer(t, writeServeValueProject(t, textParam, "main, other", serveValueText(`"MAIN=${NOTE};"`)+other))
	for route, otherWant := range map[string]string{"/": "OTHER=own;", "/pages": "OTHER=O'Brien;"} {
		got := server.page(t, route, url.Values{"NOTE": {"O'Brien"}})
		for _, want := range []string{"MAIN=O'Brien;", otherWant} {
			if !strings.Contains(got, want) {
				t.Errorf("route %s: missing %s in:\n%s", route, want, got)
			}
		}
	}
}

// TestServeRoutes_ManifestsAreReadOnce changes and then breaks a manifest
// after the start. The routes keep the version of the start.
func TestServeRoutes_ManifestsAreReadOnce(t *testing.T) {
	unsetServeValueEnv(t)
	workdir := writeServeValueProject(t, textParam, "main", serveValueText(`"OLD=${NOTE};"`))
	server := newServeTestServer(t, workdir)
	for i, content := range []string{serveValueText(`"NEW=${NOTE};"`), "kind: [broken"} {
		if err := os.WriteFile(filepath.Join(workdir, "main.yaml"), []byte(content), 0o644); err != nil {
			t.Fatalf("write main.yaml: %v", err)
		}
		for _, route := range serveValueRoutes {
			for _, value := range []string{"a", "b"} {
				value += strings.Repeat("c", i) // not in the render cache
				if got := server.page(t, route, url.Values{"NOTE": {value}}); !strings.Contains(got, "OLD="+value+";") {
					t.Errorf("route %s, change %d: missing the text of the start in:\n%s", route, i, got)
				}
			}
		}
	}
}

// TestServeRoutes_ValuesDoNotMix asks for two regions in turns. The DataSet
// is not ephemeral, so its rows also go through the cache on disk.
func TestServeRoutes_ValuesDoNotMix(t *testing.T) {
	unsetServeValueEnv(t)
	server := newServeTestServer(t, writeServeValueProject(t, `[{name: NOTE}, {name: SALT, default: "0"}]`, "main",
		serveValueQuery("SELECT * FROM sales WHERE region = '${NOTE}'")))
	regions := []string{"EU", "Nord"}
	for _, route := range serveValueRoutes {
		for i := range 4 {
			region, other := regions[i%2], regions[(i+1)%2]
			got := server.page(t, route, url.Values{"NOTE": {region}, "SALT": {strings.Repeat("s", i)}})
			if !strings.Contains(got, `"region":"`+region+`"`) || strings.Contains(got, `"region":"`+other+`"`) {
				t.Errorf("route %s, request %d: want the rows of %s only:\n%s", route, i, region, got)
			}
		}
	}
	if form, _ := server.get(t, "/pages", nil); !slices.Equal(strings.Split(form, ","), []string{"NOTE"}) {
		t.Errorf("form = %q, want NOTE", form)
	}
}
