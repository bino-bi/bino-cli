//go:build integration

package cli

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/animation"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"

	"bino.bi/bino/internal/report/config"
)

// slowDown lets the movements of the page take 20 times as long, so a test can act
// while one runs.
func slowDown(ctx context.Context, t *testing.T) {
	t.Helper()
	if _, err := chromedp.Call(ctx, animation.Enable, cdp.Empty{}); err != nil {
		t.Fatal(err)
	}
	if _, err := chromedp.Call(ctx, animation.SetPlaybackRate, animation.SetPlaybackRateParams{PlaybackRate: 0.05}); err != nil {
		t.Fatal(err)
	}
}

func reduceMotion(ctx context.Context, t *testing.T) {
	t.Helper()
	if _, err := chromedp.Call(ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
		Features: []*emulation.MediaFeature{{Name: "prefers-reduced-motion", Value: "reduce"}},
	}); err != nil {
		t.Fatal(err)
	}
}

// mouse presses or releases the left button in the middle of the element.
func mouse(ctx context.Context, t *testing.T, kind input.DispatchMouseEventType, element string) {
	t.Helper()
	at := evalJS[[]float64](ctx, t, `(box => [box.x + box.width / 2, box.y + box.height / 2])(`+element+`.getBoundingClientRect())`)
	if _, err := chromedp.Call(ctx, input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: kind, X: at[0], Y: at[1], Button: input.MouseButtonLeft, ClickCount: 1}); err != nil {
		t.Fatal(err)
	}
}

func clickOn(ctx context.Context, t *testing.T, element string) {
	t.Helper()
	mouse(ctx, t, input.DispatchMouseEventTypeMousePressed, element)
	mouse(ctx, t, input.DispatchMouseEventTypeMouseReleased, element)
}

// The empty page of a route change fades into the report. It has the size of the
// new page then, and the report below it is drawn.
func TestIntegration_ServeEmptyPageFades(t *testing.T) {
	const (
		frame = serveShellJS + `.querySelector('#frame')`
		// fadeJS keeps what is wrong in each picture of the fade.
		fadeJS = `window.fade = {opacities: [], wrong: [], drawings: new Set()};
			window.addEventListener('click', e => { fade.click = [+getComputedStyle(` + frame + `).opacity > 0, e.composedPath().some(el => el.localName === 'bn-context')].join(' '); }, true);
			const boxes = root => [...root.querySelectorAll('*')].map(el => el.offsetWidth + (el.getBBox?.().width || 0) + (el.shadowRoot ? boxes(el.shadowRoot) : '')).join(' ');
			const load = window.fetch;
			window.fetch = async (url, ...rest) => {
				if (rest[0]?.headers?.['X-Requested-With']) await new Promise(r => setTimeout(r, 700)); // long enough for the empty page
				if (window.fails) throw new TypeError('offline');
				return load(url, ...rest);
			};
			(function look() {
				const frame = ` + frame + `, opacity = +getComputedStyle(frame).opacity;
				if (!frame.matches('.shown') && opacity > 0) {
					// The page in view, or the first one of them.
					const page = [...document.querySelectorAll('bn-context:not(.bino-old, .bino-next) > ' + (document.querySelector('.bino-paged') ? '.bino-current' : 'bn-layout-page'))]
						.find(page => page.getBoundingClientRect().bottom > ` + serveOutletJS + `.getBoundingClientRect().top);
					const place = el => (box => [box.x, box.y, box.width, box.height].map(Math.round).join(' '))(el.getBoundingClientRect());
					fade.opacities.push(opacity);
					if (place(frame.firstElementChild) !== place(page)) fade.wrong.push(place(frame.firstElementChild) + ' over ' + place(page));
					if (page.matches('.bino-draws')) fade.wrong.push('not drawn');
					fade.drawings.add(boxes(page));
				}
				requestAnimationFrame(look);
			})();`
	)
	const plain = `---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: plain}
spec: {titleBusinessUnit: Plain page, children: [{kind: Text, spec: {value: "No filters."}}]}
`
	for _, tt := range []struct {
		name, layout, view, from, place string
		width                           int64
		fails                           bool
	}{
		{"sidebar fluent", "sidebar", "fluent", "/", "", 1440, false},
		{"sidebar paged", "sidebar", "paged", "/", "", 1440, false},
		{"stage paged", "stage", "paged", "/", "", 1440, false},
		// The row with the filters and the bar with the chips come with the new page.
		{"topbar paged, new filters", "topbar", "paged", "/plain", "", 1440, false},
		{"phone paged, new filters", "sidebar", "paged", "/plain", "?REGION=US", 390, false},
		// The report ends before the place is at the top.
		{"phone fluent, last page", "sidebar", "fluent", "/", "#page=3", 390, false},
		// The message moves the report down.
		{"sidebar fluent, no answer", "sidebar", "fluent", "/", "", 1440, true},
		{"topbar paged, no answer", "topbar", "paged", "/", "", 1440, true},
		{"stage paged, no answer", "stage", "paged", "/", "", 1440, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			manifests := strings.Replace(servePagedManifests, "{view: paged}", "{layout: "+tt.layout+", view: "+tt.view+"}", 1)
			manifests = strings.Replace(manifests, "    /formats:", "    /plain: {title: Plain, layoutPages: plain}\n    /formats:", 1) + plain
			address := startServePaged(t, manifests, "")
			ctx, _ := a11yBrowser(t, address+tt.from, tt.width)
			waitTrue(ctx, t, loadedJS+` && document.querySelectorAll('bn-context').length === 1 && document.querySelector('bn-layout-page').offsetWidth > 0`)
			checkText(ctx, t, "movement", `(style => [style.transitionProperty, style.transitionDuration, style.pointerEvents].join(' '))(getComputedStyle(`+frame+`))`, "opacity 0.2s none")
			evalVoid(ctx, t, fadeJS+fmt.Sprintf(` window.fails = %t`, tt.fails))
			slowDown(ctx, t)
			evalVoid(ctx, t, `document.body.insertAdjacentHTML('beforeend', '<a href="/formats`+tt.place+`">'); document.body.lastElementChild.click()`)
			waitTrue(ctx, t, frame+`.matches('.shown')`)
			waitTrue(ctx, t, `fade.opacities.length > 3`)
			checkText(ctx, t, "wrong pictures", `fade.wrong.join(', ')`, "")
			checkText(ctx, t, "drawings of the page", `fade.drawings.size + ' ' + ([...fade.drawings][0].length > 100)`, "1 true")

			clickOn(ctx, t, serveOutletJS)
			checkText(ctx, t, "a click while it fades is in the report", `fade.click`, "true true")

			reduceMotion(ctx, t)
			checkText(ctx, t, "movement for a reader who wants none", `getComputedStyle(`+frame+`).transitionDuration`, "0s")
		})
	}
}

