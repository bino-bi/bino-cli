//go:build integration

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// serveSwapManifests is an app with a German report on A4 paper and an English
// one in a screen format. SLOW makes a page slow: 100000 does not end in a test.
const serveSwapManifests = `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: dash}
spec:
  title: Dash
  routes:
    /:
      title: Umsatz
      artefact: umsatz
      queryParams: &params
        - {name: REGION, type: select, default: EU, options: {items: [{value: EU}, {value: US}]}}
        - {name: SLOW, type: number, default: "0"}
    /sales: {title: Sales, artefact: sales, queryParams: *params}
    /broken: {title: Broken, layoutPages: broken}
    /table: {title: Table, layoutPages: table, queryParams: *params}
    /text: {title: Text, layoutPages: text, queryParams: *params}
    /image: {title: Image, layoutPages: image, queryParams: *params}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: umsatz}
spec: {title: Umsatz, filename: umsatz.pdf, format: a4, orientation: portrait, language: de, layoutPages: paper}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: sales}
spec: {title: Sales, filename: sales.pdf, language: en, layoutPages: screen}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: paper}
spec: {titleBusinessUnit: "Region ${REGION}", pageFormat: a4, pageOrientation: portrait, pageLayout: 1-over-2, children: &visuals [
  {kind: ChartStructure, spec: {dataset: rows, scenarios: [ac1, pp1], variances: [dac1_pp1_pos, drac1_pp1_pos]}},
  {kind: Table, spec: {dataset: rows, scenarios: [ac1, pp1], variances: [dac1_pp1_pos], measureScale: _}},
  {kind: Text, spec: {value: "[Sales](/sales)"}}]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: screen}
spec: {titleBusinessUnit: "Region ${REGION}", pageLayout: 1-over-2, children: *visuals}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: table}
spec: {pageLayout: full, children: [&table {kind: Table, spec: {dataset: rows, scenarios: [ac1]}}]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: text}
spec: {pageLayout: split-horizontal, children: [*table, {kind: Text, spec: {selectedStyle: mono, value: A text}}]}
---
apiVersion: bino.bi/v1alpha1
kind: ComponentStyle
metadata: {name: mono}
spec: {content: {bn-text: {fontFamily: IBM Plex Mono}}}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: image}
spec: {pageLayout: split-horizontal, children: [*table, {kind: Image, spec: {source: "asset:logo"}}]}
---
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata: {name: logo}
spec: {type: image, mediaType: image/svg+xml, source: {localPath: logo.svg}}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: broken}
spec: {children: [{kind: Table, spec: {dataset: "$gone"}}]}
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: gone}
spec: {type: csv, path: ./gone.csv}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: rows}
spec:
  query: |
    SELECT 'row ' || i AS category, 1234.8 * i * CASE '${REGION}' WHEN 'EU' THEN 1 ELSE 2 END AS ac1, 1000.5 * i AS pp1
    FROM range(1, 9) t(i)
    WHERE (SELECT coalesce(sum(hash(a.range + b.range) % 7), 0) FROM range(${SLOW}) a, range(1000000) b) >= 0
`

func startServeSwap(t *testing.T, settings, manifests string) string {
	t.Helper()
	workdir := t.TempDir()
	writeFiles(t, workdir, map[string]string{
		"main.yaml": serveSwapManifests + manifests, "bino.toml": serveToml(t) + settings,
		"logo.svg": `<svg xmlns="http://www.w3.org/2000/svg" width="90" height="60"/>`,
	})
	return startServeCommand(t, workdir)
}

// serveReportJS is the texts, the loaded images and the boxes of a report, also in
// shadow roots. The boxes are relative to the report.
const serveReportJS = `(report => {
	const origin = report.getBoundingClientRect(), texts = [], boxes = [];
	(function walk(root) {
		root.querySelectorAll('*').forEach(el => {
			if (el.matches('style, bn-dataset, bn-datasource')) return;
			const box = el.getBoundingClientRect();
			boxes.push(...[box.x - origin.x, box.y - origin.y, box.width, box.height].map(n => Math.round(n * 10) / 10));
			el.childNodes.forEach(node => { if (node.nodeType === 3 && node.data.trim()) texts.push(node.data.trim()); });
			if (el.localName === 'img') texts.push('image of ' + el.naturalWidth + ' px');
			if (el.shadowRoot) walk(el.shadowRoot);
		});
	})(report);
	return {Texts: texts.join('|'), Boxes: boxes};
})`

type serveReport struct {
	Texts string
	Boxes []float64
}

