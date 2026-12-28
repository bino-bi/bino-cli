package render

import (
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/spec"
)

// sourceLines finds the YAML line of a component for the preview's
// click-to-source. It parses each manifest file once per render.
type sourceLines struct {
	nodes map[string][]*yaml.Node
}

func newSourceLines() *sourceLines {
	return &sourceLines{nodes: map[string][]*yaml.Node{}}
}

// docNode returns the root node of the 1-based position-th document in file.
func (s *sourceLines) docNode(file string, position int) *yaml.Node {
	if file == "" || position < 1 {
		return nil
	}
	nodes, ok := s.nodes[file]
	if !ok {
		content, err := os.ReadFile(file)
		if err == nil {
			// A parse error keeps the documents before it.
			nodes, _ = spec.ParseYAMLNodes(string(content)) //nolint:errcheck // partial result is enough
			nodes = spec.ManifestNodes(nodes)
		}
		s.nodes[file] = nodes
	}
	if position > len(nodes) {
		return nil
	}
	return nodes[position-1]
}

// docLine returns the 1-based start line of a document, 0 when unknown.
func (s *sourceLines) docLine(doc *config.Document) int {
	if n := s.docNode(doc.File, doc.Position); n != nil {
		return n.Line
	}
	return 0
}

// childLine returns the 1-based line of the inline child with kind and name
// inside doc, or the document start when the child is not found.
func (s *sourceLines) childLine(doc *config.Document, kind, name string) int {
	root := s.docNode(doc.File, doc.Position)
	if root == nil {
		return 0
	}
	if n := findInlineChild(mappingValue(root, "spec"), kind, name); n != nil {
		return n.Line
	}
	return root.Line
}

// findInlineChild finds the mapping with the given kind and metadata.name.
func findInlineChild(n *yaml.Node, kind, name string) *yaml.Node {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.MappingNode {
		if k := mappingValue(n, "kind"); k != nil && k.Value == kind {
			if nm := mappingValue(mappingValue(n, "metadata"), "name"); nm != nil && nm.Value == name {
				return n
			}
		}
	}
	for _, c := range n.Content {
		if found := findInlineChild(c, kind, name); found != nil {
			return found
		}
	}
	return nil
}

