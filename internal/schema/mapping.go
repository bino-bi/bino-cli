package schema

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Mapping is the mapping of a DataSet: the source column or an object, by target.
type Mapping map[string]any

// Conditions is the where of a DataSet: what the cell must be, by source column.
type Conditions map[string]any

// MappingYAML returns the spec of a DataSet with this source, where and mapping as
// a creator writes it, with the comments.
func MappingYAML(source string, where, mapping map[string]any) (string, error) {
	text, err := yaml.Marshal(DataSetSpec{Source: &DataSourceRef{Ref: source}, Where: where, Mapping: mapping})
	return string(text), err
}

// mappingTargets are the targets in the order of reading. The names with a
// leading _ come next, and then the slots.
var mappingTargets = []string{"rowGroup", "category", "subCategory", "columnGroup", "columnSubGroup", "setname", "date", "operation"}

// mappingFields are the fields of a target and of a condition in the order of
// reading.
var mappingFields = []string{"column", "value", "count", "format", "year", "grain", "where", "negate", "order", "from", "to", "not"}

var slotPattern = regexp.MustCompile(`^(ac|pp|fc|pl)[1-4]$`)

// targetPlace returns the place of a target in the order of reading.
func targetPlace(name string) int {
	if slotPattern.MatchString(name) {
		return len(mappingTargets) + 1
	}
	if i := slices.Index(mappingTargets, strings.TrimSuffix(name, "Index")); i >= 0 {
		return i
	}
	return len(mappingTargets)
}

// MarshalYAML implements yaml.Marshaler. It writes the targets in the order of
// reading, with a word for an author who sees a mapping for the first time.
func (m Mapping) MarshalYAML() (any, error) {
	names := slices.SortedFunc(maps.Keys(m), func(a, b string) int {
		return cmp.Or(cmp.Compare(targetPlace(a), targetPlace(b)), cmp.Compare(a, b))
	})
	node := &yaml.Node{Kind: yaml.MappingNode}
	for i, name := range names {
		key, err := textNode(name)
		if err != nil {
			return nil, err
		}
		var comment []string
		if i == 0 {
			comment = append(comment, "Left is a column of Bino, right a column of the source.")
		}
		if slotPattern.MatchString(name) && (i == 0 || !slotPattern.MatchString(names[i-1])) {
			comment = append(comment, "Numbers: ac is actual, pp a previous period, fc forecast, pl plan.")
			if i > 0 {
				comment = append(comment, "Bino adds up the rows with the same values in the columns above.")
			}
			if m.slotHasWhere() {
				comment = append(comment, "where picks the rows that count for one number.")
			}
		}
		key.HeadComment = strings.Join(comment, "\n")
		value, err := mappingNode(m[name], true)
		if err != nil {
			return nil, err
		}
		node.Content = append(node.Content, key, value)
	}
	return node, nil
}

func (m Mapping) slotHasWhere() bool {
	for _, value := range m {
		if fields, ok := value.(map[string]any); ok && fields["where"] != nil {
			return true
		}
	}
	return false
}

// MarshalYAML implements yaml.Marshaler.
func (c Conditions) MarshalYAML() (any, error) {
	node := &yaml.Node{Kind: yaml.MappingNode}
	for _, column := range slices.Sorted(maps.Keys(c)) {
		key, err := textNode(column)
		if err != nil {
			return nil, err
		}
		value, err := mappingNode(c[column], false)
		if err != nil {
			return nil, err
		}
		node.Content = append(node.Content, key, value)
	}
	if len(node.Content) > 0 {
		node.Content[0].HeadComment = "Only these rows of the source count."
	}
	return node, nil
}

// mappingNode returns a value of a mapping on one line. Each scalar becomes a
// text, because it is a name or a value of the data: as a number, 4000000 would
// be written as 4e+06. Only null, count: true and negate: true, the fields of a
// target, stay as they are.
func mappingNode(value any, isTarget bool) (*yaml.Node, error) {
	switch v := value.(type) {
	case map[string]any:
		node := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
		place := func(name string) int {
			if i := slices.Index(mappingFields, name); i >= 0 {
				return i
			}
			return len(mappingFields)
		}
		for _, name := range slices.SortedFunc(maps.Keys(v), func(a, b string) int {
			return cmp.Or(cmp.Compare(place(a), place(b)), cmp.Compare(a, b))
		}) {
			key, err := textNode(name)
			if err != nil {
				return nil, err
			}
			child := &yaml.Node{}
			if flag, ok := v[name].(bool); ok && isTarget && (name == "count" || name == "negate") {
				err = child.Encode(flag)
			} else {
				child, err = mappingNode(v[name], false)
			}
			if err != nil {
				return nil, err
			}
			node.Content = append(node.Content, key, child)
		}
		return node, nil
	case []any:
		node := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
		for _, item := range v {
			child, err := mappingNode(item, false)
			if err != nil {
				return nil, err
			}
			node.Content = append(node.Content, child)
		}
		return node, nil
	case nil:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}, nil
	case float64:
		return textNode(strconv.FormatFloat(v, 'f', -1, 64))
	}
	return textNode(fmt.Sprint(value))
}

// textNode returns text with the quotes that it needs to stay a text.
func textNode(text string) (*yaml.Node, error) {
	node := &yaml.Node{}
	err := node.Encode(text)
	return node, err
}
