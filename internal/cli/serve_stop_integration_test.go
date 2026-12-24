//go:build integration && !windows

package cli

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"bino.bi/bino/internal/report/datasource"
)

// serveToml is the bino.toml of a project with the pinned engine.
func serveToml(t *testing.T) string {
	t.Helper()
	pin, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	_, version, _ := strings.Cut(string(pin), "ARG ENGINE_VERSION=")
	version, _, _ = strings.Cut(version, "\n")
	return "report-id = \"serve-stop\"\nengine-version = \"" + version + "\"\n"
}

// TestIntegration_ServeSIGTERM stops the real command during a long render, in a
// project with a plugin. It needs the full time that serve gives to running
// requests.
func TestIntegration_ServeSIGTERM(t *testing.T) {
	bin := t.TempDir()
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "../../cmd/bino", "../plugin/testdata/reloadplugin").CombinedOutput(); err != nil {
		t.Fatalf("build bino: %v\n%s", err, out)
	}
	workdir := writeServeValueProject(t, `[{name: NOTE, type: number, default: "1"}]`, "main",
		serveValueTable("  query: SELECT sum(hash(a.range + b.range) % 7)::DOUBLE AS ac1 FROM range(${NOTE}) a, range(1000000) b"))
	writeFiles(t, workdir, map[string]string{"bino.toml": serveToml(t) + "[plugins.reloadtest]\npath = \"" + bin + "/reloadplugin\"\n"})

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(bin, "bino"), "serve", "--work-dir", workdir, "--live", "dash", "--addr", "127.0.0.1:0", "--log-sql")
	cmd.Env = append(os.Environ(), "BINO_DISABLE_UPDATE_CHECK=1")
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout = cmd.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	var log strings.Builder
	status := make(chan int, 1)
	lines := bufio.NewScanner(stderr)
	for lines.Scan() {
		line := lines.Text()
		log.WriteString(line + "\n")
		if _, url, ok := strings.Cut(line, "Serving at "); ok {
			go func() {
				req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url+"/?NOTE=1000000", http.NoBody)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					status <- 0
					return
				}
				resp.Body.Close()
				status <- resp.StatusCode
			}()
		}
		if strings.Contains(line, "range(1000000) a") {
			_ = cmd.Process.Signal(syscall.SIGTERM)
		}
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("bino serve ended with %v, want exit code 0:\n%s", err, &log)
	}
	if got := <-status; got != http.StatusServiceUnavailable {
		t.Errorf("status of the stopped render = %d, want 503", got)
	}
	if warn, fail := strings.Count(log.String(), "WARN"), strings.Count(log.String(), "ERR"); warn != 1 || fail != 0 {
		t.Errorf("log has %d warnings and %d errors, want one warning:\n%s", warn, fail, &log)
	}
}

// TestIntegration_ServeCacheTTL asks the real command for the same page twice.
// The times are far apart, so a slow machine gives the same result.
func TestIntegration_ServeCacheTTL(t *testing.T) {
	t.Setenv("CI", "1") // no update check
	t.Cleanup(func() { datasource.SetGatewayReuse(0) })
	workdir := writeServeValueProject(t, `[{name: NOTE, type: number, default: "1"}]`, "main",
		serveValueTable("  query: SELECT count(*)::DOUBLE AS ac1 FROM range(${NOTE}) a"))
	writeFiles(t, workdir, map[string]string{"bino.toml": serveToml(t) + "[serve.args]\ncache-ttl = \"0s\"\n"})

	for _, tt := range []struct {
		name    string
		flag    []string
		renders int
	}{
		{"off in bino.toml", nil, 2},
		{"one hour as a flag", []string{"--cache-ttl", "1h"}, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
			defer cancel()
			out, in := io.Pipe()
			root := newRootCommand()
			root.SetOut(in)
			root.SetErr(in)
			root.SetArgs(append([]string{"serve", "--work-dir", workdir, "--live", "dash", "--addr", "127.0.0.1:0", "--log-sql"}, tt.flag...))
			go func() { in.CloseWithError(root.ExecuteContext(ctx)) }()

			var log strings.Builder
			var visit sync.WaitGroup
			lines := bufio.NewScanner(out)
			for lines.Scan() {
				log.WriteString(lines.Text() + "\n")
				if _, url, ok := strings.Cut(lines.Text(), "Serving at "); ok {
					visit.Go(func() {
						defer cancel()
						for range 2 {
							req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url+"/?NOTE=2", http.NoBody)
							resp, err := http.DefaultClient.Do(req)
							if err != nil {
								t.Error(err)
								return
							}
							resp.Body.Close()
							if resp.StatusCode != http.StatusOK {
								t.Errorf("status = %d, want 200", resp.StatusCode)
							}
						}
					})
				}
			}
			visit.Wait()
			if err := lines.Err(); err != nil {
				t.Fatalf("bino serve: %v\n%s", err, &log)
			}
			if got := strings.Count(log.String(), "range(2) a"); got != tt.renders {
				t.Errorf("two requests rendered the page %d times, want %d:\n%s", got, tt.renders, &log)
			}
		})
	}
}