// A text that is typed while another route loads is dropped with the page it was for.
// Its field goes away here, because the other route starts with another kind of filter.
func TestIntegration_ServeRouteDropsTypedText(t *testing.T) {
	const note = "{name: NOTE, type: string, optional: true}"
	manifests := strings.Replace(servePagedManifests, "queryParams: &params\n", "queryParams: &params\n        - "+note+"\n", 1)
	manifests = strings.Replace(manifests, "queryParams: *params", "queryParams: [{name: MODE, type: select, default: a, options: {items: [{value: a}, {value: b}]}}, "+note+", {name: REGION, type: string, default: EU}]", 1)
	ctx, _ := a11yBrowser(t, startServePaged(t, manifests, "")+"/", 1440)
	waitTrue(ctx, t, loadedJS+` && document.querySelector('bn-layout-page').offsetWidth > 0`)
	evalVoid(ctx, t, `window.asked = []; const load = window.fetch;
		window.fetch = async (url, ...rest) => {
			if (rest[0]?.headers?.['X-Requested-With']) {
				asked.push(String(url).replace(location.origin, ''));
				await new Promise(r => setTimeout(r, 700));
			}
			return load(url, ...rest);
		};`)
	evalVoid(ctx, t, `document.body.insertAdjacentHTML('beforeend', '<a href="/formats">'); document.body.lastElementChild.click()`)
	waitTrue(ctx, t, serveShellJS+`.querySelector('#frame').matches('.shown')`)
	evalVoid(ctx, t, filterJS("NOTE")+`.querySelector('input').focus()`)
	pressKey(ctx, t, "a")
	pressKey(ctx, t, "b")
	waitTrue(ctx, t, `location.pathname === '/formats' && `+loadedJS)
	time.Sleep(300 * time.Millisecond) // a second load would start now
	checkText(ctx, t, "requests", `asked.join(' ') + ' ' + location.search + ' ' + `+filterJS("NOTE")+`.querySelector('input').value`, "/formats  ")
}

// A menu grows out of its button, and an entry works before it has its full size.
func TestIntegration_ServeMenuGrows(t *testing.T) { eachLayout(t, testServeMenuGrows) }

