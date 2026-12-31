//go:build integration

package cli

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"bino.bi/bino/internal/report/config"
)

const (
	dockMenuJS    = serveShellJS + `.querySelector('#open-menu')`
	dockFiltersJS = serveShellJS + `.querySelector('#filter-menu')`
	dockCountJS   = dockFiltersJS + `.querySelector('.count')?.textContent || ''`
	pageScaleJS   = `(page => page.getBoundingClientRect().width / page.offsetWidth)(document.querySelector('.bino-current'))`
)

// openDock opens a menu of the dock, dockMenuJS or dockFiltersJS.
func openDock(ctx context.Context, t *testing.T, menu string) {
	t.Helper()
	evalVoid(ctx, t, menu+`.open || `+menu+`.querySelector('button').click()`)
	waitTrue(ctx, t, menu+`.open && `+menu+`._hasFocus() && !`+deepActive+`.matches('.button')`)
}

func resizeTo(ctx context.Context, t *testing.T, width, height int64) {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(width, height)); err != nil {
		t.Fatal(err)
	}
}

// stageManifests is a report of three pages in two languages, each with its own
// group separator. Its structure charts and its table get narrower or lower when the
// engine draws them in a page that is scaled up. /trees and /tree have a page
// with a tree that needs some steps to fit.
const stageManifests = `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: dash}
spec:
  title: Dash
  language: en
  shell: {layout: stage}
  routes:
    /:
      artefact: sales
      queryParams: &params
        - {name: REGION, type: select, default: EU, options: {items: [{value: EU}, {value: US}]}}
    /de: {artefact: umsatz, queryParams: *params}
    /trees:
      title: Trees
      queryParams: *params
      layoutPages: [months, tree, products, summary]
    /tree: {title: Tree, layoutPages: [tree]}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: sales}
spec: {title: Sales, filename: sales.pdf, language: en, layoutPages: [months, products, summary]}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: umsatz}
spec: {title: Umsatz, filename: umsatz.pdf, language: de, layoutPages: [months, products, summary]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: months}
spec: {titleBusinessUnit: "Months in ${REGION}", pageLayout: 2x2, children: [
  {kind: ChartTime, spec: {dataset: months, scenarios: [ac1, pl1], variances: [dac1_pl1_pos], dateInterval: month}},
  &shares {kind: ChartStructure, spec: {dataset: products, scenarios: [ac1, pl1], variances: [dac1_pl1_pos], unitScaling: 45, showMeasureScale: true, measureUnit: "thousand EUR"}},
  &table {kind: Table, spec: {dataset: products, scenarios: [ac1, pl1], variances: [dac1_pl1_pos], measureScale: _, fillHeight: true}},
  &bars {kind: ChartStructure, spec: {dataset: products, scenarios: [ac1, pl1], variances: [dac1_pl1_pos, drac1_pl1_pos]}}]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: products}
spec: {titleBusinessUnit: "Products in ${REGION}", pageLayout: 2x2, children: [
  *table,
  *shares,
  {kind: LayoutCard, spec: {titleBusinessUnit: Outer, children: [
    {kind: LayoutCard, spec: {titleBusinessUnit: Inner, children: [{kind: Table, spec: {dataset: products, scenarios: [ac1, pl1]}}]}}]}},
  *bars]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: summary}
spec: {titleBusinessUnit: "Summary of ${REGION}", pageLayout: 2x2, children: [
  *shares,
  *bars,
  {kind: Grid, spec: {rowHeaders: [Top, Bottom], columnHeaders: [Left, Right], children: [
    {row: 0, column: 0, kind: Table, spec: {dataset: products, scenarios: [ac1]}},
    {row: 0, column: 1, kind: Text, spec: {value: "A text in a **cell**"}},
    {row: 1, column: 1, kind: Text, spec: {value: "Another text"}}]}},
  {kind: Text, spec: {dataset: long, scale: "0.8", value: "${data.long[0].text}"}}]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: tree}
spec: {titleBusinessUnit: Tree, pageLayout: 2x2, children: [
  {kind: Tree, spec: {scale: auto, direction: ltr, nodes: [
    {id: all, kind: Label, spec: {value: All}},
    {id: a, kind: Label, spec: {value: A}}, {id: b, kind: Label, spec: {value: B}}, {id: c, kind: Label, spec: {value: C}}, {id: d, kind: Label, spec: {value: D}},
    {id: e, kind: Label, spec: {value: E}}, {id: f, kind: Label, spec: {value: F}}, {id: g, kind: Label, spec: {value: G}}, {id: h, kind: Label, spec: {value: H}}],
    edges: [{from: all, to: a}, {from: all, to: b}, {from: all, to: c}, {from: all, to: d}, {from: all, to: e}, {from: all, to: f}, {from: all, to: g}, {from: all, to: h}]}}]}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: months}
spec:
  query: |
    SELECT make_date(2026, i::INT, 1) AS date, 100 + 13 * i * CASE '${REGION}' WHEN 'EU' THEN 1 ELSE 2 END AS ac1, 120 + 9 * i AS pl1
    FROM range(1, 13) t(i) ORDER BY i
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: products}
spec:
  query: |
    SELECT 'Product ' || i AS category, i AS categoryIndex, 100 * i * CASE '${REGION}' WHEN 'EU' THEN 1 ELSE 2 END AS ac1, 90 * i + 40 AS pl1
    FROM range(1, 9) t(i) ORDER BY i
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: long}
spec: {query: "SELECT repeat('A long text that is smaller than the others. ', 40) AS text"}
---
apiVersion: bino.bi/v1alpha1
kind: Internationalization
metadata: {name: numbers}
spec: {code: de, groupSeparator: thin-space, content: {global.ac1: Ist}}
`

// drawnPagesJS is what the engine has drawn in each page, also in shadow roots: the
// element with its text, and its box in px of the page.
const drawnPagesJS = `[...document.querySelectorAll('bn-context:not(.bino-old, .bino-next) > bn-layout-page')].map(page => {
	const origin = page.getBoundingClientRect(), scale = origin.width / page.offsetWidth, names = [], boxes = [];
	(function walk(root) {
		root.querySelectorAll('*').forEach(el => {
			const box = el.getBoundingClientRect();
			if ((box.width || box.height) && !el.closest('style, defs')) {
				names.push(el.localName + ' ' + [...el.childNodes].filter(node => node.nodeType === 3).map(node => node.data.trim()).join(''));
				boxes.push([(box.x - origin.x) / scale, (box.y - origin.y) / scale, box.width / scale, box.height / scale]);
			}
			if (el.shadowRoot) walk(el.shadowRoot);
		});
	})(page);
	return {Scale: scale, Names: names, Boxes: boxes};
})`

type drawnPage struct {
	Scale float64
	Names []string
	Boxes [][4]float64
}

// differsFrom says where the page is not drawn like want.
func (p drawnPage) differsFrom(want drawnPage) string {
	if !slices.Equal(p.Names, want.Names) {
		return fmt.Sprintf("%d elements, want %d, or other texts", len(p.Names), len(want.Names))
	}
	for i, box := range p.Boxes {
		for side := range box {
			// The browser rounds the height of a text to whole px of the screen.
			if diff := math.Abs(box[side] - want.Boxes[i][side]); diff > 1.6 {
				return fmt.Sprintf("%.1f px, %s is at %.1f, want %.1f", diff, p.Names[i], box, want.Boxes[i])
			}
		}
	}
	return ""
}

