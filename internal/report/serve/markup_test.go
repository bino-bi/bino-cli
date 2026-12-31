package serve

import (
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

// The header and the footer keep the elements, attributes and addresses that
// docs/src/content/docs/reference/text.mdx names, and tel links.
func TestBuildShell_CleanMarkup(t *testing.T) {
	const svg = "data:image/svg+xml,%3Csvg xmlns=%22http://www.w3.org/2000/svg%22/%3E"
	for _, tt := range []struct{ name, text, want string }{
		// What stays.
		{"Markdown", "# A\n\n**b** _c_ ~~d~~ `e`\n\n> f\n\n---", "<h1>A</h1>\n<p><strong>b</strong> <em>c</em> <del>d</del> <code>e</code></p>\n<blockquote>\n<p>f</p>\n</blockquote>\n<hr/>"},
		{"lists", "- a\n\n1. b", "<ul>\n<li>a</li>\n</ul>\n<ol>\n<li>b</li>\n</ol>"},
		{"table", "|a|\n|-:|\n|b|", "<table>\n<thead>\n<tr>\n<th style=\"text-align:right\">a</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td style=\"text-align:right\">b</td>\n</tr>\n</tbody>\n</table>"},
		{"code block", "```sql\nSELECT '<b>'\n```", "<pre><code class=\"language-sql\">SELECT &#39;&lt;b&gt;&#39;\n</code></pre>"},
		{"HTML", `<div class="a" title="t">b<br><small>c</small><span>d</span>H<sub>2</sub>O<sup>3</sup></div>`, `<div class="a" title="t">b<br/><small>c</small><span>d</span>H<sub>2</sub>O<sup>3</sup></div>`},
		{"links", "[a](https://example.com/?b=1&c=2) [d](HTTP://example.com) [e](/f#g) [h](i) [j](mailto:k@example.com) [l](tel:+49123) <https://example.com>",
			`<p><a href="https://example.com/?b=1&amp;c=2">a</a> <a href="HTTP://example.com">d</a> <a href="/f#g">e</a> <a href="i">h</a> <a href="mailto:k@example.com">j</a> <a href="tel:+49123">l</a> <a href="https://example.com">https://example.com</a></p>`},
		{"relative address with a colon", `<a href="?at=10:30">a</a><a href="./b:c">b</a>`, `<p><a href="?at=10:30">a</a><a href="./b:c">b</a></p>`},
		{"images", `<img src="` + svg + `" alt="a" width="9" height="8"><img src="data:image/png;base64,AA=="><img src="/b.png"><img src="https://example.com/c.png">`,
			`<p><img src="` + svg + `" alt="a" width="9" height="8"/><img src="data:image/png;base64,AA=="/><img src="/b.png"/><img src="https://example.com/c.png"/></p>`},
		{"alignment", `<p style=" Text-Align: CENTER; ">a</p>`, `<p style=" Text-Align: CENTER; ">a</p>`},
		{"text that looks like HTML", "a &lt;script&gt; b < c", "<p>a &lt;script&gt; b &lt; c</p>"},

		// What goes.
		{"event handlers", "<b onclick=\"a()\" ONCLICK=\"a()\">b</b><img src=\"x\" onerror=\"a()\"><br\tonmouseover=a()>", `<p><b>b</b><img src="x"/><br/></p>`},
		{"other attributes", `<a id="a" name="b" target="_top" rel="c" download data-d href="/e">f</a><img src="/g" srcset="javascript:a()">`, `<p><a href="/e">f</a><img src="/g"/></p>`},
		{"elements with their content", "a<script>b</script><style>c</style><iframe src=\"/d\" srcdoc=\"<script>e</script>\">f</iframe><object data=\"g\">h</object><button>i</button>j", "<p>aj</p>"},
		{"SVG and MathML", `a<svg onload="b()"><a href="javascript:c()"><text>d</text></a><foreignObject><p>e</p></foreignObject></svg><math href="javascript:f()"><mi>g</mi></math>h`, "<p>ah</p>"},
		{"comments", "a<!-- <b>b</b> -->c", "<p>ac</p>"},
		{"an element that never ends", "a\n\n<textarea>b\n\n<script>c", "<p>a</p>\n"},
		{"elements in elements", "<scr<script>ipt>a()</script>b", "<p>&lt;scrb</p>"},
		{"styles", `<p style="background:url(//example.com)">a</p><p style="text-align:left;color:red">b</p><p style="position:fixed">c</p>`, "<p>a</p><p>b</p><p>c</p>"},
		{"link in Markdown", "[a](javascript:b()) [c](JaVaScRiPt:b()) [d](javascript&colon;b())", "<p><a>a</a> <a>c</a> <a>d</a></p>"},
		{"automatic link", "<javascript:a()>", "<p><a>javascript:a()</a></p>"},
		{"link in HTML", `<a href="javascript:a()">b</a><a href=" JAVASCRIPT:a()">c</a><a HREF='vbscript:a()'>d</a><a href="data:text/html,a">e</a><a href="blob:a">f</a><a href="file:///a">g</a>`, "<p><a>b</a><a>c</a><a>d</a><a>e</a><a>f</a><a>g</a></p>"},
		{"link with entities", `<a href="&#106;avascript:a()">b</a><a href="&#x6A;avascript&#58;a()">c</a><a href="java&Tab;script&colon;a()">d</a><a href="java&NewLine;script:a()">e</a><a href="&#1;javascript:a()">f</a>`, "<p><a>b</a><a>c</a><a>d</a><a>e</a><a>f</a></p>"},
		{"link with control characters", "<a href=\"\x01\x1f javascript:a()\">b</a><a href=\"java\tscript:a()\">c</a><a href=\"java\nscript\n:a()\">d</a>", "<p><a>b</a><a>c</a><a>d</a></p>"},
		{"image", `![a](javascript:b()) <img src="javascript:c()"><img src="j&#97;vascript:c()">`, `<p><img alt="a"/> <img/><img/></p>`},
	} {
		live := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Shell: config.ShellSpec{Header: tt.text, Footer: tt.text}}}
		if _, err := BuildShell(&live, nil); err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		if live.HeaderHTML != tt.want {
			t.Errorf("%s:\n got %s\nwant %s", tt.name, live.HeaderHTML, tt.want)
		}
		if live.FooterHTML != live.HeaderHTML {
			t.Errorf("%s: the footer is %s, and the header %s", tt.name, live.FooterHTML, live.HeaderHTML)
		}
	}
}

// A text that the parser does not take is an error, and not in the page as it is.
func TestBuildShell_MarkupError(t *testing.T) {
	live := config.LiveArtefact{Spec: config.LiveReportArtefactSpec{Shell: config.ShellSpec{Footer: strings.Repeat("<div>", 600)}}}
	live.Document.Name = "dash"
	if _, err := BuildShell(&live, nil); err == nil || !strings.HasPrefix(err.Error(), `LiveReportArtefact "dash": header or footer of the shell: `) || live.FooterHTML != "" {
		t.Errorf("error = %v, footer = %.40q", err, live.FooterHTML)
	}
}
