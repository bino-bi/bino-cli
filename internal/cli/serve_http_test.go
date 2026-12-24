package cli

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"bino.bi/bino/internal/httpserver"
)

// serveDo sends a request without a body and returns the status and the
// headers. The path "*" stands for the server itself.
func serveDo(t *testing.T, srv *httpserver.Server, method, path string) (int, http.Header) {
	t.Helper()
	target := srv.URL()
	if path != "*" {
		target += path
	}
	req, err := http.NewRequestWithContext(context.Background(), method, target, http.NoBody)
	if err != nil {
		t.Fatalf("build request %s %s: %v", method, path, err)
	}
	if path == "*" {
		req.URL.Opaque = "*"
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, resp.Header
}

// Every response of serve carries both security headers, and serve answers
// GET and HEAD only.
func TestServeServer_HeadersAndMethods(t *testing.T) {
	srv := startServeTestServer(t)
	logo := filepath.Join(t.TempDir(), "logo.svg")
	if err := os.WriteFile(logo, []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv.SetLocalAssets([]httpserver.LocalAsset{{URLPath: "/assets/files/logo", FilePath: logo, MediaType: "image/svg+xml"}})
	srv.SetContentRoutes(map[string]httpserver.ContentFunc{"/sales": httpserver.StaticContent([]byte("<p>page</p>"), serveContentType)})

	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/sales", http.StatusOK},
		{http.MethodHead, "/sales", http.StatusOK},
		{http.MethodGet, "/assets/files/logo", http.StatusOK},
		{http.MethodHead, "/assets/files/logo", http.StatusOK},
		{http.MethodGet, "/healthz", http.StatusOK},
		{http.MethodGet, "/missing", http.StatusNotFound},
		{http.MethodGet, "/assets/files/missing", http.StatusNotFound},
		{http.MethodGet, "/__bino/data/dataset/sales?hash=1", http.StatusNotFound},
		{http.MethodPost, "/sales", http.StatusMethodNotAllowed},
		{http.MethodPost, "/missing", http.StatusMethodNotAllowed},
		{http.MethodPost, "/__bino/layout-state", http.StatusMethodNotAllowed},
		{http.MethodPost, "/__bino/embedding/override", http.StatusMethodNotAllowed},
		{http.MethodPut, "/sales", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/sales", http.StatusMethodNotAllowed},
		{http.MethodOptions, "/sales", http.StatusMethodNotAllowed},
		{http.MethodOptions, "*", http.StatusMethodNotAllowed},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			status, header := serveDo(t, srv, tc.method, tc.path)
			if status != tc.want {
				t.Errorf("status = %d, want %d", status, tc.want)
			}
			for name, want := range map[string]string{
				"X-Content-Type-Options": "nosniff",
				"Referrer-Policy":        "no-referrer",
			} {
				if got := header.Values(name); !slices.Equal(got, []string{want}) {
					t.Errorf("%s = %q, want one value %q", name, got, want)
				}
			}
			if allow := header.Get("Allow"); tc.want == http.StatusMethodNotAllowed && allow != "GET, HEAD" {
				t.Errorf("Allow = %q, want GET, HEAD", allow)
			}
		})
	}
}
