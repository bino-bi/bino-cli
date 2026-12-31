//go:build integration

package cli

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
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

// eachLayout runs the test once for each layout of the shell.
func eachLayout(t *testing.T, test func(t *testing.T, layout string)) {
	t.Helper()
	for _, layout := range []string{"sidebar", "topbar", "stage"} {
		t.Run(layout, func(t *testing.T) { test(t, layout) })
	}
}

// sidebarServer serves the routes of the sidebar tests, with any layout. The report is the value of
// REGION, CITY, STORE, COUNT and NOTE that the server used, and a link to /detail.
type sidebarServer struct {
	*httptest.Server
	artefact config.LiveArtefact

	mu      sync.Mutex
	fixed   string   // what a proxy sends as X-Bino-Fixed-Params
	hold    bool     // a request of the shell waits until the client stops it
	asked   []string // the requests of the shell: the address, and "stopped" after it
	askedAt time.Time
}

func startSidebarServer(t *testing.T, shell config.ShellSpec) *sidebarServer {
	t.Helper()
	items := func(values ...string) *config.LiveQueryParamOptions {
		options := &config.LiveQueryParamOptions{}
		for _, value := range values {
			options.Items = append(options.Items, config.LiveQueryParamOptionItem{Value: value})
		}
		return options
	}
	three, storeB := "3", "Store B"
	cities := items("Berlin", "Bremen", "Dresden", "Erfurt", "Hamburg", "Kiel", "Köln", "Mainz")
	stores := items("Store A", "Store B", "Store C", "Store D", "Store E", "Store F", "Store G", "Store H")
	region := config.LiveQueryParamSpec{Name: "REGION", Label: "Region", Type: "select", Multiple: true, Optional: true, Options: items("North", "South", "West", "Export")}
	params := []config.LiveQueryParamSpec{
		region,
		{Name: "CITY", Label: "City", Type: "select", Multiple: true, Optional: true, Options: cities},
		{Name: "STORE", Label: "Store", Type: "select", Default: &storeB, Options: stores},
		{Name: "COUNT", Label: "Count", Type: "number", Default: &three, Options: &config.LiveQueryParamOptions{Min: f64(1), Max: f64(5)}},
		{Name: "NOTE", Label: "Note", Optional: true},
		{Name: "SPAN", Label: "Span", Type: "number_range", Optional: true, Options: &config.LiveQueryParamOptions{Min: f64(0), Max: f64(9)}},
	}
	routes := map[string]config.LiveRouteSpec{
		"/start":  {Title: "Start", QueryParams: params},
		"/detail": {Title: "Detail", Group: "Details", QueryParams: []config.LiveQueryParamSpec{region, {Name: "NOTE", Optional: true}}},
		"/plain":  {Title: "Plain", QueryParams: nil},
		"/zoom":   {Title: "Zoom", Group: "Details"},
		"/form":   {Title: "Form", QueryParams: []config.LiveQueryParamSpec{{Name: "YEAR", Label: "Year", Type: "select", Options: items("2025", "2026")}}},
		"/de":     {Title: "Übersicht", Language: "de", QueryParams: params},
	}
	srv := &sidebarServer{artefact: config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Title: "Sales", Shell: shell, Routes: routes}}}
	srv.artefact.Document.RouteOrder = []string{"/start", "/detail", "/plain", "/zoom", "/form", "/de"}
	if _, err := serve.BuildShell(&srv.artefact, nil); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	for path := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			route := srv.artefact.Spec.Routes[path] // a test can change it before it opens the browser
			srv.mu.Lock()
			fixedParams, hold := srv.fixed, srv.hold
			isShell := r.Header.Get("X-Requested-With") != ""
			if isShell {
				srv.asked = append(srv.asked, r.URL.String())
				srv.askedAt = time.Now()
			}
			srv.mu.Unlock()
			if isShell && hold {
				<-r.Context().Done()
				srv.mu.Lock()
				defer srv.mu.Unlock()
				srv.asked = append(srv.asked, r.URL.String()+" stopped")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			got := serve.ValidateAndMergeQueryParams(route, r.URL.Query())
			fixed := serve.FixedParams(route, []string{fixedParams}, got.Params)
			frame := serve.WithStyles([]byte(strings.Replace(string(shellFrame()), "<html>", `<html lang="`+cmp.Or(route.Language, "en")+`">`, 1)))
			if !got.IsValid() {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write(serve.BuildMissingParamsHTML(srv.artefact, path, route, r.URL.RawQuery, fixed, got.MissingNames, got.Invalid, serve.DatasetOptions{}, ""))
				return
			}
			var values []string
			for _, name := range []string{"REGION", "CITY", "STORE", "COUNT", "NOTE"} {
				values = append(values, strings.ReplaceAll(got.Params[name], "\x00", "+"))
			}
			contextHTML := `<bn-context><p id="r">` + html.EscapeString(strings.Join(values, "|")) + `</p><a href="/detail">all</a> <a href="/detail?REGION=West">West</a></bn-context>`
			_, _ = w.Write(serve.BuildHTML(frame, []byte(contextHTML), srv.artefact, path, route, r.URL.RawQuery, fixed, serve.DatasetOptions{}, time.Time{}, ""))
		})
	}
	srv.Server = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func (s *sidebarServer) set(change func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change()
}

// requests returns what the shell has asked for, as soon as there are atLeast.
func (s *sidebarServer) requests(atLeast int) []string {
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		s.mu.Lock()
		asked := slices.Clone(s.asked)
		s.mu.Unlock()
		if len(asked) >= atLeast || time.Now().After(deadline) {
			return asked
		}
	}
}

func openSidebar(t *testing.T, address string, width int64) context.Context {
	t.Helper()
	ctx, _ := a11yBrowser(t, address, width)
	waitTrue(ctx, t, serveStartedJS)
	return ctx
}

// waitSidebar waits until the page at the address is loaded.
func waitSidebar(ctx context.Context, t *testing.T, address string) {
	t.Helper()
	var got string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		got = evalJS[string](ctx, t, `decodeURIComponent(location.pathname + location.search) + (`+loadedJS+` ? '' : ' (loading)')`)
		if got == address {
			return
		}
	}
	t.Fatalf("the page is %s, want %s", got, address)
}

const (
	chipsJS = serveShellJS + `.querySelector('bino-chips').shadowRoot`
	// rowTextsJS is the text of each filter in the row of topbar.
	rowTextsJS  = `[...` + filtersJS + `.shadowRoot.querySelectorAll('bino-filter')].map(filter => filter.shadowRoot.querySelector('.picker, .locked').textContent.trim()).join(', ')`
	chipTextsJS = `[...` + chipsJS + `.querySelectorAll('li')].map(li => li.textContent.trim() + (li.querySelector('button') ? '' : ' (stays)')).join(', ')`
)

// pressEnter is Enter as a real keyboard does it: a button that gets the focus
// while the key is down must not take it as a click.
func pressEnter(ctx context.Context, t *testing.T) {
	t.Helper()
	for _, event := range []input.DispatchKeyEventParams{{Type: input.DispatchKeyEventTypeRawKeyDown}, {Type: kb.KeyChar, Text: "\r"}, {Type: kb.KeyUp}} {
		event.Key, event.Code, event.WindowsVirtualKeyCode = "Enter", "Enter", 13
		if _, err := chromedp.Call(ctx, input.DispatchKeyEvent, event); err != nil {
			t.Fatal(err)
		}
	}
}

