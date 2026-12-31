//go:build integration && !windows

package cli

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"bino.bi/bino/internal/report/datasource"
)

// startServeCommand starts the real command with the project in workdir and
// returns the address in its log.
func startServeCommand(t *testing.T, workdir string) string {
	t.Helper()
	t.Setenv("CI", "1") // no update check
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	out, in := io.Pipe()
	root := newRootCommand()
	root.SetOut(in)
	root.SetErr(in)
	root.SetArgs([]string{"serve", "--work-dir", workdir, "--live", "dash", "--addr", "127.0.0.1:0"})
	go func() { in.CloseWithError(root.ExecuteContext(ctx)) }()

	var log strings.Builder
	address, stopped := make(chan string, 1), make(chan struct{})
	go func() {
		defer close(stopped)
		var url string
		for lines := bufio.NewScanner(out); lines.Scan(); {
			log.WriteString(lines.Text() + "\n")
			if _, after, ok := strings.Cut(lines.Text(), "Serving at "); ok {
				url = after
			}
			// The last line. A test can start a second command only when this one has written it.
			if strings.Contains(lines.Text(), "Press Ctrl+C to stop") {
				address <- url
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-stopped
		datasource.SetGatewayReuse(0)
	})
	select {
	case url := <-address:
		return url
	case <-stopped:
		t.Fatalf("serve did not start:\n%s", &log)
		return ""
	}
}

// TestIntegration_ServeBasePath starts the real command with a base path in
// bino.toml.
func TestIntegration_ServeBasePath(t *testing.T) {
	workdir := writeServeLinksProject(t)
	writeFiles(t, workdir, map[string]string{"bino.toml": serveToml(t) + "[serve.args]\nbase-path = \"/dash/\"\n"})
	address := startServeCommand(t, workdir)
	if !strings.HasSuffix(address, "/dash") {
		t.Errorf("the log has the address %s, want one with /dash", address)
	}
	for path, want := range map[string]string{
		"":                      `src="/dash/__bino/static/serve.js?v=`,
		"/manifest.webmanifest": `"id":"/dash/"`,
		"/assets/files/logo":    "<svg/>",
	} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address+path, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), want) {
			t.Errorf("GET %s = %d without %s:\n%s", address+path, resp.StatusCode, want, body)
		}
		if report, err := decodeServeContext(string(body)); err == nil && !strings.Contains(report, "/dash/assets/files/logo") {
			t.Errorf("no base path in the report:\n%s", report)
		}
	}
}

