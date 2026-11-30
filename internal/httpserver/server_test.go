package httpserver

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSanitizeCDNPath(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{
			name:    "simple path",
			raw:     "/cdn/assets/file.js",
			want:    "assets/file.js",
			wantErr: false,
		},
		{
			name:    "nested path",
			raw:     "/cdn/a/b/c/file.css",
			want:    "a/b/c/file.css",
			wantErr: false,
		},
		{
			name:    "path with extra leading slashes",
			raw:     "/cdn///file.js",
			want:    "file.js",
			wantErr: false,
		},
		{
			name:    "empty path after prefix",
			raw:     "/cdn/",
			want:    "",
			wantErr: true,
		},
		{
			name:    "only cdn prefix without slash",
			raw:     "/cdn",
			want:    "cdn", // Results in "cdn" which is a valid path segment
			wantErr: false,
		},
		{
			name:    "path traversal with double dots",
			raw:     "/cdn/../etc/passwd",
			want:    "",
			wantErr: true,
		},
		{
			name:    "path traversal in middle",
			raw:     "/cdn/assets/../../../etc/passwd",
			want:    "",
			wantErr: true,
		},
		{
			name:    "encoded path traversal",
			raw:     "/cdn/..%2F..%2Fetc/passwd",
			want:    "",
			wantErr: true, // Contains ".." literal
		},
		{
			name:    "path becomes dot after clean",
			raw:     "/cdn/./",
			want:    "",
			wantErr: true,
		},
		{
			name:    "double dot at start after clean",
			raw:     "/cdn/../file",
			want:    "",
			wantErr: true,
		},
		{
			name:    "valid path with dots in filename",
			raw:     "/cdn/file.min.js",
			want:    "file.min.js",
			wantErr: false,
		},
		{
			name:    "path with version numbers",
			raw:     "/cdn/v1.2.3/bundle.js",
			want:    "v1.2.3/bundle.js",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sanitizeCDNPath(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Errorf("sanitizeCDNPath(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("sanitizeCDNPath(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestCacheBypassed(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{
			name: "no query params",
			url:  "/cdn/file.js",
			want: false,
		},
		{
			name: "cache=0",
			url:  "/cdn/file.js?cache=0",
			want: true,
		},
		{
			name: "cache=1",
			url:  "/cdn/file.js?cache=1",
			want: false,
		},
		{
			name: "typo chache=0 also works",
			url:  "/cdn/file.js?chache=0",
			want: true,
		},
		{
			name: "both params set",
			url:  "/cdn/file.js?cache=0&chache=0",
			want: true,
		},
		{
			name: "other params only",
			url:  "/cdn/file.js?v=123",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tt.url, nil)
			got := cacheBypassed(req)
			if got != tt.want {
				t.Errorf("cacheBypassed() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReadUpstreamBody(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		limit   int64
		want    string
		wantErr bool
	}{
		{
			name:    "body within limit",
			body:    "hello world",
			limit:   100,
			want:    "hello world",
			wantErr: false,
		},
		{
			name:    "body exactly at limit",
			body:    "12345",
			limit:   5,
			want:    "12345",
			wantErr: false,
		},
		{
			name:    "body exceeds limit",
			body:    "123456",
			limit:   5,
			want:    "",
			wantErr: true,
		},
		{
			name:    "no limit",
			body:    "any content",
			limit:   0,
			want:    "any content",
			wantErr: false,
		},
		{
			name:    "negative limit treated as no limit",
			body:    "any content",
			limit:   -1,
			want:    "any content",
			wantErr: false,
		},
		{
			name:    "empty body",
			body:    "",
			limit:   100,
			want:    "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.body)
			got, err := readUpstreamBody(reader, tt.limit)
			if (err != nil) != tt.wantErr {
				t.Errorf("readUpstreamBody() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && string(got) != tt.want {
				t.Errorf("readUpstreamBody() = %q, want %q", string(got), tt.want)
			}
			if tt.wantErr && !errors.Is(err, errBodyTooLarge) {
				t.Errorf("readUpstreamBody() expected errBodyTooLarge, got %v", err)
			}
		})
	}
}

func TestCopyHeaders(t *testing.T) {
	tests := []struct {
		name   string
		src    http.Header
		keys   []string
		expect map[string][]string
	}{
		{
			name: "copy specific headers",
			src: http.Header{
				"Content-Type":   {"text/plain"},
				"Cache-Control":  {"max-age=3600"},
				"X-Custom":       {"value"},
				"Content-Length": {"100"},
			},
			keys: []string{"Content-Type", "Cache-Control"},
			expect: map[string][]string{
				"Content-Type":  {"text/plain"},
				"Cache-Control": {"max-age=3600"},
			},
		},
		{
			name: "missing key is ignored",
			src: http.Header{
				"Content-Type": {"text/plain"},
			},
			keys: []string{"Content-Type", "Missing-Header"},
			expect: map[string][]string{
				"Content-Type": {"text/plain"},
			},
		},
		{
			name:   "empty source",
			src:    http.Header{},
			keys:   []string{"Content-Type"},
			expect: map[string][]string{},
		},
		{
			name: "multiple values for header",
			src: http.Header{
				"Accept": {"text/html", "application/json"},
			},
			keys: []string{"Accept"},
			expect: map[string][]string{
				"Accept": {"text/html", "application/json"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := http.Header{}
			copyHeaders(dst, tt.src, tt.keys...)
			for key, wantVals := range tt.expect {
				gotVals := dst[key]
				if len(gotVals) != len(wantVals) {
					t.Errorf("header %q: got %d values, want %d", key, len(gotVals), len(wantVals))
					continue
				}
				for i, v := range wantVals {
					if gotVals[i] != v {
						t.Errorf("header %q[%d]: got %q, want %q", key, i, gotVals[i], v)
					}
				}
			}
			// Ensure no extra headers were copied
			for key := range dst {
				if _, ok := tt.expect[key]; !ok {
					t.Errorf("unexpected header %q in destination", key)
				}
			}
		})
	}
}

func TestFormatSSE(t *testing.T) {
	tests := []struct {
		name  string
		event string
		data  []byte
		want  string
	}{
		{
			name:  "event with data",
			event: "message",
			data:  []byte(`{"key":"value"}`),
			want:  "event: message\ndata: {\"key\":\"value\"}\n\n",
		},
		{
			name:  "event with empty data",
			event: "ping",
			data:  nil,
			want:  "event: ping\ndata:\n\n",
		},
		{
			name:  "empty event with data",
			event: "",
			data:  []byte("hello"),
			want:  "data: hello\n\n",
		},
		{
			name:  "multiline data",
			event: "update",
			data:  []byte("line1\nline2\nline3"),
			want:  "event: update\ndata: line1\ndata: line2\ndata: line3\n\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatSSE(tt.event, tt.data)
			if string(got) != tt.want {
				t.Errorf("FormatSSE(%q, %q) = %q, want %q", tt.event, tt.data, string(got), tt.want)
			}
		})
	}
}

func TestServerNew(t *testing.T) {
	t.Run("default configuration", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		if srv == nil {
			t.Fatal("New() returned nil server")
		}
		if srv.URL() == "" {
			t.Error("server URL is empty")
		}
		if !strings.HasPrefix(srv.URL(), "http://127.0.0.1:") {
			t.Errorf("unexpected server URL: %s", srv.URL())
		}
	})

	t.Run("custom listen address", func(t *testing.T) {
		srv, err := New(Config{ListenAddr: "127.0.0.1:0"})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		if srv.URL() == "" {
			t.Error("server URL is empty")
		}
	})

	t.Run("CDN base URL without trailing slash", func(t *testing.T) {
		srv, err := New(Config{CDNBaseURL: "https://example.com"})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		if !strings.HasSuffix(srv.cfg.CDNBaseURL, "/") {
			t.Error("CDN base URL should have trailing slash")
		}
	})
}

func TestHandleRoot(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		contentFn  ContentFunc
		routes     map[string]ContentFunc
		wantStatus int
		wantBody   string
		wantType   string
	}{
		{
			name:       "default content function",
			path:       "/",
			contentFn:  StaticContent([]byte("hello"), "text/plain"),
			routes:     nil,
			wantStatus: http.StatusOK,
			wantBody:   "hello",
			wantType:   "text/plain",
		},
		{
			name:       "route match",
			path:       "/page",
			contentFn:  StaticContent([]byte("default"), "text/plain"),
			routes:     map[string]ContentFunc{"/page": StaticContent([]byte("page content"), "text/html")},
			wantStatus: http.StatusOK,
			wantBody:   "page content",
			wantType:   "text/html",
		},
		{
			name:       "route not found with routes defined",
			path:       "/missing",
			contentFn:  StaticContent([]byte("default"), "text/plain"),
			routes:     map[string]ContentFunc{"/page": StaticContent([]byte("page"), "text/html")},
			wantStatus: http.StatusNotFound,
			wantBody:   "",
			wantType:   "",
		},
		{
			name:       "root path with routes defined",
			path:       "/",
			contentFn:  StaticContent([]byte("root"), "text/plain"),
			routes:     map[string]ContentFunc{"/page": StaticContent([]byte("page"), "text/html")},
			wantStatus: http.StatusOK,
			wantBody:   "root",
			wantType:   "text/plain",
		},
		{
			name: "content function error",
			path: "/",
			contentFn: func(context.Context) ([]byte, string, error) {
				return nil, "", errors.New("render failed")
			},
			routes:     nil,
			wantStatus: http.StatusInternalServerError,
			wantBody:   "",
			wantType:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, err := New(Config{})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			srv.SetContentFunc(tt.contentFn)
			if tt.routes != nil {
				srv.SetContentRoutes(tt.routes)
			}

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()
			srv.handleRoot(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if tt.wantBody != "" {
				body, _ := io.ReadAll(resp.Body)
				if string(body) != tt.wantBody {
					t.Errorf("body = %q, want %q", string(body), tt.wantBody)
				}
			}
			if tt.wantType != "" && resp.Header.Get("Content-Type") != tt.wantType {
				t.Errorf("Content-Type = %q, want %q", resp.Header.Get("Content-Type"), tt.wantType)
			}
		})
	}
}

// A page of `bino serve` is rendered for one viewer's parameters and can
// carry the rows itself, so no cache may keep it. The same goes for its error
// responses: a proxy that stored one would keep serving it after the cause is
// gone. Preview pages stay without a cache rule.
func TestHandleRootNoStore(t *testing.T) {
	failing := func(context.Context) ([]byte, string, error) {
		return nil, "", errors.New("render failed")
	}
	for _, tc := range []struct {
		name    string
		noStore bool
		path    string
		status  int
		want    string
	}{
		{name: "default page", path: "/", status: http.StatusOK, want: ""},
		{name: "no-store page", noStore: true, path: "/", status: http.StatusOK, want: "private, no-store"},
		{name: "no-store render error", noStore: true, path: "/broken", status: http.StatusInternalServerError, want: "private, no-store"},
		{name: "no-store unknown path", noStore: true, path: "/missing", status: http.StatusNotFound, want: "private, no-store"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, err := New(Config{NoStore: tc.noStore})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			srv.SetContentFunc(StaticContent([]byte("<html></html>"), "text/html; charset=utf-8"))
			srv.SetContentRoutes(map[string]ContentFunc{"/broken": failing})

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tc.path, nil)
			w := httptest.NewRecorder()
			srv.handleRoot(w, req)

			resp := w.Result()
			defer resp.Body.Close()
			if resp.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.status)
			}
			if cc := resp.Header.Get("Cache-Control"); cc != tc.want {
				t.Errorf("Cache-Control = %q, want %q", cc, tc.want)
			}
		})
	}
}

