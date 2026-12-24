package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// serve reads the prefix once from a path and answers without it too.
func TestServerWithBasePath(t *testing.T) {
	srv, err := New(Config{Public: true, BasePath: "/dash"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.listener.Close()
	echo := func(ctx context.Context) ([]byte, string, error) {
		return []byte(GetRequestInfo(ctx).Path), "text/plain; charset=utf-8", nil
	}
	srv.SetContentFunc(echo)
	srv.SetContentRoutes(map[string]ContentFunc{"/": echo, "/regions": echo, "/dashboard": echo})
	srv.PutDataset("rows a/b", "h1", []byte(`[]`))

	for _, tt := range []struct {
		target   string
		status   int
		body     string
		location string
	}{
		{target: "/dash", status: http.StatusOK, body: "/"},
		{target: "/dash?x=1", status: http.StatusOK, body: "/"},
		{target: "/dash/", status: http.StatusOK, body: "/"},
		{target: "/", status: http.StatusOK, body: "/"},
		{target: "/dash/regions", status: http.StatusOK, body: "/regions"},
		{target: "/regions", status: http.StatusOK, body: "/regions"},
		{target: "/dashboard", status: http.StatusOK, body: "/dashboard"},
		{target: "/dash/dashboard", status: http.StatusOK, body: "/dashboard"},
		{target: "/dash/healthz", status: http.StatusOK},
		{target: "/healthz", status: http.StatusOK},
		{target: "/dash/dash/healthz", status: http.StatusNotFound},
		{target: "/dash/dash/regions", status: http.StatusNotFound},
		{target: "/dash/dash", status: http.StatusNotFound},
		{target: "/dash/__bino/static/serve.js", status: http.StatusOK},
		// The names of data and assets can have an encoded slash.
		{target: "/dash/__bino/data/dataset/rows%20a%2Fb?hash=h1", status: http.StatusOK, body: "[]"},
		{target: "/__bino/data/dataset/rows%20a%2Fb?hash=h1", status: http.StatusOK, body: "[]"},
		{target: "/__bino/data/dataset/rows%20a/b?hash=h1", status: http.StatusOK, body: "[]"},
		// The prefix can be encoded too.
		{target: "/%64ash", status: http.StatusOK, body: "/"},
		{target: "/%64ash/", status: http.StatusOK, body: "/"},
		{target: "/%64ash/regions", status: http.StatusOK, body: "/regions"},
		{target: "/%64ash/__bino/data/dataset/rows%20a%2Fb?hash=h1", status: http.StatusOK, body: "[]"},
		{target: "/%64ash/%64ash/regions", status: http.StatusNotFound},
		// The router redirects some paths, the browser needs the prefix there.
		{target: "/dash/assets", status: http.StatusTemporaryRedirect, location: "/dash/assets/"},
		{target: "/assets", status: http.StatusTemporaryRedirect, location: "/dash/assets/"},
		{target: "/dash//regions?x=1", status: http.StatusTemporaryRedirect, location: "/dash/regions?x=1"},
		{target: "//regions", status: http.StatusTemporaryRedirect, location: "/dash/regions"},
		{target: "//dashboard", status: http.StatusTemporaryRedirect, location: "/dash/dashboard"},
		{target: "//dash/regions?x=1", status: http.StatusTemporaryRedirect, location: "/dash/regions?x=1"},
		{target: "//dash?x=1", status: http.StatusTemporaryRedirect, location: "/dash?x=1"},
		{target: "/dash/dash//regions", status: http.StatusTemporaryRedirect, location: "/dash/dash/regions"},
	} {
		w := httptest.NewRecorder()
		srv.httpServer.Handler.ServeHTTP(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, tt.target, http.NoBody))
		if w.Code != tt.status || w.Header().Get("Location") != tt.location {
			t.Errorf("GET %s = %d to %q, want %d to %q", tt.target, w.Code, w.Header().Get("Location"), tt.status, tt.location)
		}
		if tt.body != "" && w.Body.String() != tt.body {
			t.Errorf("GET %s = %q, want %q", tt.target, w.Body, tt.body)
		}
	}
}
