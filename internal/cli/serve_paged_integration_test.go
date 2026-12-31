//go:build integration

package cli

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// servePages serves a Live Artefact with a stand-in for the engine, and use
// replaces it. /a has the number of pages in COUNT, /b has 3 in German, and /one
// has 1. Page 3 has the element #place, and #deep in a text. /around has /a in a frame.
func servePages(t *testing.T, shell config.ShellSpec) (address string, use func(name string, shell config.ShellSpec)) {
	t.Helper()
	sizes := []string{"1024px; height: 768px", "794px; height: 1123px", "1123px; height: 794px", "500px; height: 300px"}
	four := "4"
	params := []config.LiveQueryParamSpec{{Name: "COUNT", Default: &four}, {Name: "NOTE", Optional: true}}
	routes := map[string]config.LiveRouteSpec{
		"/a": {Title: "A", QueryParams: params}, "/b": {Title: "B", Language: "de", QueryParams: params[1:]}, "/one": {Title: "One", Group: "Others"},
	}
	var inUse atomic.Pointer[config.LiveArtefact]
	use = func(name string, shell config.ShellSpec) {
		artefact := &config.LiveArtefact{Document: config.Document{Name: name}, Spec: config.LiveReportArtefactSpec{Title: "App", Shell: shell, Routes: routes}}
		if _, err := serve.BuildShell(artefact, nil); err != nil {
			t.Fatal(err)
		}
		inUse.Store(artefact)
	}
	use("dash", shell)
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	mux.HandleFunc("/around", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, `<!doctype html><input id="field"><iframe src="/a#page=2" width="1200" height="700"></iframe>`)
	})
	for path, route := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			values := serve.ValidateAndMergeQueryParams(route, r.URL.Query()).Params
			count, _ := strconv.Atoi(cmp.Or(values["COUNT"], map[string]string{"/b": "3", "/one": "1"}[path]))
			var pages strings.Builder
			for i := range count {
				fmt.Fprintf(&pages, `<bn-layout-page style="display: block; background: white; width: %s"><h2>%s %d %s</h2>`, sizes[i], route.Title, i+1, values["NOTE"])
				if i == 2 {
					pages.WriteString(`<b id="place">place</b> <a href="#page=1">first</a> <a href="/b#page=2">other</a> <input value="text"> <bn-text value="&lt;i id=&quot;deep&quot;&gt;deep&lt;/i&gt;"></bn-text>`)
				}
				pages.WriteString(`</bn-layout-page>`)
			}
			frame := strings.Replace(string(shellFrame()), "<html>", `<html lang="`+cmp.Or(route.Language, "en")+`">`, 1)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(serve.BuildHTML(serve.WithStyles([]byte(frame)), []byte(`<bn-context>`+pages.String()+`</bn-context>`),
				*inUse.Load(), path, route, r.URL.RawQuery, nil, serve.DatasetOptions{}, time.Time{}, ""))
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL, use
}

const (
	pagerJS      = serveShellJS + `.querySelector('bino-pager').shadowRoot`
	viewSwitchJS = serveShellJS + `.querySelector('bino-view-switch').shadowRoot`

	// pagesJS is what the reader sees: the address, the pages, the text of the
	// pager and the view in the switch.
	pagesJS = `(() => {
		const pages = [...document.querySelectorAll('bn-context:not(.bino-old) > bn-layout-page')].filter(page => getComputedStyle(page).visibility === 'visible');
		const has = name => ` + serveShellJS + `.querySelector(name)?.shadowRoot;
		return [decodeURIComponent(location.pathname + location.search + location.hash), pages.map(page => page.querySelector('h2').textContent.trim()).join(' + '),
			has('bino-pager')?.querySelector('p').textContent || 'no pager', has('bino-view-switch')?.querySelector('[aria-pressed=true]').value || 'no switch'].join(', ')
			+ (` + loadedJS + ` ? '' : ' (loading)');
	})()`
)

func openPages(t *testing.T, address string, width int64) context.Context {
	t.Helper()
	ctx, _ := a11yBrowser(t, address, width)
	waitTrue(ctx, t, `document.querySelectorAll('bn-layout-page').length > 0`)
	return ctx
}

func reopen(ctx context.Context, t *testing.T, address string) {
	t.Helper()
	// With another #place only, the browser would not load the page.
	if err := chromedp.Do(ctx, chromedp.Navigate("about:blank"), chromedp.Navigate(address)); err != nil {
		t.Fatal(err)
	}
}