// loadFluent returns the three pages at address as soon as they are drawn. The
// browser has the fluent view.
func loadFluent(ctx context.Context, t *testing.T, address string) []drawnPage {
	t.Helper()
	reopen(ctx, t, address)
	waitTrue(ctx, t, `document.querySelectorAll('bn-layout-page').length === 3 && !document.querySelector('.bino-paged')`)
	return waitDrawn(ctx, t)
}

// waitDrawn returns the three pages when nothing in them changes any more.
func waitDrawn(ctx context.Context, t *testing.T) (pages []drawnPage) {
	t.Helper()
	for same := 0; same < 3; time.Sleep(200 * time.Millisecond) {
		now := evalJS[[]drawnPage](ctx, t, drawnPagesJS)
		if len(pages) == len(now) && !slices.ContainsFunc([]int{0, 1, 2}, func(i int) bool { return now[i].differsFrom(pages[i]) != "" }) {
			same++
		}
		pages = now
	}
	return pages
}

// The engine draws some charts and tables in another size when their page is
// scaled up. In stage a page is up to 1.7 times as large, and everything in it is
// where it is in a page without a scale, whatever the reader does after that.
func TestIntegration_ServeStageScale(t *testing.T) {
	address := startServePaged(t, stageManifests, "")
	// The pages without a scale: all in view, in a window that has room for them.
	plain := map[string][]drawnPage{}
	ref, _ := a11yBrowser(t, address+"/", 1920)
	onNewPage(ref, t, viewJS("fluent"))
	for _, path := range []string{"/", "/?REGION=US", "/de?REGION=US"} {
		plain[path] = loadFluent(ref, t, address+path)
		for i, page := range plain[path] {
			if page.Scale != 1 || len(page.Names) < 200 {
				t.Fatalf("%s, page %d: %d elements at a scale of %g, want a report without a scale", path, i+1, len(page.Names), page.Scale)
			}
		}
	}

	// The control: this report shows it when a page is scaled up too early.
	onNewPage(ref, t, `addEventListener('DOMContentLoaded', () => {
		document.head.insertAdjacentHTML('beforeend', '<style>bn-layout-page { transform: scale(1.5) !important }</style>');
	});`)
	for i, page := range loadFluent(ref, t, address+"/") {
		if got := page.differsFrom(plain["/"][i]); got == "" {
			t.Errorf("page %d is drawn well while it is scaled up, so this test shows nothing", i+1)
		}
	}

	for _, tt := range []struct {
		name     string
		size     [2]int64
		settings string
	}{
		{"1920x1080", [2]int64{1920, 1080}, ""},
		{"2560x1600", [2]int64{2560, 1600}, ""},
		{"data by url", [2]int64{1920, 1080}, "[serve.args]\ndata-mode = \"url\"\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			size, address := tt.size, address
			if tt.settings != "" {
				address = startServePaged(t, stageManifests, tt.settings)
			}
			ctx, _ := a11yBrowser(t, address+"/", 1300)
			check := func(what, path string, atLeast float64) {
				t.Helper()
				waitTrue(ctx, t, loadedJS+` && `+pagedReadyJS+` && !document.querySelector('bn-layout-page:not(.bino-drawn)')`)
				var wrong string
				look := func() {
					wrong = ""
					for i, page := range evalJS[[]drawnPage](ctx, t, drawnPagesJS) {
						if diff := page.differsFrom(plain[path][i]); diff != "" {
							wrong += fmt.Sprintf("\npage %d: %s", i+1, diff)
						}
						if page.Scale < atLeast || page.Scale > 1.7001 {
							wrong += fmt.Sprintf("\npage %d has a scale of %g, want %g to 1.7", i+1, page.Scale, atLeast)
						}
					}
				}
				look()
				for deadline := time.Now().Add(3 * time.Second); wrong != "" && time.Now().Before(deadline); look() { // a page moves in
					time.Sleep(50 * time.Millisecond)
				}
				if wrong == "" {
					time.Sleep(300 * time.Millisecond) // and it stays like this
					look()
				}
				if wrong != "" {
					t.Errorf("%s:%s", what, wrong)
				}
			}
			resizeTo(ctx, t, size[0], size[1])
			reopen(ctx, t, address+"/")
			check("first load", "/", 1.2)
			pressKey(ctx, t, kb.ArrowRight)
			waitTrue(ctx, t, `location.hash === '#page=2'`)
			check("another page", "/", 1.2)
			evalVoid(ctx, t, pickJS("REGION", "US"))
			waitTrue(ctx, t, `location.search === '?REGION=US'`)
			check("a change of a filter", "/?REGION=US", 1.2)
			resizeTo(ctx, t, 1200, 700)
			check("a small window", "/?REGION=US", 0.5)
			for _, region := range []string{"EU", "US"} { // the engine is busy with the next page while it still draws this one
				evalVoid(ctx, t, pickJS("REGION", region))
				waitTrue(ctx, t, `location.search === '`+map[string]string{"US": "?REGION=US"}[region]+`' || location.search === '?REGION=`+region+`'`)
				check("a filter in a small window", map[string]string{"EU": "/", "US": "/?REGION=US"}[region], 0.5)
			}
			resizeTo(ctx, t, size[0], size[1])
			check("a large window again", "/?REGION=US", 1.2)
			evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=fluent]').click()`)
			waitTrue(ctx, t, `!document.querySelector('.bino-paged')`)
			evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=paged]').click()`)
			check("the other view and back", "/?REGION=US", 1.2)
			// Below 1024 px and in the fluent view a page is drawn with its scale, and
			// everything is drawn again when it gets large.
			resizeTo(ctx, t, 800, 900)
			reopen(ctx, t, address+"/?REGION=US")
			waitTrue(ctx, t, pagedReadyJS+` && !document.querySelector('bn-layout-page:not(.bino-drawn)')`)
			resizeTo(ctx, t, size[0], size[1])
			check("a small window that gets large", "/?REGION=US", 1.2)
			evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=fluent]').click()`)
			resizeTo(ctx, t, 1024, 700)
			reopen(ctx, t, address+"/?REGION=US")
			waitTrue(ctx, t, loadedJS+` && document.querySelectorAll('bn-layout-page.bino-scaled').length === 3`)
			time.Sleep(500 * time.Millisecond)
			resizeTo(ctx, t, size[0], size[1])
			evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=paged]').click()`)
			check("the paged view of a report from a small window", "/?REGION=US", 1.2)
			evalVoid(ctx, t, `document.fonts.dispatchEvent(new Event('loadingdone'))`)
			time.Sleep(300 * time.Millisecond)
			check("a font that comes late", "/?REGION=US", 1.2)
			printedSheets(ctx, t)
			check("a print", "/?REGION=US", 1.2)
			// The engine has one group separator for all numbers. A load that stops
			// gives the old report its own back, and the engine draws it again.
			evalVoid(ctx, t, holdSwapJS+`;`+clickRouteJS("Umsatz"))
			waitTrue(ctx, t, `!!document.querySelector('bn-context.bino-next')`)
			time.Sleep(500 * time.Millisecond)
			evalVoid(ctx, t, releaseSwapJS+`; document.querySelector('bino-serve-shell')._navigateTo('/?REGION=US#page=3')`)
			waitTrue(ctx, t, `document.querySelectorAll('bn-context').length === 1`)
			check("a load that stops", "/?REGION=US", 1.2)
			evalVoid(ctx, t, clickRouteJS("Umsatz"))
			waitTrue(ctx, t, `location.pathname === '/de'`)
			check("another route", "/de?REGION=US", 1.2)
			evalVoid(ctx, t, `history.back()`)
			waitTrue(ctx, t, `location.pathname === '/'`)
			check("back", "/?REGION=US", 1.2)
			dataNeeds := func(ms int) {
				onNewPage(ctx, t, fmt.Sprintf(`window.lateFetch ??= window.fetch;
					window.fetch = async (url, ...rest) => {
						if (String(url).includes('/data/')) await new Promise(r => setTimeout(r, %d));
						return lateFetch(url, ...rest);
					};`, ms))
			}
			if tt.settings != "" { // the data comes when the reader sees the empty page already
				dataNeeds(2500)
			}
			reopen(ctx, t, address+"/de?REGION=US#page=3")
			check("a link to a page", "/de?REGION=US", 1.2)
			if tt.settings != "" { // the empty page is over before the data comes
				dataNeeds(7000)
				resizeTo(ctx, t, 1024, 700)
				reopen(ctx, t, address+"/")
				check("late data in a small window", "/", 0.5)
			}
		})
	}
}

