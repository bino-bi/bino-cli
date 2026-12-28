//go:build ignore

// Package main bundles the preview and serve UI entrypoints into static
// JS files that are embedded into the bino binary. Run via:
//
//	go generate ./internal/web/...
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/evanw/esbuild/pkg/api"
)

func main() {
	wd, err := os.Getwd()
	must(err)

	if _, err := os.Stat(filepath.Join(wd, "node_modules")); os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr,
			"web/bundle: node_modules missing - skipping bundle regeneration. "+
				"Run 'npm ci' inside internal/web/ to enable.")
		return
	}

	must(os.MkdirAll(filepath.Join(wd, "static"), 0o755))

	result := api.Build(api.BuildOptions{
		EntryPointsAdvanced: []api.EntryPoint{
			{InputPath: "preview/preview-app.js", OutputPath: "preview"},
			{InputPath: "serve/serve-app.js", OutputPath: "serve"},
		},
		Outdir:            "static",
		Bundle:            true,
		Format:            api.FormatESModule,
		Target:            api.ES2022,
		Platform:          api.PlatformBrowser,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		LegalComments:     api.LegalCommentsEndOfFile,
		Write:             true,
		LogLevel:          api.LogLevelWarning,
	})
	if len(result.Errors) > 0 {
		os.Exit(1)
	}

	// The layout capture is also injected into headless Chrome by `bino build`,
	// which evaluates a plain expression and cannot import a module. Building
	// the same source a second time as an IIFE keeps the preview inspector and
	// the build capture on one implementation - the selector list and the id
	// rule must match the engine exactly, and two hand-kept copies would drift.
	iife := api.Build(api.BuildOptions{
		EntryPointsAdvanced: []api.EntryPoint{
			{InputPath: "shared/layout-capture.js", OutputPath: "layout-capture"},
		},
		Outdir:            "static",
		Bundle:            true,
		Format:            api.FormatIIFE,
		GlobalName:        "binoLayoutCapture",
		Target:            api.ES2022,
		Platform:          api.PlatformBrowser,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		Write:             true,
		LogLevel:          api.LogLevelWarning,
	})
	if len(iife.Errors) > 0 {
		os.Exit(1)
	}

	// The embedding route does not load the preview bundle, so annotate mode is
	// injected there as an IIFE of the same source the preview imports.
	annotate := api.Build(api.BuildOptions{
		EntryPointsAdvanced: []api.EntryPoint{
			{InputPath: "shared/annotate.js", OutputPath: "annotate"},
		},
		Outdir:            "static",
		Bundle:            true,
		Format:            api.FormatIIFE,
		GlobalName:        "binoAnnotate",
		Target:            api.ES2022,
		Platform:          api.PlatformBrowser,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		Write:             true,
		LogLevel:          api.LogLevelWarning,
	})
	if len(annotate.Errors) > 0 {
		os.Exit(1)
	}

	// `bino build --review-map` injects this one next to the layout capture. It
	// is its own bundle, so the layout state stays as it is.
	reviewMap := api.Build(api.BuildOptions{
		EntryPointsAdvanced: []api.EntryPoint{
			{InputPath: "shared/review-map.js", OutputPath: "review-map"},
		},
		Outdir:            "static",
		Bundle:            true,
		Format:            api.FormatIIFE,
		GlobalName:        "binoReviewMap",
		Target:            api.ES2022,
		Platform:          api.PlatformBrowser,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		Write:             true,
		LogLevel:          api.LogLevelWarning,
	})
	if len(reviewMap.Errors) > 0 {
		os.Exit(1)
	}

	copyFonts(wd)
	copyKatex(wd)
}

// copyFonts copies the IBM Plex Mono woff2 subsets used by shared/fonts.css
// from the @fontsource package into static/fonts/ so they are committed and
// embedded alongside the JS bundles.
func copyFonts(wd string) {
	srcDir := filepath.Join(wd, "node_modules", "@fontsource", "ibm-plex-mono", "files")
	dstDir := filepath.Join(wd, "static", "fonts")
	must(os.MkdirAll(dstDir, 0o755))
	for _, name := range []string{
		"ibm-plex-mono-latin-400-normal.woff2",
		"ibm-plex-mono-latin-500-normal.woff2",
		"ibm-plex-mono-latin-600-normal.woff2",
	} {
		data, err := os.ReadFile(filepath.Join(srcDir, name))
		must(err)
		must(os.WriteFile(filepath.Join(dstDir, name), data, 0o644))
	}
}

// copyKatex copies the KaTeX stylesheet and woff2 fonts (KaTeX, MIT license)
// from the katex npm package into static/katex/ so they are committed and
// embedded. The document template links the stylesheet when math is enabled;
// without it the server-rendered math shows both the KaTeX HTML and the
// MathML fallback. The npm pin MUST match the KaTeX version vendored inside
// goldmark-qjs-katex (0.11.1 - check its katex.mjs on upgrades): 0.12 renamed
// emitted CSS classes (mathdefault → mathnormal), so a mismatched stylesheet
// silently unstyles glyphs. The fonts/ subdirectory is kept because
// katex.min.css references fonts via relative url(fonts/...) paths.
func copyKatex(wd string) {
	srcDir := filepath.Join(wd, "node_modules", "katex", "dist")
	dstDir := filepath.Join(wd, "static", "katex")
	must(os.MkdirAll(filepath.Join(dstDir, "fonts"), 0o755))

	css, err := os.ReadFile(filepath.Join(srcDir, "katex.min.css"))
	must(err)
	must(os.WriteFile(filepath.Join(dstDir, "katex.min.css"), css, 0o644))

	fonts, err := filepath.Glob(filepath.Join(srcDir, "fonts", "*.woff2"))
	must(err)
	for _, font := range fonts {
		data, err := os.ReadFile(font)
		must(err)
		must(os.WriteFile(filepath.Join(dstDir, "fonts", filepath.Base(font)), data, 0o644))
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
