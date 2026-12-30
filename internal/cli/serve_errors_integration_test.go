//go:build integration

package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// serveProxyAnswers are answers without a config, as a proxy sends them.
var serveProxyAnswers = map[string]struct {
	status     int
	retryAfter string
	times      int32 // after so many answers the page is there, 0 is never
}{
	"/login":  {status: http.StatusUnauthorized},
	"/down":   {status: http.StatusServiceUnavailable},
	"/portal": {status: http.StatusOK},
	"/cut":    {}, // no answer at all
	"/soon":   {http.StatusServiceUnavailable, "1", 1},
	"/closed": {http.StatusServiceUnavailable, "1", 0},
	"/later":  {http.StatusServiceUnavailable, "120", 1},
	"/limit":  {http.StatusTooManyRequests, "20", 1},
}

// serveFailingPages serves /home, /form and /broken as bino serve does, and the
// answers of a proxy. /form needs a REGION and shows the parameter form with
// status 400 without one. /broken works only with CAT=A. asked counts the
// requests to a path.
func serveFailingPages(t *testing.T) (srv *httptest.Server, asked func(path string) int32) {
	t.Helper()
	routes := map[string]config.LiveRouteSpec{
		"/home": {Title: "Home"},
		"/form": {Title: "Form", QueryParams: []config.LiveQueryParamSpec{
			{Name: "REGION", Label: "Sales region", Type: "select", Options: &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "EU"}, {Value: "US"}}}},
			{Name: "TOP", Type: "number", Optional: true, Options: &config.LiveQueryParamOptions{Max: f64(10)}},
			{Name: "SPAN", Type: "number_range", Optional: true, Options: &config.LiveQueryParamOptions{Min: f64(5), Max: f64(50)}},
			{Name: "OPEN", Type: "number_range", Optional: true, Options: &config.LiveQueryParamOptions{Max: f64(1000)}},
		}},
		"/broken": {Title: "Broken", QueryParams: []config.LiveQueryParamSpec{
			{Name: "FILE", Optional: true},
			{Name: "CAT", Type: "select", Optional: true, Options: &config.LiveQueryParamOptions{Dataset: "cats"}},
		}},
	}
	for path := range serveProxyAnswers {
		routes[path] = config.LiveRouteSpec{Title: path}
	}
	counts := map[string]*atomic.Int32{}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Title: "App", Routes: routes}}
	cats := serve.DatasetOptions{Items: map[string][]serve.QueryParamOptionItem{"CAT": {{Value: "A", Label: "Cat A"}, {Value: "B", Label: "Cat B"}}}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	errorPage := func(w http.ResponseWriter, r *http.Request, route config.LiveRouteSpec, status int) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		_, _ = w.Write(serve.BuildErrorHTML(artefact, r.URL.Path, route, r.URL.RawQuery, serve.PageError{Status: status, ID: "1a2b3c4d"}, ""))
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		errorPage(w, r, config.LiveRouteSpec{Title: "Page not found"}, http.StatusNotFound)
	})
	for path, route := range routes {
		count := &atomic.Int32{}
		counts[path] = count
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			n := count.Add(1)
			if path == "/broken" && r.URL.Query().Get("CAT") != "A" {
				errorPage(w, r, route, http.StatusInternalServerError)
				return
			}
			if answer, ok := serveProxyAnswers[path]; ok && (answer.times == 0 || n <= answer.times) {
				if answer.status == 0 {
					panic(http.ErrAbortHandler)
				}
				if answer.retryAfter != "" {
					w.Header().Set("Retry-After", answer.retryAfter)
				}
				w.WriteHeader(answer.status)
				_, _ = w.Write([]byte("text of the proxy"))
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			got := serve.ValidateAndMergeQueryParams(route, r.URL.Query())
			if !got.IsValid() {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write(serve.BuildMissingParamsHTML(artefact, path, route, r.URL.RawQuery, got.MissingNames, got.Invalid, serve.DatasetOptions{}, ""))
				return
			}
			contextHTML := fmt.Sprintf(`<bn-context><p id="r">%s %s</p></bn-context>`, route.Title, got.Params["REGION"])
			_, _ = w.Write(serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(contextHTML), artefact, path, route, r.URL.RawQuery, cats, time.Time{}, ""))
		})
	}
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, func(path string) int32 { return counts[path].Load() }
}

