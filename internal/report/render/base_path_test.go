package render

import (
	"context"
	"encoding/json"
	"html"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
)

func TestAddBasePath(t *testing.T) {
	for _, tt := range []struct{ basePath, addr, want string }{
		{"/dash", "/regions?REGION=US#top", "/dash/regions?REGION=US#top"},
		{"/dash", "/", "/dash/"},
		{"/dash", "/dashboard", "/dash/dashboard"},
		{"/dash", "/dash", "/dash"},
		{"/dash", "/dash/", "/dash/"},
		{"/dash", "/dash?x=1", "/dash?x=1"},
		{"/dash", "/dash#top", "/dash#top"},
		{"/dash", "//example.com/x", "//example.com/x"},
		{"/dash", "https://example.com/x", "https://example.com/x"},
		{"/dash", "data:image/svg+xml,x", "data:image/svg+xml,x"},
		{"/dash", "regions", "regions"},
		{"/dash", "#top", "#top"},
		{"/dash", "", ""},
		{"", "/regions", "/regions"},
	} {
		if got := AddBasePath(tt.basePath, tt.addr); got != tt.want {
			t.Errorf("AddBasePath(%q, %q) = %q, want %q", tt.basePath, tt.addr, got, tt.want)
		}
	}
}

func TestAddBasePathToHTML(t *testing.T) {
	for _, tt := range []struct{ name, markup, want string }{
		{"href", `<p>See <a href="/regions">x</a></p>`, `<p>See <a href="/dash/regions">x</a></p>`},
		{"src in single quotes", `<img src='/assets/files/logo' alt='x' />`, `<img src='/dash/assets/files/logo' alt='x' />`},
		{"srcset", `<img srcset="/a.png, /b.png 2x,/c.png 640w">`, `<img srcset="/dash/a.png, /dash/b.png 2x,/dash/c.png 640w">`},
		{"srcset with other addresses", `<img srcset="data:image/png;base64,/AAA/ 1x, https://example.com/x,/y 2x, /dash 3x">`, `<img srcset="data:image/png;base64,/AAA/ 1x, https://example.com/x,/y 2x, /dash 3x">`},
		{"no quotes", `<a href=/regions>x</a>`, `<a href=/dash/regions>x</a>`},
		{"upper case and spaces", "<A class=x\n HREF = \"/regions\">x</A>", "<A class=x\n HREF = \"/dash/regions\">x</A>"},
		{"has it already", `<a href="/dash">x</a><a href='/dash/regions'>x</a>`, `<a href="/dash">x</a><a href='/dash/regions'>x</a>`},
		{"other host, relative and anchor", `<a href="//example.com/x">x</a><a href="next">x</a><a href="#x">x</a>`, `<a href="//example.com/x">x</a><a href="next">x</a><a href="#x">x</a>`},
		{"other attributes", `<p title="href=/x" data-href="/x" data="/x">x</p>`, `<p title="href=/x" data-href="/x" data="/x">x</p>`},
		{"text", `href="/regions" 1 < 2 src="/x" &lt;a href="/regions"&gt;`, `href="/regions" 1 < 2 src="/x" &lt;a href="/regions"&gt;`},
		{"> in an attribute", `<a title="a > b" href="/regions">x</a>`, `<a title="a > b" href="/dash/regions">x</a>`},
		{"template", `<a title="${data["a"]}" href="/regions?REGION=${data["rows"][0].region}">x</a>`, `<a title="${data["a"]}" href="/dash/regions?REGION=${data["rows"][0].region}">x</a>`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddBasePathToHTML("/dash", tt.markup); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
			if got := AddBasePathToHTML("", tt.markup); got != tt.markup {
				t.Errorf("without a base path got %s", got)
			}
		})
	}
}

type linkPluginRenderer struct{}

func (linkPluginRenderer) RenderComponent(context.Context, PluginRenderRequest) (string, []string, error) {
	return `<bn-gauge><a href="/regions">x</a><img src="/plugins/demo/a.svg"></bn-gauge>`, nil, nil
}