// waitPages waits until the reader sees want, see pagesJS.
func waitPages(ctx context.Context, t *testing.T, what, want string) {
	t.Helper()
	var got string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		got, _ = chromedp.Run(ctx, chromedp.Evaluate[string](pagesJS)) // no answer while a page loads
		if got == want {
			return
		}
	}
	t.Fatalf("%s: the reader sees\n%s\nwant\n%s", what, got, want)
}

// The page is in the address. A link opens it, and Back and Forward go through
// the pages.
func TestIntegration_ServePagedAddress(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{View: "paged"})
	ctx := openPages(t, address+"/a", 1300)
	waitPages(ctx, t, "first load", "/a, A 1, Page 1 of 4, paged")
	for _, tt := range []struct{ hash, want string }{
		{"#page=2", "#page=2, A 2, Page 2 of 4, paged"},
		{"#page=99", "#page=4, A 4, Page 4 of 4, paged"},
		{"#page=0", ", A 1, Page 1 of 4, paged"},
		{"#place", "#place, A 3, Page 3 of 4, paged"},
		{"#unknown", "#unknown, A 1, Page 1 of 4, paged"},
	} {
		reopen(ctx, t, address+"/a"+tt.hash)
		waitPages(ctx, t, "a link with "+tt.hash, "/a"+tt.want)
	}

	reopen(ctx, t, address+"/a#page=3")
	waitPages(ctx, t, "a link with #page=3", "/a#page=3, A 3, Page 3 of 4, paged")
	click := func(what, js, want string) {
		t.Helper()
		evalVoid(ctx, t, js+`.click()`)
		waitPages(ctx, t, what, want)
	}
	link := func(i int) string { return `document.querySelectorAll('bn-layout-page a')[` + strconv.Itoa(i) + `]` }
	click("a link to a page of the report", link(0), "/a, A 1, Page 1 of 4, paged")
	click("next", pagerJS+`.querySelectorAll('button')[1]`, "/a#page=2, A 2, Page 2 of 4, paged")
	evalVoid(ctx, t, typeJS("NOTE", "x")+sendJS("NOTE"))
	waitPages(ctx, t, "a change of a filter", "/a?NOTE=x#page=2, A 2 x, Page 2 of 4, paged")
	click("next", pagerJS+`.querySelectorAll('button')[1]`, "/a?NOTE=x#page=3, A 3 x, Page 3 of 4, paged")
	evalVoid(ctx, t, typeJS("COUNT", "2")+sendJS("COUNT"))
	waitPages(ctx, t, "a filter with fewer pages", "/a?COUNT=2&NOTE=x#page=2, A 2 x, Page 2 of 2, paged")
	evalVoid(ctx, t, clickRouteJS("B"))
	waitPages(ctx, t, "another route", "/b?NOTE=x, B 1 x, Seite 1 von 3, paged")
	entries := []string{
		"/a#page=3, A 3, Page 3 of 4, paged",
		"/a, A 1, Page 1 of 4, paged",
		"/a#page=2, A 2, Page 2 of 4, paged",
		"/a?NOTE=x#page=2, A 2 x, Page 2 of 4, paged",
		"/a?NOTE=x#page=3, A 3 x, Page 3 of 4, paged",
		"/a?COUNT=2&NOTE=x#page=2, A 2 x, Page 2 of 2, paged",
		"/b?NOTE=x, B 1 x, Seite 1 von 3, paged",
	}
	first := evalJS[int](ctx, t, `history.state`) - len(entries) + 1
	move := func(way string, i int) {
		t.Helper()
		evalVoid(ctx, t, `history.`+way+`()`)
		waitPages(ctx, t, way, entries[i])
		checkText(ctx, t, "number of the entry", `JSON.stringify(history.state)`, strconv.Itoa(first+i))
	}
	for i := len(entries) - 2; i >= 0; i-- {
		move("back", i)
	}
	click("a link to a page of another route", link(1), "/b#page=2, B 2, Seite 2 von 3, paged")
	evalVoid(ctx, t, clickRouteJS("One"))
	waitPages(ctx, t, "a route with one page", "/one, One 1, no pager, no switch")
	entries = []string{entries[0], "/b#page=2, B 2, Seite 2 von 3, paged", "/one, One 1, no pager, no switch"}
	move("back", 1)
	move("back", 0)
	move("forward", 1)
	evalVoid(ctx, t, clickRouteJS("A"))
	waitPages(ctx, t, "a route again", "/a, A 1, Page 1 of 4, paged")
	pressKey(ctx, t, kb.End)
	evalVoid(ctx, t, typeJS("COUNT", "1")+sendJS("COUNT"))
	waitPages(ctx, t, "a filter with one page", "/a?COUNT=1, A 1, no pager, no switch")
	evalVoid(ctx, t, `history.back()`)
	waitPages(ctx, t, "back", "/a#page=4, A 4, Page 4 of 4, paged")

	// A reload keeps the page too.
	evalVoid(ctx, t, `window.beforeReload = true; location.reload()`)
	waitTrue(ctx, t, `!window.beforeReload`)
	waitPages(ctx, t, "a reload", "/a#page=4, A 4, Page 4 of 4, paged")
}

