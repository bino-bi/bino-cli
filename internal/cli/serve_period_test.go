package cli

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/serve"
)

// A visitor can choose the period. A text that is no period and a period without
// rows lead back to the form. Without a value of a visitor in it, a period
// without rows is an error page.
func TestServeServer_Period(t *testing.T) {
	unsetServeValueEnv(t)
	dataSet := "  query: SELECT unnest(['2025-01-31', '2026-01-31', '2026-02-28']) AS date, unnest([501, 601, 602]) AS ac1, 'r' AS category\n"
	srv, log := startServeProject(t, writeServeValueProject(t, `[{name: PERIOD, default: latest month}]`, "main",
		serveValueTable(dataSet+"  period: ${PERIOD:latest month}")))
	log.take() // the start
	for value, want := range map[string]struct {
		status     int
		has, hasNo []string
	}{
		"":                       {http.StatusOK, []string{"602"}, []string{"601", "501"}},
		"2026":                   {http.StatusOK, []string{"601", "602"}, []string{"501"}},
		"ytd 2026-01":            {http.StatusOK, []string{"601"}, []string{"602", "501"}},
		"2031-02":                {http.StatusBadRequest, nil, nil},
		"2026-02-28":             {http.StatusBadRequest, nil, nil},
		"2026') UNION SELECT --": {http.StatusBadRequest, nil, nil},
	} {
		for _, route := range serveValueRoutes {
			path := route
			if value != "" {
				path += "?PERIOD=" + url.QueryEscape(value)
			}
			got := serveGet(t, srv, path)
			if got.status != want.status {
				t.Errorf("%s: status %d, want %d", path, got.status, want.status)
			}
			var invalid []serve.InvalidParam
			if want.status == http.StatusBadRequest {
				invalid = []serve.InvalidParam{{Name: "PERIOD", Value: value, Reason: "The report cannot use this value."}}
			}
			if !slices.Equal(got.config.InvalidParams, invalid) {
				t.Errorf("%s: invalid %+v, want %+v", path, got.config.InvalidParams, invalid)
			}
		}
		if want.status == http.StatusOK {
			query := url.Values{}
			if value != "" {
				query.Set("PERIOD", value)
			}
			_, page := newServeTestServer(t, writeServeValueProject(t, `[{name: PERIOD, default: latest month}]`, "main",
				serveValueTable(dataSet+"  period: ${PERIOD:latest month}"))).get(t, "/", query)
			for _, text := range want.has {
				if !strings.Contains(page, text) {
					t.Errorf("%q: the page has no %s", value, text)
				}
			}
			for _, text := range want.hasNo {
				if strings.Contains(page, text) {
					t.Errorf("%q: the page has %s", value, text)
				}
			}
		}
	}
	if lines := log.take(); len(lines) != 0 {
		t.Errorf("a form is no failure, the log has:\n%s", strings.Join(lines, "\n"))
	}

	srv, log = startServeProject(t, writeServeValueProject(t, `[{name: NOTE, optional: true}]`, "main", serveValueTable(dataSet+"  period: 2031")))
	log.take()
	if got := serveGet(t, srv, "/"); got.status != http.StatusInternalServerError || strings.Contains(got.body, "2031") {
		t.Errorf("status %d, want the error page without the reason", got.status)
	}
	if lines := strings.Join(log.take(), "\n"); !strings.Contains(lines, "period 2031 has no rows") {
		t.Errorf("log %q", lines)
	}
}

// Another value of the visitor in the DataSet can also leave no rows or no
// actuals, so the form names it next to the period. When the visitor does not
// set the period, it is an error page.
func TestServeServer_PeriodWithAnotherValue(t *testing.T) {
	unsetServeValueEnv(t)
	srv, log := startServeProject(t, writeServeValueProject(t, `[{name: PERIOD, default: latest month}, {name: REGION, default: North}]`, "main",
		serveValueTable("  query: SELECT * FROM (SELECT unnest(['North', 'North', 'Plan']) AS category, unnest(['2025-01-31', '2026-01-31', '2026-02-28']) AS date, unnest([501, 601, NULL]) AS ac1) WHERE category = '${REGION:North}'\n  period: ${PERIOD:latest month}")))
	log.take() // the start
	for query, want := range map[string]struct {
		status  int
		invalid []string
	}{
		"PERIOD=2025":             {http.StatusOK, nil},
		"PERIOD=2024":             {http.StatusBadRequest, []string{"PERIOD"}},
		"PERIOD=2026&REGION=Plan": {http.StatusOK, nil},
		"PERIOD=ytd&REGION=Plan":  {http.StatusBadRequest, []string{"PERIOD", "REGION"}},
		"PERIOD=2026&REGION=XX":   {http.StatusBadRequest, []string{"PERIOD", "REGION"}},
		"REGION=XX":               {http.StatusInternalServerError, nil},
	} {
		got := serveGet(t, srv, "/?"+query)
		var invalid []string
		for _, p := range got.config.InvalidParams {
			invalid = append(invalid, p.Name)
		}
		if got.status != want.status || !slices.Equal(invalid, want.invalid) {
			t.Errorf("%s: status %d, invalid %v, want %v", query, got.status, invalid, want)
		}
		if lines := log.take(); (len(lines) > 0) != (want.status == http.StatusInternalServerError) {
			t.Errorf("%s: log %q", query, lines)
		}
	}
}
