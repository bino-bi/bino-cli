//go:build integration

package cli

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp/kb"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// serveSelectPages serves the routes of the panel tests. The report of a page is the
// value of REGION, YEAR and NOTE that the server used, so a test can compare it
// with the value that the panel shows.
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
	static := region // without a DataSet only the items are allowed
	static.Options = &config.LiveQueryParamOptions{Items: region.Options.Items}
	list := func(name string, optional bool, defaults ...string) config.LiveQueryParamSpec {
		p := selectParam(name, "", "EU", "O'Brien", "a & b")
		p.Multiple, p.Optional, p.Defaults = true, optional, defaults
		return p
	}
	failed := list("REGION", false)
	failed.Options.Items = nil
	from := "100"
	field := func(name, paramType, def string) config.LiveQueryParamSpec {
		return config.LiveQueryParamSpec{Name: name, Type: paramType, Default: &def}
	}
	routes := map[string]config.LiveRouteSpec{
		"/a":      {Title: "A", QueryParams: []config.LiveQueryParamSpec{region}},
		"/b":      {Title: "B", QueryParams: []config.LiveQueryParamSpec{region}},
		"/other":  {Title: "Other", QueryParams: []config.LiveQueryParamSpec{selectParam("REGION", "A", "A", "B")}},
		"/static": {Title: "Static", QueryParams: []config.LiveQueryParamSpec{static}},
		"/years":  {Title: "Years", QueryParams: []config.LiveQueryParamSpec{years}},
		"/list":   {Title: "List", QueryParams: []config.LiveQueryParamSpec{list("REGION", true, "a & b", "EU"), years}},
		"/lists":  {Title: "Lists", QueryParams: []config.LiveQueryParamSpec{list("REGION", false), list("NOTE", true)}},
		"/failed": {Title: "Failed", QueryParams: []config.LiveQueryParamSpec{failed}},
		"/need":   {Title: "Need", QueryParams: []config.LiveQueryParamSpec{selectParam("REGION", "", "EU", "US"), selectParam("YEAR", "", "2024", "2025")}},
		"/range": {Title: "Range", QueryParams: []config.LiveQueryParamSpec{
			{Name: "FROM", Type: "number_range", Default: &from, Options: &config.LiveQueryParamOptions{Min: f64(0), Max: f64(1000), Step: f64(10)}}, region,
		}},
		"/steps": {Title: "Steps", QueryParams: []config.LiveQueryParamSpec{
			{Name: "FROM", Type: "number_range", Default: &from, Options: &config.LiveQueryParamOptions{Min: f64(5), Max: f64(1000), Step: f64(5)}}, region,
		}},
		"/open": {Title: "Open", QueryParams: []config.LiveQueryParamSpec{
			{Name: "FROM", Type: "number_range", Optional: true, Options: &config.LiveQueryParamOptions{Min: f64(0)}},
			{Name: "SIZE", Type: "number_range", Default: &from, Options: &config.LiveQueryParamOptions{Max: f64(1000)}},
		}},
		"/bounds": {Title: "Bounds", QueryParams: []config.LiveQueryParamSpec{{Name: "FROM", Type: "number_range"}}},
		"/fields": {Title: "Fields", QueryParams: []config.LiveQueryParamSpec{
			field("NOTE", "string", "n0"), field("COUNT", "number", "5"), field("DAY", "date", "2024-01-15"), field("AT", "date_time", "2024-01-15T10:30"),
			{Name: "LIMIT", Type: "number", Optional: true}, {Name: "UNTIL", Type: "date", Optional: true},
		}},
	}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Routes: routes}}
	mux := http.NewServeMux()
	mux.Handle("/__bino/", web.Handler("/__bino/"))
	for path, route := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			got := serve.ValidateAndMergeQueryParams(route, r.URL.Query())
			var options serve.DatasetOptions
			if path == "/failed" {
				options.Failed = map[string]bool{"REGION": true}
			}
			if !got.IsValid() {
				_, _ = w.Write(serve.BuildMissingParamsHTML(artefact, path, route, r.URL.RawQuery, got.MissingNames, got.Invalid, options, ""))
				return
			}
			report := strings.ReplaceAll(got.Params["REGION"]+got.Params["YEAR"]+got.Params["NOTE"], "\x00", "+")
			contextHTML := `<bn-context><p id="r">` + html.EscapeString(report) + `</p></bn-context>`
			_, _ = w.Write(serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(contextHTML), artefact, path, route, r.URL.RawQuery, options, time.Time{}, ""))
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
		// The next load waits until endLoad or failLoad is called.
		holdLoad = `(() => { const f = window.fetch; window.fetch = (...args) => new Promise((ok, fail) => {
			window.endLoad = () => { window.fetch = f; ok(f(...args)); };
			window.failLoad = () => { window.fetch = f; fail(new Error('test')); }; }); })();`
	)
	set := func(name, value string) string {
		return `(() => { const el = ` + panelJS + `.shadowRoot.querySelector('[name=` + name + `]'); el.value = '` + value + `';
			el.dispatchEvent(new Event('input', {bubbles: true, composed: true})); })();`
	}
	check := func(name, value string) string {
		return `[...` + panelJS + `.shadowRoot.querySelectorAll('[name=` + name + `]')].find(c => c.value === "` + value + `").click();`
	}
	menu := func(title string) string {
		return `[...` + panelJS + `.shadowRoot.querySelectorAll('.route-list a')].find(a => a.textContent === '` + title + `').click();`
	}

	editFields := set("NOTE", "zz") + set("COUNT", "7") + set("DAY", "2025-02-20") + set("AT", "2025-02-20T08:00") + set("LIMIT", "3") + set("UNTIL", "2025-12-31")

	// fields is what each field shows: the text of the selected entry or the value. A range has its two labels first.
	// A list has the text of the checked entries, or the text for nothing chosen.
	type step struct{ do, url, report, fields string }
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
		{"empty value of a select, the page uses the default", "/static?REGION=", []step{
			{"", "/static?REGION=", "EU", "EU"},
			{menu("A"), "/a", "EU", "EU"},
			{back, "/static?REGION=", "EU", "EU"},
			{apply, "/static?REGION=EU", "EU", "EU"},
		}},
		{"empty value of a select with a DataSet, the page uses it", "/other?REGION=", []step{
			{"", "/other?REGION=", "", "-- Select --"},
		}},
		{"empty value in every type of field", "/fields?NOTE=&COUNT=&DAY=&AT=&LIMIT=&UNTIL=", []step{
			{"", "/fields?NOTE=&COUNT=&DAY=&AT=&LIMIT=&UNTIL=", "", ", 5, 2024-01-15, 2024-01-15T10:30, , "},
		}},
		{"empty value of a range", "/range?FROM=&FROM_max=", []step{
			{"", "/range?FROM=&FROM_max=", "EU", "100 to 1000, 100, 1000, EU"},
		}},
		{"a pick stays until a page is loaded", "/need", []step{
			{"", "/need", "", "Please choose, Please choose"},
			{set("REGION", "US"), "/need", "", "US, Please choose"},
			{apply, "/need", "", "US, Please choose"},
			{set("YEAR", "2025"), "/need", "", "US, 2025"},
			{redraw, "/need", "", "US, 2025"},
			{apply, "/need?REGION=US&YEAR=2025", "US2025", "US, 2025"},
			{back, "/need", "", "Please choose, Please choose"},
		}},
		{"list with a default", "/list", []step{
			{"", "/list", "EU+a & b", "[EU + a & b], -- Select --"},
			{check("REGION", "O'Brien"), "/list", "EU+a & b", "[EU + O'Brien + a & b], -- Select --"},
			{check("REGION", "EU") + redraw, "/list", "EU+a & b", "[O'Brien + a & b], -- Select --"},
			{apply, "/list?REGION=O%27Brien&REGION=a+%26+b", "O'Brien+a & b", "[O'Brien + a & b], -- Select --"},
			{menu("List"), "/list", "EU+a & b", "[EU + a & b], -- Select --"},
			{back, "/list?REGION=O%27Brien&REGION=a+%26+b", "O'Brien+a & b", "[O'Brien + a & b], -- Select --"},
			{check("REGION", "O'Brien") + check("REGION", "a & b"), "/list?REGION=O%27Brien&REGION=a+%26+b", "O'Brien+a & b", "[No selection], -- Select --"},
			{set("YEAR", "2025") + apply, "/list?REGION=&YEAR=2025", "2025", "[No selection], 2025"},
			{set("YEAR", "2024") + apply, "/list?REGION=&YEAR=2024", "2024", "[No selection], 2024"},
			{check("REGION", "EU") + apply, "/list?REGION=EU&YEAR=2024", "EU2024", "[EU], 2024"},
		}},
		{"required list and optional list", "/lists", []step{
			{"", "/lists", "", "[No selection], [No selection]"},
			{check("NOTE", "EU") + apply, "/lists", "", "[No selection], [EU]"},
			{check("REGION", "EU") + check("NOTE", "EU") + apply, "/lists?REGION=EU&NOTE=", "EU", "[EU], [No selection]"},
			{check("REGION", "EU") + apply, "/lists?REGION=EU&NOTE=", "EU", "[No selection], [No selection]"},
		}},
		{"optional list that nobody changed", "/lists?REGION=EU", []step{
			{apply, "/lists?REGION=EU", "EU", "[EU], [No selection]"},
		}},
		{"list with values that are not in it", "/list?REGION=XX&REGION=EU&REGION=XX", []step{
			{"", "/list?REGION=XX&REGION=EU&REGION=XX", "EU+XX", "[XX (not in the list) + EU], -- Select --"},
			{check("REGION", "XX") + redraw, "/list?REGION=XX&REGION=EU&REGION=XX", "EU+XX", "[EU], -- Select --"},
			{check("REGION", "XX") + check("REGION", "EU") + apply, "/list?REGION=XX", "XX", "[XX (not in the list)], -- Select --"},
		}},
		{"list without its options", "/failed?REGION=XX&REGION=EU", []step{
			{"", "/failed?REGION=XX&REGION=EU", "EU+XX", "[XX + EU]"},
		}},
		{"select below a moved range", "/range", []step{
			{set("FROM", "400") + set("REGION", "US") + apply, "/range?FROM=400&FROM_max=1000&REGION=US", "US", "400 to 1000, 400, 1000, US"},
			{back, "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{forward, "/range?FROM=400&FROM_max=1000&REGION=US", "US", "400 to 1000, 400, 1000, US"},
		}},
		{"back that loads and then fails", "/a?REGION=US", []step{
			{menu("Other"), "/other", "A", "A"},
			{holdLoad + back, "/a?REGION=US", "A", "A (loading)"},
			{set("REGION", "B"), "/a?REGION=US", "A", "B (loading)"},
			{`failLoad();`, "/other", "A", "B"},
			{redraw, "/other", "A", "B"},
			{apply, "/other?REGION=B", "B", "B"},
			{back, "/other", "A", "A"},
			{back, "/a?REGION=US", "US", "US"},
		}},
		{"apply after a failed back", "/a?REGION=US", []step{
			{menu("Other"), "/other", "A", "A"},
			{holdLoad + back, "/a?REGION=US", "A", "A (loading)"},
			{`failLoad();`, "/other", "A", "A"},
			{apply, "/other?REGION=A", "A", "A"},
		}},
		{"values that fail to load", "/range?FROM=300", []step{
			{holdLoad + set("FROM", "500") + set("REGION", "US") + apply, "/range?FROM=300", "EU", "500 to 1000, 500, 1000, US (loading)"},
			{`failLoad();`, "/range?FROM=300", "EU", "300 to 1000, 300, 1000, EU"},
			{menu("A"), "/a", "EU", "EU"},
			{holdLoad + back, "/range?FROM=300", "EU", "EU (loading)"},
			{`failLoad();`, "/a", "EU", "EU"},
		}},
		{"back to other values", "/a?REGION=US", []step{
			{set("REGION", "EU") + apply, "/a?REGION=EU", "EU", "EU"},
			{holdLoad + back, "/a?REGION=US", "EU", "US (loading)"},
			{`failLoad();`, "/a?REGION=EU", "EU", "EU"},
			{holdLoad + back, "/a?REGION=US", "EU", "US (loading)"},
			{forward, "/a?REGION=EU", "EU", "EU"},
		}},
		{"edited but not applied in every type of field", "/fields", []step{
			{"", "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{editFields, "/fields", "n0", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31"},
			{redraw, "/fields", "n0", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31"},
			{menu("Fields"), "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{set("NOTE", "n1") + apply, "/fields?NOTE=n1&COUNT=5&DAY=2024-01-15&AT=2024-01-15T10%3A30", "n1", "n1, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{editFields, "/fields?NOTE=n1&COUNT=5&DAY=2024-01-15&AT=2024-01-15T10%3A30", "n1", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31"},
			{back, "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{set("NOTE", "") + apply, "/fields?COUNT=5&DAY=2024-01-15&AT=2024-01-15T10%3A30", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
		}},
		{"edited while the page loads", "/fields", []step{
			{holdLoad + menu("Fields"), "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, ,  (loading)"},
			{editFields, "/fields", "n0", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31 (loading)"},
			{`endLoad();`, "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{holdLoad + menu("Range"), "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, ,  (loading)"},
			{`endLoad();`, "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{holdLoad + menu("Range"), "/range", "EU", "100 to 1000, 100, 1000, EU (loading)"},
			{set("FROM", "300") + set("FROM_max", "500") + set("REGION", "US"), "/range", "EU", "300 to 500, 300, 500, US (loading)"},
			{`endLoad();`, "/range", "EU", "100 to 1000, 100, 1000, EU"},
		}},
		{"range that is moved but not applied", "/range", []step{
			{set("FROM", "700"), "/range", "EU", "700 to 1000, 700, 1000, EU"},
			{set("FROM_max", "800"), "/range", "EU", "700 to 800, 700, 800, EU"},
			{redraw, "/range", "EU", "700 to 800, 700, 800, EU"},
			{menu("Range"), "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{set("FROM_max", "800") + apply, "/range?FROM=100&FROM_max=800&REGION=EU", "EU", "100 to 800, 100, 800, EU"},
			{set("FROM", "200") + set("FROM_max", "300"), "/range?FROM=100&FROM_max=800&REGION=EU", "EU", "200 to 300, 200, 300, EU"},
			{back, "/range", "EU", "100 to 1000, 100, 1000, EU"},
		}},
		{"range sliders do not cross", "/range", []step{
			{set("FROM_max", "600") + set("FROM", "900"), "/range", "EU", "600 to 600, 600, 600, EU"},
			{redraw, "/range", "EU", "600 to 600, 600, 600, EU"},
			{menu("Range"), "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{set("FROM", "300") + set("FROM_max", "0"), "/range", "EU", "300 to 300, 300, 300, EU"},
			{redraw + apply, "/range?FROM=300&FROM_max=300&REGION=EU", "EU", "300 to 300, 300, 300, EU"},
		}},
		{"range without a min or a max", "/open", []step{
			{"", "/open", "", ", , 100, "},
			{apply, "/open?SIZE=100", "", ", , 100, "},
			{set("FROM", "250") + apply, "/open?FROM=250&SIZE=100", "", "250, , 100, "},
			{set("FROM_max", "900.5") + set("SIZE", "") + apply, "/open?FROM=250&FROM_max=900.5", "", "250, 900.5, 100, "},
			{set("FROM", "") + redraw, "/open?FROM=250&FROM_max=900.5", "", ", 900.5, 100, "},
			{apply, "/open?FROM_max=900.5&SIZE=100", "", ", 900.5, 100, "},
			{back, "/open?FROM=250&FROM_max=900.5", "", "250, 900.5, 100, "},
		}},
		{"required range without a min and a max", "/bounds", []step{
			{"", "/bounds", "", ", "},
			{set("FROM_max", "7") + apply, "/bounds", "", ", 7"},
			{set("FROM", "-5") + apply, "/bounds?FROM=-5&FROM_max=7", "", "-5, 7"},
		}},
		{"refused values of a range, no number and too high", "/range?FROM=abc&FROM_max=5000", []step{
			{"", "/range?FROM=abc&FROM_max=5000", "", "0 to 1000, 0, 1000, EU"},
			{apply, "/range?FROM=0&FROM_max=1000&REGION=EU", "EU", "0 to 1000, 0, 1000, EU"},
		}},
		{"range that ends above 100", "/range", []step{
			{"", "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{set("REGION", "US") + apply, "/range?FROM=100&FROM_max=1000&REGION=US", "US", "100 to 1000, 100, 1000, US"},
		}},
		{"range with another min and step after a click in the menu", "/range", []step{
			{menu("Steps"), "/steps", "EU", "100 to 1000, 100, 1000, EU"},
			{menu("Range"), "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{menu("Steps"), "/steps", "EU", "100 to 1000, 100, 1000, EU"},
			{back, "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{menu("Steps"), "/steps", "EU", "100 to 1000, 100, 1000, EU"},
			{apply, "/steps?FROM=100&FROM_max=1000&REGION=EU", "EU", "100 to 1000, 100, 1000, EU"},
		}},
		{"link with a range above 100", "/range?FROM=300&FROM_max=800", []step{
			{"", "/range?FROM=300&FROM_max=800", "EU", "300 to 800, 300, 800, EU"},
			{apply, "/range?FROM=300&FROM_max=800&REGION=EU", "EU", "300 to 800, 300, 800, EU"},
		}},
	}

	srv := serveSelectPages(t)
	defer srv.Close()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, done := a11yBrowser(t, srv.URL+tt.start, 1200)
			defer done()
			waitTrue(ctx, t, `!!(`+panelJS+`?.shadowRoot?.querySelector('.param-input, .param-check'))`)
			for i, s := range tt.steps {
				if s.do != "" {
					evalVoid(ctx, t, s.do)
				}
				want := fmt.Sprintf("%s | %s | %s", s.url, s.report, s.fields)
				var got string
				for deadline := time.Now().Add(5 * time.Second); got != want && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
					got = evalJS[string](ctx, t, `(() => {
						const root = `+panelJS+`.shadowRoot;
						const fields = [...root.querySelectorAll('.range-values, .param-input, .param-checks')].map(f =>
							f.matches('.param-checks') ? '[' + ([...f.querySelectorAll(':checked')].map(c => c.closest('label').textContent.trim()).join(' + ') || f.querySelector('p').textContent) + ']' :
							f.selectedOptions ? f.selectedOptions[0]?.textContent.trim() : f.value ?? [...f.querySelectorAll('.range-value')].map(l => l.textContent).join(' to '));
						return [location.pathname + location.search, document.querySelector('#r')?.textContent || '',
							fields.join(', ') + (root.querySelector('.apply-btn').disabled ? ' (loading)' : '')].join(' | ');
					})()`)
				}
				if got != want {
					t.Fatalf("step %d:\n got %s\nwant %s", i+1, got, want)
				}
			}
		})
	}
}

// A half typed number or date has no value, like a field that the page has no value for.
func TestIntegration_ControlPanelHalfTypedValue(t *testing.T) {
	srv := serveSelectPages(t)
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/fields", 1200)
	defer done()
	waitTrue(ctx, t, `!!(`+panelJS+`?.shadowRoot?.querySelector('.param-input'))`)
	for name, key := range map[string]string{"LIMIT": "-", "UNTIL": "1"} {
		field := panelJS + `.shadowRoot.getElementById('param-` + name + `')`
		evalVoid(ctx, t, field+`.focus()`)
		pressKey(ctx, t, key)
		waitTrue(ctx, t, field+`.validity.badInput`)
		rerenderPanel(ctx, t)
		if !evalJS[bool](ctx, t, field+`.validity.badInput`) {
			t.Errorf("%s: drawing the panel again removed the half typed value", name)
		}
		evalVoid(ctx, t, `document.querySelector('bino-serve-shell')._navigateTo('/fields')`)
		waitTrue(ctx, t, `!`+field+`.validity.badInput`)
	}
}

// The boxes of a list are a group with the name of the parameter. The error of
// a required list shows after Apply and goes with the first choice, by keyboard.
func TestIntegration_ControlPanelListLabels(t *testing.T) {
	srv := serveSelectPages(t)
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/lists", 1200)
	defer done()
	waitTrue(ctx, t, `!!(`+panelJS+`?.shadowRoot?.querySelector('.param-check'))`)
	state := func(step, want string) {
		t.Helper()
		evalVoid(ctx, t, panelJS+`.updateComplete`)
		got := evalJS[string](ctx, t, `(() => {
			const root = `+panelJS+`.shadowRoot;
			const texts = ids => (ids || '').split(' ').filter(Boolean).map(id => root.getElementById(id).textContent.trim()).join();
			const group = root.getElementById('param-REGION');
			return [group.getAttribute('role'), texts(group.getAttribute('aria-labelledby')), texts(group.getAttribute('aria-describedby')),
				group.closest('.param-group').classList.contains('missing')].join('|');
		})()`)
		if got != want {
			t.Errorf("%s: got %q, want %q", step, got, want)
		}
	}
	state("server missing", "group|REGION*|Enter a valid value.|true")
	evalVoid(ctx, t, panelJS+`.shadowRoot.querySelector('.param-check input').focus()`)
	pressKey(ctx, t, " ")
	state("chosen", "group|REGION*||false")
	pressKey(ctx, t, " ")
	pressKey(ctx, t, kb.Enter)
	state("applied without a choice", "group|REGION*|Enter a valid value.|false")
	pressKey(ctx, t, " ")
	pressKey(ctx, t, kb.Enter)
	waitTrue(ctx, t, `location.search === '?REGION=EU'`)
}