// openServePage opens a page in the browser and counts its dialogs in
// window.dialogs.
func openServePage(t *testing.T, address string) context.Context {
	t.Helper()
	ctx, _ := a11yBrowser(t, address, 1200)
	evalVoid(ctx, t, `window.dialogs = 0; window.alert = () => { window.dialogs++; }`)
	waitTrue(ctx, t, `!!`+panelJS+`?.shadowRoot.querySelector('.route-list a')`)
	return ctx
}

func clickRoute(ctx context.Context, t *testing.T, title string) {
	t.Helper()
	evalVoid(ctx, t, `[...`+panelJS+`.shadowRoot.querySelectorAll('.route-list a')].find(a => a.textContent === '`+title+`').click()`)
}

// waitPage waits for the address, the browser title, the text of the message
// and the report, with a line for each.
func waitPage(ctx context.Context, t *testing.T, want ...string) {
	t.Helper()
	var got string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		got = evalJS[string](ctx, t, `[location.pathname + location.search, document.title,
			[...document.querySelectorAll('.bino-missing-text > *')].map(e => e.textContent.replace(/\s+/g, ' ').trim()).join(' / '),
			document.querySelector('#r')?.textContent || ''].join('\n')`)
		if got == strings.Join(want, "\n") {
			return
		}
	}
	t.Fatalf("the page shows\n%s\nwant\n%s", got, strings.Join(want, "\n"))
}

// The form comes with status 400. A click in the menu shows it like any page.
func TestIntegration_ServeShellForm(t *testing.T) {
	srv, _ := serveFailingPages(t)
	ctx := openServePage(t, srv.URL+"/home")
	waitPage(ctx, t, "/home", "Home | App", "", "Home ")
	clickRoute(ctx, t, "Form")
	waitPage(ctx, t, "/form", "Form | App", serveMissingText, "")
	navigate(ctx, t, "/form?REGION=MARS&TOP=11")
	waitPage(ctx, t, "/form?REGION=MARS&TOP=11", "Form | App",
		`These values cannot be used / Sales region: "MARS" is not allowed. Choose a value from the list. / TOP: "11" is not allowed. Enter a number of at most 10.`, "")
	navigate(ctx, t, "/form?REGION=EU")
	waitPage(ctx, t, "/form?REGION=EU", "Form | App", "", "Form EU")
	navigate(ctx, t, "/form?TOP=11")
	waitPage(ctx, t, "/form?TOP=11", "Form | App",
		`This value cannot be used / TOP: "11" is not allowed. Enter a number of at most 10. / Please fill in the required fields marked with * to view the report.`, "")
	errorTexts := evalJS[string](ctx, t, `[...`+panelJS+`.shadowRoot.querySelectorAll('.param-error')].map(e => e.hidden ? '-' : e.textContent).join(' / ')`)
	if want := "Enter a valid value. / Enter a number of at most 10. / - / -"; errorTexts != want {
		t.Errorf("texts at the fields = %q, want %q", errorTexts, want)
	}
	evalVoid(ctx, t, `history.back()`)
	waitPage(ctx, t, "/form?REGION=EU", "Form | App", "", "Form EU")
	if n := evalJS[int](ctx, t, `window.dialogs`); n != 0 {
		t.Errorf("%d dialogs, want none", n)
	}
}

