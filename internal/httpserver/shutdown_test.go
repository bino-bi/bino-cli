package httpserver

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/logx"
)

func TestStartShutdown(t *testing.T) {
	tests := []struct {
		name       string
		cfg        Config
		takes      time.Duration // how long the request runs when nobody cancels it
		wantErr    string
		wantStatus int
		wantLog    string // the only line of the log
	}{
		{
			name:       "a request that ends in time gets its answer",
			cfg:        Config{Command: "serve", ShutdownTimeout: 10 * time.Second},
			takes:      200 * time.Millisecond,
			wantStatus: http.StatusOK,
		},
		{
			name:       "a longer request is canceled",
			cfg:        Config{Command: "serve", ShutdownTimeout: 50 * time.Millisecond},
			takes:      time.Minute,
			wantStatus: http.StatusServiceUnavailable,
			wantLog:    `"level":"warn"`,
		},
		{
			name:    "preview waits 5 seconds and fails",
			takes:   time.Minute,
			wantErr: "preview: shutdown failed: context deadline exceeded",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var log bytes.Buffer
			tc.cfg.Logger = logx.NewJSON(&log, &log, false)
			srv, err := New(tc.cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			started := make(chan struct{})
			srv.SetContentFunc(func(ctx context.Context) ([]byte, string, error) {
				close(started)
				select {
				case <-time.After(tc.takes):
					return []byte("done"), "text/plain", nil
				case <-ctx.Done():
					return nil, "", ctx.Err()
				}
			})
			ctx, stop := context.WithCancel(context.Background())
			defer stop()
			stopped := make(chan error, 1)
			go func() { stopped <- srv.Start(ctx) }()

			type answer struct {
				status int
				body   string
			}
			answers := make(chan answer, 1)
			go func() {
				req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL(), http.NoBody)
				if err != nil {
					t.Errorf("build request: %v", err)
					return
				}
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Errorf("GET: %v", err)
					return
				}
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				answers <- answer{resp.StatusCode, string(body)}
			}()
			<-started
			begin := time.Now()
			stop()
			err = <-stopped

			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("Start = %v, want %q", err, tc.wantErr)
				}
				if waited := time.Since(begin); waited < 5*time.Second || waited > 8*time.Second {
					t.Errorf("Start waited %s, want about 5s", waited)
				}
				return
			}
			if err != nil {
				t.Errorf("Start = %v, want nil", err)
			}
			if got := <-answers; got.status != tc.wantStatus || (got.status == http.StatusOK && got.body != "done") {
				t.Errorf("answer = %d %q, want %d", got.status, got.body, tc.wantStatus)
			}
			got := strings.TrimSpace(log.String())
			if tc.wantLog == "" && got != "" || strings.Count(got, "\n") > 0 || !strings.Contains(got, tc.wantLog) {
				t.Errorf("log = %q, want one line with %q", got, tc.wantLog)
			}
		})
	}
}

// An error of the server names the command that runs it.
func TestNewErrorNamesCommand(t *testing.T) {
	taken, err := New(Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer taken.listener.Close()
	addr := taken.listener.Addr().String()
	for command, want := range map[string]string{"": "preview: listen on ", "serve": "serve: listen on "} {
		if _, err := New(Config{ListenAddr: addr, Command: command}); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("New with command %q = %v, want an error that starts with %q", command, err, want)
		}
	}
}

// The log lines about a file that cannot be sent name the command too.
func TestFileErrorNamesCommand(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/chunked.js") {
			w.(http.Flusher).Flush() // no Content-Length
		}
		fmt.Fprint(w, "0123456789")
	}))
	defer upstream.Close()
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, path, cacheDir string
		limit                int64
		want                 string // the start of the line, %s is the command
	}{
		{"asset", "/assets/files/logo", "", 0, "asset proxy failed: %s: asset missing " + file + ".svg"},
		{"engine file", "/cdn/bn-template-engine/v1.0.0/nope.js", "", 0, "cdn proxy failed: %s: template engine file not found: bn-template-engine/v1.0.0/nope.js"},
		{"cache", "/cdn/a.js", file, 0, "cdn proxy failed: %s: cache lookup failed: "},
		{"cache of the engine", "/cdn/bn-template-engine/SNAPSHOT/a.js", file, 0, "cdn proxy failed: %s: ensure cache dir: "},
		{"large file", "/cdn/a.js", "", 5, "cdn proxy failed: %s: upstream body exceeded 5 bytes"},
		{"large file without a length", "/cdn/chunked.js", "", 5, "cdn proxy failed: %s: cdn body exceeded limit (5 bytes)"},
	} {
		for command, name := range map[string]string{"": "preview", "serve": "serve"} {
			t.Run(tc.name+" "+name, func(t *testing.T) {
				var log bytes.Buffer
				srv, err := New(Config{Command: command, CacheDir: tc.cacheDir, CDNBaseURL: upstream.URL + "/", Logger: logx.NewJSON(&log, &log, false)})
				if err != nil {
					t.Fatalf("New: %v", err)
				}
				defer srv.listener.Close()
				srv.maxCDNBytes = tc.limit
				srv.SetLocalAssets([]LocalAsset{{URLPath: "/assets/files/logo", FilePath: file + ".svg"}})
				srv.httpServer.Handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, http.NoBody))
				if want := `"msg":"` + fmt.Sprintf(tc.want, name); !strings.Contains(log.String(), want) {
					t.Errorf("log = %s, want a line with %s", &log, want)
				}
			})
		}
	}
}
