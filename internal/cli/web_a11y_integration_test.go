//go:build integration

package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"bino.bi/bino/internal/chrome"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// deepActive finds the focused element through open shadow roots.
const deepActive = `(() => {
	let el = document.activeElement;
	while (el && el.shadowRoot && el.shadowRoot.activeElement) el = el.shadowRoot.activeElement;
	return el;
})()`

func a11yBrowser(t *testing.T, url string, width int64) (context.Context, func()) {
	t.Helper()
	mgr, err := chrome.NewManager()
	if err != nil {
		t.Fatalf("chrome manager: %v", err)
	}
	chromePath, err := mgr.ResolveExecPath()
	if err != nil {
		t.Fatalf("chrome-headless-shell not installed: %v", err)
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chromePath), chromedp.Flag("no-sandbox", true))
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx)
	ctx, timeout := context.WithTimeout(ctx, 2*time.Minute)
	done := func() { timeout(); cancel(); allocCancel() }
	t.Cleanup(done)
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(width, 800), chromedp.Navigate(url)); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	return ctx, done
}

func waitTrue(ctx context.Context, t *testing.T, expr string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](expr))
		if err == nil && ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s (err %v)", expr, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func evalJS[T any](ctx context.Context, t *testing.T, expr string) T {
	t.Helper()
	v, err := chromedp.Run(ctx, chromedp.Evaluate[T](expr))
	if err != nil {
		t.Fatalf("evaluate %s: %v", expr, err)
	}
	return v
}

func evalVoid(ctx context.Context, t *testing.T, expr string) {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.Evaluate[chromedp.Void](expr, chromedp.EvalAwaitPromise)); err != nil {
		t.Fatalf("evaluate %s: %v", expr, err)
	}
}

func pressKey(ctx context.Context, t *testing.T, key string) {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.KeyEvent(key)); err != nil {
		t.Fatalf("key %q: %v", key, err)
	}
}

func f64(v float64) *float64 { return &v }

