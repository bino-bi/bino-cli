package cli

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

// startError returns the error of the parameter check at the start of serve.
func startError(t *testing.T, workdir string) error {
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
	return checkServeParams(ctx, *config.FindLiveArtefact(liveArtefacts, "dash"), docs, nil)
}

// withParams adds metadata.params, a YAML list in one line, to a document.
func withParams(doc, params string) string {
	return strings.Replace(doc, "\nspec:\n", "\n  params: "+params+"\nspec:\n", 1)
}

// TestServeStart_UndeclaredParam has a name that only the route /other
// declares. It stops the start where a document of another route uses it.
func TestServeStart_UndeclaredParam(t *testing.T) {
	unsetServeValueEnv(t)
	const (
		declares = `queryParams: [{name: NOTE, optional: true}]`
		row      = "SELECT 'a' AS category, 1 AS ac1"
		source   = "  type: csv\n  path: ./${NOTE}.csv"
		hidden   = `main, {page: hidden, params: {TITLE: "${NOTE}"}}`
	)
	page := func(children string) string { return serveValueDoc("LayoutPage", "main", "  children:\n"+children) }
	table := page("    - {kind: Table, spec: {dataset: rows}}")
	query := func(name, sql string) string { return serveValueDoc("DataSet", name, "  query: "+sql) }
	filtered := func(name string) string { return query(name, row+" WHERE '${NOTE}' = ''") }
	titled := withParams(serveValueText("x ${TITLE}"), `[{name: TITLE, default: "${NOTE}"}]`)
	titledText := withParams(serveValueDoc("Text", "note", "  value: x ${TITLE}"), `[{name: TITLE, default: "${NOTE}"}]`)
	totals := func(field string) string {
		return serveValueDoc("ChartTime", "chart", "  dataset: none\n  unitScaling: 1\n  totals: {"+field+"}")
	}
	child := func(constraint string) string {
		return "    - {kind: Text, metadata: {name: inline, constraints: [" + constraint + "]}, spec: {value: \"${NOTE}\"}}"
	}

	for _, tt := range []struct {
		name, params, entry, manifests string
		want                           []string // documents, on "/" and on "/pages"
	}{
		{"page", "", "main", serveValueText("x ${NOTE}"), []string{`LayoutPage "main"`}},
		{"param of the page", "", "main", withParams(page("    - {kind: Text, spec: {value: \"${TITLE}\"}}"), `[{name: TITLE, default: "${NOTE}"}]`), []string{`LayoutPage "main"`}},
		{"param of a ref", "", "main", page("    - {kind: Text, ref: note, params: {MSG: \"${NOTE}\"}}") +
			withParams(serveValueDoc("Text", "note", "  value: x ${MSG}"), "[{name: MSG}]"), []string{`LayoutPage "main"`}},
		{"entry", "", `{page: main, params: {TITLE: "${NOTE}"}}`, withParams(serveValueText("x ${TITLE}"), "[{name: TITLE}]"),
			[]string{`ReportArtefact "report"`, `LiveReportArtefact "dash"`}},
		{"ref", "", "main", page("    - {kind: LayoutCard, spec: {children: [{kind: Text, ref: note}]}}") + serveValueDoc("Text", "note", "  value: x ${NOTE}"),
			[]string{`Text "note"`}},
		{"DataSet", "", "main", table + filtered("rows"), []string{`DataSet "rows"`}},
		{"inline DataSet", "", "main", page("    - {kind: Table, spec: {dataset: {query: \"SELECT '${NOTE}' AS category\"}}}"), []string{`LayoutPage "main"`}},
		{"DataSet of the constants", "", "main", page("    - {kind: ChartStructure, spec: {dataset: rows}}") +
			serveValueDoc("DataSet", "rows", "  query: "+row+"\n  constants: {spec: {chartstructure: {sumDataset: sums}}}") + filtered("sums"), []string{`DataSet "sums"`}},
		{"DataSet in the base of a small multiple", "", "main",
			page("    - {kind: SmallMultiple, spec: {dataset: rows, scale: 1, unitScaling: 1, base: {kind: ChartStructure, spec: {sumDataset: sums}}, panels: {by: category}}}") +
				query("rows", row) + filtered("sums"), []string{`DataSet "sums"`}},
		{"DataSet of a select", "{name: MSG, type: select, optional: true, options: {dataset: cities, valueColumn: category}}", "main",
			page("    - {kind: Text, spec: {value: x}}") + filtered("cities"), []string{`DataSet "cities"`}},
		{"bound DataSource", "", "main", page("    - {kind: Table, spec: {dataset: $raw}}") + serveValueDoc("DataSource", "raw", source), []string{`DataSource "raw"`}},
		{"declared DataSource", "", "main", table + serveValueDoc("DataSet", "rows", "  source: raw") + serveValueDoc("DataSource", "raw", source), []string{`DataSource "raw"`}},
		{"DataSource in the SQL", "", "main", table + query("rows", "SELECT * FROM raw") + serveValueDoc("DataSource", "raw", source), []string{`DataSource "raw"`}},
		{"param of another document", "", "main", page("    - {kind: Text, spec: {value: x}}\n    - {kind: Text, ref: note}\n    - {kind: Text, ref: own}") +
			serveValueDoc("Text", "note", "  value: x ${RULE}") + withParams(serveValueDoc("Text", "own", "  value: x ${RULE}"), "[{name: RULE}]"), []string{`Text "note"`}},

		{"default of a param that the entry gives", "", "{page: main, params: {TITLE: x}}", titled, nil},
		{"entry with and without the param", "", "{page: main, params: {TITLE: x}}, main", titled, []string{`LayoutPage "main"`}},
		{"default of another param", "", "{page: main, params: {TITLE: x}}", withParams(serveValueText("${TITLE} ${RULE}"), `[{name: TITLE}, {name: RULE, default: "${NOTE}"}]`), []string{`LayoutPage "main"`}},
		{"default of a param that the ref gives", "", "main", page("    - {kind: Text, ref: note, params: {TITLE: x}}") + titledText, nil},
		{"ref with and without the param", "", "main", page("    - {kind: Text, ref: note, params: {TITLE: x}}\n    - {kind: Text, ref: note}") + titledText, []string{`Text "note"`}},
		{"field that the ref replaces", "", "main", page("    - {kind: Text, ref: note, spec: {value: x}}") + serveValueDoc("Text", "note", "  value: x ${NOTE}"), nil},
		{"object that the ref replaces in part", "", "main", page("    - {kind: ChartTime, ref: chart, spec: {totals: {label: x}}}") + totals("label: x ${NOTE}"), nil},
		{"field next to the one that the ref replaces", "", "main", page("    - {kind: ChartTime, ref: chart, spec: {totals: {by: all}}}") + totals("label: x ${NOTE}"), []string{`ChartTime "chart"`}},

		{"params that need a request", "{name: MSG}", `{page: main, params: {TITLE: "${MSG}"}}`,
			withParams(page("    - {kind: Table, spec: {dataset: rows, sumTitle: \"x ${TITLE}\"}}"), "[{name: TITLE, type: number, required: true}]") + filtered("rows"), []string{`DataSet "rows"`}},
		{"default that does not fit", "{name: MSG, default: x}", "main", page("    - kind: Table\n      spec:\n        dataset: rows\n        limit: ${MSG:10}\n        sumTitle: x ${NOTE}") + query("rows", row), []string{`LayoutPage "main"`}},

		{"own param without a default", "", "main", withParams(serveValueText("x ${NOTE}"), "[{name: NOTE}]"), nil},
		{"declared on the route", "{name: NOTE, optional: true}", "main", serveValueText("x ${NOTE}"), nil},
		{"inline default", "", "main", serveValueText("x ${NOTE:x}"), nil},
		{"comment", "", "main", serveValueText("x # ${NOTE}"), nil},
		{"document without a use", "", "main", serveValueText("x") + serveValueDoc("Text", "note", "  value: x ${NOTE}") + filtered("rows") + serveValueDoc("DataSource", "raw", source), nil},
		{"constraint", "", "main", page("    - {kind: Text, ref: note}") + constrained("Text", "note", "[mode==build]", "  value: x ${NOTE}"), nil},
		{"params for a ref that the constraints leave out", "", "main", page("    - {kind: Text, ref: note, params: {MSG: \"${NOTE}\"}}") + constrained("Text", "note", "[mode==build]", "  value: x"), nil},
		{"params for an optional ref without a document", "", "main", page("    - {kind: Text, ref: note, optional: true, params: {MSG: \"${NOTE}\"}}"), nil},
		{"name of an optional ref", "", "main", page("    - {kind: Text, ref: \"note_${NOTE}\", optional: true}"), []string{`LayoutPage "main"`}},
		{"descriptions", "", "main", strings.Replace(serveValueText("x"), "metadata:\n", "metadata:\n  description: x ${NOTE}\n  params: [{name: TITLE, description: \"x ${NOTE}\"}]\n", 1), nil},
		{"constraint of a child", "", "main", page(child("mode==build")), nil},
		{"constraint of a child in a card", "", "main", page("    - kind: LayoutCard\n      spec:\n        children:\n" + strings.ReplaceAll(child("mode==build"), "    - ", "          - ")), nil},
		{"constraint of a child in a ref", "", "main", page("    - {kind: LayoutCard, ref: card}") + serveValueDoc("LayoutCard", "card", "  children:\n"+child("mode==build")), nil},
		{"constraint of a child that is drawn", "", "main", page(child("mode==serve")), []string{`LayoutPage "main"`}},
		{"entry of a page that the constraints leave out", "", hidden, serveValueText("x") + withParams(constrained("LayoutPage", "hidden", "[mode==build]", "  children: []"), "[{name: TITLE}]"), nil},
		{"entry of a page with a variant that is drawn", "", hidden, serveValueText("x") + withParams(constrained("LayoutPage", "hidden", "[mode==build]", "  children: []"), "[{name: TITLE}]") +
			withParams(constrained("LayoutPage", "hidden", "[mode==serve]", "  children: []"), "[{name: TITLE}]"), []string{`ReportArtefact "report"`, `LiveReportArtefact "dash"`}},

		{"range with a max", "{name: NOTE, type: number_range, default: \"1\", options: {max: 9}}", "main", serveValueText("x ${NOTE_max}"), nil},
		{"range without a max", "{name: NOTE, type: number_range, default: \"1\", options: {min: 0}}", "main", serveValueText("x ${NOTE_max}"), []string{`LayoutPage "main"`}},
		{"range with an inline default", "{name: NOTE, type: number_range, default: \"1\"}", "main", serveValueText("x ${NOTE_max:9}"), nil},
		{"number", "{name: NOTE, type: number, default: \"1\", options: {max: 9}}", "main", serveValueText("x ${NOTE_max}"), []string{`LayoutPage "main"`}},
		{"label of a select", "{name: NOTE, type: select, optional: true, options: {items: [{value: a, label: A}]}}", "main", serveValueText("x ${NOTE_LABEL}"), nil},
		{"label of a select with a dataset", "{name: NOTE, type: select, optional: true, options: {dataset: cities, valueColumn: category}}", "main",
			serveValueText("x ${NOTE_LABEL}") + query("cities", row), []string{`LayoutPage "main"`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			params := "queryParams: [" + tt.params + "]}\n"
			workdir := writeServeRoutes(t, "    /: {artefact: report, "+params+"    /pages: {layoutPages: ["+tt.entry+"], "+params+"    /other: {layoutPages: [other], "+declares+"}\n",
				tt.manifests+serveValueDoc("LayoutPage", "other", "  children: [{kind: Text, spec: {value: \"${NOTE}\"}}]"))
			editServeFile(t, workdir, "report.yaml", "[main]", "["+tt.entry+"]")
			err := startError(t, workdir)
			if len(tt.want) == 0 {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil {
				t.Fatal("the start has no error")
			}
			for i, route := range serveValueRoutes {
				doc := tt.want[min(i, len(tt.want)-1)]
				if want := `route "` + route + `": ` + doc; strings.Count(err.Error(), want) != 1 {
					t.Errorf("want one line with %s in:\n%v", want, err)
				}
			}
			if n := strings.Count(err.Error(), "route \""); n != len(serveValueRoutes) {
				t.Errorf("%d lines, want %d:\n%v", n, len(serveValueRoutes), err)
			}
		})
	}
}

// TestServeStart_ParamOfOneRoute has a name that only the route / declares. The
// app starts while no other route uses a document with it.
func TestServeStart_ParamOfOneRoute(t *testing.T) {
	unsetServeValueEnv(t)
	routes := "    /: {layoutPages: [main], title: Main, queryParams: [{name: NOTE, optional: true}]}\n" +
		"    /other: {layoutPages: [other], title: Other}\n"
	docs := serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./${NOTE}.csv") +
		serveValueDoc("DataSet", "rows", "  query: SELECT * FROM raw WHERE region = '${NOTE}'") +
		serveValueDoc("LayoutPage", "main", "  children:\n"+rowsTable+"    - {kind: Text, spec: {value: \"${NOTE}\"}}")
	other := func(children string) error {
		return startError(t, writeServeRoutes(t, routes, docs+serveValueDoc("LayoutPage", "other", "  children:\n"+children)))
	}

	if err := other("    - {kind: Text, spec: {value: Other}}\n"); err != nil {
		t.Errorf("error = %v, want none", err)
	}
	err := other(rowsTable)
	if err == nil || !strings.Contains(err.Error(), `route "/other": DataSet "rows"`) || strings.Contains(err.Error(), `route "/":`) {
		t.Errorf("error = %v, want the DataSet on /other only", err)
	}
}

// TestServeStart_ParamOfAPageAndARoute has a page param and a query parameter of
// one name. On a layoutPages route the default of the page counts only when the
// query parameter can be left out and has none.
func TestServeStart_ParamOfAPageAndARoute(t *testing.T) {
	unsetServeValueEnv(t)
	page := withParams(serveValueText("x ${TITLE}"), `[{name: TITLE, default: "${NOTE}"}]`)
	for param, wantErr := range map[string]bool{"{name: TITLE, default: y}": false, "{name: TITLE}": false, "{name: TITLE, optional: true}": true} {
		err := startError(t, writeServeRoutes(t, "    /: {layoutPages: [main], title: Main, queryParams: ["+param+"]}\n"+
			"    /other: {layoutPages: [main], title: Other, queryParams: [{name: NOTE, optional: true}]}\n", page))
		if wantErr != (err != nil) || wantErr && !strings.Contains(err.Error(), `route "/": LayoutPage "main"`) {
			t.Errorf("%s: error = %v, want one: %v", param, err, wantErr)
		}
	}
}

// TestServeStart_ChildOfOneRoute has a child that the label of an artefact lets
// in. Only the route of that artefact declares its name.
func TestServeStart_ChildOfOneRoute(t *testing.T) {
	unsetServeValueEnv(t)
	report := func(variant string) string {
		return strings.Replace(serveValueDoc("ReportArtefact", variant, "  filename: x.pdf\n  title: X\n  layoutPages: [main]"),
			"spec:\n", "  labels: {variant: "+variant+"}\nspec:\n", 1)
	}
	page := serveValueDoc("LayoutPage", "main", "  children:\n    - {kind: Text, spec: {value: shown}}\n"+
		"    - {kind: Text, metadata: {name: inline, constraints: [labels.variant==regional]}, spec: {value: \"for ${NOTE}\"}}")
	routes := func(declares string) string {
		return "    /: {artefact: total, title: Total}\n    /regional: {artefact: regional, title: Regional, queryParams: [" + declares + "]}\n" +
			"    /other: {layoutPages: [other], title: Other, queryParams: [{name: NOTE, optional: true}]}\n"
	}
	docs := page + report("total") + report("regional") + serveValueDoc("LayoutPage", "other", "  children: []")

	if err := startError(t, writeServeRoutes(t, routes("{name: NOTE, optional: true}"), docs)); err != nil {
		t.Errorf("error = %v, want none", err)
	}
	err := startError(t, writeServeRoutes(t, routes(""), docs))
	if err == nil || !strings.Contains(err.Error(), `route "/regional": LayoutPage "main"`) || strings.Contains(err.Error(), `route "/":`) {
		t.Errorf("error = %v, want the page on /regional only", err)
	}
}

// TestServeStart_DefaultWithStructure has references whose inline default is
// YAML, or nothing, on a line of its own. No request fills them, so the start
// must read them as the loader does.
func TestServeStart_DefaultWithStructure(t *testing.T) {
	unsetServeValueEnv(t)
	const text = "  children:\n    - {kind: Text, spec: {value: shown}}\n"
	page := func(spec string) string { return serveValueDoc("LayoutPage", "main", spec) }
	for name, manifests := range map[string]string{
		"field":                       page("  ${NOTE:messageText: shown}\n" + text),
		"empty in a mapping":          page("  ${NOTE:}\n" + text),
		"empty in a list":             page(text + "    ${NOTE:}"),
		"param of another document":   page("  ${NOTE:}\n"+text+"    - {kind: Text, ref: note}") + withParams(serveValueDoc("Text", "note", "  value: x ${NOTE}"), "[{name: NOTE, default: y}]"),
		"default without a structure": page("  messageText: ${NOTE:shown}\n" + text),
	} {
		t.Run(name, func(t *testing.T) {
			workdir := writeServeValueProject(t, "[]", "main", manifests)
			if err := startError(t, workdir); err != nil {
				t.Fatal(err)
			}
			for _, route := range serveValueRoutes {
				if got := newServeTestServer(t, workdir).page(t, route, nil); !strings.Contains(got, "shown") {
					t.Errorf("route %s: missing the text in:\n%s", route, got)
				}
			}
		})
	}
}

// TestServeStart_NamesTheDocument has two documents in a file that share the
// list of missing names, and a name that no route declares.
func TestServeStart_NamesTheDocument(t *testing.T) {
	unsetServeValueEnv(t)
	manifests := serveValueDoc("LayoutPage", "main", "  children: [{kind: Text, ref: first}, {kind: Text, ref: second}]") +
		serveValueDoc("Text", "first", "  value: x") + serveValueDoc("Text", "second", "  value: x ${NOTE}")
	workdir := writeServeValueProject(t, "[]", "main", manifests)
	err := startError(t, workdir)
	if err == nil {
		t.Fatal("the start has no error")
	}
	for _, want := range []string{`route "/": Text "second" (`, `main.yaml #3) uses ${NOTE}`,
		"queryParams", "NAME_max needs a number_range with options.max", "NAME_LABEL needs a select with static items", "metadata.params", "${NAME:x}", "environment variable"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
	if strings.Contains(err.Error(), "first") {
		t.Errorf("names the wrong document:\n%v", err)
	}

	t.Setenv("NOTE", "x")
	if err := startError(t, workdir); err != nil {
		t.Errorf("with the environment variable: %v", err)
	}
}

// TestServeStart_UnusedDocument has a name without a declaration in a document
// that no route uses.
func TestServeStart_UnusedDocument(t *testing.T) {
	unsetServeValueEnv(t)
	err := startError(t, writeServeValueProject(t, "[]", "main", serveValueText("x")+serveValueDoc("Text", "note", "  value: x ${NOTE}")))
	if err == nil || !strings.Contains(err.Error(), "unresolved environment variables: NOTE in ") {
		t.Errorf("error = %v", err)
	}
}

// TestServeRoutes_RangeWithoutUpperEnd requests a number_range without
// NAME_max. The max of its options is the last value that counts.
func TestServeRoutes_RangeWithoutUpperEnd(t *testing.T) {
	unsetServeValueEnv(t)
	const params = `[{name: NOTE, type: number_range, default: "1", options: {min: 0, max: 1000000}}]`
	for _, tt := range []struct{ name, env, entry, manifests, want string }{
		{"max", "", "main", serveValueText("A=${NOTE_max};"), "1000000"},
		{"environment", "7", "main", serveValueText("A=${NOTE_max};"), "7"},
		{"inline default", "", "main", serveValueText("A=${NOTE_max:8};"), "8"},
		{"entry", "", `{page: main, params: {TITLE: "${NOTE_max}"}}`, withParams(serveValueText("A=${TITLE};"), "[{name: TITLE}]"), "1000000"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("NOTE_max", tt.env)
			}
			server := newServeTestServer(t, writeServeValueProject(t, params, tt.entry, tt.manifests))
			for _, route := range serveValueRoutes {
				if got := server.page(t, route, url.Values{"NOTE": {"5"}}); !strings.Contains(got, "A="+tt.want+";") {
					t.Errorf("route %s: want %s in:\n%s", route, tt.want, got)
				}
			}
			if got := server.page(t, "/pages", url.Values{"NOTE_max": {"9"}}); !strings.Contains(got, "A=9;") {
				t.Errorf("the value of the request does not count:\n%s", got)
			}
		})
	}
}

