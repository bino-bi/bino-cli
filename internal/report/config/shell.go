package config

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"

	"gopkg.in/yaml.v3"
)

// ShellSpec configures what `bino serve` shows around the report.
type ShellSpec struct {
	Layout     string     `json:"layout,omitempty"`     // sidebar (default), topbar or stage
	View       string     `json:"view,omitempty"`       // fluent or paged, the default is paged only in stage
	ViewSwitch *bool      `json:"viewSwitch,omitempty"` // the reader may change the view, default true
	Theme      ShellTheme `json:"theme,omitzero"`
	Header     string     `json:"header,omitempty"` // Markdown
	Footer     string     `json:"footer,omitempty"` // Markdown
}

// ShellTheme has the colors of the shell as #rrggbb.
type ShellTheme struct {
	Accent     string `json:"accent,omitempty"`
	Background string `json:"background,omitempty"`
	Text       string `json:"text,omitempty"`
	Canvas     string `json:"canvas,omitempty"` // behind the report pages
}

// WithDefaults fills the layout and what depends on it.
func (s ShellSpec) WithDefaults() ShellSpec {
	s.Layout = cmp.Or(s.Layout, "sidebar")
	view := "fluent"
	if s.Layout == "stage" {
		view = "paged"
		s.Theme.Canvas = cmp.Or(s.Theme.Canvas, "#22292d")
	}
	s.View = cmp.Or(s.View, view)
	return s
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

// MixColors is color-mix(in srgb, a percent%, b) for colors like #rrggbb.
func MixColors(a, b string, percent int) string {
	ca, cb := rgb(a), rgb(b)
	var mixed [3]int
	for i := range mixed {
		mixed[i] = (ca[i]*percent + cb[i]*(100-percent) + 50) / 100
	}
	return fmt.Sprintf("#%02x%02x%02x", mixed[0], mixed[1], mixed[2])
}

func rgb(color string) [3]int {
	n, err := strconv.ParseUint(color[1:], 16, 32)
	if err != nil {
		return [3]int{} // the schema allows only hex digits
	}
	return [3]int{int(n >> 16 & 0xff), int(n >> 8 & 0xff), int(n & 0xff)}
}

func luminance(color string) float64 {
	channels := rgb(color)
	channel := func(i int) float64 {
		c := float64(channels[i]) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(0) + 0.7152*channel(1) + 0.0722*channel(2)
}

// routeOrder returns the keys of spec.routes in the order of the text. A key
// that comes from a merge (<<) stands where the merge stands. lookup is for the
// references that the text still has because a param has the same name.
func routeOrder(manifest *yaml.Node, lookup LookupFunc) []string {
	var keys []string
	eachKey(valueOf(valueOf(manifest, "spec"), "routes"), func(key string) {
		if key, _ = ExpandVars(key, lookup); !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	})
	return keys
}

// valueOf returns the value of key. As in YAML, a key that is written out wins
// over a merge, and the first merge over the next one.
func valueOf(node *yaml.Node, key string) *yaml.Node {
	if node == nil {
		return nil
	}
	switch node.Kind { //nolint:exhaustive // a scalar has no keys
	case yaml.DocumentNode, yaml.SequenceNode: // a sequence is a list of merges
		for _, child := range node.Content {
			if value := valueOf(child, key); value != nil {
				return value
			}
		}
	case yaml.AliasNode:
		return valueOf(node.Alias, key)
	case yaml.MappingNode:
		var merged *yaml.Node
		for i := 0; i+1 < len(node.Content); i += 2 {
			switch name, value := node.Content[i], node.Content[i+1]; {
			case name.Tag == "!!merge":
				merged = value
			case name.Value == key:
				return value
			}
		}
		return valueOf(merged, key)
	}
	return nil
}

func eachKey(node *yaml.Node, visit func(key string)) {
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
				visit(key.Value)
			}
		}
	}
}