func checkText(ctx context.Context, t *testing.T, what, js, want string) {
	t.Helper()
	if got := evalJS[string](ctx, t, js); got != want {
		t.Errorf("%s:\n got %s\nwant %s", what, got, want)
	}
}

// The menu has the order of the manifest, and a group stands where its first
// route stands. Without a header the title of the artefact is there.
func TestIntegration_ServeSidebarMenu(t *testing.T) { eachLayout(t, testServeSidebarMenu) }

func testServeSidebarMenu(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	ctx := openSidebar(t, srv.URL+"/start?NOTE=n&CITY=Kiel", 1300)
	const menuTextJS = `[...` + menuJS + `.querySelectorAll('h2, button .title, a')].map(el => !el.matches('a') ? '[' + el.textContent + ']' :
		(el.getAttribute('aria-current') === 'page' ? '*' : '') + el.querySelector('.title').textContent + ' ' + el.getAttribute('href')).join('\n')`
	checkText(ctx, t, "menu", menuTextJS, "*Start /start?CITY=Kiel&NOTE=n\n[Details]\nDetail /detail?NOTE=n\nZoom /zoom\nPlain /plain\nForm /form\nÜbersicht /de?CITY=Kiel&NOTE=n")
	checkText(ctx, t, "header", serveShellJS+`.querySelector('bino-markup[place=header]').shadowRoot.textContent.trim()`, "Sales")
	if evalJS[bool](ctx, t, serveShellJS+`.querySelector('#footer')?.offsetHeight > 0`) {
		t.Error("there is a footer without a text")
	}

	// The marker glides to the new entry.
	const marker = menuJS + `.querySelector('#marker')`
	const atActive = `((a, b) => ['left', 'top', 'width', 'height'].every(side => Math.abs(a[side] - b[side]) < 1) && a.width > 50)(` + marker + `.getBoundingClientRect(), ` + menuJS + `.querySelector('[aria-current]').getBoundingClientRect())`
	if layout == "stage" {
		openDock(ctx, t, dockMenuJS)
	}
	waitTrue(ctx, t, atActive)
	if layout == "stage" { // the menu closes with the click
		return
	}
	checkText(ctx, t, "time of the marker", `getComputedStyle(`+marker+`).transitionDuration`, "0.26s, 0.26s, 0.26s, 0.26s")
	evalVoid(ctx, t, `(async () => {
		const marker = `+marker+`, place = () => marker.offsetLeft + marker.offsetTop, from = place();
		`+clickRouteJS("Zoom")+`
		await new Promise(r => setTimeout(r, 60));
		window.between = place() - from;
	})()`)
	waitSidebar(ctx, t, "/zoom")
	waitTrue(ctx, t, atActive)
	whole := evalJS[float64](ctx, t, `((a, b) => a.offsetLeft + a.offsetTop - b.offsetLeft - b.offsetTop)(`+marker+`, `+menuJS+`.querySelector('a'))`)
	if between := evalJS[float64](ctx, t, `window.between`); between <= 0 || between >= whole {
		t.Errorf("60 ms after the click the marker has moved %.0f px, want a part of %.0f px", between, whole)
	}
	checkText(ctx, t, "title of the page", serveShellJS+`.querySelector('h1').textContent`, "Zoom")
}

// A link in the report takes the filters along too. Its own value counts more.
func TestIntegration_ServeSidebarKeepsFilters(t *testing.T) {
	eachLayout(t, testServeSidebarKeepsFilters)
}

func testServeSidebarKeepsFilters(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	for _, path := range []string{"/start", "/detail"} {
		route := srv.artefact.Spec.Routes[path]
		route.QueryParams = append(slices.Clone(route.QueryParams), config.LiveQueryParamSpec{Name: "REGION_max", Optional: true})
		srv.artefact.Spec.Routes[path] = route
	}
	ctx := openSidebar(t, srv.URL+"/start?REGION=North&REGION=South&NOTE=n&COUNT=4", 1300)
	click := func(link string) {
		t.Helper()
		evalVoid(ctx, t, `[...document.querySelectorAll('bn-context a')].find(a => a.textContent === '`+link+`').click()`)
	}
	click("all")
	waitSidebar(ctx, t, "/detail?REGION=North&REGION=South&NOTE=n")
	click("West")
	waitSidebar(ctx, t, "/detail?REGION=West")
	evalVoid(ctx, t, `history.go(-2)`)
	waitSidebar(ctx, t, "/start?REGION=North&REGION=South&NOTE=n&COUNT=4")
	click("West")
	waitSidebar(ctx, t, "/detail?NOTE=n&REGION=West")
	if layout == "topbar" {
		checkText(ctx, t, "row", rowTextsJS, "Region: West, NOTE: n, REGION_max: empty")
	} else if layout == "stage" {
		checkText(ctx, t, "number of filters", dockCountJS, "2")
	} else {
		checkText(ctx, t, "chips", chipTextsJS, "West, NOTE: n")
	}
	navigate(ctx, t, "/start?REGION=North&REGION_max=5") // this is not the end of a range
	waitSidebar(ctx, t, "/start?REGION=North&REGION_max=5")
	click("West")
	waitSidebar(ctx, t, "/detail?REGION_max=5&REGION=West")
	evalVoid(ctx, t, clickRouteJS("Plain"))
	waitSidebar(ctx, t, "/plain")
	if evalJS[bool](ctx, t, filtersJS+`?.offsetHeight > 0 || `+serveShellJS+`.querySelector('bino-chips')?.offsetHeight > 0`) {
		t.Error("a route without parameters shows filters")
	}
}

// The theme is for the shell. A report looks the same with each one.
func TestIntegration_ServeSidebarTheme(t *testing.T) { eachLayout(t, testServeSidebarTheme) }

func testServeSidebarTheme(t *testing.T, layout string) {
	const look = `(el => (style => ['color', 'backgroundColor', 'fontFamily', 'fontSize', 'lineHeight', 'colorScheme', 'letterSpacing'].map(name => style[name]).join(' | '))(getComputedStyle(el)))`
	report := make([]string, 0, 2)
	parts := map[string][]string{"sidebar": {"#side", "#bar"}, "topbar": {"#top", "#foot"}, "stage": {"#dock", "#dock"}}[layout]
	canvas := map[string]string{"sidebar": "rgb(238, 242, 243)", "topbar": "rgb(238, 242, 243)", "stage": "rgb(34, 41, 45)"}[layout]
	for _, tt := range []struct {
		theme                       config.ShellTheme
		side, text, canvas, pressed string
	}{
		{config.ShellTheme{}, "rgb(255, 255, 255)", "rgb(17, 22, 26)", canvas, "rgb(11, 114, 126) rgb(255, 255, 255)"},
		{config.ShellTheme{Accent: "#ffd400", Background: "#101418", Text: "#f4f6f7", Canvas: "#20262b"},
			"rgb(16, 20, 24)", "rgb(244, 246, 247)", "rgb(32, 38, 43)", "rgb(255, 212, 0) rgb(17, 22, 26)"},
	} {
		srv := startSidebarServer(t, config.ShellSpec{Layout: layout, Theme: tt.theme, Footer: "Questions?"})
		ctx := openSidebar(t, srv.URL+"/start?REGION=North", 1300)
		waitTrue(ctx, t, `!!document.querySelector('#r')`)
		report = append(report, evalJS[string](ctx, t, `['bn-context', '#r', 'bn-context a'].map(s => `+look+`(document.querySelector(s))).join('\n')`))
		for _, check := range [][3]string{
			{parts[0], `getComputedStyle(` + serveShellJS + `.querySelector('` + parts[0] + `')).backgroundColor`, tt.side},
			{parts[1], `getComputedStyle(` + serveShellJS + `.querySelector('` + parts[1] + `')).backgroundColor`, tt.side},
			{"text", `getComputedStyle(` + menuJS + `.querySelector('a')).color`, tt.text},
			{"canvas", `getComputedStyle(document.querySelector('bino-serve-shell')).backgroundColor`, tt.canvas},
			{"pressed button", `(style => style.backgroundColor + ' ' + style.color)(getComputedStyle(` + filterJS("REGION") + `.querySelector('[aria-pressed=true]')))`, tt.pressed},
			{"status line", `getComputedStyle(` + statusJS + `.querySelector('p')).color`, "rgb(255, 255, 255)"},
		} {
			checkText(ctx, t, check[0], check[1], check[2])
		}
	}
	if report[0] != report[1] {
		t.Errorf("the theme changes the report:\n%s\nand\n%s", report[0], report[1])
	}
}

