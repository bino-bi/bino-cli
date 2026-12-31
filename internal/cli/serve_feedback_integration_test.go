//go:build integration

package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// serveTallPages serves /a, /b and /form with two pages each. A request with
// WAIT waits until the client stops it and is counted then, with WAIT=page only
// one for a whole page. version is the version of the engine.
func serveTallPages(t *testing.T, layout string) (srv *httptest.Server, version *atomic.Value, stopped *atomic.Int32) {
	t.Helper()
	version, stopped = &atomic.Value{}, &atomic.Int32{}
	version.Store("v1")
	eu := "EU"
	params := []config.LiveQueryParamSpec{
		{Name: "REGION", Type: "select", Default: &eu, Options: &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "EU"}, {Value: "US"}}}},
		{Name: "WAIT", Optional: true},
	}
	routes := map[string]config.LiveRouteSpec{
		"/a": {Title: "Page A", QueryParams: params}, "/b": {Title: "Page B", QueryParams: params},
		"/form": {Title: "Form", QueryParams: []config.LiveQueryParamSpec{{Name: "NEEDED"}}},
	}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Title: "App", Shell: config.ShellSpec{Layout: layout, View: "fluent"}, Routes: routes}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	for path, route := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			engine := version.Load().(string)
			if wait := r.URL.Query().Get("WAIT"); wait != "" && (wait != "page" || r.Header.Get("X-Requested-With") == "") {
				<-r.Context().Done()
				stopped.Add(1)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			got := serve.ValidateAndMergeQueryParams(route, r.URL.Query())
			if !got.IsValid() {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write(serve.BuildMissingParamsHTML(artefact, path, route, r.URL.RawQuery, nil, got.MissingNames, got.Invalid, serve.DatasetOptions{}, engine))
				return
			}
			contextHTML := fmt.Sprintf(`<bn-context><bn-layout-page style="display: block; width: 600px; height: 800px"><p id="r">%s %s</p></bn-layout-page>`+
				`<bn-layout-page style="display: block; width: 500px; height: 700px">2</bn-layout-page></bn-context>`, route.Title, got.Params["REGION"])
			_, _ = w.Write(serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(contextHTML), artefact, path, route, r.URL.RawQuery, nil, serve.DatasetOptions{}, time.Time{}, engine))
		})
	}
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, version, stopped
}

const (
	serveShellJS  = `document.querySelector('bino-serve-shell').shadowRoot`
	serveOutletJS = serveShellJS + `.querySelector('#outlet')`
)

// openTallPage opens a page of serveTallPages and scrolls the report by 300 px.
func openTallPage(ctx context.Context, t *testing.T, address string) {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.Navigate(address)); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, `!!document.querySelector('#r') && `+serveOutletJS+`.scrollHeight > 1500`)
	evalVoid(ctx, t, serveOutletJS+`.scrollTop = 300`)
}

