package cli

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/pkg/duckdb"
)

const boundTable = "    - kind: Table\n      spec: {dataset: $raw}\n"

// TestServeRoutes_FailedDataSource has a page with a DataSource that cannot be
// read. The answer is an error, and nothing of it stays: with a good file the
// next request shows the rows.
func TestServeRoutes_FailedDataSource(t *testing.T) {
	raw := func(name string) string {
		return serveValueDoc("DataSource", name, "  type: csv\n  path: ./"+name+".csv\n  header: true\n  columns: {region: VARCHAR, amount: INTEGER}")
	}
	for name, content := range map[string]string{"no file": "", "bad value": "amount,region\nx,Berlin\n"} {
		t.Run(name, func(t *testing.T) {
			workdir := writeServeRoutes(t, "    /: {artefact: report}\n    /pages: {layoutPages: [main]}\n    /other: {layoutPages: [other]}\n",
				raw("raw")+raw("unused")+serveValueDoc("LayoutPage", "main", "  children:\n"+boundTable)+
					serveValueDoc("LayoutPage", "other", "  children:\n    - kind: Table\n      spec: {dataset: $sales}\n"))
			file := filepath.Join(workdir, "raw.csv")
			if content != "" {
				if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			server := newServeTestServer(t, workdir)
			for _, route := range serveValueRoutes {
				if err := server.routeError(route); err == nil || !strings.Contains(err.Error(), "DataSource raw") {
					t.Errorf("route %s: error = %v, want one that names the DataSource", route, err)
				}
			}
			if got := server.page(t, "/other", nil); !strings.Contains(got, "Nord") {
				t.Errorf("a page without the DataSource has no rows:\n%s", got)
			}
			if err := os.WriteFile(file, []byte("amount,region\n1,Berlin\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, route := range serveValueRoutes {
				if got := server.page(t, route, nil); !strings.Contains(got, "Berlin") {
					t.Errorf("route %s: missing the rows in:\n%s", route, got)
				}
			}
		})
	}
}

// cancelAfter is a context that is canceled the moment it was asked left times.
type cancelAfter struct {
	context.Context
	cancel context.CancelFunc
	left   atomic.Int64
}

func (c *cancelAfter) asked() {
	if c.left.Add(-1) == 0 {
		c.cancel()
	}
}

func (c *cancelAfter) Err() error            { c.asked(); return c.Context.Err() }
func (c *cancelAfter) Done() <-chan struct{} { c.asked(); return c.Context.Done() }

// TestServeRoutes_CanceledRequest cancels the first request of a page at every
// point, also while its options are read. The next visitor must get the full
// page, from a render of its own: nothing of the canceled request is stored.
func TestServeRoutes_CanceledRequest(t *testing.T) {
	workdir := writeServeValueProject(t, `[{name: VISIT, default: "0"}, {name: AREA, type: select, optional: true, options: {dataset: areas, valueColumn: region}}]`, "main",
		serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./nord.csv")+serveValueDoc("DataSet", "areas", "  query: SELECT region FROM sales")+serveValueDoc("LayoutPage", "main", "  children:\n"+boundTable))
	renders := 0
	server := newServeTestServer(t, workdir, func(cfg *serveRouteConfig) {
		cfg.PostDatasetHook = func(context.Context, []pipeline.DatasetPayload) error {
			renders++
			return nil
		}
	})
	for n := 1; ; n++ {
		route := serveValueRoutes[n%2]
		query := url.Values{"VISIT": {strconv.Itoa(n)}}
		base, cancel := context.WithCancel(context.Background())
		ctx := &cancelAfter{Context: base, cancel: cancel}
		ctx.left.Store(int64(n))
		_, _, err := server.routes[route](httpserver.WithRequestInfo(ctx, httpserver.RequestInfo{Path: route, RawQuery: query.Encode(), Query: query}))
		canceled := base.Err() != nil
		cancel()
		renders = 0
		if got := server.page(t, route, query); !strings.Contains(got, "NORDFILE") {
			t.Errorf("route %s, canceled at %d with error %v: the next page has no rows", route, n, err)
		}
		if canceled && renders != 1 {
			t.Errorf("route %s, canceled at %d with error %v: %d renders for the next page, want 1", route, n, err, renders)
		}
		if got := server.body(t, route, query); !strings.Contains(got, `"value":"Nord"`) {
			t.Errorf("route %s, canceled at %d with error %v: the next page has no options", route, n, err)
		}
		if canceled != (err != nil) {
			t.Errorf("route %s, canceled at %d: error = %v", route, n, err)
		}
		if !canceled {
			if err != nil || n < 10 {
				t.Errorf("request without a cancel: n = %d, error = %v", n, err)
			}
			return
		}
	}
}

// TestServeRoutes_NoOldRows has a DataSource whose path takes a parameter. A
// value without a file is an error, not the rows of the request before.
func TestServeRoutes_NoOldRows(t *testing.T) {
	unsetServeValueEnv(t)
	const params = `queryParams: [{name: REGION, default: EU}, {name: CITY, type: select, optional: true, options: {dataset: cities, valueColumn: category}}]`
	page := func(name, children string) string { return serveValueDoc("LayoutPage", name, "  children:\n"+children) }
	workdir := writeServeRoutes(t, "    /: {artefact: report, "+params+"}\n    /pages: {layoutPages: [main], "+params+"}\n    /bound: {layoutPages: [bound], "+params+"}\n    /options: {layoutPages: [text], "+params+"}\n",
		serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./${REGION}.csv")+
			serveValueDoc("DataSet", "rows", "  query: SELECT * FROM raw")+serveValueDoc("DataSet", "cities", "  query: SELECT category FROM raw")+
			page("main", rowsTable)+page("bound", boundTable)+page("text", "    - {kind: Text, spec: {value: x}}\n"))
	if err := os.WriteFile(filepath.Join(workdir, "EU.csv"), []byte("category,ac1\nBerlin,1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	server := newServeTestServer(t, workdir)
	for _, route := range []string{"/", "/pages", "/bound"} {
		if got := server.page(t, route, nil); !strings.Contains(got, "Berlin") {
			t.Errorf("route %s: missing the rows in:\n%s", route, got)
		}
		query := url.Values{"REGION": {"US"}}
		body, _, err := server.routes[route](httpserver.WithRequestInfo(context.Background(), httpserver.RequestInfo{Path: route, RawQuery: query.Encode(), Query: query}))
		if err == nil || !strings.Contains(err.Error(), "US.csv") || strings.Contains(err.Error()+string(body), "Berlin") {
			t.Errorf("route %s without a file: error = %v, want one with the name of the file", route, err)
		}
	}
	if got := server.body(t, "/options", nil); !strings.Contains(got, `"value":"Berlin"`) {
		t.Error("missing the option")
	}
	if got := server.body(t, "/options", url.Values{"REGION": {"US"}}); !strings.Contains(got, `"optionsFailed":true`) || strings.Contains(got, "Berlin") {
		t.Error("without a file: want failed options")
	}
}

// TestServeRoutes_LeftOutDataSource has a DataSource that the constraints leave
// out of a route. A visit to another route must not bring its rows back.
func TestServeRoutes_LeftOutDataSource(t *testing.T) {
	const options = `, queryParams: [{name: CITY, type: select, optional: true, options: {dataset: rows, valueColumn: region}}, {name: N, type: number, default: "1"}]`
	workdir := writeServeRoutes(t, "    /: {artefact: report, queryParams: [{name: VISIT, default: \"0\"}]}\n    /pages: {layoutPages: [main]}\n    /options: {layoutPages: [text]"+options+"}\n",
		constrained("DataSource", "raw", "[labels.team==a]", "  type: csv\n  path: ./nord.csv")+serveValueDoc("DataSet", "rows", "  query: SELECT * FROM raw")+
			serveValueDoc("LayoutPage", "main", "  children:\n"+rowsTable)+serveValueDoc("LayoutPage", "text", "  children:\n    - {kind: Text, spec: {value: x}}"))
	editServeFile(t, workdir, "live.yaml", "  name: dash\n", "  name: dash\n  labels: {team: b}\n")
	editServeFile(t, workdir, "report.yaml", "  name: report\n", "  name: report\n  labels: {team: a}\n")
	server := newServeTestServer(t, workdir)
	if got := server.page(t, "/", nil); !strings.Contains(got, "NORDFILE") {
		t.Fatalf("missing the rows in:\n%s", got)
	}
	if err := server.routeError("/pages"); err == nil {
		t.Error("the page has the rows of a DataSource that is not in its route")
	}
	for _, n := range []string{"1", "abc"} { // the page and the parameter form
		server.page(t, "/", url.Values{"VISIT": {n}})
		if got := server.body(t, "/options", url.Values{"N": {n}}); !strings.Contains(got, `"optionsFailed":true`) {
			t.Errorf("N=%s: the options have the rows of a DataSource that is not in the route", n)
		}
	}
}

// TestServeRoutes_CachedPage answers a page from the cache, without a statement
// on the DuckDB session that all requests share.
func TestServeRoutes_CachedPage(t *testing.T) {
	var session *duckdb.Session
	server := newServeTestServer(t, writeServeValueProject(t, "[]", "main", serveValueTable("  query: SELECT * FROM sales")),
		func(cfg *serveRouteConfig) { session = cfg.Session })
	for _, route := range serveValueRoutes {
		server.page(t, route, nil)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	for _, route := range serveValueRoutes {
		if got := server.page(t, route, nil); !strings.Contains(got, "Nord") {
			t.Errorf("route %s: missing the rows in:\n%s", route, got)
		}
	}
}

// TestCollectServeAssets_FailedDataSource has a page with an image and a
// DataSource whose file comes later. The server hands out the image.
func TestCollectServeAssets_FailedDataSource(t *testing.T) {
	workdir := writeServeValueProject(t, "[]", "main", serveValueDoc("Asset", "logo", "  type: image\n  mediaType: image/svg+xml\n  source: {localPath: ./logo.svg}")+
		serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./raw.csv")+
		serveValueDoc("LayoutPage", "main", "  children:\n"+boundTable+`    - {kind: Text, spec: {value: "![](asset:logo)"}}`))
	if err := os.WriteFile(filepath.Join(workdir, "logo.svg"), []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if files := serveAssetFiles(t, workdir); !slices.Equal(files, []string{"logo.svg", "logo.svg"}) {
		t.Errorf("assets = %v, want logo.svg of both routes", files)
	}
}
