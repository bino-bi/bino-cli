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

// serveSelectPages serves the routes of the filter tests. The report of a page is the
// value of REGION, YEAR and NOTE that the server used, so a test can compare it
// with the value that the filter shows.
func serveSelectPages(t *testing.T, layout string) *httptest.Server {
	t.Helper()
	selectParam := func(name, def string, values ...string) config.LiveQueryParamSpec {
		// The DataSet does not exist. So any value is allowed, and the filter shows the items.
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
		"/must":   {Title: "Must", QueryParams: []config.LiveQueryParamSpec{list("REGION", false, "EU")}},
		"/failed": {Title: "Failed", Language: "de", QueryParams: []config.LiveQueryParamSpec{failed}},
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
		"/whole": {Title: "Whole", QueryParams: []config.LiveQueryParamSpec{
			{Name: "FROM", Type: "number_range", Options: &config.LiveQueryParamOptions{Min: f64(0), Max: f64(500)}},
		}},
		"/fields": {Title: "Fields", QueryParams: []config.LiveQueryParamSpec{
			field("NOTE", "string", "n0"), field("COUNT", "number", "5"), field("DAY", "date", "2024-01-15"), field("AT", "date_time", "2024-01-15T10:30"),
			{Name: "LIMIT", Type: "number", Optional: true}, {Name: "UNTIL", Type: "date", Optional: true},
		}},
	}
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Shell: config.ShellSpec{Layout: layout}, Routes: routes}}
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
				_, _ = w.Write(serve.BuildMissingParamsHTML(artefact, path, route, r.URL.RawQuery, nil, got.MissingNames, got.Invalid, options, ""))
				return
			}
			report := strings.ReplaceAll(got.Params["REGION"]+got.Params["YEAR"]+got.Params["NOTE"], "\x00", "+")
			contextHTML := `<bn-context><p id="r">` + html.EscapeString(report) + `</p></bn-context>`
			_, _ = w.Write(serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(contextHTML), artefact, path, route, r.URL.RawQuery, nil, options, time.Time{}, ""))
		})
	}
	return httptest.NewServer(mux)
}

const (
	filtersJS = serveShellJS + `.querySelector('bino-filters')`
	menuJS    = serveShellJS + `.querySelector('bino-menu').shadowRoot`
	statusJS  = serveShellJS + `.querySelector('bino-status').shadowRoot`

	allFiltersJS = `[...` + filtersJS + `.shadowRoot.querySelectorAll('bino-filter')]`
	activeJS     = menuJS + `.querySelector('[aria-current] .title')?.textContent`
	// serveStartedJS is true as soon as the shell has drawn its parts.
	serveStartedJS = `!!document.querySelector('bino-serve-shell')?.shadowRoot?.querySelector('bino-menu')?.shadowRoot?.querySelector('a')`
	loadedJS       = serveOutletJS + `.getAttribute('aria-busy') === 'false'`

	// filterTextsJS is what each filter shows: the pressed buttons, the text of a
	// button with a list, or the values of its fields. Sliders have their label
	// first. A filter with more than one value stands in brackets.
	filterTextsJS = allFiltersJS + `.map(filter => {
		const root = filter.shadowRoot, side = root.querySelector('.side')?.textContent, picker = root.querySelector('.picker b');
		const text = picker ? picker.textContent
			: filter.param.type === 'select' ? [...root.querySelectorAll('[aria-pressed=true]')].map(b => b.textContent.trim()).join(' + ') || side
			: [root.querySelector('.sliders') && side, ...[...root.querySelectorAll('input')].map(i => i.value)].filter(t => t != null).join(', ');
		return filter.param.multiple ? '[' + text + ']' : text;
	}).join(', ')`
)

// filterJS is the shadow root of the filter with this name.
func filterJS(name string) string {
	return allFiltersJS + `.find(f => f.param.name === '` + name + `').shadowRoot`
}

// controlJS is the field with this name in the address.
func controlJS(name string) string {
	return filterJS(strings.TrimSuffix(name, "_max")) + `.querySelector('[name=` + name + `]')`
}

