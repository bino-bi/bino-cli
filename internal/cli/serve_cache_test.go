package cli

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/report/render"
)

// serveGate stops each render that runs the DataSet "gated" until the test
// opens the gate or the visitor leaves.
type serveGate struct {
	entered chan struct{} // one token for each render that arrives
	open    chan struct{}
}

func newServeGate() *serveGate {
	return &serveGate{entered: make(chan struct{}, 100), open: make(chan struct{})}
}

func (g *serveGate) hook(ctx context.Context, datasets []pipeline.DatasetPayload) error {
	if slices.ContainsFunc(datasets, func(d pipeline.DatasetPayload) bool { return d.Name == "gated" }) {
		g.entered <- struct{}{}
		select {
		case <-g.open:
		case <-ctx.Done():
		}
	}
	return nil
}

// serveVisit is a request that runs next to others.
type serveVisit struct {
	context.Context
	leave   context.CancelFunc
	waiting chan struct{} // closed when the request waits for its turn or starts to render
	once    sync.Once
	done    chan struct{}
	body    string
	err     error
}

func (v *serveVisit) Done() <-chan struct{} {
	v.once.Do(func() { close(v.waiting) })
	return v.Context.Done()
}

// visit starts a request, which ends with the test at the latest.
func (s *serveTestServer) visit(t *testing.T, path string, query url.Values) *serveVisit {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	v := &serveVisit{Context: ctx, leave: cancel, waiting: make(chan struct{}), done: make(chan struct{})}
	s.visits.Go(func() {
		defer close(v.done)
		body, _, err := s.routes[path](httpserver.WithRequestInfo(v, httpserver.RequestInfo{Path: path, RawQuery: query.Encode(), Query: query}))
		v.body, v.err = string(body), err
	})
	t.Cleanup(cancel)
	return v
}

// wait fails the test when c does not close, which is only the case for a
// request that hangs.
func wait(t *testing.T, c <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(10 * time.Second):
		t.Fatal("timeout: " + what)
	}
}

func (v *serveVisit) answer(t *testing.T) string {
	t.Helper()
	wait(t, v.done, "a request has no answer")
	if v.err != nil {
		t.Fatalf("request: %v", v.err)
	}
	return v.body
}

// writeServeGateProject has a route /gated that a serveGate stops, a route /
// with a select from a DataSet and a route /ask with a required parameter.
func writeServeGateProject(t *testing.T) string {
	t.Helper()
	return writeServeRoutes(t, `    /: {layoutPages: [main], queryParams: [{name: AREA, type: select, optional: true, options: {dataset: areas, valueColumn: region}}, {name: N, type: number, default: "1"}, {name: MIN, default: "0"}]}
    /gated: {layoutPages: [gated], queryParams: [{name: VISIT, default: "0"}]}
    /ask: {layoutPages: [main], queryParams: [{name: NAME}]}
`, serveValueText("shown")+
		serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./raw.csv")+
		serveValueDoc("DataSet", "areas", "  query: SELECT region FROM raw WHERE ${N} > ${MIN}")+
		serveValueDoc("DataSet", "gated", "  query: SELECT * FROM sales")+
		serveValueDoc("LayoutPage", "gated", "  children:\n    - {kind: Table, spec: {dataset: gated}}\n    - {kind: Text, spec: {value: \"visit ${VISIT}\"}}"))
}