// openServeReport opens address and waits until its report does not change.
func openServeReport(ctx context.Context, t *testing.T, address string) serveReport {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.Navigate(address)); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, `!!document.querySelector('bn-context') && `+serveReportJS+`(document.querySelector('bn-context')).Texts.includes('row 8')`)
	var before string
	for {
		time.Sleep(300 * time.Millisecond)
		now := evalJS[string](ctx, t, `JSON.stringify(`+serveReportJS+`(document.querySelector('bn-context')))`)
		if now != before {
			before = now
			continue
		}
		var report serveReport
		if err := json.Unmarshal([]byte(now), &report); err != nil {
			t.Fatal(err)
		}
		return report
	}
}

// waitServeLoaded waits until the page at path is there and the old one is gone.
func waitServeLoaded(ctx context.Context, t *testing.T, path string) {
	t.Helper()
	waitTrue(ctx, t, `location.pathname + location.search === '`+path+`' && document.querySelectorAll('bn-context').length === 1 &&
		!`+panelJS+`.shadowRoot.querySelector('.apply-btn').disabled`)
}

// watchServeReports starts to note every state of a report that the reader sees.
func watchServeReports(ctx context.Context, t *testing.T) {
	t.Helper()
	evalVoid(ctx, t, `(() => {
		window.seen = [];
		const cover = document.querySelector('bino-serve-shell').shadowRoot.querySelector('#frame');
		(function look() {
			document.querySelectorAll('bn-context').forEach(report => {
				if (getComputedStyle(report).opacity === '0' || cover.classList.contains('shown')) return;
				const state = JSON.stringify(`+serveReportJS+`(report));
				if (!seen.includes(state)) seen.push(state);
			});
			requestAnimationFrame(look);
		})();
	})()`)
}

// checkSeenReports checks that the reader saw the wanted reports and no others.
func checkSeenReports(ctx context.Context, t *testing.T, what string, want ...serveReport) {
	t.Helper()
	time.Sleep(700 * time.Millisecond) // the numbers of the engine come late when they change again
	states := evalJS[[]string](ctx, t, `window.seen`)
	seen := make([]serveReport, 0, len(states))
	for _, state := range states {
		var report serveReport
		if err := json.Unmarshal([]byte(state), &report); err != nil {
			t.Fatal(err)
		}
		seen = append(seen, report)
	}
	if len(seen) != len(want) {
		t.Errorf("%s: the reader sees %d reports, want %d:", what, len(seen), len(want))
		for _, report := range seen {
			t.Logf("%s\n%v", report.Texts, report.Boxes)
		}
		return
	}
	for i, want := range want {
		if seen[i].Texts != want.Texts {
			t.Errorf("%s: report %d has the texts\n%s\nwant\n%s", what, i+1, seen[i].Texts, want.Texts)
		}
		// Two fresh loads of one report can differ a bit in a chart.
		if !slices.EqualFunc(seen[i].Boxes, want.Boxes, func(a, b float64) bool { return math.Abs(a-b) <= 1 }) {
			t.Errorf("%s: report %d has the boxes\n%v\nwant\n%v", what, i+1, seen[i].Boxes, want.Boxes)
		}
	}
}

// serveFilterSeparator makes the German numbers look like 1EU234 or 1US234.
var serveFilterSeparator = serveValueDoc("Internationalization", "de", "  code: de\n  groupSeparator: ${REGION:space}\n  content: {}")

// A reader sees the old report and then the new one, nothing in between. The new
// one is the same as after a fresh load of its address.
func TestIntegration_ServeSwapStates(t *testing.T) {
	for name, app := range map[string]struct{ settings, manifests string }{
		"inline data":               {"", ""},
		"data by url":               {"[serve.args]\ndata-mode = \"url\"\n", ""},
		"separator in one language": {"", serveValueDoc("Internationalization", "en", "  code: en\n  groupSeparator: thin-space\n  content: {}")},
		"separator of a filter":     {"", serveFilterSeparator},
	} {
		t.Run(name, func(t *testing.T) {
			address := startServeSwap(t, app.settings, app.manifests)
			ctx, _ := a11yBrowser(t, address+"/", 1300)
			// Data that comes late.
			late := `window.fetch = (f => (url, ...rest) => new Promise(r => setTimeout(r, String(url).includes('/data/') ? 150 : 0)).then(() => f(url, ...rest)))(window.fetch)`
			for _, step := range []struct{ from, to string }{{"/", "/?REGION=US"}, {"/", "/sales"}, {"/sales", "/"}} {
				want := openServeReport(ctx, t, address+step.to)
				old := openServeReport(ctx, t, address+step.from)
				evalVoid(ctx, t, late)
				watchServeReports(ctx, t)
				navigate(ctx, t, step.to)
				waitServeLoaded(ctx, t, step.to)
				checkSeenReports(ctx, t, step.from+" to "+step.to, old, want)
			}
		})
	}
}

