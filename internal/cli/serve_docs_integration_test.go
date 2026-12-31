//go:build integration

package cli

import (
	"strings"
	"testing"
)

// The full example of the docs starts with each layout, and its filters and its
// menu work.
func TestIntegration_LiveDocsExample(t *testing.T) { eachLayout(t, testLiveDocsExample) }

func testLiveDocsExample(t *testing.T, layout string) {
	_, manifests := liveDocsExample(t)
	address := startServePaged(t, strings.Replace(manifests, "layout: sidebar #", "layout: "+layout+" #", 1), "")
	ctx, _ := a11yBrowser(t, address+"/", 1440)
	const messageJS = `document.querySelector('.bino-current').getAttribute('message-text')`
	waitTrue(ctx, t, pagedReadyJS)
	checkText(ctx, t, "layout", serveShellJS+`.querySelector('#dock') ? 'stage' : `+serveShellJS+`.querySelector('#top') ? 'topbar' : 'sidebar'`, layout)
	checkText(ctx, t, "report", messageJS+` + ', ' + `+pagerJS+`.querySelector('p').textContent`, "Revenue in France, Germany, Italy, Page 1 of 2")
	evalVoid(ctx, t, pickJS("COUNTRY", "Italy"))
	waitTrue(ctx, t, `location.search === '?COUNTRY=France&COUNTRY=Germany' && `+pagedReadyJS)
	checkText(ctx, t, "report after a choice", messageJS, "Revenue in France, Germany")
	evalVoid(ctx, t, clickRouteJS("Countries"))
	waitTrue(ctx, t, `location.pathname + location.search === '/countries?COUNTRY=France&COUNTRY=Germany' && `+loadedJS)
}
