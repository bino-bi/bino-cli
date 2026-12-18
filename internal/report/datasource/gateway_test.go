package datasource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/filehash"
	"bino.bi/bino/pkg/duckdb"
)

const testGatewayToken = "tok-3f9a-not-for-logs"

// fakeGateway speaks the sluice REST wire: POST /v1/query and /v1/sample
// with typed values. answers maps the SQL to the raw JSON answer.
type fakeGateway struct {
	t       *testing.T
	srv     *httptest.Server
	mu      sync.Mutex
	answers map[string]string
	status  int
	errBody string
	calls   map[string]int // path -> count
	auth    []string
	bodies  []map[string]any
}

func newFakeGateway(t *testing.T) *fakeGateway { return newFakeGatewayAt(t, "") }

// newFakeGatewayAt serves the gateway below prefix.
func newFakeGatewayAt(t *testing.T, prefix string) *fakeGateway {
	t.Helper()
	f := &fakeGateway{t: t, answers: map[string]string{}, calls: map[string]int{}}
	f.srv = httptest.NewServer(http.StripPrefix(prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls[r.URL.Path]++
		f.auth = append(f.auth, r.Header.Get("Authorization"))
		body, ok := decodeGatewayRequest(r)
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":"ERR_BAD_REQUEST","message":"bad request"}`))
			return
		}
		f.bodies = append(f.bodies, body)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Query-Id", "q-header")
		if f.status != 0 {
			w.WriteHeader(f.status)
			_, _ = w.Write([]byte(f.errBody))
			return
		}
		ans, ok := f.answers[body["sql"].(string)]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":"ERR_PARSE","message":"unknown query"}`))
			return
		}
		_, _ = w.Write([]byte(ans))
	})))
	t.Cleanup(f.srv.Close)
	return f
}

// decodeGatewayRequest reads a request body the way sluice does: unknown
// fields are refused. /v1/query takes SQL; /v1/sample takes a table.
func decodeGatewayRequest(r *http.Request) (map[string]any, bool) {
	if r.Method != http.MethodPost {
		return nil, false
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	switch r.URL.Path {
	case "/v1/query":
		var q struct {
			SQL         string          `json:"sql"`
			Format      string          `json:"format"`
			TypedValues bool            `json:"typed_values"`
			Meta        json.RawMessage `json:"meta"`
		}
		if dec.Decode(&q) != nil || q.SQL == "" || !q.TypedValues {
			return nil, false
		}
		return map[string]any{"sql": q.SQL, "format": q.Format, "typed_values": q.TypedValues}, true
	case "/v1/sample":
		var q struct {
			Table       string          `json:"table"`
			Columns     []string        `json:"columns"`
			Rows        int             `json:"rows"`
			Where       string          `json:"where"`
			Format      string          `json:"format"`
			TypedValues bool            `json:"typed_values"`
			Meta        json.RawMessage `json:"meta"`
		}
		if dec.Decode(&q) != nil || q.Table == "" {
			return nil, false
		}
		return map[string]any{"table": q.Table, "sql": ""}, true
	}
	return nil, false
}

func (f *fakeGateway) count(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[path]
}

// gatewayProject writes bino.toml pointing gateway names at the fake and
// returns the manifest path to use as doc.File.
// A [data] token is added when toml has none, since bino never sends a
// request without one.
func gatewayProject(t *testing.T, toml string) string {
	t.Helper()
	if !strings.Contains(toml, "token") {
		if strings.Contains(toml, "[data]\n") {
			toml = strings.Replace(toml, "[data]\n", "[data]\ntoken = \"test-token\"\n", 1)
		} else {
			toml = "[data]\ntoken = \"test-token\"\n" + toml
		}
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "bino.toml"), []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(root, "data.yaml")
}

func gatewayDoc(t *testing.T, file, name, gateway, query string) config.Document {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"apiVersion": "bino.bi/v1alpha1",
		"kind":       "DataSource",
		"metadata":   map[string]any{"name": name},
		"spec":       map[string]any{"type": "gateway", "gateway": gateway, "query": query},
	})
	if err != nil {
		t.Fatal(err)
	}
	return config.Document{Kind: "DataSource", Name: name, File: file, Raw: raw}
}

