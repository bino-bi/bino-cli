package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/serve"
)

// serveLog is a log that the server writes while a test reads it.
type serveLog struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *serveLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

// take returns the lines since the last call.
func (l *serveLog) take() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	defer l.buf.Reset()
	return strings.FieldsFunc(l.buf.String(), func(r rune) bool { return r == '\n' })
}

// startServeProject runs the server of serve with the routes of workdir.
func startServeProject(t *testing.T, workdir string) (*httpserver.Server, *serveLog) {
	t.Helper()
	log := &serveLog{}
	logger := logx.NewJSON(log, log, false)
	srv, err := httpserver.New(serveServerConfig("127.0.0.1:0", "", logger))
	if err != nil {
		t.Fatalf("httpserver.New: %v", err)
	}
	srv.SetContentRoutes(newServeTestServer(t, workdir, func(cfg *serveRouteConfig) {
		cfg.Logger = logger
		cfg.Server = srv
	}).routes)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Start(ctx) }()
	return srv, log
}

// serveAnswer is what a browser gets.
type serveAnswer struct {
	status int
	header http.Header
	body   string
	config struct {
		Routes                  map[string]string
		CurrentPath, CurrentURL string
		QueryParams             []struct {
			Name          string
			OptionsFailed bool
		}
		MissingParams []string
		InvalidParams []serve.InvalidParam
	}
}

// The hosting proxy finds the config by its first and its last part.
var serveConfigRe = regexp.MustCompile(`window\.__binoServeConfig = (\{.*),"initialContextBase64":"[^"]*"\};</script>`)

// serveGet requests a page of serve. A redirect is an answer of its own.
func serveGet(t *testing.T, srv *httpserver.Server, path string) serveAnswer {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+path, http.NoBody)
	if err != nil {
		t.Fatalf("build request for %s: %v", path, err)
	}
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	answer := serveAnswer{status: resp.StatusCode, header: resp.Header, body: string(raw)}
	for name, want := range map[string]string{
		"Content-Type": "text/html; charset=utf-8", "Cache-Control": "private, no-store",
		"X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer",
	} {
		if got := resp.Header.Get(name); got != want {
			t.Errorf("GET %s: %s = %q, want %q", path, name, got, want)
		}
	}
	m := serveConfigRe.FindStringSubmatch(answer.body)
	if m == nil {
		t.Fatalf("GET %s: status %d without a config:\n%s", path, answer.status, answer.body)
	}
	if err := json.Unmarshal([]byte(m[1]+"}"), &answer.config); err != nil {
		t.Fatalf("GET %s: config: %v", path, err)
	}
	return answer
}

// A page without a usable value is the parameter form with status 400. It says
// which values were refused and why.
func TestServeServer_ParameterForm(t *testing.T) {
	unsetServeValueEnv(t)
	params := `[{name: REGION, type: select, options: {items: [{value: EU}, {value: US}]}}, {name: TOP, type: number, default: "1", options: {max: 10}}, {name: NOTE, optional: true}, {name: CITY, type: select, optional: true, options: {dataset: cities, valueColumn: region}}]`
	srv, log := startServeProject(t, writeServeValueProject(t, params, "limited", serveValueTable("  source: sales")+serveValueLimit+
		serveValueDoc("DataSet", "cities", "  query: SELECT region FROM sales WHERE amount > ${NOTE:0}")))
	for _, tt := range []struct {
		name, query string
		missing     []string
		invalid     []serve.InvalidParam
	}{
		{"missing", "", []string{"REGION"}, nil},
		{"refused by the check of the parameter", "REGION=MARS&TOP=11", []string{"REGION", "TOP"}, []serve.InvalidParam{
			{Name: "REGION", Value: "MARS", Reason: "Choose a value from the list."},
			{Name: "TOP", Value: "11", Reason: "Enter a number of at most 10."},
		}},
		{"one missing, one refused", "TOP=ten", []string{"REGION", "TOP"}, []serve.InvalidParam{
			{Name: "TOP", Value: "ten", Reason: "Enter a number of at most 10."},
		}},
		{"refused by the place in the document", "REGION=EU&NOTE=" + url.QueryEscape(`a <b> & "c"`), []string{"NOTE"}, []serve.InvalidParam{
			{Name: "NOTE", Value: `a <b> & "c"`, Reason: "The report cannot use this value."},
		}},
		{"refused by the DataSet of a select", "REGION=MARS&NOTE=x", []string{"NOTE", "REGION"}, []serve.InvalidParam{
			{Name: "REGION", Value: "MARS", Reason: "Choose a value from the list."},
			{Name: "NOTE", Value: "x", Reason: "The report cannot use this value."},
		}},
		{"usable", "REGION=EU&NOTE=2", nil, nil},
	} {
		for _, route := range serveValueRoutes {
			t.Run(tt.name+" "+route, func(t *testing.T) {
				got := serveGet(t, srv, route+"?"+tt.query)
				status := http.StatusBadRequest
				if tt.missing == nil {
					status = http.StatusOK
				}
				if got.status != status {
					t.Errorf("status = %d, want %d", got.status, status)
				}
				if !slices.Equal(got.config.MissingParams, tt.missing) || !slices.Equal(got.config.InvalidParams, tt.invalid) {
					t.Errorf("missing %q and invalid %+v, want %q and %+v", got.config.MissingParams, got.config.InvalidParams, tt.missing, tt.invalid)
				}
				if strings.Contains(got.body, "<b>") {
					t.Error("the page has the value as HTML")
				}
				if got.config.CurrentPath != route || len(got.config.QueryParams) != 4 {
					t.Errorf("the page has path %q and %d parameters, want %q and 4", got.config.CurrentPath, len(got.config.QueryParams), route)
				}
			})
		}
	}
	if lines := log.take(); len(lines) != 0 {
		t.Errorf("a form is no failure, the log has:\n%s", strings.Join(lines, "\n"))
	}
}
