//go:build integration

package cli

import (
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
)

// Back while a click still loads takes the click back. The reader stays on the
// report in view, with its address, menu, title and filters.
func TestIntegration_ServeBackDuringLoad(t *testing.T) {
	const back = `history.back();`
	const placeJS = `location.hash = '#r';`

	// The start is /a with number 0, then /b with 1 and /b?REGION=US with 2.
	const shown = "/b?REGION=US | US | B | B | US | 2"
	type step struct{ do, want string }
	tests := []struct {
		name  string
		steps []step
	}{
		{"route", []step{
			{holdLoadJS + clickRouteJS("Years"), "/b?REGION=US | US | Years | B | US | 2 (loading)"},
			{back, shown},
			{`endLoad();`, shown},
			{back, "/b | EU | B | B | EU | 1"},
			{`history.forward();`, shown},
			{clickRouteJS("Years"), "/years | | Years | Years | No selection | 3"},
			{back, shown},
		}},
		{"filter", []step{
			{holdLoadJS + pickJS("REGION", "EU"), "/b?REGION=US | US | B | B | EU | 2 (loading)"},
			{back, shown},
			{`endLoad();` + back, "/b | EU | B | B | EU | 1"},
		}},
		{"route after another one", []step{
			{holdLoadJS + clickRouteJS("Years") + holdLoadJS + clickRouteJS("A"), "/b?REGION=US | US | A | B | US | 2 (loading)"},
			{back, shown},
		}},
		{"filter that waits for more", []step{
			{clickRouteJS("List"), "/list?REGION=US | US | List | List | [US (not in the list)], No selection | 3"},
			{holdLoadJS + pickJS("REGION", "EU") + back, "/list?REGION=US | US | List | List | [US (not in the list)], No selection | 3"},
			{`if (window.endLoad) throw new Error("the browser has asked for the page");`, "/list?REGION=US | US | List | List | [US (not in the list)], No selection | 3"},
		}},
		{"a place in the report during the load", []step{
			{holdLoadJS + clickRouteJS("Years") + placeJS, "/b?REGION=US#r | US | Years | B | US | 3 (loading)"},
			{back, "/b?REGION=US#r | US | B | B | US | 3"},
			{`endLoad();` + back, shown},
			{back, "/b | EU | B | B | EU | 1"},
		}},
		{"the second Back goes on", []step{
			{holdLoadJS + clickRouteJS("Years"), "/b?REGION=US | US | Years | B | US | 2 (loading)"},
			{back + `setTimeout(() => history.back(), 20);`, "/b | US | B | B | EU | 1 (loading)"},
			{`endLoad();`, "/b | EU | B | B | EU | 1"},
			{`history.forward();`, shown},
		}},
		{"another click right after Back", []step{
			{holdLoadJS + clickRouteJS("Years"), "/b?REGION=US | US | Years | B | US | 2 (loading)"},
			// Right after the shell has seen the first Back.
			{`addEventListener('popstate', () => { endLoad();` + holdLoadJS + clickRouteJS("List") + ` }, { once: true });` + back, "/b?REGION=US | US | List | B | US | 2 (loading)"},
			{`endLoad();`, "/list?REGION=US | US | List | List | [US (not in the list)], No selection | 3"},
			{back, shown},
		}},
		{"forward goes on", []step{
			{back, "/b | EU | B | B | EU | 1"},
			{holdLoadJS + clickRouteJS("Years"), "/b | EU | Years | B | EU | 1 (loading)"},
			{`history.forward();`, "/b?REGION=US | EU | B | B | US | 2 (loading)"},
			{`endLoad();`, shown},
		}},
		{"click while Back loads", []step{
			{holdLoadJS + back, "/b | US | B | B | EU | 1 (loading)"},
			{clickRouteJS("Years"), "/b | US | Years | B | EU | 1 (loading)"},
			{back, shown},
		}},
		// The script of an older version left entries without a number.
		{"entry without a number", []step{
			{back, "/b | EU | B | B | EU | 1"},
			{`history.replaceState(null, ''); history.forward();`, shown},
			{holdLoadJS + clickRouteJS("Years"), "/b?REGION=US | US | Years | B | US | 2 (loading)"},
			{back, "/b | US | B | B | EU | null (loading)"},
			{placeJS, "/b#r | US | B | B | EU | null (loading)"},
			{`endLoad();`, "/b#r | EU | B | B | EU | null"},
		}},
		{"the route in view", []step{
			{holdLoadJS + clickRouteJS("B"), shown + " (loading)"},
			{back, shown},
			{`endLoad();` + back, "/b | EU | B | B | EU | 1"},
		}},
		{"a place in the report while Back loads", []step{
			{holdLoadJS + back, "/b | US | B | B | EU | 1 (loading)"},
			{placeJS, "/b#r | US | B | B | EU | 2 (loading)"},
			{`endLoad();`, "/b#r | EU | B | B | EU | 2"},
			{holdLoadJS + clickRouteJS("Years"), "/b#r | EU | Years | B | EU | 2 (loading)"},
			{back, "/b#r | EU | B | B | EU | 2"},
			{`endLoad();` + back, "/b | EU | B | B | EU | 1"},
		}},
		// The shell starts this load itself, so there is no click to take back.
		{"the same report again", []step{
			{holdLoadJS + serveShellJS + `.host._loadContent('/b?REGION=US', true, 0); void 0;`, shown + " (loading)"},
			{back, "/b | US | B | B | EU | 1 (loading)"},
			{`endLoad();`, "/b | EU | B | B | EU | 1"},
		}},
	}

	srv := serveSelectPages(t, "sidebar")
	defer srv.Close()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, done := a11yBrowser(t, srv.URL+"/a", 1200)
			defer done()
			waitTrue(ctx, t, serveStartedJS)
			steps := append([]step{
				{"", "/a | EU | A | A | EU | 0"},
				{clickRouteJS("B"), "/b | EU | B | B | EU | 1"},
				{pickJS("REGION", "US"), shown},
			}, tt.steps...)
			for i, s := range steps {
				if s.do != "" {
					evalVoid(ctx, t, s.do)
				}
				var got string
				right := 0
				for deadline := time.Now().Add(5 * time.Second); right < 5 && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
					got = evalJS[string](ctx, t, `[location.pathname + location.search + location.hash, document.querySelector('#r')?.textContent || '',
						`+activeJS+`, document.title.split(' ')[0], `+filterTextsJS+`, JSON.stringify(history.state)].join(' | ').replace('|  |', '| |') + (`+loadedJS+` ? '' : ' (loading)')`)
					right++
					if got != s.want {
						right = 0 // it must stay so
					}
				}
				if right == 0 {
					t.Fatalf("step %d, %s:\n got %s\nwant %s", i-2, strings.TrimSpace(s.do), got, s.want)
				}
			}
		})
	}
}