func openTestSession(t *testing.T, logs *[]duckdb.QueryExecMeta) *duckdb.Session {
	t.Helper()
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Fatal(err)
	}
	if logs != nil {
		var mu sync.Mutex
		opts.QueryExecLogger = func(m duckdb.QueryExecMeta) {
			mu.Lock()
			defer mu.Unlock()
			*logs = append(*logs, m)
		}
	}
	s, err := duckdb.OpenSession(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

const typedAnswer = `{"query_id":"q-types","columns":["amount","day","at","big","name","ok","nothing"],` +
	`"column_types":["DECIMAL(18,2)","DATE","TIMESTAMP WITH TIME ZONE","BIGINT","VARCHAR","BOOLEAN","\"NULL\""],` +
	`"rows":[["12.50","2024-01-02","2024-01-02T03:04:05.123456Z","9007199254740993","",  "true",null],` +
	`[null,null,null,null,null,null,null]],"row_count":2,"truncated":false}`

func TestGatewayTypesRoundTrip(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT typed"] = typedAnswer
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n[data]\ntoken = \""+testGatewayToken+"\"\n")
	s := openTestSession(t, nil)

	if _, err := RegisterViews(context.Background(), s, []config.Document{gatewayDoc(t, file, "typed", "finance", "SELECT typed")}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if got := gw.auth[0]; got != "Bearer "+testGatewayToken {
		t.Errorf("Authorization = %q", got)
	}
	if gw.bodies[0]["typed_values"] != true || gw.bodies[0]["format"] != "json" {
		t.Errorf("request body = %v", gw.bodies[0])
	}

	row := s.DB().QueryRowContext(context.Background(), `SELECT typeof(amount), typeof(day), typeof("at"), typeof(big), typeof(name), typeof(ok), typeof(nothing),
		amount::VARCHAR, day::VARCHAR, epoch_us("at"), big::VARCHAR, name = '', ok
		FROM typed WHERE amount IS NOT NULL`)
	var types [7]string
	var amount, day, big string
	var atUS int64
	var emptyName, ok bool
	if err := row.Scan(&types[0], &types[1], &types[2], &types[3], &types[4], &types[5], &types[6], &amount, &day, &atUS, &big, &emptyName, &ok); err != nil {
		t.Fatal(err)
	}
	want := [7]string{"DECIMAL(18,2)", "DATE", "TIMESTAMP WITH TIME ZONE", "BIGINT", "VARCHAR", "BOOLEAN", `"NULL"`}
	if types != want {
		t.Errorf("types = %v, want %v", types, want)
	}
	if amount != "12.50" || day != "2024-01-02" || big != "9007199254740993" || !emptyName || !ok {
		t.Errorf("values = %s %s %s empty=%v ok=%v", amount, day, big, emptyName, ok)
	}
	if want := time.Date(2024, 1, 2, 3, 4, 5, 123456000, time.UTC).UnixMicro(); atUS != want {
		t.Errorf("at = %d, want %d", atUS, want)
	}

	var nulls int
	if err := s.DB().QueryRowContext(context.Background(), `SELECT count(*) FROM typed WHERE amount IS NULL AND day IS NULL AND "at" IS NULL AND big IS NULL AND name IS NULL AND ok IS NULL`).Scan(&nulls); err != nil {
		t.Fatal(err)
	}
	if nulls != 1 {
		t.Errorf("all-NULL rows = %d, want 1", nulls)
	}
}

func TestGatewayFetchOncePerQuery(t *testing.T) {
	gw := newFakeGatewayAt(t, "/base/finance")
	gw.answers["SELECT a"] = `{"query_id":"q1","columns":["v"],"column_types":["INTEGER"],"rows":[[1]],"row_count":1,"truncated":false}`
	gw.answers["SELECT b"] = `{"query_id":"q2","columns":["v"],"column_types":["INTEGER"],"rows":[[2]],"row_count":1,"truncated":false}`
	file := gatewayProject(t, "[data]\nurl = \""+gw.srv.URL+"/base\"\n")

	for range 3 {
		s := openTestSession(t, nil)
		if _, err := RegisterViews(context.Background(), s, []config.Document{gatewayDoc(t, file, "src", "finance", "SELECT a")}, fetchAll()); err != nil {
			t.Fatal(err)
		}
	}
	if n := gw.count("/v1/query"); n != 1 {
		t.Fatalf("requests for an unchanged query = %d, want 1", n)
	}

	s := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), s, []config.Document{gatewayDoc(t, file, "src", "finance", "SELECT b")}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if n := gw.count("/v1/query"); n != 2 {
		t.Fatalf("requests after the query changed = %d, want 2", n)
	}
	var v int
	if err := s.DB().QueryRowContext(context.Background(), "SELECT v FROM src").Scan(&v); err != nil || v != 2 {
		t.Fatalf("v = %d, %v; want 2", v, err)
	}
	if f, ok := LastGatewayFetch("src"); !ok || f.Gateway != "finance" || f.QueryID != "q2" {
		t.Errorf("LastGatewayFetch = %+v, %v", f, ok)
	}
}

func TestGatewayReuseTimeToLive(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT ttl"] = `{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[[1]],"row_count":1,"truncated":false}`
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	SetGatewayReuse(time.Second)
	t.Cleanup(func() { SetGatewayReuse(0) })

	doc := gatewayDoc(t, file, "src", "finance", "SELECT ttl")
	for range 2 {
		if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
			t.Fatal(err)
		}
	}
	if n := gw.count("/v1/query"); n != 1 {
		t.Fatalf("requests within the time-to-live = %d, want 1", n)
	}
	time.Sleep(1100 * time.Millisecond)
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if n := gw.count("/v1/query"); n != 2 {
		t.Fatalf("requests after the time-to-live = %d, want 2", n)
	}
}

func TestGatewayTruncatedFails(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT big"] = `{"query_id":"q-cut","columns":["v"],"column_types":["INTEGER"],"rows":[[1],[2]],"row_count":2,"truncated":true,` +
		`"warning":{"code":"ERR_RESULT_TRUNCATED","message":"row limit"}}`
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	s := openTestSession(t, nil)
	_, err := RegisterViews(context.Background(), s, []config.Document{gatewayDoc(t, file, "revenue", "finance", "SELECT big")}, fetchAll())
	if err == nil {
		t.Fatal("a truncated answer must fail")
	}
	for _, want := range []string{"DataSource revenue", "gateway finance", "Aggregate in the query", "q-cut"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q misses %q", err, want)
		}
	}
	if _, qerr := s.DB().ExecContext(context.Background(), "SELECT * FROM revenue"); qerr == nil {
		t.Error("no view may exist for a truncated answer")
	}
}

