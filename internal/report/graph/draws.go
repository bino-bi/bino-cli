package graph

import (
	"encoding/json"
	"fmt"
	"strings"

	componentref "bino.bi/bino/internal/report/ref"
)

// Draw is a spec with which the engine draws rows: that of a component, of an
// inline node of a Tree, or of a panel of a SmallMultiple.
type Draw struct {
	Kind string
	// Spec is without the defaults of the dataset. Scenarios and variances that
	// it inherits from a page or a card are in it, and so are the filters of a
	// SmallMultiple.
	Spec json.RawMessage
	// Node is the id of a node of a Tree, else empty.
	Node string
	// Item is the Panel.Item, and By is the column of panels.by, when each of its
	// values has a panel.
	Item int
	By   string
}

// Draws returns what a component outside of a SmallMultiple draws. containers
// are as in DeclaredReads. The nodes of a Tree that have a ref are not in it.
func Draws(kind string, spec json.RawMessage, containers []json.RawMessage) []Draw {
	return draws(kind, spec, ancestorsOf(containers))
}

func draws(kind string, raw json.RawMessage, anc ancestors) []Draw {
	f := specFields(raw)
	switch kind {
	case "Table", "ChartStructure", "ChartTime":
		for name, pick := range map[string]func(*titles) string{
			"scenarios": func(t *titles) string { return t.scenarios },
			"variances": func(t *titles) string { return t.variances },
		} {
			if own := f.joined(name); own != "" && anc.inherit(own, pick) != own {
				f[name], _ = json.Marshal(anc.inherit(own, pick)) //nolint:errcheck // a text always encodes
			}
		}
	case "ChartBullet":
	case "Tree":
		var nodes []treeNodeSpec
		f.decode("nodes", &nodes)
		var out []Draw
		for _, n := range nodes {
			if n.Ref != "" {
				continue
			}
			for _, d := range draws(n.Kind, n.Spec, anc) {
				d.Node = n.ID
				out = append(out, d)
			}
		}
		return out
	default:
		return nil
	}
	spec, err := json.Marshal(f)
	if err != nil || f == nil {
		return nil
	}
	return []Draw{{Kind: kind, Spec: spec, Item: -1}}
}

// panelDraws returns the draws of the panels of a SmallMultiple. base are those
// of its base alone.
func panelDraws(smallMultiple json.RawMessage, base []Draw, anc ancestors) ([]Draw, error) {
	f := specFields(smallMultiple)
	var panels struct {
		By    string `json:"by"`
		Items []struct {
			Spec json.RawMessage `json:"spec"`
		} `json:"items"`
	}
	f.decode("panels", &panels)
	var out []Draw
	for _, b := range base {
		for _, p := range f.panels() {
			spec, by := b.Spec, panels.By
			if p.item >= 0 {
				by = ""
				if own := panels.Items[p.item].Spec; len(own) > 0 {
					var err error
					if spec, err = componentref.MergeSpec(spec, own); err != nil {
						return nil, err
					}
				}
			}
			for _, d := range draws(b.Kind, spec, anc) {
				var filters []string
				for _, text := range []string{f.str("filter"), specFields(b.Spec).str("filter"), p.filter} {
					if text = strings.TrimSpace(text); text != "" {
						filters = append(filters, "("+text+")")
					}
				}
				shared, err := json.Marshal(map[string]any{"dataset": p.dataset, "filter": strings.Join(filters, " AND "), "unitScaling": f["unitScaling"]})
				if err != nil {
					return nil, fmt.Errorf("fields of a panel: %w", err)
				}
				if d.Spec, err = componentref.MergeSpec(d.Spec, shared); err != nil {
					return nil, err
				}
				d.Item, d.By = p.item, by
				out = append(out, d)
			}
		}
	}
	return out, nil
}
