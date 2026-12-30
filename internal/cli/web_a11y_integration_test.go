//go:build integration

package cli

import (
	"context"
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

// serveParamsPage serves one route with a param of every type and a nav link.
func serveParamsPage(t *testing.T) *httptest.Server {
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
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Routes: map[string]config.LiveRouteSpec{
		"/p": route, "/q": {Title: "Q"},
	}}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	mux.HandleFunc("/p", func(w http.ResponseWriter, r *http.Request) {
		page := serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(`<bn-context><p id="r">p</p></bn-context>`), artefact, "/p", route, "", serve.DatasetOptions{}, time.Time{}, "")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	mux.HandleFunc("/m", func(w http.ResponseWriter, r *http.Request) {
		page := serve.BuildMissingParamsHTML(artefact, "/m", route, "", []string{"s"}, nil, serve.DatasetOptions{}, "")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	return httptest.NewServer(mux)
}

const panelJS = `document.querySelector('bino-serve-shell').shadowRoot.querySelector('bino-control-panel')`

func TestIntegration_ControlPanelLabels(t *testing.T) {
	srv := serveParamsPage(t)
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/p", 1200)
	defer done()
	waitTrue(ctx, t, `!!(`+panelJS+`?.shadowRoot?.querySelector('.param-input'))`)

	got := evalJS[map[string]string](ctx, t, `(() => {
		const root = `+panelJS+`.shadowRoot;
		const out = {};
		for (const l of root.querySelectorAll('label.param-label')) {
			const c = l.control;
			out[l.textContent.replace('*', '').trim()] = c ? c.name + '|' + (c.getAttribute('aria-label') || '') : '';
		}
		const max = root.querySelector('.range-max');
		out['r_max'] = max.name + '|' + max.getAttribute('aria-label');
		out['open_max'] = root.querySelector('[name=open_max]').getAttribute('aria-label') + '|' + root.querySelector('[name=open_max]').min;
		out['lr_max'] = root.querySelector('[name=lr_max]').getAttribute('aria-label');
		out['s.required'] = root.getElementById('param-s').getAttribute('aria-required');
		out['s.desc'] = root.getElementById('param-s').getAttribute('aria-describedby');
		return out;
	})()`)
	want := map[string]string{
		"s": "s|", "n": "n|", "r": "r|r minimum", "sel": "sel|", "d": "d|", "dt": "dt|",
		"Price in EUR": "lr|Price in EUR minimum", "lr_max": "Price in EUR maximum",
		"Open end": "open|Open end minimum", "open_max": "Open end maximum|3",
		"r_max": "r_max|r maximum", "s.required": "true", "s.desc": "param-s-desc",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q, want %q", k, got[k], v)
		}
	}

	// Apply with the required field empty: the input is marked invalid and
	// points at a visible error text; typing clears it again. A re-render in
	// between (setLoading) must keep border, ARIA and text in step.
	evalVoid(ctx, t, panelJS+`.shadowRoot.querySelector('.apply-btn').click()`)
	checkParamError(ctx, t, "after apply with empty required param", true, false)
	rerenderPanel(ctx, t)
	checkParamError(ctx, t, "after apply and a re-render", true, false)
	typeParam(ctx, t)
	checkParamError(ctx, t, "after typing a value", false, false)
	rerenderPanel(ctx, t)
	checkParamError(ctx, t, "after typing and a re-render", false, false)
}

// A param the server reports as missing starts in the error state, with the
// group highlighted, and leaves it once the user types.
func TestIntegration_ControlPanelServerMissing(t *testing.T) {
	srv := serveParamsPage(t)
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/m", 1200)
	defer done()
	waitTrue(ctx, t, `!!(`+panelJS+`?.shadowRoot?.querySelector('.param-input'))`)

	checkParamError(ctx, t, "server missing", true, true)
	rerenderPanel(ctx, t)
	checkParamError(ctx, t, "server missing after a re-render", true, true)
	typeParam(ctx, t)
	checkParamError(ctx, t, "server missing after typing", false, false)
	rerenderPanel(ctx, t)
	checkParamError(ctx, t, "server missing after typing and a re-render", false, false)
}

func rerenderPanel(ctx context.Context, t *testing.T) {
	t.Helper()
	evalVoid(ctx, t, `(async () => {
		const p = `+panelJS+`;
		p.setLoading(true); await p.updateComplete;
		p.setLoading(false); await p.updateComplete;
	})()`)
}

func typeParam(ctx context.Context, t *testing.T) {
	t.Helper()
	evalVoid(ctx, t, `(async () => {
		const p = `+panelJS+`;
		const s = p.shadowRoot.getElementById('param-s');
		s.value = 'v';
		s.dispatchEvent(new Event('input', {bubbles: true, composed: true}));
		await p.updateComplete;
	})()`)
}

// checkParamError asserts the error state of the required param s in every
// place it shows: border, group highlight, ARIA and error text.
func checkParamError(ctx context.Context, t *testing.T, step string, invalid, group bool) {
	t.Helper()
	evalVoid(ctx, t, panelJS+`.updateComplete`)
	got := evalJS[map[string]string](ctx, t, `(() => {
		const root = `+panelJS+`.shadowRoot;
		const s = root.getElementById('param-s');
		const err = root.getElementById('param-s-error');
		return {border: String(s.classList.contains('invalid')),
			group: String(s.closest('.param-group').classList.contains('missing')),
			invalid: s.getAttribute('aria-invalid'), desc: s.getAttribute('aria-describedby'),
			shown: String(!err.hidden && err.textContent.trim() !== '')};
	})()`)
	want := map[string]string{"border": "false", "group": "false", "invalid": "false", "desc": "param-s-desc", "shown": "false"}
	if invalid {
		want = map[string]string{"border": "true", "group": "false", "invalid": "true", "desc": "param-s-desc param-s-error", "shown": "true"}
	}
	if group {
		want["group"] = "true"
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %s = %q, want %q", step, k, got[k], v)
		}
	}
}

func TestIntegration_ClosedPanelNotFocusable(t *testing.T) {
	srv := serveParamsPage(t)
	defer srv.Close()

	for _, width := range []int64{700, 1200} {
		ctx, done := a11yBrowser(t, srv.URL+"/p", width)
		waitTrue(ctx, t, `!!(`+panelJS+`?.shadowRoot?.querySelector('.param-input'))`)
		if width > 1024 {
			// Pinned mode starts open; close it with the shell's toggle.
			evalVoid(ctx, t, `document.querySelector('bino-serve-shell').shadowRoot.getElementById('sidebar-toggle').click()`)
		}
		waitTrue(ctx, t, panelJS+`.inert === true`)

		reachedToggle := false
		for i := 0; i < 15; i++ {
			pressKey(ctx, t, kb.Tab)
			inPanel := evalJS[bool](ctx, t, `(() => { const el = `+deepActive+`; return !!el && `+panelJS+`.shadowRoot.contains(el); })()`)
			if inPanel {
				t.Fatalf("width %d: Tab %d focused an element in the closed panel", width, i+1)
			}
			if evalJS[string](ctx, t, `(() => { const el = `+deepActive+`; return el ? el.id : ''; })()`) == "sidebar-toggle" {
				reachedToggle = true
			}
		}
		if !reachedToggle {
			t.Fatalf("width %d: Tab never reached the sidebar toggle, so focus did not move", width)
		}

		// Opening by the toggle removes inert and moves focus into the panel.
		evalVoid(ctx, t, `document.querySelector('bino-serve-shell').shadowRoot.getElementById('sidebar-toggle').click()`)
		waitTrue(ctx, t, panelJS+`.inert === false`)
		if width < 1024 {
			waitTrue(ctx, t, `(() => { const el = `+deepActive+`; return !!el && `+panelJS+`.shadowRoot.contains(el); })()`)
		}
		done()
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