// statusWriter keeps the status of an answer.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// TestIntegration_ServeBasePathBrowser uses the app in a browser, on a host
// that has nothing else. No request of the browser may leave the base path.
func TestIntegration_ServeBasePathBrowser(t *testing.T) {
	workdir := writeServeLinksProject(t)
	writeFiles(t, workdir, map[string]string{
		"bino.toml": serveToml(t) + "[serve.args]\nbase-path = \"/dash\"\ndata-mode = \"url\"\n",
		"logo.svg":  `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"/>`,
		// The header and the footer have an image that no report has.
		"main.yaml": strings.Replace(serveLinksManifests, "  pwa:\n", `  shell:
    header: "![Mark](asset:mark) [All regions](/regions)"
    footer: "<svg><a href='/regions'></a></svg> [Help](https://example.com/help)"
  pwa:
`, 1) + `---
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata: {name: mark}
spec: {type: image, mediaType: image/svg+xml, source: {localPath: ./logo.svg}}
`,
	})
	app, err := url.Parse(startServeCommand(t, workdir))
	if err != nil {
		t.Fatal(err)
	}
	const (
		textJS = `document.querySelector('bn-text')?.shadowRoot`
		// The images of the Text are drawn, and with them the report.
		drawnJS = `(i => i.length > 0 && i.every(i => i.naturalWidth > 0))([...(` + textJS + `?.querySelectorAll('img') || [])])`
	)
	for name, removes := range map[string]bool{"removes the path": true, "keeps the path": false} {
		t.Run(name, func(t *testing.T) {
			proxy := startServeProxy(t, app.Scheme+"://"+app.Host, "/dash", removes)
			var mu sync.Mutex
			asked := map[string]int{} // the status by path
			host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				answer := &statusWriter{ResponseWriter: w}
				proxy.Config.Handler.ServeHTTP(answer, r)
				mu.Lock()
				defer mu.Unlock()
				asked[r.URL.Path] = answer.status
			}))
			defer host.Close()

			ctx := openServePage(t, host.URL+"/dash")
			waitPage(ctx, t, "/dash/", "Home | Dash", "", "")
			waitTrue(ctx, t, drawnJS)
			evalVoid(ctx, t, `document.fonts.load('12px "IBM Plex Mono"').then(f => { if (f.length === 0) throw new Error('no font'); })`)

			clickRoute(ctx, t, "Regions")
			waitPage(ctx, t, "/dash/regions", "Regions | Dash", "", "")
			evalVoid(ctx, t, typeJS("REGION", "US")+sendJS("REGION"))
			waitPage(ctx, t, "/dash/regions?REGION=US", "Regions | Dash", "", "")
			// The address changes before the page is loaded.
			evalVoid(ctx, t, `history.back()`)
			waitPage(ctx, t, "/dash/regions", "Regions | Dash", "", "")
			waitTrue(ctx, t, loadedJS)
			evalVoid(ctx, t, `history.forward()`)
			waitPage(ctx, t, "/dash/regions?REGION=US", "Regions | Dash", "", "")
			waitTrue(ctx, t, loadedJS)

			// The header and the footer.
			markup := func(place string) string {
				return serveShellJS + `.querySelector('` + place + `').shadowRoot`
			}
			waitTrue(ctx, t, markup("#head bino-markup")+`.querySelector('img').naturalWidth > 0`)
			evalVoid(ctx, t, `window.sameTab = true; `+markup("#head bino-markup")+`.querySelector('a').click()`)
			waitPage(ctx, t, "/dash/regions?REGION=US", "Regions | Dash", "", "")
			waitTrue(ctx, t, loadedJS)
			if got := evalJS[string](ctx, t, `(a => [a.href, a.target, a.rel, window.sameTab].join(' '))(`+markup("#footer")+`.querySelector('a[href*=help]'))`); got != "https://example.com/help _blank noopener true" {
				t.Errorf("link in the footer = %q", got)
			}

			waitTrue(ctx, t, drawnJS)
			evalVoid(ctx, t, `[...`+textJS+`.querySelectorAll('a')].find(a => a.textContent === 'Quarter').click()`)
			waitPage(ctx, t, "/dash/reports/q1?NEEDED=1", "Quarter | Dash", "", "")
			waitTrue(ctx, t, drawnJS)

			// Pages without a report.
			for _, path := range []string{"/dash/reports/q1", "/dash/unknown/page"} {
				if err := chromedp.Do(ctx, chromedp.Navigate(host.URL+path)); err != nil {
					t.Fatal(err)
				}
				waitTrue(ctx, t, `!!document.querySelector('.bino-missing-params-banner') && location.pathname === '`+path+`'`)
				clickRoute(ctx, t, "Home")
				waitPage(ctx, t, "/dash/", "Home | Dash", "", "")
				waitTrue(ctx, t, drawnJS)
			}

			// The web app.
			manifest, err := chromedp.Call(ctx, page.GetAppManifest, page.GetAppManifestParams{})
			if err != nil || manifest.URL != host.URL+"/dash/manifest.webmanifest" || len(manifest.Errors) > 0 {
				t.Errorf("manifest of the browser = %+v (%v)", manifest, err)
			}
			waitTrue(ctx, t, `!!navigator.serviceWorker.controller`)
			host.CloseClientConnections()
			host.Close()
			evalVoid(ctx, t, `location.reload()`)
			waitTrue(ctx, t, `document.title === 'Offline'`)

			mu.Lock()
			defer mu.Unlock()
			for path, status := range asked {
				loaded := status == http.StatusOK || status == http.StatusNotModified || path == "/dash/reports/q1" || path == "/dash/unknown/page"
				if !loaded || !strings.HasPrefix(path+"/", "/dash/") {
					t.Errorf("the browser asked for %s and got %d", path, status)
				}
			}
			for _, path := range []string{
				"/dash/__bino/data/dataset/rows", "/dash/__bino/data/datasource/sales",
				"/dash/__bino/static/fonts/ibm-plex-mono-latin-400-normal.woff2",
				"/dash/assets/files/logo", "/dash/assets/files/@acme/kit/logo", "/dash/assets/files/mark", "/dash/sw.js",
			} {
				if asked[path] == 0 {
					t.Errorf("the browser did not ask for %s", path)
				}
			}
		})
	}
}
