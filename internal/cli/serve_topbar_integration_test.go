//go:build integration

package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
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

// serveManyRoutes serves /1 to /20. Route 5 has a long title, the routes 8 and 9
// are the group Details, and the last one is in the group Archive.
func serveManyRoutes(t *testing.T) string {
	t.Helper()
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Title: "Sales", Shell: config.ShellSpec{Layout: "topbar", Header: "**Company** <small>Sales</small>"}, Routes: map[string]config.LiveRouteSpec{}}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	for i := 1; i <= 20; i++ {
		path, route := fmt.Sprintf("/%d", i), config.LiveRouteSpec{Title: fmt.Sprintf("Page %d", i)}
		switch i {
		case 5:
			route.Title = "Umsatzsteuervoranmeldungszeitraumsverlängerungsantrag"
		case 8, 9:
			route.Group = "Details"
		case 20:
			route.Group = "Archive"
		}
		artefact.Spec.Routes[path] = route
		artefact.Document.RouteOrder = append(artefact.Document.RouteOrder, path)
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(`<bn-context><p id="r">`+path+`</p></bn-context>`),
				artefact, path, route, "", nil, serve.DatasetOptions{}, time.Time{}, ""))
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

const (
	// tabsJS is the text of the tabs in view, with a star at the current one.
	tabsJS = `[...` + menuJS + `.querySelectorAll('.tabs > li:not([hidden]) .tab')].map(tab => (tab.hasAttribute('aria-current') ? '*' : '') + [...tab.querySelectorAll('span:not(.initials)')].map(span => span.textContent).join(' ')).join(', ')`
	// moreJS is the menu of the last tab.
	moreJS = menuJS + `.querySelector('.tabs > li:last-child bino-popup')`
	// boxJS is the box of the popup that is open.
	openPopupJS = `[...` + menuJS + `.querySelectorAll('bino-popup'), ...` + allFiltersJS + `.map(f => f.shadowRoot.querySelector('bino-popup'))].filter(popup => popup?.open)`
	boxJS       = openPopupJS + `[0].shadowRoot.querySelector('#box').getBoundingClientRect()`
)