// pickJS clicks a value of a select.
func pickJS(name, value string) string {
	return `[...` + filterJS(name) + `.querySelectorAll('button[value]')].find(b => b.value === "` + value + `").click();`
}

// typeJS is what a key in a field or the way of a slider does. sendJS is the end
// of it: Enter, or the pointer goes up.
func typeJS(name, value string) string {
	return `(el => { el.value = '` + value + `'; el.dispatchEvent(new Event('input', {bubbles: true, composed: true})); })(` + controlJS(name) + `);`
}

func sendJS(name string) string {
	return controlJS(name) + `.dispatchEvent(new Event('change', {bubbles: true}));`
}

// removeJS takes a filter away in the bar.
func removeJS(chip string) string {
	return serveShellJS + `.querySelector('bino-chips').shadowRoot.querySelector('[aria-label="Remove ` + chip + `"]').click();`
}

func clickRouteJS(title string) string {
	return `[...` + menuJS + `.querySelectorAll('a')].find(a => a.querySelector('.title').textContent === '` + title + `').click();`
}

const (
	// fullRangeJS is the button below the sliders of FROM.
	fullRangeJS = filtersJS + `.shadowRoot.querySelector('bino-filter').shadowRoot.querySelector('.sliders ~ .link')`

	resetJS = serveShellJS + `.querySelector('bino-chips').shadowRoot.querySelector('.link').click();`
	// redrawJS draws the filters again, as a change of another one does.
	redrawJS = `(async () => { for (const f of [` + filtersJS + `, ...` + allFiltersJS + `]) { f.requestUpdate(); await f.updateComplete; } })();`
	// The next load waits until endLoad or failLoad is called.
	holdLoadJS = `(() => { const f = window.fetch; window.fetch = (...args) => new Promise((ok, fail) => {
		window.endLoad = () => { window.fetch = f; ok(f(...args)); };
		window.failLoad = () => { window.fetch = f; fail(new Error('test')); }; }); })();`
)

