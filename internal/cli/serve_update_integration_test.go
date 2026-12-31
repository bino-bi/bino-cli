//go:build integration

package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

var serveVersionRe = regexp.MustCompile(`,"version":"[^"]*"`)

// serveOldThenNew serves an app that can be installed. First it is like
// v0.138.1: its script and service worker, no ?v= in the addresses and no
// version in the page data. After update it is the app of today. Only the
// service worker stays the old one: a browser looks for a new one after it has
// loaded a page.
func serveOldThenNew(t *testing.T, layout string) (address string, update func()) {
	t.Helper()
	old := map[string][]byte{}
	for path, file := range map[string]string{"/sw.js": "sw.js", "/__bino/static/serve.js": "serve.js"} {
		content, err := os.ReadFile("testdata/serve_v0.138.1/" + file)
		if err != nil {
			t.Fatal(err)
		}
		old[path] = content
	}
	var updated atomic.Bool
	routes := map[string]config.LiveRouteSpec{
		"/a": {Title: "A", QueryParams: []config.LiveQueryParamSpec{{Name: "REGION", Optional: true}}},
		"/b": {Title: "B"}, "/form": {Title: "Form", QueryParams: []config.LiveQueryParamSpec{{Name: "NEEDED"}}}, "/broken": {Title: "Broken"},
	}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Title: "App", Shell: config.ShellSpec{Layout: layout, View: "paged"}, Routes: routes, PWA: &config.PWASpec{Name: "App", ShortName: "App"}}}
	mux := http.NewServeMux()
	assets := web.Handler("/__bino/")
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if content, ok := old[r.URL.Path]; ok && (r.URL.Path == "/sw.js" || !updated.Load()) {
			w.Header().Set("Content-Type", "text/javascript")
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(content)
			return
		}
		assets.ServeHTTP(w, r)
	})
	for path, route := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			var page []byte
			status := http.StatusOK
			got := serve.ValidateAndMergeQueryParams(route, r.URL.Query())
			switch {
			case path == "/broken":
				status = http.StatusInternalServerError
				page = serve.BuildErrorHTML(artefact, path, route, r.URL.RawQuery, nil, serve.PageError{Status: status, ID: "1a2b3c4d"}, "v1")
			case !got.IsValid():
				status = http.StatusBadRequest
				page = serve.BuildMissingParamsHTML(artefact, path, route, r.URL.RawQuery, nil, got.MissingNames, got.Invalid, serve.DatasetOptions{}, "v1")
			default:
				page = serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(`<bn-context><bn-layout-page><p id="r">`+route.Title+" "+got.Params["REGION"]+`</p></bn-layout-page><bn-layout-page><p>2</p></bn-layout-page></bn-context>`),
					artefact, path, route, r.URL.RawQuery, nil, serve.DatasetOptions{}, time.Time{}, "v1")
			}
			if !updated.Load() {
				page = serveVersionRe.ReplaceAll([]byte(strings.ReplaceAll(string(page), web.VersionQuery(), "")), nil)
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(status)
			_, _ = w.Write(page)
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL, func() { updated.Store(true) }
}

// openOldServe opens the app of v0.138.1 with its service worker, that has the
// script in its cache.
func openOldServe(t *testing.T, address string) context.Context {
	t.Helper()
	ctx, _ := a11yBrowser(t, address+"/a", 1200)
	waitTrue(ctx, t, `!!navigator.serviceWorker.controller`)
	if err := chromedp.Do(ctx, chromedp.Navigate(address+"/a")); err != nil {
		t.Fatal(err)
	}
	waitPage(ctx, t, "/a", "A | App", "", "A ")
	waitTrue(ctx, t, `(caches.match('/__bino/static/serve.js').then(r => { window.hasScript = !!r; }), window.hasScript === true)`)
	if evalJS[bool](ctx, t, serveIsNewJS) {
		t.Fatal("the page has the script of today, want the one of v0.138.1")
	}
	return ctx
}