func testServeMenuGrows(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	ctx := openSidebar(t, srv.URL+"/start", 1300)
	const popup = `.querySelector('bino-popup').shadowRoot.querySelector('#box')`
	box, button, entry := filterJS("CITY")+popup, filterJS("CITY")+`.querySelector('.picker')`, filterJS("CITY")+`.querySelector('bino-picker li:nth-child(2) input')`
	if layout == "stage" {
		openDock(ctx, t, dockFiltersJS)
		waitTrue(ctx, t, `!`+dockFiltersJS+`.shadowRoot.querySelector('#box').getAnimations().length`)
	}
	slowDown(ctx, t)
	clickOn(ctx, t, button)
	waitTrue(ctx, t, box+`.getAnimations().length === 1`)
	checkText(ctx, t, "movement", `(effect => effect.getKeyframes()[0].transform + ' ' + effect.getTiming().duration)(`+box+`.getAnimations()[0].effect)`, "scale(0.9) 180")
	// The point that stays in place is at the button.
	checkText(ctx, t, "origin", `(() => {
		const box = `+box+`, button = `+button+`.getBoundingClientRect(), [x, y] = getComputedStyle(box).transformOrigin.split(' ').map(parseFloat);
		return [Math.abs(box.offsetLeft + x - (button.left + button.width / 2)) < 2, Math.min(Math.abs(box.offsetTop + y - button.bottom), Math.abs(box.offsetTop + y - button.top)) < 20].join(' ');
	})()`, "true true")
	clickOn(ctx, t, entry)
	if evalJS[int](ctx, t, box+`.getAnimations().length`) != 1 {
		t.Error("the menu had its full size before the click")
	}
	if got := srv.requests(1); len(got) != 1 || got[0] != "/start?CITY=Bremen" {
		t.Errorf("requests = %q, want one with CITY=Bremen", got)
	}

	pressKey(ctx, t, "\x1b")
	reduceMotion(ctx, t)
	clickOn(ctx, t, button)
	waitTrue(ctx, t, box+`.offsetHeight > 0`)
	checkText(ctx, t, "movement for a reader who wants none", box+`.getAnimations().length + ' ' + getComputedStyle(`+box+`).transform`, "0 none")
}

// On a touch screen a menu does not put the focus into its search. So the search is
// an icon there, and it opens with the tap that starts it. With a mouse the reader
// can type at once, and the field is there.
func TestIntegration_ServeSearchOpens(t *testing.T) { eachLayout(t, testServeSearchOpens) }

func testServeSearchOpens(t *testing.T, layout string) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	ctx := openSidebar(t, srv.URL+"/start", 1300)
	search, picker := filterJS("CITY")+`.querySelector('input[type=search]')`, filterJS("CITY")+`.querySelector('.picker')`
	sizeJS := `(box => [box.width, box.height].map(Math.round).join(' '))(` + search + `.getBoundingClientRect())`
	// open opens the list and returns the width that the search can have.
	open := func(click func(string)) string {
		t.Helper()
		if layout == "stage" && !evalJS[bool](ctx, t, dockFiltersJS+`.open`) {
			evalVoid(ctx, t, dockFiltersJS+`.querySelector('button').click()`)
			waitTrue(ctx, t, dockFiltersJS+`.open`)
		}
		click(picker)
		waitTrue(ctx, t, `!!`+search+` && !`+filterJS("CITY")+`.querySelector('bino-popup').shadowRoot.querySelector('#box').getAnimations().length`)
		return fmt.Sprint(evalJS[int](ctx, t, `(popup => popup.clientWidth - 2 * parseFloat(getComputedStyle(popup).paddingLeft))(`+filterJS("CITY")+`.querySelector('.popup:has(input)'))`))
	}
	whole := open(func(el string) { clickOn(ctx, t, el) })
	waitTrue(ctx, t, deepActive+` === `+search)
	if got := evalJS[string](ctx, t, sizeJS); !strings.HasPrefix(got, whole+" ") {
		t.Errorf("with a mouse the search is %s, want the full width of %s", got, whole)
	}
	pressKey(ctx, t, "\x1b")

	if err := chromedp.Do(ctx, chromedp.EmulateViewport(1300, 800, chromedp.EmulateMobile, chromedp.EmulateTouch)); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, `matchMedia('(pointer: coarse)').matches`)
	tap := func(element string) {
		t.Helper()
		at := evalJS[[]float64](ctx, t, `(box => [box.x + box.width / 2, box.y + box.height / 2])(`+element+`.getBoundingClientRect())`)
		for _, event := range []input.DispatchTouchEventParams{{Type: input.DispatchTouchEventTypeTouchStart, TouchPoints: []*input.TouchPoint{{X: at[0], Y: at[1]}}}, {Type: input.DispatchTouchEventTypeTouchEnd, TouchPoints: []*input.TouchPoint{}}} {
			if _, err := chromedp.Call(ctx, input.DispatchTouchEvent, event); err != nil {
				t.Fatal(err)
			}
		}
	}
	whole = open(tap)
	checkText(ctx, t, "icon", sizeJS+` + ' ' + (`+deepActive+` === `+search+`)`, "44 44 false")
	label := "City"
	if layout == "topbar" { // here the label is there with a mouse too
		label = "City | No selection"
	}
	checkText(ctx, t, "label next to it", `(label => [...label.children].map(el => el.textContent.trim()).join(' | ') + ' ' + (label.lastElementChild.getBoundingClientRect().right <= `+search+`.getBoundingClientRect().left))(`+filterJS("CITY")+`.querySelector('.label:has(~ bino-picker)'))`, label+" true")

	slowDown(ctx, t)
	tap(search)
	waitTrue(ctx, t, deepActive+` === `+search)
	waitTrue(ctx, t, search+`.getBoundingClientRect().width > 60`)
	checkText(ctx, t, "time", `getComputedStyle(`+search+`).transitionDuration`, "0.26s, 0.26s")
	pressKey(ctx, t, "b")
	pressKey(ctx, t, "r")
	tap(filterJS("CITY") + `.querySelector('bino-picker li input')`)
	width := evalJS[float64](ctx, t, search+`.getBoundingClientRect().width`)
	if got := srv.requests(1); len(got) != 1 || got[0] != "/start?CITY=Bremen" {
		t.Errorf("requests = %q, want one with CITY=Bremen", got)
	}
	reduceMotion(ctx, t)
	waitTrue(ctx, t, sizeJS+` === '`+whole+` 44'`) // it stays open with a text
	if full := evalJS[float64](ctx, t, search+`.getBoundingClientRect().width`); width >= math.Floor(full) {
		t.Errorf("the search had its full width of %.0f before the tap in the list", full)
	}
	checkText(ctx, t, "movement for a reader who wants none", `getComputedStyle(`+search+`).transitionDuration`, "0s, 0s")
	evalVoid(ctx, t, search+`.focus(); `+search+`.select()`)
	pressKey(ctx, t, "\b")
	checkText(ctx, t, "empty, with the focus", sizeJS, whole+" 44")
	evalVoid(ctx, t, search+`.blur()`)
	checkText(ctx, t, "empty, without the focus", sizeJS, "44 44")
}