// The engine draws a report wrong in a small window. When no new report comes, that
// one gets no larger than it is, and the next one is large and drawn well.
func TestIntegration_ServeStageKeepsWrongReportSmall(t *testing.T) {
	address := startServePaged(t, stageManifests, "")
	ref, _ := a11yBrowser(t, address+"/", 1920)
	onNewPage(ref, t, viewJS("fluent"))
	plain := loadFluent(ref, t, address+"/?REGION=US")

	const drawn = loadedJS + ` && ` + pagedReadyJS + ` && !document.querySelector('bn-layout-page:not(.bino-drawn)')`
	const failJS = `window.realFetch = window.fetch; window.fetch = async () => { throw new Error('offline'); };`
	for _, tt := range []struct {
		name  string
		width int64 // of the window at the start
		do    func(ctx context.Context, t *testing.T)
	}{
		{"Cancel after a resize", 800, func(ctx context.Context, t *testing.T) {
			evalVoid(ctx, t, `window.realFetch = window.fetch; window.fetch = () => new Promise(() => {}); `+pickJS("REGION", "US"))
			waitTrue(ctx, t, `!(`+loadedJS+`)`)
			resizeTo(ctx, t, 2560, 1600)
			waitTrue(ctx, t, serveShellJS+`.querySelector('#dock')?.offsetHeight > 0`)
			evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._cancelLoad()`)
		}},
		{"no answer after a resize", 800, func(ctx context.Context, t *testing.T) {
			evalVoid(ctx, t, failJS)
			resizeTo(ctx, t, 2560, 1600)
			waitTrue(ctx, t, `!!document.querySelector('.bino-missing-params-banner')`)
		}},
		// The next route has another group separator, so the engine draws the old report again.
		{"Cancel before a resize", 2560, func(ctx context.Context, t *testing.T) {
			resizeTo(ctx, t, 800, 900)
			waitTrue(ctx, t, `!!`+serveShellJS+`.querySelector('#bar') && `+pageScaleJS+` < 1`)
			evalVoid(ctx, t, holdSwapJS+`; document.querySelector('bino-serve-shell')._navigateTo('/de')`)
			waitTrue(ctx, t, `!!document.querySelector('bn-context.bino-next')`)
			time.Sleep(500 * time.Millisecond)
			evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._cancelLoad(); `+releaseSwapJS+`; `+failJS)
			waitTrue(ctx, t, drawn+` && document.querySelectorAll('bn-context').length === 1`)
			resizeTo(ctx, t, 2560, 1600)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _ := a11yBrowser(t, address+"/", tt.width)
			resizeTo(ctx, t, tt.width, 1600)
			reopen(ctx, t, address+"/")
			waitTrue(ctx, t, drawn)
			tt.do(ctx, t)
			waitTrue(ctx, t, loadedJS+` && !`+serveShellJS+`.querySelector('#bar') && `+pageScaleJS+` > 0.99`)
			time.Sleep(500 * time.Millisecond)
			for i, page := range evalJS[[]drawnPage](ctx, t, drawnPagesJS) {
				if page.Scale > 1.0001 {
					t.Errorf("page %d of the report from a small window has a scale of %g, want 1", i+1, page.Scale)
				}
			}
			evalVoid(ctx, t, `window.fetch = window.realFetch; document.querySelector('bino-serve-shell')._navigateTo('/?REGION=US')`)
			waitTrue(ctx, t, `location.search === '?REGION=US' && `+drawn+` && `+pageScaleJS+` > 1.6 && !document.querySelector('.bino-current').getAnimations().length`)
			for i, page := range evalJS[[]drawnPage](ctx, t, drawnPagesJS) {
				if diff := page.differsFrom(plain[i]); diff != "" {
					t.Errorf("the next report, page %d: %s", i+1, diff)
				}
			}
		})
	}
}

