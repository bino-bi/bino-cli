package cli

import (
	"cmp"
	"context"
	"errors"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// serveLinksManifests is an app that has every kind of address on its pages.
// No route or title is a path, so a path in a page is an address.
const serveLinksManifests = `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: dash}
spec:
  title: Dash
  routes:
    /: {title: Home, artefact: report}
    /regions: {title: Regions, layoutPages: main, queryParams: [{name: REGION, default: EU}]}
    /reports/q1: {title: Quarter, layoutPages: main, queryParams: [{name: NEEDED}]}
    /broken: {title: Broken, layoutPages: broken}
  pwa:
    name: Dash
    shortName: Dash
    themeColor: "#0B5FFF"
    icons: [{asset: logo, sizes: 512x512}]
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: report}
spec: {title: Report, filename: report.pdf, language: en, layoutPages: main}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: main}
spec:
  titleBusinessUnit: "[Unit](/regions)"
  messageText: "See [regions](/regions?REGION=US&x=1#top) or <a href='/'>home</a>"
  messageImage: /assets/files/logo
  children:
    - kind: Text
      spec:
        dataset: rows
        value: |
          [Regions](/regions) [page](https://example.com/regions) [other host](//example.com/x) [below](#below) [next](next)
          ![Logo](asset:logo) ![Scoped](asset:@acme/kit/logo)

          <p><img alt="${data.rows[0].region}" src="/assets/files/logo"> <a href='/reports/q1?NEEDED=1'>Quarter</a></p>

          Write ` + "`<a href=\"/regions\">`" + ` for a link.
    - kind: Table
      spec: {dataset: "$sales"}
    - kind: LayoutCard
      spec:
        titleBusinessUnit: "[Card](/regions)"
        titleImage: /assets/files/logo
        children: [{kind: Image, spec: {source: /assets/files/logo}}]
    - kind: Tree
      spec:
        nodes:
          - {id: a, kind: Label, spec: {value: "<a href='/regions'>Label</a>"}}
          - {id: b, kind: Image, spec: {source: /assets/files/logo}}
        edges: [{from: a, to: b}]
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: broken}
spec:
  children: [{kind: Table, spec: {dataset: "$gone"}}]
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: sales}
spec: {type: csv, path: ./sales.csv}
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: gone}
spec: {type: csv, path: ./gone.csv}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: rows}
spec: {query: "SELECT region, region AS category, amount AS ac1 FROM sales ORDER BY region"}
---
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata: {name: logo}
spec: {type: image, mediaType: image/svg+xml, source: {localPath: ./logo.svg}}
---
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata: {name: "@acme/kit/logo"}
spec: {type: image, mediaType: image/svg+xml, source: {localPath: ./logo.svg}}
---
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata: {name: text}
spec: {type: font, mediaType: font/woff2, source: {localPath: ./text.woff2}}
`

func writeServeLinksProject(t *testing.T) string {
	t.Helper()
	workdir := t.TempDir()
	writeFiles(t, workdir, map[string]string{
		"main.yaml":  serveLinksManifests,
		"sales.csv":  "region,amount\nEU,5\nUS,2\n",
		"logo.svg":   "<svg/>",
		"text.woff2": "font",
	})
	return workdir
}

// serveLinksOptions adds the web app and the files of a plugin, as the command does.
func serveLinksOptions(t *testing.T, dataMode string) func(*serveRouteConfig) {
	return func(cfg *serveRouteConfig) {
		pwa, err := serve.BuildPWAContent(cfg.LiveArtefact, cfg.BaseDocs, cfg.EngineVersion)
		if err != nil {
			t.Fatal(err)
		}
		cfg.PWA = pwa
		cfg.PluginOptions = applyServeDataMode(&render.PluginOptions{
			ExtraHeadMarkup: "<script src=\"/plugins/demo/chart.js\"></script>\n<script src=\"https://example.com/lib.js\"></script>\n",
		}, dataMode)
	}
}

var (
	serveReadAtRe  = regexp.MustCompile(`"readAt":"[^"]*"`)
	serveErrorIDRe = regexp.MustCompile(`"id":"[0-9a-f]{8}"`)
)

// The pages of a server without a base path do not change. The golden files
// have the report and its rows decoded, and fixed texts for the time, the ID,
// the path of the project and the version of the web files.
func TestServeServer_GoldenPages(t *testing.T) {
	workdir := writeServeLinksProject(t)
	for _, tt := range []struct {
		name, dataMode, target string
		status                 int
	}{
		{"artefact", render.DataModeInline, "/", http.StatusOK},
		{"layout_pages", render.DataModeURL, "/regions?REGION=US", http.StatusOK},
		{"form", render.DataModeInline, "/reports/q1?x=1", http.StatusBadRequest},
		{"not_found", render.DataModeInline, "/unknown/page", http.StatusNotFound},
		{"failed", render.DataModeInline, "/broken", http.StatusInternalServerError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := startServeProject(t, workdir, serveLinksOptions(t, tt.dataMode))
			page := serveGet(t, srv, tt.target)
			if page.status != tt.status {
				t.Fatalf("status = %d, want %d", page.status, tt.status)
			}
			report, err := decodeServeContext(page.body)
			if err != nil {
				t.Fatal(err)
			}
			report = serveAnyDatasetRe.ReplaceAllStringFunc(report, func(data string) string {
				payload := serveAnyDatasetRe.FindStringSubmatch(data)[1]
				if rows, err := decodeServeInlinePayload(payload); err == nil {
					return strings.Replace(data, payload, rows, 1)
				}
				return data
			})
			got := serveContextB64Re.ReplaceAllLiteralString(page.body, `"initialContextBase64":""`) + "\n<!-- report -->\n" + report
			got = serveReadAtRe.ReplaceAllString(got, `"readAt":"TIME"`)
			got = serveErrorIDRe.ReplaceAllString(got, `"id":"ID"`)
			got = strings.ReplaceAll(got, workdir, "WORKDIR")
			got = strings.ReplaceAll(got, web.AssetsVersion(), "ASSETS")
			file := filepath.Join("testdata", "serve_pages", tt.name+".html")
			if os.Getenv("BINO_UPDATE_GOLDEN") != "" {
				if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("the page is not the one in %s, got:\n%s", file, got)
			}
		})
	}
}