func TestHandleEmbedding(t *testing.T) {
	tests := []struct {
		name       string
		embedFn    EmbeddingFunc
		pathName   string
		method     string
		wantStatus int
		wantBody   string // exact match; empty means do not assert body
		wantType   string // exact match; empty means do not assert
		wantCache  string // exact match; empty means do not assert
	}{
		{
			name:       "no embedding func installed",
			embedFn:    nil,
			pathName:   "foo",
			method:     http.MethodGet,
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name: "success returns html with cache headers",
			embedFn: func(context.Context, string, string, string) ([]byte, error) {
				return []byte("<html>ok</html>"), nil
			},
			pathName:   "foo",
			method:     http.MethodGet,
			wantStatus: http.StatusOK,
			wantBody:   "<html>ok</html>",
			wantType:   "text/html; charset=utf-8",
			wantCache:  "no-cache, no-store, must-revalidate",
		},
		{
			name: "HTTPError 404 propagates",
			embedFn: func(context.Context, string, string, string) ([]byte, error) {
				return nil, NewHTTPError(http.StatusNotFound, "no embeddable artefact named \"foo\"")
			},
			pathName:   "foo",
			method:     http.MethodGet,
			wantStatus: http.StatusNotFound,
		},
		{
			name: "HTTPError 503 propagates",
			embedFn: func(context.Context, string, string, string) ([]byte, error) {
				return nil, NewHTTPError(http.StatusServiceUnavailable, "still booting")
			},
			pathName:   "foo",
			method:     http.MethodGet,
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name: "plain error maps to 500",
			embedFn: func(context.Context, string, string, string) ([]byte, error) {
				return nil, errors.New("boom")
			},
			pathName:   "foo",
			method:     http.MethodGet,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "missing path value returns 404",
			embedFn:    func(context.Context, string, string, string) ([]byte, error) { return []byte("ok"), nil },
			pathName:   "",
			method:     http.MethodGet,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, err := New(Config{})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			if tt.embedFn != nil {
				srv.SetEmbeddingFunc(tt.embedFn)
			}

			req := httptest.NewRequestWithContext(context.Background(), tt.method, "/__embedding/"+tt.pathName, nil)
			req.SetPathValue("name", tt.pathName)
			w := httptest.NewRecorder()
			srv.handleEmbedding(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if tt.wantBody != "" {
				body, _ := io.ReadAll(resp.Body)
				if string(body) != tt.wantBody {
					t.Errorf("body = %q, want %q", string(body), tt.wantBody)
				}
			}
			if tt.wantType != "" && resp.Header.Get("Content-Type") != tt.wantType {
				t.Errorf("Content-Type = %q, want %q", resp.Header.Get("Content-Type"), tt.wantType)
			}
			if tt.wantCache != "" && resp.Header.Get("Cache-Control") != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", resp.Header.Get("Cache-Control"), tt.wantCache)
			}
		})
	}
}