func TestGatewayErrors(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   []string
	}{
		{401, `{"code":"ERR_UNAUTHORIZED","message":"bad token"}`, []string{"token was not accepted", "ERR_UNAUTHORIZED", "q-header"}},
		{403, `{"code":"ACL_DENIED","message":"no access to erp.public.revenue","query_id":"q-denied"}`, []string{"policy denied", "ACL_DENIED", "q-denied"}},
		{504, `not json`, []string{"ran out of time", "504"}},
	}
	for _, tc := range cases {
		gw := newFakeGateway(t)
		gw.status, gw.errBody = tc.status, tc.body
		file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n[data]\ntoken = \""+testGatewayToken+"\"\n")
		var logs []duckdb.QueryExecMeta
		_, err := RegisterViews(context.Background(), openTestSession(t, &logs), []config.Document{gatewayDoc(t, file, "revenue", "finance", "SELECT 1")}, fetchAll())
		if err == nil {
			t.Fatalf("%d: want an error", tc.status)
		}
		for _, want := range append(tc.want, "DataSource revenue", "gateway finance") {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%d: error %q misses %q", tc.status, err, want)
			}
		}
		if strings.Contains(err.Error(), testGatewayToken) {
			t.Errorf("%d: error leaks the token", tc.status)
		}
		assertNoToken(t, logs)
	}

	// A gateway that does not answer in time.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(200 * time.Millisecond) }))
	t.Cleanup(slow.Close)
	old := gatewayHTTP
	gatewayHTTP = &http.Client{Timeout: 20 * time.Millisecond}
	t.Cleanup(func() { gatewayHTTP = old })
	file := gatewayProject(t, "[data.gateways]\nslow = \""+slow.URL+"\"\n")
	_, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{gatewayDoc(t, file, "revenue", "slow", "SELECT 1")}, fetchAll())
	if err == nil || !strings.Contains(err.Error(), "no answer within the time limit") || !strings.Contains(err.Error(), "gateway slow") {
		t.Errorf("timeout error = %v", err)
	}
}

func assertNoToken(t *testing.T, logs []duckdb.QueryExecMeta) {
	t.Helper()
	data, err := json.Marshal(logs)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), testGatewayToken) {
		t.Errorf("query log leaks the token: %s", data)
	}
}

func TestGatewayFetchLoggedWithoutToken(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT logged"] = `{"query_id":"q-log","columns":["v"],"column_types":["INTEGER"],"rows":[[1]],"row_count":1,"truncated":false}`
	stubDataTokenVar(t, "BINO_DATA_TOKEN_FINANCE", testGatewayToken)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n[data]\ntoken = \"${BINO_DATA_TOKEN_FINANCE}\"\n")
	var logs []duckdb.QueryExecMeta
	if _, err := RegisterViews(context.Background(), openTestSession(t, &logs), []config.Document{gatewayDoc(t, file, "logged", "finance", "SELECT logged")}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if gw.auth[0] != "Bearer "+testGatewayToken {
		t.Errorf("Authorization = %q", gw.auth[0])
	}
	var fetch *duckdb.QueryExecMeta
	for i := range logs {
		if logs[i].QueryType == "gateway_fetch" {
			fetch = &logs[i]
		}
	}
	if fetch == nil || fetch.Gateway != "finance" || fetch.GatewayQueryID != "q-log" || fetch.Datasource != "logged" || fetch.RowCount != 1 {
		t.Fatalf("gateway_fetch entry = %+v", fetch)
	}
	assertNoToken(t, logs)
}

func TestGatewayEnvironmentWins(t *testing.T) {
	gw := newFakeGatewayAt(t, "/svc/finance")
	gw.answers["SELECT env"] = `{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[[7]],"row_count":1,"truncated":false}`
	t.Setenv(EnvDataURL, gw.srv.URL+"/svc/")
	old := envDataToken
	envDataToken = func() string { return "env-token" }
	t.Cleanup(func() { envDataToken = old })
	file := gatewayProject(t, "[data]\nurl = \"http://127.0.0.1:1\"\ntoken = \"toml-token\"\n")

	s := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), s, []config.Document{gatewayDoc(t, file, "src", "finance", "SELECT env")}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if gw.auth[0] != "Bearer env-token" {
		t.Errorf("Authorization = %q, want the environment token", gw.auth[0])
	}
}

func TestGatewayNotConfigured(t *testing.T) {
	t.Setenv(EnvDataURL, "")
	file := gatewayProject(t, "report-id = \"x\"\n")
	_, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{gatewayDoc(t, file, "src", "finance", "SELECT 1")}, fetchAll())
	if err == nil || !strings.Contains(err.Error(), "gateway finance is not configured") {
		t.Fatalf("err = %v", err)
	}
	_, err = RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{gatewayDoc(t, file, "src", "fin/../x", "SELECT 1")}, fetchAll())
	if err == nil || !strings.Contains(err.Error(), "not valid") {
		t.Fatalf("bad name err = %v", err)
	}
}

func TestGatewayLookupOnlyNeverFetches(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT look"] = `{"query_id":"q","columns":["region","amount"],"column_types":["VARCHAR","DECIMAL(10,2)"],"rows":[["N","1.50"]],"row_count":1,"truncated":false}`
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT look")
	lookup := &ViewsOptions{GatewayLookupOnly: true}

	s := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), s, []config.Document{doc}, lookup); err != nil {
		t.Fatal(err)
	}
	if gw.count("/v1/query") != 0 {
		t.Fatal("a lookup must not send the query")
	}
	if _, err := s.DB().ExecContext(context.Background(), `SELECT * FROM src LIMIT 0`); err == nil {
		t.Error("before any fetch the source must have no columns")
	}

	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	s = openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), s, []config.Document{doc}, lookup); err != nil {
		t.Fatal(err)
	}
	rows, err := s.DB().QueryContext(context.Background(), `SELECT * FROM src LIMIT 0`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	types, _ := rows.ColumnTypes()
	if len(types) != 2 || types[0].Name() != "region" || types[1].DatabaseTypeName() != "DECIMAL(10,2)" {
		t.Errorf("lookup columns = %v", types)
	}
	if gw.count("/v1/query") != 1 {
		t.Errorf("requests = %d, want 1", gw.count("/v1/query"))
	}
}

