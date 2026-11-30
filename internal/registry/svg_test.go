package registry

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateSVG_Accepts(t *testing.T) {
	cases := map[string]string{
		"minimal":               `<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"prolog+doctype":        `<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd"><svg xmlns="http://www.w3.org/2000/svg"><rect width="10" height="6" fill="#0098d4"/></svg>`,
		"fragment refs":         `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><defs><linearGradient id="g"/></defs><rect fill="url(#g)"/><use xlink:href="#g"/><use href="#g"/></svg>`,
		"data image href":       `<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/png;base64,iVBORw0KGgo="/></svg>`,
		"style element":         `<svg xmlns="http://www.w3.org/2000/svg"><style>.a{fill:url(#g);stroke:#000}</style></svg>`,
		"comment":               `<!-- created by hand --><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"latin1":                "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><svg xmlns=\"http://www.w3.org/2000/svg\"><title>W\xfcrttemberg</title></svg>",
		"inkscape windows path": `<svg xmlns="http://www.w3.org/2000/svg" xmlns:inkscape="http://www.inkscape.org/namespaces/inkscape" inkscape:export-filename="C:\Users\me\flag.png"/>`,
		"data jpg href":         `<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/jpg;base64,/9j/4AAQ"/></svg>`,
		"style with cdata":      `<svg xmlns="http://www.w3.org/2000/svg"><style><![CDATA[.a{fill:#000}]]></style></svg>`,
		"utf8 bom":              "\xef\xbb\xbf<?xml version=\"1.0\" encoding=\"UTF-8\"?><svg xmlns=\"http://www.w3.org/2000/svg\"/>",
		"animate fill":          `<svg xmlns="http://www.w3.org/2000/svg"><rect><animate attributeName="fill" to="red"/></rect></svg>`,
	}
	for name, svg := range cases {
		t.Run(name, func(t *testing.T) {
			if err := ValidateSVG(strings.NewReader(svg)); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateSVG_Rejects(t *testing.T) {
	cases := map[string]string{
		"script":                 `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		"script uppercase":       `<svg xmlns="http://www.w3.org/2000/svg"><SCRIPT>alert(1)</SCRIPT></svg>`,
		"onload":                 `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`,
		"onclick on child":       `<svg xmlns="http://www.w3.org/2000/svg"><rect onClick="alert(1)"/></svg>`,
		"foreignObject":          `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div/></foreignObject></svg>`,
		"external xlink:href":    `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><image xlink:href="https://evil.example/x.png"/></svg>`,
		"external use":           `<svg xmlns="http://www.w3.org/2000/svg"><use href="other.svg#a"/></svg>`,
		"javascript href":        `<svg xmlns="http://www.w3.org/2000/svg"><a href="javascript:alert(1)"><rect/></a></svg>`,
		"javascript obfuscate":   `<svg xmlns="http://www.w3.org/2000/svg"><a href="java&#x09;script:alert(1)"><rect/></a></svg>`,
		"data html href":         `<svg xmlns="http://www.w3.org/2000/svg"><a href="data:text/html,x"><rect/></a></svg>`,
		"data svg image":         `<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/svg+xml;base64,PHN2Zy8+"/></svg>`,
		"entity":                 `<!DOCTYPE svg [<!ENTITY x "y">]><svg xmlns="http://www.w3.org/2000/svg">&x;</svg>`,
		"style import":           `<svg xmlns="http://www.w3.org/2000/svg"><style>@import url(#a);</style></svg>`,
		"style external url":     `<svg xmlns="http://www.w3.org/2000/svg"><style>.a{fill:url(https://evil.example/f.svg#a)}</style></svg>`,
		"style css escape":       `<svg xmlns="http://www.w3.org/2000/svg"><style>.a{background:\75rl(x)}</style></svg>`,
		"attr external url":      `<svg xmlns="http://www.w3.org/2000/svg"><rect fill="url('https://evil.example/f.svg#a')"/></svg>`,
		"style attr js":          `<svg xmlns="http://www.w3.org/2000/svg"><rect style="background:url(javascript:alert(1))"/></svg>`,
		"animate href":           `<svg xmlns="http://www.w3.org/2000/svg"><a><set attributeName="href" to="javascript:alert(1)"/></a></svg>`,
		"stylesheet PI":          `<?xml-stylesheet href="https://evil.example/a.css"?><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"html root":              `<html><body/></html>`,
		"not xml":                `<svg><rect></svg>`,
		"empty":                  ``,
		"unknown charset":        `<?xml version="1.0" encoding="EBCDIC-US"?><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"style split by child":   `<svg xmlns="http://www.w3.org/2000/svg"><style><g/>@import url(https://evil.example/a.css);</style></svg>`,
		"style split by comment": `<svg xmlns="http://www.w3.org/2000/svg"><style>@imp<!---->ort "https://evil.example/a.css";</style></svg>`,
		"url split by comment":   `<svg xmlns="http://www.w3.org/2000/svg"><style>.a{fill:u<!-- -->rl(https://evil.example/x)}</style></svg>`,
		"url split by cdata":     `<svg xmlns="http://www.w3.org/2000/svg"><style><![CDATA[@imp]]><![CDATA[ort "https://evil.example/a.css";]]></style></svg>`,
		"image-set attr":         `<svg xmlns="http://www.w3.org/2000/svg" style="background-image:image-set('https://evil.example/a.png' 1x)"/>`,
		"webkit image-set style": `<svg xmlns="http://www.w3.org/2000/svg"><style>svg{mask-image:-webkit-image-set("https://evil.example/a.png" 1x)}</style></svg>`,
		"xhtml img":              `<svg xmlns="http://www.w3.org/2000/svg"><h:img xmlns:h="http://www.w3.org/1999/xhtml" src="https://evil.example/a.png"/></svg>`,
		"xhtml meta refresh":     `<svg xmlns="http://www.w3.org/2000/svg"><h:meta xmlns:h="http://www.w3.org/1999/xhtml" http-equiv="refresh" content="0;URL=https://evil.example/"/></svg>`,
		"mathml":                 `<svg xmlns="http://www.w3.org/2000/svg"><m:math xmlns:m="http://www.w3.org/1998/Math/MathML"/></svg>`,
		"attlist default onload": `<!DOCTYPE svg [<!ATTLIST svg onload CDATA "alert(1)">]><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"svg without namespace":  `<svg/>`,
		"text before root":       `hi<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"nbsp before data href":  "<svg xmlns=\"http://www.w3.org/2000/svg\"><use href=\"\u00a0data:image/png,/../../x.svg#a\"/></svg>",
		"nbsp before data url":   "<svg xmlns=\"http://www.w3.org/2000/svg\"><rect fill=\"url(\u00a0data:image/png,/../x.svg#a)\"/></svg>",
		"iframe":                 `<svg xmlns="http://www.w3.org/2000/svg"><iframe src="x"/></svg>`,
	}
	for name, svg := range cases {
		t.Run(name, func(t *testing.T) {
			err := ValidateSVG(strings.NewReader(svg))
			if !errors.Is(err, ErrUnsupportedType) {
				t.Fatalf("err = %v, want ErrUnsupportedType", err)
			}
		})
	}
}

func TestValidateSVG_TooLarge(t *testing.T) {
	big := `<svg xmlns="http://www.w3.org/2000/svg"><!--` + strings.Repeat("a", MaxSVGSize) + `--></svg>`
	err := ValidateSVG(strings.NewReader(big))
	if !errors.Is(err, ErrUnsupportedType) || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("err = %v, want size error", err)
	}
}

// The limit counts raw bytes: a Latin-1 file grows when decoded to UTF-8.
func TestValidateSVG_Latin1SizeCountsRawBytes(t *testing.T) {
	body := `<?xml version="1.0" encoding="ISO-8859-1"?><svg xmlns="http://www.w3.org/2000/svg"><title>` +
		strings.Repeat("\xfc", 3<<20) + `</title></svg>`
	if err := ValidateSVG(strings.NewReader(body)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