// TestEmbeddingRouteDecodesEscapedScopedName goes through the real ServeMux
// (not handleEmbedding directly) to prove a percent-encoded registry-scoped
// name ("@scope/name" sent as %40scope%2Fname) matches the single {name}
// segment and reaches the handler decoded.
func TestEmbeddingRouteDecodesEscapedScopedName(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	var gotName string
	srv.SetEmbeddingFunc(func(_ context.Context, name, _, _ string) ([]byte, error) {
		gotName = name
		return []byte("<html>ok</html>"), nil
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet,
		"/__embedding/%40acme%2Frevenue-table?kind=Table", nil)
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if gotName != "@acme/revenue-table" {
		t.Errorf("embedding func received name %q, want %q", gotName, "@acme/revenue-table")
	}
}

// TestEmbeddingRoutePassesKindAndLanguage proves both query parameters reach the
// embedding func. The language is what lets a caller preview one component under
// a different Internationalization bundle; this package forwards it verbatim and
// leaves the valid set to the implementation.
func TestEmbeddingRoutePassesKindAndLanguage(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	var gotKind, gotLanguage string
	srv.SetEmbeddingFunc(func(_ context.Context, _, kind, language string) ([]byte, error) {
		gotKind, gotLanguage = kind, language
		return []byte("<html>ok</html>"), nil
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet,
		"/__embedding/revenue-table?kind=Table&language=en", nil)
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if gotKind != "Table" {
		t.Errorf("embedding func received kind %q, want %q", gotKind, "Table")
	}
	if gotLanguage != "en" {
		t.Errorf("embedding func received language %q, want %q", gotLanguage, "en")
	}
}

func TestHandleAsset(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("asset content"), 0o644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	tests := []struct {
		name       string
		urlPath    string
		assets     []LocalAsset
		wantStatus int
		wantBody   string
	}{
		{
			name:    "asset found",
			urlPath: "/assets/test.txt",
			assets: []LocalAsset{
				{URLPath: "/assets/test.txt", FilePath: testFile, MediaType: "text/plain"},
			},
			wantStatus: http.StatusOK,
			wantBody:   "asset content",
		},
		{
			name:       "asset not found",
			urlPath:    "/assets/missing.txt",
			assets:     []LocalAsset{},
			wantStatus: http.StatusNotFound,
			wantBody:   "",
		},
		{
			name:    "asset file missing from disk",
			urlPath: "/assets/gone.txt",
			assets: []LocalAsset{
				{URLPath: "/assets/gone.txt", FilePath: "/nonexistent/file.txt", MediaType: "text/plain"},
			},
			wantStatus: http.StatusNotFound,
			wantBody:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, err := New(Config{})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			srv.SetLocalAssets(tt.assets)

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tt.urlPath, nil)
			w := httptest.NewRecorder()
			srv.handleAsset(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if tt.wantBody != "" {
				body, _ := io.ReadAll(resp.Body)
				if string(body) != tt.wantBody {
					t.Errorf("body = %q, want %q", string(body), tt.wantBody)
				}
			}
		})
	}
}

func TestHandleCDN_CacheHit(t *testing.T) {
	cacheDir := t.TempDir()
	cachedFile := filepath.Join(cacheDir, "cached", "file.js")
	if err := os.MkdirAll(filepath.Dir(cachedFile), 0o755); err != nil {
		t.Fatalf("failed to create cache dir: %v", err)
	}
	if err := os.WriteFile(cachedFile, []byte("cached content"), 0o644); err != nil {
		t.Fatalf("failed to create cached file: %v", err)
	}

	srv, err := New(Config{CacheDir: cacheDir})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/cached/file.js", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "cached content" {
		t.Errorf("body = %q, want %q", string(body), "cached content")
	}
}