// Few options are buttons. A longer list is a button that opens a menu with a
// search field, here used by keyboard only.
func TestIntegration_ServeSidebarPicker(t *testing.T) { eachLayout(t, testServeSidebarPicker) }

func testServeSidebarPicker(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	two := map[string]string{"sidebar": "2", "topbar": "Berlin, Hamburg", "stage": "2"}[layout] // the row has room for two names
	ctx := openSidebar(t, srv.URL+"/start", 1300)
	button := func(name string) string { return filterJS(name) + `.querySelector('.picker')` }
	popup := func(name string) string { return filterJS(name) + `.querySelector('bino-popup[open] .popup')` }
	texts := func(name string) string {
		return `[` + button(name) + `.textContent.trim(), ` + button(name) + `.ariaExpanded, [...` + popup(name) + `?.querySelectorAll('li') || []].map(li =>
			(li.querySelector(':checked, [aria-pressed=true]') ? '*' : '') + li.textContent.trim()).join(' ')].join(' | ')`
	}
	focus := func(name string) string {
		return `(el => el === ` + button(name) + ` ? 'button' : el.type === 'search' ? 'search' : el.value || el.tagName)(` + deepActive + `)`
	}
	checkText(ctx, t, "nothing chosen", texts("CITY"), "City: No selection | false | ")
	checkText(ctx, t, "count as buttons", filterJS("REGION")+`.querySelector('.side').textContent`, "No selection")

	if layout == "stage" {
		openDock(ctx, t, dockFiltersJS)
	}
	evalVoid(ctx, t, button("CITY")+`.focus()`)
	pressKey(ctx, t, kb.Enter)
	waitTrue(ctx, t, focus("CITY")+` === 'search'`)
	checkText(ctx, t, "opened", texts("CITY"), "City: No selection | true | Berlin Bremen Dresden Erfurt Hamburg Kiel Köln Mainz")
	pressKey(ctx, t, "B")
	pressKey(ctx, t, "r")
	checkText(ctx, t, "searched", texts("CITY"), "City: No selection | true | Bremen")
	pressKey(ctx, t, kb.Backspace)
	checkText(ctx, t, "searched for b", texts("CITY"), "City: No selection | true | Berlin Bremen Hamburg")
	pressKey(ctx, t, kb.ArrowDown)
	pressKey(ctx, t, " ")
	pressKey(ctx, t, kb.ArrowDown)
	pressKey(ctx, t, kb.ArrowDown)
	pressKey(ctx, t, " ")
	// The list stays open while the page loads and after it.
	waitSidebar(ctx, t, "/start?CITY=Berlin&CITY=Hamburg")
	checkText(ctx, t, "two chosen", texts("CITY"), "City: "+two+" | true | *Berlin Bremen *Hamburg")
	checkText(ctx, t, "focus", focus("CITY"), "Hamburg")
	checkText(ctx, t, "report", `document.querySelector('#r').textContent`, "|Berlin+Hamburg|Store B|3|")
	pressKey(ctx, t, kb.Escape)
	checkText(ctx, t, "closed", texts("CITY"), "City: "+two+" | false | ")
	checkText(ctx, t, "focus after Escape", focus("CITY"), "button")

	// One value: a pick closes the list. Enter in the search picks the first one.
	evalVoid(ctx, t, button("STORE")+`.focus()`)
	pressKey(ctx, t, " ")
	waitTrue(ctx, t, focus("STORE")+` === 'search'`)
	checkText(ctx, t, "one value", texts("STORE"), "Store: Store B | true | Store A *Store B Store C Store D Store E Store F Store G Store H")
	for _, key := range "e d" {
		pressKey(ctx, t, string(key))
	}
	pressEnter(ctx, t)
	waitSidebar(ctx, t, "/start?CITY=Berlin&CITY=Hamburg&STORE=Store+D")
	checkText(ctx, t, "one value picked", texts("STORE"), "Store: Store D | false | ")
	checkText(ctx, t, "focus after the pick", focus("STORE"), "button")

	// The value that is already chosen closes the list too.
	evalVoid(ctx, t, button("STORE")+`.click()`)
	waitTrue(ctx, t, focus("STORE")+` === 'search'`)
	for _, key := range "e d" {
		pressKey(ctx, t, string(key))
	}
	pressEnter(ctx, t)
	waitTrue(ctx, t, `!`+popup("STORE"))
	checkText(ctx, t, "same value picked", texts("STORE"), "Store: Store D | false | ")

	// A click outside closes it, a search without a result says so.
	evalVoid(ctx, t, button("STORE")+`.click()`)
	waitTrue(ctx, t, focus("STORE")+` === 'search'`)
	pressKey(ctx, t, "x")
	checkText(ctx, t, "no result", popup("STORE")+`.querySelector('[role=status]').textContent`, "Nothing found")
	if err := chromedp.Do(ctx, chromedp.MouseClickXY(900, 600)); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, `!`+popup("STORE"))
}

// More than one value: the page waits 0.4 s for the next tick.
func TestIntegration_ServeSidebarTicks(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{})
	ctx := openSidebar(t, srv.URL+"/start", 1300)
	tick := func(value string) time.Time {
		t.Helper()
		evalVoid(ctx, t, pickJS("REGION", value))
		return time.Now()
	}
	tick("North")
	time.Sleep(200 * time.Millisecond)
	tick("South")
	time.Sleep(200 * time.Millisecond)
	last := tick("West")
	checkText(ctx, t, "count", filterJS("REGION")+`.querySelector('.side').textContent`, "3 chosen")
	waitSidebar(ctx, t, "/start?REGION=North&REGION=South&REGION=West")
	if got := srv.requests(1); len(got) != 1 {
		t.Errorf("requests = %q, want one", got)
	}
	var wait time.Duration
	srv.set(func() { wait = srv.askedAt.Sub(last) })
	if wait < 350*time.Millisecond || wait > time.Second {
		t.Errorf("the request came %s after the last tick, want 0.4 s", wait)
	}

	// Taken back in time, there is nothing to load.
	tick("North")
	tick("North")
	waitTrue(ctx, t, loadedJS)
	time.Sleep(600 * time.Millisecond)
	if got := srv.requests(1); len(got) != 1 {
		t.Errorf("requests after a tick that was taken back = %q, want no new one", got)
	}

	// A newer tick stops the request of the older one.
	srv.set(func() { srv.hold, srv.asked = true, nil })
	tick("South")
	srv.requests(1)
	tick("West")
	want := []string{"/start?REGION=North&REGION=West", "/start?REGION=North&REGION=West stopped", "/start?REGION=North"}
	if got := srv.requests(3); !slices.Equal(got, want) {
		t.Errorf("requests = %q, want %q", got, want)
	}
}