// The engine comes some seconds after the first click. The next report has another
// group separator than the text that says that the report loads.
func TestIntegration_ServeStageLateEngine(t *testing.T) {
	load := func(t *testing.T, address string) []drawnPage {
		t.Helper()
		ctx, done := a11yBrowser(t, address+"/", 1920)
		defer done()
		resizeTo(ctx, t, 1920, 1080)
		onNewPage(ctx, t, `window.engine = [];
			customElements.define = (define => function(name, ...rest) {
				const run = () => define.call(customElements, name, ...rest);
				if (window.engine && name.startsWith('bn-')) engine.push(run); else run();
			})(customElements.define);`)
		reopen(ctx, t, address+"/")
		waitTrue(ctx, t, serveStartedJS+` && engine.length > 0`)
		evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._navigateTo('/de?REGION=US')`)
		waitTrue(ctx, t, `!!document.querySelector('bn-context.bino-next, .bino-missing-params-banner')`)
		evalVoid(ctx, t, `(parts => { engine = null; parts.forEach(run => run()); })(engine)`)
		waitTrue(ctx, t, loadedJS)
		checkText(ctx, t, "message", `document.querySelector('.bino-missing-params-banner')?.innerText || ''`, "")
		waitTrue(ctx, t, `location.pathname === '/de' && `+pagedReadyJS+` && !document.querySelector('bn-layout-page:not(.bino-drawn)') && !document.querySelector('.bino-current').getAnimations().length`)
		return waitDrawn(ctx, t)
	}
	var pages []drawnPage
	if !t.Run("stage", func(t *testing.T) { pages = load(t, startServePaged(t, stageManifests, "")) }) {
		return
	}
	// The time chart gets one of two heights then, also without a scale.
	topbar := startServePaged(t, strings.Replace(stageManifests, "{layout: stage}", "{layout: topbar, view: paged}", 1), "")
	diffs := []string{"?", "?", "?"}
	for try := 0; strings.Join(diffs, "") != ""; try++ {
		if try == 25 {
			t.Fatalf("the pages are never like this without a scale: %q", diffs)
		}
		for i, plain := range load(t, topbar) {
			if plain.Scale != 1 || pages[i].Scale < 1.2 {
				t.Fatalf("page %d has a scale of %g, in topbar %g", i+1, pages[i].Scale, plain.Scale)
			}
			if diffs[i] != "" {
				diffs[i] = pages[i].differsFrom(plain)
			}
		}
	}
}

// On a slow computer the engine needs longer than the shell waits at first. The page
// gets its size as soon as it is drawn.
func TestIntegration_ServeStageSlowComputer(t *testing.T) {
	address := startServePaged(t, stageManifests, "")
	ctx, _ := a11yBrowser(t, address+"/", 1920)
	resizeTo(ctx, t, 1920, 1080)
	if _, err := chromedp.Call(ctx, emulation.SetCPUThrottlingRate, emulation.SetCPUThrottlingRateParams{Rate: 8}); err != nil {
		t.Fatal(err)
	}
	reopen(ctx, t, address+"/")
	waitTrue(ctx, t, pagedReadyJS)
	waitTrue(ctx, t, `!document.querySelector('bn-layout-page:not(.bino-drawn)')`)
	if scale := evalJS[float64](ctx, t, pageScaleJS); scale < 1.2 {
		t.Errorf("the page has a scale of %.2f, want 1.25", scale)
	}
}

// A page with a tree is never larger than its own size, because the tree draws again
// for each step in which it fits itself. So all is as in the other layouts: the page
// is there at once, and no new report comes for it.
func TestIntegration_ServeStageTree(t *testing.T) {
	manifests := stageManifests
	for i := range 8 {
		manifests = strings.Replace(manifests, "[months, tree,", fmt.Sprintf("[months, tree, more%d,", i), 1) +
			fmt.Sprintf("---\napiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata: {name: more%d}\nspec: {pageLayout: 2x2, children: [*table, *shares, *bars, *table]}\n", i)
	}
	const drawn = pagedReadyJS + ` && !document.querySelector('bn-layout-page:not(.bino-drawn)') && !document.querySelector('.bino-current').getAnimations().length`
	const treeJS = `(page => !page.matches('.bino-draws') && !!page.querySelector('bn-tree.hydrated') && getComputedStyle(page).visibility === 'visible')(document.querySelector('.bino-current'))`
	sizes := [][2]int64{{1920, 1080}, {1366, 768}}
	var trees []drawnPage // one for each size

	t.Run("stage", func(t *testing.T) {
		address := startServePaged(t, manifests, "")
		ctx, _ := a11yBrowser(t, address+"/", 1920)
		for _, size := range sizes {
			resizeTo(ctx, t, size[0], size[1])
			reopen(ctx, t, address+"/trees")
			waitTrue(ctx, t, `!!document.querySelector('.bino-current:not(.bino-waits)')`)
			evalVoid(ctx, t, `window.report = document.querySelector('bn-context')`)
			start := time.Now()
			pressKey(ctx, t, kb.ArrowRight)
			waitTrue(ctx, t, `location.hash === '#page=2' && `+treeJS)
			if took := time.Since(start); took > 2*time.Second {
				t.Errorf("%v: the page with the tree is there after %s", size, took)
			}
			waitTrue(ctx, t, drawn)
			pages := evalJS[[]drawnPage](ctx, t, drawnPagesJS)
			if len(pages) != 12 {
				t.Fatalf("%d pages, want 12", len(pages))
			}
			trees = append(trees, pages[1])
			if !evalJS[bool](ctx, t, loadedJS+` && window.report === document.querySelector('bn-context')`) {
				t.Errorf("%v: the report was loaded again", size)
			}
		}

		resizeTo(ctx, t, 800, 900)
		reopen(ctx, t, address+"/tree")
		waitTrue(ctx, t, `!!document.querySelector('bn-tree.hydrated')?.closest('bn-layout-page').style.getPropertyValue('--bino-fit-scale')`)
		evalVoid(ctx, t, `window.report = document.querySelector('bn-context')`)
		resizeTo(ctx, t, 1920, 1080)
		waitTrue(ctx, t, serveShellJS+`.querySelector('#dock')?.offsetHeight > 0 && `+pageScaleJS+` === 1`)
		if !evalJS[bool](ctx, t, loadedJS+` && window.report === document.querySelector('bn-context')`) {
			t.Error("a report with trees only is loaded again when the window gets large")
		}
	})

	t.Run("topbar", func(t *testing.T) {
		address := startServePaged(t, strings.Replace(manifests, "{layout: stage}", "{layout: topbar, view: paged}", 1), "") + "/trees#page=2"
		ctx, _ := a11yBrowser(t, address, 1920)
		for i, got := range trees {
			resizeTo(ctx, t, sizes[i][0], sizes[i][1])
			reopen(ctx, t, address)
			waitTrue(ctx, t, drawn)
			// The two layouts leave another height to the page.
			more := math.Round((got.Scale - evalJS[float64](ctx, t, pageScaleJS)) * 768)
			resizeTo(ctx, t, sizes[i][0], sizes[i][1]+int64(more))
			reopen(ctx, t, address)
			waitTrue(ctx, t, drawn)
			want := evalJS[[]drawnPage](ctx, t, drawnPagesJS)[1]
			if diff := got.differsFrom(want); diff != "" || got.Scale > 1 || math.Abs(got.Scale-want.Scale) > 0.001 {
				t.Errorf("%v: a scale of %g in stage and %g in topbar: %s", sizes[i], got.Scale, want.Scale, diff)
			}
		}

		// A print leaves out a page that waits. Nobody waits for the engine to say that all trees are done.
		onNewPage(ctx, t, `Object.defineProperty(window, 'componentRegisterIsRenderedResult', {get: () => false, set() {}});`)
		reopen(ctx, t, address)
		waitTrue(ctx, t, treeJS)
		start := time.Now()
		waitTrue(ctx, t, `!document.querySelector('.bino-current.bino-waits')`)
		if took := time.Since(start); took > 3*time.Second {
			t.Errorf("a page with a tree waits for %s", took)
		}
	})
}

// While other pages are drawn in their own size, larger than the window, the wheel
// does not move the page in view.
func TestIntegration_ServeStageWheel(t *testing.T) {
	ctx, _ := a11yBrowser(t, startServePaged(t, stageManifests, "")+"/", 1366)
	resizeTo(ctx, t, 1366, 768)
	onNewPage(ctx, t, holdPagesJS)
	reopen(ctx, t, evalJS[string](ctx, t, `location.href`))
	waitTrue(ctx, t, `window.isHeld && !document.querySelector('.bino-current').matches('.bino-waits, .bino-draws') && !!document.querySelector('.bino-draws')`)
	const placeJS = `(box => [box.x, box.y].join(' '))(document.querySelector('.bino-current').getBoundingClientRect())`
	before := evalJS[string](ctx, t, placeJS)
	if _, err := chromedp.Call(ctx, input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseWheel, X: 683, Y: 300, DeltaX: 1, DeltaY: 300}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	checkText(ctx, t, "place of the page after the wheel", placeJS, before)
}

// The reader does not see a page before it is drawn, only an empty one of the same
// size, and never one that gets larger while he looks at it, unless it takes more
// than 6 s.
func TestIntegration_ServeStageGrowsOutOfView(t *testing.T) {
	address := startServePaged(t, stageManifests, "")
	ctx, _ := a11yBrowser(t, address+"/", 1920)
	resizeTo(ctx, t, 1920, 1080)
	onNewPage(ctx, t, `window.seen = [];
		(function look() {
			const cover = document.querySelector('bino-serve-shell')?.shadowRoot?.querySelector('#frame.shown');
			const page = [...document.querySelectorAll('bn-context:not(.bino-old, .bino-next) > .bino-current')].find(page => getComputedStyle(page).visibility === 'visible' && getComputedStyle(page).opacity === '1' && getComputedStyle(page.parentElement).opacity === '1');
			if (page && !cover) {
				const scale = (page.getBoundingClientRect().width / page.offsetWidth).toFixed(2) + (page.matches('.bino-drawn') ? '' : ' not drawn');
				if (seen.at(-1) !== scale) seen.push(scale);
			}
			requestAnimationFrame(look);
		})();`)
	reopen(ctx, t, address+"/")
	waitTrue(ctx, t, pagedReadyJS+` && seen.length > 0`)
	evalVoid(ctx, t, pickJS("REGION", "US"))
	waitTrue(ctx, t, `location.search === '?REGION=US' && `+pagedReadyJS)
	time.Sleep(300 * time.Millisecond)
	checkText(ctx, t, "scales that the reader sees", `seen.join(', ')`, evalJS[string](ctx, t, `(`+pageScaleJS+`).toFixed(2)`))

	// The data comes late.
	onNewPage(ctx, t, `window.fetch = (f => async (url, ...rest) => {
		if (String(url).includes('/data/')) await new Promise(r => setTimeout(r, 2500));
		return f(url, ...rest);
	})(window.fetch);`)
	reopen(ctx, t, startServePaged(t, stageManifests, "[serve.args]\ndata-mode = \"url\"\n")+"/")
	waitTrue(ctx, t, `!!document.querySelector('.bino-current')?.style.getPropertyValue('--bino-fit-scale')`)
	checkText(ctx, t, "empty page", `(page => { const empty = getComputedStyle(page, '::before'); return [getComputedStyle(page).visibility, empty.visibility, Math.abs(empty.transform.split(/[(,]/)[1] - page.style.getPropertyValue('--bino-fit-scale')) < 0.001].join(' '); })(document.querySelector('.bino-current'))`, "hidden visible true")
	waitTrue(ctx, t, pagedReadyJS+` && seen.length > 0`)
	time.Sleep(300 * time.Millisecond)
	checkText(ctx, t, "scales with late data", `seen.join(', ')`, evalJS[string](ctx, t, `(`+pageScaleJS+`).toFixed(2)`))

	// A page that waits long for its turn, in a window where the pages get smaller.
	resizeTo(ctx, t, 1024, 700)
	onNewPage(ctx, t, holdPagesJS)
	reopen(ctx, t, address+"/")
	waitTrue(ctx, t, `!!window.isHeld`)
	checkText(ctx, t, "scales of the pages that wait", `[...document.querySelectorAll('.bino-waits')].map(page => getComputedStyle(page).transform).join(', ')`, "none, none")
	evalVoid(ctx, t, `seen.length = 0`)
	pressKey(ctx, t, kb.ArrowRight)
	waitTrue(ctx, t, `location.hash === '#page=2'`)
	evalVoid(ctx, t, releaseSwapJS)
	waitTrue(ctx, t, pagedReadyJS+` && seen.length > 0`)
	time.Sleep(300 * time.Millisecond)
	checkText(ctx, t, "scales after a turn to a page that waits", `seen.filter(scale => scale.includes('not')).join(', ')`, "")
}

// While a report with another group separator loads, and after Cancel, the engine
// draws the old one again without a scale. The empty page above it keeps its size.
func TestIntegration_ServeStageEmptyPage(t *testing.T) {
	const placeJS = `(el => { const box = el.getBoundingClientRect(); return [box.x, box.y, box.width, box.height].map(Math.round).join(' '); })`
	const emptyJS = serveShellJS + `.querySelector('#frame.shown > div')`
	address := startServePaged(t, stageManifests, "")
	ctx, _ := a11yBrowser(t, address+"/", 1920)
	for _, size := range [][2]int64{{1920, 1080}, {1024, 700}} {
		resizeTo(ctx, t, size[0], size[1])
		reopen(ctx, t, address+"/")
		waitTrue(ctx, t, pagedReadyJS+` && !document.querySelector('bn-layout-page:not(.bino-drawn)') && !document.querySelector('.bino-current').getAnimations().length`)
		want := evalJS[string](ctx, t, placeJS+`(document.querySelector('.bino-current'))`)
		evalVoid(ctx, t, `window.places = [];
			(function look() {
				const empty = `+emptyJS+`;
				if (empty && places.at(-1) !== `+placeJS+`(empty)) places.push(`+placeJS+`(empty));
				requestAnimationFrame(look);
			})();
			`+holdSwapJS+`; `+clickRouteJS("Umsatz"))
		waitTrue(ctx, t, `!!document.querySelector('bn-context.bino-next') && places.length > 0`)
		time.Sleep(200 * time.Millisecond)
		evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._cancelLoad()`)
		time.Sleep(200 * time.Millisecond)
		checkText(ctx, t, fmt.Sprintf("%v, empty page while a route loads and after Cancel", size), `places.join(', ')`, want)
		evalVoid(ctx, t, releaseSwapJS)
		waitTrue(ctx, t, `!`+emptyJS)
		evalVoid(ctx, t, clickRouteJS("Umsatz"))
		waitTrue(ctx, t, `location.pathname === '/de' && `+pagedReadyJS+` && !`+emptyJS)
		checkText(ctx, t, fmt.Sprintf("%v, empty page until the route is there", size), `places.join(', ')`, want)
	}
}