// A refused value comes from the address. The page shows it as text.
func TestIntegration_ServeShellRefusedValueIsText(t *testing.T) {
	srv, _ := serveFailingPages(t)
	const value = `<b id="x">1</b>`
	query := "/form?REGION=" + url.QueryEscape(value)
	ctx := openServePage(t, srv.URL+query)
	for range 2 { // the first page, and one that the shell loads
		waitTrue(ctx, t, `document.querySelector('.bino-missing-text p')?.textContent.includes('"'+`+"`"+value+"`"+`+'"')`)
		if evalJS[bool](ctx, t, `!!document.querySelector('#x') || !!`+panelJS+`.shadowRoot.querySelector('#x')`) {
			t.Fatal("the value is HTML in the page")
		}
		navigate(ctx, t, "/home")
		waitPage(ctx, t, "/home", "Home | App", "", "Home ")
		navigate(ctx, t, query)
	}
}

const (
	serveMissingText = "Required parameters missing / Please fill in the required fields marked with * to view the report."
	serveBrokenText  = "This page could not be loaded / Something went wrong on the server. Try again later. / Error ID: 1a2b3c4d. Please add it when you report this problem."
	serveUnknownText = "Page not found / There is no page at this address. Choose a page in the menu. / Error ID: 1a2b3c4d. Please add it when you report this problem."
)

// serveLoadErrorText is the message above a page that stays because the next one
// could not be loaded.
func serveLoadErrorText(reason string) string {
	return "The page could not be loaded / " + reason + " / The page below has not changed."
}

// A click on a page that fails, or on an unknown one, leaves the page that is
// there, with its address, title and entry in the menu.
func TestIntegration_ServeShellErrorPage(t *testing.T) {
	srv, _ := serveFailingPages(t)
	const id = " / Error ID: 1a2b3c4d. Please add it when you report this problem."
	broken := serveLoadErrorText("Something went wrong on the server. Try again later." + id)
	unknown := serveLoadErrorText("There is no page at this address. Choose a page in the menu." + id)
	ctx := openServePage(t, srv.URL+"/home")
	active := func(title string) {
		t.Helper()
		waitTrue(ctx, t, panelJS+`.shadowRoot.querySelector('.active a').textContent === '`+title+`'`)
	}
	waitPage(ctx, t, "/home", "Home | App", "", "Home ")
	clickRoute(ctx, t, "Broken")
	waitPage(ctx, t, "/home", "Home | App", broken, "Home ")
	active("Home")
	navigate(ctx, t, "/unknown")
	waitPage(ctx, t, "/home", "Home | App", unknown, "Home ")
	active("Home")
	clickRoute(ctx, t, "Form")
	waitPage(ctx, t, "/form", "Form | App", serveMissingText, "")
	clickRoute(ctx, t, "Broken")
	waitPage(ctx, t, "/form", "Form | App", broken+" / "+serveMissingText, "")
	active("Form")
	evalVoid(ctx, t, `history.back()`)
	waitPage(ctx, t, "/home", "Home | App", "", "Home ")
	if n := evalJS[int](ctx, t, `window.dialogs`); n != 0 {
		t.Errorf("%d dialogs, want none", n)
	}
}

// The head of an error page has no fonts and no scripts of the report. So a
// click there loads the next page as a whole.
func TestIntegration_ServeShellStartsWithErrorPage(t *testing.T) {
	srv, _ := serveFailingPages(t)
	for _, tt := range []struct{ path, title, text string }{
		{"/broken?FILE=a", "Broken | App", serveBrokenText},
		{"/un%3Fknown?FILE=a%20b", "Page not found | App", serveUnknownText},
	} {
		t.Run(tt.title, func(t *testing.T) {
			ctx := openServePage(t, srv.URL+tt.path)
			waitPage(ctx, t, tt.path, tt.title, tt.text, "")
			clickRoute(ctx, t, "Home")
			waitTrue(ctx, t, `window.dialogs === undefined && location.pathname === '/home' && document.title === 'Home | App'`)
		})
	}
}

