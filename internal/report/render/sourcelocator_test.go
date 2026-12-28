package render

import (
	"os"
	"path/filepath"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/spec"
)

func TestSourceLocator(t *testing.T) {
	file := filepath.Join(t.TempDir(), "report.yaml")
	yaml := `kind: LayoutPage
metadata: {name: other}
spec:
  children:
    - kind: Table
      metadata: {name: t}
---
kind: LayoutCard
metadata: {name: card}
spec:
  children:
    - kind: Table
      metadata: {name: t}
---
kind: LayoutPage
metadata: {name: page}
spec:
  children:
    - kind: LayoutCard
      ref: card
    - kind: Text
      ref: v
    - kind: Text
      metadata: {name: note, constraints: ["spec.language==de"]}
    - kind: Text
      metadata: {name: note, constraints: ["spec.language==en"]}
    - kind: Tree
      spec:
        nodes:
          - kind: Text
            metadata: {name: twice}
          - kind: Text
            metadata: {name: twice}
---
kind: Text
metadata: {name: v, constraints: ["spec.language==de"]}
---
kind: Text
metadata: {name: v, constraints: ["spec.language==en"]}
`
	if err := os.WriteFile(file, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	language := func(value string) []*spec.Constraint {
		c, err := spec.ParseMixedConstraints([]any{"spec.language==" + value})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	docs := []config.Document{
		{File: file, Position: 1, Kind: "LayoutPage", Name: "other"},
		{File: file, Position: 2, Kind: "LayoutCard", Name: "card"},
		{File: file, Position: 3, Kind: "LayoutPage", Name: "page"},
		{File: file, Position: 4, Kind: "Text", Name: "v", Constraints: language("de")},
		{File: file, Position: 5, Kind: "Text", Name: "v", Constraints: language("en")},
	}
	l := NewSourceLocator(docs, &spec.ConstraintContext{Spec: map[string]any{"language": "en"}, Mode: spec.ModeBuild, ArtefactKind: "report"})
	for _, c := range []struct {
		page, kind, name string
		line             int
	}{
		{"page", "Table", "t", 12}, // the one in the card, not the one on the other page
		{"other", "Table", "t", 5},
		{"other#C=x1", "Table", "t", 5},
		{"", "Table", "t", 0}, // two of them, and no page to choose by
		{"page", "Text", "v", 38},
		{"page", "Text", "note", 25},
		{"page", "Text", "twice", 0},
		{"page", "LayoutCard", "card", 8},
		{"page", "Text", "", 15},
		{"page", "Text", "missing", 0},
	} {
		if _, line := l.Locate(c.page, c.kind, c.name); line != c.line {
			t.Errorf("%s/%s on %q: line %d, want %d", c.kind, c.name, c.page, line, c.line)
		}
	}
}