// TestServeRoutes_RangeEndOfAPage has a page with a param of the name NAME_max.
// A layoutPages route passes the end of the range, a default of the page wins.
func TestServeRoutes_RangeEndOfAPage(t *testing.T) {
	unsetServeValueEnv(t)
	const params = `[{name: NOTE, type: number_range, default: "1", options: {max: 90}}]`
	for param, want := range map[string]string{"{name: NOTE_max}": "90", `{name: NOTE_max, default: "8"}`: "8"} {
		server := newServeTestServer(t, writeServeValueProject(t, params, "main", withParams(serveValueText("A=${NOTE_max};"), "["+param+"]")))
		if got := server.page(t, "/pages", nil); !strings.Contains(got, "A="+want+";") {
			t.Errorf("%s: want %s in:\n%s", param, want, got)
		}
	}
}

// TestServeStart_DefaultBeforeEnvironment has a default and an environment
// variable for the name of the DataSet. The start looks at the one that a
// request gets.
func TestServeStart_DefaultBeforeEnvironment(t *testing.T) {
	unsetServeValueEnv(t)
	t.Setenv("MSG", "other")
	const row = "  query: SELECT 'a' AS category, 1 AS ac1"
	err := startError(t, writeServeRoutes(t, "    /: {layoutPages: [main], queryParams: [{name: MSG, default: rows}]}\n    /other: {layoutPages: [other], queryParams: [{name: NOTE, optional: true}]}\n",
		serveValueDoc("LayoutPage", "main", "  children: [{kind: Table, spec: {dataset: \"${MSG}\"}}]")+serveValueDoc("LayoutPage", "other", "  children: []")+
			serveValueDoc("DataSet", "rows", row+" WHERE '${NOTE}' = ''")+serveValueDoc("DataSet", "other", row)))
	if err == nil || !strings.Contains(err.Error(), `DataSet "rows"`) || strings.Contains(err.Error(), "MSG") {
		t.Errorf("error = %v", err)
	}
}