func writeServeCSV(t *testing.T, workdir, region string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(workdir, "raw.csv"), []byte("region,amount\n"+region+",1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newServeGateServer serves workdir with a gate. Pages stay in the cache for
// ttl.
func newServeGateServer(t *testing.T, workdir string, ttl time.Duration) (*serveTestServer, *serveGate) {
	t.Helper()
	gate := newServeGate()
	server := newServeTestServer(t, workdir, func(cfg *serveRouteConfig) {
		cfg.PostDatasetHook = gate.hook
		cfg.CacheTTL = ttl
	})
	t.Cleanup(server.visits.Wait) // before the session closes
	return server, gate
}

// TestServeRoutes_CachedAnswersDoNotWait asks for cached pages while another
// page renders. Their selects come from a DataSet. A parameter form without
// such a select never needs its turn.
func TestServeRoutes_CachedAnswersDoNotWait(t *testing.T) {
	workdir := writeServeGateProject(t)
	writeServeCSV(t, workdir, "Berlin")
	server, gate := newServeGateServer(t, workdir, time.Hour)
	cached := []struct {
		path  string
		query url.Values
		want  string
	}{
		{"/", nil, `"value":"Berlin"`},
		{"/", url.Values{"N": {"abc"}}, `"value":"Berlin"`},   // the parameter form
		{"/", url.Values{"MIN": {"abc"}}, `"value":"Berlin"`}, // refused by the query
	}
	for _, c := range cached {
		server.body(t, c.path, c.query)
	}

	slow := server.visit(t, "/gated", nil)
	wait(t, gate.entered, "the page does not render")
	for _, c := range append(cached, struct {
		path  string
		query url.Values
		want  string
	}{"/ask", nil, `"missingParams":["NAME"]`}) {
		if got := server.visit(t, c.path, c.query).answer(t); !strings.Contains(got, c.want) {
			t.Errorf("%s %v: missing %s", c.path, c.query, c.want)
		}
	}
	select {
	case <-slow.done:
		t.Error("the slow page did not wait for the gate")
	default:
	}
	close(gate.open)
	slow.answer(t)
}

// TestServeRoutes_OneRenderForManyVisitors sends 20 requests for one page.
func TestServeRoutes_OneRenderForManyVisitors(t *testing.T) {
	server, gate := newServeGateServer(t, writeServeGateProject(t), time.Hour)
	first := server.visit(t, "/gated", nil)
	wait(t, gate.entered, "the page does not render")
	others := make([]*serveVisit, 19)
	for i := range others {
		others[i] = server.visit(t, "/gated", nil)
		wait(t, others[i].waiting, "a request does not wait")
	}
	close(gate.open)
	want := first.answer(t)
	for _, v := range others {
		if v.answer(t) != want {
			t.Error("the visitors have different pages")
		}
	}
	if more := len(gate.entered); more != 0 {
		t.Errorf("%d more renders, want one for all", more)
	}
}

// TestServeRoutes_VisitorLeavesWhileWaiting has a visitor who leaves while
// another page renders. Nothing renders for the visitor, and the next one gets
// a page.
func TestServeRoutes_VisitorLeavesWhileWaiting(t *testing.T) {
	server, gate := newServeGateServer(t, writeServeGateProject(t), time.Hour)
	slow := server.visit(t, "/gated", nil)
	wait(t, gate.entered, "the page does not render")
	gone := server.visit(t, "/gated", url.Values{"VISIT": {"1"}})
	wait(t, gone.waiting, "the request does not wait")
	next := server.visit(t, "/gated", url.Values{"VISIT": {"2"}})
	wait(t, next.waiting, "the request does not wait")

	gone.leave()
	wait(t, gone.done, "the request of a gone visitor still waits")
	if !errors.Is(gone.err, context.Canceled) {
		t.Errorf("error = %v, want canceled", gone.err)
	}
	close(gate.open)
	slow.answer(t)
	if got, err := decodeServeContext(next.answer(t)); err != nil || !strings.Contains(got, "visit 2") {
		t.Errorf("the next visitor has the wrong page (%v):\n%s", err, got)
	}
	if more := len(gate.entered); more != 1 {
		t.Errorf("%d more renders, want one for the visitor who stayed", more)
	}
}

// TestServeRoutes_FirstVisitorLeaves cancels the render that a second visitor
// of the same page waits for. The second one renders the whole page.
func TestServeRoutes_FirstVisitorLeaves(t *testing.T) {
	server, gate := newServeGateServer(t, writeServeGateProject(t), time.Hour)
	first := server.visit(t, "/gated", nil)
	wait(t, gate.entered, "the page does not render")
	second := server.visit(t, "/gated", nil)
	wait(t, second.waiting, "the request does not wait")

	first.leave()
	wait(t, first.done, "the canceled render does not end")
	if first.err == nil {
		t.Error("the canceled render has no error")
	}
	wait(t, gate.entered, "the second visitor does not render")
	close(gate.open)
	if got, err := decodeServeContext(second.answer(t)); err != nil || !strings.Contains(got, "<bn-dataset") || !strings.Contains(got, "visit 0") {
		t.Errorf("the second visitor has gaps in the page (%v):\n%s", err, got)
	}
}

// TestServeRoutes_WaitingRequestGetsStoredPage has a visitor who waits for a
// page behind another one. When the page is there, the visitor gets it at once.
func TestServeRoutes_WaitingRequestGetsStoredPage(t *testing.T) {
	server, gate := newServeGateServer(t, writeServeGateProject(t), time.Hour)
	first := server.visit(t, "/gated", nil)
	wait(t, gate.entered, "the page does not render")
	other := server.visit(t, "/gated", url.Values{"VISIT": {"1"}})
	wait(t, other.waiting, "the request does not wait")
	second := server.visit(t, "/gated", nil)
	wait(t, second.waiting, "the request does not wait")

	gate.open <- struct{}{}
	want := first.answer(t)
	wait(t, gate.entered, "the other page does not render")
	if second.answer(t) != want {
		t.Error("the visitors have different pages")
	}
	select {
	case <-other.done:
		t.Error("the other page did not wait for the gate")
	default:
	}
	close(gate.open)
	other.answer(t)
}

// TestServeRoutes_RendersInOrder asks for different pages. The visitor who came
// first gets the next render.
func TestServeRoutes_RendersInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server, gate := newServeGateServer(t, writeServeGateProject(t), time.Hour)
		visits := make([]*serveVisit, 6)
		for i := range visits {
			visits[i] = server.visit(t, "/gated", url.Values{"VISIT": {strconv.Itoa(i)}})
			synctest.Wait()
		}
		for i, v := range visits {
			gate.open <- struct{}{}
			if got, err := decodeServeContext(v.answer(t)); err != nil || !strings.Contains(got, "visit "+strconv.Itoa(i)) {
				t.Errorf("visitor %d has the wrong page (%v):\n%s", i, err, got)
			}
		}
	})
}