// After a load that is cancelled while the next report waits, the reader has seen
// only the old report. The engine draws it again with its own separator.
func TestIntegration_ServeSwapCancelStates(t *testing.T) {
	address := startServeSwap(t, "", serveFilterSeparator)
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	for _, to := range []string{"/?REGION=US", "/sales"} {
		old := openServeReport(ctx, t, address+"/")
		evalVoid(ctx, t, holdSwapJS)
		watchServeReports(ctx, t)
		navigate(ctx, t, to)
		// The engine draws the old report with the separator of the next one.
		waitTrue(ctx, t, `!!document.querySelector('.bino-next') && !`+serveReportJS+`(document.querySelector('bn-context:not(.bino-next)')).Texts.includes('1EU234')`)
		evalVoid(ctx, t, releaseSwapJS+`; document.querySelector('bino-serve-shell')._cancelLoad()`)
		waitServeLoaded(ctx, t, "/")
		checkSeenReports(ctx, t, "/ to "+to, old)
	}
}

// The next report can need files that the browser does not have yet: a font, an
// image, and the part of the engine that draws a Text or an Image.
func TestIntegration_ServeSwapWaitsForFiles(t *testing.T) {
	address := startServeSwap(t, "", "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	if _, err := chromedp.Call(ctx, network.SetCacheDisabled, network.SetCacheDisabledParams{CacheDisabled: true}); err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{"/text", "/image"} {
		want := openServeReport(ctx, t, address+to)
		old := openServeReport(ctx, t, address+"/table")
		slowly := network.EmulateNetworkConditionsByRuleParams{MatchedNetworkConditions: []*network.Conditions{{Latency: 300, DownloadThroughput: -1, UploadThroughput: -1}}}
		if _, err := chromedp.Call(ctx, network.EmulateNetworkConditionsByRule, slowly); err != nil {
			t.Fatal(err)
		}
		watchServeReports(ctx, t)
		navigate(ctx, t, to)
		waitServeLoaded(ctx, t, to)
		checkSeenReports(ctx, t, "/table to "+to, old, want)
	}
}