// After a value that fails the panel shows the value of the report again. A first
// page that fails has no options of a DataSet.
func TestIntegration_ServeShellErrorPageOptions(t *testing.T) {
	srv, _ := serveFailingPages(t)
	const options = `[...` + panelJS + `.shadowRoot.querySelector('#param-CAT').options].map(o => (o.selected ? '*' : '') + o.textContent.trim()).join(', ')`
	ctx := openServePage(t, srv.URL+"/broken?CAT=A")
	waitTrue(ctx, t, options+` === '-- Select --, *Cat A, Cat B'`)
	navigate(ctx, t, "/broken?CAT=B")
	waitTrue(ctx, t, `!!document.querySelector('.bino-missing-params-banner')`)
	waitPage(ctx, t, "/broken?CAT=A", "Broken | App",
		serveLoadErrorText("Something went wrong on the server. Try again later. / Error ID: 1a2b3c4d. Please add it when you report this problem."), "Broken ")
	waitTrue(ctx, t, options+` === '-- Select --, *Cat A, Cat B'`)

	ctx = openServePage(t, srv.URL+"/broken?CAT=B")
	waitPage(ctx, t, "/broken?CAT=B", "Broken | App", serveBrokenText, "")
	waitTrue(ctx, t, options+` === '-- Select --, *B'`)
}

// Only the field with the refused end of a range is marked.
func TestIntegration_ServeShellRangeFields(t *testing.T) {
	srv, _ := serveFailingPages(t)
	ctx := openServePage(t, srv.URL+"/home")
	for _, tt := range []struct{ query, want string }{
		{"OPEN=10&OPEN_max=5000", "false true"},
		{"OPEN=2000&OPEN_max=10", "true false"},
		{"OPEN=5000&OPEN_max=5000", "true false"},
		{"OPEN=50&OPEN_max=10", "true true"},
	} {
		navigate(ctx, t, "/form?REGION=EU&"+tt.query)
		waitTrue(ctx, t, `location.search.endsWith('`+tt.query+`')`)
		got := evalJS[string](ctx, t, `['OPEN', 'OPEN_max'].map(n => {
			const field = `+panelJS+`.shadowRoot.querySelector('[name=' + n + ']');
			return field.getAttribute('aria-invalid') === String(field.classList.contains('invalid')) ? field.getAttribute('aria-invalid') : 'class and state differ';
		}).join(' ')`)
		if got != tt.want {
			t.Errorf("%s: invalid fields = %s, want %s", tt.query, got, tt.want)
		}
	}
}

// Back changes the address before the page loads. When that fails the address
// goes back to the page that is there.
func TestIntegration_ServeShellFailedBack(t *testing.T) {
	srv, _ := serveFailingPages(t)
	ctx := openServePage(t, srv.URL+"/home")
	waitPage(ctx, t, "/home", "Home | App", "", "Home ")
	navigate(ctx, t, "/form?REGION=EU")
	waitPage(ctx, t, "/form?REGION=EU", "Form | App", "", "Form EU")
	srv.CloseClientConnections()
	srv.Close()
	evalVoid(ctx, t, `history.back()`)
	waitPage(ctx, t, "/form?REGION=EU", "Form | App", serveLoadErrorText("The server did not answer. Try again, or reload this page."), "Form EU")
	if back, forward := evalJS[bool](ctx, t, `navigation.canGoBack`), evalJS[bool](ctx, t, `navigation.canGoForward`); !back || forward {
		t.Errorf("can go back: %t, forward: %t, want the place in the history as before", back, forward)
	}
}