func TestHandleCDN_CacheMiss(t *testing.T) {
	cacheDir := t.TempDir()

	// Create a mock CDN server
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("cdn content"))
	}))
	defer mockCDN.Close()

	srv, err := New(Config{
		CacheDir:   cacheDir,
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/new/file.js", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "cdn content" {
		t.Errorf("body = %q, want %q", string(body), "cdn content")
	}

	// Verify file was cached
	cachedPath := filepath.Join(cacheDir, "new", "file.js")
	cachedContent, err := os.ReadFile(cachedPath)
	if err != nil {
		t.Errorf("cache file not written: %v", err)
	} else if string(cachedContent) != "cdn content" {
		t.Errorf("cached content = %q, want %q", string(cachedContent), "cdn content")
	}
}

func TestHandleCDN_CacheBypass(t *testing.T) {
	cacheDir := t.TempDir()

	// Pre-populate cache with stale content
	cachedFile := filepath.Join(cacheDir, "file.js")
	if err := os.WriteFile(cachedFile, []byte("stale cached"), 0o644); err != nil {
		t.Fatalf("failed to create cached file: %v", err)
	}

	// Mock CDN returns fresh content
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("fresh from cdn"))
	}))
	defer mockCDN.Close()

	srv, err := New(Config{
		CacheDir:   cacheDir,
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/file.js?cache=0", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if string(body) != "fresh from cdn" {
		t.Errorf("body = %q, want %q (should bypass cache)", string(body), "fresh from cdn")
	}
}

func TestHandleCDN_InvalidPath(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "path traversal attempt",
			path:       "/cdn/../../../etc/passwd",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty path",
			path:       "/cdn/",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "double dot in path",
			path:       "/cdn/foo/../bar/../../secret",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, err := New(Config{})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()
			srv.handleCDN(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestHandleCDN_UpstreamError(t *testing.T) {
	// Mock CDN that returns errors
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("cdn unavailable"))
	}))
	defer mockCDN.Close()

	srv, err := New(Config{
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/file.js", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	// Should forward upstream status
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusServiceUnavailable)
	}
}

func TestHandleCDN_BodyTooLarge(t *testing.T) {
	// Mock CDN that returns large body
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Write more than the limit
		_, _ = w.Write(make([]byte, 1000))
	}))
	defer mockCDN.Close()

	srv, err := New(Config{
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	srv.maxCDNBytes = 100 // Set small limit

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/large.bin", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadGateway {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadGateway)
	}
}

func TestHandleEvents(t *testing.T) {
	t.Run("method not allowed", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/__preview/events", nil)
		w := httptest.NewRecorder()
		srv.handleEvents(w, req)

		resp := w.Result()
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusMethodNotAllowed)
		}
	})

	t.Run("sets CORS header so the cross-origin webview EventSource can connect", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		// Cancel up front so the SSE loop exits immediately after the response
		// headers (and the initial "ready" event) are written.
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/__preview/events", nil)
		w := httptest.NewRecorder()
		srv.handleEvents(w, req)

		resp := w.Result()
		defer resp.Body.Close()
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q (webview SSE is cross-origin)", got, "*")
		}
		if got := resp.Header.Get("Content-Type"); got != "text/event-stream" {
			t.Errorf("Content-Type = %q, want text/event-stream", got)
		}
	})
}

func TestStaticContent(t *testing.T) {
	t.Run("returns cloned bytes", func(t *testing.T) {
		original := []byte("original")
		fn := StaticContent(original, "text/plain")

		// Modify original after creating the function
		original[0] = 'X'

		body, contentType, err := fn(context.Background())
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if contentType != "text/plain" {
			t.Errorf("contentType = %q, want %q", contentType, "text/plain")
		}
		// Should return original bytes, not modified
		if string(body) != "original" {
			t.Errorf("body = %q, want %q", string(body), "original")
		}
	})

	t.Run("default content type", func(t *testing.T) {
		fn := StaticContent([]byte("test"), "")
		_, contentType, _ := fn(context.Background())
		if contentType != "text/plain; charset=utf-8" {
			t.Errorf("default contentType = %q, want %q", contentType, "text/plain; charset=utf-8")
		}
	})
}

