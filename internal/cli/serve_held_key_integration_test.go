//go:build integration

package cli

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"bino.bi/bino/internal/report/config"
)

// startWideServer serves /start with a number, a range and a date that a key can
// change many times. The report has COUNT, the lower end of CITY and NOTE.
func startWideServer(t *testing.T, layout string) *sidebarServer {
	t.Helper()
	srv := startSidebarServer(t, config.ShellSpec{Layout: layout})
	three, day := "3", "2024-01-15"
	srv.artefact.Spec.Routes["/start"] = config.LiveRouteSpec{Title: "Start", QueryParams: []config.LiveQueryParamSpec{
		{Name: "COUNT", Type: "number", Default: &three, Options: &config.LiveQueryParamOptions{Min: f64(0), Max: f64(1000)}},
		{Name: "CITY", Type: "number_range", Optional: true, Options: &config.LiveQueryParamOptions{Min: f64(0), Max: f64(1000)}},
		{Name: "NOTE", Type: "date", Default: &day},
	}}
	return srv
}

var arrowKeys = map[string]int64{"ArrowRight": 39, "ArrowUp": 38}

// holdKey presses an arrow key and lets it repeat as a keyboard does.
func holdKey(ctx context.Context, t *testing.T, key string, repeats int) {
	t.Helper()
	send := func(kind input.DispatchKeyEventType, isRepeat bool) {
		if _, err := chromedp.Call(ctx, input.DispatchKeyEvent, input.DispatchKeyEventParams{
			Type: kind, Key: key, Code: key, WindowsVirtualKeyCode: arrowKeys[key], AutoRepeat: &isRepeat,
		}); err != nil {
			t.Fatal(err)
		}
	}
	send(input.DispatchKeyEventTypeRawKeyDown, false)
	time.Sleep(500 * time.Millisecond)
	for range repeats {
		send(input.DispatchKeyEventTypeRawKeyDown, true)
		time.Sleep(33 * time.Millisecond)
	}
	send(input.DispatchKeyEventTypeKeyUp, false)
}

// A key that is held down moves the control at once, and the report changes when
// it is quiet.
func TestIntegration_ServeHeldKey(t *testing.T) {
	srv := startWideServer(t, "sidebar")
	for _, tt := range []struct{ name, key, value, address, report string }{
		{"COUNT", "ArrowUp", "79", "/start?COUNT=79", "|||79|2024-01-15"},
		{"CITY", "ArrowRight", "76", "/start?CITY=76&CITY_max=1000", "|76||3|2024-01-15"},
		{"NOTE", "ArrowUp", "2024-05-15", "/start?NOTE=2024-05-15", "|||3|2024-05-15"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv.set(func() { srv.asked = nil })
			ctx := openSidebar(t, srv.URL+"/start", 1300)
			evalVoid(ctx, t, controlJS(tt.name)+`.focus(); window.seen = new Set(); `+controlJS(tt.name)+`.addEventListener('input', e => seen.add(e.target.value))`)
			holdKey(ctx, t, tt.key, 75)
			checkText(ctx, t, "control", controlJS(tt.name)+`.value`, tt.value)
			if n := evalJS[int](ctx, t, `seen.size`); n < 12 {
				t.Errorf("the control had %d values on its way", n)
			}
			waitSidebar(ctx, t, tt.address)
			time.Sleep(600 * time.Millisecond)
			checkText(ctx, t, "control after the load", controlJS(tt.name)+`.value`, tt.value)
			checkText(ctx, t, "report", `document.querySelector('#r').textContent`, tt.report)
			if asked := srv.requests(1); len(asked) > 2 || asked[len(asked)-1] != tt.address {
				t.Errorf("the page asked for %d pages: %q", len(asked), asked)
			}
			checkText(ctx, t, "address", `location.pathname + location.search`, tt.address)
		})
	}
}

// Fast clicks on more are one request with the last value.
func TestIntegration_ServeFastClicksOnMore(t *testing.T) { eachLayout(t, testServeFastClicksOnMore) }

