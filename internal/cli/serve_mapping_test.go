package cli

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/pkg/duckdb"
)

// A visitor can choose a value in the where of a mapping. It is one value of the
// data, whatever is in it. One that the column cannot have leads back to the
// form, and the value of the author is an error page.
func TestServeServer_MappingConditions(t *testing.T) {
	unsetServeValueEnv(t)
	const (
		source = "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: typed }\nspec:\n  type: inline\n  content:\n" +
			"    - { k: Nord, n: 5, d: 2026-01-31, v: 501 }\n    - { k: EU, n: 7, d: 2026-02-28, v: 602 }\n---\n"
		params = `[{name: V, default: "%s"}]`
	)
	attacks := []string{`Nord' OR '1'='1`, `Nord'; DROP TABLE typed; --`, `Nord"; DROP TABLE typed; --`, "Nord */ OR true /*", "Nord\x00"}
	for column, test := range map[string]struct {
		author, sent string // both are in the data
		unfit        []string
	}{
		"k": {"Nord", "EU", nil},
		"n": {"5", "7", []string{"x", "7.5", "0x7g"}},
		"d": {"2026-01-31", "2026-02-28", []string{"x", "28.02.2026", "7"}},
	} {
		for form, condition := range map[string]string{
			"value": "${V:%s}", "list": "[\"${V:%s}\"]", "not": "{ not: [\"${V:%s}\"] }", "range": "{ from: \"${V:%s}\", to: \"${V:%s}\" }",
		} {
			condition = strings.ReplaceAll(condition, "%s", test.author)
			where := "{ " + column + ": " + condition + " }"
			for place, spec := range map[string]string{
				"where":  "source: typed\n%[1]swhere: " + where + "\n%[1]smapping: { category: k, ac1: v }\n",
				"slot":   "source: typed\n%[1]smapping: { category: k, ac1: { column: v, where: " + where + " } }\n",
				"negate": "source: typed\n%[1]smapping: { category: k, ac1: { column: v, negate: " + where + " } }\n",
			} {
				named := serveValueTable("  " + strings.ReplaceAll(spec, "%[1]s", "  "))
				inline := serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Table\n      spec:\n        dataset:\n          "+strings.ReplaceAll(spec, "%[1]s", "          "))
				for where, manifests := range map[string]string{"DataSet": named, "inline DataSet": inline} {
					if where != "DataSet" && column != "n" {
						continue
					}
					what := strings.Join([]string{column, form, place, where}, " ")
					srv, log := startServeProject(t, writeServeValueProject(t, strings.Replace(params, "%s", test.author, 1), "main", source+manifests))
					log.take()
					want := func(value string, status int) {
						t.Helper()
						got := serveGet(t, srv, "/?V="+url.QueryEscape(value))
						var invalid []serve.InvalidParam
						if status == http.StatusBadRequest {
							invalid = []serve.InvalidParam{{Name: "V", Value: value, Reason: "The report cannot use this value."}}
						}
						if got.status != status || !slices.Equal(got.config.InvalidParams, invalid) && !strings.Contains(value, "\x00") {
							t.Errorf("%s: %q: status %d, invalid %+v, want %d; log %v", what, value, got.status, got.config.InvalidParams, status, log.take())
						}
					}
					want(test.author, http.StatusOK)
					want(test.sent, http.StatusOK)
					for _, value := range test.unfit {
						status := http.StatusBadRequest
						if value == "7.5" && form == "range" {
							status = http.StatusOK
						}
						want(value, status)
					}
					for _, value := range attacks {
						status := http.StatusBadRequest
						if column == "k" && !strings.Contains(value, "\x00") {
							status = http.StatusOK
						}
						want(value, status)
					}
					want(test.sent, http.StatusOK) // the table is still there
					// A row that no slot takes is no failure of the request.
					lines := slices.DeleteFunc(log.take(), func(line string) bool { return strings.Contains(line, "in no slot") })
					if len(lines) != 0 {
						t.Errorf("%s: a form is no failure, the log has:\n%s", what, strings.Join(lines, "\n"))
					}
				}
			}
		}
	}

	srv, log := startServeProject(t, writeServeValueProject(t, `[{name: NOTE, optional: true}]`, "main",
		source+serveValueTable("  source: typed\n  where: { n: x }\n  mapping: { ac1: v }\n")))
	log.take()
	if got := serveGet(t, srv, "/"); got.status != http.StatusInternalServerError {
		t.Errorf("status %d, want the error page", got.status)
	}
	if lines := strings.Join(log.take(), "\n"); !strings.Contains(lines, `does not fit the column`) || !strings.Contains(lines, "main.yaml:") {
		t.Errorf("log %q", lines)
	}
}

// An inline DataSet has another name for each request value. The table with the
// rows of its mapping must not stay in the session.
func TestServeServer_MappingLeavesNoTable(t *testing.T) {
	unsetServeValueEnv(t)
	source := "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: { name: typed }\nspec:\n  type: inline\n  content:\n" +
		"    - { d: 2025-01-31, v: 5 }\n    - { d: 2026-01-31, v: 7 }\n---\n"
	inline := serveValueDoc("LayoutPage", "main", "  children:\n    - kind: Table\n      spec:\n        dataset:\n          source: typed\n"+
		"          where: { v: { from: \"${V:0}\" } }\n          mapping: { date: d, ac1: v }\n          derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n")
	session, err := duckdb.OpenSession(t.Context(), duckdb.Options{CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	srv, _ := startServeProject(t, writeServeValueProject(t, `[{name: V, default: "0"}]`, "main", source+inline),
		func(cfg *serveRouteConfig) { cfg.Session = session })
	for _, v := range []string{"1", "2", "3"} {
		if got := serveGet(t, srv, "/?V="+v); got.status != http.StatusOK {
			t.Fatalf("status %d", got.status)
		}
	}
	var views, tables int
	if err := session.DB().QueryRowContext(t.Context(), "SELECT (SELECT count(*) FROM duckdb_views() WHERE starts_with(view_name, '_bino_ds_')), (SELECT count(*) FROM duckdb_tables())").Scan(&views, &tables); err != nil {
		t.Fatal(err)
	}
	if views < 3 || tables != 0 {
		t.Errorf("%d views and %d tables", views, tables)
	}
}