// The tabs that have no room are in the menu of the last one. The current tab is
// always in view, and nothing scrolls.
func TestIntegration_ServeTopbarManyRoutes(t *testing.T) {
	address := serveManyRoutes(t)
	ctx := openSidebar(t, address+"/1", 1100)
	const badTabsJS = `(list => {
		const edge = list.getBoundingClientRect(), tabs = [...list.querySelectorAll(':scope > li:not([hidden]) .tab')].map(tab => tab.getBoundingClientRect());
		return [list.scrollWidth > list.clientWidth ? 'scrolls' : '', tabs.some(tab => tab.left < edge.left - 1 || tab.right > edge.right + 1) ? 'out of the row' : '',
			tabs.some((tab, i) => i > 0 && tab.left < tabs[i - 1].right) ? 'over another' : '', tabs.some(tab => tab.top !== tabs[0].top) ? 'two rows' : '',
			document.documentElement.scrollWidth > innerWidth ? 'wide page' : ''].filter(Boolean).join(', ');
	})(` + menuJS + `.querySelector('.tabs'))`
	const rest = `[...` + moreJS + `.querySelectorAll('h2, a .title')].map(el => el.matches('h2') ? '[' + el.textContent + ']' : el.textContent).join(', ')`
	// Each route is there once.
	check := func(what string, inTabs int) {
		t.Helper()
		time.Sleep(50 * time.Millisecond)
		checkText(ctx, t, what+": tabs", badTabsJS, "")
		tabs := strings.Split(evalJS[string](ctx, t, tabsJS), ", ")
		if len(tabs) < inTabs || tabs[len(tabs)-1] != "More" {
			t.Errorf("%s: tabs %q, want at least %d and More", what, tabs, inTabs)
		}
		if active := evalJS[string](ctx, t, activeJS); !slices.ContainsFunc(tabs, func(tab string) bool { return strings.HasPrefix(tab, "*") && strings.HasSuffix(tab, active) }) {
			t.Errorf("%s: %s is not in the tabs %q", what, active, tabs)
		}
		titles := evalJS[[]string](ctx, t, `[...`+menuJS+`.querySelectorAll('.tabs > li:not([hidden]) a .title')].map(el => el.textContent)`)
		slices.Sort(titles)
		if len(slices.Compact(slices.Clone(titles))) != 20 || len(titles) != 20 {
			t.Errorf("%s: %d entries %q, want each of the 20 routes once", what, len(titles), titles)
		}
	}
	check("at 1100 px", 5)
	checkText(ctx, t, "tabs", tabsJS, "*Page 1, Page 2, Page 3, Page 4, Umsatzsteuervoranmeldungszeitraumsverlängerungsantrag, Page 6, Page 7, Details, Page 10, More")
	checkText(ctx, t, "rest", rest, "Page 11, Page 12, Page 13, Page 14, Page 15, Page 16, Page 17, Page 18, Page 19, [Archive], Page 20")
	if evalJS[bool](ctx, t, `(tab => tab.offsetWidth > 240 || tab.querySelector('.title').scrollWidth <= tab.querySelector('.title').clientWidth || tab.title.length < 40)(`+menuJS+`.querySelectorAll('.tab')[4])`) {
		t.Error("a long title is not cut, or has no tooltip")
	}

	// A choice in the menu becomes a tab, and the menu closes.
	pick := func(title, want string) {
		t.Helper()
		evalVoid(ctx, t, moreJS+`.querySelector('button').focus()`)
		pressKey(ctx, t, kb.Enter)
		waitTrue(ctx, t, moreJS+`.open && (`+deepActive+`).tagName === 'A'`)
		evalVoid(ctx, t, `[...`+moreJS+`.querySelectorAll('a')].find(a => a.querySelector('.title').textContent === '`+title+`').focus()`)
		pressEnter(ctx, t)
		waitTrue(ctx, t, loadedJS+` && !`+moreJS+`.open && `+activeJS+` === '`+want+`'`)
		check(title, 4)
		checkText(ctx, t, "focus", `(`+deepActive+`).textContent.trim()`, "More")
	}
	pick("Page 17", "Page 17")
	pick("Page 20", "Page 20")
	checkText(ctx, t, "a page in a group", tabsJS, "Page 1, Page 2, Page 3, Page 4, Umsatzsteuervoranmeldungszeitraumsverlängerungsantrag, Page 6, Page 7, *Archive: Page 20, More")
	waitTrue(ctx, t, `((a, b) => Math.abs(a.left - b.left) < 1 && Math.abs(a.width - b.width) < 1)(...[`+menuJS+`.querySelector('#marker'), `+menuJS+`.querySelector('.tab[aria-current]')].map(el => el.getBoundingClientRect()))`)

	for _, tt := range []struct{ width, inTabs int64 }{{1700, 10}, {1024, 4}, {1100, 5}} {
		if err := chromedp.Do(ctx, chromedp.EmulateViewport(tt.width, 700)); err != nil {
			t.Fatal(err)
		}
		waitTrue(ctx, t, fmt.Sprintf(`%s.offsetWidth === %d`, serveShellJS+`.querySelector('#top')`, tt.width))
		check(fmt.Sprintf("at %d px", tt.width), int(tt.inTabs))
	}
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(3200, 700)); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, menuJS+`.querySelector('.tabs > li:last-child').hidden && `+menuJS+`.querySelectorAll('.tabs > li[hidden]').length === 1`)
}