// Each of the other filters applies by itself, without a button for it.
func TestIntegration_ServeSidebarApplies(t *testing.T) { eachLayout(t, testServeSidebarApplies) }

func testServeSidebarApplies(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	ctx := openSidebar(t, srv.URL+"/start", 1300)
	click := func(js string) {
		t.Helper()
		at := evalJS[[]float64](ctx, t, `(b => [b.left + b.width / 2, b.top + b.height / 2])(`+js+`.getBoundingClientRect())`)
		if err := chromedp.Do(ctx, chromedp.MouseClickXY(at[0], at[1])); err != nil {
			t.Fatal(err)
		}
	}
	// In a row the control of a filter is in a menu.
	open := func(name string) {
		t.Helper()
		if layout == "topbar" {
			click(filterJS(name) + `.querySelector('.picker')`)
			waitTrue(ctx, t, deepActive+` === `+controlJS(name))
		} else {
			openRowMenu(ctx, t, layout, name)
		}
	}
	// The buttons of a number. At the end of its range one of them is off.
	open("COUNT")
	more := filterJS("COUNT") + `.querySelector('[aria-label="Count: more"]')`
	click(more)
	waitSidebar(ctx, t, "/start?COUNT=4")
	click(more)
	waitSidebar(ctx, t, "/start?COUNT=5")
	// It keeps the focus there.
	click(more)
	checkText(ctx, t, "button at the maximum", `(el => el.ariaLabel + ' ' + el.ariaDisabled)(`+deepActive+`)`, "Count: more true")
	waitSidebar(ctx, t, "/start?COUNT=5")
	// Enter in a number and in a text.
	evalVoid(ctx, t, controlJS("COUNT")+`.select()`)
	pressKey(ctx, t, "2")
	pressEnter(ctx, t)
	waitSidebar(ctx, t, "/start?COUNT=2")
	open("NOTE")
	click(controlJS("NOTE"))
	pressKey(ctx, t, "a")
	time.Sleep(300 * time.Millisecond)
	waitSidebar(ctx, t, "/start?COUNT=2") // still typing
	pressEnter(ctx, t)
	waitSidebar(ctx, t, "/start?COUNT=2&NOTE=a")
	// Leaving the field sends it too, also by a click in the menu.
	if layout == "topbar" {
		open("NOTE")
		evalVoid(ctx, t, controlJS("NOTE")+`.setSelectionRange(1, 1)`)
	}
	pressKey(ctx, t, "b")
	note := "a"
	if layout == "stage" { // the first click opens the menu
		click(dockMenuJS + `.querySelector('button')`)
		note = "ab"
		waitSidebar(ctx, t, "/start?COUNT=2&NOTE=ab")
		waitTrue(ctx, t, dockMenuJS+`.open`)
	}
	click(menuJS + `.querySelectorAll('a')[5]`)
	waitSidebar(ctx, t, "/de?COUNT=2&NOTE=ab")
	evalVoid(ctx, t, `history.back()`)
	waitSidebar(ctx, t, "/start?COUNT=2&NOTE="+note)
	// A slider moves with the arrow keys.
	open("SPAN")
	evalVoid(ctx, t, controlJS("SPAN_max")+`.focus()`)
	pressKey(ctx, t, kb.ArrowLeft)
	waitSidebar(ctx, t, "/start?COUNT=2&NOTE="+note+"&SPAN=0&SPAN_max=8")
	checkText(ctx, t, "label of the sliders", filterJS("SPAN")+`.querySelector('.side').textContent`, "0 to 8")
}

// A filter that the host fixed shows the value of the page, and not the one of
// the address.
func TestIntegration_ServeSidebarFixedFilter(t *testing.T) {
	eachLayout(t, testServeSidebarFixedFilter)
}

func testServeSidebarFixedFilter(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	srv.fixed = " REGION ,COUNT,,UNKNOWN"
	ctx := openSidebar(t, srv.URL+"/start?REGION=South&REGION=North&COUNT=4&NOTE=a", 1300)
	locked := func(name string) string {
		return `(root => root.querySelector('.locked')?.textContent.trim() + ' ' + root.querySelectorAll('button:not(.picker), input').length + ' ' + !!root.querySelector('.locked svg'))(` + filterJS(name) + `)`
	}
	checkText(ctx, t, "REGION", locked("REGION"), "North, South (cannot be changed here) 0 true")
	checkText(ctx, t, "COUNT", locked("COUNT"), "4 (cannot be changed here) 0 true")
	checkText(ctx, t, "NOTE", locked("NOTE"), "undefined 1 false")
	if layout == "topbar" {
		checkText(ctx, t, "row", rowTextsJS, "Region: North, South (cannot be changed here), City: No selection, Store: Store B, Count: 4 (cannot be changed here), Note: a, Span: 0 to 9")
	} else if layout == "stage" {
		checkText(ctx, t, "number of filters", dockCountJS, "1")
	} else {
		checkText(ctx, t, "chips", chipTextsJS, "Note: a")
	}

	// The proxy sends other values than the address says.
	evalVoid(ctx, t, `window.fetch = (fetch => (url, options) => fetch(url.replace('COUNT=4', 'COUNT=1').replace('REGION=South&', ''), options))(window.fetch)`)
	evalVoid(ctx, t, typeJS("NOTE", "b")+sendJS("NOTE"))
	waitSidebar(ctx, t, "/start?REGION=South&REGION=North&COUNT=4&NOTE=b")
	checkText(ctx, t, "REGION of the server", locked("REGION"), "North (cannot be changed here) 0 true")
	checkText(ctx, t, "COUNT of the server", locked("COUNT"), "1 (cannot be changed here) 0 true")

	// Reset leaves them.
	const reset = filtersJS + `.shadowRoot.querySelector('.link')`
	evalVoid(ctx, t, reset+`.click()`)
	waitSidebar(ctx, t, "/start?REGION=South&REGION=North&COUNT=4")
	if evalJS[bool](ctx, t, `!!`+reset+` || !!`+serveShellJS+`.querySelector('bino-chips')?.shadowRoot.querySelector('button')`) {
		t.Error("Reset shows without a filter that can go back")
	}
	// Without the header the reader can change them.
	srv.set(func() { srv.fixed = "" })
	evalVoid(ctx, t, typeJS("NOTE", "c")+sendJS("NOTE"))
	waitSidebar(ctx, t, "/start?REGION=South&REGION=North&COUNT=4&NOTE=c")
	checkText(ctx, t, "without the header", locked("REGION"), "undefined 4 false")
	// A fixed value that is missing does not come from the reader.
	srv.set(func() { srv.fixed = "YEAR" })
	evalVoid(ctx, t, clickRouteJS("Form"))
	waitSidebar(ctx, t, "/form")
	checkText(ctx, t, "YEAR", locked("YEAR"), "No selection (cannot be changed here) 0 true")
}

