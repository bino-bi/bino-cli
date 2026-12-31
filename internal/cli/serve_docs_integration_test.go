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
	checkText(ctx, t, "header", `(root => {
		const img = root.querySelector('img'), small = root.querySelector('small');
		return [img.naturalWidth, img.alt, root.querySelector('strong').textContent, small.textContent, getComputedStyle(small).fontSize].join(', ');
	})(`+serveShellJS+`.querySelector('bino-markup[place=header]').shadowRoot)`, "32, Logo, Acme Corp, Sales Dashboard, 13px")
	checkText(ctx, t, "footer", `(a => [a.parentNode.textContent, a.href, a.target, a.rel].join(', '))(`+serveShellJS+`.querySelector('#footer').shadowRoot.querySelector('a'))`,
		"Questions? Controlling, https://intranet.example.com/controlling, _blank, noopener")
	evalVoid(ctx, t, pickJS("COUNTRY", "Italy"))
	waitTrue(ctx, t, `location.search === '?COUNTRY=France&COUNTRY=Germany' && `+pagedReadyJS)
	checkText(ctx, t, "report after a choice", messageJS, "Revenue in France, Germany")
	evalVoid(ctx, t, clickRouteJS("Countries"))
	waitTrue(ctx, t, `location.pathname + location.search === '/countries?COUNTRY=France&COUNTRY=Germany' && `+loadedJS)
}
