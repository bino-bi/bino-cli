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
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(width, 800), chromedp.Navigate(url)); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	return ctx, func() { timeout(); cancel(); allocCancel() }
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
	if err := chromedp.Do(ctx, chromedp.Evaluate[chromedp.Void](expr)); err != nil {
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
	}}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Routes: map[string]config.LiveRouteSpec{
		"/p": route, "/q": {Title: "Q"},
	}}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	mux.HandleFunc("/p", func(w http.ResponseWriter, r *http.Request) {
		page := serve.BuildHTML(r.Context(), serve.WithStyles(shellFrame("P")), []byte(`<bn-context><p id="r">p</p></bn-context>`), artefact, "/p", route, "", "", nil, nil)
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
		out['s.required'] = root.getElementById('param-s').getAttribute('aria-required');
		out['s.desc'] = root.getElementById('param-s').getAttribute('aria-describedby');
		return out;
	})()`)
	want := map[string]string{
		"s": "s|", "n": "n|", "r": "r|r minimum", "sel": "sel|", "d": "d|", "dt": "dt|",
		"r_max": "r_max|r maximum", "s.required": "true", "s.desc": "param-s-desc",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q, want %q", k, got[k], v)
		}
	}

	// Apply with the required field empty: the input is marked invalid and
	// points at a visible error text; typing clears it again.
	evalVoid(ctx, t, panelJS+`.shadowRoot.querySelector('.apply-btn').click()`)
	state := evalJS[map[string]string](ctx, t, `(() => {
		const root = `+panelJS+`.shadowRoot;
		const s = root.getElementById('param-s');
		const err = root.getElementById('param-s-error');
		return {invalid: s.getAttribute('aria-invalid'), desc: s.getAttribute('aria-describedby'),
			hidden: String(err.hidden), text: err.textContent.trim()};
	})()`)
	if state["invalid"] != "true" || state["desc"] != "param-s-desc param-s-error" || state["hidden"] != "false" || state["text"] == "" {
		t.Errorf("after apply with empty required param: %v", state)
	}
	evalVoid(ctx, t, `(() => {
		const s = `+panelJS+`.shadowRoot.getElementById('param-s');
		s.value = 'v';
		s.dispatchEvent(new Event('input', {bubbles: true, composed: true}));
	})()`)
	state = evalJS[map[string]string](ctx, t, `(() => {
		const root = `+panelJS+`.shadowRoot;
		const s = root.getElementById('param-s');
		return {invalid: s.getAttribute('aria-invalid'), desc: s.getAttribute('aria-describedby'),
			hidden: String(root.getElementById('param-s-error').hidden)};
	})()`)
	if state["invalid"] != "false" || state["desc"] != "param-s-desc" || state["hidden"] != "true" {
		t.Errorf("after typing a value: %v", state)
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

		for i := 0; i < 15; i++ {
			pressKey(ctx, t, kb.Tab)
			inPanel := evalJS[bool](ctx, t, `(() => { const el = `+deepActive+`; return !!el && `+panelJS+`.shadowRoot.contains(el); })()`)
			if inPanel {
				t.Fatalf("width %d: Tab %d focused an element in the closed panel", width, i+1)
			}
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

	for _, closeBy := range []string{"escape", "button"} {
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
			el := evalJS[string](ctx, t, `(() => { const el = `+deepActive+`; return el ? el.id || el.tagName : ''; })()`)
			if el == "behind" || el == "pdf" {
				t.Fatalf("Tab %d left the dialog for %s", i+1, el)
			}
		}

		if closeBy == "escape" {
			pressKey(ctx, t, kb.Escape)
		} else {
			evalVoid(ctx, t, modal+`.querySelector('.close-btn').click()`)
		}
		waitTrue(ctx, t, `!`+modal+`.querySelector('dialog')`)
		waitTrue(ctx, t, `(() => { const el = `+deepActive+`; return el === `+trigger+`; })()`)
	}
}