// The rows file a view was made on is what a locked session may read; a
// later fetch in this process does not change it.
func TestGatewayViewReportsItsRowsFile(t *testing.T) {
	SetGatewayReuse(time.Nanosecond)
	t.Cleanup(func() { SetGatewayReuse(0) })
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT acc")
	if acc := AccessFor([]config.Document{doc}); len(acc.Files) != 0 || acc.Remote {
		t.Fatalf("AccessFor = %+v, want nothing for a gateway source", acc)
	}
	gw.answers["SELECT acc"] = `{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`
	opts := fetchAll()
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, opts); err != nil {
		t.Fatal(err)
	}
	if len(opts.GatewayFiles) == 0 {
		t.Fatal("no rows file reported")
	}
	for _, f := range opts.GatewayFiles {
		if !strings.Contains(f, "/.bino/cache/gateway/gw-") || !strings.HasSuffix(f, ".ndjson") {
			t.Errorf("file %q is not the scratch file", f)
		}
	}
	time.Sleep(time.Millisecond)
	again := fetchAll()
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, again); err != nil {
		t.Fatal(err)
	}
	if again.GatewayFiles[0] == opts.GatewayFiles[0] {
		t.Error("a refetch should write a new rows file")
	}
	if _, err := os.Stat(opts.GatewayFiles[0]); err != nil {
		t.Errorf("the first rows file is gone: %v", err)
	}
}

func TestGatewayProbeUsesLimitedQuery(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT * FROM (\nSELECT p\n) AS q LIMIT 101"] = `{"query_id":"q","columns":["v"],"column_types":["BIGINT"],"rows":[["9007199254740993"]],"row_count":1,"truncated":true,"warning":{"code":"ERR_RESULT_TRUNCATED","message":"cut"}}`
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	res, err := Probe(context.Background(), openTestSession(t, nil), ProbeRequest{
		SpecJSON: json.RawMessage(`{"type":"gateway","gateway":"finance","query":"SELECT p"}`),
		BaseDir:  filepath.Dir(file),
	})
	if err != nil {
		t.Fatal(err)
	}
	if gw.count("/v1/query") != 1 || gw.count("/v1/sample") != 0 {
		t.Errorf("calls = %v", gw.calls)
	}
	if len(res.Columns) != 1 || res.Columns[0].Type != "BIGINT" {
		t.Errorf("columns = %+v", res.Columns)
	}
}

func TestGatewayIsEphemeral(t *testing.T) {
	doc := gatewayDoc(t, filepath.Join(t.TempDir(), "d.yaml"), "src", "finance", "SELECT 1")
	spec, err := parseSpec(doc.Raw)
	if err != nil {
		t.Fatal(err)
	}
	if !spec.IsEphemeral(t.TempDir()) {
		t.Error("spec.IsEphemeral: gateway must be ephemeral")
	}
	if !filehash.IsEphemeralSource(doc, t.TempDir()) {
		t.Error("filehash.IsEphemeralSource: gateway must be ephemeral")
	}
	h1, err := filehash.HashDataSourceFiles(doc)
	if err != nil || h1 == "" {
		t.Fatalf("HashDataSourceFiles = %q, %v", h1, err)
	}
	if h2, _ := filehash.HashDataSourceFiles(doc); h1 == h2 {
		t.Error("HashDataSourceFiles must change every build for a gateway source")
	}
}

