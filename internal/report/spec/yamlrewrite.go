package spec

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// rewriteDocument applies mutate to the root mapping of the 1-based document
// position and writes back only that document's byte range. Every other
// document, every "---" line, and the blank lines around the edited document
// stay byte-identical; the edited document keeps its indentation width and
// line endings. Shapes the range splitter does not handle fall back to
// re-encoding the whole file.
func rewriteDocument(content string, position int, mutate func(root *yaml.Node) error) (full, edited string, err error) {
	docs, err := decodeDocuments(content)
	if err != nil {
		return "", "", err
	}
	root, err := documentRoot(docs, position)
	if err != nil {
		return "", "", err
	}

	if r, ok := documentRange(content, position, len(docs)); ok {
		body := content[r.start:r.end]
		a, b := coreBounds(body)
		core := body[a:b]
		lf := strings.ReplaceAll(core, "\r\n", "\n")
		// Decoding the range alone keeps comments in their own document: on a
		// whole stream yaml.v3 attaches comments across "---" lines.
		segDocs, decErr := decodeDocuments(lf)
		if decErr == nil {
			if segRoot, rootErr := documentRoot(segDocs, 1); rootErr == nil && len(segDocs) == 1 {
				if err := mutate(segRoot); err != nil {
					return "", "", err
				}
				edited, err = encodeDocuments(segDocs, detectIndent(lf))
				if err != nil {
					return "", "", err
				}
				out := edited
				if !strings.HasSuffix(core, "\n") {
					out = strings.TrimSuffix(out, "\n")
				}
				if strings.Contains(core, "\r\n") {
					out = strings.ReplaceAll(out, "\n", "\r\n")
				}
				full = content[:r.start] + body[:a] + out + body[b:] + content[r.end:]
				return full, edited, nil
			}
		}
	}

	if err := mutate(root); err != nil {
		return "", "", err
	}
	full, err = encodeDocuments(docs, 2)
	if err != nil {
		return "", "", err
	}
	edited, err = encodeDocuments(docs[position-1:position], 2)
	if err != nil {
		return "", "", err
	}
	return full, edited, nil
}

// byteRange is a [start, end) byte range of content.
type byteRange struct{ start, end int }

// documentRange returns the byte range of the 1-based document position,
// excluding its "---" lines. ok is false when the file uses a shape the line
// splitter does not handle (content after "---", "..." end markers,
// directives) or when its document count disagrees with yaml.v3's (count).
func documentRange(content string, position, count int) (byteRange, bool) {
	var ranges []byteRange
	start := 0
	for off := 0; off < len(content); {
		next := len(content)
		if nl := strings.IndexByte(content[off:], '\n'); nl >= 0 {
			next = off + nl + 1
		}
		line := strings.TrimRight(content[off:next], "\r\n")
		switch {
		case isMarker(line, "---"):
			if rest := strings.TrimSpace(line[3:]); rest != "" && !strings.HasPrefix(rest, "#") {
				return byteRange{}, false
			}
			ranges = append(ranges, byteRange{start, off})
			start = next
		case isMarker(line, "..."), strings.HasPrefix(line, "%"):
			return byteRange{}, false
		}
		off = next
	}
	ranges = append(ranges, byteRange{start, len(content)})

	// Text before the first "---" is a document only if it has content; every
	// "---" starts one, even an empty one.
	first, err := decodeDocuments(content[ranges[0].start:ranges[0].end])
	if err != nil {
		return byteRange{}, false
	}
	if len(first) == 0 {
		ranges = ranges[1:]
	}
	if len(ranges) != count || position < 1 || position > count {
		return byteRange{}, false
	}
	return ranges[position-1], true
}

// isMarker reports whether line starts with the document marker m at column 0.
func isMarker(line, m string) bool {
	if !strings.HasPrefix(line, m) {
		return false
	}
	return len(line) == len(m) || line[len(m)] == ' ' || line[len(m)] == '\t'
}

// coreBounds returns the offsets of body without its leading and trailing
// whitespace-only lines. The trailing bound includes the line break of the
// last non-blank line.
func coreBounds(body string) (a, b int) {
	for a < len(body) {
		nl := strings.IndexByte(body[a:], '\n')
		if nl < 0 || strings.TrimSpace(body[a:a+nl]) != "" {
			break
		}
		a += nl + 1
	}
	b = len(strings.TrimRight(body, " \t\r\n"))
	if b < a {
		return a, a
	}
	if nl := strings.IndexByte(body[b:], '\n'); nl >= 0 {
		return a, b + nl + 1
	}
	return a, len(body)
}

// detectIndent returns the smallest indentation of a content line, which is
// the nesting width the document was written with. yaml.v3 accepts 2 to 9;
// anything else falls back to 2.
func detectIndent(doc string) int {
	indent := 0
	for _, line := range strings.Split(doc, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		n := len(line) - len(trimmed)
		if n == 0 || strings.TrimSpace(trimmed) == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if indent == 0 || n < indent {
			indent = n
		}
	}
	if indent < 2 || indent > 9 {
		return 2
	}
	return indent
}

// FindYAMLDocuments returns the 1-based positions of the documents with a kind
// and metadata.name. A position from the loader does not fit here: the loader
// does not count an empty document or one with only comments.
func FindYAMLDocuments(content, kind, name string) ([]int, error) {
	docs, err := decodeDocuments(content)
	if err != nil {
		return nil, err
	}
	var at []int
	for i, doc := range docs {
		var d struct {
			Kind     string `yaml:"kind"`
			Metadata struct {
				Name string `yaml:"name"`
			} `yaml:"metadata"`
		}
		// a document of another shape is not the one
		if doc.Decode(&d) == nil && d.Kind == kind && d.Metadata.Name == name {
			at = append(at, i+1)
		}
	}
	return at, nil
}

// YAMLDocumentValue decodes the value at a dotted path of the 1-based document
// position as it is written, before any ${VAR} is filled in. nil when it is absent.
func YAMLDocumentValue(content string, position int, path string) (any, error) {
	docs, err := decodeDocuments(content)
	if err != nil {
		return nil, err
	}
	root, err := documentRoot(docs, position)
	if err != nil {
		return nil, err
	}
	node, err := descendPath(root, path)
	if err != nil {
		return nil, nil //nolint:nilerr // the path is not there
	}
	var v any
	if err := node.Decode(&v); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return v, nil
}

// RemoveYAMLDocument cuts the 1-based document position out of content, with
// its own "---" line. Every other byte stays, but for the "---" line that the
// first document would then start with. ok is false for a file shape the line
// splitter does not handle.
func RemoveYAMLDocument(content string, position int) (rest string, ok bool) {
	docs, err := decodeDocuments(content)
	if err != nil {
		return "", false
	}
	r, ok := documentRange(content, position, len(docs))
	if !ok {
		return "", false
	}
	if position > 1 {
		previous, ok := documentRange(content, position-1, len(docs))
		if !ok {
			return "", false
		}
		return content[:previous.end] + content[r.end:], true
	}
	// what stands before the own marker stays
	marker := strings.LastIndexByte(strings.TrimRight(content[:r.start], "\r\n"), '\n') + 1
	rest = content[:marker] + content[r.end:]
	if strings.TrimSpace(rest) == "" {
		return "", true
	}
	if r.start == 0 {
		line, after, _ := strings.Cut(rest, "\n")
		if strings.TrimRight(line, " \t\r") == "---" {
			rest = after
		}
	}
	return rest, true
}