// serveParamsPage serves one route with a param of every type and a group of the menu.
func serveParamsPage(t *testing.T, layout string) *httptest.Server {
	t.Helper()
	def := "x"
	route := config.LiveRouteSpec{Title: "P", QueryParams: []config.LiveQueryParamSpec{
		{Name: "s", Description: "Some text"},
		{Name: "n", Type: "number", Default: &def},
		{Name: "r", Type: "number_range", Options: &config.LiveQueryParamOptions{Min: f64(0), Max: f64(10)}},
		{Name: "sel", Type: "select", Optional: true, Options: &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "a"}}}},
		{Name: "d", Type: "date", Optional: true},
		{Name: "dt", Type: "date_time", Optional: true},
		{Name: "lr", Label: "Price in EUR", Type: "number_range", Optional: true, Options: &config.LiveQueryParamOptions{Min: f64(0), Max: f64(10)}},
		{Name: "open", Label: "Open end", Type: "number_range", Optional: true, Options: &config.LiveQueryParamOptions{Min: f64(3)}},
	}}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Shell: config.ShellSpec{Layout: layout}, Routes: map[string]config.LiveRouteSpec{
		"/p": route, "/q": {Title: "Q", Group: "More"},
	}}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	mux.HandleFunc("/p", func(w http.ResponseWriter, r *http.Request) {
		page := serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(`<bn-context><p id="r">p</p></bn-context>`), artefact, "/p", route, r.URL.RawQuery, nil, serve.DatasetOptions{}, time.Time{}, "")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	mux.HandleFunc("/m", func(w http.ResponseWriter, r *http.Request) {
		page := serve.BuildMissingParamsHTML(artefact, "/m", route, "", nil, []string{"s"}, nil, serve.DatasetOptions{}, "")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	return httptest.NewServer(mux)
}

func TestIntegration_ServeFiltersLabels(t *testing.T) { eachLayout(t, testServeFiltersLabels) }

func testServeFiltersLabels(t *testing.T, layout string) {
	srv := serveParamsPage(t, layout)
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/p?s=x", 1200)
	defer done()
	waitTrue(ctx, t, serveStartedJS)

	got := evalJS[map[string]string](ctx, t, `(() => {
		const out = {};
		const nameOf = input => input.name + '|' + (input.getAttribute('aria-label') || '');
		for (const filter of `+allFiltersJS+`) {
			const root = filter.shadowRoot, label = root.querySelector('label'), group = root.querySelector('[role=group]');
			if (group) out[root.getElementById(group.getAttribute('aria-labelledby')).textContent] = 'group';
			else out[label.textContent.replace('*', '').trim()] = label.control ? nameOf(label.control) : '';
			const max = root.querySelector('[name$=_max]');
			if (max) out[max.name] = nameOf(max) + '|' + max.min;
		}
		const s = `+controlJS("s")+`;
		out['s.required'] = s.getAttribute('aria-required');
		out['s.desc'] = s.getAttribute('aria-describedby');
		return out;
	})()`)
	want := map[string]string{
		"s": "s|", "n": "n|", "r": "r|r minimum", "sel": "group", "d": "d|", "dt": "dt|",
		"Price in EUR": "lr|Price in EUR minimum", "lr_max": "lr_max|Price in EUR maximum|0",
		"Open end": "open|Open end minimum", "open_max": "open_max|Open end maximum|3",
		"r_max": "r_max|r maximum|0", "s.required": "true", "s.desc": "param-s-desc",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q, want %q", k, got[k], v)
		}
	}

	// Without a value the page has no report, so it waits: the input is marked
	// invalid and points at a visible error text; typing clears it again. A
	// re-render in between must keep border, ARIA and text in step.
	openRowMenu(ctx, t, layout, "s")
	evalVoid(ctx, t, typeJS("s", "")+sendJS("s"))
	checkParamError(ctx, t, "after the required value is removed", true)
	evalVoid(ctx, t, redrawJS)
	checkParamError(ctx, t, "after the value is removed and a re-render", true)
	evalVoid(ctx, t, typeJS("s", "v"))
	checkParamError(ctx, t, "after typing a value", false)
	evalVoid(ctx, t, redrawJS)
	checkParamError(ctx, t, "after typing and a re-render", false)
}

// A param the server reports as missing starts in the error state, and leaves it
// once the user types.
func TestIntegration_ServeFiltersServerMissing(t *testing.T) {
	eachLayout(t, testServeFiltersServerMissing)
}

func testServeFiltersServerMissing(t *testing.T, layout string) {
	srv := serveParamsPage(t, layout)
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/m", 1200)
	defer done()
	waitTrue(ctx, t, serveStartedJS)

	openRowMenu(ctx, t, layout, "s")
	checkParamError(ctx, t, "server missing", true)
	evalVoid(ctx, t, redrawJS)
	checkParamError(ctx, t, "server missing after a re-render", true)
	evalVoid(ctx, t, typeJS("s", "v"))
	checkParamError(ctx, t, "server missing after typing", false)
	evalVoid(ctx, t, redrawJS)
	checkParamError(ctx, t, "server missing after typing and a re-render", false)
}

// openRowMenu opens the filter, which is behind a button in topbar and in stage.
func openRowMenu(ctx context.Context, t *testing.T, layout, name string) {
	t.Helper()
	if layout == "topbar" {
		evalVoid(ctx, t, filterJS(name)+`.querySelector('.picker').click()`)
		waitTrue(ctx, t, deepActive+` === `+controlJS(name))
	} else if layout == "stage" {
		openDock(ctx, t, dockFiltersJS)
		evalVoid(ctx, t, controlJS(name)+`.focus()`)
	}
}

// checkParamError asserts the error state of the required param s in every
// place it shows: border, ARIA and error text.
func checkParamError(ctx context.Context, t *testing.T, step string, invalid bool) {
	t.Helper()
	evalVoid(ctx, t, redrawJS)
	got := evalJS[map[string]string](ctx, t, `(() => {
		const s = `+controlJS("s")+`, border = field => getComputedStyle(field).borderTopColor;
		return {border: String(border(s) !== border(`+controlJS("d")+`)),
			invalid: s.getAttribute('aria-invalid'), desc: s.getAttribute('aria-describedby'),
			shown: String(!!`+filterJS("s")+`.getElementById('param-s-error')?.offsetHeight)};
	})()`)
	want := map[string]string{"border": "false", "invalid": "false", "desc": "param-s-desc", "shown": "false"}
	if invalid {
		want = map[string]string{"border": "true", "invalid": "true", "desc": "param-s-desc param-s-error", "shown": "true"}
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %s = %q, want %q", step, k, got[k], v)
		}
	}
}