// A menu is always inside the window: near the right edge, in a low window, and
// above its button when that stands at the bottom.
func TestIntegration_ServeTopbarMenuInWindow(t *testing.T) {
	const inWindowJS = `(box => box.left >= 8 && box.top >= 8 && box.right <= innerWidth - 8 && box.bottom <= innerHeight - 8 && box.height > 60)(` + boxJS + `)`
	click := func(ctx context.Context, js string) {
		t.Helper()
		evalVoid(ctx, t, js+`.click()`)
		waitTrue(ctx, t, openPopupJS+`.length === 1`)
		time.Sleep(250 * time.Millisecond) // it grows
	}
	resize := func(ctx context.Context, width, height int64) {
		t.Helper()
		if err := chromedp.Do(ctx, chromedp.EmulateViewport(width, height)); err != nil {
			t.Fatal(err)
		}
	}
	routes := serveManyRoutes(t)
	srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar"})
	for _, height := range []int64{800, 400} {
		ctx := openSidebar(t, routes+"/1", 1100)
		resize(ctx, 1100, height)
		more := moreJS + `.querySelector('button')`
		click(ctx, more)
		waitTrue(ctx, t, inWindowJS+` && `+boxJS+`.right > 1000 && `+boxJS+`.left < `+more+`.getBoundingClientRect().left`)
		if scrolls := evalJS[bool](ctx, t, `(list => list.scrollHeight > list.clientHeight)(`+moreJS+`.querySelector('.links'))`); scrolls != (height == 400) {
			t.Errorf("height %d: the menu scrolls: %t", height, scrolls)
		}
		// In a wider window the button moves, and its menu with it.
		for _, width := range []int64{1440, 1700} {
			before := evalJS[float64](ctx, t, more+`.getBoundingClientRect().left`)
			resize(ctx, width, height)
			waitTrue(ctx, t, fmt.Sprintf(`(left => left > %f + 100 && Math.abs(`+boxJS+`.left - Math.min(left, innerWidth - 8 - `+boxJS+`.width)) < 1)(`+more+`.getBoundingClientRect().left)`, before))
		}

		ctx = openSidebar(t, srv.URL+"/start?REGION=North&REGION=South&CITY=Berlin&CITY=Bremen&NOTE=a+long+note+with+text", 1100)
		resize(ctx, 1100, height)
		for _, name := range []string{"REGION", "CITY", "STORE", "SPAN"} {
			click(ctx, filterJS(name)+`.querySelector('.picker')`)
			waitTrue(ctx, t, inWindowJS)
		}
	}

	ctx := openSidebar(t, srv.URL+"/start", 1100)
	evalVoid(ctx, t, `document.querySelector('bino-serve-shell').style.grid = '"content" 1fr "top" auto "foot" auto / 1fr'`)
	button := filterJS("CITY") + `.querySelector('.picker')`
	click(ctx, button)
	waitTrue(ctx, t, inWindowJS+` && Math.abs(`+button+`.getBoundingClientRect().top - `+boxJS+`.bottom - 8) < 1`)
}

// Escape closes a menu and gives the focus to its button. The focus does not get
// lost in another way of closing either.
func TestIntegration_ServeTopbarMenuFocus(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar"})
	ctx := openSidebar(t, srv.URL+"/start?NOTE=n", 1300)
	group := menuJS + `.querySelector('bino-popup > button')`
	note := filterJS("NOTE") + `.querySelector('.picker')`
	open := func(button, first string) {
		t.Helper()
		evalVoid(ctx, t, button+`.focus()`)
		pressKey(ctx, t, kb.Enter)
		waitTrue(ctx, t, button+`.ariaExpanded === 'true' && `+deepActive+` === `+first)
	}
	closed := func(what, button, focus string) {
		t.Helper()
		waitTrue(ctx, t, button+`.ariaExpanded === 'false' && `+openPopupJS+`.length === 0`)
		if !evalJS[bool](ctx, t, deepActive+` === `+focus) {
			t.Errorf("%s: the focus is on %s", what, evalJS[string](ctx, t, `(`+deepActive+`).outerHTML.slice(0, 80)`))
		}
	}
	link := menuJS + `.querySelector('bino-popup a')`
	open(group, link)
	pressKey(ctx, t, kb.Escape)
	closed("Escape in a group", group, group)
	open(group, link)
	pressKey(ctx, t, kb.Tab)
	pressKey(ctx, t, kb.Tab)
	closed("Tab out of a group", group, menuJS+`.querySelectorAll('a')[3]`)
	// What is typed and not sent goes with Escape. Enter sends it.
	field := controlJS("NOTE")
	open(note, field)
	pressKey(ctx, t, "x")
	pressKey(ctx, t, kb.Escape)
	closed("Escape in a field", note, note)
	time.Sleep(100 * time.Millisecond)
	waitSidebar(ctx, t, "/start?NOTE=n")
	checkText(ctx, t, "text after Escape", note+`.textContent.trim()`, "Note: n")
	open(note, field)
	checkText(ctx, t, "field after Escape", field+`.value`, "n")
	pressKey(ctx, t, "y")
	pressEnter(ctx, t)
	waitSidebar(ctx, t, "/start?NOTE=ny")
	closed("Enter in a field", note, note)
	// A second click on the button, and a click next to it.
	open(note, field)
	evalVoid(ctx, t, note+`.click()`)
	closed("a click on the button", note, note)
	open(note, field)
	if err := chromedp.Do(ctx, chromedp.MouseClickXY(900, 600)); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, openPopupJS+`.length === 0`)
	// Another menu closes this one.
	open(note, field)
	at := evalJS[[]float64](ctx, t, `(b => [b.left + 10, b.top + 10])(`+group+`.getBoundingClientRect())`)
	if err := chromedp.Do(ctx, chromedp.MouseClickXY(at[0], at[1])); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, openPopupJS+`.length === 1 && `+group+`.ariaExpanded === 'true'`)
}