// In the fluent view #page=3 is a place to scroll to. The page in view stays when
// the reader changes the view.
func TestIntegration_ServePagedFluent(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{})
	ctx := openPages(t, address+"/a#page=3", 1300)
	const all = "A 1 + A 2 + A 3 + A 4, no pager, fluent"
	waitPages(ctx, t, "a link", "/a#page=3, "+all)
	const inView = `(gap => gap > 0 && gap < 40)(document.querySelectorAll('bn-layout-page')[2].getBoundingClientRect().top - ` + serveOutletJS + `.getBoundingClientRect().top)`
	waitTrue(ctx, t, inView)
	reopen(ctx, t, address+"/a#deep")
	waitPages(ctx, t, "a link to a place in a text", "/a#deep, "+all)
	waitTrue(ctx, t, inView)
	evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=paged]').click()`)
	waitPages(ctx, t, "paged", "/a#deep, A 3, Page 3 of 4, paged")
	pressKey(ctx, t, kb.PageUp)
	pressKey(ctx, t, kb.PageDown)
	evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=fluent]').click()`)
	waitPages(ctx, t, "fluent", "/a#page=3, "+all)
	if !evalJS[bool](ctx, t, inView) {
		t.Error("the page is not in view after the change to fluent")
	}
}

func TestIntegration_ServePagedKeys(t *testing.T) { eachLayout(t, testServePagedKeys) }

