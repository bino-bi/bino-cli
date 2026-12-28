package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/daemon"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/mcp"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/pkg/duckdb"
)

// newTestState builds a daemon State over root without eagerly installing
// DuckDB extensions (the sample/temp projects use only inline + CSV data, which
// need none). Eager extension install hits the network and is exercised by the
// stdio smoke test instead.
func newTestState(t *testing.T, root string) *daemon.State {
	t.Helper()
	ctx := context.Background()
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		t.Fatalf("duckdb options: %v", err)
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		t.Fatalf("open session: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	state, err := daemon.NewState(root, session, logx.Nop())
	if err != nil {
		t.Fatalf("new state: %v", err)
	}
	t.Cleanup(state.Close)
	if err := state.Refresh(ctx); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	return state
}

// startMCPDaemon brings up a daemon HTTP server with /mcp mounted over the
// sample project and returns a connected upstream MCP client session.
func startMCPDaemon(t *testing.T) *mcpsdk.ClientSession {
	t.Helper()
	ctx := context.Background()

	root, err := filepath.Abs("../../docs/samples/sales-dashboard")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	state := newTestState(t, root)

	deps := mcp.Deps{State: state}
	handler := mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server {
		return mcp.NewServer(deps)
	}, nil)

	srv, err := daemon.NewServer(daemon.ServerConfig{ListenAddr: "127.0.0.1:0", State: state, MCPHandler: handler})
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	srvCtx, cancel := context.WithCancel(ctx)
	t.Cleanup(cancel)
	go func() { _ = srv.Start(srvCtx) }()

	endpoint := fmt.Sprintf("http://127.0.0.1:%d/mcp", srv.Port())
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "v0"}, nil)
	upstream, err := client.Connect(ctx, &mcpsdk.StreamableClientTransport{Endpoint: endpoint, HTTPClient: daemon.TokenClient(srv.Token())}, nil)
	if err != nil {
		t.Fatalf("connect %s: %v", endpoint, err)
	}
	t.Cleanup(func() { _ = upstream.Close() })
	return upstream
}

func callListKinds(t *testing.T, cs *mcpsdk.ClientSession) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: "list_kinds", Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call list_kinds: %v", err)
	}
	if res.IsError {
		t.Fatalf("list_kinds error: %+v", res.Content)
	}
	tc, ok := res.Content[0].(*mcpsdk.TextContent)
	if !ok {
		t.Fatalf("content[0] = %T", res.Content[0])
	}
	return tc.Text
}

// TestDaemonMCPMount verifies the daemon serves the MCP over Streamable HTTP.
func TestDaemonMCPMount(t *testing.T) {
	upstream := startMCPDaemon(t)

	if got := callListKinds(t, upstream); !strings.Contains(got, "Table") {
		t.Errorf("list_kinds over HTTP missing Table: %s", got)
	}

	rr, err := upstream.ReadResource(context.Background(), &mcpsdk.ReadResourceParams{URI: "bino://schema"})
	if err != nil {
		t.Fatalf("read bino://schema: %v", err)
	}
	if len(rr.Contents) == 0 || !strings.Contains(rr.Contents[0].Text, "properties") {
		t.Errorf("bino://schema over HTTP looks wrong: %+v", rr.Contents)
	}

	// The daemon's /mcp serves the skill prompts too, not only the stdio entrypoint.
	if !hasPrompt(t, upstream, "bino-ibcs") {
		t.Error("prompt bino-ibcs missing over HTTP")
	}
}