const (
	pagesInViewJS = `[...document.querySelectorAll('bn-context:not(.bino-old) > bn-layout-page p')].filter(p => p.checkVisibility({visibilityProperty: true})).length`

	serveIsNewJS = `!!document.querySelector('bino-serve-shell').shadowRoot.querySelector('bino-menu')`
	oldPanelJS   = serveShellJS + `.querySelector('bino-control-panel').shadowRoot`
)

// The worker of v0.138.1 answers the web files from its cache by address. The
// new page has new addresses, so it gets the new script.
func TestIntegration_ServeUpdateOldWorker(t *testing.T) { eachLayout(t, testServeUpdateOldWorker) }

func testServeUpdateOldWorker(t *testing.T, layout string) {
	address, update := serveOldThenNew(t, layout)
	ctx := openOldServe(t, address)
	update()
	if err := chromedp.Do(ctx, chromedp.Navigate(address+"/a")); err != nil {
		t.Fatal(err)
	}
	waitPage(ctx, t, "/a", "A | App", "", "A ")
	if !evalJS[bool](ctx, t, serveIsNewJS) {
		t.Error("the new page has the script of v0.138.1")
	}
	evalVoid(ctx, t, `fetch('/__bino/static/serve.js').then(r => r.text()).then(text => { window.byOldAddress = text.length; })`)
	old, err := os.ReadFile("testdata/serve_v0.138.1/serve.js")
	if err != nil {
		t.Fatal(err)
	}
	if got := evalJS[int](ctx, t, `window.byOldAddress`); got != len([]rune(string(old))) {
		t.Errorf("the worker has a script with %d characters at the old address, want the %d of v0.138.1. The test does not use the old worker", got, len([]rune(string(old))))
	}
	clickRoute(ctx, t, "B")
	waitPage(ctx, t, "/b", "B | App", "", "B ")
	if got := evalJS[int](ctx, t, pagesInViewJS); got != 1 {
		t.Errorf("%d pages in view, want the first one", got)
	}
}

// A tab that was open during the update has the script of v0.138.1. It reads the
// page data of the new server, and shows all pages of a report.
func TestIntegration_ServeUpdateOldTab(t *testing.T) { eachLayout(t, testServeUpdateOldTab) }

func testServeUpdateOldTab(t *testing.T, layout string) {
	address, update := serveOldThenNew(t, layout)
	ctx := openOldServe(t, address)
	evalVoid(ctx, t, `window.sameTab = true`)
	update()
	clickOld := func(title string) {
		t.Helper()
		evalVoid(ctx, t, `[...`+oldPanelJS+`.querySelectorAll('.route-list a')].find(a => a.textContent === '`+title+`').click()`)
	}
	for _, step := range []struct {
		do   func()
		want []string
	}{
		{func() { clickOld("B") }, []string{"/b", "B | App", "", "B "}},
		{func() { navigate(ctx, t, "/a?REGION=EU") }, []string{"/a?REGION=EU", "A | App", "", "A EU"}},
		{func() { clickOld("Form") }, []string{"/form", "Form | App", serveMissingText, ""}},
		{func() { clickOld("Broken") }, []string{"/broken", "Broken | App", serveBrokenText, ""}},
		{func() { evalVoid(ctx, t, `history.go(-2)`) }, []string{"/a?REGION=EU", "A | App", "", "A EU"}},
	} {
		step.do()
		waitPage(ctx, t, step.want...)
		title, _, _ := strings.Cut(step.want[1], " | ")
		waitTrue(ctx, t, oldPanelJS+`.querySelector('.active a').textContent === '`+title+`'`)
	}
	if got := evalJS[string](ctx, t, oldPanelJS+`.querySelector('#param-REGION').value`); got != "EU" {
		t.Errorf("REGION = %q, want EU", got)
	}
	if got := evalJS[int](ctx, t, pagesInViewJS); got != 2 {
		t.Errorf("%d pages in view, want 2", got)
	}
	if evalJS[bool](ctx, t, serveIsNewJS+` || !window.sameTab`) {
		t.Error("the tab was loaded again, so the old script was not tested")
	}
}
