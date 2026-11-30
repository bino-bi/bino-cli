package registry

import (
	"bufio"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

// This file mirrors the server's check (registry
// internal/resources/svg.go) so a bad SVG fails before upload with its reason.

// MaxSVGSize caps an SVG resource, matching the server.
const MaxSVGSize = 5 << 20

const (
	nsSVG    = "http://www.w3.org/2000/svg"
	nsXHTML  = "http://www.w3.org/1999/xhtml"
	nsMathML = "http://www.w3.org/1998/Math/MathML"
)

// Elements that run script or embed foreign documents. Lower-cased local names.
var svgForbiddenElements = map[string]bool{
	"script":        true,
	"foreignobject": true,
	"iframe":        true,
	"embed":         true,
	"object":        true,
	"handler":       true,
	"listener":      true,
}

// Animation elements can rewrite an href to javascript: at runtime.
var svgAnimationElements = map[string]bool{
	"set":              true,
	"animate":          true,
	"animatetransform": true,
	"animatemotion":    true,
	"animatecolor":     true,
}

var (
	svgSafeDataImage = regexp.MustCompile(`^data:image/(png|jpeg|jpg|gif|webp)[;,]`)
	svgCSSURL        = regexp.MustCompile(`(?i)url\(\s*['"]?([^'")]*)`)
	// Control characters and whitespace browsers drop inside a URL scheme.
	svgSchemeNoise = regexp.MustCompile(`[\x00-\x20]+`)
)

// CSS functions and at-rules that can load a resource without url(...).
var svgCSSForbidden = []string{"@import", "image-set(", "image(", "src(", "element(", "cross-fade("}

// ValidateSVG parses the whole SVG and rejects anything that could run script
// or load external content when the file is opened directly. It rejects
// instead of sanitizing so the published bytes are exactly what was uploaded.
// The returned error wraps ErrUnsupportedType and names the reason.
func ValidateSVG(r io.Reader) error {
	if err := validateSVG(r); err != nil {
		return fmt.Errorf("%w: svg: %w", ErrUnsupportedType, err)
	}
	return nil
}

func validateSVG(r io.Reader) error {
	cr := &countingReader{r: io.LimitReader(r, MaxSVGSize+1)}
	br, err := skipBOM(cr)
	if err != nil {
		return err
	}
	dec := xml.NewDecoder(br)
	dec.Strict = true
	dec.CharsetReader = svgCharsetReader
	sawRoot := false
	// Browsers build the sheet from all text of <style>, with comments
	// dropped and CDATA kept, so the check runs on the joined text.
	var style *strings.Builder
	for {
		tok, err := dec.Token()
		if cr.n > MaxSVGSize {
			return fmt.Errorf("larger than %d bytes", MaxSVGSize)
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("not well-formed XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.ProcInst:
			if t.Target != "xml" {
				return fmt.Errorf("processing instruction <?%s?> not allowed", t.Target)
			}
		case xml.Directive:
			// An internal subset can declare entities or default attributes
			// (e.g. an onload) that Go's decoder never reports.
			if strings.Contains(string(t), "[") {
				return errors.New("DOCTYPE with internal subset (entities, ATTLIST) not allowed; re-export as plain SVG")
			}
		case xml.StartElement:
			if style != nil {
				return errors.New("elements inside <style> not allowed")
			}
			name := strings.ToLower(t.Name.Local)
			if !sawRoot {
				if name != "svg" || t.Name.Space != nsSVG {
					return fmt.Errorf("root element must be <svg> in the SVG namespace")
				}
				sawRoot = true
			}
			if t.Name.Space == nsXHTML || t.Name.Space == nsMathML {
				return fmt.Errorf("element <%s> from %s not allowed", t.Name.Local, t.Name.Space)
			}
			if svgForbiddenElements[name] {
				return fmt.Errorf("element <%s> not allowed", t.Name.Local)
			}
			for _, a := range t.Attr {
				if err := checkSVGAttr(name, a); err != nil {
					return err
				}
			}
			if name == "style" && t.Name.Space == nsSVG {
				style = &strings.Builder{}
			}
		case xml.EndElement:
			if style != nil {
				if err := checkSVGCSS(style.String()); err != nil {
					return fmt.Errorf("<style>: %w", err)
				}
				style = nil
			}
		case xml.CharData:
			if style != nil {
				style.Write(t)
			} else if !sawRoot && strings.TrimSpace(string(t)) != "" {
				return errors.New("text before the <svg> root element")
			}
		}
	}
	if !sawRoot {
		return errors.New("no <svg> root element")
	}
	return nil
}

func checkSVGAttr(elem string, a xml.Attr) error {
	name := strings.ToLower(a.Name.Local)
	if strings.HasPrefix(name, "on") {
		return fmt.Errorf("event handler attribute %q not allowed", a.Name.Local)
	}
	if svgAnimationElements[elem] && name == "attributename" && strings.Contains(strings.ToLower(a.Value), "href") {
		return fmt.Errorf("<%s> may not animate href", elem)
	}
	if name == "href" {
		if !svgLocalRef(a.Value) {
			return fmt.Errorf("href %q not allowed: only #fragment or data:image/(png|jpeg|gif|webp)", truncate(a.Value))
		}
		return nil
	}
	// Namespaced attributes (inkscape:, sodipodi:, xml:) are inert metadata
	// and often hold Windows paths. Presentation attributes and style have
	// no namespace and are parsed as CSS.
	if a.Name.Space != "" {
		return nil
	}
	if err := checkSVGCSS(a.Value); err != nil {
		return fmt.Errorf("attribute %q: %w", a.Name.Local, err)
	}
	return nil
}

// checkSVGCSS covers <style> text and every non-namespaced attribute value,
// since presentation attributes like fill also take url(...).
func checkSVGCSS(s string) error {
	lower := strings.ToLower(svgSchemeNoise.ReplaceAllString(s, ""))
	for _, scheme := range []string{"javascript:", "vbscript:"} {
		if strings.Contains(lower, scheme) {
			return fmt.Errorf("%s not allowed", scheme)
		}
	}
	for _, f := range svgCSSForbidden {
		if strings.Contains(lower, f) {
			return fmt.Errorf("%s not allowed", strings.TrimSuffix(f, "("))
		}
	}
	// CSS escapes could hide a function name or scheme from the checks above.
	if strings.Contains(s, `\`) {
		return errors.New("backslash (CSS escape) not allowed")
	}
	for _, m := range svgCSSURL.FindAllStringSubmatch(s, -1) {
		if !svgLocalRef(m[1]) {
			return fmt.Errorf("url(%s) not allowed: only #fragment or data:image/(png|jpeg|gif|webp)", truncate(m[1]))
		}
	}
	return nil
}

func svgLocalRef(v string) bool {
	// ASCII only: browsers keep U+00A0 and friends, which would turn the
	// value into a relative URL.
	v = strings.Trim(v, " \t\n\r\f")
	return strings.HasPrefix(v, "#") || svgSafeDataImage.MatchString(strings.ToLower(v))
}

func truncate(s string) string {
	if len(s) > 60 {
		return s[:60] + "..."
	}
	return s
}

// skipBOM drops a leading UTF-8 BOM, which encoding/xml would report as
// text before the root.
func skipBOM(r io.Reader) (*bufio.Reader, error) {
	br := bufio.NewReader(r)
	if bom, err := br.Peek(3); err == nil && string(bom) == "\xef\xbb\xbf" {
		if _, err := br.Discard(3); err != nil {
			return nil, err
		}
	}
	return br, nil
}

// countingReader counts raw input bytes, before any charset decoding.
type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// svgCharsetReader supports the one non-UTF-8 encoding seen in real SVGs.
func svgCharsetReader(label string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(label) {
	case "iso-8859-1", "latin1", "latin-1":
		return latin1Reader{bufio.NewReader(input)}, nil
	case "us-ascii", "ascii":
		return input, nil
	}
	return nil, fmt.Errorf("encoding %q not supported", label)
}

// latin1Reader maps each ISO-8859-1 byte to its UTF-8 encoding.
type latin1Reader struct{ r *bufio.Reader }

func (l latin1Reader) Read(p []byte) (int, error) {
	n := 0
	for n+utf8.UTFMax <= len(p) {
		b, err := l.r.ReadByte()
		if err != nil {
			if n > 0 && errors.Is(err, io.EOF) {
				return n, nil
			}
			return n, err
		}
		n += utf8.EncodeRune(p[n:], rune(b))
	}
	return n, nil
}