// The active filters stand in the bar, each with a button that takes it away.
func TestIntegration_ServeSidebarChips(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{})
	ctx := openSidebar(t, srv.URL+"/start?REGION=North&REGION=South&STORE=Store+D&COUNT=3&SPAN=2&SPAN_max=5", 1300)
	checkText(ctx, t, "chips", chipTextsJS, "North, South, Store D, Span: 2 to 5") // COUNT has its default
	const names = `[...` + chipsJS + `.querySelectorAll('li button')].map(b => b.ariaLabel).join(', ')`
	checkText(ctx, t, "names", names, "Remove Region: North, Remove Region: South, Remove Store: Store D, Remove Span: 2 to 5")

	evalVoid(ctx, t, chipsJS+`.querySelector('li button').focus()`)
	pressKey(ctx, t, kb.Enter)
	waitSidebar(ctx, t, "/start?REGION=South&STORE=Store+D&COUNT=3&SPAN=2&SPAN_max=5")
	checkText(ctx, t, "focus after one is gone", `(`+deepActive+`).ariaLabel`, "Remove Region: South")
	pressKey(ctx, t, " ")
	waitSidebar(ctx, t, "/start?STORE=Store+D&COUNT=3&SPAN=2&SPAN_max=5")
	evalVoid(ctx, t, chipsJS+`.querySelector('[aria-label="Remove Span: 2 to 5"]').focus()`) // the last one
	pressKey(ctx, t, kb.Enter)
	waitSidebar(ctx, t, "/start?STORE=Store+D&COUNT=3")
	checkText(ctx, t, "focus after the last one is gone", `(`+deepActive+`).ariaLabel`, "Remove Store: Store D")
	// Reset is there and below the filters. The focus stays in the page when it goes.
	evalVoid(ctx, t, filtersJS+`.shadowRoot.querySelector('.link').focus()`)
	pressKey(ctx, t, kb.Enter)
	waitSidebar(ctx, t, "/start")
	checkText(ctx, t, "chips after Reset", chipTextsJS, "")
	checkText(ctx, t, "focus after Reset", `(`+deepActive+`).tagName`, "H1")
	evalVoid(ctx, t, `history.back()`)
	waitSidebar(ctx, t, "/start?STORE=Store+D&COUNT=3")

	// A page that needs a value has no button to take it away.
	evalVoid(ctx, t, clickRouteJS("Form")+`void 0`)
	waitSidebar(ctx, t, "/form")
	evalVoid(ctx, t, pickJS("YEAR", "2026"))
	waitSidebar(ctx, t, "/form?YEAR=2026")
	checkText(ctx, t, "chips of a required value", chipTextsJS, "2026 (stays)")
}

// The options of a DataSet that failed.
func TestIntegration_ServeSidebarOptionsFailed(t *testing.T) {
	eachLayout(t, testServeSidebarOptionsFailed)
}

func testServeSidebarOptionsFailed(t *testing.T, layout string) {
	button, values := "#param-REGION", "[XX + EU]"
	if layout == "topbar" {
		button, values = "#param-REGION-button", "[XX, EU]"
	}
	srv := serveSelectPages(t, layout)
	defer srv.Close()
	ctx := openSidebar(t, srv.URL+"/failed?REGION=XX&REGION=EU", 1300)
	text := filterJS("REGION") + `.querySelector('#param-REGION-options').textContent`
	checkText(ctx, t, "text", text, "Options could not be loaded.")
	checkText(ctx, t, "description", filterJS("REGION")+`.querySelector('`+button+`').getAttribute('aria-describedby')`, "param-REGION-options")
	checkText(ctx, t, "value", filterTextsJS, values)
	// Only the page without a value has the language of its route in this server.
	checkText(openSidebar(t, srv.URL+"/failed", 1300), t, "German text", text, "Die Optionen konnten nicht geladen werden.")
}

// The folded sidebar has the first letters of each route, with its title next to
// them. The browser keeps it folded.
func TestIntegration_ServeSidebarFolded(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Header: "**Company**", Footer: "Questions?"})
	ctx := openSidebar(t, srv.URL+"/start?REGION=North&REGION=South&COUNT=5", 1300)
	const width = `Math.round(` + serveShellJS + `.querySelector('#side').getBoundingClientRect().width)`
	const visible = `['#head bino-markup', 'bino-menu', 'bino-filters', '#open-filters', '#footer'].filter(s => ` + serveShellJS + `.querySelector(s).offsetHeight > 0).join(' ')`
	fold := serveShellJS + `.querySelector('#fold')`
	if got := evalJS[int](ctx, t, width); got != 272 {
		t.Errorf("sidebar is %d px wide, want 272", got)
	}
	checkText(ctx, t, "parts", visible, "#head bino-markup bino-menu bino-filters #footer")
	evalVoid(ctx, t, fold+`.click()`)
	waitTrue(ctx, t, width+` === 64`)
	checkText(ctx, t, "folded parts", visible, "bino-menu #open-filters")
	checkText(ctx, t, "state", fold+`.ariaExpanded + ' ' + `+fold+`.ariaLabel`, "false Open the sidebar")
	checkText(ctx, t, "letters", `[...`+menuJS+`.querySelectorAll('.initials')].map(i => i.offsetHeight > 0 && i.textContent).join(' ')`, "St De Zo Pl Fo Üb")

	evalVoid(ctx, t, menuJS+`.querySelectorAll('a')[2].focus()`)
	waitTrue(ctx, t, `(tip => tip?.textContent === 'Zoom' && tip.getBoundingClientRect().left > 64)(`+menuJS+`.querySelector('#tip'))`)
	pressKey(ctx, t, kb.Escape)
	waitTrue(ctx, t, `!`+menuJS+`.querySelector('#tip')`)
	pressKey(ctx, t, kb.Enter)
	waitSidebar(ctx, t, "/zoom")

	if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+"/start?REGION=North&REGION=South&COUNT=5")); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, serveStartedJS)
	if got := evalJS[int](ctx, t, width); got != 64 {
		t.Errorf("after a reload the sidebar is %d px wide, want 64", got)
	}
	open := serveShellJS + `.querySelector('#open-filters button')`
	checkText(ctx, t, "button of the filters", open+`.ariaLabel + ' ' + `+open+`.textContent.trim()`, "Open the filters, 2 active 2")
	evalVoid(ctx, t, open+`.click()`)
	waitTrue(ctx, t, width+` === 272 && `+filtersJS+`.offsetHeight > 0`)
	checkText(ctx, t, "focus", `(`+deepActive+`).id`, "fold")
}

// On a phone the menu and the filters are in a sheet.
func TestIntegration_ServeSidebarPhone(t *testing.T) { eachLayout(t, testServeSidebarPhone) }