func TestValidDuckDBType(t *testing.T) {
	for _, ok := range []string{"DECIMAL(18,2)", "TIMESTAMP WITH TIME ZONE", "INTEGER[]", `STRUCT("a" INTEGER, "b c" VARCHAR)`, "MAP(VARCHAR, INTEGER)", `"NULL"`, "INTEGER[3]"} {
		if !validDuckDBType(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "INTEGER) AS x FROM read_csv('/etc/passwd') --", "INTEGER; DROP", "VARCHAR'", `STRUCT("a)" INTEGER)`, "(INTEGER", "INTEGER)"} {
		if validDuckDBType(bad) {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestConnectionSecretCannotReadDataToken(t *testing.T) {
	t.Setenv(EnvDataToken, testGatewayToken)
	if v, err := resolveEnvVar(EnvDataToken); err == nil || v != "" {
		t.Fatalf("resolveEnvVar = %q, %v", v, err)
	}
}

// A later fetch writes a new rows file, so a view made before it keeps
// reading the rows it was made from.
func TestGatewayRefetchKeepsOldRows(t *testing.T) {
	SetGatewayReuse(time.Nanosecond)
	t.Cleanup(func() { SetGatewayReuse(0) })
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT again")
	gw.answers["SELECT again"] = `{"query_id":"q1","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`
	first := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), first, []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	gw.answers["SELECT again"] = `{"query_id":"q2","columns":["v"],"column_types":["INTEGER"],"rows":[["2"]],"row_count":1,"truncated":false}`
	time.Sleep(time.Millisecond)
	second := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), second, []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	for want, s := range map[int]*duckdb.Session{1: first, 2: second} {
		var v int
		if err := s.DB().QueryRowContext(context.Background(), "SELECT v FROM src").Scan(&v); err != nil || v != want {
			t.Errorf("v = %d, %v; want %d", v, err, want)
		}
	}
}

func TestGatewayEnumAndUnionReadAsText(t *testing.T) {
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT e")
	gw.answers["SELECT e"] = `{"query_id":"q","columns":["e","u"],"column_types":["ENUM('a', 'b')","UNION(n INTEGER, s VARCHAR)"],"rows":[["a","1"]],"row_count":1,"truncated":false}`
	s := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), s, []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	var e, u string
	if err := s.DB().QueryRowContext(context.Background(), "SELECT e, u FROM src").Scan(&e, &u); err != nil || e != "a" || u != "1" {
		t.Errorf("e, u = %q, %q, %v", e, u, err)
	}
}

// fetchAll registers every gateway source, read by another document or not.
func fetchAll() *ViewsOptions { return &ViewsOptions{GatewayAll: true} }

// BINO_DATA_TOKEN wins over [data] token also when BINO_DATA_URL is unset.
func TestGatewayEnvironmentTokenWinsOverToml(t *testing.T) {
	t.Setenv(EnvDataURL, "")
	old := envDataToken
	envDataToken = func() string { return "env-token" }
	t.Cleanup(func() { envDataToken = old })
	gw := newFakeGateway(t)
	gw.answers["SELECT tw"] = `{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[["7"]],"row_count":1,"truncated":false}`
	file := gatewayProject(t, "[data]\ntoken = \"toml-token\"\n[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{gatewayDoc(t, file, "src", "finance", "SELECT tw")}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if gw.auth[0] != "Bearer env-token" {
		t.Errorf("Authorization = %q, want the environment token", gw.auth[0])
	}
}

// Inside a LIST, STRUCT or MAP a BLOB is read as its base64 text, never as
// the bytes of that text.
func TestGatewayNestedBlobStaysText(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT nb"] = `{"query_id":"q","columns":["s","b"],"column_types":["STRUCT(b BLOB)","BLOB"],"rows":[["{\"b\":\"AAE=\"}","AAE="]],"row_count":1,"truncated":false}`
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	s := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), s, []config.Document{gatewayDoc(t, file, "src", "finance", "SELECT nb")}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	var nested, typ string
	var top []byte
	if err := s.DB().QueryRowContext(context.Background(), "SELECT s.b, typeof(s), b FROM src").Scan(&nested, &typ, &top); err != nil {
		t.Fatal(err)
	}
	if nested != "AAE=" || typ != "STRUCT(b VARCHAR)" || string(top) != "\x00\x01" {
		t.Errorf("nested = %q (%s), top = %q", nested, typ, top)
	}
}

func TestTrimSQLTail(t *testing.T) {
	for in, want := range map[string]string{
		"SELECT a FROM t; -- monthly":           "SELECT a FROM t",
		"SELECT a FROM t /* note */ ;\n":        "SELECT a FROM t",
		"SELECT ';' AS s; /* a */ -- b\n-- c\n": "SELECT ';' AS s",
		"SELECT '--x' AS s":                     "SELECT '--x' AS s",
		"SELECT \"a;b\" FROM t;;":               "SELECT \"a;b\" FROM t",
		"SELECT 'it''s' -- x":                   "SELECT 'it''s'",
		"SELECT a -- inside\nFROM t -- tail":    "SELECT a -- inside\nFROM t",
	} {
		if got := trimSQLTail(in); got != want {
			t.Errorf("trimSQLTail(%q) = %q, want %q", in, got, want)
		}
	}
}

// The gateway's cut-off flag reaches the probe result, and a trailing
// comment in the draft query does not break the LIMIT wrapper.
func TestGatewayProbeKeepsTruncatedFlag(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT * FROM (\nSELECT p\n) AS q LIMIT 101"] = `{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":true}`
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	res, err := Probe(context.Background(), openTestSession(t, nil), ProbeRequest{
		SpecJSON: json.RawMessage(`{"type":"gateway","gateway":"finance","query":"SELECT p; -- monthly"}`),
		BaseDir:  filepath.Dir(file),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated || len(res.SampleRows) != 1 {
		t.Errorf("result = %+v", res)
	}
}

func setAnswer(gw *fakeGateway, sql, ans string) {
	gw.mu.Lock()
	defer gw.mu.Unlock()
	gw.answers[sql] = ans
}

// An editor session made before a refetch keeps working after the rows file
// it was made on is pruned, and shows the newer answer.
func TestGatewayLookupSessionSurvivesRefetchAndPrune(t *testing.T) {
	SetGatewayReuse(time.Nanosecond)
	t.Cleanup(func() { SetGatewayReuse(0) })
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT lk")
	setAnswer(gw, "SELECT lk", `{"query_id":"q1","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`)
	first := fetchAll()
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, first); err != nil {
		t.Fatal(err)
	}
	editor := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), editor, []config.Document{doc}, &ViewsOptions{GatewayLookupOnly: true}); err != nil {
		t.Fatal(err)
	}

	setAnswer(gw, "SELECT lk", `{"query_id":"q2","columns":["v"],"column_types":["INTEGER"],"rows":[["2"]],"row_count":1,"truncated":false}`)
	time.Sleep(time.Millisecond)
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	for _, f := range first.GatewayFiles {
		os.Remove(f) //nolint:errcheck // stands in for the prune after an hour
	}

	SyncGatewayViews(context.Background(), editor)
	var v int
	if err := editor.DB().QueryRowContext(context.Background(), "SELECT v FROM src").Scan(&v); err != nil || v != 2 {
		t.Fatalf("editor view: v = %d, %v; want 2", v, err)
	}
}