// TestServeRoutes_TooOldForWaitingRequest has a request that comes when the
// data of a running render is already too old for it.
func TestServeRoutes_TooOldForWaitingRequest(t *testing.T) {
	const ttl = 20 * time.Millisecond
	server, gate := newServeGateServer(t, writeServeGateProject(t), ttl)
	first := server.visit(t, "/gated", nil)
	wait(t, gate.entered, "the page does not render")
	time.Sleep(ttl) // the page is as old as that, or older
	second := server.visit(t, "/gated", nil)
	wait(t, second.waiting, "the request does not wait")
	close(gate.open)
	first.answer(t)
	second.answer(t)
	if more := len(gate.entered); more != 1 {
		t.Errorf("%d more renders, want one", more)
	}
}

// TestServeRoutes_CacheTTL changes the file behind a page and its select. The
// next request shows it when the page is older than the ttl. In url mode the
// data of the page before can still be read.
func TestServeRoutes_CacheTTL(t *testing.T) {
	for _, tt := range []struct {
		name string
		ttl  time.Duration
		want string // after the change
	}{
		{"not too old", time.Hour, "Berlin"},
		{"too old", 50 * time.Millisecond, "Paris"},
		{"no reuse", 0, "Paris"},
	} {
		for _, mode := range []string{render.DataModeInline, render.DataModeURL} {
			t.Run(tt.name+" "+mode, func(t *testing.T) {
				const params = `queryParams: [{name: AREA, type: select, optional: true, options: {dataset: areas, valueColumn: region}}, {name: N, type: number, default: "1"}]`
				workdir := writeServeRoutes(t, "    /: {artefact: report, "+params+"}\n    /pages: {layoutPages: [main], "+params+"}\n",
					serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./raw.csv")+serveValueDoc("DataSet", "rows", "  query: SELECT * FROM raw")+
						serveValueDoc("DataSet", "areas", "  query: SELECT region FROM raw")+serveValueDoc("LayoutPage", "main", "  children:\n"+rowsTable+boundTable))
				writeServeCSV(t, workdir, "Berlin")
				web := startServeTestServer(t)
				server := newServeTestServer(t, workdir, func(cfg *serveRouteConfig) {
					cfg.CacheTTL = tt.ttl
					cfg.Server = web
					cfg.PluginOptions = applyServeDataMode(nil, mode)
				})
				// rows returns the rows of a page, and the addresses it loads them from.
				rows := func(path string) (data string, addresses []string) {
					body := server.body(t, path, nil)
					if mode == render.DataModeInline {
						_, page := server.get(t, path, nil)
						return page, nil
					}
					contextHTML, err := decodeServeContext(body)
					if err != nil {
						t.Fatal(err)
					}
					addresses = serveDataURLRe.FindAllString(contextHTML, -1)
					if len(addresses) == 0 {
						t.Fatalf("route %s has no data address", path)
					}
					for _, address := range addresses {
						status, _, answer := getServeData(t, web, address)
						if status != http.StatusOK {
							t.Errorf("route %s: GET %s = %d", path, address, status)
						}
						data += answer
					}
					return data, addresses
				}
				check := func(path, got, want string) {
					t.Helper()
					other := map[string]string{"Berlin": "Paris", "Paris": "Berlin"}[want]
					if !strings.Contains(got, want) || strings.Contains(got, other) {
						t.Errorf("route %s: want %s only:\n%s", path, want, got)
					}
				}

				before := map[string][]string{}
				for _, path := range serveValueRoutes {
					data, addresses := rows(path)
					check(path, data, "Berlin")
					before[path] = addresses
					check(path+" form", server.body(t, path, url.Values{"N": {"abc"}}), "Berlin")
				}
				writeServeCSV(t, workdir, "Paris")
				if tt.ttl < time.Second {
					time.Sleep(tt.ttl)
				}
				for _, path := range serveValueRoutes {
					data, _ := rows(path)
					check(path, data, tt.want)
					for _, query := range []url.Values{nil, {"N": {"abc"}}} {
						check(path+" options", server.body(t, path, query), tt.want)
					}
					for _, address := range before[path] {
						if status, _, answer := getServeData(t, web, address); status != http.StatusOK || !strings.Contains(answer, "Berlin") {
							t.Errorf("route %s: the data of the page before: %d %s", path, status, answer)
						}
					}
				}
			})
		}
	}
}