// A page with a component of a plugin gets no larger than it is. All others fill the
// room above the dock, also the only page of a report. Nothing stands on the dock.
func TestIntegration_ServeStageRoom(t *testing.T) {
	const roomJS = `(() => {
		const outlet = ` + serveOutletJS + `, dock = ` + serveShellJS + `.querySelector('#dock').getBoundingClientRect(), status = ` + serveShellJS + `.querySelector('bino-status').getBoundingClientRect();
		const pages = [...document.querySelectorAll('bn-layout-page')].filter(page => getComputedStyle(page).visibility === 'visible').map(page => page.getBoundingClientRect());
		return [outlet.getBoundingClientRect().bottom <= dock.top ? '' : 'report on the dock', pages.every(page => page.bottom <= dock.top - 8) ? '' : 'page on the dock',
			status.bottom <= dock.top ? '' : 'message on the dock', Math.abs(dock.left + dock.right - innerWidth) < 2 ? '' : 'dock not in the middle',
			dock.bottom <= innerHeight - 10 && dock.left >= 10 ? '' : 'dock at the edge', document.documentElement.scrollWidth > innerWidth ? 'wide page' : ''].filter(Boolean).join(', ');
	})()`
	address, _ := servePages(t, config.ShellSpec{Layout: "stage", Header: "**Company**", Footer: "Questions?"})
	for _, tt := range []struct {
		width, height int64
		scale         float64 // of the first page, 1024 x 768 px
	}{{1024, 768, 0.84}, {1920, 1080, 1.24}} {
		ctx := openPages(t, address+"/a", tt.width)
		resizeTo(ctx, t, tt.width, tt.height)
		waitTrue(ctx, t, pagedReadyJS+` && document.querySelector('.bino-current').matches('.bino-drawn')`)
		name := fmt.Sprintf("%dx%d", tt.width, tt.height)
		checkScale := func(what string, want float64) {
			t.Helper()
			for deadline := time.Now().Add(3 * time.Second); math.Abs(evalJS[float64](ctx, t, pageScaleJS)-want) > 0.03 && time.Now().Before(deadline); {
				time.Sleep(20 * time.Millisecond)
			}
			if got := evalJS[float64](ctx, t, pageScaleJS); math.Abs(got-want) > 0.03 {
				t.Errorf("%s, %s: a scale of %.2f, want %.2f", name, what, got, want)
			}
		}
		checkScale("first page", tt.scale)
		checkText(ctx, t, name+", empty page while a route loads", `(shadow => shadow('.bino-current') === getComputedStyle(`+serveShellJS+`.querySelector('#frame > div')).boxShadow)(selector => getComputedStyle(document.querySelector(selector)).boxShadow) + ''`, "true")
		checkText(ctx, t, name, roomJS, "")
		evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._showLoadError(new Error('The server does not answer. '.repeat(9)))`)
		evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._loadingText = 'Loading'`)
		waitTrue(ctx, t, serveShellJS+`.querySelector('bino-status').matches('[shown]') && !!document.querySelector('.bino-missing-params-banner')`)
		for deadline := time.Now().Add(2 * time.Second); evalJS[string](ctx, t, roomJS) != "" && time.Now().Before(deadline); { // the page gets smaller
			time.Sleep(20 * time.Millisecond)
		}
		checkText(ctx, t, name+", with a message", roomJS, "")
		reopen(ctx, t, address+"/one")
		checkScale("the only page", tt.scale)
		reopen(ctx, t, address+"/one?NOTE=x")
		waitPages(ctx, t, "one page", "/one?NOTE=x, One 1, no pager, no switch")
		reopen(ctx, t, address+"/a?COUNT=2&NOTE=%3Cplugin-chart%3Ex%3C/plugin-chart%3E")
		waitTrue(ctx, t, pagedReadyJS)
		checkScale("a component of a plugin", min(1, tt.scale))
		// One that is still empty does not hide the page.
		reopen(ctx, t, address+"/a?COUNT=2&NOTE=%3Cplugin-chart%3E%3C/plugin-chart%3E")
		waitTrue(ctx, t, `!!document.querySelector('.bino-current.bino-waits')?.style.getPropertyValue('--bino-fit-scale')`)
		checkText(ctx, t, name+", page with an empty component of a plugin", `getComputedStyle(document.querySelector('.bino-current')).visibility`, "visible")
		reopen(ctx, t, address+"/a")
		waitTrue(ctx, t, pagedReadyJS)
		evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=fluent]').click()`)
		waitTrue(ctx, t, `!document.querySelector('.bino-paged')`)
		waitTrue(ctx, t, roomJS+` === 'page on the dock'`) // the others are below, and scroll
		evalVoid(ctx, t, serveOutletJS+`.scrollTo(0, 1e6)`)
		if gap := evalJS[float64](ctx, t, `document.querySelector('bn-layout-page:last-child').getBoundingClientRect().bottom - `+serveOutletJS+`.getBoundingClientRect().bottom`); gap > 0 {
			t.Errorf("%s: the end of the last page is %.0f px below the view", name, gap)
		}
	}
}

