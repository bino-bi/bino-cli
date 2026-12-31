//go:build integration

package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"bino.bi/bino/internal/chrome"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

const shellText = "München – 42 €"

// shellFrame is a report page with a stand-in for the engine's bn-context.
func shellFrame() []byte {
	return []byte(`<!DOCTYPE html><html><head><meta charset="UTF-8">
<script>customElements.define('bn-context', class extends HTMLElement {});</script>
</head><body><bn-context></bn-context></body></html>`)
}

// shellReadAt is when the data of a page was read. /c has no data, like the
// parameter form.
var shellReadAt = map[string]time.Time{
	"/a": time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC),
	"/b": time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC),
}

// serveShell serves /a, /b, /c and /ü through the real serve shell. Delays and
// failures per path are set through the returned controls.
func serveShell(t *testing.T, layout string) (ctx context.Context, slow, fail *atomic.Value, done func()) {
	t.Helper()
	mgr, err := chrome.NewManager()
	if err != nil {
		t.Fatalf("chrome manager: %v", err)
	}
	chromePath, err := mgr.ResolveExecPath()
	if err != nil {
		t.Fatalf("chrome-headless-shell not installed: %v", err)
	}

	slow, fail = &atomic.Value{}, &atomic.Value{}
	slow.Store("")
	fail.Store("")
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Title: "App", Shell: config.ShellSpec{Layout: layout}, Routes: map[string]config.LiveRouteSpec{
		"/a": {Title: "A"}, "/b": {Title: "B"}, "/c": {Title: "C"}, "/ü": {Title: "Ü"},
	}}}

	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	for _, p := range []string{"/a", "/b", "/c", "/ü"} {
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Requested-With") != "" {
				if slow.Load() == p {
					time.Sleep(time.Second)
				}
				if fail.Load() == p {
					http.Error(w, "boom", http.StatusInternalServerError)
					return
				}
			}
			name := p[1:]
			contextHTML := fmt.Sprintf(`<bn-context><p id="r">%s %s</p></bn-context>`, name, shellText)
			page := serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(contextHTML), artefact, p, artefact.Spec.Routes[p], "", nil, serve.DatasetOptions{}, shellReadAt[p], "")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
		})
	}
	srv := httptest.NewServer(mux)

	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chromePath), chromedp.Flag("no-sandbox", true))
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx)
	ctx, timeout := context.WithTimeout(ctx, 2*time.Minute)
	if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+"/a")); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	return ctx, slow, fail, func() { timeout(); cancel(); allocCancel(); srv.Close() }
}

type shellState struct {
	Path, Title, Report, Error, ReadAt string
}

func readShell(ctx context.Context, t *testing.T) shellState {
	t.Helper()
	s, err := chromedp.Run(ctx, chromedp.Evaluate[shellState](`({
		Path: location.pathname,
		Title: document.title,
		Report: document.querySelector('#r')?.textContent || '',
		Error: document.querySelector('.bino-missing-params-banner')?.textContent || '',
		ReadAt: document.querySelector('bino-serve-shell')?.shadowRoot?.querySelector('#read-at')?.textContent.trim() || '',
	})`))
	if err != nil {
		t.Fatalf("read shell: %v", err)
	}
	return s
}

func waitShell(ctx context.Context, t *testing.T, ok func(shellState) bool) shellState {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		s := readShell(ctx, t)
		if ok(s) {
			return s
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout, shell state %+v", s)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func navigate(ctx context.Context, t *testing.T, path string) {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.Evaluate[chromedp.Void](`document.querySelector('bino-serve-shell')._navigateTo('`+path+`')`)); err != nil {
		t.Fatal(err)
	}
}

func TestIntegration_ServeShellNonASCII(t *testing.T) {
	ctx, _, _, done := serveShell(t, "")
	defer done()

	waitShell(ctx, t, func(s shellState) bool { return s.Report == "a "+shellText })
	navigate(ctx, t, "/b")
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/b" && s.Report == "b "+shellText })
}