// TestServeRoutes_ReadAt has the time when the data of the page was read. A page
// from the cache keeps its time. The parameter form has none.
func TestServeRoutes_ReadAt(t *testing.T) {
	readAtRe := regexp.MustCompile(`"readAt":"([^"]*)"`)
	for ttl, reused := range map[time.Duration]bool{time.Hour: true, 0: false} {
		server, _ := newServeGateServer(t, writeServeGateProject(t), ttl)
		readAt := func() time.Time {
			m := readAtRe.FindStringSubmatch(server.body(t, "/", nil))
			if m == nil {
				t.Fatal("the page has no readAt")
			}
			at, err := time.Parse("2006-01-02T15:04:05.999Z", m[1])
			if err != nil {
				t.Fatal(err)
			}
			return at
		}
		start := time.Now().Truncate(time.Millisecond)
		first := readAt()
		if first.Before(start) || first.After(time.Now()) {
			t.Errorf("ttl %s: the data was read at %s, the request came at %s", ttl, first, start)
		}
		time.Sleep(5 * time.Millisecond)
		if second := readAt(); second.Equal(first) != reused {
			t.Errorf("ttl %s: read at %s, the page before at %s", ttl, second, first)
		}
		if form := server.body(t, "/ask", nil); readAtRe.MatchString(form) {
			t.Errorf("ttl %s: the parameter form has a readAt", ttl)
		}
	}
}

// TestServeRoutes_FailedOptionsAreReadAgain has a select whose file comes
// later. The page is kept, and only the options are read again.
func TestServeRoutes_FailedOptionsAreReadAgain(t *testing.T) {
	workdir := writeServeRoutes(t, "    /: {layoutPages: [gated], queryParams: [{name: AREA, type: select, optional: true, options: {dataset: areas, valueColumn: region}}]}\n",
		serveValueDoc("DataSource", "raw", "  type: csv\n  path: ./raw.csv")+serveValueDoc("DataSet", "areas", "  query: SELECT region FROM raw")+
			serveValueDoc("DataSet", "gated", "  query: SELECT * FROM sales")+serveValueDoc("LayoutPage", "gated", "  children:\n    - {kind: Table, spec: {dataset: gated}}"))
	server, gate := newServeGateServer(t, workdir, time.Hour)
	close(gate.open)
	for range 2 {
		if got := server.body(t, "/", nil); !strings.Contains(got, `"optionsFailed":true`) {
			t.Error("without the file: want failed options")
		}
	}
	writeServeCSV(t, workdir, "Berlin")
	first := server.body(t, "/", nil)
	if !strings.Contains(first, `"value":"Berlin"`) || strings.Contains(first, `"optionsFailed":true`) {
		t.Error("with the file: missing the option")
	}
	if err := os.Remove(filepath.Join(workdir, "raw.csv")); err != nil {
		t.Fatal(err)
	}
	if got := server.body(t, "/", nil); got != first {
		t.Error("the options that worked are not kept")
	}
	if n := len(gate.entered); n != 1 {
		t.Errorf("%d renders, want one", n)
	}
}