// The row has a button with the value of each filter, and Reset at its end. It is
// not there for a route without filters.
func TestIntegration_ServeTopbarFilters(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar", Header: "**Company** <small>Sales</small>"})
	ctx := openSidebar(t, srv.URL+"/start", 1300)
	const defaults = "Region: No selection, City: No selection, Store: Store B, Count: 3, Note: empty, Span: 0 to 9"
	checkText(ctx, t, "defaults", rowTextsJS, defaults)
	const reset = filtersJS + `.shadowRoot.querySelector('.link')`
	if evalJS[bool](ctx, t, `!!`+reset) {
		t.Error("there is Reset with nothing to reset")
	}
	button := func(name string) string { return filterJS(name) + `.querySelector('.picker')` }
	isOpen := func(name string) string { return button(name) + `.ariaExpanded === 'true'` }

	// More than one value: the menu stays open for the next one.
	evalVoid(ctx, t, button("REGION")+`.click()`)
	for _, value := range []string{"North", "South", "West"} {
		evalVoid(ctx, t, pickJS("REGION", value))
	}
	waitSidebar(ctx, t, "/start?REGION=North&REGION=South&REGION=West")
	waitTrue(ctx, t, isOpen("REGION"))
	checkText(ctx, t, "three values", button("REGION")+`.textContent.trim()`, "Region: 3")
	evalVoid(ctx, t, pickJS("REGION", "West"))
	waitSidebar(ctx, t, "/start?REGION=North&REGION=South")
	checkText(ctx, t, "two values", button("REGION")+`.textContent.trim()`, "Region: North, South")
	// Reset is the last one, and the focus stays in the page when it goes.
	waitTrue(ctx, t, `(link => link.left > `+button("SPAN")+`.getBoundingClientRect().right && link.top < 110)(`+reset+`.getBoundingClientRect())`)
	evalVoid(ctx, t, reset+`.focus()`)
	pressKey(ctx, t, kb.Enter)
	waitSidebar(ctx, t, "/start")
	checkText(ctx, t, "after Reset", rowTextsJS, defaults)
	checkText(ctx, t, "focus after Reset", `(`+deepActive+`).title`, "Start")

	evalVoid(ctx, t, clickRouteJS("Plain"))
	waitSidebar(ctx, t, "/plain")
	checkText(ctx, t, "row of a route without filters", `String(`+filtersJS+`.offsetHeight)`, "0")
	// A value that is missing. It is one value, so the menu closes with it.
	evalVoid(ctx, t, clickRouteJS("Form"))
	waitSidebar(ctx, t, "/form")
	checkText(ctx, t, "missing value", button("YEAR")+`.textContent.trim() + ' ' + `+button("YEAR")+`.matches('.error')`, "Year* (required): Please choose true")
	evalVoid(ctx, t, button("YEAR")+`.click()`)
	waitTrue(ctx, t, isOpen("YEAR"))
	evalVoid(ctx, t, pickJS("YEAR", "2026"))
	waitSidebar(ctx, t, "/form?YEAR=2026")
	waitTrue(ctx, t, `!(`+isOpen("YEAR")+`)`)
	checkText(ctx, t, "value", button("YEAR")+`.textContent.trim() + ' ' + `+button("YEAR")+`.matches('.error')`, "Year* (required): 2026 false")

	// The two rows are as high as the parts in them, and the header is one line.
	checkText(ctx, t, "height", `[...`+serveShellJS+`.querySelectorAll('#routes, bino-filters, #routes bino-markup')].map(el => el.offsetHeight <= 54).join()`, "true,true,true")
}