// An answer that is no page of this report does not replace the page that is
// there. The reader sees one message above it.
func TestIntegration_ServeShellForeignAnswer(t *testing.T) {
	srv, asked := serveFailingPages(t)
	ctx := openServePage(t, srv.URL+"/form?REGION=EU")
	waitPage(ctx, t, "/form?REGION=EU", "Form | App", "", "Form EU")
	const again = " Try again, or reload this page."
	const http503 = "The server answered with HTTP 503." + again
	for _, tt := range []struct { // each reason differs from the one before it
		route, reason string
		asked         int32
	}{
		{"/login", "The server answered with HTTP 401." + again, 1},
		{"/down", http503, 1},
		{"/portal", "The answer is no page of this report." + again, 1},
		{"/closed", http503, 2}, // Retry-After: one more request, not more
		{"/cut", "The server did not answer." + again, 0},
		{"/later", http503, 1}, // two minutes are too long to wait
		{"/limit", "Too many requests. Try again in 20 seconds.", 1},
	} {
		clickRoute(ctx, t, tt.route)
		waitPage(ctx, t, "/form?REGION=EU", "Form | App", serveLoadErrorText(tt.reason), "Form EU")
		if n := asked(tt.route); tt.asked != 0 && n != tt.asked {
			t.Errorf("%s: %d requests, want %d", tt.route, n, tt.asked)
		}
		waitTrue(ctx, t, `document.querySelector('[role=alert]')?.textContent.includes('could not be loaded') &&
			getComputedStyle(document.querySelector('bn-context')).opacity === '1' && `+panelJS+`.shadowRoot.querySelector('#param-REGION').value === 'EU'`)
	}
	clickRoute(ctx, t, "/soon")
	waitPage(ctx, t, "/soon", "/soon | App", "", "/soon ")
	if n := asked("/soon"); n != 2 {
		t.Errorf("/soon: %d requests, want 2", n)
	}
	if n := evalJS[int](ctx, t, `window.dialogs`); n != 0 {
		t.Errorf("%d dialogs, want none", n)
	}
}

// The wait for the second request ends when the reader goes to another page.
func TestIntegration_ServeShellRetryIsReplaced(t *testing.T) {
	srv, asked := serveFailingPages(t)
	ctx := openServePage(t, srv.URL+"/home")
	waitPage(ctx, t, "/home", "Home | App", "", "Home ")
	clickRoute(ctx, t, "/soon")
	navigate(ctx, t, "/form?REGION=EU")
	waitPage(ctx, t, "/form?REGION=EU", "Form | App", "", "Form EU")
	time.Sleep(1500 * time.Millisecond)
	waitPage(ctx, t, "/form?REGION=EU", "Form | App", "", "Form EU")
	if n := asked("/soon"); n != 1 {
		t.Errorf("/soon: %d requests, want 1", n)
	}
}

// On a phone the menu button floats above the content.
func TestIntegration_ServeShellMessageOnPhone(t *testing.T) {
	srv, _ := serveFailingPages(t)
	ctx, _ := a11yBrowser(t, srv.URL+"/form", 390)
	waitTrue(ctx, t, `!!document.querySelector('.bino-missing-params-banner')`)
	const buttonEnd = `document.querySelector('bino-serve-shell').shadowRoot.querySelector('#sidebar-toggle').getBoundingClientRect().bottom`
	const bannerTop = `document.querySelector('.bino-missing-params-banner').getBoundingClientRect().top`
	if button, banner := evalJS[float64](ctx, t, buttonEnd), evalJS[float64](ctx, t, bannerTop); banner < button {
		t.Errorf("the message starts at %v px, under the menu button that ends at %v px", banner, button)
	}

	navigate(ctx, t, "/form?REGION="+strings.Repeat("x", 200))
	waitTrue(ctx, t, `document.querySelector('.bino-missing-text p')?.textContent.includes('xxx')`)
	const outlet = `document.querySelector('bino-serve-shell').shadowRoot.querySelector('#outlet')`
	if wide := evalJS[int](ctx, t, outlet+`.scrollWidth - `+outlet+`.clientWidth`); wide > 0 {
		t.Errorf("a long value makes the page %d px wider than the screen", wide)
	}
}
