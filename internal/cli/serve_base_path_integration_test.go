//go:build integration && !windows

package cli

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"bino.bi/bino/internal/report/datasource"
)

// TestIntegration_ServeBasePath starts the real command with a base path in
// bino.toml.
func TestIntegration_ServeBasePath(t *testing.T) {
	t.Setenv("CI", "1") // no update check
	t.Cleanup(func() { datasource.SetGatewayReuse(0) })
	workdir := writeServeLinksProject(t)
	writeFiles(t, workdir, map[string]string{"bino.toml": serveToml(t) + "[serve.args]\nbase-path = \"/dash/\"\n"})

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	out, in := io.Pipe()
	root := newRootCommand()
	root.SetOut(in)
	root.SetErr(in)
	root.SetArgs([]string{"serve", "--work-dir", workdir, "--live", "dash", "--addr", "127.0.0.1:0"})
	go func() { in.CloseWithError(root.ExecuteContext(ctx)) }()

	var log strings.Builder
	var visit sync.WaitGroup
	lines := bufio.NewScanner(out)
	for lines.Scan() {
		log.WriteString(lines.Text() + "\n")
		_, url, ok := strings.Cut(lines.Text(), "Serving at ")
		if !ok {
			continue
		}
		visit.Go(func() {
			defer cancel()
			if !strings.HasSuffix(url, "/dash") {
				t.Errorf("the log has the address %s, want one with /dash", url)
			}
			for path, want := range map[string]string{
				"":                      `src="/dash/__bino/static/serve.js"`,
				"/manifest.webmanifest": `"id":"/dash/"`,
				"/assets/files/logo":    "<svg/>",
			} {
				req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url+path, http.NoBody)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Error(err)
					return
				}
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), want) {
					t.Errorf("GET %s = %d without %s:\n%s", url+path, resp.StatusCode, want, body)
				}
				if report, err := decodeServeContext(string(body)); err == nil && !strings.Contains(report, "/dash/assets/files/logo") {
					t.Errorf("no base path in the report:\n%s", report)
				}
			}
		})
	}
	visit.Wait()
	if t.Failed() || !strings.Contains(log.String(), "Serving at ") {
		t.Fatalf("log:\n%s", &log)
	}
}
