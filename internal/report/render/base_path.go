package render

import (
	"regexp"
	"strings"
)

// AddBasePath puts basePath in front of addr when addr is a path on the
// server. An address that has it already stays as it is.
func AddBasePath(basePath, addr string) string {
	if !strings.HasPrefix(addr, "/") || strings.HasPrefix(addr, "//") {
		return addr
	}
	if rest, ok := strings.CutPrefix(addr, basePath); ok && (rest == "" || strings.ContainsRune("/?#", rune(rest[0]))) {
		return addr
	}
	return basePath + addr
}

var (
	htmlTagRe = regexp.MustCompile(`<[a-zA-Z](?:[^<>"']|"[^"]*"|'[^']*')*>`)
	// A candidate is an address with a size. An address can have a comma inside, as in a data URI.
	srcsetRe   = regexp.MustCompile(`([^\s,](?:\S*[^\s,])?)(\s+[^\s,]+)?`)
	htmlAttrRe = regexp.MustCompile(`([^\s"'>/=]+)(\s*=\s*)("[^"]*"|'[^']*'|[^\s"'>]+)`)
)

// AddBasePathToHTML does the same for every href, src and srcset in markup. It only
// adds text: a parser would write the quotes in a ${...} in another way.
func AddBasePathToHTML(basePath, markup string) string {
	if basePath == "" {
		return markup
	}
	return htmlTagRe.ReplaceAllStringFunc(markup, func(tag string) string {
		return htmlAttrRe.ReplaceAllStringFunc(tag, func(attr string) string {
			m := htmlAttrRe.FindStringSubmatch(attr)
			addr := strings.Trim(m[3], `"'`)
			switch strings.ToLower(m[1]) {
			case "href", "src":
				return strings.Replace(attr, addr, AddBasePath(basePath, addr), 1)
			case "srcset":
				return strings.Replace(attr, addr, srcsetRe.ReplaceAllStringFunc(addr, func(candidate string) string {
					m := srcsetRe.FindStringSubmatch(candidate)
					return AddBasePath(basePath, m[1]) + m[2]
				}), 1)
			}
			return attr
		})
	})
}