// When the next answer has other columns, a lookup view takes columns,
// types and rows from that one answer.
func TestGatewayLookupSessionFollowsSchemaChange(t *testing.T) {
	SetGatewayReuse(time.Nanosecond)
	t.Cleanup(func() { SetGatewayReuse(0) })
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT sc")
	setAnswer(gw, "SELECT sc", `{"query_id":"q1","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`)
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	editor := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), editor, []config.Document{doc}, &ViewsOptions{GatewayLookupOnly: true}); err != nil {
		t.Fatal(err)
	}

	setAnswer(gw, "SELECT sc", `{"query_id":"q2","columns":["name","v"],"column_types":["VARCHAR","DOUBLE"],"rows":[["a","2.5"]],"row_count":1,"truncated":false}`)
	time.Sleep(time.Millisecond)
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}

	SyncGatewayViews(context.Background(), editor)
	var name string
	var v float64
	if err := editor.DB().QueryRowContext(context.Background(), "SELECT name, v FROM src").Scan(&name, &v); err != nil || name != "a" || v != 2.5 {
		t.Fatalf("editor view: %q, %v, %v; want a, 2.5", name, v, err)
	}
}

// Prune keeps the rows file the metadata names, however old, and removes
// older files of the same query.
func TestGatewayPruneKeepsCurrentRows(t *testing.T) {
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT pr")
	setAnswer(gw, "SELECT pr", `{"query_id":"q1","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`)
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	spec, err := parseSpec(doc.Raw)
	if err != nil {
		t.Fatal(err)
	}
	spec.Name = doc.Name
	g := resolveGatewaySource(spec, doc.File)
	meta, ok := readGatewayMeta(g)
	if !ok {
		t.Fatal("no metadata")
	}
	current := g.rowsPath(meta)
	stale := filepath.Join(g.dir, g.key+"-1.ndjson")
	if err := os.WriteFile(stale, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * gatewayKeepRows)
	for _, f := range []string{current, stale} {
		if err := os.Chtimes(f, old, old); err != nil {
			t.Fatal(err)
		}
	}
	pruneGatewayRows(g, "")
	if !fileExists(current) {
		t.Error("prune removed the rows file the metadata names")
	}
	if fileExists(stale) {
		t.Error("prune kept an old rows file")
	}
}

// An embed render during a refresh never fetches and never moves a shared
// view to another answer, even when the reuse time has ended.
func TestGatewayHeldOnlyNeverFetchesOrMovesViews(t *testing.T) {
	SetGatewayReuse(time.Nanosecond)
	t.Cleanup(func() { SetGatewayReuse(0) })
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT ho")
	other := gatewayDoc(t, file, "other", "finance", "SELECT never")
	reader := func(text string) config.Document {
		return config.Document{Kind: "Table", Name: "t", File: file, Raw: []byte(`{"kind":"Table","spec":{"dataset":"` + text + `"}}`)}
	}
	docs := []config.Document{doc, reader("$src")}
	if GatewaysHeld(docs) {
		t.Fatal("held before any fetch")
	}
	if _, err := RegisterViews(WithGatewayHeldOnly(context.Background()), openTestSession(t, nil), docs, fetchAll()); err == nil {
		t.Fatal("held-only render with nothing held: want an error")
	}

	setAnswer(gw, "SELECT ho", `{"query_id":"q1","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`)
	shared := openTestSession(t, nil)
	if _, err := RegisterViews(WithGatewayScope(context.Background()), shared, docs, fetchAll()); err != nil {
		t.Fatal(err)
	}
	SetGatewayReuse(time.Hour) // GatewaysHeld counts only answers within the reuse time
	if !GatewaysHeld(docs) || GatewaysHeld([]config.Document{doc, other, reader("$src $other")}) {
		t.Fatal("GatewaysHeld: want true for src only")
	}
	if !GatewaysHeld([]config.Document{doc, other, reader("$src")}) {
		t.Fatal("GatewaysHeld: an unread source must not count")
	}
	SetGatewayReuse(time.Nanosecond)
	if GatewaysHeld(docs) {
		t.Fatal("GatewaysHeld: an answer older than the reuse time must not count")
	}

	setAnswer(gw, "SELECT ho", `{"query_id":"q2","columns":["v"],"column_types":["INTEGER"],"rows":[["2"]],"row_count":1,"truncated":false}`)
	time.Sleep(time.Millisecond)
	embed := WithGatewayScope(WithGatewayHeldOnly(context.Background()))
	if _, err := RegisterViews(embed, shared, docs, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if n := gw.count("/v1/query"); n != 1 {
		t.Fatalf("requests = %d, want 1", n)
	}
	var v int
	if err := shared.DB().QueryRowContext(context.Background(), "SELECT v FROM src").Scan(&v); err != nil || v != 1 {
		t.Fatalf("shared view: v = %d, %v; want 1", v, err)
	}

	// The refresh moves on to answer 2; a later embed on a fresh session
	// reads that held answer without a request.
	if _, err := RegisterViews(WithGatewayScope(context.Background()), shared, docs, fetchAll()); err != nil {
		t.Fatal(err)
	}
	fresh := openTestSession(t, nil)
	if _, err := RegisterViews(WithGatewayHeldOnly(context.Background()), fresh, docs, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if n := gw.count("/v1/query"); n != 2 {
		t.Fatalf("requests = %d, want 2", n)
	}
	if err := fresh.DB().QueryRowContext(context.Background(), "SELECT v FROM src").Scan(&v); err != nil || v != 2 {
		t.Fatalf("fresh view: v = %d, %v; want 2", v, err)
	}
}

// A failed local write is not kept as the answer: the next call fetches.
func TestGatewayWriteFailureIsNotCached(t *testing.T) {
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT wf")
	setAnswer(gw, "SELECT wf", `{"query_id":"q1","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`)
	spec, err := parseSpec(doc.Raw)
	if err != nil {
		t.Fatal(err)
	}
	spec.Name = doc.Name
	// A dir where the metadata goes makes the commit rename fail.
	blocker := resolveGatewaySource(spec, doc.File).metaPath()
	if err := os.MkdirAll(filepath.Join(blocker, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err == nil {
		t.Fatal("want a write error")
	}
	if err := os.RemoveAll(blocker); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	if n := gw.count("/v1/query"); n != 2 {
		t.Errorf("requests = %d, want 2", n)
	}
}

func TestHasDotDotElement(t *testing.T) {
	for p, want := range map[string]bool{
		"/home/a/reports..2024/.bino": false,
		"/home/a/../b":                true,
		`C:\a\..\b`:                   true,
		"..":                          true,
		"a..":                         false,
	} {
		if got := hasDotDotElement(p); got != want {
			t.Errorf("hasDotDotElement(%q) = %v", p, got)
		}
	}
}

// Without any token bino fails before it sends a request.
func TestGatewayNoTokenFailsBeforeRequest(t *testing.T) {
	old := envDataToken
	envDataToken = func() string { return "" }
	t.Cleanup(func() { envDataToken = old })
	gw := newFakeGateway(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "bino.toml"), []byte("[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	doc := gatewayDoc(t, filepath.Join(root, "data.yaml"), "src", "finance", "SELECT nt")
	_, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll())
	if err == nil || !strings.Contains(err.Error(), "BINO_DATA_TOKEN") || !strings.Contains(err.Error(), "[data] token") {
		t.Fatalf("err = %v, want a message naming BINO_DATA_TOKEN and [data] token", err)
	}
	if n := gw.count("/v1/query"); n != 0 {
		t.Errorf("requests = %d, want 0", n)
	}
}

// An error answer without a query id shows the gateway's request id.
func TestGatewayErrorShowsRequestID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Request-Id", "req-7c1")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"ERR_UNAUTHORIZED","message":"unauthorized"}`))
	}))
	t.Cleanup(srv.Close)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT rid")
	_, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll())
	if err == nil || !strings.Contains(err.Error(), "(request id req-7c1)") || strings.Contains(err.Error(), "query id") {
		t.Fatalf("err = %v, want the request id and no query id", err)
	}
}