// The page in view stays too, and the pages that the reader has turned are in
// the history.
func TestIntegration_ServePagedBackDuringLoad(t *testing.T) {
	address, _ := servePages(t, config.ShellSpec{View: "paged"})
	ctx := openPages(t, address+"/a", 1300)
	waitPages(ctx, t, "first load", "/a, A 1, Page 1 of 4, paged")
	next := pagerJS + `.querySelectorAll('button')[1].click();`
	evalVoid(ctx, t, next)
	waitPages(ctx, t, "next", "/a#page=2, A 2, Page 2 of 4, paged")
	for _, tt := range []struct{ name, do string }{
		{"route", clickRouteJS("B")},
		{"filter", typeJS("NOTE", "x") + sendJS("NOTE")},
	} {
		evalVoid(ctx, t, holdLoadJS+tt.do)
		waitTrue(ctx, t, `!(`+loadedJS+`)`)
		evalVoid(ctx, t, `history.back()`)
		waitPages(ctx, t, "back during the load of a "+tt.name, "/a#page=2, A 2, Page 2 of 4, paged")
		evalVoid(ctx, t, `endLoad()`)
		checkText(ctx, t, "title", `document.title`, "A | App")
	}
	evalVoid(ctx, t, holdLoadJS+clickRouteJS("B"))
	evalVoid(ctx, t, next)
	waitPages(ctx, t, "next during the load", "/a#page=3, A 3, Page 3 of 4, paged (loading)")
	evalVoid(ctx, t, `history.back()`)
	waitPages(ctx, t, "back during the load", "/a#page=3, A 3, Page 3 of 4, paged")
	evalVoid(ctx, t, `endLoad(); history.back()`)
	waitPages(ctx, t, "back", "/a#page=2, A 2, Page 2 of 4, paged")
	evalVoid(ctx, t, `history.back()`)
	waitPages(ctx, t, "back", "/a, A 1, Page 1 of 4, paged")
}