// clickLeft is a click of the mouse near the left edge of an element.
func clickLeft(ctx context.Context, t *testing.T, js string) {
	t.Helper()
	at := evalJS[[]float64](ctx, t, `(b => [b.left + 8, b.top + b.height / 2])(`+js+`.getBoundingClientRect())`)
	if err := chromedp.Do(ctx, chromedp.MouseClickXY(at[0], at[1])); err != nil {
		t.Fatal(err)
	}
}

// A click takes the focus from a field, and the field sends its text. The row must
// not move under the pointer before the click is done.
func TestIntegration_ServeTopbarClickAfterTyping(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar"})
	ctx := openSidebar(t, srv.URL+"/start?REGION=North", 1300)
	button := func(name string) string { return filterJS(name) + `.querySelector('.picker')` }
	typeNote := func(text string) {
		t.Helper()
		clickLeft(ctx, t, button("NOTE"))
		waitTrue(ctx, t, deepActive+` === `+controlJS("NOTE"))
		for _, key := range text {
			pressKey(ctx, t, string(key))
		}
	}
	typeNote("Quarter four")
	clickLeft(ctx, t, filtersJS+`.shadowRoot.querySelector('.link')`)
	waitTrue(ctx, t, `location.search === '' && `+loadedJS)
	checkText(ctx, t, "after Reset", rowTextsJS, "Region: No selection, City: No selection, Store: Store B, Count: 3, Note: empty, Span: 0 to 9")

	typeNote("Quarter four")
	clickLeft(ctx, t, button("SPAN"))
	waitSidebar(ctx, t, "/start?NOTE=Quarter+four")
	waitTrue(ctx, t, button("SPAN")+`.ariaExpanded === 'true' && `+deepActive+` === `+controlJS("SPAN"))

	// The menu of the right button can take its release. The next text is sent too.
	typeNote("!")
	at := evalJS[[]float64](ctx, t, `(b => [b.left + 8, b.top + 8])(document.querySelector('#r').getBoundingClientRect())`)
	if _, err := chromedp.Call(ctx, input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMousePressed, X: at[0], Y: at[1], Button: input.MouseButtonRight, ClickCount: 1}); err != nil {
		t.Fatal(err)
	}
	waitSidebar(ctx, t, "/start?NOTE=Quarter+four!")
	evalVoid(ctx, t, button("NOTE")+`.click()`)
	waitTrue(ctx, t, deepActive+` === `+controlJS("NOTE"))
	pressKey(ctx, t, "?")
	pressKey(ctx, t, kb.Tab)
	waitSidebar(ctx, t, "/start?NOTE=Quarter+four!?")
}

// The tab of a group says which of its routes is open, also with a long name of
// the group, and while that route loads.
func TestIntegration_ServeTopbarGroupTab(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar", Header: "**A company with a long name**"})
	srv.artefact.Spec.Routes["/detail"] = config.LiveRouteSpec{Title: "Regionen und Länder", Group: "Vertrieb und Marketing International, Archiv"}
	srv.artefact.Spec.Routes["/zoom"] = config.LiveRouteSpec{Title: "Regionen nach Quartal", Group: "Details"}
	for _, width := range []int64{1440, 1024} {
		for path, title := range map[string]string{"/detail": "Regionen und Länder", "/zoom": "Regionen nach Quartal"} {
			ctx := openSidebar(t, srv.URL+path, width)
			tab := menuJS + `.querySelector('.tab[aria-current]')`
			checkText(ctx, t, "title of "+path, `(title => {
				const text = document.createRange(); // a part of a pixel less already cuts the last letter
				text.selectNodeContents(title);
				return title.textContent + (text.getBoundingClientRect().width > title.getBoundingClientRect().width ? ' is cut' : '');
			})(`+tab+`.querySelector('.title'))`, title)
			if !evalJS[bool](ctx, t, `(b => b.right <= innerWidth - 8 && b.width <= 320)(`+tab+`.getBoundingClientRect()) && `+tab+`.scrollWidth <= `+tab+`.clientWidth && `+tab+`.querySelector('span').clientWidth > 20`) {
				t.Errorf("the tab of %s at %d px has no room for its texts", path, width)
			}
		}
	}
	ctx := openSidebar(t, srv.URL+"/start", 1440)
	srv.set(func() { srv.hold = true })
	evalVoid(ctx, t, clickRouteJS("Regionen nach Quartal"))
	waitTrue(ctx, t, menuJS+`.querySelector('.tab[aria-busy=true]')?.textContent.includes('Quartal')`)
}