func testServeFastClicksOnMore(t *testing.T, layout string) {
	srv := startWideServer(t, layout)
	ctx := openSidebar(t, srv.URL+"/start", 1300)
	for i := range 10 {
		evalVoid(ctx, t, filterJS("COUNT")+`.querySelector('.icon-button:last-child').click()`)
		checkText(ctx, t, "control", `(`+filterJS("COUNT")+`.host.updateComplete, `+controlJS("COUNT")+`.value)`, fmt.Sprint(4+i))
		time.Sleep(50 * time.Millisecond)
	}
	waitSidebar(ctx, t, "/start?COUNT=13")
	time.Sleep(600 * time.Millisecond)
	checkText(ctx, t, "control and report", controlJS("COUNT")+`.value + ' ' + document.querySelector('#r').textContent`, "13 |||13|2024-01-15")
	if asked := srv.requests(1); len(asked) != 1 {
		t.Errorf("the page asked for %q, want one page", asked)
	}
}

// Enter, a way out of the field and the release of the pointer do not wait.
func TestIntegration_ServeNoWait(t *testing.T) {
	srv := startWideServer(t, "sidebar")
	press := func(keys ...string) func(context.Context, *testing.T) {
		return func(ctx context.Context, t *testing.T) {
			for _, key := range keys {
				pressKey(ctx, t, key)
			}
		}
	}
	for _, tt := range []struct {
		name, control string
		do            func(context.Context, *testing.T)
		address       string // "" when the page waits
	}{
		{"key in a number", "COUNT", press(kb.ArrowUp), ""},
		{"key and Enter in a number", "COUNT", press(kb.ArrowUp, kb.Enter), "/start?COUNT=4"},
		{"key and Tab in a number", "COUNT", press(kb.ArrowUp, kb.ArrowUp, kb.Tab), "/start?COUNT=5"},
		{"number and Enter", "COUNT", press("7", kb.Enter), "/start?COUNT=37"},
		{"number and Tab", "COUNT", press("7", kb.Tab), "/start?COUNT=37"},
		{"key on a slider", "CITY", press(kb.ArrowRight), ""},
		{"key and Enter on a slider", "CITY", press(kb.ArrowRight, kb.Enter), "/start?CITY=1&CITY_max=1000"},
		{"key and Tab on a slider", "CITY", press(kb.ArrowRight, kb.Tab), "/start?CITY=1&CITY_max=1000"},
		{"key in a date", "NOTE", press(kb.ArrowUp), ""},
		{"key and Enter in a date", "NOTE", press(kb.ArrowUp, kb.Enter), "/start?NOTE=2024-02-15"},
		{"date from the calendar", "NOTE", func(ctx context.Context, t *testing.T) {
			evalVoid(ctx, t, typeJS("NOTE", "2024-03-20")+sendJS("NOTE"))
		}, "/start?NOTE=2024-03-20"},
		{"slider that the pointer lets go", "CITY_max", func(ctx context.Context, t *testing.T) {
			box := evalJS[[]float64](ctx, t, `(b => [b.left, b.width, b.top + b.height / 2])(`+controlJS("CITY_max")+`.getBoundingClientRect())`)
			for _, step := range []struct {
				kind input.DispatchMouseEventType
				part float64
			}{{input.DispatchMouseEventTypeMousePressed, 1}, {input.DispatchMouseEventTypeMouseMoved, 0.7}, {input.DispatchMouseEventTypeMouseMoved, 0.5}, {input.DispatchMouseEventTypeMouseReleased, 0.5}} {
				if _, err := chromedp.Call(ctx, input.DispatchMouseEvent, input.DispatchMouseEventParams{
					Type: step.kind, X: box[0] + 12 + (box[1]-24)*step.part, Y: box[2], Button: input.MouseButtonLeft, Buttons: 1, ClickCount: 1,
				}); err != nil {
					t.Fatal(err)
				}
			}
		}, "/start?CITY=0&CITY_max=500"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv.set(func() { srv.asked = nil })
			ctx := openSidebar(t, srv.URL+"/start", 1300)
			// The wait for the next key never ends on its own.
			evalVoid(ctx, t, `window.setTimeout = (f => (fn, ms, ...rest) => ms === 400 ? 0 : f(fn, ms, ...rest))(window.setTimeout); `+controlJS(tt.control)+`.focus()`)
			tt.do(ctx, t)
			if tt.address != "" {
				waitSidebar(ctx, t, tt.address)
				return
			}
			time.Sleep(300 * time.Millisecond)
			if asked := srv.requests(0); len(asked) > 0 {
				t.Errorf("the page asked for %q before it was quiet", asked)
			}
		})
	}
}