// TestServeRoutes_FormOptionsPerValues has a select whose DataSet uses the
// value of another parameter. Each value and each route keeps its own options.
func TestServeRoutes_FormOptionsPerValues(t *testing.T) {
	unsetServeValueEnv(t)
	params := func(def string) string {
		return `queryParams: [{name: NOTE, default: "` + def + `"}, {name: AREA, type: select, optional: true, options: {dataset: areas, valueColumn: region}}, {name: N, type: number, default: "1"}]`
	}
	server := newServeTestServer(t, writeServeRoutes(t, "    /: {artefact: report, "+params("x")+"}\n    /b: {artefact: report, "+params("y")+"}\n",
		serveValueText("shown")+serveValueDoc("DataSet", "areas", "  query: SELECT 'area-' || '${NOTE}' AS region")))
	for range 2 { // the second time from the cache
		for _, tt := range []struct {
			path, note, want string
		}{{"/", "", "area-x"}, {"/", "EU", "area-EU"}, {"/", "US", "area-US"}, {"/b", "", "area-y"}, {"/b", "EU", "area-EU"}} {
			query := url.Values{"N": {"abc"}}
			if tt.note != "" {
				query.Set("NOTE", tt.note)
			}
			got := server.body(t, tt.path, query)
			if !strings.Contains(got, `"value":"`+tt.want+`"`) || strings.Count(got, `"value":"area-`) != 1 {
				t.Errorf("route %s, NOTE=%q: want the option %s only", tt.path, tt.note, tt.want)
			}
		}
	}
}

// TestServeRenderCache_Age has requests that come before and after a page gets
// too old. The time that a request waits for its turn does not count.
func TestServeRenderCache_Age(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cache := newServeRenderCache(time.Minute)
		readAt := time.Now()
		time.Sleep(10 * time.Second)
		together := time.Now() // comes while the page renders
		time.Sleep(10 * time.Minute)
		cache.Set("page", &serveRenderEntry{readAt: readAt})
		for _, tt := range []struct {
			name string
			came time.Time
			want bool
		}{
			{"waited for this render", together, true},
			{"as old as the ttl", readAt.Add(time.Minute), true},
			{"older than the ttl", readAt.Add(time.Minute + 1), false},
			{"now", time.Now(), false},
		} {
			if _, ok := cache.Get("page", tt.came); ok != tt.want {
				t.Errorf("%s: used = %v, want %v", tt.name, ok, tt.want)
			}
		}

		never := newServeRenderCache(0)
		never.Set("page", &serveRenderEntry{readAt: time.Now(), emitted: servePageData("a")})
		if _, ok := never.Get("page", time.Now()); ok {
			t.Error("ttl 0: the page is used again")
		}
	})
}

// servePageData is the data of a page with one DataSet of the given rows.
func servePageData(rows string) []render.EmittedData {
	return []render.EmittedData{{Kind: render.EmittedKindDataset, Name: "sales", Hash: rows, Body: []byte(rows)}}
}

