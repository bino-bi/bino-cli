package httpserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"

	"bino.bi/bino/internal/web"
)

// A browser may keep a web file only at the address with its version.
func TestWebFiles(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.listener.Close()

	const forever = "public, max-age=31536000, immutable"
	for _, tt := range []struct {
		target, cacheControl, encoding, begin string
	}{
		{"/__bino/static/serve.js" + web.VersionQuery(), forever, "br", ""},
		{"/__bino/shared/tokens.css" + web.VersionQuery(), forever, "br", "/* BinoBI"},
		{"/__bino/shared/tokens.css", "no-cache", "br", "/* BinoBI"},
		{"/__bino/shared/tokens.css?v=", "no-cache", "br", "/* BinoBI"},
		{"/__bino/shared/tokens.css?v=000000000000", "no-cache", "br", "/* BinoBI"},
		{"/__bino/shared/tokens.css" + web.VersionQuery() + "0", "no-cache", "br", "/* BinoBI"},
		{"/__bino/assets/favicon.png" + web.VersionQuery(), forever, "", "\x89PNG"},
	} {
		t.Run(tt.target, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, http.NoBody)
			req.Header.Set("Accept-Encoding", "gzip, br")
			rec := httptest.NewRecorder()
			srv.httpServer.Handler.ServeHTTP(rec, req)
			if got := rec.Header().Get("Cache-Control"); rec.Code != http.StatusOK || got != tt.cacheControl {
				t.Errorf("status %d, Cache-Control %q, want 200 and %q", rec.Code, got, tt.cacheControl)
			}
			body := io.Reader(rec.Body)
			if got := rec.Header().Get("Content-Encoding"); got != tt.encoding {
				t.Fatalf("Content-Encoding = %q, want %q", got, tt.encoding)
			} else if got == "br" {
				body = brotli.NewReader(rec.Body)
			}
			if got, err := io.ReadAll(body); err != nil || len(got) == 0 || !strings.HasPrefix(string(got), tt.begin) {
				t.Errorf("body begins with %.20q (%v), want %q", got, err, tt.begin)
			}
		})
	}
}