func TestIntegration_ServeFilters(t *testing.T) {
	const back, forward = `history.back();`, `history.forward();`
	set := func(name, value string) string { return typeJS(name, value) + sendJS(name) }
	var typeAll, sendAll string
	for _, f := range [][2]string{{"NOTE", "zz"}, {"COUNT", "7"}, {"DAY", "2025-02-20"}, {"AT", "2025-02-20T08:00"}, {"LIMIT", "3"}, {"UNTIL", "2025-12-31"}} {
		typeAll += typeJS(f[0], f[1])
		sendAll += sendJS(f[0])
	}

	// fields is what the filters show, see filterTextsJS.
	type step struct{ do, url, report, fields string }
	tests := []struct {
		name  string
		start string
		steps []step
	}{
		{"back and forward", "/a", []step{
			{"", "/a", "EU", "EU"},
			{pickJS("REGION", "US"), "/a?REGION=US", "US", "US"},
			{back, "/a", "EU", "EU"},
			{forward, "/a?REGION=US", "US", "US"},
			{back, "/a", "EU", "EU"},
		}},
		{"route with another list", "/years?YEAR=2025", []step{
			{"", "/years?YEAR=2025", "2025", "2025"},
			{clickRouteJS("A"), "/a", "EU", "EU"},
			{pickJS("REGION", "US"), "/a?REGION=US", "US", "US"},
			{clickRouteJS("Years"), "/years", "", "No selection"},
			{back, "/a?REGION=US", "US", "US"},
			{back, "/a", "EU", "EU"},
			{back, "/years?YEAR=2025", "2025", "2025"},
		}},
		{"route with the same name", "/a", []step{
			{pickJS("REGION", "US"), "/a?REGION=US", "US", "US"},
			{clickRouteJS("B"), "/b?REGION=US", "US", "US"},
			{pickJS("REGION", "EU"), "/b?REGION=EU", "EU", "EU"},
			{clickRouteJS("List"), "/list?REGION=EU", "EU", "[EU], No selection"},
			{pickJS("YEAR", "2024"), "/list?REGION=EU&YEAR=2024", "EU2024", "[EU], 2024"},
			{clickRouteJS("A"), "/a?REGION=EU", "EU", "EU"},
			{back, "/list?REGION=EU&YEAR=2024", "EU2024", "[EU], 2024"},
		}},
		{"value that is not in the list", "/a?REGION=XX", []step{
			{"", "/a?REGION=XX", "XX", "XX (not in the list)"},
			{clickRouteJS("A"), "/a?REGION=XX", "XX", "XX (not in the list)"},
			{pickJS("REGION", "US"), "/a?REGION=US", "US", "US"},
			{back, "/a?REGION=XX", "XX", "XX (not in the list)"},
			{resetJS, "/a", "EU", "EU"},
			{back, "/a?REGION=XX", "XX", "XX (not in the list)"},
		}},
		{"empty value of a select, the page uses the default", "/static?REGION=", []step{
			{"", "/static?REGION=", "EU", "EU"},
			{pickJS("REGION", "US"), "/static?REGION=US", "US", "US"},
			{back, "/static?REGION=", "EU", "EU"},
		}},
		{"empty value of a select with a DataSet, the page uses it", "/other?REGION=", []step{
			{"", "/other?REGION=", "", "No selection"},
		}},
		{"empty value in every type of field", "/fields?NOTE=&COUNT=&DAY=&AT=&LIMIT=&UNTIL=", []step{
			{"", "/fields?NOTE=&COUNT=&DAY=&AT=&LIMIT=&UNTIL=", "", ", 5, 2024-01-15, 2024-01-15T10:30, , "},
		}},
		{"empty value of a range", "/range?FROM=&FROM_max=", []step{
			{"", "/range?FROM=&FROM_max=", "EU", "100 to 1000, 100, 1000, EU"},
		}},
		{"a pick stays until the page has all it needs", "/need", []step{
			{"", "/need", "", "Please choose, Please choose"},
			{pickJS("REGION", "US"), "/need", "", "US, Please choose"},
			{redrawJS, "/need", "", "US, Please choose"},
			{pickJS("YEAR", "2025"), "/need?REGION=US&YEAR=2025", "US2025", "US, 2025"},
			{back, "/need", "", "Please choose, Please choose"},
			{pickJS("REGION", "US"), "/need", "", "US, Please choose"},
			{clickRouteJS("A"), "/a?REGION=US", "US", "US"},
		}},
		{"list with a default", "/list", []step{
			{"", "/list", "EU+a & b", "[EU + a & b], No selection"},
			{pickJS("REGION", "O'Brien"), "/list?REGION=EU&REGION=O%27Brien&REGION=a+%26+b", "EU+O'Brien+a & b", "[EU + O'Brien + a & b], No selection"},
			{pickJS("REGION", "EU"), "/list?REGION=O%27Brien&REGION=a+%26+b", "O'Brien+a & b", "[O'Brien + a & b], No selection"},
			{pickJS("REGION", "O'Brien") + pickJS("REGION", "a & b"), "/list?REGION=", "", "[No selection], No selection"},
			{pickJS("YEAR", "2025"), "/list?REGION=&YEAR=2025", "2025", "[No selection], 2025"},
			{pickJS("REGION", "EU"), "/list?REGION=EU&YEAR=2025", "EU2025", "[EU], 2025"},
			{pickJS("YEAR", "2025"), "/list?REGION=EU", "EU", "[EU], No selection"},
			{resetJS, "/list", "EU+a & b", "[EU + a & b], No selection"},
			{back, "/list?REGION=EU", "EU", "[EU], No selection"},
		}},
		{"list with a default that always counts", "/must", []step{
			{pickJS("REGION", "EU"), "/must", "EU", "[EU]"},
			{pickJS("REGION", "O'Brien"), "/must?REGION=EU&REGION=O%27Brien", "EU+O'Brien", "[EU + O'Brien]"},
			{pickJS("REGION", "EU"), "/must?REGION=O%27Brien", "O'Brien", "[O'Brien]"},
			{pickJS("REGION", "O'Brien"), "/must", "EU", "[EU]"},
		}},
		{"last value of a list, taken away in the bar", "/list?REGION=EU", []step{
			{removeJS("REGION: EU"), "/list?REGION=", "", "[No selection], No selection"},
			{removeJS("REGION: No selection"), "/list", "EU+a & b", "[EU + a & b], No selection"},
		}},
		{"required list and optional list", "/lists", []step{
			{"", "/lists", "", "[No selection], [No selection]"},
			{pickJS("NOTE", "EU"), "/lists", "", "[No selection], [EU]"},
			{pickJS("REGION", "EU") + pickJS("NOTE", "EU"), "/lists?REGION=EU&NOTE=", "EU", "[EU], [No selection]"},
			{pickJS("REGION", "EU"), "/lists?REGION=EU&NOTE=", "EU", "[No selection], [No selection]"},
		}},
		{"optional list that nobody changed", "/lists?REGION=EU", []step{
			{pickJS("REGION", "O'Brien"), "/lists?REGION=EU&REGION=O%27Brien", "EU+O'Brien", "[EU + O'Brien], [No selection]"},
		}},
		{"list with values that are not in it", "/list?REGION=XX&REGION=EU&REGION=XX", []step{
			{"", "/list?REGION=XX&REGION=EU&REGION=XX", "EU+XX", "[XX (not in the list) + EU], No selection"},
			{pickJS("REGION", "EU"), "/list?REGION=XX", "XX", "[XX (not in the list)], No selection"},
			{back, "/list?REGION=XX&REGION=EU&REGION=XX", "EU+XX", "[XX (not in the list) + EU], No selection"},
			{pickJS("REGION", "XX"), "/list?REGION=EU", "EU", "[EU], No selection"},
		}},
		{"list without its options", "/failed?REGION=XX&REGION=EU", []step{
			{"", "/failed?REGION=XX&REGION=EU", "EU+XX", "[XX + EU]"},
		}},
		{"select right after a moved range", "/range", []step{
			{set("FROM", "400") + pickJS("REGION", "US"), "/range?FROM=400&FROM_max=1000&REGION=US", "US", "400 to 1000, 400, 1000, US"},
			{back, "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{forward, "/range?FROM=400&FROM_max=1000&REGION=US", "US", "400 to 1000, 400, 1000, US"},
		}},
		{"back that loads and then fails", "/a", []step{
			{clickRouteJS("Other"), "/other", "A", "A"},
			{holdLoadJS + back, "/a", "A", "A (loading)"},
			{pickJS("REGION", "B"), "/a", "A", "B (loading)"},
			{`failLoad();`, "/other", "A", "A"},
			{redrawJS, "/other", "A", "A"},
			{pickJS("REGION", "B"), "/other?REGION=B", "B", "B"},
			{back, "/other", "A", "A"},
			{back, "/a", "EU", "EU"},
		}},
		// The filters are still those of the old route, and the menu shows the new one.
		{"filters while another route loads", "/range", []step{
			{holdLoadJS + clickRouteJS("Steps"), "/range", "EU", "100 to 1000, 100, 1000, EU (loading)"},
			{set("FROM", "400"), "/range", "EU", "400 to 1000, 400, 1000, EU (loading)"},
			{pickJS("REGION", "US"), "/range", "EU", "400 to 1000, 400, 1000, US (loading)"},
			{`endLoad();`, "/steps?FROM=400&FROM_max=1000&REGION=US", "US", "400 to 1000, 400, 1000, US"},
			{holdLoadJS + clickRouteJS("A"), "/steps?FROM=400&FROM_max=1000&REGION=US", "US", "400 to 1000, 400, 1000, US (loading)"},
			{resetJS, "/steps?FROM=400&FROM_max=1000&REGION=US", "US", "100 to 1000, 100, 1000, EU (loading)"},
			{`endLoad();`, "/a", "EU", "EU"},
			{holdLoadJS + clickRouteJS("Years"), "/a", "EU", "EU (loading)"},
			{pickJS("REGION", "US"), "/a", "EU", "US (loading)"}, // the new route does not have it
			{`endLoad();`, "/years", "", "No selection"},
			{holdLoadJS + clickRouteJS("List"), "/years", "", "No selection (loading)"},
			{pickJS("YEAR", "2024"), "/years", "", "2024 (loading)"},
			{`failLoad();`, "/years", "", "No selection"},
		}},
		{"values that fail to load", "/range?FROM=300", []step{
			{holdLoadJS + set("FROM", "500") + pickJS("REGION", "US"), "/range?FROM=300", "EU", "500 to 1000, 500, 1000, US (loading)"},
			{`failLoad();`, "/range?FROM=300", "EU", "300 to 1000, 300, 1000, EU"},
			{clickRouteJS("A"), "/a", "EU", "EU"},
			{holdLoadJS + back, "/range?FROM=300", "EU", "EU (loading)"},
			{`failLoad();`, "/a", "EU", "EU"},
		}},
		{"back to other values", "/a?REGION=US", []step{
			{pickJS("REGION", "EU"), "/a?REGION=EU", "EU", "EU"},
			{holdLoadJS + back, "/a?REGION=US", "EU", "US (loading)"},
			{`failLoad();`, "/a?REGION=EU", "EU", "EU"},
			{holdLoadJS + back, "/a?REGION=US", "EU", "US (loading)"},
			{forward, "/a?REGION=EU", "EU", "EU"},
		}},
		{"typed in every type of field", "/fields", []step{
			{"", "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{typeAll, "/fields", "n0", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31"},
			{redrawJS, "/fields", "n0", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31"},
			{clickRouteJS("Fields"), "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{set("NOTE", "n1"), "/fields?NOTE=n1", "n1", "n1, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{typeAll, "/fields?NOTE=n1", "n1", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31"},
			{back, "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
			{typeAll + sendAll, "/fields?NOTE=zz&COUNT=7&DAY=2025-02-20&AT=2025-02-20T08%3A00&LIMIT=3&UNTIL=2025-12-31", "zz", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31"},
			{set("NOTE", "") + set("DAY", "") + set("UNTIL", ""), "/fields?COUNT=7&AT=2025-02-20T08%3A00&LIMIT=3", "n0", "n0, 7, 2024-01-15, 2025-02-20T08:00, 3, "},
		}},
		{"a date on the way to its year", "/fields", []step{
			{set("DAY", "0002-02-20"), "/fields", "n0", "n0, 5, 0002-02-20, 2024-01-15T10:30, , "},
			{set("DAY", "2025-02-20"), "/fields?DAY=2025-02-20", "n0", "n0, 5, 2025-02-20, 2024-01-15T10:30, , "},
		}},
		{"typed while the page loads", "/fields", []step{
			{holdLoadJS + clickRouteJS("Fields"), "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, ,  (loading)"},
			{typeAll, "/fields", "n0", "zz, 7, 2025-02-20, 2025-02-20T08:00, 3, 2025-12-31 (loading)"},
			{`endLoad();`, "/fields", "n0", "n0, 5, 2024-01-15, 2024-01-15T10:30, , "},
			// The change of another filter leaves it alone.
			{holdLoadJS + set("NOTE", "n1") + typeJS("COUNT", "7"), "/fields", "n0", "n1, 7, 2024-01-15, 2024-01-15T10:30, ,  (loading)"},
			{`endLoad();`, "/fields?NOTE=n1", "n1", "n1, 7, 2024-01-15, 2024-01-15T10:30, , "},
			{sendJS("COUNT"), "/fields?NOTE=n1&COUNT=7", "n1", "n1, 7, 2024-01-15, 2024-01-15T10:30, , "},
			{holdLoadJS + clickRouteJS("Range"), "/fields?NOTE=n1&COUNT=7", "n1", "n1, 7, 2024-01-15, 2024-01-15T10:30, ,  (loading)"},
			{`endLoad();`, "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{holdLoadJS + clickRouteJS("Range"), "/range", "EU", "100 to 1000, 100, 1000, EU (loading)"},
			{typeJS("FROM", "300") + typeJS("FROM_max", "500"), "/range", "EU", "300 to 500, 300, 500, EU (loading)"},
			{`endLoad();`, "/range", "EU", "100 to 1000, 100, 1000, EU"},
		}},
		{"range that moves", "/range", []step{
			{typeJS("FROM", "700"), "/range", "EU", "700 to 1000, 700, 1000, EU"},
			{typeJS("FROM_max", "800"), "/range", "EU", "700 to 800, 700, 800, EU"},
			{redrawJS, "/range", "EU", "700 to 800, 700, 800, EU"},
			{clickRouteJS("Range"), "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{set("FROM_max", "800"), "/range?FROM=100&FROM_max=800", "EU", "100 to 800, 100, 800, EU"},
			{typeJS("FROM", "200") + typeJS("FROM_max", "300"), "/range?FROM=100&FROM_max=800", "EU", "200 to 300, 200, 300, EU"},
			{back, "/range", "EU", "100 to 1000, 100, 1000, EU"},
		}},
		{"range sliders do not cross", "/range", []step{
			{typeJS("FROM_max", "600") + typeJS("FROM", "900"), "/range", "EU", "600 to 600, 600, 600, EU"},
			{redrawJS, "/range", "EU", "600 to 600, 600, 600, EU"},
			{clickRouteJS("Range"), "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{typeJS("FROM", "300") + typeJS("FROM_max", "0"), "/range", "EU", "300 to 300, 300, 300, EU"},
			{redrawJS + sendJS("FROM_max"), "/range?FROM=300&FROM_max=300", "EU", "300 to 300, 300, 300, EU"},
		}},
		{"range without a min or a max", "/open", []step{
			{"", "/open", "", ", , 100, "},
			{set("FROM", "250"), "/open?FROM=250", "", "250, , 100, "},
			{set("FROM_max", "900.5") + set("SIZE", ""), "/open?FROM=250&FROM_max=900.5", "", "250, 900.5, 100, "},
			{typeJS("FROM", "") + redrawJS, "/open?FROM=250&FROM_max=900.5", "", ", 900.5, 100, "},
			{sendJS("FROM"), "/open?FROM_max=900.5", "", ", 900.5, 100, "},
			{back, "/open?FROM=250&FROM_max=900.5", "", "250, 900.5, 100, "},
		}},
		{"required range without a min and a max", "/bounds", []step{
			{"", "/bounds", "", ", "},
			{set("FROM_max", "7"), "/bounds", "", ", 7"},
			{set("FROM", "-5"), "/bounds?FROM=-5&FROM_max=7", "", "-5, 7"},
		}},
		{"required range with its full range", "/whole", []step{
			{"", "/whole", "", "0 to 500, 0, 500"},
			{fullRangeJS + `.click();`, "/whole?FROM=0&FROM_max=500", "", "0 to 500, 0, 500"},
			{set("FROM", "20"), "/whole?FROM=20&FROM_max=500", "", "20 to 500, 20, 500"},
		}},
		{"required range with a part of it", "/whole", []step{
			{set("FROM_max", "300"), "/whole?FROM=0&FROM_max=300", "", "0 to 300, 0, 300"},
		}},
		{"refused values of a range, no number and too high", "/range?FROM=abc&FROM_max=5000", []step{
			{"", "/range?FROM=abc&FROM_max=5000", "", "0 to 1000, 0, 1000, EU"},
			{set("FROM", "20"), "/range?FROM=20&FROM_max=1000", "EU", "20 to 1000, 20, 1000, EU"},
		}},
		{"range that ends above 100", "/range", []step{
			{"", "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{pickJS("REGION", "US"), "/range?REGION=US", "US", "100 to 1000, 100, 1000, US"},
		}},
		{"range with another min and step after a click in the menu", "/range", []step{
			{clickRouteJS("Steps"), "/steps", "EU", "100 to 1000, 100, 1000, EU"},
			{clickRouteJS("Range"), "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{clickRouteJS("Steps"), "/steps", "EU", "100 to 1000, 100, 1000, EU"},
			{back, "/range", "EU", "100 to 1000, 100, 1000, EU"},
			{set("FROM", "430"), "/range?FROM=430&FROM_max=1000", "EU", "430 to 1000, 430, 1000, EU"},
			{clickRouteJS("Steps"), "/steps?FROM=430&FROM_max=1000", "EU", "430 to 1000, 430, 1000, EU"},
		}},
		{"link with a range above 100", "/range?FROM=300&FROM_max=800", []step{
			{"", "/range?FROM=300&FROM_max=800", "EU", "300 to 800, 300, 800, EU"},
			{pickJS("REGION", "US"), "/range?FROM=300&FROM_max=800&REGION=US", "US", "300 to 800, 300, 800, US"},
		}},
	}

	srv := serveSelectPages(t, "sidebar")
	defer srv.Close()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, done := a11yBrowser(t, srv.URL+tt.start, 1200)
			defer done()
			waitTrue(ctx, t, serveStartedJS)
			for i, s := range tt.steps {
				if s.do != "" {
					evalVoid(ctx, t, s.do)
				}
				want := fmt.Sprintf("%s | %s | %s", s.url, s.report, s.fields)
				var got string
				for deadline := time.Now().Add(5 * time.Second); got != want && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
					got = evalJS[string](ctx, t, `[location.pathname + location.search, document.querySelector('#r')?.textContent || '',
						`+filterTextsJS+` + (`+loadedJS+` ? '' : ' (loading)')].join(' | ')`)
				}
				if got != want {
					t.Fatalf("step %d:\n got %s\nwant %s", i+1, got, want)
				}
			}
		})
	}
}

// The button for the full range is there only while the page needs a range.
func TestIntegration_ServeFiltersFullRange(t *testing.T) {
	srv := serveSelectPages(t, "sidebar")
	defer srv.Close()
	ctx, _ := a11yBrowser(t, srv.URL+"/whole", 1200)
	waitTrue(ctx, t, serveStartedJS)
	checkText(ctx, t, "text of the filter", filterJS("FROM")+`.querySelector('.error').textContent`, "Choose a range.")
	evalVoid(ctx, t, fullRangeJS+`.focus()`)
	pressKey(ctx, t, "\r")
	waitTrue(ctx, t, `location.search === '?FROM=0&FROM_max=500' && !!document.querySelector('#r') && `+loadedJS)
	time.Sleep(100 * time.Millisecond)
	if !evalJS[bool](ctx, t, `!`+fullRangeJS+` && !`+filterJS("FROM")+`.querySelector('.error') && `+deepActive+` === `+controlJS("FROM")) {
		t.Errorf("the button or the text is still there, or the focus is not on the slider but on %s", evalJS[string](ctx, t, deepActive+`.outerHTML.slice(0, 60)`))
	}
}

// A half typed number or date has no value, like a field that the page has no value for.
func TestIntegration_ServeFiltersHalfTypedValue(t *testing.T) {
	srv := serveSelectPages(t, "sidebar")
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/fields", 1200)
	defer done()
	waitTrue(ctx, t, serveStartedJS)
	for _, tt := range [][3]string{{"LIMIT", "-", `document.querySelector('bino-serve-shell')._navigateTo('/fields')`}, {"UNTIL", "1", resetJS}} {
		name, key, clearJS := tt[0], tt[1], tt[2]
		field := controlJS(name)
		errorText := filterJS(name) + `.querySelector('.error')?.textContent`
		stays := func(when string) {
			t.Helper()
			if !evalJS[bool](ctx, t, field+`.validity.badInput`) {
				t.Errorf("%s: %s removed the half typed value", name, when)
			}
		}
		evalVoid(ctx, t, field+`.focus()`)
		pressKey(ctx, t, key)
		waitTrue(ctx, t, field+`.validity.badInput`)
		evalVoid(ctx, t, redrawJS)
		stays("drawing the filters again")
		if got := evalJS[string](ctx, t, errorText+` || ''`); got != "" {
			t.Errorf("%s: the error %q shows while the reader types", name, got)
		}
		evalVoid(ctx, t, typeJS("NOTE", "for "+name)+sendJS("NOTE"))
		waitTrue(ctx, t, loadedJS+` && document.querySelector('#r').textContent === 'for `+name+`'`)
		stays("the change of another filter")
		evalVoid(ctx, t, field+`.blur()`)
		waitTrue(ctx, t, errorText+` === 'Enter a valid value.' && `+field+`.getAttribute('aria-invalid') === 'true'`)
		evalVoid(ctx, t, clearJS)
		waitTrue(ctx, t, `!`+field+`.validity.badInput && !`+errorText)
	}
}

// A date that has a value is one with each key. The field keeps the focus until
// the whole date is typed.
func TestIntegration_ServeFiltersTypedDate(t *testing.T) {
	srv := serveSelectPages(t, "sidebar")
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/fields", 1200)
	defer done()
	waitTrue(ctx, t, serveStartedJS)
	for _, tt := range [][3]string{{"DAY", "05172027", "2027-05-17"}, {"AT", "05172027", "2027-05-17T10:30"}} {
		field := controlJS(tt[0])
		evalVoid(ctx, t, field+`.focus()`)
		for _, key := range tt[1] {
			pressKey(ctx, t, string(key))
			waitTrue(ctx, t, loadedJS)
		}
		if got := evalJS[string](ctx, t, field+`.value + ' ' + (`+deepActive+` === `+field+`)`); got != tt[2]+" true" {
			t.Errorf("%s: value and focus after typing = %s, want %s true", tt[0], got, tt[2])
		}
		waitTrue(ctx, t, `new URLSearchParams(location.search).get('`+tt[0]+`') === '`+tt[2]+`'`)
	}
}

// A chip says what the address says.
func TestIntegration_ServeFiltersChipTexts(t *testing.T) {
	srv := serveSelectPages(t, "sidebar")
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/open?FROM=1.5", 1200)
	defer done()
	waitTrue(ctx, t, serveStartedJS)
	for _, tt := range [][2]string{
		{"/open?FROM=1.5", "FROM: from 1.5"},
		{"/open?FROM_max=5", "FROM: to 5"},
		{"/open?FROM=1.5&FROM_max=5", "FROM: 1.5 to 5"},
		{"/fields?DAY=2024-02-29&AT=2024-02-29T10:30", "DAY: 29 Feb 2024, AT: 29 Feb 2024, 10:30"},
		{"/fields?DAY=2026-02-30&AT=2026-02-30T10:30", "DAY: 2026-02-30, AT: 2026-02-30T10:30"}, // the browser makes 2 March of it
	} {
		navigate(ctx, t, tt[0])
		waitTrue(ctx, t, loadedJS)
		checkText(ctx, t, tt[0], chipTextsJS, tt[1])
	}
}

// The buttons of a list are a group with the name of the parameter. The error of
// a required list goes with the first choice, by keyboard.
func TestIntegration_ServeFiltersListLabels(t *testing.T) {
	srv := serveSelectPages(t, "sidebar")
	defer srv.Close()
	ctx, done := a11yBrowser(t, srv.URL+"/lists", 1200)
	defer done()
	waitTrue(ctx, t, serveStartedJS)
	state := func(step, want string) {
		t.Helper()
		evalVoid(ctx, t, redrawJS)
		got := evalJS[string](ctx, t, `(() => {
			const root = `+filterJS("REGION")+`;
			const texts = ids => (ids || '').split(' ').filter(Boolean).map(id => root.getElementById(id).textContent.trim()).join();
			const group = root.getElementById('param-REGION');
			// The star is hidden from a screen reader, so there is a word for it.
			root.querySelectorAll('[aria-hidden]').forEach(el => el.replaceChildren());
			return [group.getAttribute('role'), texts(group.getAttribute('aria-labelledby')), texts(group.getAttribute('aria-describedby')),
				group.querySelectorAll('[aria-pressed=true]').length].join('|');
		})()`)
		if got != want {
			t.Errorf("%s: got %q, want %q", step, got, want)
		}
	}
	state("server missing", "group|REGION (required)|Choose a value.|0")
	evalVoid(ctx, t, filterJS("REGION")+`.querySelector('button').focus()`)
	pressKey(ctx, t, " ")
	state("chosen", "group|REGION (required)||1")
	pressKey(ctx, t, " ")
	state("taken back", "group|REGION (required)|Choose a value.|0")
	pressKey(ctx, t, kb.Enter)
	waitTrue(ctx, t, `location.search === '?REGION=EU'`)
}