func testServePagedKeys(t *testing.T, layout string) {
	address, _ := servePages(t, config.ShellSpec{Layout: layout, View: "paged"})
	ctx := openPages(t, address+"/a", 1300)
	at := func(what string, number int) {
		t.Helper()
		hash := ""
		if number > 1 {
			hash = fmt.Sprintf("#page=%d", number)
		}
		waitPages(ctx, t, what, fmt.Sprintf("/a%s, A %d, Page %[2]d of 4, paged", hash, number))
	}
	at("first load", 1)
	for _, tt := range []struct {
		name, key string
		want      int
	}{
		{"Right", kb.ArrowRight, 2}, {"Down", kb.ArrowDown, 3}, {"Left", kb.ArrowLeft, 2}, {"Up", kb.ArrowUp, 1}, {"Up on the first page", kb.ArrowUp, 1},
		{"Page Down", kb.PageDown, 2}, {"Page Up", kb.PageUp, 1}, {"End", kb.End, 4}, {"Right on the last page", kb.ArrowRight, 4}, {"Home", kb.Home, 1},
		{"End", kb.End, 4}, {"Left", kb.ArrowLeft, 3},
	} {
		pressKey(ctx, t, tt.key)
		at(tt.name, tt.want)
	}

	for _, tt := range []struct{ name, focus string }{
		{"text field of the report", `document.querySelector('bn-layout-page input')`},
		{"text field of a filter", controlJS("NOTE")},
		{"menu", menuJS + map[string]string{"sidebar": `.querySelector('a')`, "topbar": `.querySelector('bino-popup a')`, "stage": `.querySelector('a')`}[layout]},
	} {
		if tt.name == "text field of a filter" {
			openRowMenu(ctx, t, layout, "NOTE")
		} else if tt.name == "menu" && layout == "topbar" {
			evalVoid(ctx, t, menuJS+`.querySelector('bino-popup button').click()`)
			waitTrue(ctx, t, deepActive+` === `+tt.focus)
		} else if tt.name == "menu" && layout == "stage" {
			openDock(ctx, t, dockMenuJS)
		}
		evalVoid(ctx, t, tt.focus+`.focus()`)
		if !evalJS[bool](ctx, t, deepActive+` === `+tt.focus) {
			t.Fatalf("the %s does not take the focus", tt.name)
		}
		for _, key := range []string{kb.ArrowLeft, kb.ArrowUp, kb.PageUp, kb.Home, kb.ArrowRight, kb.PageDown, kb.End} {
			pressKey(ctx, t, key)
		}
		at("keys in a "+tt.name, 3)
		evalVoid(ctx, t, deepActive+`.blur()`)
	}
	if err := chromedp.Do(ctx, chromedp.KeyEvent(kb.End, chromedp.KeyModifiers(chromedp.ModifierCtrl))); err != nil {
		t.Fatal(err)
	}
	at("End with Ctrl", 3)

	// The buttons of the pager keep the focus, also on the last page.
	evalVoid(ctx, t, pagerJS+`.querySelectorAll('button')[1].focus()`)
	pressKey(ctx, t, kb.Enter)
	at("Enter on next", 4)
	pressKey(ctx, t, kb.Enter)
	at("Enter on next on the last page", 4)
	pressKey(ctx, t, kb.ArrowLeft)
	at("a key while a button has the focus", 3)

	// A tab has no use for these keys. It gets the focus when what had it is gone.
	if layout == "topbar" {
		evalVoid(ctx, t, menuJS+`.querySelector('bino-popup').close()`)
		for i, tab := range []string{`a.tab`, `bino-popup button`} {
			evalVoid(ctx, t, menuJS+`.querySelector('`+tab+`').focus()`)
			pressKey(ctx, t, []string{kb.ArrowLeft, kb.ArrowRight}[i])
			at("a key on "+tab, 2+i)
		}
	}
	if layout == "stage" {
		for i, menu := range []string{dockMenuJS, dockFiltersJS} {
			evalVoid(ctx, t, menu+`.close(); `+menu+`.querySelector('button').focus()`)
			pressKey(ctx, t, []string{kb.ArrowLeft, kb.ArrowRight}[i])
			at("a key on a button of the dock", 2+i)
		}
	}

	// A key that is held down makes one entry in the history.
	before := evalJS[int](ctx, t, `history.length`)
	for i, key := range []string{"ArrowLeft", "ArrowLeft"} {
		evalVoid(ctx, t, fmt.Sprintf(`document.body.dispatchEvent(new KeyboardEvent('keydown', {key: '%s', bubbles: true, repeat: %t}))`, key, i > 0))
	}
	at("a key that is held down", 1)
	if got := evalJS[int](ctx, t, `history.length`) - before; got != 1 {
		t.Errorf("a key that is held down makes %d entries in the history, want 1", got)
	}
}

// The choice of the reader is remembered per Live Artefact. Without a switch it
// does not count.
func TestIntegration_ServePagedSwitch(t *testing.T) { eachLayout(t, testServePagedSwitch) }

func testServePagedSwitch(t *testing.T, layout string) {
	yes, no := true, false
	address, use := servePages(t, config.ShellSpec{Layout: layout})
	ctx := openPages(t, address+"/a", 1300)
	const paged = "/a, A 1, Page 1 of 4, "
	sees := map[string]string{"fluent": "/a, A 1 + A 2 + A 3 + A 4, no pager, ", "paged": paged}
	first, other := "fluent", "paged"
	if layout == "stage" {
		first, other = other, first
	}
	waitPages(ctx, t, "default", sees[first]+first)
	evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=`+other+`]').click()`)
	waitPages(ctx, t, "choice", sees[other]+other)
	for _, tt := range []struct {
		what, name string
		shell      config.ShellSpec
		want       string
	}{
		{"the next visit", "dash", config.ShellSpec{Layout: layout}, sees[other] + other},
		{"another view in the manifest", "dash", config.ShellSpec{Layout: layout, View: first, ViewSwitch: &yes}, sees[other] + other},
		{"another Live Artefact", "other", config.ShellSpec{Layout: layout}, sees[first] + first},
		{"no switch", "dash", config.ShellSpec{Layout: layout, ViewSwitch: &no}, sees[first] + "no switch"},
		{"no switch, other view", "other", config.ShellSpec{Layout: layout, View: other, ViewSwitch: &no}, sees[other] + "no switch"},
	} {
		use(tt.name, tt.shell)
		reopen(ctx, t, address+"/a")
		waitPages(ctx, t, tt.what, tt.want)
	}

	use("new", config.ShellSpec{Layout: layout, View: "paged"})
	reopen(ctx, t, address+"/one")
	waitPages(ctx, t, "one page", "/one, One 1, no pager, no switch")
	evalVoid(ctx, t, clickRouteJS("A"))
	waitPages(ctx, t, "from one page to four", paged+"paged")
	evalVoid(ctx, t, typeJS("COUNT", "1")+sendJS("COUNT"))
	waitPages(ctx, t, "a filter with one page", "/a?COUNT=1, A 1, no pager, no switch")
}

