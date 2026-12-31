//go:build integration

package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
)

// servePagedManifests is an app with a report of three pages and one of three
// pages with different formats.
const servePagedManifests = `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: dash}
spec:
  title: Dash
  language: en
  shell: {view: paged}
  routes:
    /:
      artefact: sales
      queryParams: &params
        - {name: REGION, type: select, default: EU, options: {items: [{value: EU}, {value: US}]}}
    /formats: {title: Formats, layoutPages: [tall, months, wide], queryParams: *params}
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: sales}
spec: {title: Sales, filename: sales.pdf, language: en, layoutPages: [months, products, summary]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: months}
spec: {titleBusinessUnit: "Months in ${REGION}", children: [
  {kind: ChartTime, spec: {dataset: months, scenarios: [ac1, pl1], variances: [dac1_pl1_pos], dateInterval: month}}]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: products}
spec: {titleBusinessUnit: "Products in ${REGION}", pageLayout: 1-over-2, children: [
  &bars {kind: ChartStructure, spec: {dataset: products, scenarios: [ac1, pl1], variances: [dac1_pl1_pos, drac1_pl1_pos]}},
  {kind: Table, spec: {dataset: products, scenarios: [ac1, pl1], variances: [dac1_pl1_pos], measureScale: _}}, *bars]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: summary}
spec: {titleBusinessUnit: "Summary of ${REGION}", pageLayout: split-horizontal, children: [*bars, {kind: Text, spec: {value: "The **end**."}}]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: tall}
spec: {titleBusinessUnit: "Tall page of ${REGION}", pageFormat: a4, pageOrientation: portrait, children: [*bars]}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: wide}
spec: {titleBusinessUnit: "Wide page of ${REGION}", pageFormat: a4, pageOrientation: landscape, children: [*bars]}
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
    FROM range(1, 7) t(i) ORDER BY i
`

func startServePaged(t *testing.T, manifests, settings string) string {
	t.Helper()
	workdir := t.TempDir()
	writeFiles(t, workdir, map[string]string{"main.yaml": manifests, "bino.toml": serveToml(t) + settings})
	return startServeCommand(t, workdir)
}

// onNewPage runs the script in every page that the browser opens, before the
// scripts of the page.
func onNewPage(ctx context.Context, t *testing.T, script string) {
	t.Helper()
	if _, err := chromedp.Call(ctx, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{Source: script}); err != nil {
		t.Fatal(err)
	}
}

// viewJS is the choice of a reader in the Live Artefact dash.
func viewJS(view string) string {
	return `localStorage.setItem('bino-serve-view:dash', '` + view + `');`
}

const (
	// holdPagesJS stops the clock of the page when the first page of a report is
	// drawn, so that the other pages wait until releaseSwapJS.
	holdPagesJS = `void new MutationObserver((_, observer) => {
		const report = document.querySelector('bn-context:not(.bino-next, .bino-old)');
		if (!report?.querySelector('.bino-waits') || !report.querySelector('bn-layout-page:not(.bino-waits)')) return;
		observer.disconnect();
		window.isHeld = true;
		` + holdSwapJS + `;
	}).observe(document, {subtree: true, childList: true, attributes: true, attributeFilter: ['class']});`

	pagedReadyJS   = `document.querySelectorAll('bn-context').length === 1 && !!document.querySelector('.bino-paged') && !document.querySelector('.bino-waits')`
	notPrintedJS   = `document.querySelector('.bino-not-printed').textContent`
	missingPagesEN = "2 of 3 pages are missing here. They were not drawn yet. Print again in a moment."
)

// What two prints of one page do not share: the names of fonts and colors count
// through the whole document, and the box of a sheet ends where the last page ends.
var pdfNamesRe, pdfBoxRe = regexp.MustCompile(`/([A-Z]+)\d+\b`), regexp.MustCompile(`^(.* cm\nq\n).* re\n`)