// What the reader sees while a page loads, with the time after the click.
func TestIntegration_ServeShellFeedback(t *testing.T) {
	srv, _, stopped := serveTallPages(t, "")
	ctx, _ := a11yBrowser(t, srv.URL+"/a", 1300)
	// Each fact is noted when it is true for the first time.
	const watch = `(facts => {
		const start = performance.now(), status = ` + statusJS + `, root = ` + serveShellJS + `;
		const report = document.querySelector('bn-context');
		window.times = {};
		window.watch = setInterval(() => {
			const now = {
				control: ` + activeJS + ` + ' ' + ` + filterTextsJS + `.split(',')[0],
				line: root.querySelector('#progress')?.offsetHeight === 3,
				pale: Number(getComputedStyle(report).opacity) < 0.9 && Number(getComputedStyle(report).opacity) > 0.5,
				frame: root.querySelector('#frame').matches('.shown') && getComputedStyle(root.querySelector('#frame')).opacity === '1',
				text: status.querySelector('[role=status][aria-live=polite]').textContent.trim(),
				cancel: !!status.querySelector('button'),
			};
			for (const [fact, value] of Object.entries(facts)) if (now[fact] === value && !(fact in times)) times[fact] = performance.now() - start;
		}, 5);
	})`
	type times struct{ Control, Line, Pale, Frame, Text, Cancel float64 }
	for _, tt := range []struct {
		name, to, facts string
		pale, frame     bool
	}{
		{"filter", "/a?REGION=US&WAIT=1", `{control: 'Page A US', line: true, pale: true, frame: true, text: 'Loading Page A.', cancel: true}`, true, false},
		{"route", "/b?WAIT=1", `{control: 'Page B EU', line: true, pale: true, frame: true, text: 'Loading Page B.', cancel: true}`, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			openTallPage(ctx, t, srv.URL+"/a")
			page := evalJS[[]float64](ctx, t, `(b => [b.left, b.top + 300, b.width, b.height].map(Math.round))(document.querySelector('bn-layout-page').getBoundingClientRect())`)
			evalVoid(ctx, t, watch+`(`+tt.facts+`); document.querySelector('bino-serve-shell')._navigateTo('`+tt.to+`')`)
			waitTrue(ctx, t, `'cancel' in window.times`)
			evalVoid(ctx, t, `clearInterval(window.watch)`)
			got := evalJS[times](ctx, t, `({Control: times.control, Line: times.line, Pale: times.pale || 0, Frame: times.frame || 0, Text: times.text, Cancel: times.cancel})`)
			inTime := func(what string, at, from, to float64) {
				t.Helper()
				if at < from || at > to {
					t.Errorf("%s after %.0f ms, want %.0f to %.0f", what, at, from, to)
				}
			}
			inTime("the control", got.Control, 0, got.Line)
			inTime("the line", got.Line, 95, 1100)
			inTime("the text", got.Text, 595, 1600)
			inTime("Cancel", got.Cancel, 2995, 4000)
			if (got.Pale > 0) != tt.pale || (got.Frame > 0) != tt.frame {
				t.Errorf("pale after %.0f ms, empty page after %.0f ms, want pale %t, empty page %t", got.Pale, got.Frame, tt.pale, tt.frame)
			}
			if text := evalJS[string](ctx, t, statusJS+`.querySelector('p').textContent`); text != "Loading "+map[bool]string{true: "Page A", false: "Page B"}[tt.pale]+". This takes longer than usual." {
				t.Errorf("text after 3 s = %q", text)
			}
			if tt.frame {
				frame := evalJS[[]float64](ctx, t, `(b => [b.left, b.top, b.width, b.height].map(Math.round))(`+serveShellJS+`.querySelector('#frame > div').getBoundingClientRect())`)
				if fmt.Sprint(frame) != fmt.Sprint(page) {
					t.Errorf("the empty page is at %v, want %v like the first page", frame, page)
				}
				checkText(ctx, t, "color of the empty page", `getComputedStyle(`+serveShellJS+`.querySelector('#frame > div')).backgroundColor`, "rgb(255, 255, 255)")
				if evalJS[string](ctx, t, serveShellJS+`.querySelector('#frame').textContent`) != "" || !evalJS[bool](ctx, t, serveOutletJS+`.inert`) {
					t.Error("the empty page has a text or the report under it can be used")
				}
			}

			before := stopped.Load()
			evalVoid(ctx, t, statusJS+`.querySelector('button').click()`)
			waitTrue(ctx, t, loadedJS)
			state := evalJS[string](ctx, t, `[location.pathname + location.search, document.querySelector('#r').textContent, `+activeJS+`,
				`+filterTextsJS+`, getComputedStyle(document.querySelector('bn-context')).opacity, `+serveOutletJS+`.scrollTop, `+serveOutletJS+`.inert,
				!!`+serveShellJS+`.querySelector('#progress'), `+statusJS+`.textContent.trim(), document.querySelectorAll('.bino-missing-params-banner').length].join(' | ')`)
			if want := "/a | Page A EU | Page A | EU,  | 1 | 300 | false | false |  | 0"; state != want {
				t.Errorf("after Cancel:\n%s\nwant\n%s", state, want)
			}
			waitStopped(t, stopped, before)
		})
	}
}

// waitStopped waits until the client has stopped one more request.
func waitStopped(t *testing.T, stopped *atomic.Int32, before int32) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); stopped.Load() == before; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the request to the server did not stop")
		}
	}
}

// The empty page and Cancel take the focus away. After the load it is back where
// it was. A filter keeps it while the page loads.
func TestIntegration_ServeShellFocus(t *testing.T) { eachLayout(t, testServeShellFocus) }