func TestIntegration_ServePagedSwipe(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{View: "paged"})
	ctx := openPages(t, address+"/a", 390)
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(390, 800, chromedp.EmulateTouch)); err != nil {
		t.Fatal(err)
	}
	waitPages(ctx, t, "first load", "/a, A 1, Page 1 of 4, paged")
	touch := func(kind input.DispatchTouchEventType, points ...*input.TouchPoint) {
		t.Helper()
		if _, err := chromedp.Call(ctx, input.DispatchTouchEvent, input.DispatchTouchEventParams{Type: kind, TouchPoints: points}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name string
		x, y float64
		want string
	}{
		{"left", -120, 20, "#page=2, A 2, Page 2"}, {"left", -120, 0, "#page=3, A 3, Page 3"}, {"right", 120, 0, "#page=2, A 2, Page 2"},
		{"up", 10, -200, "#page=2, A 2, Page 2"}, {"a bit to the left", -30, 0, "#page=2, A 2, Page 2"}, {"down to the left", -120, 100, "#page=2, A 2, Page 2"},
	} {
		touch(input.DispatchTouchEventTypeTouchStart, &input.TouchPoint{X: 200, Y: 400})
		touch(input.DispatchTouchEventTypeTouchMove, &input.TouchPoint{X: 200 + tt.x/2, Y: 400 + tt.y/2})
		touch(input.DispatchTouchEventTypeTouchMove, &input.TouchPoint{X: 200 + tt.x, Y: 400 + tt.y})
		touch(input.DispatchTouchEventTypeTouchEnd)
		waitPages(ctx, t, "a swipe "+tt.name, "/a"+tt.want+" of 4, paged")
	}
}

// A screen reader says the page after a turn, and does not read the hidden pages.
func TestIntegration_ServePagedScreenReader(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{View: "paged"})
	ctx := openPages(t, address+"/a", 1300)
	waitPages(ctx, t, "first load", "/a, A 1, Page 1 of 4, paged")
	const textsJS = `[...` + pagerJS + `.querySelectorAll('p, button')].map(el => el.ariaLabel || [el.getAttribute('role'), el.getAttribute('aria-live'), el.textContent].join(' ')).join(', ')`
	evalVoid(ctx, t, `window.said = []; new MutationObserver(() => said.push(`+pagerJS+`.querySelector('p').textContent)).observe(`+pagerJS+`.querySelector('p'), {characterData: true, subtree: true, childList: true})`)
	pressKey(ctx, t, kb.ArrowRight)
	pressKey(ctx, t, kb.End)
	waitPages(ctx, t, "End", "/a#page=4, A 4, Page 4 of 4, paged")
	checkText(ctx, t, "texts of the live region", `said.join(', ')`, "Page 2 of 4, Page 4 of 4")
	checkText(ctx, t, "pager", textsJS, "Previous page, status polite Page 4 of 4, Next page")
	checkText(ctx, t, "buttons", `[...`+pagerJS+`.querySelectorAll('button')].map(b => b.ariaDisabled).join()`, "false,true")
	const switchTextsJS = `[` + viewSwitchJS + `.querySelector('[role=group]'), ...` + viewSwitchJS + `.querySelectorAll('button')].map(el => el.ariaLabel).join('. ')`
	checkText(ctx, t, "switch", switchTextsJS, "View. Fluent, all pages below each other. Pages, one at a time")
	evalVoid(ctx, t, clickRouteJS("B"))
	waitPages(ctx, t, "a German page", "/b, B 1, Seite 1 von 3, paged")
	checkText(ctx, t, "German pager", textsJS, "Vorige Seite, status polite Seite 1 von 3, Nächste Seite")
	checkText(ctx, t, "German switch", switchTextsJS, "Ansicht. Fließend, alle Seiten untereinander. Seiten, eine nach der anderen")
}

