//go:build integration

package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// serveSelectPages serves routes with a select. The report of a page is the
// value of REGION and YEAR that the server used, so a test can compare it with
// the value that the panel shows.
func serveSelectPages(t *testing.T) *httptest.Server {
	t.Helper()
	selectParam := func(name, def string, values ...string) config.LiveQueryParamSpec {
		// The DataSet does not exist. So any value is allowed, and the panel shows the items.
		p := config.LiveQueryParamSpec{Name: name, Type: "select", Options: &config.LiveQueryParamOptions{Dataset: "none"}}
		if def != "" {
			p.Default = &def
		}
		for _, v := range values {
			p.Options.Items = append(p.Options.Items, config.LiveQueryParamOptionItem{Value: v})
		}
		return p
	}
	region := selectParam("REGION", "EU", "EU", "US")
	years := selectParam("YEAR", "", "2024", "2025")
	years.Optional = true
	from := "1"
	routes := map[string]config.LiveRouteSpec{
		"/a":     {Title: "A", QueryParams: []config.LiveQueryParamSpec{region}},
		"/b":     {Title: "B", QueryParams: []config.LiveQueryParamSpec{region}},
		"/years": {Title: "Years", QueryParams: []config.LiveQueryParamSpec{years}},
		"/need":  {Title: "Need", QueryParams: []config.LiveQueryParamSpec{selectParam("REGION", "", "EU", "US"), selectParam("YEAR", "", "2024", "2025")}},
		"/range": {Title: "Range", QueryParams: []config.LiveQueryParamSpec{
			{Name: "FROM", Type: "number_range", Default: &from, Options: &config.LiveQueryParamOptions{Min: f64(0), Max: f64(10)}}, region,
		}},
	}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Routes: routes}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	for path, route := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			got := serve.ValidateAndMergeQueryParams(route, r.URL.Query())
			if !got.IsValid() {
				_, _ = w.Write(serve.BuildMissingParamsHTML(artefact, path, route, r.URL.RawQuery, got.MissingNames, serve.DatasetOptions{}, ""))
				return
			}
			contextHTML := fmt.Sprintf(`<bn-context><p id="r">%s%s</p></bn-context>`, got.Params["REGION"], got.Params["YEAR"])
			_, _ = w.Write(serve.BuildHTML(r.Context(), serve.WithStyles(shellFrame(path)), []byte(contextHTML), artefact, path, route, r.URL.RawQuery, "", nil, nil, nil))
		})
	}
	return httptest.NewServer(mux)
}

func TestIntegration_ControlPanelSelect(t *testing.T) {
	const (
		apply   = panelJS + `.shadowRoot.querySelector('.apply-btn').click();`
		back    = `history.back();`
		forward = `history.forward();`
		// Editing another field, a load that starts and the sidebar toggle draw the panel again.
		redraw = `(async () => { const p = ` + panelJS + `; p.setLoading(true); await p.updateComplete; p.setLoading(false); await p.updateComplete; })();`
	)
	set := func(name, value string) string {
		return `(() => { const el = ` + panelJS + `.shadowRoot.querySelector('[name=` + name + `]'); el.value = '` + value + `';
			el.dispatchEvent(new Event('input', {bubbles: true, composed: true})); })();`
	}
	menu := func(title string) string {
		return `[...` + panelJS + `.shadowRoot.querySelectorAll('.route-list a')].find(a => a.textContent === '` + title + `').click();`
	}

	// selected is the text of the entry that each select shows.
	type step struct{ do, url, report, selected string }
	tests := []struct {
		name  string
		start string
		steps []step
	}{
		{"back and forward", "/a", []step{
			{"", "/a", "EU", "EU"},
			{set("REGION", "US") + apply, "/a?REGION=US", "US", "US"},
			{back, "/a", "EU", "EU"},
			{forward, "/a?REGION=US", "US", "US"},
			{back, "/a", "EU", "EU"},
		}},
		{"route with another list", "/years?YEAR=2025", []step{
			{"", "/years?YEAR=2025", "2025", "2025"},
			{menu("A"), "/a", "EU", "EU"},
			{set("REGION", "US") + apply, "/a?REGION=US", "US", "US"},
			{menu("Years"), "/years", "", "-- Select --"},
			{back, "/a?REGION=US", "US", "US"},
			{back, "/a", "EU", "EU"},
			{back, "/years?YEAR=2025", "2025", "2025"},
		}},
		{"picked but not applied before a click in the menu", "/a", []step{
			{set("REGION", "US"), "/a", "EU", "US"},
			{menu("B"), "/b", "EU", "EU"},
			{set("REGION", "US"), "/b", "EU", "US"},
			{menu("B"), "/b", "EU", "EU"},
		}},
		{"value that is not in the list", "/a?REGION=XX", []step{
			{"", "/a?REGION=XX", "XX", "XX (not in the list)"},
			{set("REGION", "US"), "/a?REGION=XX", "XX", "US"},
			{set("REGION", "XX") + apply, "/a?REGION=XX", "XX", "XX (not in the list)"},
			{menu("A"), "/a", "EU", "EU"},
			{back, "/a?REGION=XX", "XX", "XX (not in the list)"},
		}},
		{"a pick stays until a page is loaded", "/need", []step{
			{"", "/need", "", "EU, 2024"},
			{set("REGION", "US"), "/need", "", "US, 2024"},
			{set("YEAR", "2025"), "/need", "", "US, 2025"},
			{redraw, "/need", "", "US, 2025"},
			{apply, "/need?REGION=US&YEAR=2025", "US2025", "US, 2025"},
			{back, "/need", "", "EU, 2024"},
		}},
		{"select below a moved range", "/range", []step{
			{set("FROM", "4") + set("REGION", "US") + apply, "/range?FROM=4&FROM_max=10&REGION=US", "US", "US"},
			{back, "/range", "EU", "EU"},
			{forward, "/range?FROM=4&FROM_max=10&REGION=US", "US", "US"},
		}},
	}

	srv := serveSelectPages(t)
	defer srv.Close()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, done := a11yBrowser(t, srv.URL+tt.start, 1200)
			defer done()
			waitTrue(ctx, t, `!!(`+panelJS+`?.shadowRoot?.querySelector('.param-input'))`)
			for i, s := range tt.steps {
				if s.do != "" {
					evalVoid(ctx, t, s.do)
				}
				want := fmt.Sprintf("%s | %s | %s | Apply", s.url, s.report, s.selected)
				var got string
				for deadline := time.Now().Add(5 * time.Second); got != want && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
					got = evalJS[string](ctx, t, `(() => {
						const root = `+panelJS+`.shadowRoot;
						const selects = [...root.querySelectorAll('select')].map(s => s.selectedOptions[0]?.textContent.trim());
						return [location.pathname + location.search, document.querySelector('#r')?.textContent || '',
							selects.join(', '), root.querySelector('.apply-btn').textContent.trim()].join(' | ');
					})()`)
				}
				if got != want {
					t.Fatalf("step %d:\n got %s\nwant %s", i+1, got, want)
				}
			}
		})
	}
}