func TestSetContentRoutes(t *testing.T) {
	t.Run("normalizes paths", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		routes := map[string]ContentFunc{
			"page":  StaticContent([]byte("page1"), "text/plain"),
			"/path": StaticContent([]byte("page2"), "text/plain"),
		}
		srv.SetContentRoutes(routes)

		// Should be able to look up both with leading slash
		fn1, ok1 := srv.lookupContentFunc("/page")
		fn2, ok2 := srv.lookupContentFunc("/path")

		if !ok1 {
			t.Error("failed to find /page route")
		}
		if !ok2 {
			t.Error("failed to find /path route")
		}

		if fn1 != nil {
			body, _, _ := fn1(context.Background())
			if string(body) != "page1" {
				t.Errorf("/page body = %q, want %q", string(body), "page1")
			}
		}
		if fn2 != nil {
			body, _, _ := fn2(context.Background())
			if string(body) != "page2" {
				t.Errorf("/path body = %q, want %q", string(body), "page2")
			}
		}
	})

	t.Run("ignores nil functions", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		routes := map[string]ContentFunc{
			"/valid": StaticContent([]byte("valid"), "text/plain"),
			"/nil":   nil,
		}
		srv.SetContentRoutes(routes)

		_, ok := srv.lookupContentFunc("/nil")
		if ok {
			t.Error("nil function should not be stored")
		}
	})

	t.Run("ignores empty paths", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		routes := map[string]ContentFunc{
			"":       StaticContent([]byte("empty"), "text/plain"),
			"/valid": StaticContent([]byte("valid"), "text/plain"),
		}
		srv.SetContentRoutes(routes)

		srv.contentMu.RLock()
		count := len(srv.routes)
		srv.contentMu.RUnlock()

		if count != 1 {
			t.Errorf("route count = %d, want 1", count)
		}
	})

	t.Run("nil clears routes", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		srv.SetContentRoutes(map[string]ContentFunc{"/page": StaticContent([]byte("page"), "text/plain")})
		srv.SetContentRoutes(nil)

		srv.contentMu.RLock()
		count := len(srv.routes)
		srv.contentMu.RUnlock()

		if count != 0 {
			t.Errorf("route count = %d, want 0 after clearing", count)
		}
	})
}

func TestUpdateContentRoutes(t *testing.T) {
	t.Run("merges without dropping existing routes", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		srv.SetContentRoutes(map[string]ContentFunc{
			"/a": StaticContent([]byte("aaa"), "text/plain"),
			"/b": StaticContent([]byte("bbb"), "text/plain"),
		})

		srv.UpdateContentRoutes(map[string]ContentFunc{
			"/b": StaticContent([]byte("BBB"), "text/plain"),
			"/c": StaticContent([]byte("ccc"), "text/plain"),
		})

		got := map[string]string{}
		for _, p := range []string{"/a", "/b", "/c"} {
			fn, ok := srv.lookupContentFunc(p)
			if !ok {
				t.Fatalf("route %s missing after merge", p)
			}
			body, _, _ := fn(context.Background())
			got[p] = string(body)
		}
		if got["/a"] != "aaa" {
			t.Errorf("/a = %q, want %q (merge dropped a route)", got["/a"], "aaa")
		}
		if got["/b"] != "BBB" {
			t.Errorf("/b = %q, want %q (overwrite failed)", got["/b"], "BBB")
		}
		if got["/c"] != "ccc" {
			t.Errorf("/c = %q, want %q (new route missing)", got["/c"], "ccc")
		}
	})

	t.Run("normalizes paths and skips invalid entries", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		srv.UpdateContentRoutes(map[string]ContentFunc{
			"page":  StaticContent([]byte("page"), "text/plain"),
			"":      StaticContent([]byte("empty"), "text/plain"),
			"/nil":  nil,
			"/good": StaticContent([]byte("good"), "text/plain"),
		})

		if _, ok := srv.lookupContentFunc("/page"); !ok {
			t.Error("expected /page route after normalisation")
		}
		if _, ok := srv.lookupContentFunc("/nil"); ok {
			t.Error("nil function should not be stored")
		}
		srv.contentMu.RLock()
		count := len(srv.routes)
		srv.contentMu.RUnlock()
		if count != 2 {
			t.Errorf("route count = %d, want 2", count)
		}
	})

	t.Run("nil or empty input is a no-op", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		srv.SetContentRoutes(map[string]ContentFunc{
			"/a": StaticContent([]byte("aaa"), "text/plain"),
		})
		srv.UpdateContentRoutes(nil)
		srv.UpdateContentRoutes(map[string]ContentFunc{})
		if _, ok := srv.lookupContentFunc("/a"); !ok {
			t.Error("existing route should survive a no-op merge")
		}
	})
}

func TestSetLocalAssets(t *testing.T) {
	t.Run("ignores empty paths", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		assets := []LocalAsset{
			{URLPath: "", FilePath: "/some/path"},
			{URLPath: "/valid", FilePath: ""},
			{URLPath: "/good", FilePath: "/file.txt"},
		}
		srv.SetLocalAssets(assets)

		srv.assetMu.RLock()
		count := len(srv.localAssets)
		srv.assetMu.RUnlock()

		if count != 1 {
			t.Errorf("asset count = %d, want 1", count)
		}
	})
}