// A page of any format is in view as a whole and does not stand below the pager.
// It gets no larger than it is, and in stage up to 1.7 times as large.
func TestIntegration_ServePagedFormats(t *testing.T) { eachLayout(t, testServePagedFormats) }

func testServePagedFormats(t *testing.T, layout string) {
	placeJS := `(() => {
		const largest = ` + serveShellJS + `.querySelector('#dock') ? 1.7 : 1;
		const page = document.querySelector('.bino-current'), box = page.getBoundingClientRect(), outlet = ` + serveOutletJS + `, area = outlet.getBoundingClientRect();
		const pager = ` + serveShellJS + `.querySelector('bino-pager').getBoundingClientRect(), scale = box.width / page.offsetWidth;
		const foot = ` + serveShellJS + `.querySelector('#foot');
		const free = {left: box.left - area.left, right: area.right - box.right, top: box.top - area.top, bottom: pager.top - box.bottom};
		const isFull = Math.min(free.left, free.top) < 33 || scale > largest - 0.01;
		return [Object.values(free).every(n => n >= 8) ? '' : 'no space ' + JSON.stringify(free), Math.abs(free.left - free.right) < 1 ? '' : 'not in the middle',
			isFull ? '' : 'too small', scale <= largest + 0.001 ? '' : 'too large', foot?.offsetHeight && foot.getBoundingClientRect().top < pager.bottom ? 'pager on the footer' : '',
			outlet.scrollHeight > outlet.clientHeight || outlet.scrollWidth > outlet.clientWidth ? 'scrolls' : ''].filter(Boolean).join(', ');
	})()`
	address, _ := servePages(t, config.ShellSpec{Layout: layout, View: "paged", Footer: "Questions?"})
	for _, size := range [][2]int64{{1920, 1080}, {1440, 900}, {1100, 700}, {390, 844}} {
		ctx := openPages(t, address+"/a", size[0])
		if err := chromedp.Do(ctx, chromedp.EmulateViewport(size[0], size[1])); err != nil {
			t.Fatal(err)
		}
		for number := 1; number <= 4; number++ {
			waitTrue(ctx, t, fmt.Sprintf(`%s === 'Page %d of 4'`, pagerJS+`.querySelector('p').textContent`, number))
			// The page moves in.
			for deadline := time.Now().Add(5 * time.Second); evalJS[string](ctx, t, placeJS) != "" && time.Now().Before(deadline); {
				time.Sleep(20 * time.Millisecond)
			}
			checkText(ctx, t, fmt.Sprintf("%dx%d, page %d", size[0], size[1], number), placeJS, "")
			pressKey(ctx, t, kb.ArrowRight)
		}
	}
}

// In a low window the whole page is there too, some of it after a scroll. It never
// stays behind the pager, which moves up on a phone with a line at the bottom.
func TestIntegration_ServePagedLowWindow(t *testing.T) { eachLayout(t, testServePagedLowWindow) }

