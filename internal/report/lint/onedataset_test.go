package lint

import (
	"context"
	"encoding/json"
	"testing"
)

func TestSeveralDatasets(t *testing.T) {
	table := Document{Kind: "Table", Name: "t", File: "t.yaml", Position: 1, Raw: json.RawMessage(`{"kind":"Table","spec":{"dataset":["a","b"]}}`)}
	page := func(child string) Document {
		return Document{Kind: "LayoutPage", Name: "p", File: "p.yaml", Position: 1, Raw: json.RawMessage(`{"kind":"LayoutPage","spec":{"children":[` + child + `]}}`)}
	}
	tests := []struct {
		name string
		docs []Document
		want []string // file and path of each finding
	}{
		{"document", []Document{table}, []string{"t.yaml spec.dataset"}},
		{"inline child", []Document{page(`{"kind":"ChartTime","spec":{"dataset":["a","b"]}}`)}, []string{"p.yaml spec.children[0].spec.dataset"}},
		{"names in one string", []Document{page(`{"kind":"ChartTime","spec":{"dataset":"a,b"}}`)}, []string{"p.yaml spec.children[0].spec.dataset"}},
		{"grid child", []Document{page(`{"kind":"Grid","spec":{"children":[{"kind":"ChartBullet","spec":{"dataset":["a","b"]}}]}}`)}, []string{"p.yaml spec.children[0].spec.children[0].spec.dataset"}},
		{"small multiple", []Document{page(`{"kind":"SmallMultiple","spec":{"dataset":["a","b"],"base":{"kind":"Table","spec":{}}}}`)}, []string{"p.yaml spec.children[0].spec.dataset"}},
		{"override of a ref", []Document{{Kind: "Table", Name: "t", File: "t.yaml", Raw: json.RawMessage(`{"kind":"Table","spec":{"dataset":"a"}}`)}, page(`{"kind":"Table","ref":"t","spec":{"dataset":["a","b"]}}`)}, []string{"p.yaml spec.children[0].spec.dataset"}},
		{"the ref picks one dataset", []Document{table, page(`{"kind":"Table","ref":"t","spec":{"dataset":"a"}}`)}, nil},
		{"base of a small multiple is replaced", []Document{page(`{"kind":"SmallMultiple","spec":{"dataset":"a","base":{"kind":"Table","spec":{"dataset":["a","b"]}}}}`)}, nil},
		{"one entry", []Document{page(`{"kind":"Table","spec":{"dataset":["a"]}}`)}, nil},
		{"text, label and plugin kinds read a list", []Document{page(`{"kind":"Text","spec":{"dataset":["a","b"]}},{"kind":"Tree","spec":{"nodes":[{"kind":"Label","spec":{"dataset":["a","b"]}}]}},{"kind":"SciHydrograph","spec":{"dataset":["a","b"]}}`)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, f := range severalDatasets.Check(context.Background(), tt.docs) {
				if f.Severity != "error" || f.RuleID != "several-datasets" {
					t.Errorf("finding = %+v", f)
				}
				got = append(got, f.File+" "+f.Path)
			}
			if len(got) != len(tt.want) || (len(got) > 0 && got[0] != tt.want[0]) {
				t.Errorf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}