// The path comes from the flag or from [serve.args] of bino.toml.
func TestSetServeBasePath(t *testing.T) {
	for _, tt := range []struct {
		name, want, err string
		flag, toml      []string // none or one
	}{
		{name: "default"},
		{name: "flag", flag: []string{"/dash/"}, want: "/dash"},
		{name: "bino.toml", toml: []string{"/dash"}, want: "/dash"},
		{name: "flag before bino.toml", flag: []string{"/sales"}, toml: []string{"/dash"}, want: "/sales"},
		{name: "empty flag before bino.toml", flag: []string{""}, toml: []string{"/dash"}},
		{name: "no path", flag: []string{"dash"}, err: "must be a path like /dash"},
		{name: "a route begins with it", toml: []string{"/regions"}, err: `route "/regions" begins with it`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newServeCommand()
			for _, value := range tt.flag {
				if err := cmd.Flags().Set("base-path", value); err != nil {
					t.Fatal(err)
				}
			}
			args := pathutil.CommandArgs{}
			for _, value := range tt.toml {
				args["base-path"] = value
			}
			flag, err := cmd.Flags().GetString("base-path")
			if err != nil {
				t.Fatal(err)
			}
			live := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Routes: map[string]config.LiveRouteSpec{"/": {}, "/regions": {}}}}
			err = setServeBasePath(pathutil.NewArgResolver(cmd, args, logx.Nop().Infof), flag, &live)
			if tt.err != "" {
				var configErr *exitError
				if !errors.As(err, &configErr) || configErr.kind != ErrorKindConfig || !strings.Contains(err.Error(), tt.err) {
					t.Errorf("error = %v, want a configuration error with %q", err, tt.err)
				}
				return
			}
			if err != nil || live.BasePath != tt.want {
				t.Errorf("base path = %q (%v), want %q", live.BasePath, err, tt.want)
			}
		})
	}
}

