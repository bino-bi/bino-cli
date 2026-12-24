package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/pkg/duckdb"
)

// tokenServer serves a CSV file whose row names the bearer token of the
// request. Without a token there is no file. The time of the file is the same
// for all tokens.
func tokenServer(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		http.ServeContent(w, r, "rows.csv", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), strings.NewReader("region,amount\nrows-of-"+token+",1\n"))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// TestServeRoutes_SecretOfTheRequest reads a file with the token of a
// ConnectionSecret. The constraints of a route or a parameter decide about the
// secret. No request may read with the one of the request before.
func TestServeRoutes_SecretOfTheRequest(t *testing.T) {
	unsetServeValueEnv(t)
	token := func(value string) string { return "  type: http\n  http: {bearerToken: \"" + value + "\"}" }
	ofA, ofB := constrained("ConnectionSecret", "api", "[labels.customer==a]", token("a")), constrained("ConnectionSecret", "api", "[labels.customer==b]", token("b"))
	routes, reports := "", ""
	for _, customer := range []string{"a", "b"} {
		routes += "    /" + customer + ": {artefact: report-" + customer + "}\n"
		reports += strings.Replace(serveValueDoc("ReportArtefact", "report-"+customer, "  filename: x.pdf\n  title: X\n  layoutPages: [main]"),
			"spec:\n", "  labels: {customer: "+customer+"}\nspec:\n", 1)
	}
	for _, route := range serveValueRoutes {
		routes += "    " + route + ": {" + map[string]string{"/": "artefact: report", "/pages": "layoutPages: [main]"}[route] + ", queryParams: [{name: NOTE, default: x}]}\n"
	}

	type visit struct {
		path, note, token string // no token: the page has no rows
	}
	for _, tt := range []struct {
		name, secrets string
		visits        []visit
	}{
		{"one for each customer", ofA + ofB, []visit{{"/a", "", "a"}, {"/b", "", "b"}}},
		{"none for customer b", ofA, []visit{{"/a", "", "a"}, {"/b", "", ""}}},
		{"parameter in the token", serveValueDoc("ConnectionSecret", "api", token("${NOTE:x}")), []visit{{"/", "x", "x"}, {"/", "y", "y"}, {"/pages", "z", "z"}}},
		{"parameter in the name", serveValueDoc("ConnectionSecret", "api_${NOTE:x}", token("${NOTE:x}")), []visit{{"/", "x", "x"}, {"/", "y", "y"}, {"/pages", "z", "z"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := newServeTestServer(t, writeServeRoutes(t, routes, tt.secrets+reports+
				serveValueDoc("DataSource", "raw", "  type: csv\n  path: "+tokenServer(t)+"/rows.csv")+serveValueTable("  query: SELECT * FROM raw")),
				func(cfg *serveRouteConfig) {
					if err := cfg.Session.InstallAndLoadExtensions(t.Context(), []string{"httpfs"}); err != nil {
						t.Skip("httpfs extension unavailable:", err)
					}
				})
			for _, v := range tt.visits {
				if v.token == "" {
					if err := server.routeError(v.path); err == nil {
						t.Errorf("%s has rows without a secret", v.path)
					}
				} else if got := server.page(t, v.path, url.Values{"NOTE": {v.note}}); !strings.Contains(got, `"rows-of-`+v.token+`"`) {
					t.Errorf("%s, NOTE=%s: want the rows of %s in:\n%s", v.path, v.note, v.token, got)
				}
			}
		})
	}
}

// TestServeRoutes_FileCache reads how DuckDB treats remote files. A project
// whose requests all read with the same secrets keeps the cache.
func TestServeRoutes_FileCache(t *testing.T) {
	unsetServeValueEnv(t)
	const token = "  type: http\n  http: {bearerToken: x}"
	for _, tt := range []struct {
		name, manifests string
		want            bool
	}{
		{"no secret", "", true},
		{"one secret for all", serveValueDoc("ConnectionSecret", "api", token), true},
		{"constraints on another kind", constrained("DataSet", "other", "[mode==serve]", "  query: SELECT 1 AS a"), true},
		{"constraints", constrained("ConnectionSecret", "api", "[mode==serve]", token), false},
		{"parameter", serveValueDoc("ConnectionSecret", "api", strings.Replace(token, "x}", "\"${NOTE:x}\"}", 1)), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var session *duckdb.Session
			server := newServeTestServer(t, writeServeValueProject(t, textParam, "main", tt.manifests+serveValueQuery("SELECT * FROM sales")),
				func(cfg *serveRouteConfig) { session = cfg.Session })
			server.page(t, "/", nil)
			var got bool
			if err := session.DB().QueryRowContext(t.Context(), "SELECT current_setting('enable_external_file_cache')").Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("file cache on = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestCollectServeAssets_SecretOfEachRoute renders the routes at the start. The
// one of customer b has no ConnectionSecret and must not read with the one of a.
func TestCollectServeAssets_SecretOfEachRoute(t *testing.T) {
	var mu sync.Mutex
	var tokens []string
	files := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		tokens = append(tokens, r.Header.Get("Authorization"))
		fmt.Fprint(w, "region,amount\nEU,1\n")
	}))
	t.Cleanup(files.Close)
	reports := ""
	for _, customer := range []string{"a", "b"} {
		reports += strings.Replace(serveValueDoc("ReportArtefact", "report-"+customer, "  filename: x.pdf\n  title: X\n  layoutPages: [main]"),
			"spec:\n", "  labels: {customer: "+customer+"}\nspec:\n", 1)
	}
	workdir := writeServeRoutes(t, "    /: {artefact: report-a}\n    /b: {artefact: report-b}\n", reports+
		constrained("ConnectionSecret", "api", "[labels.customer==a]", "  type: http\n  http: {bearerToken: a}")+
		serveValueDoc("DataSource", "raw", "  type: csv\n  path: "+files.URL+"/rows.csv")+serveValueTable("  query: SELECT * FROM raw"))
	newServeTestServer(t, workdir, func(cfg *serveRouteConfig) {
		if err := cfg.Session.InstallAndLoadExtensions(t.Context(), []string{"httpfs"}); err != nil {
			t.Skip("httpfs extension unavailable:", err)
		}
	}).setup.collectAssets(t.Context())

	mu.Lock()
	defer mu.Unlock()
	if got, want := slices.Compact(tokens), []string{"Bearer a", ""}; !slices.Equal(got, want) {
		t.Errorf("tokens of the requests = %q, want %q", got, want)
	}
}

// TestServeRoutes_UndecidedSecret has two ConnectionSecrets of one name for two
// customers and an app without that label. No page may read with one of them.
func TestServeRoutes_UndecidedSecret(t *testing.T) {
	unsetServeValueEnv(t)
	secret := func(customer string) string {
		return constrained("ConnectionSecret", "api", "[labels.customer=="+customer+"]", "  type: http\n  http: {bearerToken: \""+customer+"\"}")
	}
	const params = "queryParams: [{name: NOTE, type: select, default: x, options: {dataset: cities, valueColumn: region}}, {name: N, type: number, default: \"1\"}]"
	workdir := writeServeRoutes(t, "    /: {layoutPages: [main]}\n    /text: {layoutPages: [plain]}\n    /options: {layoutPages: [plain], "+params+"}\n",
		secret("a")+secret("b")+serveValueDoc("DataSource", "raw", "  type: csv\n  path: "+tokenServer(t)+"/rows.csv")+
			serveValueTable("  query: SELECT * FROM raw")+serveValueDoc("DataSet", "cities", "  query: SELECT * FROM raw")+
			serveValueDoc("LayoutPage", "plain", "  children:\n    - {kind: Text, spec: {value: shown}}"))
	var lines []string
	server := newServeTestServer(t, workdir, func(cfg *serveRouteConfig) {
		if err := cfg.Session.InstallAndLoadExtensions(t.Context(), []string{"httpfs"}); err != nil {
			t.Skip("httpfs extension unavailable:", err)
		}
		cfg.Logger = recordingLogger{Logger: logx.Nop(), lines: &lines}
	})

	for _, tt := range []struct {
		name, route string
		query       url.Values
		want        string // in the answer, "" when the route fails
	}{
		{"page that needs it", "/", nil, ""},
		{"page that does not need it", "/text", nil, "<bn-context"},
		{"options of a select", "/options", nil, `"optionsFailed":true`},
		{"options in the form", "/options", url.Values{"N": {"abc"}}, `"optionsFailed":true`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			lines = nil
			if tt.want == "" {
				if err := server.routeError(tt.route); err == nil {
					t.Error("the page has rows")
				}
			} else if got := server.body(t, tt.route, tt.query); !strings.Contains(got, tt.want) || strings.Contains(got, "rows-of-") {
				t.Errorf("want %s and no rows in:\n%s", tt.want, got)
			}
			if got := strings.Join(lines, "\n"); !strings.Contains(got, `ConnectionSecret "api" is defined in`) {
				t.Errorf("the log does not give the reason:\n%s", got)
			}
		})
	}
}

// TestServeRoutes_NameOfTheRequest has a DataSource with a parameter in its
// name. Its view must not stay for a route that reads the name another visitor
// had.
func TestServeRoutes_NameOfTheRequest(t *testing.T) {
	unsetServeValueEnv(t)
	workdir := writeServeRoutes(t, "    /: {artefact: report, queryParams: [{name: NOTE, default: x}]}\n    /pages: {layoutPages: [other]}\n",
		serveValueDoc("DataSource", "raw_${NOTE:x}", "  type: csv\n  path: ./nord.csv")+
			serveValueTable("  source: \"raw_${NOTE:x}\"")+
			serveValueDoc("DataSet", "other", "  query: SELECT * FROM raw_y")+
			serveValueDoc("LayoutPage", "other", "  children:\n    - {kind: Table, spec: {dataset: other}}"))
	server := newServeTestServer(t, workdir)
	for _, note := range []string{"x", "y"} {
		if got := server.page(t, "/", url.Values{"NOTE": {note}}); !strings.Contains(got, "NORDFILE") {
			t.Fatalf("NOTE=%s: missing the rows in:\n%s", note, got)
		}
		if err := server.routeError("/pages"); err == nil {
			t.Errorf("after NOTE=%s: the page has the rows of a DataSource that is not in its request", note)
		}
	}
}
