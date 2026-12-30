//go:build integration

package cli

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/serve"
	"bino.bi/bino/internal/web"
)

// Each page of a report prints on one sheet, and nothing of it is cut off. Nothing
// of the shell is printed.
func TestIntegration_ServeShellPrint(t *testing.T) {
	const xga, portrait, landscape = "1024px 768px", "8.27in 11.69in", "11.69in 8.27in"
	artefact := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Title: "App", Routes: map[string]config.LiveRouteSpec{
		"/a": {Title: "A", QueryParams: []config.LiveQueryParamSpec{{Name: "NOTE", Optional: true}}},
	}}, HeaderHTML: `<a href="http://header/">header</a>`, FooterHTML: `<a href="http://footer/">footer</a>`}
	for _, tt := range []struct {
		name  string
		pages []string
	}{
		{"screen format", []string{xga, xga, xga}},
		{"paper format", []string{portrait, portrait, portrait}},
		{"landscape page in a portrait report", []string{portrait, landscape, portrait}},
		{"portrait page in a landscape report", []string{landscape, portrait, landscape}},
		{"formats of different size", []string{xga, landscape, xga}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// Like the engine: the size of the first page is the size of the paper,
			// and a page has a box in it that breaks after itself.
			contextHTML := `<bn-context><style>@page { size: ` + tt.pages[0] + `; }</style>`
			var want []string
			for i, size := range tt.pages {
				width, height, _ := strings.Cut(size, " ")
				contextHTML += fmt.Sprintf(`<bn-layout-page style="display: block"><div style="display: flex; justify-content: space-between; padding: 1em; width: %s; height: %s; break-after: page">`+
					`<a href="http://left%d/">left</a><a href="http://right%[3]d/">right</a></div></bn-layout-page>`, width, height, i)
				want = append(want, fmt.Sprintf("http://left%d/ http://right%[1]d/", i))
			}
			contextHTML += `</bn-context>`
			mux := http.NewServeMux()
			mux.Handle("/__bino/", web.Handler("/__bino/"))
			mux.HandleFunc("/a", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write(serve.BuildHTML(serve.WithStyles(shellFrame()), []byte(contextHTML), artefact, "/a", artefact.Spec.Routes["/a"], "NOTE=x", nil, serve.DatasetOptions{}, time.Time{}, ""))
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()

			for _, width := range []int64{1300, 390} {
				ctx, done := a11yBrowser(t, srv.URL+"/a?NOTE=x", width)
				waitTrue(ctx, t, `document.querySelectorAll('bn-layout-page').length === 3`)
				// Like the engine: a chart adds an svg to the body for its measurements.
				evalVoid(ctx, t, `document.body.insertAdjacentHTML('beforeend', '<svg width="2" height="0" style="opacity: 0; position: absolute; left: -100%; top: -100%"></svg>')`)
				if got := printedLinks(ctx, t); !slices.Equal(got, want) {
					t.Errorf("%d px: sheets %q, want %q", width, got, want)
				}
				// A click that fails puts a message above the report. It is not printed.
				navigate(ctx, t, "/unknown")
				waitTrue(ctx, t, `!!document.querySelector('.bino-missing-params-banner')`)
				if got := printedLinks(ctx, t); !slices.Equal(got, want) {
					t.Errorf("%d px, with a message: sheets %q, want %q", width, got, want)
				}
				if width < 1024 {
					evalVoid(ctx, t, serveShellJS+`.querySelector('#open-sheet').click()`)
					if got := printedLinks(ctx, t); !slices.Equal(got, want) {
						t.Errorf("%d px, with the open sheet: sheets %q, want %q", width, got, want)
					}
				}
				done()
			}
		})
	}
}

// printedLinks prints the page and returns the links of each sheet that are not
// cut off.
func printedLinks(ctx context.Context, t *testing.T) []string {
	t.Helper()
	res, err := chromedp.Run(ctx, func(ctx context.Context, target *chromedp.Target) (page.PrintToPDFResult, error) {
		return cdp.Call(ctx, target, page.PrintToPDF, page.PrintToPDFParams{PreferCSSPageSize: new(true)})
	})
	if err != nil {
		t.Fatal(err)
	}
	dims, err := api.PageDims(ctx, bytes.NewReader(res.Data), nil)
	if err != nil {
		t.Fatal(err)
	}
	annots, err := api.Annotations(ctx, bytes.NewReader(res.Data), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	sheets := make([]string, len(dims))
	for i, sheet := range dims {
		var links []string
		for _, annot := range annots[i+1][model.AnnLink].Map {
			link, _ := annot.(model.LinkAnnotation)
			if r := link.Rect; r.LL.X >= 0 && r.LL.Y >= 0 && r.UR.X <= sheet.Width && r.UR.Y <= sheet.Height {
				links = append(links, link.URI)
			}
		}
		slices.Sort(links)
		sheets[i] = strings.Join(links, " ")
	}
	return sheets
}
