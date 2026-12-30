// Package web embeds and serves the CSS/JS assets for preview and serve modes.
package web

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
)

//go:generate go run bundle.go

//go:embed shared/tokens.css shared/fonts.css preview/preview.css preview/loading.html serve/serve.css static/preview.js static/serve.js static/layout-capture.js static/annotate.js static/review-map.js static/fonts static/katex assets/bino-mark.png assets/favicon.png
var assets embed.FS

// AssetsVersion returns a short hash over all embedded assets. It changes
// whenever a bino build ships different web files, so caches keyed by it roll.
var AssetsVersion = sync.OnceValue(func() string {
	h := sha256.New()
	err := fs.WalkDir(assets, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(assets, name)
		if err != nil {
			return err
		}
		_, _ = h.Write([]byte(name + "\x00"))
		_, _ = h.Write(data)
		return nil
	})
	if err != nil {
		panic("web: hash embedded assets: " + err.Error()) // the embedded FS cannot fail to read
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
})

// LoadingPageHTML returns the embedded boot/loading page served while the
// preview server is initializing DuckDB and rendering the first refresh.
func LoadingPageHTML() ([]byte, error) {
	return fs.ReadFile(assets, "preview/loading.html")
}

// LayoutCaptureScript returns the layout-capture bundle as an IIFE that
// exposes the module on `binoLayoutCapture`. `bino build` injects it into
// headless Chrome, so the build capture and the preview inspector run the
// same code.
func LayoutCaptureScript() ([]byte, error) {
	return fs.ReadFile(assets, "static/layout-capture.js")
}

// AnnotateScript returns the annotate-mode bundle as an IIFE that exposes the
// module on `binoAnnotate`. The embedding route injects it; the full preview
// imports the same source.
func AnnotateScript() ([]byte, error) {
	return fs.ReadFile(assets, "static/annotate.js")
}

// ReviewMapScript returns the review-map bundle as an IIFE that exposes the
// module on `binoReviewMap`. `bino build --review-map` injects it into
// headless Chrome.
func ReviewMapScript() ([]byte, error) {
	return fs.ReadFile(assets, "static/review-map.js")
}

// mimeTypes maps file extensions to MIME types for embedded assets.
var mimeTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".js":    "application/javascript; charset=utf-8",
	".png":   "image/png",
	".woff2": "font/woff2",
}

// VersionQuery is what an address of Handler needs so that browsers keep the
// file. It is a query and not a folder, because a proxy can let only known
// folders through.
func VersionQuery() string { return "?v=" + AssetsVersion() }

// Handler returns an http.Handler that serves embedded web assets under the
// given prefix (e.g. "/__bino/"). An address with the version of the assets can
// be kept forever. Any other one is asked for again each time: preview has no
// version in its addresses, so a new build is picked up at once.
func Handler(prefix string) http.Handler {
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Strip the prefix to get the relative path within the embed.FS
		relPath := strings.TrimPrefix(r.URL.Path, prefix)
		if relPath == "" || relPath == r.URL.Path {
			http.NotFound(w, r)
			return
		}

		data, err := fs.ReadFile(assets, relPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		// Set Content-Type from extension
		ext := path.Ext(relPath)
		if ct, ok := mimeTypes[ext]; ok {
			w.Header().Set("Content-Type", ct)
		}

		cacheControl := "no-cache"
		if r.URL.Query().Get("v") == AssetsVersion() {
			cacheControl = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", cacheControl)

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data) //nolint:gosec // G705: serving embedded static assets, not user content
	})
}