// The list of the Back button shows the title of each entry.
func TestIntegration_ServeShellTitles(t *testing.T) {
	ctx, _, _, done := serveShell(t, "")
	defer done()
	waitShell(ctx, t, func(s shellState) bool { return s.Report != "" && s.Title == "A | App" })
	navigate(ctx, t, "/b")
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/b" && s.Title == "B | App" })
	history, err := chromedp.Run(ctx, chromedp.NavigationEntries())
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, entry := range history.Entries {
		titles = append(titles, entry.Title)
	}
	if want := []string{"", "A | App", "B | App"}; !slices.Equal(titles, want) {
		t.Errorf("titles in the history = %q, want %q", titles, want)
	}
	evalVoid(ctx, t, `history.back()`)
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/a" && s.Title == "A | App" })
}

// The shell shows when the data of the report was read, as long as the report
// is there.
func TestIntegration_ServeShellReadAt(t *testing.T) { eachLayout(t, testServeShellReadAt) }

func testServeShellReadAt(t *testing.T, layout string) {
	ctx, _, fail, done := serveShell(t, layout)
	defer done()
	readAt := func(day string) func(shellState) bool {
		return func(s shellState) bool { return strings.HasPrefix(s.ReadAt, "Data read on "+day+", ") }
	}
	waitShell(ctx, t, readAt("2 Jan 2026"))
	navigate(ctx, t, "/c")
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/c" && s.ReadAt == "" })
	navigate(ctx, t, "/b")
	waitShell(ctx, t, readAt("4 Mar 2026"))

	fail.Store("/c")
	navigate(ctx, t, "/c")
	waitShell(ctx, t, func(s shellState) bool { return s.Error != "" && readAt("4 Mar 2026")(s) })
}

func TestIntegration_ServeShellLatestNavigationWins(t *testing.T) {
	ctx, slow, _, done := serveShell(t, "")
	defer done()
	waitShell(ctx, t, func(s shellState) bool { return s.Report != "" })

	// /b answers after /c, although it was asked first.
	slow.Store("/b")
	navigate(ctx, t, "/b")
	navigate(ctx, t, "/c")
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/c" })
	time.Sleep(1500 * time.Millisecond)
	s := readShell(ctx, t)
	if s.Path != "/c" || s.Title != "C | App" || s.Report != "c "+shellText {
		t.Errorf("after a late older response: %+v, want path, title and report of /c", s)
	}
}

func TestIntegration_ServeShellFailedNavigationKeepsURL(t *testing.T) {
	ctx, _, fail, done := serveShell(t, "")
	defer done()
	waitShell(ctx, t, func(s shellState) bool { return s.Report != "" })

	fail.Store("/b")
	navigate(ctx, t, "/b")
	s := waitShell(ctx, t, func(s shellState) bool { return s.Error != "" })
	if s.Path != "/a" || s.Report != "a "+shellText {
		t.Errorf("after a failed navigation: %+v, want /a still showing report a", s)
	}
}

// A failed Back leaves the page that is there. The address and the place in the
// history go back to it.
func TestIntegration_ServeShellFailedBackKeepsPage(t *testing.T) {
	ctx, _, fail, done := serveShell(t, "")
	defer done()
	waitShell(ctx, t, func(s shellState) bool { return s.Report != "" })

	navigate(ctx, t, "/b")
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/b" && s.Report == "b "+shellText })
	fail.Store("/a")
	for range 2 {
		evalVoid(ctx, t, `document.querySelector('.bino-missing-params-banner')?.remove(); history.back()`)
		waitShell(ctx, t, func(s shellState) bool { return s.Error != "" })
		s := waitShell(ctx, t, func(s shellState) bool { return s.Path == "/b" })
		if s.Title != "B | App" || s.Report != "b "+shellText || !strings.HasPrefix(s.ReadAt, "Data read on 4 Mar 2026") {
			t.Errorf("after a failed back: %+v, want the page /b", s)
		}
	}
	if n := evalJS[int](ctx, t, `document.querySelectorAll('.bino-missing-params-banner').length`); n != 1 {
		t.Errorf("%d messages, want 1", n)
	}

	fail.Store("")
	evalVoid(ctx, t, `history.back()`)
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/a" && s.Report == "a "+shellText && s.Error == "" })
	evalVoid(ctx, t, `history.forward()`)
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/b" && s.Report == "b "+shellText })
}