// A locked filter opens a menu too. It has all values and the messages.
func TestIntegration_ServeTopbarLockedFilter(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar"})
	srv.fixed = "CITY"
	ctx := openSidebar(t, srv.URL+"/start?CITY=Berlin&CITY=Bremen&CITY=Dresden&CITY=Erfurt", 1300)
	button := filterJS("CITY") + `.querySelector('.picker')`
	checkText(ctx, t, "button", button+`.textContent.trim()`, "City: 4 (cannot be changed here)")
	evalVoid(ctx, t, button+`.focus()`)
	pressKey(ctx, t, kb.Enter)
	waitTrue(ctx, t, openPopupJS+`.length === 1 && (`+deepActive+`).id === 'box'`)
	checkText(ctx, t, "menu", filterJS("CITY")+`.querySelector('.popup').textContent.replace(/\s+/g, ' ').trim()`, "City Berlin, Bremen, Dresden, Erfurt (cannot be changed here)")
	pressKey(ctx, t, kb.Escape)
	waitTrue(ctx, t, openPopupJS+`.length === 0 && `+deepActive+` === `+button)

	pages := serveSelectPages(t, "topbar")
	defer pages.Close()
	ctx = openSidebar(t, pages.URL+"/failed?REGION=XX", 1300)
	evalVoid(ctx, t, filtersJS+`.fixed = {REGION: ['XX']}`)
	waitTrue(ctx, t, `!!`+filterJS("REGION")+`.querySelector('svg')`)
	checkText(ctx, t, "failed options", filterJS("REGION")+`.querySelector('.popup .error').textContent + ' ' + `+filterJS("REGION")+`.querySelector('.picker').getAttribute('aria-describedby')`,
		"Options could not be loaded. param-REGION-options")
}

// A long label is cut, and not the value after it.
func TestIntegration_ServeTopbarLongLabel(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar"})
	const long = "Vertriebsregion laut Rahmenvertrag und Nachtrag"
	items := &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "Nord"}, {Value: long}}}
	params := make([]config.LiveQueryParamSpec, 0, 3)
	for _, name := range []string{"A", "B", "C"} {
		params = append(params, config.LiveQueryParamSpec{Name: name, Label: long, Type: "select", Optional: name != "B", Options: items})
	}
	srv.artefact.Spec.Routes["/plain"] = config.LiveRouteSpec{Title: "Plain", QueryParams: params}
	srv.fixed = "C"
	ctx := openSidebar(t, srv.URL+"/plain?A=Nord&B=Nord&C=Nord", 1300)
	for _, name := range []string{"A", "B", "C"} {
		checkText(ctx, t, name, `(button => {
			const value = button.querySelector('b'), box = value.getBoundingClientRect(), label = button.querySelector('span span');
			return value.textContent + (value.scrollWidth > value.clientWidth || box.right > button.getBoundingClientRect().right - 20 ? ' is cut' : '')
				+ (label.scrollWidth > label.clientWidth && label.clientWidth > 80 ? ', the label is cut' : '') + (button.offsetWidth > 330 ? ', too wide' : '');
		})(`+filterJS(name)+`.querySelector('.picker'))`, "Nord, the label is cut")
	}
	// A long value has a limit too.
	evalVoid(ctx, t, filterJS("A")+`.querySelector('.picker').click()`)
	evalVoid(ctx, t, pickJS("A", long))
	waitTrue(ctx, t, `(button => button.querySelector('b').textContent === '`+long+`' && button.offsetWidth <= 330)(`+filterJS("A")+`.querySelector('.picker'))`)
}