// The latest click wins. The server stops the older page, which would keep the
// next one waiting for minutes.
func TestIntegration_ServeSwapStopsOlderPage(t *testing.T) {
	address := startServeSwap(t, "", "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	openServeReport(ctx, t, address+"/")
	navigate(ctx, t, "/?SLOW=100000")
	time.Sleep(500 * time.Millisecond) // it renders
	navigate(ctx, t, "/?SLOW=100001")
	time.Sleep(200 * time.Millisecond) // it waits for its turn
	navigate(ctx, t, "/sales")
	waitServeLoaded(ctx, t, "/sales")
	if got := evalJS[string](ctx, t, `document.title`); got != "Sales | Dash" {
		t.Errorf("title %q, want the one of the latest click", got)
	}
}

// A report that never gets quiet is shown after 2 s.
func TestIntegration_ServeSwapBusyReport(t *testing.T) {
	address := startServeSwap(t, "", "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	openServeReport(ctx, t, address+"/")
	evalVoid(ctx, t, `(() => {
		let step = 0, start;
		const busy = setInterval(() => {
			const waiting = document.querySelector('.bino-next bn-layout-page');
			if (waiting) {
				start ??= performance.now();
				waiting.style.paddingTop = ++step + 'px';
			} else if (start) {
				window.waited = performance.now() - start;
				clearInterval(busy);
			}
		}, 10);
	})()`)
	navigate(ctx, t, "/sales")
	waitServeLoaded(ctx, t, "/sales")
	waitTrue(ctx, t, `window.waited > 0`)
	// The limit counts from the insert, a bit before the first look here.
	if waited := evalJS[float64](ctx, t, `window.waited`); waited < 1800 || waited > 4000 {
		t.Errorf("the report was shown after %.0f ms, want about 2000", waited)
	}
}

// holdSwapJS stops the clock of the page, so that the next report waits hidden
// until releaseSwapJS.
const (
	holdSwapJS    = `(now => { performance.now = () => now; })(performance.now())`
	releaseSwapJS = `void delete performance.now`
)

// The paper has the size of the report that the reader sees, also after a load
// that did not end.
func TestIntegration_ServeSwapPageSize(t *testing.T) {
	address := startServeSwap(t, "", "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	const paper, screen = "595x842", "768x576"
	size := func(when, want string) {
		t.Helper()
		if got := printedSize(ctx, t); got != want {
			t.Errorf("%s: the paper is %s, want %s", when, got, want)
		}
	}
	openServeReport(ctx, t, address+"/")
	size("first page", paper)
	navigate(ctx, t, "/sales")
	waitServeLoaded(ctx, t, "/sales")
	size("after a change of the route", screen)

	evalVoid(ctx, t, holdSwapJS)
	hidden := func(path string, push bool) {
		t.Helper()
		if push {
			navigate(ctx, t, path)
		} else {
			evalVoid(ctx, t, `history.back()`)
		}
		waitTrue(ctx, t, `!!document.querySelector('.bino-next bn-layout-page')`)
		size("while the next report waits", screen)
		// A change in the old report. The engine takes its paper size away.
		evalVoid(ctx, t, `document.querySelector('bn-context:not(.bino-next)').append(document.createComment(''))`)
		waitTrue(ctx, t, `document.querySelectorAll('style[data-bn-page-size]').length === 1`)
		size("while the next report waits, after a change in the old one", screen)
		if !evalJS[bool](ctx, t, `!!document.querySelector('.bino-next')`) {
			t.Fatal("the next report does not wait any more")
		}
	}
	gone := `document.querySelectorAll('bn-context').length === 1 && !document.querySelector('.bino-next')`
	hidden("/", false)
	evalVoid(ctx, t, `history.forward()`)
	waitTrue(ctx, t, gone)
	size("after a cancel", screen)
	hidden("/", true)
	navigate(ctx, t, "/broken")
	waitTrue(ctx, t, gone+` && !!document.querySelector('.bino-missing-params-banner')`)
	size("after a click that fails", screen)
	evalVoid(ctx, t, releaseSwapJS)
	navigate(ctx, t, "/")
	waitServeLoaded(ctx, t, "/")
	size("after a load that works again", paper)
}

func printedSize(ctx context.Context, t *testing.T) string {
	t.Helper()
	res, err := chromedp.Run(ctx, func(ctx context.Context, target *chromedp.Target) (page.PrintToPDFResult, error) {
		return cdp.Call(ctx, target, page.PrintToPDF, page.PrintToPDFParams{PreferCSSPageSize: new(true)})
	})
	if err != nil {
		t.Fatal(err)
	}
	dims, err := api.PageDims(ctx, bytes.NewReader(res.Data), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(dims) != 1 {
		t.Errorf("%d sheets, want 1", len(dims))
	}
	return fmt.Sprintf("%.0fx%.0f", dims[0].Width, dims[0].Height)
}

// The report that waits is not there for the keyboard.
func TestIntegration_ServeSwapHiddenReportHasNoFocus(t *testing.T) {
	address := startServeSwap(t, "", "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	openServeReport(ctx, t, address+"/")
	const focusIn = `(() => {
		const inside = (el, report) => { for (; el; el = el.parentNode || el.host) if (el === report) return true; return false; };
		const el = ` + deepActive + `;
		const report = [...document.querySelectorAll('bn-context')].find(report => inside(el, report));
		return !report ? '' : report.matches('.bino-next') ? 'hidden' : 'shown';
	})()`
	// tabs counts the reports that get the focus on the way through the page.
	tabs := func() (hidden, shown int) {
		t.Helper()
		for range 20 {
			pressKey(ctx, t, "\t")
			switch evalJS[string](ctx, t, focusIn) {
			case "hidden":
				hidden++
			case "shown":
				shown++
			}
		}
		return hidden, shown
	}
	evalVoid(ctx, t, holdSwapJS)
	navigate(ctx, t, "/?REGION=US")
	waitTrue(ctx, t, `!!document.querySelector('.bino-next')`)
	hidden, shown := tabs()
	if !evalJS[bool](ctx, t, `!!document.querySelector('.bino-next')`) {
		t.Fatal("the next report does not wait any more")
	}
	if hidden > 0 || shown == 0 {
		t.Errorf("Tab went %d times into the hidden report and %d times into the one in view", hidden, shown)
	}
	evalVoid(ctx, t, releaseSwapJS)
	waitServeLoaded(ctx, t, "/?REGION=US")
	if _, shown := tabs(); shown == 0 {
		t.Error("Tab does not reach the new report")
	}
}
