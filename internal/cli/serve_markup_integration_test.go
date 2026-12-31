//go:build integration

package cli

import (
	"testing"
	"time"
)

// The HTML of the header and the footer is clean, also when it comes from an
// environment variable. All other texts of the shell are shown as they are.
func TestIntegration_ServeMarkup(t *testing.T) { eachLayout(t, testServeMarkup) }

func testServeMarkup(t *testing.T, layout string) {
	const markup = `**Company** <img src="data:," onerror="ran.push('image')"> <svg onload="ran.push('svg')"></svg>` +
		` <iframe srcdoc="<script>parent.ran.push('frame')</script>"></iframe> <span class="click" onclick="ran.push('click')">Sales</span>` +
		` <a class="html" href="javascript:void(ran.push('link'))">Help</a> [Terms](JavaScript&colon;void(ran.push('markdown'))) <a class="good" href="#place">Place</a>`
	const text = `<img src=data:, onerror=ran.push(1)>`
	t.Setenv("TEST_MARKUP", markup)
	t.Setenv("TEST_TEXT", text)
	address := startServePaged(t, `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: dash}
spec:
  title: "App ${TEST_TEXT}"
  language: en
  shell:
    layout: `+layout+`
    header: |
      ${TEST_MARKUP}
    footer: |
      ${TEST_MARKUP}
  routes:
    /:
      title: "Home ${TEST_TEXT}"
      layoutPages: page
      queryParams:
        - {name: REGION, label: "Region ${TEST_TEXT}", description: "About ${TEST_TEXT}", type: select, default: EU,
           options: {items: [{value: EU}, {value: US, label: "US ${TEST_TEXT}"}]}}
        - {name: COUNT, label: "Count ${TEST_TEXT}", type: number, default: "1"}
    /b: {title: "B ${TEST_TEXT}", group: "Group ${TEST_TEXT}", layoutPages: page}
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: page}
spec: {children: [{kind: Text, spec: {value: "A text"}}]}
`, "")
	ctx, _ := a11yBrowser(t, address+"/", 1300)
	onNewPage(ctx, t, `window.ran = []; window.alert = () => ran.push('alert');`)
	nothingRan := func(what string) {
		t.Helper()
		time.Sleep(300 * time.Millisecond)
		checkText(ctx, t, what, `ran.join() || 'nothing ran'`, "nothing ran")
	}
	reopen(ctx, t, address+"/")
	waitTrue(ctx, t, serveStartedJS+` && `+loadedJS)
	nothingRan("after the load")
	for _, place := range []string{"bino-markup[place=header]", "#footer"} {
		root := serveShellJS + `.querySelector('` + place + `').shadowRoot`
		checkText(ctx, t, place, root+`.textContent.replace(/\s+/g, ' ').trim()`, "Company Sales Help Terms Place")
		checkText(ctx, t, place+", links", `[...`+root+`.querySelectorAll('a')].map(a => a.className + ' ' + a.getAttribute('href')).join()`, "html null, null,good #place")
		for _, element := range []string{"img", ".click", "a.html", "a:not([class])"} {
			evalVoid(ctx, t, `[...`+root+`.querySelectorAll('`+element+`')].forEach(el => el.click())`)
			nothingRan(place + ", click on " + element)
		}
	}

	// All other texts, with everything open.
	reopen(ctx, t, address+"/?REGION=US")
	waitTrue(ctx, t, serveStartedJS+` && `+loadedJS)
	evalVoid(ctx, t, `(function open(root) { root.querySelectorAll('*').forEach(el => {
		if (el.matches('button.tab, .picker, #dock .button')) el.click();
		if (el.shadowRoot) open(el.shadowRoot);
	}); })(`+serveShellJS+`)`)
	nothingRan("other texts")
	for _, name := range []string{"Home", "B", "Group", "Region", "About", "US", "Count"} {
		if !evalJS[bool](ctx, t, `(function has(root) {
			return [...root.querySelectorAll('*')].some(el => !el.matches('style') && [...el.childNodes].some(n => n.nodeType === 3 && n.data.includes('`+name+` `+text+`')) || el.shadowRoot && has(el.shadowRoot));
		})(`+serveShellJS+`)`) {
			t.Errorf("the shell does not show %q", name+" "+text)
		}
	}

	// The messages with the value of a request.
	reopen(ctx, t, address+"/?REGION=%3Cimg+src=data:,+onerror=ran.push(1)%3E&COUNT=%3Cimg+src=data:,+onerror=ran.push(2)%3E")
	waitTrue(ctx, t, serveStartedJS+` && document.querySelector('.bino-missing-params-banner')?.textContent.includes('onerror=ran.push(1)')`)
	nothingRan("after refused values")
}
