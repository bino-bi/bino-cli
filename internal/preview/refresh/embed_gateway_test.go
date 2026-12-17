package refresh

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/pkg/duckdb"
)

// An embed uses a held answer without the refresh lock while it is within
// the reuse time. With none held, or an older one, it fetches under the
// lock, so embed-only preview still refetches. Unread and misconfigured
// gateway sources do not force the lock.
func TestEmbedGatewayLockAndHeldAnswer(t *testing.T) {
	const reuse = 300 * time.Millisecond
	datasource.SetGatewayReuse(reuse)
	t.Cleanup(func() { datasource.SetGatewayReuse(0) })

	var requests atomic.Int32
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(`{"query_id":"q","columns":["v"],"column_types":["INTEGER"],"rows":[["1"]],"row_count":1,"truncated":false}`))
	}))
	t.Cleanup(gw.Close)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bino.toml"), []byte("[data]\ntoken = \"tok\"\n[data.gateways]\nfinance = \""+gw.URL+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "data.yaml")
	source := func(name, gateway string) config.Document {
		raw, err := json.Marshal(map[string]any{"kind": "DataSource", "metadata": map[string]any{"name": name},
			"spec": map[string]any{"type": "gateway", "gateway": gateway, "query": "SELECT " + name}})
		if err != nil {
			t.Fatal(err)
		}
		return config.Document{Kind: "DataSource", Name: name, File: file, Raw: raw}
	}
	docs := []config.Document{
		source("src", "finance"),
		source("draft", "finance"),  // read by nothing
		source("broken", "missing"), // no such gateway
		{Kind: "Table", Name: "standalone_table", File: file, Raw: []byte(`{"kind":"Table","metadata":{"name":"standalone_table"},"spec":{"dataset":"$src"}}`)},
	}

	session, err := duckdb.OpenSession(context.Background(), duckdb.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })

	mu := &sync.Mutex{}
	var locked bool
	old := renderEmbed
	renderEmbed = func(ctx context.Context, _ string, _ embedTarget, docs []config.Document, _ *Config, _ *render.PluginOptions, _ string, _ *httpserver.Server) ([]byte, error) {
		locked = !mu.TryLock()
		if !locked {
			mu.Unlock()
		}
		_, err := datasource.RegisterViews(ctx, session, docs, nil)
		return []byte("html"), err
	}
	t.Cleanup(func() { renderEmbed = old })

	srv, err := httpserver.New(httpserver.Config{})
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	state.lastDocs = docs
	embed := func(wantLocked bool, wantRequests int32) {
		t.Helper()
		mu.Lock()
		state.embeddingCache = nil
		mu.Unlock()
		if _, err := EmbedByName(context.Background(), "standalone_table", "Table", "", mu, state, &Config{Workdir: dir}, srv); err != nil {
			t.Fatal(err)
		}
		if locked != wantLocked || requests.Load() != wantRequests {
			t.Fatalf("locked = %v, requests = %d; want %v, %d", locked, requests.Load(), wantLocked, wantRequests)
		}
	}

	embed(true, 1)  // nothing held: fetch under the lock
	embed(false, 1) // held and fresh: no lock, no request
	time.Sleep(reuse + 50*time.Millisecond)
	embed(true, 2) // held but old: refetch under the lock
}
