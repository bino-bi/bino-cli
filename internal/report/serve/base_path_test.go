package serve

import (
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/web"
)

// With a base path the web app has absolute addresses. They are the same on
// every route, and two apps on one host do not share an id.
func TestBuildPWAContentBasePath(t *testing.T) {
	live := pwaLiveArtefact()
	live.BasePath = "/dash"
	content, err := BuildPWAContent(live, []config.Document{localIconAssetDoc(t, "app-icon")}, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(content.Manifest)
	for _, want := range []string{
		`"start_url":"/dash/","scope":"/dash/","id":"/dash/"`,
		`"src":"/dash/assets/files/app-icon"`,
		`"shortcuts":[{"name":"Sales","url":"/dash/sales"}]`,
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("no %s in %s", want, manifest)
		}
	}
	if got := content.LocalAssets[0].URLPath; got != "/assets/files/app-icon" {
		t.Errorf("the server has the icon at %q, want /assets/files/app-icon", got)
	}
}

// Every page has the base path in its head and in its config: a report, the
// form and an error page.
func TestPagesWithBasePath(t *testing.T) {
	live := pwaLiveArtefact()
	live.BasePath = "/dash"
	route := live.Spec.Routes["/sales"]
	frame := WithStyles([]byte(`<html><head><script src='/cdn/bn-template-engine/v1.2.3/bn-template-engine.esm.js'></script></head><body></body></html>`))
	pwa := []string{
		`<link rel="manifest" href="/dash/manifest.webmanifest">`,
		`<link rel="apple-touch-icon" href="/dash/assets/files/app-icon">`,
		`navigator.serviceWorker.register('/dash/sw.js')`,
	}
	version := web.AssetsVersion()
	for _, tt := range []struct {
		name, page string
		want       []string
	}{
		{"report", string(BuildHTML(frame, nil, live, "/sales", route, "REGION=US", nil, DatasetOptions{}, time.Time{}, "v1.2.3")),
			append(pwa, `"currentPath":"/dash/sales","currentURL":"/dash/sales?REGION=US"`)},
		{"root", string(BuildHTML(frame, nil, live, "/", route, "", nil, DatasetOptions{}, time.Time{}, "v1.2.3")),
			append(pwa, `"currentPath":"/dash/","currentURL":"/dash/"`)},
		{"form", string(BuildMissingParamsHTML(live, "/sales", route, "x=1", nil, []string{"REGION"}, nil, DatasetOptions{}, "v1.2.3")),
			append(pwa, `"currentPath":"/dash/sales","currentURL":"/dash/sales?x=1"`)},
		{"error", string(BuildErrorHTML(live, "/dash/unknown", route, "", nil, PageError{Status: 404}, "v1.2.3")),
			[]string{`"currentPath":"/dash/dash/unknown","currentURL":"/dash/dash/unknown"`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, want := range append(tt.want,
				`/dash/cdn/bn-template-engine/v1.2.3/bn-template-engine.esm.js`,
				`<link id="bn-serve-style" rel="stylesheet" href="/dash/__bino/shared/tokens.css?v=`+version+`">`,
				`<link rel="stylesheet" href="/dash/__bino/shared/fonts.css?v=`+version+`">`,
				`<link rel="stylesheet" href="/dash/__bino/serve/serve.css?v=`+version+`">`,
				`<link rel="icon" type="image/png" href="/dash/__bino/assets/favicon.png?v=`+version+`">`,
				`<script type="module" src="/dash/__bino/static/serve.js?v=`+version+`">`,
				`"version":"v1.2.3+`+version+`"`,
				`"routes":{"/dash/":"Home","/dash/sales":"Sales"}`,
			) {
				if !strings.Contains(tt.page, want) {
					t.Errorf("no %s in\n%s", want, tt.page)
				}
			}
			for _, old := range []string{`="/_`, `="/cdn`, `='/cdn`, `href="manifest`, `href="assets`, `"/sales`} {
				if strings.Contains(tt.page, old) {
					t.Errorf("%s in\n%s", old, tt.page)
				}
			}
		})
	}
}
