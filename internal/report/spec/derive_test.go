package spec

import (
	"slices"
	"testing"
)

func TestDeriveOrder(t *testing.T) {
	reads := func(pairs ...string) map[string]DeriveDeclaration {
		out := map[string]DeriveDeclaration{}
		for i := 0; i < len(pairs); i += 2 {
			out[pairs[i]] = DeriveDeclaration{From: pairs[i+1]}
		}
		return out
	}
	tests := []struct {
		name          string
		derive        map[string]DeriveDeclaration
		order, circle []string
	}{
		{"nothing", nil, nil, nil},
		{"by name", reads("pp2", "ac1", "ac3", "ac1", "pp1", "ac1"), []string{"ac3", "pp1", "pp2"}, nil},
		{"later name first", reads("ac2", "ac4", "ac4", "ac1", "pp1", "ac2"), []string{"ac4", "ac2", "pp1"}, nil},
		{"itself", reads("ac2", "ac2"), nil, []string{"ac2"}},
		{"circle of two", reads("ac3", "ac1", "pl2", "pl1", "pl1", "pl2"), []string{"ac3"}, []string{"pl1", "pl2"}},
		{"a slot outside of the circle", reads("ac1", "pp2", "pp2", "pp3", "pp3", "pp4", "pp4", "pp2"), nil, []string{"pp2", "pp3", "pp4"}},
	}
	for _, tt := range tests {
		order, circle := DeriveOrder(tt.derive)
		if !slices.Equal(order, tt.order) || !slices.Equal(circle, tt.circle) {
			t.Errorf("%s: order %v, circle %v, want %v and %v", tt.name, order, circle, tt.order, tt.circle)
		}
	}
}
