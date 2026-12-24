package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/pkg/duckdb"
)

// countingGateway answers POST /v1/query with answers[sql] and counts the
// requests per SQL text.
func countingGateway(t *testing.T, answers map[string]string) (*httptest.Server, func(sql string) int) {
	t.Helper()
	var mu sync.Mutex
	calls := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			SQL         string          `json:"sql"`
			Format      string          `json:"format"`
			TypedValues bool            `json:"typed_values"`
			Meta        json.RawMessage `json:"meta"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if r.URL.Path != "/v1/query" || dec.Decode(&body) != nil || !body.TypedValues {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		calls[body.SQL]++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(answers[body.SQL]))
	}))
	t.Cleanup(srv.Close)
	return srv, func(sql string) int {
		mu.Lock()
		defer mu.Unlock()
		return calls[sql]
	}
}

func writeGatewayProject(t *testing.T, files map[string]string) []config.Document {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDir(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return docs
}

const revenueQuery = "SELECT region, month, sum(amount) AS amount FROM erp.public.revenue GROUP BY 1, 2"

const revenueAnswer = `{"query_id":"q-rev","columns":["region","month","amount"],"column_types":["VARCHAR","DATE","DECIMAL(18,2)"],` +
	`"rows":[["North","2024-01-01","10.10"],["South","2024-01-01","20.20"]],"row_count":2,"truncated":false}`

const gatewayManifests = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: revenue
spec:
  type: gateway
  gateway: finance
  query: |
    ` + revenueQuery + `
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: by_region
spec:
  query: SELECT region, sum(amount) AS amount FROM revenue GROUP BY region
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: by_month
spec:
  query: SELECT month, sum(amount) AS amount FROM revenue GROUP BY month
`

func TestGatewayBuildFetchesOnce(t *testing.T) {
	srv, calls := countingGateway(t, map[string]string{revenueQuery: revenueAnswer})
	docs := writeGatewayProject(t, map[string]string{
		"bino.toml":  "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data.yaml":  gatewayManifests,
		"other.yaml": "",
	})
	workdir := filepath.Dir(docs[0].File)

	// A build: the DataSets run, then each of three components renders and
	// collects the DataSources again.
	results, _, err := Execute(context.Background(), workdir, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d", len(results))
	}
	for range 3 {
		sources, diags, err := datasource.Collect(context.Background(), docs, nil)
		if err != nil || len(diags) > 0 {
			t.Fatalf("collect: %v %v", err, diags)
		}
		if len(sources) != 1 || !strings.Contains(string(sources[0].Data), `"region":"North"`) {
			t.Fatalf("collected = %s", sources[0].Data)
		}
	}
	if n := calls(revenueQuery); n != 1 {
		t.Fatalf("gateway requests in one build = %d, want 1", n)
	}

	for _, r := range results {
		if r.Name == "by_region" && !strings.Contains(string(r.Data), `"region":"North"`) {
			t.Errorf("by_region = %s", r.Data)
		}
	}
}

// sqlPlugin is a plugin whose DataSource kind View has its SQL in the spec.
type sqlPlugin struct{}

func (p sqlPlugin) DataSourcePlugin(kind string) (datasource.PluginCollector, bool) {
	return p, kind == "View"
}

func (sqlPlugin) CollectDataSource(_ context.Context, _ string, spec []byte, _ map[string]string, _ string) (*datasource.PluginCollectResult, error) {
	var view struct{ SQL string }
	err := json.Unmarshal(spec, &view)
	return &datasource.PluginCollectResult{DuckDBExpression: view.SQL}, err
}

// TestCollectBound needs one plugin source, whose SQL reads a gateway source.
// What only the others read gets no request.
func TestCollectBound(t *testing.T) {
	const otherQuery = "SELECT 2"
	srv, calls := countingGateway(t, map[string]string{revenueQuery: revenueAnswer, otherQuery: revenueAnswer})
	view := func(name, table string) config.Document {
		return config.Document{Kind: "View", Name: name, Raw: json.RawMessage(`{"kind": "View", "spec": {"sql": "SELECT * FROM ` + table + `"}}`)}
	}
	docs := append(writeGatewayProject(t, map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data.yaml": gatewayManifests + `---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: other
spec:
  type: gateway
  gateway: finance
  query: ` + otherQuery + `
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: other_rows
spec:
  query: SELECT * FROM other
`,
	}), view("bound", "revenue"), view("unbound", "other"))

	sources, diags, err := datasource.Collect(context.Background(), docs, &datasource.CollectOptions{
		PluginRouter: sqlPlugin{},
		Bound:        func(name string) bool { return name == "bound" },
	})
	if err != nil || len(diags) > 0 {
		t.Fatalf("collect: %v %v", err, diags)
	}
	if len(sources) != 1 || sources[0].Name != "bound" || !strings.Contains(string(sources[0].Data), `"region":"North"`) {
		t.Errorf("collected = %v, want the rows of bound", sources)
	}
	if n, other := calls(revenueQuery), calls(otherQuery); n != 1 || other != 0 {
		t.Errorf("gateway requests = %d and %d for the unused one, want 1 and 0", n, other)
	}
}

// TestCollectBound_PluginSecret has a plugin source whose SQL reads a file that
// needs a ConnectionSecret. No other source is bound.
func TestCollectBound_PluginSecret(t *testing.T) {
	session, err := duckdb.OpenSession(t.Context(), duckdb.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close() //nolint:errcheck // test cleanup
	if err := session.InstallAndLoadExtensions(t.Context(), []string{"httpfs"}); err != nil {
		t.Skip("httpfs extension unavailable:", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		io.WriteString(w, "region\nNorth\n") //nolint:errcheck // test server
	}))
	defer srv.Close()
	doc := func(kind, name, spec string) config.Document {
		return config.Document{Kind: kind, Name: name, Raw: json.RawMessage(`{"kind": "` + kind + `", "spec": ` + spec + `}`)}
	}

	sources, diags, err := datasource.Collect(t.Context(), []config.Document{
		doc("ConnectionSecret", "api", `{"type": "http", "http": {"bearerToken": "tok"}}`),
		doc("DataSource", "raw", `{"type": "csv", "path": "`+srv.URL+`/raw.csv"}`),
		doc("View", "bound", `{"sql": "SELECT * FROM read_csv_auto('`+srv.URL+`/rows.csv')"}`),
	}, &datasource.CollectOptions{
		PluginRouter: sqlPlugin{},
		Bound:        func(name string) bool { return name == "bound" },
	})
	if err != nil || len(diags) > 0 {
		t.Fatalf("collect: %v %v", err, diags)
	}
	if len(sources) != 1 || !strings.Contains(string(sources[0].Data), `"region":"North"`) {
		t.Errorf("collected = %v, want the rows of bound", sources)
	}
}

func jsonText(v any) string {
	b, _ := json.Marshal(v) //nolint:errcheck // test helper
	return strings.Trim(string(b), `"`)
}

func TestGatewayTruncatedFailsBuild(t *testing.T) {
	answer := strings.Replace(revenueAnswer, `"truncated":false`, `"truncated":true,"warning":{"code":"ERR_RESULT_TRUNCATED","message":"limit"}`, 1)
	srv, _ := countingGateway(t, map[string]string{revenueQuery: answer})
	docs := writeGatewayProject(t, map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data.yaml": gatewayManifests,
	})
	workdir := filepath.Dir(docs[0].File)

	_, _, err := Execute(context.Background(), workdir, docs, nil)
	if err == nil || !strings.Contains(err.Error(), "DataSource revenue") || !strings.Contains(err.Error(), "Aggregate in the query") {
		t.Fatalf("Execute err = %v", err)
	}
	_, _, err = datasource.Collect(context.Background(), docs, nil)
	if err == nil || !strings.Contains(err.Error(), "cut the answer off") {
		t.Fatalf("Collect err = %v", err)
	}
}

func TestGatewayTwoGatewaysJoined(t *testing.T) {
	fin, finCalls := countingGateway(t, map[string]string{"SELECT region, amount FROM rev": `{"query_id":"a","columns":["region","amount"],"column_types":["VARCHAR","BIGINT"],"rows":[["North","9007199254740993"],["South","5"]],"row_count":2,"truncated":false}`})
	hr, hrCalls := countingGateway(t, map[string]string{"SELECT region, heads FROM staff": `{"query_id":"b","columns":["region","heads"],"column_types":["VARCHAR","INTEGER"],"rows":[["North",3],["South",4]],"row_count":2,"truncated":false}`})
	docs := writeGatewayProject(t, map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + fin.URL + "\"\nhr = \"" + hr.URL + "\"\n",
		"data.yaml": `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: rev
spec:
  type: gateway
  gateway: finance
  query: SELECT region, amount FROM rev
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: staff
spec:
  type: gateway
  gateway: hr
  query: SELECT region, heads FROM staff
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: joined
spec:
  query: SELECT r.region, CAST(r.amount AS VARCHAR) AS amount, s.heads FROM rev r JOIN staff s USING (region) ORDER BY r.region
`,
	})
	results, _, err := Execute(context.Background(), filepath.Dir(docs[0].File), docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	if err := json.Unmarshal(results[0].Data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0]["amount"] != "9007199254740993" || jsonText(rows[0]["heads"]) != "3" {
		t.Fatalf("joined = %v", rows)
	}
	if finCalls("SELECT region, amount FROM rev") != 1 || hrCalls("SELECT region, heads FROM staff") != 1 {
		t.Error("each gateway must get exactly one request")
	}
}

func TestGatewayInlineSource(t *testing.T) {
	const sql = "SELECT inline_gw"
	srv, calls := countingGateway(t, map[string]string{
		sql: `{"query_id":"q-in","columns":["v"],"column_types":["INTEGER"],"rows":[["7"]],"row_count":1,"truncated":false}`,
	})
	docs := writeGatewayProject(t, map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"ds.yaml":   "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: ds\nspec:\n  source:\n    type: gateway\n    gateway: finance\n    query: " + sql + "\n",
	})
	res, _, err := Execute(context.Background(), filepath.Dir(docs[0].File), docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || !strings.Contains(string(res[0].Data), `"v":7`) || calls(sql) != 1 {
		t.Fatalf("result = %+v, calls = %d", res, calls(sql))
	}
}

// A gateway source nothing reads is never fetched, so its failures (not
// configured, denied, cut off) do not break a build that does not need it.
func TestGatewayUnusedSourceIsNotFetched(t *testing.T) {
	const denied = "SELECT denied"
	srv, calls := countingGateway(t, map[string]string{revenueQuery: revenueAnswer, denied: `{"query_id":"q-d","columns":["v"],"column_types":["INTEGER"],"rows":[],"row_count":0,"truncated":true}`})
	docs := writeGatewayProject(t, map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data.yaml": gatewayManifests + `---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: unused_cut
spec:
  type: gateway
  gateway: finance
  query: ` + denied + `
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: unused_unconfigured
spec:
  type: gateway
  gateway: nowhere
  query: SELECT 1
`,
	})
	workdir := filepath.Dir(docs[0].File)
	if _, _, err := Execute(context.Background(), workdir, docs, nil); err != nil {
		t.Fatalf("build failed on a source it does not read: %v", err)
	}
	sources, diags, err := datasource.Collect(context.Background(), docs, nil)
	if err != nil || len(diags) > 0 || len(sources) != 1 {
		t.Fatalf("collect = %d sources, %v, %v", len(sources), diags, err)
	}
	if calls(denied) != 0 || calls(revenueQuery) != 1 {
		t.Fatalf("requests: unused %d, used %d", calls(denied), calls(revenueQuery))
	}
}

// A source a component binds directly ($name) is read even with no DataSet.
func TestGatewaySourceBoundByComponentIsFetched(t *testing.T) {
	const sql = "SELECT bound"
	srv, calls := countingGateway(t, map[string]string{sql: `{"query_id":"q-b","columns":["v"],"column_types":["INTEGER"],"rows":[["3"]],"row_count":1,"truncated":false}`})
	docs := writeGatewayProject(t, map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data.yaml": "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: bound\nspec:\n  type: gateway\n  gateway: finance\n  query: " + sql + "\n" +
			"---\napiVersion: bino.bi/v1alpha1\nkind: Text\nmetadata:\n  name: t\nspec:\n  dataset: $bound\n  value: x\n",
	})
	sources, _, err := datasource.Collect(context.Background(), docs, nil)
	if err != nil || len(sources) != 1 || calls(sql) != 1 {
		t.Fatalf("sources = %d, err = %v, calls = %d", len(sources), err, calls(sql))
	}
}

func TestGatewaySourceReadFromFileQuery(t *testing.T) {
	srv, calls := countingGateway(t, map[string]string{revenueQuery: revenueAnswer})
	docs := writeGatewayProject(t, map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data.yaml": "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: revenue\nspec:\n  type: gateway\n  gateway: finance\n  query: " + revenueQuery + "\n" +
			"---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: ds\nspec:\n  query:\n    $file: ./q/ds.sql\n",
		"q/ds.sql": "SELECT region\nFROM revenue\n",
	})
	res, _, err := Execute(context.Background(), filepath.Dir(docs[0].File), docs, nil)
	if err != nil || len(res) != 1 || !strings.Contains(string(res[0].Data), "North") || calls(revenueQuery) != 1 {
		t.Fatalf("res = %+v, err = %v, calls = %d", res, err, calls(revenueQuery))
	}
}

// changingGateway answers every request with a new value: 1, 2, 3, ...
func changingGateway(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		v := n.Add(1)
		_, _ = fmt.Fprintf(w, `{"query_id":"q-%d","columns":["v"],"column_types":["INTEGER"],"rows":[["%d"]],"row_count":1,"truncated":false}`, v, v)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

// One render reads one answer per query, even when the reuse time ends
// between its DataSets and its embedded payloads.
func TestGatewayScopePinsOneAnswerPerRender(t *testing.T) {
	datasource.SetGatewayReuse(time.Nanosecond)
	t.Cleanup(func() { datasource.SetGatewayReuse(0) })
	srv, n := changingGateway(t)
	docs := writeGatewayProject(t, map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data.yaml": "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: live\nspec:\n  type: gateway\n  gateway: finance\n  query: SELECT live\n" +
			"---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: ds\nspec:\n  dependencies: [live]\n  query: SELECT v FROM live\n",
	})
	workdir := filepath.Dir(docs[0].File)

	ctx := datasource.WithGatewayScope(context.Background())
	res, _, err := Execute(ctx, workdir, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	sources, _, err := datasource.Collect(ctx, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Execute(ctx, workdir, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n.Load() != 1 {
		t.Fatalf("requests in one render = %d, want 1", n.Load())
	}
	for _, data := range []string{string(res[0].Data), string(sources[0].Data), string(again[0].Data)} {
		if !strings.Contains(data, `"v":1`) {
			t.Errorf("data = %s, want the first answer", data)
		}
	}

	// A new render after the reuse time fetches again.
	if _, _, err := Execute(datasource.WithGatewayScope(context.Background()), workdir, docs, nil); err != nil {
		t.Fatal(err)
	}
	if n.Load() != 2 {
		t.Errorf("requests after a new render = %d, want 2", n.Load())
	}
}

// A project in a folder whose name has two dots still writes its cache.
func TestGatewayProjectFolderWithDots(t *testing.T) {
	srv, n := changingGateway(t)
	root := filepath.Join(t.TempDir(), "reports..2024")
	files := map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data.yaml": "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: dots\nspec:\n  type: gateway\n  gateway: finance\n  query: SELECT dots\n" +
			"---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: ds\nspec:\n  query: SELECT v FROM dots\n",
	}
	for name, content := range files {
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDir(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	res, _, err := Execute(context.Background(), root, docs, nil)
	if err != nil || len(res) != 1 || !strings.Contains(string(res[0].Data), `"v":1`) || n.Load() != 1 {
		t.Fatalf("res = %+v, err = %v, requests = %d", res, err, n.Load())
	}
}
