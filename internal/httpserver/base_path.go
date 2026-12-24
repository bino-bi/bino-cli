package httpserver

import (
	"net/http"
	"strings"
)

// basePathHandler removes basePath from the path of a request, at most once. A
// path without it stays as it is, because some proxies remove it.
func basePathHandler(basePath string, next http.Handler) http.Handler {
	if basePath == "" {
		return next
	}
	below := http.StripPrefix(basePath, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w = &basePathWriter{ResponseWriter: w, basePath: basePath}
		switch {
		case r.URL.Path == basePath:
			r = r.Clone(r.Context())
			r.URL.Path, r.URL.RawPath = "/", ""
			next.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, basePath+"/"):
			below.ServeHTTP(w, r)
		default:
			next.ServeHTTP(w, r)
		}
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