func testServeSidebarPhone(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout, Header: "**Company**", Footer: "Questions?"})
	ctx := openSidebar(t, srv.URL+"/start?REGION=North", 390)
	const isOpen = `(side => !side.inert && side.getAttribute('role') === 'dialog' && Math.round(side.getBoundingClientRect().left) === 0)(` + serveShellJS + `.querySelector('#side'))`
	const isClosed = `(side => side.inert && side.getBoundingClientRect().right <= 0 && getComputedStyle(side).visibility === 'hidden')(` + serveShellJS + `.querySelector('#side'))`
	openButton := serveShellJS + `.querySelector('#open-sheet')`
	open := func() {
		t.Helper()
		evalVoid(ctx, t, openButton+`.focus()`)
		pressKey(ctx, t, kb.Enter)
		waitTrue(ctx, t, isOpen+` && (`+deepActive+`).id === 'close'`)
	}
	waitTrue(ctx, t, isClosed)
	checkText(ctx, t, "bar", `['#open-sheet', 'h1', 'bino-chips', '#fold'].filter(s => `+serveShellJS+`.querySelector(s).offsetHeight > 0).join(' ')`, "#open-sheet h1 bino-chips")

	open()
	if !evalJS[bool](ctx, t, serveShellJS+`.querySelector('#content').inert && `+serveShellJS+`.querySelector('#bar').inert && `+openButton+`.ariaExpanded === 'true'`) {
		t.Error("the page behind the sheet can be used")
	}
	pressKey(ctx, t, kb.Escape)
	waitTrue(ctx, t, isClosed+` && (`+deepActive+`).id === 'open-sheet'`)

	// The sheet stays for the next filter, and goes with a click in the menu.
	open()
	evalVoid(ctx, t, pickJS("REGION", "South"))
	waitSidebar(ctx, t, "/start?REGION=North&REGION=South")
	waitTrue(ctx, t, isOpen)
	evalVoid(ctx, t, filterJS("CITY")+`.querySelector('.picker').click()`)
	waitTrue(ctx, t, `(b => !!b && b.left >= 0 && b.right <= 390 && b.bottom <= 800 && b.height > 200)(`+filterJS("CITY")+`.querySelector('bino-popup[open] .popup')?.getBoundingClientRect())`)
	pressKey(ctx, t, kb.Escape) // only the list
	waitTrue(ctx, t, isOpen+` && !`+filterJS("CITY")+`.querySelector('bino-popup[open]')`)
	evalVoid(ctx, t, clickRouteJS("Form"))
	waitSidebar(ctx, t, "/form")
	waitTrue(ctx, t, isClosed)

	// A form that is filled in becomes a report, so the sheet goes.
	open()
	evalVoid(ctx, t, pickJS("YEAR", "2026"))
	waitSidebar(ctx, t, "/form?YEAR=2026")
	waitTrue(ctx, t, isClosed)

	open()
	if err := chromedp.Do(ctx, chromedp.MouseClickXY(370, 400)); err != nil { // next to the sheet
		t.Fatal(err)
	}
	waitTrue(ctx, t, isClosed)

	// Many chips scroll in their own row, the page does not get wider.
	navigate(ctx, t, "/start?REGION=North&REGION=South&REGION=West&REGION=Export&CITY=Berlin&CITY=Bremen&CITY=Dresden&STORE=Store+D&COUNT=5")
	waitTrue(ctx, t, loadedJS+` && `+chipsJS+`.querySelectorAll('li').length === 6`) // four regions are one chip
	checkText(ctx, t, "chip of many values", chipsJS+`.querySelector('li').textContent.trim()`, "Region: 4 chosen")
	if evalJS[bool](ctx, t, `document.documentElement.scrollWidth > 390 || `+serveShellJS+`.querySelector('.link, bino-chips').getBoundingClientRect().right > 390`) {
		t.Error("the page is wider than the screen")
	}
	// A wide window has its layout again, without a sheet.
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(1300, 800)); err != nil {
		t.Fatal(err)
	}
	if layout == "topbar" {
		waitTrue(ctx, t, `(shell => shell.querySelector('#top').offsetWidth === 1300 && !shell.querySelector('#side, #bar'))(`+serveShellJS+`)`)
		return
	} else if layout == "stage" {
		waitTrue(ctx, t, `(shell => shell.querySelector('#dock').offsetWidth > 100 && !shell.querySelector('#side, #bar'))(`+serveShellJS+`)`)
		return
	}
	waitTrue(ctx, t, `(side => !side.inert && !side.hasAttribute('role') && side.getBoundingClientRect().left === 0)(`+serveShellJS+`.querySelector('#side'))`)
}

// The header and the footer stay in view, however many filters there are.
func TestIntegration_ServeSidebarScrollsInTheMiddle(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Header: "**Company**", Footer: "Questions?"})
	route := srv.artefact.Spec.Routes["/start"]
	route.QueryParams = slices.Clone(route.QueryParams)
	for i := range 12 {
		route.QueryParams = append(route.QueryParams, config.LiveQueryParamSpec{Name: fmt.Sprintf("N%d", i), Type: "number", Optional: true})
	}
	for _, i := range []int{0, 1} { // required, as buttons and as a list
		last := route.QueryParams[i]
		last.Name, last.Optional = last.Name+"_LAST", false
		route.QueryParams = append(route.QueryParams, last)
	}
	srv.artefact.Spec.Routes["/start"] = route
	for _, width := range []int64{1300, 390} {
		ctx := openSidebar(t, srv.URL+"/start", width)
		waitTrue(ctx, t, `(m => m.scrollHeight > m.clientHeight + 300)(`+serveShellJS+`.querySelector('#middle'))`)
		if over := evalJS[int](ctx, t, `(s => s.scrollHeight - s.clientHeight)(`+serveShellJS+`.querySelector('#side'))`); over != 0 {
			t.Errorf("at %d px the sidebar itself scrolls by %d px", width, over)
		}
	}
}

// The texts have the language of the route.
func TestIntegration_ServeSidebarLanguage(t *testing.T) { eachLayout(t, testServeSidebarLanguage) }

func testServeSidebarLanguage(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	srv.fixed = "NOTE"
	ctx := openSidebar(t, srv.URL+"/start?CITY=Kiel&COUNT=5&SPAN=1&SPAN_max=5", 1300)
	openCity := func() {
		t.Helper()
		if layout == "stage" {
			openDock(ctx, t, dockFiltersJS)
		}
		evalVoid(ctx, t, filterJS("CITY")+`.querySelector('.picker').click()`)
	}
	openCity()
	const allTexts = `(function texts(root) {
		return [...root.querySelectorAll('*')].flatMap(el => el.matches('style, script, bn-context *, .title, .initials') ? [] : [
			el.getAttribute('aria-label'), el.getAttribute('title'), el.getAttribute('placeholder'),
			...[...el.childNodes].filter(n => n.nodeType === 3).map(n => n.data.trim()),
			...(el.shadowRoot ? texts(el.shadowRoot) : [])]).filter(Boolean);
	})(document.body).filter((text, i, all) => /\p{L}{2}/u.test(text) && all.indexOf(text) === i).sort().join('\n')`
	names := []string{"Berlin", "Bremen", "City", "Count", "Details", "Dresden", "Erfurt", "Export", "Hamburg", "Kiel", "Köln", "Mainz", "North", "Note", "Region", "Sales", "South", "Span", "Store", "Store B", "West"}
	check := func(lang string, want ...string) {
		t.Helper()
		want = append(want, names...)
		slices.Sort(want)
		checkText(ctx, t, "language", `document.documentElement.lang`, lang)
		checkText(ctx, t, "texts in "+lang, allTexts, strings.Join(want, "\n"))
	}
	en := []string{"Pages", "Filters", "No selection", "Search", "Count: less", "Count: more", "1 to 5", "Span minimum", "Span maximum",
		"Reset all filters", "Reset", "empty", "cannot be changed here", "Start"}
	de := []string{"Seiten", "Filter", "Keine Auswahl", "Suchen", "Count: weniger", "Count: mehr", "1 bis 5", "Span Minimum", "Span Maximum",
		"Alle Filter zurücksetzen", "Zurücksetzen", "leer", "hier nicht änderbar", "Übersicht"}
	if layout == "topbar" {
		names = append(names, "Plain", "Form") // the title of a tab, that can be cut
		en = append(en, "Übersicht", "1 chosen", "More", "City: Kiel", "Region: No selection", "Store: Store B", "Note: empty", "Count: 5", "Span: 1 to 5")
		de = append(de, "Start", "1 gewählt", "Mehr", "City: Kiel", "Region: Keine Auswahl", "Store: Store B", "Note: leer", "Count: 5", "Span: 1 bis 5")
	} else if layout == "stage" {
		en = append(en, "Menu and filters", "Pages: Start", "Open the filters, 3 active")
		de = append(de, "Menü und Filter", "Seiten: Übersicht", "Filter öffnen, 3 aktiv")
	} else {
		en = append(en, "Menu and filters", "Fold the sidebar", "Close", "Open the filters", "Open the filters, 3 active", "Open menu and filters",
			"Active filters", "Remove City: Kiel", "Remove Count: 5", "Remove Span: 1 to 5", "Count: 5", "Span: 1 to 5")
		de = append(de, "Menü und Filter", "Seitenleiste einklappen", "Schließen", "Filter öffnen", "Filter öffnen, 3 aktiv", "Menü und Filter öffnen",
			"Aktive Filter", "City: Kiel entfernen", "Count: 5 entfernen", "Span: 1 bis 5 entfernen", "Count: 5", "Span: 1 bis 5")
	}
	check("en", en...)
	evalVoid(ctx, t, clickRouteJS("Übersicht"))
	waitTrue(ctx, t, `location.pathname === '/de' && `+loadedJS)
	openCity()
	check("de", de...)

	// The messages and the steps of a load.
	evalVoid(ctx, t, typeJS("COUNT", "9")+sendJS("COUNT"))
	waitTrue(ctx, t, `document.querySelector('.bino-missing-text')?.textContent.replace(/\s+/g, ' ').trim() === 'Dieser Wert ist nicht möglich Count: „9“ ist nicht erlaubt. Bitte eine Zahl von 1 bis 5 eingeben.'`)
	srv.set(func() { srv.hold = true })
	evalVoid(ctx, t, typeJS("COUNT", "2")+sendJS("COUNT"))
	waitTrue(ctx, t, statusJS+`.textContent.replace(/\s+/g, ' ').trim() === 'Lädt Übersicht. Das dauert länger als sonst. Abbrechen'`)
}

