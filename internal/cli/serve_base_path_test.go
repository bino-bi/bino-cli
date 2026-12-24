package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/serve"
)

// serveLinksManifests is an app that has every kind of address on its pages.
// No route or title is a path, so a path in a page is an address.
const serveLinksManifests = `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: dash}
spec:
  title: Dash
  routes:
    /: {title: Home, artefact: report}
    /regions: {title: Regions, layoutPages: main, queryParams: [{name: REGION, default: EU}]}
    /reports/q1: {title: Quarter, layoutPages: main, queryParams: [{name: NEEDED}]}
    /broken: {title: Broken, layoutPages: broken}
  pwa:
    name: Dash
    shortName: Dash
    themeColor: "#0B5FFF"
    icons: [{asset: logo, sizes: 512x512}]
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: {name: report}
spec: {title: Report, filename: report.pdf, language: en, layoutPages: main}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: main}
spec:
  titleBusinessUnit: "[Unit](/regions)"
  messageText: "See [regions](/regions?REGION=US&x=1#top) or <a href='/'>home</a>"
  messageImage: /assets/files/logo
  children:
    - kind: Text
      spec:
        dataset: rows
        value: |
          [Regions](/regions) [page](https://example.com/regions) [other host](//example.com/x) [below](#below) [next](next)
          ![Logo](asset:logo) ![Scoped](asset:@acme/kit/logo)

          <p><img alt="${data.rows[0].region}" src="/assets/files/logo"> <a href='/reports/q1?NEEDED=1'>Quarter</a></p>

          Write ` + "`<a href=\"/regions\">`" + ` for a link.
    - kind: Table
      spec: {dataset: "$sales"}
    - kind: LayoutCard
      spec:
        titleBusinessUnit: "[Card](/regions)"
        titleImage: /assets/files/logo
        children: [{kind: Image, spec: {source: /assets/files/logo}}]
    - kind: Tree
      spec:
        nodes:
          - {id: a, kind: Label, spec: {value: "<a href='/regions'>Label</a>"}}
          - {id: b, kind: Image, spec: {source: /assets/files/logo}}
        edges: [{from: a, to: b}]
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: broken}
spec:
  children: [{kind: Table, spec: {dataset: "$gone"}}]
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: sales}
spec: {type: csv, path: ./sales.csv}
---
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: {name: gone}
spec: {type: csv, path: ./gone.csv}
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: {name: rows}
spec: {query: "SELECT region, region AS category, amount AS ac1 FROM sales ORDER BY region"}
---
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata: {name: logo}
spec: {type: image, mediaType: image/svg+xml, source: {localPath: ./logo.svg}}
---
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata: {name: "@acme/kit/logo"}
spec: {type: image, mediaType: image/svg+xml, source: {localPath: ./logo.svg}}
---
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata: {name: text}
spec: {type: font, mediaType: font/woff2, source: {localPath: ./text.woff2}}
`

func writeServeLinksProject(t *testing.T) string {
	t.Helper()
	workdir := t.TempDir()
	writeFiles(t, workdir, map[string]string{
		"main.yaml":  serveLinksManifests,
		"sales.csv":  "region,amount\nEU,5\nUS,2\n",
		"logo.svg":   "<svg/>",
		"text.woff2": "font",
	})
	return workdir
}

// serveLinksOptions adds the web app and the files of a plugin, as the command does.
func serveLinksOptions(t *testing.T, dataMode string) func(*serveRouteConfig) {
	return func(cfg *serveRouteConfig) {
		pwa, err := serve.BuildPWAContent(cfg.LiveArtefact, cfg.BaseDocs, cfg.EngineVersion)
		if err != nil {
			t.Fatal(err)
		}
		cfg.PWA = pwa
		cfg.PluginOptions = applyServeDataMode(&render.PluginOptions{
			ExtraHeadMarkup: "<script src=\"/plugins/demo/chart.js\"></script>\n<script src=\"https://example.com/lib.js\"></script>\n",
		}, dataMode)
	}
}

var (
	serveReadAtRe  = regexp.MustCompile(`"readAt":"[^"]*"`)
	serveErrorIDRe = regexp.MustCompile(`"id":"[0-9a-f]{8}"`)
)

// The pages of a server without a base path do not change. The golden files
// have the report and its rows decoded, and fixed texts for the time, the ID
// and the path of the project.
func TestServeServer_GoldenPages(t *testing.T) {
	workdir := writeServeLinksProject(t)
	for _, tt := range []struct {
		name, dataMode, target string
		status                 int
	}{
		{"artefact", render.DataModeInline, "/", http.StatusOK},
		{"layout_pages", render.DataModeURL, "/regions?REGION=US", http.StatusOK},
		{"form", render.DataModeInline, "/reports/q1?x=1", http.StatusBadRequest},
		{"not_found", render.DataModeInline, "/unknown/page", http.StatusNotFound},
		{"failed", render.DataModeInline, "/broken", http.StatusInternalServerError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := startServeProject(t, workdir, serveLinksOptions(t, tt.dataMode))
			page := serveGet(t, srv, tt.target)
			if page.status != tt.status {
				t.Fatalf("status = %d, want %d", page.status, tt.status)
			}
			report, err := decodeServeContext(page.body)
			if err != nil {
				t.Fatal(err)
			}
			report = serveAnyDatasetRe.ReplaceAllStringFunc(report, func(data string) string {
				payload := serveAnyDatasetRe.FindStringSubmatch(data)[1]
				if rows, err := decodeServeInlinePayload(payload); err == nil {
					return strings.Replace(data, payload, rows, 1)
				}
				return data
			})
			got := serveContextB64Re.ReplaceAllLiteralString(page.body, `"initialContextBase64":""`) + "\n<!-- report -->\n" + report
			got = serveReadAtRe.ReplaceAllString(got, `"readAt":"TIME"`)
			got = serveErrorIDRe.ReplaceAllString(got, `"id":"ID"`)
			got = strings.ReplaceAll(got, workdir, "WORKDIR")
			file := filepath.Join("testdata", "serve_pages", tt.name+".html")
			if os.Getenv("BINO_UPDATE_GOLDEN") != "" {
				if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("the page is not the one in %s, got:\n%s", file, got)
			}
		})
	}
}