func TestBroadcastContent(t *testing.T) {
	t.Run("emits path-changed without HTML body", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		ch := srv.sse.Subscribe()
		defer srv.sse.Unsubscribe(ch)

		srv.BroadcastContent("page", []byte("<html>some long body</html>"))

		select {
		case msg := <-ch:
			s := string(msg)
			if !strings.HasPrefix(s, "event: path-changed\n") {
				t.Errorf("event name not path-changed: %q", s)
			}
			if !strings.Contains(s, `"path":"/page"`) {
				t.Errorf("message should contain normalized path: %s", s)
			}
			// HTML body must NOT be sent over SSE - keeps messages tiny so
			// the per-client channel buffer can absorb a full refresh
			// cycle without dropping refresh-done.
			if strings.Contains(s, "htmlBase64") || strings.Contains(s, "some long body") {
				t.Errorf("path-changed must not carry HTML body: %s", s)
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("timeout waiting for broadcast")
		}
	})

	t.Run("populates context cache for /__preview/context fetches", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		body := []byte("<bn-context>fresh</bn-context>")
		srv.BroadcastContent("/page", body)

		srv.contentMu.Lock()
		elem, ok := srv.contextCache["/page"]
		srv.contentMu.Unlock()
		if !ok {
			t.Fatalf("context cache missing entry for /page")
		}
		entry, _ := elem.Value.(*contextCacheEntry)
		if string(entry.html) != string(body) {
			t.Errorf("cache html mismatch: got %q want %q", entry.html, body)
		}
	})

	t.Run("ignores empty html", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		ch := srv.sse.Subscribe()
		defer srv.sse.Unsubscribe(ch)

		srv.BroadcastContent("/page", []byte{})

		select {
		case <-ch:
			t.Error("should not broadcast empty content")
		case <-time.After(50 * time.Millisecond):
			// Expected: no message
		}
	})

	t.Run("nil server is safe", func(t *testing.T) {
		var srv *Server
		// Should not panic
		srv.BroadcastContent("/page", []byte("html"))
	})
}

func TestBroadcastRefreshError(t *testing.T) {
	t.Run("global error omits path", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		ch := srv.sse.Subscribe()
		defer srv.sse.Unsubscribe(ch)

		srv.BroadcastRefreshError("", `render: "x" failed`)

		select {
		case msg := <-ch:
			s := string(msg)
			if !strings.HasPrefix(s, "event: refresh-error\n") {
				t.Errorf("event name not refresh-error: %q", s)
			}
			// path is omitted via omitempty when empty.
			if strings.Contains(s, `"path"`) {
				t.Errorf("global error must not include path field: %q", s)
			}
			// Quote/escape characters must be JSON-safe.
			if !strings.Contains(s, `"message":"render: \"x\" failed"`) {
				t.Errorf("payload missing escaped message: %q", s)
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("timeout waiting for refresh-error broadcast")
		}
	})

	t.Run("path-scoped error includes path", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		ch := srv.sse.Subscribe()
		defer srv.sse.Unsubscribe(ch)

		srv.BroadcastRefreshError("/myArt", "boom")

		select {
		case msg := <-ch:
			s := string(msg)
			if !strings.Contains(s, `"path":"/myArt"`) {
				t.Errorf("path-scoped error must include path: %q", s)
			}
			if !strings.Contains(s, `"message":"boom"`) {
				t.Errorf("payload missing message: %q", s)
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("timeout waiting for refresh-error broadcast")
		}
	})

	t.Run("nil server is safe", func(t *testing.T) {
		var srv *Server
		srv.BroadcastRefreshError("", "boom") // must not panic
	})
}