// After a page has got its size its texts are laid out again, else Chrome paints
// some of them at a wrong place. The headless shell of the tests does not make this
// error, so the test only looks at the way around it.
func TestIntegration_ServeStageLaysTextOut(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{Layout: "stage"})
	ctx, _ := a11yBrowser(t, address+"/one", 1920)
	resizeTo(ctx, t, 1920, 1080)
	onNewPage(ctx, t, `window.log = [];
		new MutationObserver(records => records.forEach(({target, oldValue}) => {
			if (target.matches('bn-context') && oldValue?.includes('text-rendering: geometricprecision')) log.push('texts');
			if (target.matches('.bino-current:not(.bino-draws)') && oldValue?.includes('bino-draws')) log.push('large');
		})).observe(document, {subtree: true, attributes: true, attributeFilter: ['style', 'class'], attributeOldValue: true});`)
	reopen(ctx, t, address+"/a")
	waitTrue(ctx, t, pagedReadyJS+` && log.includes('large') && log.lastIndexOf('texts') > log.indexOf('large')`)
}

// The menus of the dock open upwards and are inside the window. A long one scrolls.
// A picker in the filters opens its own box, and Escape closes one box after the
// other.
func TestIntegration_ServeStageMenus(t *testing.T) {
	const boxOf = `.shadowRoot.querySelector('#box').getBoundingClientRect()`
	fits := func(menu string) string {
		return `((box, dock) => box.left >= 8 && box.top >= 8 && box.right <= innerWidth - 8 && box.bottom <= dock.top - 8)(` + menu + boxOf + `, ` + serveShellJS + `.querySelector('#dock').getBoundingClientRect())`
	}
	scrolls := func(menu string) string {
		return `(list => list.scrollHeight > list.clientHeight + 1)(` + menu + `.querySelector('.menu'))`
	}
	srv := startSidebarServer(t, config.ShellSpec{Layout: "stage", Header: "**Company**", Footer: "Questions?\n\nAsk **us**."})
	ctx := openSidebar(t, srv.URL+"/start", 1440)
	partsJS := `[...` + dockMenuJS + `.querySelector('.menu').children].filter(el => el.offsetHeight).map(el => el.id || el.localName).join(', ')`
	for _, height := range []int64{900, 420, 300} {
		resizeTo(ctx, t, 1280, height)
		for _, menu := range []string{dockMenuJS, dockFiltersJS} {
			openDock(ctx, t, menu)
			waitTrue(ctx, t, fits(menu))
			if got := evalJS[bool](ctx, t, scrolls(menu)); got != (height < 500) {
				t.Errorf("height %d: %s scrolls: %t", height, menu, got)
			}
			if menu == dockMenuJS {
				checkText(ctx, t, "parts of the menu", partsJS, "bino-markup, bino-menu, footer")
			}
			// The last part comes into view.
			evalVoid(ctx, t, menu+`.querySelector('.menu').scrollTo(0, 1e6)`)
			waitTrue(ctx, t, `(end => end - `+menu+boxOf+`.bottom <= 1)(`+menu+`.querySelector('.menu').lastElementChild.getBoundingClientRect().bottom)`)
			pressKey(ctx, t, kb.Escape)
			waitTrue(ctx, t, `!`+menu+`.open && `+deepActive+` === `+menu+`.querySelector('button')`)
		}
	}

	// A menu takes the room up to the messages before it scrolls.
	long := startSidebarServer(t, config.ShellSpec{Layout: "stage"})
	route := long.artefact.Spec.Routes["/start"]
	for i := range 5 {
		route.QueryParams = append(route.QueryParams, config.LiveQueryParamSpec{Name: fmt.Sprintf("MORE%d", i), Optional: true})
	}
	long.artefact.Spec.Routes["/start"] = route
	high := openSidebar(t, long.URL+"/start?REGION=North", 1920)
	resizeTo(high, t, 1920, 1080)
	openDock(high, t, dockFiltersJS)
	waitTrue(high, t, fits(dockFiltersJS)+` && `+dockFiltersJS+boxOf+`.height > 600`)
	if evalJS[bool](high, t, scrolls(dockFiltersJS)) {
		t.Error("the menu scrolls in a window that has room for it")
	}
	resizeTo(high, t, 1920, 700)
	waitTrue(high, t, fits(dockFiltersJS)+` && `+scrolls(dockFiltersJS)+` && Math.abs(`+dockFiltersJS+boxOf+`.top - 77) < 2`)

	resizeTo(ctx, t, 1280, 420)
	openDock(ctx, t, dockFiltersJS)
	picker, list := filterJS("STORE")+`.querySelector('.picker')`, filterJS("STORE")+`.querySelector('bino-popup')`
	openList := func() {
		t.Helper()
		evalVoid(ctx, t, picker+`.focus()`)
		pressKey(ctx, t, kb.Enter)
		waitTrue(ctx, t, list+`.open && (box => box.top >= 8 && box.left >= 8 && box.right <= innerWidth - 8 && box.bottom <= innerHeight - 8 && box.height > 100)(`+list+boxOf+`)`)
	}
	filtersOnly := dockFiltersJS + `.open && !` + list + `.open && ` + deepActive + ` === ` + picker
	openList()
	pressKey(ctx, t, kb.Escape)
	waitTrue(ctx, t, filtersOnly)
	// The value that is already chosen closes the list, a new one too.
	openList()
	evalVoid(ctx, t, pickJS("STORE", "Store B"))
	waitTrue(ctx, t, filtersOnly)
	waitSidebar(ctx, t, "/start")
	openList()
	evalVoid(ctx, t, pickJS("STORE", "Store D"))
	waitSidebar(ctx, t, "/start?STORE=Store+D")
	waitTrue(ctx, t, filtersOnly)
	checkText(ctx, t, "number of active filters", dockCountJS, "1")
	pressKey(ctx, t, kb.Escape)
	waitTrue(ctx, t, `!`+dockFiltersJS+`.open && `+deepActive+` === `+dockFiltersJS+`.querySelector('button')`)

	// A route closes the menu, and its button has the focus. The one in view does too.
	for _, title := range []string{"Detail", "Detail"} {
		openDock(ctx, t, dockMenuJS)
		evalVoid(ctx, t, `[...`+dockMenuJS+`.querySelector('bino-menu').shadowRoot.querySelectorAll('a')].find(a => a.querySelector('.title').textContent === '`+title+`').focus()`)
		pressEnter(ctx, t)
		waitTrue(ctx, t, `location.pathname === '/detail' && `+loadedJS+` && !`+dockMenuJS+`.open && `+deepActive+` === `+dockMenuJS+`.querySelector('button')`)
	}
	checkText(ctx, t, "name of the route", dockMenuJS+`.querySelector('.title').textContent.trim()`, "Detail")
	// One menu at a time.
	openDock(ctx, t, dockMenuJS)
	clickLeft(ctx, t, dockFiltersJS+`.querySelector('button')`)
	waitTrue(ctx, t, dockFiltersJS+`.open && !`+dockMenuJS+`.open`)
}

