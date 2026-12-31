package serve

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// What a Text keeps, see sanitizeHtml of the template engine. The shell also
// takes tel links.
var (
	markupTags = map[string]bool{
		"br": true, "b": true, "i": true, "strong": true, "em": true, "span": true, "p": true, "div": true,
		"table": true, "tr": true, "td": true, "th": true, "thead": true, "tbody": true, "tfoot": true,
		"ul": true, "ol": true, "li": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
		"sub": true, "sup": true, "small": true, "hr": true, "a": true, "img": true,
		"code": true, "pre": true, "blockquote": true, "del": true,
	}
	markupAttrs = map[string]bool{
		"class": true, "style": true, "colspan": true, "rowspan": true, "href": true,
		"title": true, "src": true, "alt": true, "width": true, "height": true,
	}
	markupStyleRe = regexp.MustCompile(`(?i)^\s*text-align:\s*(left|center|right)\s*;?\s*$`)

	// The scheme as a browser reads it: it skips spaces and control characters at
	// the start, and tabs and line breaks everywhere.
	urlSchemeRe    = regexp.MustCompile(`^[\x00-\x20]*([a-zA-Z][a-zA-Z0-9+.-]*):`)
	urlSkippedText = strings.NewReplacer("\t", "", "\n", "", "\r", "")
)

// cleanMarkup keeps the elements and attributes above. Another element goes away
// with its content.
func cleanMarkup(markup string) (string, error) {
	nodes, err := html.ParseFragment(strings.NewReader(markup), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return "", err
	}
	root := &html.Node{Type: html.DocumentNode}
	for _, node := range nodes {
		root.AppendChild(node)
	}
	cleanChildren(root)
	var b strings.Builder
	if err := html.Render(&b, root); err != nil {
		return "", err
	}
	return b.String(), nil
}

func cleanChildren(parent *html.Node) {
	for _, node := range slices.Collect(parent.ChildNodes()) { // a removed node has no next one
		if node.Type == html.TextNode {
			continue
		}
		if node.Type != html.ElementNode || node.Namespace != "" || !markupTags[node.Data] {
			parent.RemoveChild(node)
			continue
		}
		node.Attr = slices.DeleteFunc(node.Attr, func(attr html.Attribute) bool { return !isMarkupAttr(attr) })
		cleanChildren(node)
	}
}

func isMarkupAttr(attr html.Attribute) bool {
	switch attr.Key {
	case "style":
		return markupStyleRe.MatchString(attr.Val)
	case "href", "src":
		m := urlSchemeRe.FindStringSubmatch(urlSkippedText.Replace(attr.Val))
		if m == nil {
			return true // a relative address
		}
		switch strings.ToLower(m[1]) {
		case "http", "https", "mailto", "tel":
			return true
		case "data":
			return attr.Key == "src"
		}
		return false
	}
	return markupAttrs[attr.Key]
}