func TestBroadcastPluginsReloaded(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ch := srv.sse.Subscribe()
	defer srv.sse.Unsubscribe(ch)

	srv.BroadcastPluginsReloaded()

	select {
	case msg := <-ch:
		if s := string(msg); !strings.HasPrefix(s, "event: plugins-reloaded\n") {
			t.Errorf("event name not plugins-reloaded: %q", s)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout waiting for plugins-reloaded broadcast")
	}

	var nilSrv *Server
	nilSrv.BroadcastPluginsReloaded() // must not panic
}

func TestBroadcastRefreshDoneCarriesPaths(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ch := srv.sse.Subscribe()
	defer srv.sse.Unsubscribe(ch)

	srv.BroadcastRefreshDone([]string{"/", "/myArt"})

	select {
	case msg := <-ch:
		s := string(msg)
		if !strings.HasPrefix(s, "event: refresh-done\n") {
			t.Errorf("event name not refresh-done: %q", s)
		}
		if !strings.Contains(s, `"paths":["/","/myArt"]`) {
			t.Errorf("payload missing paths array: %q", s)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout waiting for refresh-done broadcast")
	}
}

func TestSSEHub(t *testing.T) {
	t.Run("subscribe and unsubscribe", func(t *testing.T) {
		hub := NewSSEHub()
		ch := hub.Subscribe()
		if ch == nil {
			t.Fatal("Subscribe returned nil channel")
		}

		hub.Unsubscribe(ch)

		// Channel should be closed
		_, ok := <-ch
		if ok {
			t.Error("channel should be closed after unsubscribe")
		}
	})

	t.Run("double unsubscribe is safe", func(t *testing.T) {
		hub := NewSSEHub()
		ch := hub.Subscribe()
		hub.Unsubscribe(ch)
		hub.Unsubscribe(ch) // Should not panic
	})

	t.Run("unsubscribe nil is safe", func(t *testing.T) {
		hub := NewSSEHub()
		hub.Unsubscribe(nil) // Should not panic
	})

	t.Run("broadcast to multiple clients", func(t *testing.T) {
		hub := NewSSEHub()
		ch1 := hub.Subscribe()
		ch2 := hub.Subscribe()
		defer hub.Unsubscribe(ch1)
		defer hub.Unsubscribe(ch2)

		hub.Broadcast([]byte("message"))

		select {
		case msg := <-ch1:
			if string(msg) != "message" {
				t.Errorf("ch1 got %q, want %q", string(msg), "message")
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("timeout on ch1")
		}

		select {
		case msg := <-ch2:
			if string(msg) != "message" {
				t.Errorf("ch2 got %q, want %q", string(msg), "message")
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("timeout on ch2")
		}
	})

	t.Run("empty broadcast is ignored", func(t *testing.T) {
		hub := NewSSEHub()
		ch := hub.Subscribe()
		defer hub.Unsubscribe(ch)

		hub.Broadcast(nil)
		hub.Broadcast([]byte{})

		select {
		case <-ch:
			t.Error("should not receive empty broadcasts")
		case <-time.After(50 * time.Millisecond):
			// Expected
		}
	})
}

func TestLookupContentFunc(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func(*Server)
		path      string
		wantOK    bool
		wantBody  string
	}{
		{
			name: "empty path defaults to root",
			setupFunc: func(s *Server) {
				s.SetContentFunc(StaticContent([]byte("root"), "text/plain"))
			},
			path:     "",
			wantOK:   true,
			wantBody: "root",
		},
		{
			name: "explicit root path",
			setupFunc: func(s *Server) {
				s.SetContentFunc(StaticContent([]byte("root"), "text/plain"))
			},
			path:     "/",
			wantOK:   true,
			wantBody: "root",
		},
		{
			name: "route takes precedence",
			setupFunc: func(s *Server) {
				s.SetContentFunc(StaticContent([]byte("default"), "text/plain"))
				s.SetContentRoutes(map[string]ContentFunc{
					"/special": StaticContent([]byte("special"), "text/plain"),
				})
			},
			path:     "/special",
			wantOK:   true,
			wantBody: "special",
		},
		{
			name: "no match when routes exist",
			setupFunc: func(s *Server) {
				s.SetContentFunc(StaticContent([]byte("default"), "text/plain"))
				s.SetContentRoutes(map[string]ContentFunc{
					"/page": StaticContent([]byte("page"), "text/plain"),
				})
			},
			path:   "/other",
			wantOK: false,
		},
		{
			name:      "no content function set",
			setupFunc: func(s *Server) {},
			path:      "/",
			wantOK:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, err := New(Config{})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			// Clear default content function
			srv.contentMu.Lock()
			srv.contentFn = nil
			srv.contentMu.Unlock()

			tt.setupFunc(srv)

			fn, ok := srv.lookupContentFunc(tt.path)
			if ok != tt.wantOK {
				t.Errorf("lookupContentFunc(%q) ok = %v, want %v", tt.path, ok, tt.wantOK)
				return
			}
			if ok && tt.wantBody != "" {
				body, _, _ := fn(context.Background())
				if string(body) != tt.wantBody {
					t.Errorf("body = %q, want %q", string(body), tt.wantBody)
				}
			}
		})
	}
}

func TestServerURL(t *testing.T) {
	t.Run("returns empty for nil listener", func(t *testing.T) {
		srv := &Server{}
		if srv.URL() != "" {
			t.Errorf("URL() = %q, want empty", srv.URL())
		}
	})
}

func TestSetContentFunc(t *testing.T) {
	t.Run("nil function is ignored", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		// Verify content function is not nil before
		if srv.contentFn == nil {
			t.Fatal("default content function should not be nil")
		}

		srv.SetContentFunc(nil)

		// Verify content function is still not nil after
		if srv.contentFn == nil {
			t.Error("nil should not replace existing content function")
		}
	})
}

func TestHandleCDN_NoCacheDir(t *testing.T) {
	// Mock CDN server
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("cdn content"))
	}))
	defer mockCDN.Close()

	// Server without cache dir
	srv, err := New(Config{
		CacheDir:   "", // No cache directory
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/file.js", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "cdn content" {
		t.Errorf("body = %q, want %q", string(body), "cdn content")
	}
}

func TestHandleCDN_NonOKResponseNotCached(t *testing.T) {
	cacheDir := t.TempDir()

	// Mock CDN returns 404
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("not found"))
	}))
	defer mockCDN.Close()

	srv, err := New(Config{
		CacheDir:   cacheDir,
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/missing.js", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	// Should return 404
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}

	// Verify file was NOT cached
	cachedPath := filepath.Join(cacheDir, "missing.js")
	if _, err := os.Stat(cachedPath); !os.IsNotExist(err) {
		t.Error("404 response should not be cached")
	}
}

func TestHandleCDN_ContentLengthHeaderExceedsLimit(t *testing.T) {
	// Mock CDN that declares large content length
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "999999999")
		w.WriteHeader(http.StatusOK)
		// Don't actually write that much
		_, _ = w.Write([]byte("small body"))
	}))
	defer mockCDN.Close()

	srv, err := New(Config{
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	srv.maxCDNBytes = 100

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/file.js", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	// Should reject based on Content-Length header
	if resp.StatusCode != http.StatusBadGateway {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadGateway)
	}
}

