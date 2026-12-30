package config

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"gopkg.in/yaml.v3"
)

// ShellSpec configures what `bino serve` shows around the report.
type ShellSpec struct {
	Layout string     `json:"layout,omitempty"` // sidebar is the default and the only one
	Theme  ShellTheme `json:"theme,omitzero"`
	Header string     `json:"header,omitempty"` // Markdown
	Footer string     `json:"footer,omitempty"` // Markdown
}

// ShellTheme has the colors of the shell as #rrggbb.
type ShellTheme struct {
	Accent     string `json:"accent,omitempty"`
	Background string `json:"background,omitempty"`
	Text       string `json:"text,omitempty"`
	Canvas     string `json:"canvas,omitempty"` // behind the report pages
}

// WithDefaults fills the colors that the manifest does not set.
func (t ShellTheme) WithDefaults() ShellTheme {
	return ShellTheme{
		Accent:     cmp.Or(t.Accent, "#0b727e"),
		Background: cmp.Or(t.Background, "#ffffff"),
		Text:       cmp.Or(t.Text, "#11161a"),
		Canvas:     cmp.Or(t.Canvas, "#eef2f3"),
	}
}

// ContrastRatio returns the WCAG contrast of two colors like #rrggbb, from 1 to 21.
func ContrastRatio(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func luminance(color string) float64 {
	rgb, err := strconv.ParseUint(color[1:], 16, 32)
	if err != nil {
		return 0 // the schema allows only hex digits
	}
	channel := func(shift int) float64 {
		c := float64(rgb>>shift&0xff) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(16) + 0.7152*channel(8) + 0.0722*channel(0)
}

// routeOrder returns the keys of spec.routes in the order of the text. A key
// that comes from a merge (<<) stands where the merge stands.
func routeOrder(manifest *yaml.Node) []string {
	var keys []string
	eachKey(valueOf(valueOf(manifest, "spec"), "routes"), func(key string, _ *yaml.Node) {
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	})
	return keys
}

func valueOf(mapping *yaml.Node, key string) *yaml.Node {
	var found *yaml.Node
	eachKey(mapping, func(name string, value *yaml.Node) {
		if name == key {
			found = value
		}
	})
	return found
}

func eachKey(node *yaml.Node, visit func(key string, value *yaml.Node)) {
	if node == nil {
		return
	}
	switch node.Kind { //nolint:exhaustive // a scalar has no keys
	case yaml.DocumentNode, yaml.SequenceNode: // a sequence is a list of merges
		for _, child := range node.Content {
			eachKey(child, visit)
		}
	case yaml.AliasNode:
		eachKey(node.Alias, visit)
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			if key, value := node.Content[i], node.Content[i+1]; key.Tag == "!!merge" {
				eachKey(value, visit)
			} else {
				visit(key.Value, value)
			}
		}
	}
}