// Tab reaches every control, and the reader sees where the focus is. Each one is
// large enough to hit.
func TestIntegration_ServeSidebarKeyboard(t *testing.T) { eachLayout(t, testServeSidebarKeyboard) }

func testServeSidebarKeyboard(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout, Header: "**Company**", Footer: "[Help](https://example.com)"})
	for _, width := range []int64{1300, 390} {
		ctx := openSidebar(t, srv.URL+"/start?REGION=North", width)
		if width < 1024 {
			evalVoid(ctx, t, serveShellJS+`.querySelector('#open-sheet').click()`)
			waitTrue(ctx, t, `(`+deepActive+`).id === 'close'`)
		}
		var got []string
		for i := range 40 {
			if i > 0 || width > 1024 { // the sheet starts with the focus on its button
				pressKey(ctx, t, kb.Tab)
			}
			stop := evalJS[string](ctx, t, `(el => {
				if (el === document.body) return '';
				if (el.closest('bn-context')) return 'report';
				const box = (el.type === 'checkbox' ? el.closest('label') : el).getBoundingClientRect(), ring = getComputedStyle(el, el.type === 'range' ? '::-webkit-slider-thumb' : null);
				return [el.ariaLabel || el.id || el.querySelector('.title')?.textContent || el.textContent.trim(),
					box.width < 24 || box.height < 24 ? 'only ' + box.width + ' x ' + box.height : '',
					el.type !== 'range' && (ring.outlineStyle === 'none' || parseFloat(ring.outlineWidth) < 2) ? 'no focus ring' : ''].filter(Boolean).join(', ');
			})(`+deepActive+`)`)
			if stop == "" || stop == "report" && layout == "sidebar" { // the last part
				break
			}
			got = append(got, stop)
		}
		want := []string{"Fold the sidebar", "Start", "Detail", "Zoom", "Plain", "Form", "Übersicht", "North", "South", "West", "Export",
			"param-CITY", "param-STORE", "param-COUNT", "param-NOTE", "Span minimum", "Span maximum", "Reset all filters", "Help"}
		switch {
		case width < 1024:
			want[0] = "Close"
		case layout == "topbar":
			want = []string{"Start", "Details", "Plain", "Form", "Übersicht", "param-REGION-button", "param-CITY-button", "param-STORE-button",
				"param-COUNT-button", "param-NOTE-button", "param-SPAN-button", "Reset all filters", "report", "report", "Help"}
		case layout == "stage":
			want = []string{"Pages: Start", "Open the filters, 1 active", "report", "report"}
		default:
			want = append(want, "Remove Region: North", "Reset")
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%d px: stops\n%s\nwant\n%s", width, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

// Long names and values stay readable in their place.
func TestIntegration_ServeSidebarLongTexts(t *testing.T) { eachLayout(t, testServeSidebarLongTexts) }

func testServeSidebarLongTexts(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout, Header: `<img src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='34' height='34'/%3E" alt=""> **Musterfirma GmbH & Co. KG** <small>Sales</small>`})
	items := func(values ...string) *config.LiveQueryParamOptions {
		options := &config.LiveQueryParamOptions{}
		for _, value := range values {
			options.Items = append(options.Items, config.LiveQueryParamOptionItem{Value: value})
		}
		return options
	}
	const long = "Umsatzsteuervoranmeldungszeitraumsverlängerungsantrag"
	srv.artefact.Spec.Routes["/plain"] = config.LiveRouteSpec{Title: long, QueryParams: []config.LiveQueryParamSpec{
		{Name: "AMOUNT", Type: "select", Optional: true, Options: items("BRUTTOUMSATZ", "NETTOUMSATZ")},
		{Name: "SHORT", Type: "select", Optional: true, Options: items("Gross", "Net")},
		{Name: "WIDE", Type: "select", Multiple: true, Optional: true, Options: items(strings.Repeat("W", 20), "B")},
		{Name: "PLANT", Type: "select", Multiple: true, Options: items(long+" 1", long+" 2", long+" 3", "D", "E", "F", "G")},
		{Name: "NOTE", Optional: true},
	}}
	ctx := openSidebar(t, srv.URL+"/plain?"+url.Values{"PLANT": {long + " 1", long + " 2", long + " 3"}, "NOTE": {strings.Repeat("n", 180)}}.Encode(), 1100)
	if layout == "topbar" {
		// A button cuts its text and has all of it in its title, a menu does not cut.
		checkText(ctx, t, "buttons", allFiltersJS+`.map(f => f.shadowRoot.querySelector('.picker')).filter(b => b.getBoundingClientRect().right > innerWidth - 8 || b.scrollWidth > b.clientWidth).length + ' ' + `+
			filterJS("NOTE")+`.querySelector('.picker').title.length`, "0 186")
		for _, name := range []string{"AMOUNT", "SHORT", "WIDE", "PLANT"} {
			evalVoid(ctx, t, filterJS(name)+`.querySelector('.picker').click()`)
			waitTrue(ctx, t, `(box => box.width > 0 && box.right <= innerWidth - 8)(`+boxJS+`)`)
			checkText(ctx, t, "texts in the menu of "+name, `(box => [...`+filterJS(name)+`.querySelectorAll('[value]')].filter(b => b.scrollWidth > b.clientWidth || b.getBoundingClientRect().right > box.right).map(b => b.textContent).join())(`+boxJS+`)`, "")
			evalVoid(ctx, t, filterJS(name)+`.querySelector('.picker').click()`)
			waitTrue(ctx, t, openPopupJS+`.length === 0`)
		}
		checkText(ctx, t, "header and tabs", `[...`+serveShellJS+`.querySelectorAll('#routes, #routes bino-markup')].map(el => el.offsetHeight <= 54).join()`, "true,true")
		return
	}

	if layout == "stage" {
		// The dock cuts the title and has all of it in its name. A menu does not cut, only a field scrolls.
		checkText(ctx, t, "dock", `((dock, button) => [dock.left >= 0 && dock.right <= innerWidth, button.offsetWidth <= 340, button.ariaLabel, button.title].join(' '))(`+
			serveShellJS+`.querySelector('#dock').getBoundingClientRect(), `+dockMenuJS+`.querySelector('button'))`, "true true Pages: "+long+" "+long)
		checkText(ctx, t, "room for the title", dockMenuJS+`.offsetWidth - `+dockMenuJS+`.querySelector('button').offsetWidth + ''`, "0")
		const cutJS = `(menu => { const box = menu.renderRoot.querySelector('#box').getBoundingClientRect(), cut = [];
			(function walk(root) { root.querySelectorAll('*').forEach(el => {
				if (el.offsetWidth && !el.matches('.hidden-text, .picker *, input') && (el.scrollWidth > el.clientWidth && getComputedStyle(el).overflow !== 'visible' || el.getBoundingClientRect().right > box.right)) cut.push(el.localName + ' ' + el.textContent.trim());
				if (el.shadowRoot && el.localName !== 'bino-popup') walk(el.shadowRoot);
			}); })(menu.querySelector('.menu'));
			return cut.join(', ');
		})`
		for _, menu := range []string{dockMenuJS, dockFiltersJS} {
			openDock(ctx, t, menu)
			checkText(ctx, t, "texts that are cut", cutJS+`(`+menu+`)`, "")
		}
		return
	}

	checkText(ctx, t, "texts that are cut", `[`+filterJS("AMOUNT")+`, `+filterJS("SHORT")+`, `+filterJS("WIDE")+`].flatMap(root => [...root.querySelectorAll('button')])
		.filter(b => b.scrollWidth > b.clientWidth || b.getBoundingClientRect().right > 256).map(b => b.textContent).join()`, "")
	checkText(ctx, t, "one row", `[`+filterJS("AMOUNT")+`, `+filterJS("SHORT")+`].map(root => !!root.querySelector('.segments')).join()`, "false,true")
	checkText(ctx, t, "required list", filterJS("PLANT")+`.querySelector('.picker').textContent.trim().replace('*', '')`, "PLANT (required): 3")
	checkText(ctx, t, "header", `(root => {
		const [logo, name, small] = ['img', 'strong', 'small'].map(s => root.querySelector(s));
		return [name.getClientRects().length > 1, [...name.getClientRects(), small.getBoundingClientRect()].every(line => line.left >= logo.getBoundingClientRect().right)].join(' ');
	})(`+serveShellJS+`.querySelector('#head bino-markup').shadowRoot)`, "true true")

	// The text of a chip is cut, not its button. The wheel gets to the last one.
	const lastButton = `(b => b.right <= ` + chipsJS + `.querySelector('ul').getBoundingClientRect().right)(` + chipsJS + `.querySelector('li:last-child button').getBoundingClientRect())`
	if evalJS[bool](ctx, t, lastButton) {
		t.Error("the row of chips has nothing to scroll")
	}
	at := evalJS[[]float64](ctx, t, `(b => [b.left + 40, b.top + b.height / 2])(`+chipsJS+`.querySelector('ul').getBoundingClientRect())`)
	if _, err := chromedp.Call(ctx, input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseWheel, X: at[0], Y: at[1], DeltaX: 1, DeltaY: 1000}); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, lastButton)

	evalVoid(ctx, t, serveShellJS+`.querySelector('#fold').click(); `+menuJS+`.querySelector('[aria-current]').focus()`)
	waitTrue(ctx, t, `(tip => tip?.textContent === '`+long+`' && tip.scrollWidth <= tip.clientWidth)(`+menuJS+`.querySelector('#tip'))`)
}