// startServeBelow serves the project below basePath, as the command does.
func startServeBelow(t *testing.T, workdir, basePath, dataMode string) *httpserver.Server {
	t.Helper()
	cache := t.TempDir()
	writeFiles(t, cache, map[string]string{"bn-template-engine/v1.0.0/bn-template-engine.esm.js": "// engine"})
	serverConfig := serveServerConfig("127.0.0.1:0", cache, logx.Nop())
	serverConfig.BasePath = basePath
	srv, err := httpserver.New(serverConfig)
	if err != nil {
		t.Fatal(err)
	}
	srv.SetPluginAssets(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/plugins/demo/chart.js" {
			http.NotFound(w, r)
		}
	}))
	srv.SetContentRoutes(newServeTestServer(t, workdir, func(cfg *serveRouteConfig) {
		if err := cfg.LiveArtefact.SetBasePath(basePath); err != nil {
			t.Fatal(err)
		}
		cfg.Server = srv
	}, serveLinksOptions(t, dataMode)).routes)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Start(ctx) }()
	return srv
}

// startServeProxy is a host that has the app at address below basePath and
// nothing else.
func startServeProxy(t *testing.T, address, basePath string, removes bool) *httptest.Server {
	t.Helper()
	target, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	var app http.Handler = &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) { r.SetURL(target) }}
	if removes {
		app = http.StripPrefix(basePath, app)
	}
	mux := http.NewServeMux()
	mux.Handle(basePath, app)
	mux.Handle(basePath+"/", app)
	proxy := httptest.NewServer(mux)
	t.Cleanup(proxy.Close)
	return proxy
}

var (
	// A path in quotes, in a tag or in url(). In the pages of
	// serveLinksManifests each of them is an address.
	serveAddressRe = regexp.MustCompile(`["'>(](/[^"'<>()\s]*)`)
	serveCSSFontRe = regexp.MustCompile(`url\('(\.\./[^']*)'\)`)
)