func testServeShellFocus(t *testing.T, layout string) {
	srv, _, _ := serveTallPages(t, layout)
	ctx, _ := a11yBrowser(t, srv.URL+"/a", 1300)
	openTallPage(ctx, t, srv.URL+"/a")
	evalVoid(ctx, t, `void document.querySelector('#r').insertAdjacentHTML('afterend', '<button id="inside">x</button>')`)
	focusIs := func(when, want string) {
		t.Helper()
		waitTrue(ctx, t, loadedJS)
		time.Sleep(100 * time.Millisecond)
		if !evalJS[bool](ctx, t, deepActive+` === `+want) {
			t.Errorf("%s the focus is on %s, want %s", when, evalJS[string](ctx, t, deepActive+`.outerHTML.slice(0, 60)`), want)
		}
	}
	inside, filter := `document.querySelector('#inside')`, filterJS("REGION")+`.querySelector('[value=US]')`
	value := filter
	if layout == "topbar" { // the value is in a menu, that gives the focus to its button
		filter = filterJS("REGION") + `.querySelector('.picker')`
	}
	last := filter
	if layout == "stage" { // here the menu stays open
		filter = dockFiltersJS + `.querySelector('button')`
	}
	const click = `document.querySelector('bino-serve-shell')._navigateTo('/b?WAIT=1')`
	const lost = serveOutletJS + `.inert && ` + deepActive + ` === document.body`
	for from, during := range map[string]string{inside: lost, filter: deepActive + ` === ` + filter} {
		evalVoid(ctx, t, from+`.focus({preventScroll: true}); `+click)
		waitTrue(ctx, t, during+` && !!`+statusJS+`.querySelector('button')`)
		evalVoid(ctx, t, statusJS+`.querySelector('button').focus()`)
		pressKey(ctx, t, "\r")
		focusIs("after Cancel", from)
	}
	evalVoid(ctx, t, `window.fetch = () => new Promise((ok, fail) => { window.failLoad = fail; }); `+inside+`.focus({preventScroll: true}); `+click)
	waitTrue(ctx, t, lost)
	evalVoid(ctx, t, `window.failLoad()`)
	waitTrue(ctx, t, `!!document.querySelector('.bino-missing-params-banner')`)
	focusIs("after a load that failed", inside)
	openTallPage(ctx, t, srv.URL+"/a")
	if layout != "sidebar" {
		evalVoid(ctx, t, filter+`.click()`)
		waitTrue(ctx, t, deepActive+` !== `+filter+` && `+value+`.offsetHeight > 0`)
	}
	evalVoid(ctx, t, value+`.focus(); `+value+`.click()`)
	waitTrue(ctx, t, `document.querySelectorAll('bn-context').length === 1 && document.querySelector('#r').textContent === 'Page A US'`)
	focusIs("after a load that worked", last)
}

// A report in a frame does not take the focus from the page around it when a load ends.
func TestIntegration_ServeShellFocusInFrame(t *testing.T) { eachLayout(t, testServeShellFocusInFrame) }

func testServeShellFocusInFrame(t *testing.T, layout string) {
	srv, _, _ := serveTallPages(t, layout)
	around := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/around" {
			srv.Config.Handler.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, `<!doctype html><input id="field"><iframe src="/a" width="1200" height="700"></iframe>`)
	}))
	t.Cleanup(around.Close)
	ctx, _ := a11yBrowser(t, around.URL+"/around", 1300)
	inFrame := func(js string) string {
		return `document.querySelector('iframe').contentWindow.eval(` + strconv.Quote(js) + `)`
	}
	filter := map[string]string{
		"sidebar": filterJS("REGION") + `.querySelector('[value=US]')`,
		"topbar":  filterJS("REGION") + `.querySelector('.picker')`,
		"stage":   dockFiltersJS + `.querySelector('button')`,
	}[layout]
	for _, tt := range []struct{ name, during, focus string }{
		{"reader stays in the frame", inFrame(filter + `.blur()`), `document.activeElement.tagName === 'IFRAME' && ` + inFrame(deepActive+` === `+filter)},
		{"reader goes to the page around it", `document.querySelector('#field').focus()`, `document.activeElement.id === 'field'`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := chromedp.Do(ctx, chromedp.Navigate(around.URL+"/around")); err != nil {
				t.Fatal(err)
			}
			waitTrue(ctx, t, inFrame(`document.querySelector('#r')?.textContent === 'Page A EU' && !!`+filter))
			evalVoid(ctx, t, inFrame(`{
				const load = window.fetch, wait = new Promise((ok) => { window.answer = ok; });
				window.fetch = (...args) => wait.then(() => load(...args));
				`+filter+`.focus();
				document.querySelector('bino-serve-shell')._navigateTo('/a?REGION=US');
			}`))
			evalVoid(ctx, t, tt.during)
			evalVoid(ctx, t, inFrame(`window.answer()`))
			waitTrue(ctx, t, inFrame(`document.querySelectorAll('bn-context').length === 1 && document.querySelector('#r').textContent === 'Page A US' && `+loadedJS))
			time.Sleep(100 * time.Millisecond)
			if !evalJS[bool](ctx, t, tt.focus) {
				t.Errorf("the focus is on %s", evalJS[string](ctx, t, `document.activeElement.outerHTML.slice(0, 60)`))
			}
		})
	}
}