// checkReviewApp checks that a server declares MCP Apps and serves the page
// its review tool names, as `bino mcp --list-apps --json` prints it.
func checkReviewApp(t *testing.T, cs *mcpsdk.ClientSession) {
	t.Helper()
	ctx := context.Background()
	if _, ok := cs.InitializeResult().Capabilities.Extensions[mcp.AppsExtension]; !ok {
		t.Error("the ui extension is not declared")
	}
	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	uri := ""
	for _, tool := range tools.Tools {
		if tool.Name == "review_report" {
			uri, _ = tool.Meta["ui/resourceUri"].(string)
		}
	}
	list, err := cs.ListResources(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(list.Resources, func(r *mcpsdk.Resource) bool { return r.URI == uri }) {
		t.Fatalf("the page %q is not listed", uri)
	}
	res, err := cs.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := printMCPApps(&buf, true); err != nil {
		t.Fatal(err)
	}
	var printed struct{ Apps []mcp.AppPage }
	if err := json.Unmarshal(buf.Bytes(), &printed); err != nil {
		t.Fatal(err)
	}
	got, want := res.Contents[0], printed.Apps[0]
	if len(printed.Apps) != 1 || got.Text != want.Text || got.URI != want.URI || got.MIMEType != want.MIMEType {
		t.Error("the served page is not the printed one")
	}
	if sum := sha256.Sum256([]byte(want.Text)); want.Digest != "sha256:"+hex.EncodeToString(sum[:]) || want.MinFormat < 1 || want.Format < want.MinFormat {
		t.Errorf("digest %s, formats %d to %d", want.Digest, want.MinFormat, want.Format)
	}
	if strings.Contains(want.Text, "{{") || strings.Contains(want.Text, "://") {
		t.Error("the page has a placeholder or an address in it")
	}
}

func hasPrompt(t *testing.T, cs *mcpsdk.ClientSession, name string) bool {
	t.Helper()
	res, err := cs.ListPrompts(context.Background(), nil)
	if err != nil {
		t.Fatalf("list prompts: %v", err)
	}
	for _, p := range res.Prompts {
		if p.Name == name {
			return true
		}
	}
	return false
}

// TestProxyForwarding verifies the stdio->daemon forwarding proxy: a second
// client talking to the mirrored local server reaches the daemon two hops away.
func TestProxyForwarding(t *testing.T) {
	ctx := context.Background()
	upstream := startMCPDaemon(t)

	local := newProxyServer()
	if err := mirrorUpstream(ctx, local, upstream); err != nil {
		t.Fatalf("mirror upstream: %v", err)
	}

	clientTransport, serverTransport := mcpsdk.NewInMemoryTransports()
	ls, err := local.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("local connect: %v", err)
	}
	t.Cleanup(func() { _ = ls.Close() })

	proxyClient := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "proxytest", Version: "v0"}, nil)
	pcs, err := proxyClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("proxy client connect: %v", err)
	}
	t.Cleanup(func() { _ = pcs.Close() })

	// Tool call forwarded through: proxyClient -> local -> upstream -> daemon HTTP.
	if got := callListKinds(t, pcs); !strings.Contains(got, "DataSet") {
		t.Errorf("list_kinds through proxy missing DataSet: %s", got)
	}

	// The build tools pass through like any other.
	tools, err := pcs.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools through proxy: %v", err)
	}
	if !slices.ContainsFunc(tools.Tools, func(tool *mcpsdk.Tool) bool { return tool.Name == "list_points" }) {
		t.Error("list_points missing through proxy")
	}

	checkReviewApp(t, upstream)
	checkReviewApp(t, pcs)

	// Resource template forwarded through both hops.
	rr, err := pcs.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: "bino://schema/Table"})
	if err != nil {
		t.Fatalf("read bino://schema/Table through proxy: %v", err)
	}
	if len(rr.Contents) == 0 || !strings.Contains(rr.Contents[0].Text, "$defs") {
		t.Errorf("templated resource through proxy looks wrong: %+v", rr.Contents)
	}

	// Prompts forwarded through both hops.
	if !hasPrompt(t, pcs, "bino-concepts") {
		t.Fatal("prompt bino-concepts missing through proxy")
	}
	pr, err := pcs.GetPrompt(ctx, &mcpsdk.GetPromptParams{Name: "bino-concepts"})
	if err != nil {
		t.Fatalf("get prompt bino-concepts through proxy: %v", err)
	}
	tc, ok := pr.Messages[0].Content.(*mcpsdk.TextContent)
	if !ok || !strings.HasPrefix(tc.Text, "# How bino thinks") {
		t.Errorf("prompt through proxy looks wrong: %+v", pr.Messages)
	}
}

// TestResolveMCPRoot covers the MCP server's project-root resolution, including
// the fallback that lets it start in a folder that is not yet a bino project so
// an agent can scaffold in place instead of bootstrapping via a separate CLI call.
func TestResolveMCPRoot(t *testing.T) {
	t.Run("empty folder falls back to the working directory", func(t *testing.T) {
		dir := t.TempDir()

		root, initialized, err := resolveMCPRoot(dir)
		if err != nil {
			t.Fatalf("resolveMCPRoot(%q) errored on a not-yet-initialized folder: %v", dir, err)
		}
		if initialized {
			t.Errorf("initialized = true, want false (no bino.toml present)")
		}
		if want, _ := filepath.Abs(dir); root != want {
			t.Errorf("root = %q, want the working directory %q", root, want)
		}
	})

	t.Run("existing project resolves to the project root", func(t *testing.T) {
		dir := t.TempDir()
		writeProjectConfig(t, dir)

		root, initialized, err := resolveMCPRoot(dir)
		if err != nil {
			t.Fatalf("resolveMCPRoot(%q): %v", dir, err)
		}
		if !initialized {
			t.Errorf("initialized = false, want true (bino.toml present)")
		}
		if want, _ := filepath.Abs(dir); root != want {
			t.Errorf("root = %q, want %q", root, want)
		}
	})

	t.Run("subdirectory walks up to the project root", func(t *testing.T) {
		dir := t.TempDir()
		writeProjectConfig(t, dir)
		sub := filepath.Join(dir, "datasets")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}

		root, initialized, err := resolveMCPRoot(sub)
		if err != nil {
			t.Fatalf("resolveMCPRoot(%q): %v", sub, err)
		}
		if !initialized {
			t.Errorf("initialized = false, want true (ancestor bino.toml present)")
		}
		if want, _ := filepath.Abs(dir); root != want {
			t.Errorf("root = %q, want ancestor project root %q", root, want)
		}
	})

	t.Run("nonexistent directory errors", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "does-not-exist")
		if _, _, err := resolveMCPRoot(missing); err == nil {
			t.Errorf("resolveMCPRoot(%q) = nil error, want a resolution error", missing)
		}
	})
}

func writeProjectConfig(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, pathutil.ProjectConfigFile)
	if err := os.WriteFile(path, []byte("name = \"test\"\n"), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