// What stands on the area behind the page is easy to see, on the dark one of this
// layout and on any other, and with any theme.
func TestIntegration_ServeStageContrast(t *testing.T) {
	const canvasJS = `getComputedStyle(document.querySelector('bino-serve-shell')).backgroundColor`
	inShell := func(selector string) string { return serveShellJS + `.querySelector('` + selector + `')` }
	onItself := func(what, el, text string, least float64) [4]any {
		return [4]any{what, `getComputedStyle(` + text + `).color`, `getComputedStyle(` + el + `).backgroundColor`, least}
	}
	for name, theme := range map[string]config.ShellTheme{
		"default":      {},
		"dark green":   {Accent: "#ecc152", Background: "#1f3a2f", Text: "#f5f2e4"},
		"light":        {Accent: "#0b727e", Background: "#fbf7ef", Text: "#2b2a27", Canvas: "#f3f5f6"},
		"dark":         {Accent: "#5cdae5", Background: "#14191d", Text: "#eef2f3", Canvas: "#0c0f11"},
		"middle":       {Accent: "#c62828", Canvas: "#8a5a5a"},
		"dark on pale": {Accent: "#0b727e", Background: "#14191d", Text: "#eef2f3", Canvas: "#ffffff"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := startSidebarServer(t, config.ShellSpec{Layout: "stage", Theme: theme, Footer: "Questions?"})
			ctx := openSidebar(t, srv.URL+"/start?REGION=North", 1300)
			evalVoid(ctx, t, `window.contrast = (a, b) => {
				const light = color => {
					const g = Object.assign(document.createElement('canvas'), {width: 1, height: 1}).getContext('2d');
					g.fillStyle = color;
					g.fillRect(0, 0, 1, 1);
					return [...g.getImageData(0, 0, 1, 1).data].slice(0, 3).map(n => n / 255).map(n => n <= 0.03928 ? n / 12.92 : ((n + 0.055) / 1.055) ** 2.4).reduce((sum, n, i) => sum + n * [0.2126, 0.7152, 0.0722][i], 0);
				};
				const [low, high] = [light(a), light(b)].sort((a, b) => a - b);
				return (high + 0.05) / (low + 0.05);
			}`)
			check := func(checks ...[4]any) {
				t.Helper()
				for _, c := range checks {
					if got := evalJS[float64](ctx, t, fmt.Sprintf(`contrast(%s, %s)`, c[1], c[2])); got < c[3].(float64) {
						t.Errorf("%s: a contrast of %.2f, want %.1f", c[0], got, c[3])
					}
				}
			}
			dock := inShell("#dock")
			check(onItself("button of the dock", dock, dockMenuJS+`.querySelector('button')`, 4.5),
				onItself("number of filters", dockFiltersJS+`.querySelector('.count')`, dockFiltersJS+`.querySelector('.count')`, 4.5),
				onItself("footer", dock, dockMenuJS+`.querySelector('#footer')`, 4.5))
			pressKey(ctx, t, kb.Tab)
			evalVoid(ctx, t, serveOutletJS+`.tabIndex = -1; `+serveOutletJS+`.focus({focusVisible: true})`) // a long report can have the focus
			check([4]any{"focus on the report", `getComputedStyle(` + serveOutletJS + `).outlineColor`, canvasJS, 3.0})
			srv.set(func() { srv.hold = true })
			evalVoid(ctx, t, clickRouteJS("Plain"))
			waitTrue(ctx, t, `!!`+inShell("#progress"))
			check([4]any{"line while a page loads", `getComputedStyle(` + inShell("#progress") + `, '::before').backgroundColor`, canvasJS, 3.0})
			waitTrue(ctx, t, statusJS+`.querySelector('p').textContent !== ''`)
			check(onItself("message", inShell("bino-status"), statusJS+`.querySelector('p')`, 4.5))
			evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._showLoadError(new Error('The server does not answer.'))`)
			waitTrue(ctx, t, `!!document.querySelector('.bino-missing-params-banner')`)
			const banner = `document.querySelector('.bino-missing-params-banner')`
			check(onItself("error", banner, banner+`.querySelector('strong')`, 4.5), onItself("text of an error", banner, banner+`.querySelector('p')`, 4.5))
		})
	}
}

// On paper there is no dark area, no dock and no scale: the sheets are the ones of
// the sidebar layout, also from a page that is as large as a screen has room for.
func TestIntegration_ServeStagePrint(t *testing.T) {
	stage := `{layout: stage, header: "**Company**", footer: "Questions?"}`
	for _, tt := range []struct{ name, manifests, shell, path string }{
		{"charts", stageManifests, "{layout: stage}", "/"},
		{"one format", servePagedManifests, "{view: paged}", "/"},
		{"different formats", servePagedManifests, "{view: paged}", "/formats"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sidebar, _ := a11yBrowser(t, startServePaged(t, strings.Replace(tt.manifests, tt.shell, "{}", 1), "")+"/", 1920)
			want := fluentSheets(sidebar, t, evalJS[string](sidebar, t, `location.origin`)+tt.path)

			ctx, _ := a11yBrowser(t, startServePaged(t, strings.Replace(tt.manifests, tt.shell, stage, 1), "")+tt.path, 1920)
			resizeTo(ctx, t, 1920, 1080)
			drawn := pagedReadyJS + ` && !document.querySelector('bn-layout-page:not(.bino-drawn)') && !document.querySelector('.bino-current').getAnimations().length`
			waitTrue(ctx, t, drawn+` && Math.abs(`+pageScaleJS+` - 1) > 0.1`)
			openDock(ctx, t, dockMenuJS) // an open menu is not printed
			checkSheets(t, "first page", printedSheets(ctx, t), want, 1, 2, 3)
			pressKey(ctx, t, kb.Escape)
			pressKey(ctx, t, kb.End)
			waitTrue(ctx, t, `location.hash === '#page=3' && `+drawn)
			checkSheets(t, "last page", printedSheets(ctx, t), want, 1, 2, 3)
			evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=fluent]').click()`)
			waitTrue(ctx, t, `!document.querySelector('.bino-paged, .bino-waits')`)
			checkSheets(t, "fluent", printedSheets(ctx, t), want, 1, 2, 3)
			if tt.name != "charts" {
				return
			}
			// The next route has another group separator. While its report is drawn, the
			// engine draws this one again, and a print still has all of its pages.
			for _, view := range []string{"fluent", "paged"} {
				evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=`+view+`]').click()`)
				waitTrue(ctx, t, `!document.querySelector('.bino-waits, .bino-draws')`)
				evalVoid(ctx, t, holdSwapJS+`;`+clickRouteJS("Umsatz"))
				waitTrue(ctx, t, `!!document.querySelector('bn-context.bino-next')`)
				time.Sleep(500 * time.Millisecond)
				if sheets := printedSheets(ctx, t); len(sheets) != 3 {
					t.Errorf("%s, print while another route loads: %d sheets, want 3", view, len(sheets))
				}
				checkText(ctx, t, view+", message on paper", notPrintedJS, "")
				evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._cancelLoad()`)
				if sheets := printedSheets(ctx, t); len(sheets) != 3 {
					t.Errorf("%s, print after Cancel: %d sheets, want 3", view, len(sheets))
				}
				evalVoid(ctx, t, releaseSwapJS)
				waitTrue(ctx, t, loadedJS+` && document.querySelectorAll('bn-context').length === 1`)
			}
		})
	}
}

// What a filter needs is on the button of the filters too, and the keys do in the
// menu what they do in the other layouts.
func TestIntegration_ServeStageFilterMenu(t *testing.T) {
	const button = dockFiltersJS + `.querySelector('button')`
	const problem = `[` + button + `.classList.contains('error'), ` + button + `.querySelector('.required')?.textContent || '-', ` +
		`(id => id ? ` + serveShellJS + `.getElementById(id).textContent : '-')(` + button + `.getAttribute('aria-describedby'))].join(' ')`
	srv := startSidebarServer(t, config.ShellSpec{Layout: "stage"})
	ctx := openSidebar(t, srv.URL+"/detail?REGION=North", 1300)

	// The button that resets all goes away. The menu stays open and has the keys.
	openDock(ctx, t, dockFiltersJS)
	evalVoid(ctx, t, filtersJS+`.shadowRoot.querySelector('div + .link').focus()`)
	pressEnter(ctx, t)
	waitSidebar(ctx, t, "/detail")
	waitTrue(ctx, t, dockFiltersJS+`.open && `+deepActive+` === `+button)
	pressKey(ctx, t, kb.Escape)
	waitTrue(ctx, t, `!`+dockFiltersJS+`.open && `+deepActive+` === `+button)

	// Escape forgets what is typed.
	openDock(ctx, t, dockFiltersJS)
	evalVoid(ctx, t, controlJS("NOTE")+`.focus()`)
	pressKey(ctx, t, "abc")
	pressKey(ctx, t, kb.Escape)
	waitTrue(ctx, t, `!`+dockFiltersJS+`.open`)
	time.Sleep(200 * time.Millisecond)
	waitSidebar(ctx, t, "/detail")
	checkText(ctx, t, "a text after Escape", controlJS("NOTE")+`.value`, "")

	// A value that is not complete, and the menu is closed.
	reopen(ctx, t, srv.URL+"/start")
	waitTrue(ctx, t, serveStartedJS)
	checkText(ctx, t, "all is well", problem, "false - -")
	openDock(ctx, t, dockFiltersJS)
	evalVoid(ctx, t, controlJS("COUNT")+`.select()`)
	pressKey(ctx, t, "-")
	clickLeft(ctx, t, serveOutletJS)
	waitTrue(ctx, t, `!`+dockFiltersJS+`.open`)
	checkText(ctx, t, "half typed", problem, "true - A filter has no valid value.")
	openDock(ctx, t, dockFiltersJS)
	evalVoid(ctx, t, controlJS("COUNT")+`.select()`)
	pressKey(ctx, t, "4")
	pressEnter(ctx, t)
	waitSidebar(ctx, t, "/start?COUNT=4")
	checkText(ctx, t, "typed", problem, "false - -")

	reopen(ctx, t, srv.URL+"/form")
	waitTrue(ctx, t, serveStartedJS)
	checkText(ctx, t, "a value is missing", problem, "true * A filter has no valid value.")
}

// An open menu does not cover what loads, the button that stops it, or an error.
func TestIntegration_ServeStageMessages(t *testing.T) {
	srv := startSidebarServer(t, config.ShellSpec{Layout: "stage"})
	ctx := openSidebar(t, srv.URL+"/start", 1440)
	const topOf = `.shadowRoot.querySelector('#box').getBoundingClientRect().top`
	list := filterJS("STORE") + `.querySelector('bino-popup')`
	for _, size := range [][2]int64{{1440, 900}, {1024, 768}, {1024, 600}} {
		resizeTo(ctx, t, size[0], size[1])
		openDock(ctx, t, dockFiltersJS)
		evalVoid(ctx, t, filterJS("STORE")+`.querySelector('.picker').click()`)
		waitTrue(ctx, t, list+`.open`)
		isFree := func(what, bottom string) {
			t.Helper()
			waitTrue(ctx, t, bottom+` > 40`)
			waitTrue(ctx, t, bottom+` <= Math.min(`+dockFiltersJS+topOf+`, `+list+topOf+`)`)
			if got := evalJS[float64](ctx, t, dockFiltersJS+`.shadowRoot.querySelector('#box').offsetHeight`); got < 130 {
				t.Errorf("%v, %s: the menu is %.0f px high", size, what, got)
			}
		}
		evalVoid(ctx, t, `void Object.assign(document.querySelector('bino-serve-shell'), {_loadingText: 'Loading', _late: true})`)
		isFree("message", serveShellJS+`.querySelector('bino-status[shown]').getBoundingClientRect().bottom`)
		waitTrue(ctx, t, `(box => `+serveShellJS+`.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2).matches('bino-status'))(`+statusJS+`.querySelector('button').getBoundingClientRect())`)
		evalVoid(ctx, t, `void Object.assign(document.querySelector('bino-serve-shell'), {_loadingText: '', _late: false})`)
		evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._showLoadError(new Error('The server does not answer.'))`)
		isFree("error", `document.querySelector('.bino-missing-params-banner').getBoundingClientRect().bottom`)
		evalVoid(ctx, t, `document.querySelector('.bino-missing-params-banner').remove(); `+list+`.close(); `+dockFiltersJS+`.close()`)
	}
}
