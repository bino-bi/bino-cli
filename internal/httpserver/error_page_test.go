package httpserver

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"bino.bi/bino/internal/logx"
)

// A server with an error page puts its id in the page and in the one log line
// of the error. Without it, as in preview, the answer is plain text.
func TestHandleRoot_ErrorPage(t *testing.T) {
	const text, html = "text/plain; charset=utf-8", "text/html; charset=utf-8"
	for _, tc := range []struct {
		name, path string
		accept     string
		plain      bool // without an error page
		left       bool // the visitor closed the connection
		wantStatus int
		wantType   string
		wantBody   string // ID stands for the id
		wantLog    string
	}{
		{name: "unknown path", path: "/x", wantStatus: http.StatusNotFound, wantType: html, wantBody: "404 of /x ID", wantLog: `"level":"info","msg":"no page at \"/x\", error ID ID"`},
		{name: "unknown path in the place of an image", path: "/x", accept: "image/avif,image/webp,*/*;q=0.8", wantStatus: http.StatusNotFound, wantType: text, wantBody: "404 page not found\n"},
		{name: "long unknown path", path: "/" + strings.Repeat("x", 300), wantStatus: http.StatusNotFound, wantType: html, wantBody: "404 of /" + strings.Repeat("x", 300) + " ID", wantLog: `"msg":"no page at \"/` + strings.Repeat("x", 199) + `\", error ID ID"`},
		{name: "failed page", path: "/broken", wantStatus: http.StatusInternalServerError, wantType: html, wantBody: "500 of /broken ID", wantLog: `"level":"error","msg":"page \"/broken\" failed, error ID ID: read a.csv"`},
		{name: "failed page, the visitor left", path: "/broken", left: true, wantStatus: http.StatusInternalServerError, wantType: text, wantBody: "failed to render content\n"},
		{name: "error with a status", path: "/teapot", wantStatus: http.StatusTeapot, wantType: text, wantBody: "teapot\n"},
		{name: "status of the content", path: "/form", wantStatus: http.StatusBadRequest, wantType: html, wantBody: "form"},
		{name: "unknown path, plain", path: "/x", plain: true, wantStatus: http.StatusNotFound, wantType: text, wantBody: "404 page not found\n"},
		{name: "failed page, plain", path: "/broken", plain: true, wantStatus: http.StatusInternalServerError, wantType: text, wantBody: "failed to render content\n", wantLog: `"level":"error","msg":"content function failed: read a.csv"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var log bytes.Buffer
			srv, err := New(Config{Public: !tc.plain, Logger: logx.NewJSON(&log, &log, false)})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			defer srv.listener.Close()
			var id string
			if !tc.plain {
				srv.SetErrorPageFunc(func(info RequestInfo, status int, errorID string) []byte {
					id = errorID
					return fmt.Appendf(nil, "%d of %s %s", status, info.Path, errorID)
				})
			}
			srv.SetContentRoutes(map[string]ContentFunc{
				"/broken": func(context.Context) ([]byte, string, error) { return nil, "", errors.New("read a.csv") },
				"/teapot": func(context.Context) ([]byte, string, error) {
					return nil, "", NewHTTPError(http.StatusTeapot, "teapot")
				},
				"/form": func(ctx context.Context) ([]byte, string, error) {
					SetStatus(ctx, http.StatusBadRequest)
					return []byte("form"), html, nil
				},
			})

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.left {
				cancel()
			}
			w := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, tc.path, http.NoBody)
			req.Header.Set("Accept", tc.accept)
			srv.handleRoot(w, req)

			if w.Code != tc.wantStatus || w.Header().Get("Content-Type") != tc.wantType {
				t.Errorf("answer = %d %q, want %d %q", w.Code, w.Header().Get("Content-Type"), tc.wantStatus, tc.wantType)
			}
			if strings.HasSuffix(tc.wantBody, " ID") && !regexp.MustCompile(`^[0-9a-f]{8}$`).MatchString(id) {
				t.Errorf("id = %q, want 8 hex characters", id)
			}
			if want := strings.ReplaceAll(tc.wantBody, " ID", " "+id); w.Body.String() != want {
				t.Errorf("body = %q, want %q", w.Body.String(), want)
			}
			got, want := strings.TrimSpace(log.String()), strings.ReplaceAll(tc.wantLog, "error ID ID", "error ID "+id)
			if want == "" && got != "" || strings.Count(got, "\n") > 0 || !strings.Contains(got, want) {
				t.Errorf("log = %q, want one line with %q", got, want)
			}
		})
	}
}