// printedSheets prints the page and returns what is drawn on each sheet, with its
// size.
func printedSheets(ctx context.Context, t *testing.T) []string {
	t.Helper()
	res, err := chromedp.Call(ctx, page.PrintToPDF, page.PrintToPDFParams{PreferCSSPageSize: new(true)})
	if err != nil {
		t.Fatal(err)
	}
	dims, err := api.PageDims(ctx, bytes.NewReader(res.Data), nil)
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := api.ReadContext(ctx, bytes.NewReader(res.Data), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := pdf.EnsurePageCount(); err != nil {
		t.Fatal(err)
	}
	sheets := make([]string, len(dims))
	for i, size := range dims {
		reader, err := pdfcpu.ExtractPageContent(ctx, pdf, i+1)
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		content = pdfBoxRe.ReplaceAll(pdfNamesRe.ReplaceAll(content, []byte("/$1")), []byte("$1"))
		sheets[i] = fmt.Sprintf("%.0fx%.0f\n%s", size.Width, size.Height, content)
	}
	return sheets
}

// checkSheets compares sheets by the numbers they have in want, from 1.
func checkSheets(t *testing.T, what string, got, want []string, numbers ...int) {
	t.Helper()
	found := make([]int, len(got))
	for i, sheet := range got {
		found[i] = slices.Index(want, sheet) + 1
	}
	if !slices.Equal(found, numbers) {
		t.Errorf("%s: the sheets are the pages %v of the fluent view, want %v (0: no page of it)", what, found, numbers)
	}
}

// fluentSheets is the print of the fluent view.
func fluentSheets(ctx context.Context, t *testing.T, address string) []string {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.Navigate(address)); err != nil {
		t.Fatal(err)
	}
	waitTrue(ctx, t, `document.querySelectorAll('bn-context > bn-layout-page').length === 3 && !document.querySelector('.bino-paged')`)
	var sheets []string
	for {
		time.Sleep(300 * time.Millisecond)
		now := printedSheets(ctx, t)
		if slices.Equal(now, sheets) {
			break
		}
		sheets = now
	}
	if len(sheets) != 3 || sheets[0] == sheets[1] || sheets[1] == sheets[2] || sheets[0] == sheets[2] {
		t.Fatalf("the fluent view of %s prints %d sheets, want 3 different ones", address, len(sheets))
	}
	return sheets
}

// The paged view prints the same as the fluent one. Before all pages are drawn it
// prints the ones that are ready, and says how many are missing.
func TestIntegration_ServePagedPrint(t *testing.T) {
	for _, tt := range []struct{ name, path, settings string }{
		{"one format", "/", ""},
		{"different formats", "/formats", ""},
		{"data by url", "/", "[serve.args]\ndata-mode = \"url\"\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			address, path := startServePaged(t, servePagedManifests, tt.settings), tt.path
			fluent, _ := a11yBrowser(t, address+"/", 1300)
			onNewPage(fluent, t, viewJS("fluent"))
			want := fluentSheets(fluent, t, address+path)
			wantUS := fluentSheets(fluent, t, address+path+"?REGION=US")

			ctx, _ := a11yBrowser(t, address+"/", 1300)
			check := func(what, hash string, inView int, want []string) {
				t.Helper()
				waitTrue(ctx, t, `window.isHeld && location.hash === '`+hash+`'`)
				checkText(ctx, t, what+", message on paper", notPrintedJS, missingPagesEN)
				checkSheets(t, what+", early", printedSheets(ctx, t), want, 0, inView)
				evalVoid(ctx, t, `window.isHeld = false; `+releaseSwapJS)
				waitTrue(ctx, t, pagedReadyJS)
				checkText(ctx, t, what+", message on paper", notPrintedJS, "")
				checkSheets(t, what, printedSheets(ctx, t), want, 1, 2, 3)
			}
			if tt.settings == "" { // else the pages get ready together, see TestIntegration_ServePagedPrintLateData
				onNewPage(ctx, t, holdPagesJS)
				reopen(ctx, t, address+path+"#page=2")
				check("first load", "#page=2", 2, want)
			} else {
				reopen(ctx, t, address+path+"#page=2")
				waitTrue(ctx, t, pagedReadyJS)
				checkSheets(t, "first load", printedSheets(ctx, t), want, 1, 2, 3)
			}
			evalVoid(ctx, t, holdPagesJS+pickJS("REGION", "US"))
			check("after a change of a filter", "#page=2", 2, wantUS)

			// A page is laid out again when it comes into view.
			pressKey(ctx, t, kb.End)
			waitTrue(ctx, t, `location.hash === '#page=3'`)
			checkSheets(t, "after a turn", printedSheets(ctx, t), wantUS, 1, 2, 3)
			evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=fluent]').click()`)
			waitTrue(ctx, t, `!document.querySelector('.bino-paged, .bino-waits')`)
			checkSheets(t, "after a change of the view", printedSheets(ctx, t), wantUS, 1, 2, 3)
		})
	}
}