// A range with sliders has a button that takes it away, the sliders cannot do that.
func TestIntegration_ServeTopbarRemoveRange(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar"})
	ctx := openSidebar(t, srv.URL+"/start?REGION=North&SPAN=0&SPAN_max=9", 1300)
	const reset = `.querySelector('.popup .link')`
	evalVoid(ctx, t, filterJS("SPAN")+`.querySelector('.picker').click()`)
	waitTrue(ctx, t, deepActive+` === `+controlJS("SPAN"))
	checkText(ctx, t, "button", filterJS("SPAN")+reset+`.textContent`, "Reset")
	evalVoid(ctx, t, filterJS("SPAN")+reset+`.focus()`)
	pressKey(ctx, t, kb.Enter)
	waitSidebar(ctx, t, "/start?REGION=North")
	waitTrue(ctx, t, `!`+filterJS("SPAN")+reset+` && `+deepActive+` === `+controlJS("SPAN"))
	pressKey(ctx, t, kb.ArrowRight)
	waitSidebar(ctx, t, "/start?REGION=North&SPAN=1&SPAN_max=9")
	waitTrue(ctx, t, `!!`+filterJS("SPAN")+reset)
}

// The header is one line and the footer a thin one, whatever the author writes.
func TestIntegration_ServeTopbarOneLine(t *testing.T) {
	const logo = "<img src=\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='600' height='120'/%3E\" alt=\"\">"
	for _, header := range []string{"**Company**  \nReport 2026  \nSales", logo + " **Company**<br><small>Report</small>", "- One\n- Two\n- Three", "1. One\n2. Two", "# Company\n\n> Report\n\nSales"} {
		srv := startSidebarServer(t, config.ShellSpec{Layout: "topbar", Header: header, Footer: logo + "\n\nQuestions?<br>Controlling\n\n- One\n- Two"})
		ctx := openSidebar(t, srv.URL+"/start", 1300)
		checkText(ctx, t, header, `['#routes', '#foot'].map(id => `+serveShellJS+`.querySelector(id).offsetHeight).map((height, i) => height > [54, 45][i] ? height : 'ok').join(' ')`, "ok ok")
		checkText(ctx, t, "lines of "+header, `(root => {
			const range = document.createRange(), tops = new Set();
			const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, node => node.data.trim() && !node.parentNode.closest('style') ? 1 : 2);
			while (walk.nextNode()) {
				range.selectNodeContents(walk.currentNode);
				for (const box of range.getClientRects()) if (box.width) tops.add(Math.round((box.top + box.bottom) / 20));
			}
			return String(tops.size);
		})(`+serveShellJS+`.querySelector('bino-markup[place=header]').shadowRoot)`, "1")
	}
}

// On a device with a bar over the edge of the screen the footer keeps the distance
// to it, and the pager only the one to the footer.
func TestIntegration_ServeTopbarPagerAboveFooter(t *testing.T) {
	address, use := servePages(t, config.ShellSpec{Layout: "topbar", View: "paged", Footer: "Questions?"})
	const place = `(shell => [...['#foot', '#pager'].map(id => shell.querySelector(id)?.getBoundingClientRect())])(` + serveShellJS + `)`
	for footer, want := range map[string]string{"Questions?": "14", "": "34"} {
		use("dash", config.ShellSpec{Layout: "topbar", View: "paged", Footer: footer})
		ctx := openPages(t, address+"/a", 1300)
		bottom := int64(20)
		if _, err := chromedp.Call(ctx, emulation.SetSafeAreaInsetsOverride, emulation.SetSafeAreaInsetsOverrideParams{Insets: &emulation.SafeAreaInsets{Bottom: &bottom}}); err != nil {
			t.Fatal(err)
		}
		waitTrue(ctx, t, `!!`+place+`[1]`)
		checkText(ctx, t, "room below the pager, with the footer '"+footer+"'", `(([foot, pager]) => String((foot ? foot.top : innerHeight) - pager.bottom))(`+place+`)`, want)
	}
}