// Every address below a base path has it, and leads to the app through a proxy
// that removes the path and through one that keeps it.
func TestServeServer_BasePath(t *testing.T) {
	workdir := writeServeLinksProject(t)
	// Of the addresses, these do not answer with 200.
	statuses := map[string]int{
		"/dash/reports/q1":     http.StatusBadRequest,
		"/dash/reports/q1?x=1": http.StatusBadRequest,
		"/dash/broken":         http.StatusInternalServerError,
		"/dash/unknown/page":   http.StatusNotFound,
	}
	for _, tt := range []struct {
		name, dataMode string
		removes        bool
	}{
		{"removes the path", render.DataModeInline, true},
		{"keeps the path", render.DataModeInline, false},
		{"removes the path, url mode", render.DataModeURL, true},
		{"keeps the path, url mode", render.DataModeURL, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			proxy := startServeProxy(t, startServeBelow(t, workdir, "/dash", tt.dataMode).URL(), "/dash", tt.removes)
			get := func(path string) (status int, body string) {
				t.Helper()
				req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, proxy.URL+path, http.NoBody)
				if err != nil {
					t.Fatal(err)
				}
				resp, err := proxy.Client().Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				raw, err := io.ReadAll(resp.Body)
				if err != nil {
					t.Fatal(err)
				}
				return resp.StatusCode, string(raw)
			}

			found := map[string]bool{}
			collect := func(from, text string) {
				t.Helper()
				for _, m := range serveAddressRe.FindAllStringSubmatch(text, -1) {
					addr := html.UnescapeString(m[1]) // a report has the & of a link escaped twice
					if strings.HasPrefix(addr, "//example.com/") || strings.HasPrefix(addr, workdir) {
						continue // another host, or the file that a component comes from
					}
					if !strings.HasPrefix(addr, "/dash/") || strings.HasPrefix(addr, "/dash/dash") {
						t.Errorf("%s has the address %s", from, addr)
					}
					found[addr] = true
				}
			}

			for target, currentURL := range map[string]string{
				"/dash":                     "/dash/",
				"/dash/":                    "/dash/",
				"/dash/regions/?REGION=US":  "/dash/regions?REGION=US",
				"/dash/reports/q1?NEEDED=1": "/dash/reports/q1?NEEDED=1",
				"/dash/reports/q1?x=1":      "/dash/reports/q1?x=1",
				"/dash/broken":              "/dash/broken",
				"/dash/unknown/page":        "/dash/unknown/page",
			} {
				for _, visit := range []string{"", ", from the cache"} {
					_, page := get(target)
					m := serveConfigRe.FindStringSubmatch(page)
					if m == nil {
						t.Fatalf("no config in %s:\n%s", target, page)
					}
					if want := `"currentURL":"` + currentURL + `"`; !strings.Contains(m[1], want) {
						t.Errorf("%s: no %s in %s", target, want, m[1])
					}
					if want := `"routes":{"/dash/":"Home","/dash/broken":"Broken","/dash/regions":"Regions","/dash/reports/q1":"Quarter"}`; !strings.Contains(m[1], want) {
						t.Errorf("%s: no %s in %s", target, want, m[1])
					}
					report, err := decodeServeContext(page)
					if err != nil {
						t.Fatal(err)
					}
					collect(target+visit, page)
					collect("the report of "+target+visit, html.UnescapeString(report))
				}
			}
			for _, file := range []string{"/dash/manifest.webmanifest", "/dash/sw.js", "/dash/__bino/shared/tokens.css", "/dash/__bino/shared/fonts.css", "/dash/__bino/serve/serve.css"} {
				_, body := get(file)
				collect(file, body)
				for _, m := range serveCSSFontRe.FindAllStringSubmatch(body, -1) {
					found[path.Join(path.Dir(file), m[1])] = true
				}
			}

			for _, want := range []string{
				"/dash/cdn/bn-template-engine/v1.0.0/bn-template-engine.esm.js",
				"/dash/plugins/demo/chart.js",
				"/dash/assets/fonts/text",
				"/dash/__bino/static/fonts/ibm-plex-mono-latin-400-normal.woff2",
				"/dash/assets/files/logo",
				"/dash/assets/files/@acme%2Fkit%2Flogo",
				"/dash/regions",
				"/dash/regions?REGION=US&x=1#top",
				"/dash/sw.js",
				"/dash/manifest.webmanifest",
			} {
				if !found[want] {
					t.Errorf("no page has the address %s", want)
				}
			}
			hasData := false
			for addr := range found {
				hasData = hasData || strings.HasPrefix(addr, "/dash/__bino/data/datasource/sales?hash=")
				want := cmp.Or(statuses[addr], http.StatusOK)
				if status, _ := get(addr); status != want {
					t.Errorf("GET %s = %d, want %d", addr, status, want)
				}
			}
			if hasData != (tt.dataMode == render.DataModeURL) {
				t.Errorf("a page has a data address: %v", hasData)
			}
			for file, want := range map[string]string{"/dash/assets/files/logo": "<svg/>", "/dash/assets/fonts/text": "font"} {
				if _, body := get(file); body != want {
					t.Errorf("GET %s = %q, want %q", file, body, want)
				}
			}
			if status, _ := get("/dash/healthz"); status != http.StatusOK {
				t.Errorf("GET /dash/healthz = %d", status)
			}
			if status, _ := get("/dash/dash/healthz"); !tt.removes && status != http.StatusNotFound {
				t.Errorf("GET /dash/dash/healthz = %d, want 404", status)
			}
		})
	}
}

// The file of an Asset that takes a request value has a generated name.
func TestServeServer_BasePathOfRequestAssets(t *testing.T) {
	unsetServeValueEnv(t)
	workdir := writeCustomerProject(t, serveValueText(`"![](asset:logo) ${NOTE}"`)+serveAsset("logo", "image", "${NOTE}.svg"))
	srv := startServeBelow(t, workdir, "/dash", render.DataModeInline)
	for _, note := range []string{"a", "b", "a"} { // the last one from the cache
		report, err := decodeServeContext(serveGet(t, srv, "/dash/pages?NOTE="+note).body)
		if err != nil {
			t.Fatal(err)
		}
		address := "/dash" + serveAssetURLRe.FindString(html.UnescapeString(report))
		if address == "/dash/assets/files/logo" || strings.Count(report, address) != strings.Count(report, "/assets/files/") {
			t.Errorf("NOTE=%s: not every image has a generated name below /dash:\n%s", note, report)
		}
		if status, _, body := getServeData(t, srv, address); status != http.StatusOK || body != "file "+note+".svg" {
			t.Errorf("NOTE=%s: GET %s = %d %q", note, address, status, body)
		}
	}
}
