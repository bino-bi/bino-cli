package daemon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
)

// Column lookups in the editor never send the gateway query; they read the
// answer the last build or preview fetched.
func TestGatewayColumnLookupsNeverFetch(t *testing.T) {
	var requests atomic.Int32
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(`{"query_id":"q-1","columns":["region","amount"],"column_types":["VARCHAR","DOUBLE"],"rows":[["EU",1.5]],"row_count":1,"truncated":false}`))
	}))
	t.Cleanup(gw.Close)

	root := t.TempDir()
	files := map[string]string{
		"bino.toml": "[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \"" + gw.URL + "\"\n",
		"data.yaml": "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: revenue\nspec:\n  type: gateway\n  gateway: finance\n  query: SELECT 1\n" +
			"---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: by_region\nspec:\n  query: SELECT region FROM revenue\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	srv := newWizardTestServer(t, root)
	ctx := context.Background()

	if err := srv.state.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.state.IntrospectColumns(ctx, "revenue"); err == nil {
		t.Error("columns of a gateway source that was never fetched should fail")
	}
	if n := requests.Load(); n != 0 {
		t.Fatalf("lookups sent %d requests, want 0", n)
	}

	docs, err := config.LoadDir(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := dataset.Execute(ctx, root, docs, nil); err != nil {
		t.Fatal(err)
	}
	if err := srv.state.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"revenue", "by_region"} {
		cols, err := srv.state.IntrospectColumns(ctx, name)
		if err != nil || !slices.Contains(cols, "region") {
			t.Errorf("columns of %s = %v, %v", name, cols, err)
		}
	}
	if n := requests.Load(); n != 1 {
		t.Fatalf("requests = %d, want 1 (the build only)", n)
	}
}
