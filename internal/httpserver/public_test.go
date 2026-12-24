package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