func testServePagedLowWindow(t *testing.T, layout string) {
	const placeJS = `(() => {
		const outlet = ` + serveOutletJS + `, pager = ` + serveShellJS + `.querySelector('bino-pager').getBoundingClientRect();
		const box = () => document.querySelector('.bino-current').getBoundingClientRect();
		outlet.scrollTop = 0;
		const top = box().top - outlet.getBoundingClientRect().top, canScroll = outlet.scrollHeight > outlet.clientHeight;
		outlet.scrollTop = 1e6;
		const bottom = pager.top - box().bottom;
		outlet.scrollTop = 0;
		return [top < 0 ? 'top is cut: ' + top : '', bottom < 0 ? 'behind the pager: ' + bottom : '', canScroll ? 'scrolls' : ''].filter(Boolean).join(', ');
	})()`
	address, _ := servePages(t, config.ShellSpec{Layout: layout, View: "paged", Footer: "Questions?"})
	ctx := openPages(t, address+"/a?NOTE=x", 844)
	for _, tt := range []struct {
		width, height, inset int64
		do, want             string
	}{
		{390, 844, 34, "", ""},
		{844, 390, 21, "", ""},
		{844, 340, 0, "", "scrolls"},
		{667, 320, 0, "", "scrolls"},
		{1100, 480, 21, "", ""},
		{1100, 240, 0, "", "scrolls"},
		{844, 390, 0, `document.querySelector('bino-serve-shell')._showLoadError(new Error('x'))`, "scrolls"},
	} {
		insets := emulation.SetSafeAreaInsetsOverrideParams{Insets: &emulation.SafeAreaInsets{Bottom: new(tt.inset)}}
		if _, err := chromedp.Call(ctx, emulation.SetSafeAreaInsetsOverride, insets); err != nil {
			t.Fatal(err)
		}
		if err := chromedp.Do(ctx, chromedp.EmulateViewport(tt.width, tt.height)); err != nil {
			t.Fatal(err)
		}
		if tt.do != "" {
			evalVoid(ctx, t, tt.do)
		}
		for number := 1; number <= 4; number++ {
			waitTrue(ctx, t, fmt.Sprintf(`%s === 'Page %d of 4'`, pagerJS+`.querySelector('p').textContent`, number))
			// In stage the report loads again when the window gets wide, and a page has its place when it is drawn.
			waitTrue(ctx, t, `(shell => shell.narrow === innerWidth < 1024 && !shell._load && !document.querySelector('.bino-current.bino-draws'))(document.querySelector('bino-serve-shell'))`)
			for deadline := time.Now().Add(2 * time.Second); evalJS[string](ctx, t, placeJS) != tt.want && time.Now().Before(deadline); {
				time.Sleep(20 * time.Millisecond)
			}
			checkText(ctx, t, fmt.Sprintf("%dx%d, page %d", tt.width, tt.height, number), placeJS, tt.want)
			pressKey(ctx, t, kb.ArrowRight)
		}
		pressKey(ctx, t, kb.Home)
	}
}

// After a change of the scale the texts of the charts are laid out again, else
// Chrome paints some of them at a wrong place. The headless shell of the tests does
// not make this error, so the test only looks at the way around it.
func TestIntegration_ServePagedScaleLaysTextOut(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{View: "paged"})
	ctx := openPages(t, address+"/a", 1300)
	waitPages(ctx, t, "first load", "/a, A 1, Page 1 of 4, paged")
	evalVoid(ctx, t, `(report => {
		window.styles = [];
		new MutationObserver(records => records.forEach(record => styles.push(record.oldValue))).observe(report, {attributes: true, attributeFilter: ['style'], attributeOldValue: true});
	})(document.querySelector('bn-context'))`)
	const scaleJS = `document.querySelector('.bino-current').style.getPropertyValue('--bino-fit-scale')`
	before := evalJS[string](ctx, t, scaleJS)
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(1100, 900)); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, scaleJS+` !== '`+before+`'`)
	waitTrue(ctx, t, `styles.some(style => style?.includes('text-rendering: geometricprecision'))`)
	// Once at the end, and not in each frame while the sidebar folds.
	evalVoid(ctx, t, `styles.length = 0; `+serveShellJS+`.querySelector('#fold').click()`)
	time.Sleep(time.Second)
	checkText(ctx, t, "new layouts of a fold", `String(styles.filter(style => style?.includes('text-rendering: geometricprecision')).length)`, "1")
	checkText(ctx, t, "style after the change", `document.querySelector('bn-context').style.textRendering`, "")
}

// The names in the switch go before a filter in the bar does.
func TestIntegration_ServePagedSwitchLeavesRoom(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{})
	ctx := openPages(t, address+"/a?NOTE=Vorpommern", 1440)
	const barJS = `(() => {
		const row = ` + serveShellJS + `.querySelector('bino-chips').shadowRoot.querySelector('ul').getBoundingClientRect();
		const chip = ` + serveShellJS + `.querySelector('bino-chips').shadowRoot.querySelector('li').getBoundingClientRect();
		const buttons = [...` + viewSwitchJS + `.querySelectorAll('button')].map(button => {
			const box = button.getBoundingClientRect(), isIn = el => el.getBoundingClientRect().top < box.bottom - 5;
			return (isIn(button.querySelector('.icon')) ? 'icon' : '') + (isIn(button.querySelector('span')) ? ' name' : '');
		});
		return [chip.right <= row.right + 1 ? 'whole chip' : 'cut chip', ...buttons].join(', ');
	})()`
	evalVoid(ctx, t, serveShellJS+`.querySelector('h1').style = 'width: 360px; max-width: none'`)
	checkText(ctx, t, "1440", barJS, "whole chip, icon name, icon name")
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(1024, 700)); err != nil {
		t.Fatal(err)
	}
	checkText(ctx, t, "1024", barJS, "whole chip, icon, icon")
	// The two names go together, the shorter one would have room for longer.
	seen := map[string]bool{}
	for width := int64(1024); width <= 1160; width += 4 {
		if err := chromedp.Do(ctx, chromedp.EmulateViewport(width, 700)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
		seen[strings.TrimPrefix(evalJS[string](ctx, t, barJS), "whole chip, ")] = true
	}
	if len(seen) != 2 || !seen["icon, icon"] || !seen["icon name, icon name"] {
		t.Errorf("between 1024 and 1160 px the switch has %v, want both names or none", seen)
	}
}