// What is folded away, in the closed sheet or in a closed menu cannot get the focus.
func TestIntegration_ServeClosedPartsNotFocusable(t *testing.T) {
	sheet, menu := serveShellJS+`.querySelector('#open-sheet')`, filterJS("s")+`.querySelector('.picker')`
	dock := dockMenuJS + `.querySelector('button')`
	for _, tt := range []struct {
		layout               string
		width                int64
		part, button, closed string
	}{
		{"sidebar", 700, "#side", sheet, serveShellJS + `.querySelector('#side').inert`},
		{"topbar", 700, "#side", sheet, serveShellJS + `.querySelector('#side').inert`},
		{"stage", 700, "#side", sheet, serveShellJS + `.querySelector('#side').inert`},
		{"stage", 1200, ".menu", dock, dock + `.ariaExpanded === 'false'`},
		{"sidebar", 1200, "bino-filters", serveShellJS + `.querySelector('#fold')`, filtersJS + `.offsetHeight === 0`},
		{"topbar", 1200, "bino-popup > .popup, bino-popup > .links", menu, menu + `.ariaExpanded === 'false'`},
	} {
		t.Run(fmt.Sprintf("%s %d", tt.layout, tt.width), func(t *testing.T) {
			srv := serveParamsPage(t, tt.layout)
			defer srv.Close()
			ctx, done := a11yBrowser(t, srv.URL+"/p?s=x", tt.width)
			defer done()
			waitTrue(ctx, t, serveStartedJS)
			click := tt.button + `.click()`
			isFold := tt.part == "bino-filters"
			if isFold {
				evalVoid(ctx, t, click) // it starts open
			}
			waitTrue(ctx, t, tt.closed)

			inPart := `(() => { for (let el = ` + deepActive + `; el; el = el.parentNode || el.host) if (el.matches?.('` + tt.part + `')) return true; return false; })()`
			reachedButton := false
			for i := 0; i < 15; i++ {
				pressKey(ctx, t, kb.Tab)
				if evalJS[bool](ctx, t, inPart) {
					t.Fatalf("Tab %d focused an element in the closed %s", i+1, tt.part)
				}
				reachedButton = reachedButton || evalJS[bool](ctx, t, deepActive+` === `+tt.button)
			}
			if !reachedButton {
				t.Fatal("Tab never reached the button, so focus did not move")
			}

			// The button opens the part again. The sheet and the menu also take the focus.
			evalVoid(ctx, t, click)
			waitTrue(ctx, t, `!(`+tt.closed+`)`)
			if !isFold {
				waitTrue(ctx, t, inPart)
			}
		})
	}
}

// pdfPage hosts the PDF dialog and a trigger button inside a shadow root,
// like the preview toolbar. The build request fails, which is fine here.
const pdfPage = `<!DOCTYPE html><html><head><meta charset="utf-8">
<link rel="stylesheet" href="/__bino/shared/tokens.css">
<script type="module" src="/__bino/static/preview.js"></script>
<script>
customElements.define('test-trigger', class extends HTMLElement {
	connectedCallback() {
		const root = this.attachShadow({mode: 'open'});
		root.innerHTML = '<button id="pdf">PDF</button>';
		root.getElementById('pdf').addEventListener('click', () => document.dispatchEvent(
			new CustomEvent('bino-open-pdf', {detail: {name: 'r', kind: 'ReportArtefact'}})));
	}
});
</script></head><body>
<a href="#" id="behind">behind</a>
<test-trigger></test-trigger>
<bino-pdf-modal></bino-pdf-modal>
</body></html>`