// A lookup session that no longer has any gateway source forgets its old
// gateway views, so a sync never brings one back.
func TestGatewayLookupRecordsResetWithoutGatewaySources(t *testing.T) {
	gw := newFakeGateway(t)
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	doc := gatewayDoc(t, file, "src", "finance", "SELECT gone")
	setAnswer(gw, "SELECT gone", `{"query_id":"q1","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`)
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}
	editor := openTestSession(t, nil)
	if _, err := RegisterViews(context.Background(), editor, []config.Document{doc}, &ViewsOptions{GatewayLookupOnly: true}); err != nil {
		t.Fatal(err)
	}

	// The source is removed; the daemon drops its view and registers the rest.
	if _, err := editor.DB().ExecContext(context.Background(), `DROP VIEW "src"`); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterViews(context.Background(), editor, nil, &ViewsOptions{GatewayLookupOnly: true}); err != nil {
		t.Fatal(err)
	}
	// A new answer makes the old record look out of date.
	setAnswer(gw, "SELECT gone", `{"query_id":"q2","columns":["v"],"column_types":["INTEGER"],"rows":[["2"]],"row_count":1,"truncated":false}`)
	SetGatewayReuse(time.Nanosecond)
	t.Cleanup(func() { SetGatewayReuse(0) })
	time.Sleep(time.Millisecond)
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
		t.Fatal(err)
	}

	SyncGatewayViews(context.Background(), editor)
	var n int
	if err := editor.DB().QueryRowContext(context.Background(), `SELECT count(*) FROM duckdb_views() WHERE view_name = 'src'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("views named src = %d, %v; want 0", n, err)
	}
}

// stubDataTokenVar makes name look as if bino started with it set.
func stubDataTokenVar(t *testing.T, name, val string) {
	t.Helper()
	old := dataTokenVar
	dataTokenVar = func(n string) (string, bool) {
		if n == name {
			return val, true
		}
		return old(n)
	}
	t.Cleanup(func() { dataTokenVar = old })
}

// [data] token may only read BINO_DATA_TOKEN or BINO_DATA_TOKEN_<NAME>.
// Any other variable is a config error, and bino.toml never changes the
// environment.
func TestGatewayTokenVarMustBeDataToken(t *testing.T) {
	old := envDataToken
	envDataToken = func() string { return "" }
	t.Cleanup(func() { envDataToken = old })
	t.Setenv("BINO_REGISTRY_TOKEN", "reg-tok")
	home := os.Getenv("HOME")
	for _, name := range []string{"HOME", "BINO_REGISTRY_TOKEN"} {
		gw := newFakeGateway(t)
		file := gatewayProject(t, "[data]\ntoken = \"${"+name+"}\"\n[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
		_, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{gatewayDoc(t, file, "src", "finance", "SELECT x")}, fetchAll())
		if err == nil || !strings.Contains(err.Error(), "use BINO_DATA_TOKEN or a variable named BINO_DATA_TOKEN_<NAME>") {
			t.Errorf("${%s}: err = %v", name, err)
		}
		if gw.count("/v1/query") != 0 {
			t.Errorf("${%s}: a request was sent", name)
		}
	}
	if os.Getenv("HOME") != home || os.Getenv("BINO_REGISTRY_TOKEN") != "reg-tok" {
		t.Error("bino.toml changed the environment")
	}
}

func TestGatewayReadOnlyProject(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a read-only dir")
	}
	gw := newFakeGateway(t)
	gw.answers["SELECT ro"] = `{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[["7"]],"row_count":1,"truncated":false}`
	file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
	root := filepath.Dir(file)
	if err := os.Chmod(root, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })

	s := openTestSession(t, nil)
	opts := fetchAll()
	if _, err := RegisterViews(context.Background(), s, []config.Document{gatewayDoc(t, file, "src", "finance", "SELECT ro")}, opts); err != nil {
		t.Fatal(err)
	}
	var v int
	if err := s.DB().QueryRowContext(context.Background(), "SELECT v FROM src").Scan(&v); err != nil || v != 7 {
		t.Fatalf("v = %d, %v; want 7", v, err)
	}
	if len(opts.GatewayFiles) == 0 {
		t.Fatal("no rows file reported")
	}
	for _, f := range opts.GatewayFiles {
		if rel, err := filepath.Rel(root, f); err == nil && !strings.HasPrefix(rel, "..") {
			t.Errorf("rows file %s is inside the project", f)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".bino")); !os.IsNotExist(err) {
		t.Errorf(".bino was created: %v", err)
	}
}

// A lookup in a process that cannot write the project still reads the
// answer an earlier process left there.
func TestGatewayLookupReadsProjectAnswerWhenNotWritable(t *testing.T) {
	for _, mode := range []string{"read-only", "cache off"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "read-only" && (runtime.GOOS == "windows" || os.Geteuid() == 0) {
				t.Skip("needs a read-only dir")
			}
			gw := newFakeGateway(t)
			gw.answers["SELECT kept"] = `{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[["5"]],"row_count":1,"truncated":false}`
			file := gatewayProject(t, "[data.gateways]\nfinance = \""+gw.srv.URL+"\"\n")
			root := filepath.Dir(file)
			doc := gatewayDoc(t, file, "src", "finance", "SELECT kept")
			if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{doc}, fetchAll()); err != nil {
				t.Fatal(err)
			}

			// Act as a new process: forget the answer held and the probe result.
			gatewayMu.Lock()
			clear(gatewayEntries)
			delete(gatewayProjectWritable, root)
			gatewayMu.Unlock()
			if mode == "read-only" {
				for _, d := range []string{filepath.Join(root, ".bino", "cache", "gateway"), root} {
					if err := os.Chmod(d, 0o555); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = os.Chmod(d, 0o755) })
				}
			} else {
				SetProjectCacheOff(true)
				t.Cleanup(func() { SetProjectCacheOff(false) })
			}
			t.Cleanup(func() {
				gatewayMu.Lock()
				delete(gatewayProjectWritable, root)
				gatewayMu.Unlock()
			})

			s := openTestSession(t, nil)
			if _, err := RegisterViews(context.Background(), s, []config.Document{doc}, &ViewsOptions{GatewayLookupOnly: true}); err != nil {
				t.Fatal(err)
			}
			var v int
			if err := s.DB().QueryRowContext(context.Background(), "SELECT v FROM src").Scan(&v); err != nil || v != 5 {
				t.Fatalf("v = %d, %v; want 5", v, err)
			}
			if gw.count("/v1/query") != 1 {
				t.Errorf("requests = %d, want 1", gw.count("/v1/query"))
			}
		})
	}
}

func TestGatewayProjectDirWithDotsInName(t *testing.T) {
	gw := newFakeGateway(t)
	gw.answers["SELECT dots"] = `{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[["3"]],"row_count":1,"truncated":false}`
	root := filepath.Join(t.TempDir(), "q1..q2")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	toml := "[data]\ntoken = \"test-token\"\n[data.gateways]\nfinance = \"" + gw.srv.URL + "\"\n"
	if err := os.WriteFile(filepath.Join(root, "bino.toml"), []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	opts := fetchAll()
	if _, err := RegisterViews(context.Background(), openTestSession(t, nil), []config.Document{gatewayDoc(t, filepath.Join(root, "data.yaml"), "src", "finance", "SELECT dots")}, opts); err != nil {
		t.Fatal(err)
	}
	if len(opts.GatewayFiles) == 0 || !strings.HasPrefix(opts.GatewayFiles[0], filepath.ToSlash(filepath.Join(root, ".bino", "cache", "gateway"))+"/") {
		t.Errorf("rows files = %v, want them in the project", opts.GatewayFiles)
	}
}

func TestRemoveGatewayTempDir(t *testing.T) {
	dir, err := gatewayCacheDir("")
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dir); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o700) {
		t.Fatalf("temp dir: %v, %v", info, err)
	}
	if err := RemoveGatewayTempDir(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("temp dir still there: %v", err)
	}
	if again, err := gatewayCacheDir(""); err != nil || again == dir {
		t.Errorf("after removal got %q, %v; want a new dir", again, err)
	}
	t.Cleanup(func() { _ = RemoveGatewayTempDir() })
}