// The marker of a switch with two states gets flat while the button is down.
func TestIntegration_ServeSwitchGetsFlat(t *testing.T) {
	scale := func(marker string) string { return `getComputedStyle(` + marker + `).scale` }
	press := func(ctx context.Context, marker, button string) {
		t.Helper()
		checkText(ctx, t, "before", scale(marker), "none")
		mouse(ctx, t, input.DispatchMouseEventTypeMousePressed, button)
		waitTrue(ctx, t, scale(marker)+` === '0.94 0.84'`)
		mouse(ctx, t, input.DispatchMouseEventTypeMouseReleased, button)
	}
	pressReduced := func(ctx context.Context, marker, button string) {
		t.Helper()
		waitTrue(ctx, t, scale(marker)+` === 'none'`)
		reduceMotion(ctx, t)
		mouse(ctx, t, input.DispatchMouseEventTypeMousePressed, button)
		waitTrue(ctx, t, button+`.matches(':active')`)
		checkText(ctx, t, "for a reader who wants no movement", scale(marker)+` + ' ' + getComputedStyle(`+marker+`).transitionDuration`, "none 0s, 0s")
		mouse(ctx, t, input.DispatchMouseEventTypeMouseReleased, button)
	}

	address, _ := servePages(t, config.ShellSpec{View: "paged"})
	ctx := openPages(t, address+"/a", 1300)
	view := func(name string) string { return viewSwitchJS + `.querySelector('[value=` + name + `]')` }
	press(ctx, viewSwitchJS+`.querySelector('.marker')`, view("fluent"))
	waitTrue(ctx, t, view("fluent")+`.ariaPressed === 'true'`)
	pressReduced(ctx, viewSwitchJS+`.querySelector('.marker')`, view("paged"))
	waitTrue(ctx, t, view("paged")+`.ariaPressed === 'true'`)

	srv := startSidebarServer(t, config.ShellSpec{})
	ctx = openSidebar(t, srv.URL+"/form?YEAR=2025", 1300)
	year := func(name string) string { return filterJS("YEAR") + `.querySelector('[value="` + name + `"]')` }
	press(ctx, filterJS("YEAR")+`.querySelector('.marker')`, year("2026"))
	waitSidebar(ctx, t, "/form?YEAR=2026")
	pressReduced(ctx, filterJS("YEAR")+`.querySelector('.marker')`, year("2025"))
	waitSidebar(ctx, t, "/form?YEAR=2025")
}