func TestIntegration_PDFDialogFocus(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pdfPage))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/", 1200)
	defer done()
	waitTrue(ctx, t, `!!customElements.get('bino-pdf-modal')`)

	const modal = `document.querySelector('bino-pdf-modal').shadowRoot`
	const trigger = `document.querySelector('test-trigger').shadowRoot.getElementById('pdf')`
	inDialog := `(() => { const el = ` + deepActive + `; return !!el && !!` + modal + `.querySelector('dialog')?.contains(el); })()`

	for _, closeBy := range []string{"escape", "button", "backdrop"} {
		evalVoid(ctx, t, trigger+`.focus()`)
		pressKey(ctx, t, kb.Enter)
		waitTrue(ctx, t, `!!`+modal+`.querySelector('dialog[open]')`)

		d := evalJS[map[string]string](ctx, t, `(() => {
			const d = `+modal+`.querySelector('dialog');
			return {label: d.getAttribute('aria-labelledby'), title: `+modal+`.getElementById(d.getAttribute('aria-labelledby'))?.textContent || ''};
		})()`)
		if !strings.HasPrefix(d["title"], "PDF preview") {
			t.Errorf("dialog title %v", d)
		}
		if !evalJS[bool](ctx, t, inDialog) {
			t.Fatalf("focus not in the dialog after open")
		}
		for i := 0; i < 6; i++ {
			pressKey(ctx, t, kb.Tab)
			// Past the last control a modal dialog hands focus to the browser
			// (activeElement is body), never to the page behind it.
			if !evalJS[bool](ctx, t, `(() => { const el = `+deepActive+`; return !el || el === document.body; })()`) && !evalJS[bool](ctx, t, inDialog) {
				el := evalJS[string](ctx, t, `(() => { const el = `+deepActive+`; return el ? el.id || el.tagName : ''; })()`)
				t.Fatalf("Tab %d left the dialog for %s", i+1, el)
			}
		}

		switch closeBy {
		case "escape":
			pressKey(ctx, t, kb.Escape)
		case "button":
			evalVoid(ctx, t, modal+`.querySelector('.close-btn').click()`)
		case "backdrop":
			// A click inside the dialog must not close it; one on the backdrop must.
			if err := chromedp.Do(ctx, chromedp.MouseClickXY(600, 400)); err != nil {
				t.Fatal(err)
			}
			if !evalJS[bool](ctx, t, `!!`+modal+`.querySelector('dialog[open]')`) {
				t.Fatal("click inside the dialog closed it")
			}
			if err := chromedp.Do(ctx, chromedp.MouseClickXY(10, 790)); err != nil {
				t.Fatal(err)
			}
		}
		waitTrue(ctx, t, `!`+modal+`.querySelector('dialog')`)
		waitTrue(ctx, t, `(() => { const el = `+deepActive+`; return el === `+trigger+`; })()`)
	}

	// Reopen before the queued close event of the old dialog fires: the new
	// dialog must stay open.
	evalVoid(ctx, t, `(async () => {
		const m = document.querySelector('bino-pdf-modal');
		document.dispatchEvent(new CustomEvent('bino-open-pdf', {detail: {name: 'r', kind: 'ReportArtefact'}}));
		await m.updateComplete;
		m.shadowRoot.querySelector('.close-btn').click();
		await m.updateComplete;
		document.dispatchEvent(new CustomEvent('bino-open-pdf', {detail: {name: 'r', kind: 'ReportArtefact'}}));
		await m.updateComplete;
		await new Promise(r => setTimeout(r, 100));
	})()`)
	if !evalJS[bool](ctx, t, `!!`+modal+`.querySelector('dialog[open]')`) {
		t.Error("a late close event closed the reopened dialog")
	}
}