// Nothing glides for a reader who does not want it.
func TestIntegration_ServeSidebarReducedMotion(t *testing.T) {
	eachLayout(t, testServeSidebarReducedMotion)
}

func testServeSidebarReducedMotion(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	ctx := openSidebar(t, srv.URL+"/start", map[string]int64{"sidebar": 390, "topbar": 1300, "stage": 1300}[layout])
	if _, err := chromedp.Call(ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
		Features: []*emulation.MediaFeature{{Name: "prefers-reduced-motion", Value: "reduce"}},
	}); err != nil {
		t.Fatal(err)
	}
	evalVoid(ctx, t, filterJS("CITY")+`.querySelector('.picker').click()`)
	moving := evalJS[string](ctx, t, fmt.Sprintf(`[%s, %s, %s, %s].filter(Boolean).map(el => (s => [s.transitionDuration, s.animationName].join(' '))(getComputedStyle(el))).join(' | ')`,
		menuJS+`.querySelector('#marker')`, serveShellJS+`.querySelector('#side')`, serveShellJS+`.querySelector('#scrim')`, filterJS("CITY")+`.querySelector('bino-popup').shadowRoot.querySelector('#box')`))
	if strings.Contains(moving, "0.") || strings.Contains(moving, "grow") {
		t.Errorf("movements: %s, want none", moving)
	}
}

// Only the report is printed, also while the next one loads.
func TestIntegration_ServeSidebarPrint(t *testing.T) { eachLayout(t, testServeSidebarPrint) }

func testServeSidebarPrint(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout, Header: "**Company**", Footer: "Questions?"})
	width, onScreen := int64(390), "#side #bar #frame #progress #scrim bino-status #outlet"
	if layout == "topbar" { // on a phone it has the same parts
		width, onScreen = 1300, "#top #foot #frame #progress #scrim bino-status #outlet"
	} else if layout == "stage" {
		width, onScreen = 1300, "#dock #frame #progress #scrim bino-status #outlet"
	}
	ctx := openSidebar(t, srv.URL+"/start?REGION=North", width)
	srv.set(func() { srv.hold = true })
	if layout == "topbar" {
		evalVoid(ctx, t, filterJS("REGION")+`.querySelector('.picker').click()`)
	} else if layout == "stage" {
		openDock(ctx, t, dockFiltersJS)
	} else {
		evalVoid(ctx, t, serveShellJS+`.querySelector('#open-sheet').click()`)
	}
	evalVoid(ctx, t, pickJS("REGION", "South"))
	const visible = `['#side', '#bar', '#top', '#foot', '#dock', '#frame', '#progress', '#scrim', 'bino-status', '#outlet'].filter(s => ` + serveShellJS + `.querySelector(s)?.offsetHeight > 0).join(' ')`
	waitTrue(ctx, t, `!!`+statusJS+`.querySelector('p').textContent`)
	checkText(ctx, t, "on the screen", visible, onScreen)
	if _, err := chromedp.Call(ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Media: "print"}); err != nil {
		t.Fatal(err)
	}
	checkText(ctx, t, "on paper", visible, "#outlet")
	checkText(ctx, t, "color around the pages", `getComputedStyle(document.documentElement).backgroundColor`, "rgba(0, 0, 0, 0)")
}