// A failed Back also keeps the history in a browser without the Navigation API.
func TestIntegration_ServeShellFailedBackOldBrowser(t *testing.T) {
	ctx, _, fail, done := serveShell(t, "")
	defer done()
	shows := func(name string) {
		t.Helper()
		waitShell(ctx, t, func(s shellState) bool { return s.Path == "/"+name && s.Report == name+" "+shellText })
	}
	shows("a")
	evalVoid(ctx, t, `void Object.defineProperty(window, 'navigation', {value: undefined})`)
	navigate(ctx, t, "/b")
	shows("b")
	navigate(ctx, t, "/c")
	shows("c")
	fail.Store("/b")
	evalVoid(ctx, t, `history.back()`)
	waitShell(ctx, t, func(s shellState) bool { return s.Error != "" })
	shows("c")
	fail.Store("")
	for _, step := range []struct{ do, name string }{{"back", "b"}, {"back", "a"}, {"forward", "b"}, {"forward", "c"}} {
		evalVoid(ctx, t, `history.`+step.do+`()`)
		shows(step.name)
	}
}

// A click that fails while Back loads leaves the page that is there too.
func TestIntegration_ServeShellFailedClickAfterBack(t *testing.T) {
	ctx, slow, fail, done := serveShell(t, "")
	defer done()
	waitShell(ctx, t, func(s shellState) bool { return s.Report != "" })

	navigate(ctx, t, "/b")
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/b" && s.Report == "b "+shellText })
	slow.Store("/a")
	fail.Store("/c")
	if err := chromedp.Do(ctx, chromedp.Evaluate[chromedp.Void](`history.back()`)); err != nil {
		t.Fatal(err)
	}
	waitShell(ctx, t, func(s shellState) bool { return s.Path == "/a" })
	navigate(ctx, t, "/c")
	time.Sleep(1500 * time.Millisecond)
	s := readShell(ctx, t)
	if s.Path != "/b" || s.Report != "b "+shellText || s.Error == "" {
		t.Errorf("after a failed click during back: %+v, want the page /b with an error", s)
	}
}

// A link to a #place adds an entry to the history that the shell did not make.
func TestIntegration_ServeShellBackToHash(t *testing.T) {
	ctx, _, fail, done := serveShell(t, "")
	defer done()
	shows := func(name, hash string) {
		t.Helper()
		waitShell(ctx, t, func(s shellState) bool {
			return s.Path == "/"+name && s.Report == name+" "+shellText && s.Title == strings.ToUpper(name)+" | App"
		})
		waitTrue(ctx, t, `location.hash === '`+hash+`' && `+activeJS+` === '`+strings.ToUpper(name)+`'`)
	}
	loads := func() int {
		t.Helper()
		return evalJS[int](ctx, t, `performance.getEntriesByType('resource').filter(e => e.initiatorType === 'fetch').length`)
	}
	clickHash := `(() => { const a = document.createElement('a'); a.href = '#place'; document.querySelector('#r').append(a); a.click(); })()`

	shows("a", "")
	evalVoid(ctx, t, clickHash)
	shows("a", "#place")
	navigate(ctx, t, "/b")
	shows("b", "")
	evalVoid(ctx, t, `history.back()`)
	shows("a", "#place")
	if got := loads(); got != 2 {
		t.Errorf("%d loads, want one for /b and one for /a", got)
	}
	// Between the entries of one page there is nothing to load.
	evalVoid(ctx, t, `history.back()`)
	shows("a", "")
	evalVoid(ctx, t, `history.forward()`)
	shows("a", "#place")
	if got := loads(); got != 2 {
		t.Errorf("%d loads after a move inside the page, want 2", got)
	}
	reload := func() {
		t.Helper()
		evalVoid(ctx, t, `window.beforeReload = true; location.reload()`)
		waitTrue(ctx, t, `!window.beforeReload && !!document.querySelector('bino-serve-shell')?.hasUpdated`)
	}
	reload()
	shows("a", "#place")

	// A failed load goes back to the entry that was shown, with its #place.
	fail.Store("/b")
	evalVoid(ctx, t, `history.forward()`)
	waitShell(ctx, t, func(s shellState) bool { return s.Error != "" })
	shows("a", "#place")
	fail.Store("")
	evalVoid(ctx, t, `history.forward()`)
	shows("b", "")

	// The browser encodes the path, the config of the page does not.
	navigate(ctx, t, "/ü")
	waitShell(ctx, t, func(s shellState) bool { return s.Title == "Ü | App" })
	evalVoid(ctx, t, clickHash)
	reload()
	waitTrue(ctx, t, `document.title === 'Ü | App' && location.hash === '#place'`)
}