// Every address that a component can have gets the base path.
func TestGenerateFrameAndContext_BasePath(t *testing.T) {
	const link, md = `href="/regions"`, `[x](/regions)`
	page := func(spec string) string { return `{"spec":` + spec + `}` }
	child := func(kind, spec string) string {
		return page(`{"children":[{"kind":"` + kind + `","spec":` + spec + `}]}`)
	}
	for _, tt := range []struct{ name, raw, want string }{
		{"page title", page(`{"titleBusinessUnit":"` + md + `"}`), link},
		{"page message", page(`{"messageText":"` + md + `"}`), link},
		{"page message image", page(`{"messageImage":"/assets/files/logo"}`), `message-image='/assets/files/logo'`},
		{"card title", child("LayoutCard", `{"titleBusinessUnit":"`+md+`"}`), link},
		{"card title image", child("LayoutCard", `{"titleImage":"/assets/files/logo"}`), `title-image='/assets/files/logo'`},
		{"text", child("Text", `{"value":"`+md+`"}`), link},
		{"image", child("Image", `{"source":"/assets/files/logo"}`), `source='/assets/files/logo'`},
		{"name of an image", child("Image", `{"source":"logo"}`), `source='logo'`},
		{"plugin", child("Gauge", `{}`), `src="/plugins/demo/a.svg"`},
		{"plugin link", child("Gauge", `{}`), link},
		{"tree label", child("Tree", `{"nodes":[{"id":"a","kind":"Label","spec":{"value":"<a href=/regions>x</a>"}}]}`), `href=/regions>`},
		{"tree image", child("Tree", `{"nodes":[{"id":"a","kind":"Image","spec":{"source":"/assets/files/logo"}}]}`), `source='/assets/files/logo'`},
		{"grid text", child("Grid", `{"children":[{"row":"a","column":"b","kind":"Text","spec":{"value":"`+md+`"}}]}`), link},
		{"grid image", child("Grid", `{"children":[{"row":"a","column":"b","kind":"Image","spec":{"source":"/assets/files/logo"}}]}`), `source='/assets/files/logo'`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for basePath, want := range map[string]string{
				"":      tt.want,
				"/dash": strings.NewReplacer("=/", "=/dash/", `"/`, `"/dash/`, `'/`, `'/dash/`).Replace(tt.want),
			} {
				docs := []config.Document{{Kind: "LayoutPage", Name: "main", Raw: json.RawMessage(tt.raw)}}
				res, _, err := GenerateFrameAndContext(context.Background(), docs, nil, "en", "", "", ModeServe, nil, nil, "v1.0.0", nil,
					&PluginOptions{BasePath: basePath, ComponentRenderer: linkPluginRenderer{}}, "", "")
				if err != nil {
					t.Fatal(err)
				}
				if got := html.UnescapeString(string(res.ContextHTML)); !strings.Contains(got, want) {
					t.Errorf("base path %q: no %s in\n%s", basePath, want, got)
				}
			}
		})
	}
}

// The data address keeps a host that is set.
func TestGenerateFrameAndContext_BasePathOfData(t *testing.T) {
	docs := []config.Document{
		{Kind: "LayoutPage", Name: "main", Raw: json.RawMessage(`{"spec":{"children":[{"kind":"Table","spec":{"dataset":"$sales"}}]}}`)},
		{Kind: "DataSource", Name: "sales", Raw: json.RawMessage(`{"spec":{"type":"inline","content":[{"a":1}]}}`)},
	}
	for _, tt := range []struct{ base, want string }{
		{"", "src='/dash/__bino/data/datasource/sales?"},
		{"http://127.0.0.1:1", "src='http://127.0.0.1:1/__bino/data/datasource/sales?"},
	} {
		res, _, err := GenerateFrameAndContext(context.Background(), docs, nil, "en", "", "", ModeServe, nil, nil, "v1.0.0", nil,
			&PluginOptions{BasePath: "/dash", DataMode: DataModeURL, DataBaseURL: tt.base, CollectOptions: &datasource.CollectOptions{}}, "", "")
		if err != nil {
			t.Fatal(err)
		}
		if got := html.UnescapeString(string(res.ContextHTML)); !strings.Contains(got, tt.want) {
			t.Errorf("no %s in\n%s", tt.want, got)
		}
	}
}