func mappingValue(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// withSourceDoc returns a render context whose inline children are looked up
// in doc. Returns rc unchanged outside the preview.
func (rc *renderCtx) withSourceDoc(doc config.Document) *renderCtx {
	if rc.srcLines == nil {
		return rc
	}
	c := *rc
	c.srcDoc = &doc
	return &c
}

// withRefSourceDoc switches the source document to the one a ref child names,
// so the children of a referenced container resolve in its own file.
func (rc *renderCtx) withRefSourceDoc(child layoutChild) *renderCtx {
	if rc.srcLines == nil || child.Ref == "" {
		return rc
	}
	doc, ok := rc.globalIndex[child.Kind+":"+child.Ref]
	if !ok {
		return rc
	}
	return rc.withSourceDoc(doc)
}

// sourceLocation returns the file and 1-based line a layout child is
// defined at, or "" and 0 when unknown (always outside the preview).
func (rc *renderCtx) sourceLocation(child layoutChild) (file string, line int) {
	if rc.srcLines == nil {
		return "", 0
	}
	if child.Ref != "" {
		doc, ok := rc.globalIndex[child.Kind+":"+child.Ref]
		if !ok {
			return "", 0
		}
		if line = rc.srcLines.docLine(&doc); line > 0 {
			return doc.File, line
		}
		return "", 0
	}
	if rc.srcDoc == nil || child.Metadata.Name == "" {
		return "", 0
	}
	if line = rc.srcLines.childLine(rc.srcDoc, child.Kind, child.Metadata.Name); line > 0 {
		return rc.srcDoc.File, line
	}
	return "", 0
}

// writeSourceLocationAttrs writes data-bino-source-file and
// data-bino-source-line for click-to-source in the preview.
func (rc *renderCtx) writeSourceLocationAttrs(b *strings.Builder, child layoutChild) {
	file, line := rc.sourceLocation(child)
	if line == 0 {
		return
	}
	writeAttr(b, "data-bino-source-file", file)
	writeAttr(b, "data-bino-source-line", strconv.Itoa(line))
}

// SourceLocator finds where a drawn component is defined, for callers that
// have only its kind and name. A normal render writes no source location into
// the HTML, so this looks it up in the manifests afterwards.
type SourceLocator struct {
	docs  []config.Document
	index map[string]*config.Document
	ctx   *spec.ConstraintContext
	lines *sourceLines
}

// NewSourceLocator returns a locator over the documents an artefact renders:
// those of the project that pass their constraints in ctx. A nil ctx keeps all.
func NewSourceLocator(docs []config.Document, ctx *spec.ConstraintContext) *SourceLocator {
	l := &SourceLocator{index: make(map[string]*config.Document, len(docs)), ctx: ctx, lines: newSourceLines()}
	for _, doc := range docs {
		if l.passes(doc.Constraints) {
			l.docs = append(l.docs, doc)
		}
	}
	for i := range l.docs {
		key := l.docs[i].Kind + ":" + l.docs[i].Name
		if _, dup := l.index[key]; !dup {
			l.index[key] = &l.docs[i]
		}
	}
	return l
}

func (l *SourceLocator) passes(constraints []*spec.Constraint) bool {
	if l.ctx == nil || len(constraints) == 0 {
		return true
	}
	ok, err := spec.EvaluateParsedConstraints(constraints, l.ctx)
	return err == nil && ok
}

// Locate returns the file and 1-based line of a component on a page, "" and 0
// when unknown. It follows the refs of the page, so an inline child of a card
// is found in the card that is on the page. Two different children with that
// kind and name on one page give no place, rather than a wrong one. A component
// without a name is only known to be on its page: the page document is
// returned. page may be empty.
func (l *SourceLocator) Locate(page, kind, name string) (file string, line int) {
	page, _, _ = strings.Cut(page, "#") // a page with params is named page#A=1
	pageDoc := l.index["LayoutPage:"+page]
	if name == "" {
		if pageDoc == nil {
			return "", 0
		}
		return pageDoc.File, l.lines.docLine(pageDoc)
	}
	w := sourceWalk{l: l, kind: kind, name: name, seen: map[*config.Document]bool{}, hits: map[sourcePlace]bool{}}
	if pageDoc != nil {
		w.doc(pageDoc)
	}
	if len(w.hits) == 0 {
		if doc, ok := l.index[kind+":"+name]; ok {
			w.hit(doc, l.lines.docLine(doc))
		}
	}
	if len(w.hits) == 0 && pageDoc == nil {
		for i := range l.docs {
			w.doc(&l.docs[i])
		}
	}
	if len(w.hits) != 1 {
		return "", 0
	}
	for at := range w.hits {
		file, line = at.file, at.line
	}
	return file, line
}

type sourcePlace struct {
	file string
	line int
}

// sourceWalk collects the places that define one component, from a document
// down through the refs of its children.
type sourceWalk struct {
	l          *SourceLocator
	kind, name string
	seen       map[*config.Document]bool
	hits       map[sourcePlace]bool
}

func (w *sourceWalk) hit(doc *config.Document, line int) {
	if line > 0 {
		w.hits[sourcePlace{doc.File, line}] = true
	}
}

func (w *sourceWalk) doc(doc *config.Document) {
	if w.seen[doc] {
		return
	}
	w.seen[doc] = true
	w.node(doc, mappingValue(w.l.lines.docNode(doc.File, doc.Position), "spec"))
}

func (w *sourceWalk) node(doc *config.Document, n *yaml.Node) {
	if n == nil {
		return
	}
	if kind := mappingValue(n, "kind"); kind != nil {
		meta := mappingValue(n, "metadata")
		if !w.keeps(mappingValue(meta, "constraints")) {
			return
		}
		if ref := mappingValue(n, "ref"); ref != nil {
			if target, ok := w.l.index[kind.Value+":"+ref.Value]; ok {
				if kind.Value == w.kind && ref.Value == w.name {
					w.hit(target, w.l.lines.docLine(target))
				}
				w.doc(target)
			}
		} else if name := mappingValue(meta, "name"); name != nil && kind.Value == w.kind && name.Value == w.name {
			w.hit(doc, n.Line)
		}
	}
	for _, c := range n.Content {
		w.node(doc, c)
	}
}

// keeps evaluates the constraints of an inline child as the render does.
func (w *sourceWalk) keeps(n *yaml.Node) bool {
	var raw []any
	if n == nil || n.Decode(&raw) != nil {
		return true
	}
	parsed, err := spec.ParseMixedConstraints(raw)
	return err != nil || w.l.passes(parsed)
}
