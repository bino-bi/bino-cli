package httpserver

import (
	"bytes"
	"context"
	"io"
	"net/http"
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