// A proxy can show the pages in a sandbox. There they have no origin.
func TestIntegration_ServeShellSandbox(t *testing.T) {
	srv, _, _ := serveTallPages(t, "")
	sandbox := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "sandbox allow-scripts")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "X-Requested-With")
		srv.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(sandbox.Close)
	ctx, _ := a11yBrowser(t, sandbox.URL+"/a", 1300)
	if got := evalJS[string](ctx, t, `window.origin`); got != "null" {
		t.Fatalf("the page has the origin %q, want none", got)
	}
	shows := func(path, report string) {
		t.Helper()
		waitTrue(ctx, t, `location.pathname === '`+path+`' && document.querySelectorAll('bn-context').length === 1 && document.querySelector('#r')?.textContent === '`+report+`'`)
	}
	shows("/a", "Page A EU")
	navigate(ctx, t, "/b")
	shows("/b", "Page B EU")
	evalVoid(ctx, t, `history.back()`)
	shows("/a", "Page A EU")
}

// Other values keep the place in the report. Another page starts at the top, and
// so do Back and Forward.
func TestIntegration_ServeShellScroll(t *testing.T) {
	srv, _, _ := serveTallPages(t, "")
	ctx, _ := a11yBrowser(t, srv.URL+"/a", 1300)
	openTallPage(ctx, t, srv.URL+"/a")
	for _, step := range []struct {
		do, report string
		scrollTop  int
	}{
		{`document.querySelector('bino-serve-shell')._navigateTo('/a?REGION=US')`, "Page A US", 300},
		{`history.back()`, "Page A EU", 0},
		{`history.forward()`, "Page A US", 0},
		{`document.querySelector('bino-serve-shell')._navigateTo('/b')`, "Page B EU", 0},
	} {
		evalVoid(ctx, t, step.do)
		waitTrue(ctx, t, `document.querySelectorAll('bn-context').length === 1 && document.querySelector('#r').textContent === '`+step.report+`'`)
		if got := evalJS[int](ctx, t, serveOutletJS+`.scrollTop`); got != step.scrollTop {
			t.Errorf("%s: scrolled by %d px, want %d", step.do, got, step.scrollTop)
		}
		evalVoid(ctx, t, serveOutletJS+`.scrollTop = 300`)
	}
}

// Nothing fades and nothing moves for a reader who does not want it.
func TestIntegration_ServeShellReducedMotion(t *testing.T) {
	srv, _, _ := serveTallPages(t, "")
	ctx, _ := a11yBrowser(t, srv.URL+"/a", 1300)
	if _, err := chromedp.Call(ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
		Features: []*emulation.MediaFeature{{Name: "prefers-reduced-motion", Value: "reduce"}},
	}); err != nil {
		t.Fatal(err)
	}
	openTallPage(ctx, t, srv.URL+"/a")
	evalVoid(ctx, t, `window.values = new Set(); (function look() {
		document.querySelectorAll('bn-context').forEach(report => values.add(getComputedStyle(report).opacity));
		values.add(getComputedStyle(`+serveShellJS+`.querySelector('#frame')).opacity);
		requestAnimationFrame(look);
	})()`)
	navigate(ctx, t, "/a?WAIT=1")
	waitTrue(ctx, t, `document.querySelector('bn-context').matches('.bino-pale') && getComputedStyle(`+serveShellJS+`.querySelector('#progress'), '::before').animationName === 'none'`)
	navigate(ctx, t, "/b?WAIT=1")
	waitTrue(ctx, t, serveShellJS+`.querySelector('#frame').matches('.shown')`)
	navigate(ctx, t, "/a?REGION=US")
	waitTrue(ctx, t, `document.querySelectorAll('bn-context').length === 1 && document.querySelector('#r').textContent === 'Page A US'`)
	if got := evalJS[string](ctx, t, `[...values].sort().join(' ')`); got != "0 0.6 1" {
		t.Errorf("opacity %s, want no value between", got)
	}
}

