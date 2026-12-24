package httpserver

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"bino.bi/bino/internal/logx"
)

var logLevelRe = regexp.MustCompile(`"level":"(\w+)"`)

// logLevels returns the level of each line of a JSON log.
func logLevels(log string) []string {
	matches := logLevelRe.FindAllStringSubmatch(log, -1)
	levels := make([]string, 0, len(matches))
	for _, m := range matches {
		levels = append(levels, m[1])
	}
	return levels
}

func TestStartShutdown(t *testing.T) {
	tests := []struct {
		name       string
		cfg        Config
		takes      time.Duration // how long the request runs when nobody cancels it
		wantErr    string
		wantStatus int
		wantLog    []string // the levels of the lines
	}{
		{
			name:       "a request that ends in time gets its answer",
			cfg:        Config{Command: "serve", ShutdownTimeout: 10 * time.Second},
			takes:      500 * time.Millisecond,
			wantStatus: http.StatusOK,
			wantLog:    []string{"info"},
		},
		{
			name:       "nobody has to wait for a short request",
			cfg:        Config{Command: "serve", ShutdownTimeout: 10 * time.Second},
			takes:      time.Millisecond,
			wantStatus: http.StatusOK,
		},
		{
			name:       "a longer request is canceled",
			cfg:        Config{Command: "serve", ShutdownTimeout: 300 * time.Millisecond},
			takes:      time.Minute,
			wantStatus: http.StatusServiceUnavailable,
			wantLog:    []string{"info", "warn"},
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
			if got := logLevels(log.String()); !slices.Equal(got, tc.wantLog) {
				t.Errorf("log has the levels %q, want %q:\n%s", got, tc.wantLog, &log)
			}
		})
	}
}

// A connection without a request, which a browser opens ahead of time, does not
// hold up the end of serve.
func TestStartShutdownUnusedConnection(t *testing.T) {
	var log bytes.Buffer
	srv, err := New(Config{Command: "serve", ShutdownTimeout: 10 * time.Second, Logger: logx.NewJSON(&log, &log, false)})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	accepted := make(chan struct{})
	srv.httpServer.ConnContext = func(ctx context.Context, _ net.Conn) context.Context {
		close(accepted)
		return ctx
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	stopped := make(chan error, 1)
	go func() { stopped <- srv.Start(ctx) }()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", srv.listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	<-accepted
	stop()
	select {
	case err := <-stopped:
		if err != nil || log.Len() > 0 {
			t.Errorf("Start = %v, want nil and no log:\n%s", err, &log)
		}
	case <-time.After(3 * time.Second):
		t.Error("the server waits, but nothing runs")
	}
}

// infoLogger passes on the info lines.
type infoLogger struct {
	logx.Logger
	lines chan string
}

func (l infoLogger) Infof(format string, args ...any) { l.lines <- fmt.Sprintf(format, args...) }

// A second signal ends the wait for the running requests.
func TestStartShutdownSecondSignal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a process cannot send itself a signal")
	}
	signals := make(chan os.Signal, 1) // so that the signal does not end the test
	signal.Notify(signals, syscall.SIGTERM)
	defer signal.Stop(signals)

	log := infoLogger{logx.Nop(), make(chan string, 1)}
	srv, err := New(Config{Command: "serve", ShutdownTimeout: time.Minute, Logger: log})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	started := make(chan struct{})
	srv.SetContentFunc(func(ctx context.Context) ([]byte, string, error) {
		close(started)
		<-ctx.Done()
		return nil, "", ctx.Err()
	})
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	stopped := make(chan error, 1)
	go func() { stopped <- srv.Start(ctx) }()
	status := make(chan int, 1)
	go func() {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL(), http.NoBody)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			status <- 0
			return
		}
		resp.Body.Close()
		status <- resp.StatusCode
	}()
	<-started
	stop()
	select {
	case line := <-log.lines:
		if !strings.Contains(line, "1m0s") || !strings.Contains(line, "Ctrl+C again") {
			t.Errorf("log = %q, want the time and how to stop now", line)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the server does not say that it waits")
	}
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := self.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("Start = %v, want nil", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the server still waits after the second signal")
	}
	if got := <-status; got != http.StatusServiceUnavailable {
		t.Errorf("status of the canceled request = %d, want 503", got)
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