// A plugin can load its library before it draws. Its element is empty until then,
// and the page counts as drawn after that.
func TestIntegration_ServePagedPluginDrawsLate(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{View: "paged"})
	ctx, _ := a11yBrowser(t, address+"/one", 1300)
	onNewPage(ctx, t, `
		customElements.define('late-chart', class extends HTMLElement {
			connectedCallback() {
				this.attachShadow({mode: 'open'}).innerHTML = '<style>p { margin: 0 }</style>';
				setTimeout(() => { this.shadowRoot.innerHTML += '<p>chart</p>'; }, 700);
			}
		});
		customElements.define('empty-chart', class extends HTMLElement {});
		window.early = 0;
		new MutationObserver(() => {
			early += [...document.querySelectorAll('bn-layout-page:not(.bino-waits) late-chart')].filter(chart => !chart.shadowRoot.querySelector('p')).length;
		}).observe(document, {subtree: true, attributes: true, attributeFilter: ['class']});`)
	reopen(ctx, t, address+"/a?NOTE=%3Clate-chart%3E%3C/late-chart%3E")
	const readyJS = `!!document.querySelector('.bino-paged') && !document.querySelector('.bino-waits')`
	waitTrue(ctx, t, readyJS)
	if got := evalJS[int](ctx, t, `early`); got != 0 {
		t.Errorf("%d charts are not there when their page counts as drawn", got)
	}

	// An element that stays empty does not hold its page back for ever.
	reopen(ctx, t, address+"/a?NOTE=%3Cempty-chart%3E%3C/empty-chart%3E")
	waitTrue(ctx, t, `!!document.querySelector('.bino-paged empty-chart')`)
	time.Sleep(time.Second)
	if evalJS[bool](ctx, t, `!document.querySelector('.bino-current.bino-waits')`) {
		t.Error("a page with an empty chart counts as drawn at once")
	}
	evalVoid(ctx, t, `(now => { performance.now = () => now.call(performance) + 10000; })(performance.now)`)
	waitTrue(ctx, t, readyJS)
}

// A report in a frame does not take the focus back from the page around it, also
// not when the pager had it and goes away.
func TestIntegration_ServePagedInFrame(t *testing.T) { eachLayout(t, testServePagedInFrame) }

func testServePagedInFrame(t *testing.T, layout string) {
	address, _ := servePages(t, config.ShellSpec{Layout: layout, View: "paged"})
	ctx, _ := a11yBrowser(t, address+"/around", 1300)
	inFrame := func(js string) string {
		return `document.querySelector('iframe').contentWindow.eval(` + strconv.Quote(js) + `)`
	}
	waitTrue(ctx, t, inFrame(pagesJS+` === '/a#page=2, A 2, Page 2 of 4, paged'`))
	next := pagerJS + `.querySelectorAll('button')[1]`
	for _, step := range []struct{ do, want string }{
		{next + `.click()`, "/a#page=3, A 3, Page 3 of 4, paged"},
		{typeJS("NOTE", "x") + sendJS("NOTE"), "/a?NOTE=x#page=3, A 3 x, Page 3 of 4, paged"},
		{typeJS("COUNT", "1") + sendJS("COUNT"), "/a?COUNT=1&NOTE=x, A 1 x, no pager, no switch"},
	} {
		evalVoid(ctx, t, inFrame(next+`.focus(); `+step.do))
		evalVoid(ctx, t, `document.querySelector('#field').focus()`)
		waitTrue(ctx, t, inFrame(pagesJS+` === '`+step.want+`'`))
		time.Sleep(100 * time.Millisecond)
		checkText(ctx, t, "focus after "+step.want, `document.activeElement.id`, "field")
	}
}
