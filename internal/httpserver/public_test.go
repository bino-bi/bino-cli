package httpserver

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bino.bi/bino/internal/logx"
)

// Preview keeps its POST paths and sends none of the headers of serve.
func TestServerWithoutPublic(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.listener.Close()

	for _, tc := range []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/", "", http.StatusOK},
		{http.MethodPost, "/", "", http.StatusOK},
		{http.MethodPost, "/__bino/layout-state", emptyChartSnapshot, http.StatusOK},
	} {
		req := httptest.NewRequestWithContext(context.Background(), tc.method, tc.path, strings.NewReader(tc.body))
		w := httptest.NewRecorder()
		srv.httpServer.Handler.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, w.Code, tc.want)
		}
		for _, name := range []string{"X-Content-Type-Options", "Referrer-Policy"} {
			if got := w.Header().Values(name); len(got) > 0 {
				t.Errorf("%s %s: %s = %q, want none", tc.method, tc.path, name, got)
			}
		}
	}
}

// A visitor who leaves cancels the render. In serve that is no error. The
// answer stays, because a client that only stopped sending still reads it.
func TestHandleRootLogsFailedRender(t *testing.T) {
	for _, tc := range []struct {
		name         string
		public, gone bool
		wantLevel    string
	}{
		{"serve, the visitor is gone", true, true, "debug"},
		{"serve", true, false, "error"},
		{"preview, the visitor is gone", false, true, "error"},
		{"preview", false, false, "error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var log bytes.Buffer
			srv, err := New(Config{Public: tc.public, Logger: logx.NewJSON(&log, &log, true)})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			defer srv.listener.Close()
			srv.SetContentFunc(func(context.Context) ([]byte, string, error) { return nil, "", errors.New("no page") })
			ctx, leave := context.WithCancel(context.Background())
			defer leave()
			if tc.gone {
				leave()
			}
			w := httptest.NewRecorder()
			srv.httpServer.Handler.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodGet, "/", http.NoBody))
			if w.Code != http.StatusInternalServerError {
				t.Errorf("status = %d, want 500", w.Code)
			}
			got := strings.TrimSpace(log.String())
			if strings.Contains(got, "\n") || !strings.Contains(got, `"level":"`+tc.wantLevel+`"`) || !strings.Contains(got, "no page") {
				t.Errorf("log = %s, want one line with level %s", got, tc.wantLevel)
			}
		})
	}
}
