//go:build integration

package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// serveFailingPages serves /home and /form as bino serve does. /form needs a
// REGION and shows the parameter form with status 400 without one.
func serveFailingPages(t *testing.T) *httptest.Server {
	t.Helper()
	routes := map[string]config.LiveRouteSpec{
		"/home": {Title: "Home"},
		"/form": {Title: "Form", QueryParams: []config.LiveQueryParamSpec{
			{Name: "REGION", Label: "Sales region", Type: "select", Options: &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "EU"}, {Value: "US"}}}},
			{Name: "TOP", Type: "number", Optional: true, Options: &config.LiveQueryParamOptions{Max: f64(10)}},
			{Name: "SPAN", Type: "number_range", Optional: true, Options: &config.LiveQueryParamOptions{Min: f64(5), Max: f64(50)}},
		}},
	}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Title: "App", Routes: routes}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	for path, route := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			got := serve.ValidateAndMergeQueryParams(route, r.URL.Query())
			if !got.IsValid() {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write(serve.BuildMissingParamsHTML(artefact, path, route, r.URL.RawQuery, got.MissingNames, got.Invalid, serve.DatasetOptions{}, ""))
				return
			}
			contextHTML := fmt.Sprintf(`<bn-context><p id="r">%s %s</p></bn-context>`, route.Title, got.Params["REGION"])
			_, _ = w.Write(serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(contextHTML), artefact, path, route, r.URL.RawQuery, serve.DatasetOptions{}, time.Time{}))
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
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
	srv := serveFailingPages(t)
	const missing = "Required parameters missing / Please fill in the required fields marked with * to view the report."
	ctx := openServePage(t, srv.URL+"/home")
	waitPage(ctx, t, "/home", "Home | App", "", "Home ")
	clickRoute(ctx, t, "Form")
	waitPage(ctx, t, "/form", "Form | App", missing, "")
	navigate(ctx, t, "/form?REGION=MARS&TOP=11")
	waitPage(ctx, t, "/form?REGION=MARS&TOP=11", "Form | App",
		`These values cannot be used / Sales region: "MARS" is not allowed. Choose a value from the list. / TOP: "11" is not allowed. Enter a number of at most 10.`, "")
	navigate(ctx, t, "/form?REGION=EU")
	waitPage(ctx, t, "/form?REGION=EU", "Form | App", "", "Form EU")
	navigate(ctx, t, "/form?TOP=11")
	waitPage(ctx, t, "/form?TOP=11", "Form | App",
		`This value cannot be used / TOP: "11" is not allowed. Enter a number of at most 10. / Please fill in the required fields marked with * to view the report.`, "")
	errorTexts := evalJS[string](ctx, t, `[...`+panelJS+`.shadowRoot.querySelectorAll('.param-error')].map(e => e.hidden ? '-' : e.textContent).join(' / ')`)
	if want := "Enter a valid value. / Enter a number of at most 10. / -"; errorTexts != want {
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
	srv := serveFailingPages(t)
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
