package cli

import (
	"html"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/httpserver"
)

var serveAssetURLRe = regexp.MustCompile(`/assets/(?:files|fonts)/[^<\s'")]+`)

// assetURLs returns the addresses of the files that a page loads.
func (s *serveTestServer) assetURLs(t *testing.T, path string, query url.Values) []string {
	t.Helper()
	body := s.body(t, path, query)
	contextHTML, err := decodeServeContext(body)
	if err != nil {
		t.Fatal(err)
	}
	addresses := serveAssetURLRe.FindAllString(html.UnescapeString(body+contextHTML), -1)
	if len(addresses) == 0 {
		t.Fatalf("request %s %v: the page has no asset:\n%s", path, query, contextHTML)
	}
	slices.Sort(addresses)
	return slices.Compact(addresses)
}

// newServeAssetServer serves workdir over HTTP, as after a start that collected
// no asset.
func newServeAssetServer(t *testing.T, workdir string) (*serveTestServer, *httpserver.Server) {
	t.Helper()
	web := startServeTestServer(t)
	return newServeTestServer(t, workdir, func(cfg *serveRouteConfig) { cfg.Server = web }), web
}

// writeServeFiles writes files that hold their own name.
func writeServeFiles(t *testing.T, workdir string, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(workdir, name), []byte("file "+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// serveAsset is an Asset with a local file.
func serveAsset(name, kind, file string) string {
	return serveValueDoc("Asset", name, "  type: "+kind+"\n  mediaType: "+kind+"/x\n  source: {localPath: \"./"+file+"\"}")
}

// customerAsset is an image for the routes of one customer.
func customerAsset(customer, name, file string) string {
	return strings.Replace(serveAsset(name, "image", file), "\nspec:\n", "\n  constraints: [labels.customer=="+customer+"]\nspec:\n", 1)
}

// writeCustomerProject has the route / for the customer a and the route /pages
// for the customer b.
func writeCustomerProject(t *testing.T, manifests string) string {
	t.Helper()
	workdir := writeServeValueProject(t, textParam, "main", manifests)
	editServeFile(t, workdir, "report.yaml", "  name: report\n", "  name: report\n  labels: {customer: a}\n")
	editServeFile(t, workdir, "live.yaml", "  name: dash\n", "  name: dash\n  labels: {customer: b}\n")
	writeServeFiles(t, workdir, "a.svg", "b.svg", "c.svg", "x.svg")
	return workdir
}

// TestServeRoutes_AssetsAfterFailedRender has a page whose data comes later
// than the start. Its image is there with the first page that works.
func TestServeRoutes_AssetsAfterFailedRender(t *testing.T) {
	workdir := writeServeValueProject(t, "[]", "main", serveAsset("logo", "image", "logo.svg")+serveAsset("text", "font", "text.woff2")+
		serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./raw.csv")+serveValueDoc("DataSet", "rows", "  query: SELECT * FROM raw")+
		serveValueDoc("LayoutPage", "main", "  children:\n"+rowsTable+"    - {kind: Text, spec: {value: \"![](asset:logo)\"}}"))
	writeServeFiles(t, workdir, "logo.svg", "text.woff2")
	if files := serveAssetFiles(t, workdir); len(files) != 0 {
		t.Fatalf("the start collected %v, want nothing", files)
	}
	for _, route := range serveValueRoutes {
		server, web := newServeAssetServer(t, workdir)
		if err := os.RemoveAll(filepath.Join(workdir, "raw.csv")); err != nil {
			t.Fatal(err)
		}
		if err := server.routeError(route); err == nil {
			t.Fatalf("route %s: the page renders without its data", route)
		}
		writeServeCSV(t, workdir, "Berlin")
		want := map[string]string{"/assets/files/logo": "file logo.svg", "/assets/fonts/text": "file text.woff2"}
		addresses := server.assetURLs(t, route, nil)
		if len(addresses) != len(want) {
			t.Errorf("route %s: addresses = %v", route, addresses)
		}
		for _, address := range addresses {
			if status, _, body := getServeData(t, web, address); status != http.StatusOK || body != want[address] {
				t.Errorf("route %s: GET %s = %d %q, want %q", route, address, status, body, want[address])
			}
		}
	}
}

// TestServeRoutes_AssetsOfEachVisitor renders pages that show different
// files under one asset name, and reads the files of all pages afterwards.
func TestServeRoutes_AssetsOfEachVisitor(t *testing.T) {
	type visit struct {
		path, note, file string
	}
	byNote := []visit{{"/", "a", "a.svg"}, {"/", "b", "b.svg"}, {"/pages", "a", "a.svg"}, {"/pages", "c", "c.svg"}, {"/pages", "", "x.svg"}}
	page := serveValueText(`"![](asset:logo) ${NOTE}"`)
	for _, tt := range []struct {
		name, manifests string
		visits          []visit
	}{
		{"value in the path", page + serveAsset("logo", "image", "${NOTE}.svg"), byNote},
		{"value in the path of a font", serveValueText("x") + serveAsset("logo", "font", "${NOTE}.svg"), byNote},
		{"two of one name", page + customerAsset("a", "logo", "a.svg") + customerAsset("b", "logo", "b.svg"), []visit{{"/", "a", "a.svg"}, {"/pages", "a", "b.svg"}}},
		{"value in the name", page + customerAsset("a", "${NOTE:photo}", "a.svg") + customerAsset("b", "logo", "b.svg"), []visit{{"/pages", "logo", "b.svg"}, {"/", "logo", "a.svg"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			unsetServeValueEnv(t)
			workdir := writeCustomerProject(t, tt.manifests)
			server, web := newServeAssetServer(t, workdir)

			addresses := make([]string, len(tt.visits))
			for range 2 { // the second time from the cache
				for i, v := range tt.visits {
					query := url.Values{}
					if v.note != "" {
						query.Set("NOTE", v.note)
					}
					found := server.assetURLs(t, v.path, query)
					if len(found) != 1 {
						t.Fatalf("%v: addresses = %v, want one", v, found)
					}
					addresses[i] = found[0]
				}
			}
			for i, v := range tt.visits {
				if status, _, body := getServeData(t, web, addresses[i]); status != http.StatusOK || body != "file "+v.file {
					t.Errorf("%v: GET %s = %d %q", v, addresses[i], status, body)
				}
			}
		})
	}
}

// TestCollectServeAssets_Defaults reads the images of a page from another
// process, which has rendered nothing since its start. It has the files of the
// defaults, also at the address with the name that a manifest can write out.
func TestCollectServeAssets_Defaults(t *testing.T) {
	unsetServeValueEnv(t)
	workdir := writeCustomerProject(t, serveValueText(`"![](asset:logo) ![](asset:photo)"`)+
		customerAsset("a", "logo", "a.svg")+customerAsset("b", "logo", "b.svg")+serveAsset("photo", "image", "${NOTE}.svg")+
		customerAsset("a", "${NOTE:photo}", "a.svg")+customerAsset("b", "x", "b.svg"))
	server, web := newServeTestServer(t, workdir), startServeTestServer(t)
	web.SetLocalAssets(newServeTestServer(t, workdir).setup.collectAssets(t.Context()))
	for route, logo := range map[string]string{"/": "file a.svg", "/pages": "file b.svg"} {
		var files []string
		for _, address := range server.assetURLs(t, route, nil) {
			_, _, body := getServeData(t, web, address)
			files = append(files, body)
		}
		slices.Sort(files)
		if want := []string{logo, "file x.svg"}; !slices.Equal(slices.Compact(files), want) {
			t.Errorf("route %s: files = %q, want %q", route, files, want)
		}
	}
	// The Asset x keeps its address, although the default gives another one its name.
	for name, want := range map[string]string{"photo": "file x.svg", "x": "file b.svg"} {
		if _, _, body := getServeData(t, web, "/assets/files/"+name); body != want {
			t.Errorf("Asset %s: body = %q, want %q", name, body, want)
		}
	}
}