// The layout of the shell does not change what is on paper.
func TestIntegration_ServePagedPrintTopbar(t *testing.T) {
	sidebar, _ := a11yBrowser(t, startServePaged(t, servePagedManifests, "")+"/", 1300)
	onNewPage(sidebar, t, viewJS("fluent"))
	want := fluentSheets(sidebar, t, evalJS[string](sidebar, t, `location.href`))

	address := startServePaged(t, strings.Replace(servePagedManifests, "{view: paged}", `{layout: topbar, view: paged, header: "**Company**", footer: "Questions?"}`, 1), "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	waitTrue(ctx, t, pagedReadyJS+` && `+serveShellJS+`.querySelector('#top').offsetHeight > 0`)
	evalVoid(ctx, t, filterJS("REGION")+`.querySelector('.picker').click()`) // an open menu is not printed
	checkSheets(t, "paged", printedSheets(ctx, t), want, 1, 2, 3)
	evalVoid(ctx, t, viewSwitchJS+`.querySelector('[value=fluent]').click()`)
	waitTrue(ctx, t, `!document.querySelector('.bino-paged, .bino-waits')`)
	checkSheets(t, "fluent", printedSheets(ctx, t), want, 1, 2, 3)
}

// Before the first page is ready the print is one sheet with the message.
func TestIntegration_ServePagedPrintNothingReady(t *testing.T) {
	address := startServePaged(t, servePagedManifests, "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	onNewPage(ctx, t, holdSwapJS)
	reopen(ctx, t, address+"/")
	waitTrue(ctx, t, `document.querySelectorAll('.bino-paged > .bino-waits').length === 3`)
	time.Sleep(500 * time.Millisecond)
	checkText(ctx, t, "message on paper", notPrintedJS, strings.Replace(missingPagesEN, "2", "3", 1))
	if sheets := printedSheets(ctx, t); len(sheets) != 1 {
		t.Errorf("the print has %d sheets, want 1", len(sheets))
	}
}

// Right after a change of a filter the old report still fades out, and no page of
// the new one is ready. The print is one sheet with the message then too.
func TestIntegration_ServePagedPrintWhileOldReportFades(t *testing.T) {
	address := startServePaged(t, servePagedManifests, "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	waitTrue(ctx, t, pagedReadyJS)
	// The old report stays, and the clock stops with the swap, see holdSwapJS.
	evalVoid(ctx, t, `window.setTimeout = (f => (fn, ms, ...rest) => ms === 200 ? 0 : f(fn, ms, ...rest))(window.setTimeout);
		void new MutationObserver((_, observer) => {
			if (!document.querySelector('.bino-old')) return;
			observer.disconnect();
			`+holdSwapJS+`;
		}).observe(document, {subtree: true, childList: true, attributes: true, attributeFilter: ['class']});`+pickJS("REGION", "US"))
	waitTrue(ctx, t, `!!document.querySelector('.bino-old > bn-layout-page:not(.bino-waits)')`)
	checkText(ctx, t, "message on paper", notPrintedJS, strings.Replace(missingPagesEN, "2", "3", 1))
	if sheets := printedSheets(ctx, t); len(sheets) != 1 {
		t.Errorf("the print has %d sheets, want 1", len(sheets))
	}
}

// With the data by url a page is on paper when its data is there, also when the
// first request fails and the engine asks again. The page in view does not wait for
// the data of the others.
func TestIntegration_ServePagedPrintLateData(t *testing.T) {
	address := startServePaged(t, servePagedManifests, "[serve.args]\ndata-mode = \"url\"\n")
	fluent, _ := a11yBrowser(t, address+"/", 1300)
	onNewPage(fluent, t, viewJS("fluent"))
	want, wantUS := fluentSheets(fluent, t, address+"/"), fluentSheets(fluent, t, address+"/?REGION=US")

	// The data of the pages 2 and 3 comes when the test wants it.
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	onNewPage(ctx, t, `window.products = Promise.withResolvers();
		window.fetch = (f => (url, ...rest) => (String(url).includes('products') ? products.promise : Promise.resolve()).then(() => f(url, ...rest)))(window.fetch);`)
	reopen(ctx, t, address+"/")
	waitTrue(ctx, t, serveReportJS+`(document.querySelector('.bino-current')).Texts.includes('Dec')`)
	waitTrue(ctx, t, `!document.querySelector('.bino-paged > :not(.bino-current):empty')`)
	time.Sleep(3 * time.Second) // more than the time in which a page gets quiet
	checkText(ctx, t, "message while the data is on its way", notPrintedJS, strings.Replace(missingPagesEN, "2", "3", 1))
	evalVoid(ctx, t, `products.resolve()`)
	waitTrue(ctx, t, pagedReadyJS)
	checkSheets(t, "data that comes late", printedSheets(ctx, t), want, 1, 2, 3)

	// The first request for each dataset fails, and the second one takes a while.
	evalVoid(ctx, t, `(f => {
		const asked = new Set();
		window.fetch = async (url, ...rest) => {
			if (!String(url).includes('/data/')) return f(url, ...rest);
			if (!asked.has(String(url))) {
				asked.add(String(url));
				return new Response('', {status: 503});
			}
			await new Promise(r => setTimeout(r, 1500));
			return f(url, ...rest);
		};
	})(window.fetch);`+pickJS("REGION", "US"))
	waitTrue(ctx, t, `location.search === '?REGION=US' && `+pagedReadyJS)
	checkSheets(t, "data after an error", printedSheets(ctx, t), wantUS, 1, 2, 3)
}

// Why the paged view hides a page with visibility and its full size: with display
// none the engine draws bars of a wrong length, and they would be on paper.
func TestIntegration_ServePagedEngineNeedsSize(t *testing.T) {
	address := startServePaged(t, servePagedManifests, "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	onNewPage(ctx, t, viewJS("fluent"))
	want := fluentSheets(ctx, t, address+"/")
	for _, tt := range []struct {
		css     string
		isDrawn bool
	}{
		{"position: absolute; visibility: hidden", true},
		{"display: none", false},
	} {
		onNewPage(ctx, t, `addEventListener('DOMContentLoaded', () => {
			document.head.insertAdjacentHTML('beforeend', '<style>@media screen { bn-layout-page:not(:first-of-type) { `+tt.css+` } }</style>');
		});`)
		got := fluentSheets(ctx, t, address+"/")
		if got[0] != want[0] {
			t.Errorf("%s: the page in view is not drawn like before", tt.css)
		}
		if isDrawn := got[1] == want[1] && got[2] == want[2]; isDrawn != tt.isDrawn {
			t.Errorf("%s: the engine draws the hidden pages right: %t, want %t", tt.css, isDrawn, tt.isDrawn)
		}
	}
}
