package spec

import (
	"gopkg.in/yaml.v3"
)

// MappingTexts makes a text of each scalar in the where and the mapping of the
// DataSets in the document root, and of each key there. They name columns and
// values of the data, and the YAML decoder would read the account 0400 as 256
// and the version 1.10 as 1.1. null stays null, and so do count: true and
// negate: true. The rows and the options of a source are left as they are:
// isSource knows its kinds.
func MappingTexts(root *yaml.Node, isSource func(kind string) bool) {
	textWalk{copies: map[*yaml.Node]*yaml.Node{}, done: map[textStep]bool{}}.document(root, isSource)
}

// AmbiguousTexts returns the values that MappingTexts makes a text of and that are
// not written as their number or boolean is, such as 1.10 or True. Only the
// quotes tell such a value from 1.1 or true for a reader that takes it as a
// number or a boolean. canonical returns the JSON of a value.
func AmbiguousTexts(root *yaml.Node, isSource func(kind string) bool, canonical func(value string) string) []yaml.Node {
	var found []yaml.Node
	textWalk{copies: map[*yaml.Node]*yaml.Node{}, done: map[textStep]bool{}, retyped: func(node yaml.Node) {
		if node.Value != canonical(node.Value) {
			found = append(found, node)
		}
	}}.document(root, isSource)
	return found
}

// ScalarTexts makes a text of each scalar in node, as MappingTexts does.
func ScalarTexts(node *yaml.Node) {
	textWalk{copies: map[*yaml.Node]*yaml.Node{}, done: map[textStep]bool{}}.texts(node)
}

// textLevel is a level of a DataSet, from the document to a value below it.
type textLevel int

const (
	textDocument textLevel = iota
	textSpec
	textTargets // mapping
	textTarget  // an entry of mapping
	textAll     // every scalar below is a text
)

type textStep struct {
	node  *yaml.Node
	level textLevel
}

// textWalk changes the nodes of the tree. What an alias refers to can count as a
// number in another place, so the walk changes a copy of it. One copy per
// anchor, and one visit per level, keep many aliases of aliases small.
type textWalk struct {
	copies map[*yaml.Node]*yaml.Node
	done   map[textStep]bool
	// retyped gets each value before it becomes a text. It can be nil.
	retyped func(yaml.Node)
}

func (w textWalk) document(root *yaml.Node, isSource func(kind string) bool) {
	if root.Kind == yaml.DocumentNode && len(root.Content) == 1 {
		root = root.Content[0]
	}
	kind := ""
	if node := mappingChild(root, "kind"); node != nil {
		kind = node.Value
	}
	switch {
	case isSource(kind):
	case kind == "DataSet":
		w.fields(root, textDocument)
	default:
		w.inline(root)
	}
}

// inline looks for the DataSets that are written in a component.
func (w textWalk) inline(node *yaml.Node) {
	for i, child := range node.Content {
		if node.Kind == yaml.MappingNode && i%2 == 1 && node.Content[i-1].Value == "dataset" {
			if child = w.own(node, i); child.Kind == yaml.SequenceNode {
				for j := range child.Content {
					w.fields(w.own(child, j), textSpec)
				}
			}
			w.fields(child, textSpec)
			continue
		}
		w.inline(child)
	}
}

// own returns the child i of node, and puts a copy in place of an alias.
func (w textWalk) own(node *yaml.Node, i int) *yaml.Node {
	child := node.Content[i]
	if child.Kind != yaml.AliasNode {
		return child
	}
	target, ok := w.copies[child.Alias]
	if !ok {
		target = cloneNode(child.Alias)
		target.Anchor = ""
		w.copies[child.Alias], w.copies[target] = target, target
	}
	if target.Kind == yaml.ScalarNode {
		node.Content[i] = target
	} else {
		node.Content[i] = &yaml.Node{Kind: yaml.AliasNode, Value: child.Value, Alias: target, Line: child.Line, Column: child.Column}
	}
	return target
}

func cloneNode(node *yaml.Node) *yaml.Node {
	out := *node
	out.Content = make([]*yaml.Node, len(node.Content))
	for i, child := range node.Content {
		out.Content[i] = cloneNode(child)
	}
	return &out
}

// fields visits the values of the map node, which is at level.
func (w textWalk) fields(node *yaml.Node, level textLevel) {
	if node.Kind != yaml.MappingNode || w.done[textStep{node, level}] {
		return
	}
	w.done[textStep{node, level}] = true
	for i := 0; i+1 < len(node.Content); i += 2 {
		key := node.Content[i]
		if key.ShortTag() == "!!merge" {
			if value := w.own(node, i+1); value.Kind == yaml.SequenceNode {
				for j := range value.Content {
					w.fields(w.own(value, j), level)
				}
			} else {
				w.fields(value, level)
			}
			continue
		}
		switch level {
		case textDocument:
			if key.Value == "spec" {
				w.fields(w.own(node, i+1), textSpec)
			}
		case textSpec:
			switch key.Value {
			case "where":
				w.texts(w.own(node, i+1))
			case "mapping":
				w.fields(w.own(node, i+1), textTargets)
			}
		case textTargets:
			if value := w.own(node, i+1); value.Kind == yaml.MappingNode {
				w.fields(value, textTarget)
			} else {
				w.texts(value)
			}
		case textTarget:
			switch value := w.own(node, i+1); {
			case key.Value == "count", key.Value == "negate" && value.Kind == yaml.ScalarNode:
			default:
				w.texts(value)
			}
		case textAll:
			w.texts(w.own(node, i+1))
		}
	}
}

// texts makes a text of every scalar in node and below it.
func (w textWalk) texts(node *yaml.Node) {
	if node.Kind == yaml.ScalarNode {
		if tag := node.ShortTag(); tag != "!!str" && tag != "!!null" && tag != "!!binary" && tag != "!!merge" {
			if w.retyped != nil {
				w.retyped(*node)
			}
			node.SetString(node.Value)
		}
		return
	}
	if w.done[textStep{node, textAll}] {
		return
	}
	w.done[textStep{node, textAll}] = true
	for i := range node.Content {
		of := w
		if node.Kind == yaml.MappingNode && i%2 == 0 {
			of.retyped = nil // a key is a text for everyone
		}
		of.texts(w.own(node, i))
	}
}
