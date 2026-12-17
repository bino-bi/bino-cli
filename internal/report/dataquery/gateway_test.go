package dataquery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

// The locked session may read the gateway scratch file, and nothing else
// in the project.
func TestQueryReadsGatewaySourceInLockedSession(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"query_id":"q","columns":["region","amount"],"column_types":["VARCHAR","DECIMAL(18,2)"],"rows":[["North","1.25"]],"row_count":1,"truncated":false}`))
	}))
	t.Cleanup(srv.Close)
	root := t.TempDir()
	files := map[string]string{
		"bino.toml":       "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + srv.URL + "\"\n",
		"data/secret.csv": "token,v\nhunter2,1\n",
		"sources.yaml": `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: revenue
spec:
  type: gateway
  gateway: finance
  query: SELECT region, amount FROM erp.revenue
`,
	}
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
	docs, amb := config.ResolveForIntrospection(docs)

	res, err := Query(context.Background(), docs, amb, "SELECT region, CAST(amount AS VARCHAR) AS amount FROM revenue", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || res.Rows[0][0] != "North" || res.Rows[0][1] != "1.25" {
		t.Fatalf("rows = %v", res.Rows)
	}

	_, err = Query(context.Background(), docs, amb, "SELECT * FROM revenue, read_csv('"+filepath.ToSlash(filepath.Join(root, "data", "secret.csv"))+"')", 0)
	if err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("reading another project file must fail, got %v", err)
	}
}
