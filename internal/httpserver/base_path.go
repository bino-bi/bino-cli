package httpserver

import (
	"net/http"
	"path"
	"strings"
)

// basePathHandler removes basePath from the path of a request, at most once. A
// path without it stays as it is, because some proxies remove it.
func basePathHandler(basePath string, next http.Handler) http.Handler {
	if basePath == "" {
		return next
	}
	below := func(p string) bool { return p == basePath || strings.HasPrefix(p, basePath+"/") }
	parts := strings.Count(basePath, "/") + 2
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case below(r.URL.Path):
			w = &basePathWriter{ResponseWriter: w, basePath: basePath}
			r = r.Clone(r.Context())
			r.URL.Path = "/" + strings.TrimPrefix(r.URL.Path[len(basePath):], "/")
			// The prefix can be encoded in another way, so count its parts.
			raw := strings.SplitN(r.URL.RawPath, "/", parts)
			r.URL.RawPath = ""
			if len(raw) == parts {
				r.URL.RawPath = "/" + raw[parts-1]
			}
		case below(path.Clean(r.URL.Path)):
			// The router redirects //dash/x to /dash/x, which has the prefix.
		default:
			w = &basePathWriter{ResponseWriter: w, basePath: basePath}
		}
		next.ServeHTTP(w, r)
	})
}

// basePathWriter puts basePath into the address of a redirect.
type basePathWriter struct {
	http.ResponseWriter
	basePath string
}

func (w *basePathWriter) WriteHeader(status int) {
	if location := w.Header().Get("Location"); strings.HasPrefix(location, "/") {
		w.Header().Set("Location", w.basePath+location)
	}
	w.ResponseWriter.WriteHeader(status)
}