// TestServeRenderCache_DataOutlivesPage reads the data of a page that a newer
// one replaced. It is there for some minutes after the page was last sent.
func TestServeRenderCache_DataOutlivesPage(t *testing.T) {
	for _, ttl := range []time.Duration{0, time.Second, time.Hour} {
		synctest.Test(t, func(t *testing.T) {
			cache := newServeRenderCache(ttl)
			has := func(rows string) bool {
				_, ok := cache.data(render.EmittedKindDataset, "sales", rows)
				return ok
			}
			cache.Set("page", &serveRenderEntry{readAt: time.Now(), emitted: servePageData("old")})
			time.Sleep(ttl)
			_, sentAgain := cache.Get("page", time.Now())
			if want := ttl > 0; sentAgain != want {
				t.Fatalf("ttl %s: sent again = %v, want %v", ttl, sentAgain, want)
			}
			cache.Set("page", &serveRenderEntry{readAt: time.Now(), emitted: servePageData("new")})
			time.Sleep(serveDataKeep)
			if !has("old") || !has("new") {
				t.Errorf("ttl %s: the data is gone after %s", ttl, serveDataKeep)
			}
			time.Sleep(time.Nanosecond)
			if has("old") {
				t.Errorf("ttl %s: the data of the replaced page stays longer than %s", ttl, serveDataKeep)
			}
			if want := ttl > serveDataKeep; has("new") != want { // the page can still be sent
				t.Errorf("ttl %s: data of the newest page there = %v, want %v", ttl, has("new"), want)
			}
			if want := len(cache.cache); cache.lru.Len() != want {
				t.Errorf("ttl %s: %d pages in memory, want %d", ttl, cache.lru.Len(), want)
			}
		})
	}
}

// TestServeRenderCache_Limit replaces one page again and again. A page with the
// same data takes no room, and one with other data counts for the limit.
func TestServeRenderCache_Limit(t *testing.T) {
	cache := newServeRenderCache(0)
	for range 3 {
		cache.Set("page", &serveRenderEntry{emitted: servePageData("same")})
	}
	if n := cache.lru.Len(); n != 1 {
		t.Errorf("%d pages with the same data, want 1", n)
	}
	for i := range maxServeRenderCacheEntries + 10 {
		cache.Set("page", &serveRenderEntry{emitted: servePageData(strings.Repeat("x", i))})
	}
	if n := cache.lru.Len(); n != maxServeRenderCacheEntries || len(cache.cache) != 1 {
		t.Errorf("%d pages and %d keys, want %d and 1", n, len(cache.cache), maxServeRenderCacheEntries)
	}
	cache.Set("form", &serveRenderEntry{})
	if len(cache.cache) != 1 {
		t.Error("ttl 0: a page without data is kept, but nobody asks for it")
	}
}

// TestResolveServeCacheTTL reads the flag and [serve.args] of bino.toml.
func TestResolveServeCacheTTL(t *testing.T) {
	for _, tt := range []struct {
		name string
		flag string
		toml any
		want time.Duration
		err  string
	}{
		{name: "default", want: 5 * time.Minute},
		{name: "flag", flag: "50ms", want: 50 * time.Millisecond},
		{name: "flag 0", flag: "0", want: 0},
		{name: "negative flag", flag: "-1s", err: "must not be negative"},
		{name: "bino.toml", toml: "1h", want: time.Hour},
		{name: "0 in bino.toml", toml: int64(0), want: 0},
		{name: "flag before bino.toml", flag: "10s", toml: "1h", want: 10 * time.Second},
		{name: "negative in bino.toml", toml: "-1s", err: "must not be negative"},
		{name: "no unit in bino.toml", toml: int64(30), err: "cache-ttl in bino.toml"},
		{name: "no duration in bino.toml", toml: "soon", err: "cache-ttl in bino.toml"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newServeCommand()
			if tt.flag != "" {
				if err := cmd.Flags().Set("cache-ttl", tt.flag); err != nil {
					t.Fatal(err)
				}
			}
			args := pathutil.CommandArgs{}
			if tt.toml != nil {
				args["cache-ttl"] = tt.toml
			}
			flag, err := cmd.Flags().GetDuration("cache-ttl")
			if err != nil {
				t.Fatal(err)
			}
			got, err := resolveServeCacheTTL(pathutil.NewArgResolver(cmd, args, logx.Nop().Infof), flag)
			if tt.err != "" {
				var configErr *exitError
				if !errors.As(err, &configErr) || configErr.kind != ErrorKindConfig || !strings.Contains(err.Error(), tt.err) {
					t.Errorf("error = %v, want a configuration error with %q", err, tt.err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("ttl = %s (%v), want %s", got, err, tt.want)
			}
		})
	}
}