func TestHandleCDN_TemplateEngine_ServesFromLocalCache(t *testing.T) {
	cacheDir := t.TempDir()

	// Pre-populate cache with content for the template engine
	cachedFile := filepath.Join(cacheDir, "bn-template-engine", "v1.0.0", "bn-template-engine.esm.js")
	if err := os.MkdirAll(filepath.Dir(cachedFile), 0o755); err != nil {
		t.Fatalf("failed to create cache dir: %v", err)
	}
	if err := os.WriteFile(cachedFile, []byte("local template engine"), 0o644); err != nil {
		t.Fatalf("failed to create cached file: %v", err)
	}

	// Mock CDN that would return different content (should NOT be called for template engine)
	cdnCalled := false
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cdnCalled = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("cdn content"))
	}))
	defer mockCDN.Close()

	srv, err := New(Config{
		CacheDir:   cacheDir,
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/bn-template-engine/v1.0.0/bn-template-engine.esm.js", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	// Should serve from local cache
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body, _ := io.ReadAll(resp.Body)
	if string(body) != "local template engine" {
		t.Errorf("body = %q, want %q", string(body), "local template engine")
	}

	// CDN should NOT be called for template engine files
	if cdnCalled {
		t.Error("CDN was called for template engine file, but should serve from local cache only")
	}
}

func TestHandleCDN_TemplateEngine_NotFoundLocally(t *testing.T) {
	cacheDir := t.TempDir()

	// No template engine in cache
	srv, err := New(Config{
		CacheDir:   cacheDir,
		CDNBaseURL: "https://example.com/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/bn-template-engine/v1.0.0/bn-template-engine.esm.js", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	// Should return 404 when not found locally
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestHandleCDN_CacheFirst_UsesCache(t *testing.T) {
	cacheDir := t.TempDir()

	// Pre-populate cache with content for a regular file
	cachedFile := filepath.Join(cacheDir, "some", "style.css")
	if err := os.MkdirAll(filepath.Dir(cachedFile), 0o755); err != nil {
		t.Fatalf("failed to create cache dir: %v", err)
	}
	if err := os.WriteFile(cachedFile, []byte("cached css"), 0o644); err != nil {
		t.Fatalf("failed to create cached file: %v", err)
	}

	// Mock CDN that would return different content
	mockCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("fresh css from cdn"))
	}))
	defer mockCDN.Close()

	srv, err := New(Config{
		CacheDir:   cacheDir,
		CDNBaseURL: mockCDN.URL + "/",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/cdn/some/style.css", nil)
	w := httptest.NewRecorder()
	srv.handleCDN(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	// For cache-first files, should get cached content
	if string(body) != "cached css" {
		t.Errorf("body = %q, want %q (cache-first files should use cache)", string(body), "cached css")
	}
}

func TestHealthzAndServerTimeouts(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer srv.listener.Close()

	// The server must carry a Slowloris guard: bino serve advertises
	// production use, so the header read must have a deadline.
	if srv.httpServer.ReadHeaderTimeout <= 0 {
		t.Error("ReadHeaderTimeout is not set")
	}
	if srv.httpServer.IdleTimeout <= 0 {
		t.Error("IdleTimeout is not set")
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want %d", w.Code, http.StatusOK)
	}
	if got := w.Body.String(); got != "ok" {
		t.Fatalf("GET /healthz body = %q, want %q", got, "ok")
	}
}

func TestAddLocalAssetsKeepsWhatIsThere(t *testing.T) {
	t.Parallel()

	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv.AddLocalAssets([]LocalAsset{{URLPath: "/assets/a", FilePath: "/tmp/a"}})
	srv.AddLocalAssets([]LocalAsset{{URLPath: "/assets/b", FilePath: "/tmp/b"}, {URLPath: "", FilePath: "/tmp/skip"}})
	for _, path := range []string{"/assets/a", "/assets/b"} {
		if _, ok := srv.lookupLocalAsset(path); !ok {
			t.Errorf("%s is not registered", path)
		}
	}
	if _, ok := srv.lookupLocalAsset(""); ok {
		t.Error("an asset without a path was registered")
	}
}

func TestHandleAssetNameWithSlash(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// URLPaths as the renderer builds them: the name goes through url.PathEscape.
	srv.SetLocalAssets([]LocalAsset{
		{URLPath: "/assets/files/" + url.PathEscape("@a/b/x"), FilePath: write("x.svg", "<svg/>"), MediaType: "image/svg+xml"},
		{URLPath: "/assets/fonts/" + url.PathEscape("@a/b/font"), FilePath: write("f.woff2", "font"), MediaType: "font/woff2"},
		{URLPath: "/assets/files/" + url.PathEscape("plain"), FilePath: write("p.txt", "plain"), MediaType: "text/plain"},
	})
	srv.AddLocalAssets([]LocalAsset{
		{URLPath: "/assets/files/" + url.PathEscape("@a/b/added"), FilePath: write("a.txt", "added"), MediaType: "text/plain"},
	})

	tests := []struct {
		path string
		want string
	}{
		{"/assets/files/@a%2Fb%2Fx", "<svg/>"},
		{"/assets/fonts/@a%2Fb%2Ffont", "font"},
		{"/assets/files/plain", "plain"},
		{"/assets/files/@a%2Fb%2Fadded", "added"},
	}
	for _, tt := range tests {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tt.path, nil)
		w := httptest.NewRecorder()
		srv.httpServer.Handler.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", tt.path, w.Code)
			continue
		}
		if got := w.Body.String(); got != tt.want {
			t.Errorf("%s: body = %q, want %q", tt.path, got, tt.want)
		}
	}
}