// After an update of the server the next page is loaded as a whole: the script
// and the engine in the tab are the old ones.
func TestIntegration_ServeShellNewVersion(t *testing.T) {
	srv, version, _ := serveTallPages(t, "")
	ctx, _ := a11yBrowser(t, srv.URL+"/a", 1300)
	loaded := func(address, report string, whole bool) {
		t.Helper()
		waitTrue(ctx, t, `location.pathname + location.search === '`+address+`' && document.querySelectorAll('bn-context').length === 1 &&
			document.querySelector('#r').textContent === '`+report+`' && (window.sameTab === undefined) === `+fmt.Sprint(whole))
		evalVoid(ctx, t, `window.sameTab = true`)
	}
	openTallPage(ctx, t, srv.URL+"/a")
	evalVoid(ctx, t, `window.sameTab = true`)
	navigate(ctx, t, "/b?REGION=US")
	loaded("/b?REGION=US", "Page B US", false)
	version.Store("v2")
	navigate(ctx, t, "/a?REGION=US")
	loaded("/a?REGION=US", "Page A US", true)
	navigate(ctx, t, "/b")
	loaded("/b", "Page B EU", false)
	version.Store("v3")
	evalVoid(ctx, t, `history.back()`)
	loaded("/a?REGION=US", "Page A US", true)
	version.Store("v4")
	navigate(ctx, t, "/form")
	waitTrue(ctx, t, `location.pathname === '/form' && !!document.querySelector('.bino-missing-params-banner') && window.sameTab === undefined`)
}

// While the browser loads a whole page after an update, the reader still sees that
// the click counts, and can cancel it.
func TestIntegration_ServeShellNewVersionFeedback(t *testing.T) {
	srv, version, stopped := serveTallPages(t, "")
	ctx, _ := a11yBrowser(t, srv.URL+"/a", 1300)
	const state = `[location.pathname, document.querySelector('#r').textContent, ` + activeJS + `,
		!!` + serveShellJS + `.querySelector('#progress'), ` + statusJS + `.textContent.trim()].join(' | ')`
	const pageA, pageB = "/a | Page A EU | Page A | false | ", "/b | Page B EU | Page B | false | "
	openTallPage(ctx, t, srv.URL+"/a")
	navigate(ctx, t, "/b?WAIT=page")
	waitTrue(ctx, t, state+` === '`+pageB+`'`)
	navigate(ctx, t, "/a")
	waitTrue(ctx, t, state+` === '`+pageA+`'`)
	version.Store("v2")
	for _, step := range []struct{ do, path string }{
		{`document.querySelector('bino-serve-shell')._navigateTo('/b?WAIT=page')`, "/a"},
		{`history.back()`, "/b"},
	} {
		before := stopped.Load()
		// The test cannot ask the page while the browser loads another one.
		evalVoid(ctx, t, step.do+`; setTimeout(() => { window.during = `+state+`; document.querySelector('bino-serve-shell')._cancelLoad(); }, 1500)`)
		waitStopped(t, stopped, before)
		if got, want := evalJS[string](ctx, t, `window.during`), step.path+" | Page A EU | Page B | true | Loading Page B."; got != want {
			t.Errorf("%s: while the page loads\n%s\nwant\n%s", step.do, got, want)
		}
		waitTrue(ctx, t, state+` === '`+pageA+`'`)
	}

	// A browser can show the page again after Back, as it was when it was left.
	evalVoid(ctx, t, `(async () => {
		document.querySelector('bino-serve-shell')._navigateTo('/b?WAIT=page');
		await new Promise(r => setTimeout(r, 300));
		window.dispatchEvent(new Event('pagehide'));
		await new Promise(r => setTimeout(r, 100));
		window.during = `+state+`;
		window.stop();
	})()`)
	if got := evalJS[string](ctx, t, `window.during`); got != pageA {
		t.Errorf("after the page is left\n%s\nwant\n%s", got, pageA)
	}

	// The latest click wins here too.
	before := stopped.Load()
	evalVoid(ctx, t, `(shell => { shell._navigateTo('/b?WAIT=page'); setTimeout(() => shell._navigateTo('/a?REGION=US'), 500); })(document.querySelector('bino-serve-shell'))`)
	waitStopped(t, stopped, before)
	waitTrue(ctx, t, `location.search === '?REGION=US' && window.during === undefined && `+state+` === '/a | Page A US | Page A | false | '`)
}
