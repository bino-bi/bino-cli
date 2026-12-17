package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/pkg/duckdb"
)

// The fact sheet and the build log name the gateway and its query id, and
// never carry the token.
func TestGatewayFactsWithoutToken(t *testing.T) {
	const token = "tok-factsheet-7c1e"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"query_id":"q-facts","columns":["v"],"column_types":["INTEGER"],"rows":[[1]],"row_count":1,"truncated":false}`))
	}))
	t.Cleanup(srv.Close)
	root := t.TempDir()
	t.Setenv("FACTS_GW_TOKEN", token)
	writeFile := func(name, content string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeFile("bino.toml", "[data.gateways]\nfinance = \""+srv.URL+"\"\n[data]\ntoken = \"${FACTS_GW_TOKEN}\"\n")
	writeFile("data.yaml", "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: facts_src\nspec:\n  type: gateway\n  gateway: finance\n  query: SELECT facts\n")
	docs, err := config.LoadDir(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}

	var logs []duckdb.QueryExecMeta
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Fatal(err)
	}
	opts.QueryExecLogger = func(m duckdb.QueryExecMeta) { logs = append(logs, m) }
	session, err := duckdb.OpenSession(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close() //nolint:errcheck // test teardown
	if _, err := datasource.RegisterViews(context.Background(), session, docs, &datasource.ViewsOptions{GatewayAll: true}); err != nil {
		t.Fatal(err)
	}

	row := datasourceRow(root, docs[0], docs[0].Raw)
	if row.Gateway != "finance" || row.QueryID != "q-facts" || !row.Ephemeral {
		t.Errorf("fact sheet row = %+v", row)
	}
	entries := make([]buildlog.QueryEntry, 0, len(logs))
	for _, m := range logs {
		entries = append(entries, buildlog.BuildQueryEntry(m, buildlog.EmbedOptions{}))
	}
	all, err := json.Marshal(map[string]any{"row": row, "log": entries})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(all), token) {
		t.Fatalf("token leaked: %s", all)
	}
	if !strings.Contains(string(all), `"query_type":"gateway_fetch"`) || !strings.Contains(string(all), `"gateway":"finance","query_id":"q-facts"`) {
		t.Errorf("build log misses the gateway fetch: %s", all)
	}
}

func TestCommandEnvRefusesDataToken(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "bino.toml"), []byte("[build.env]\nBINO_DATA_TOKEN = \"tok-env-table\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := initCommandEnv(context.Background(), &cobra.Command{}, root, "build", logx.Nop())
	if err == nil || !strings.Contains(err.Error(), "BINO_DATA_TOKEN cannot be set in bino.toml") {
		t.Fatalf("err = %v", err)
	}
	if _, ok := os.LookupEnv("BINO_DATA_TOKEN"); ok {
		t.Error("the table value reached the environment")
	}
}
