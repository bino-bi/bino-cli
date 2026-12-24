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
// point. The next visitor must get the full page.
func TestServeRoutes_CanceledRequest(t *testing.T) {
	workdir := writeServeValueProject(t, `[{name: VISIT, default: "0"}]`, "main",
		serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./nord.csv")+serveValueDoc("LayoutPage", "main", "  children:\n"+boundTable))
	server := newServeTestServer(t, workdir)
	for n := 1; ; n++ {
		route := serveValueRoutes[n%2]
		query := url.Values{"VISIT": {strconv.Itoa(n)}}
		base, cancel := context.WithCancel(context.Background())
		ctx := &cancelAfter{Context: base, cancel: cancel}
		ctx.left.Store(int64(n))
		_, _, err := server.routes[route](httpserver.WithRequestInfo(ctx, httpserver.RequestInfo{Path: route, RawQuery: query.Encode(), Query: query}))
		canceled := base.Err() != nil
		cancel()
		if got := server.page(t, route, query); !strings.Contains(got, "NORDFILE") {
			t.Errorf("route %s, canceled at %d with error %v: the next page has no rows", route, n, err)
		}
		if !canceled {
			if err != nil || n < 10 {
				t.Errorf("request without a cancel: n = %d, error = %v", n, err)
			}
			return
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
