// Package schematest has checks that tests of other packages share.
package schematest

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/schema"
)

// CheckFields fails the test when the fields of the struct v are not the
// properties of the definition def in the document schema. A struct that has no
// field for a property drops its value without a message.
func CheckFields(t testing.TB, def string, v any) {
	t.Helper()
	var doc struct {
		Defs map[string]struct {
			Properties map[string]any `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(schema.DocumentSchemaBytes(), &doc); err != nil {
		t.Fatal(err)
	}
	want := slices.Sorted(maps.Keys(doc.Defs[def].Properties))
	if len(want) == 0 {
		t.Fatalf("the schema has no definition %s with properties", def)
	}

	typ := reflect.TypeOf(v)
	for _, tag := range []string{"json", "yaml"} {
		var got []string
		for i := range typ.NumField() {
			if name, _, _ := strings.Cut(typ.Field(i).Tag.Get(tag), ","); name != "" {
				got = append(got, name)
			}
		}
		slices.Sort(got)
		if tag == "yaml" && len(got) == 0 {
			continue // only the types of the schema package are read from YAML
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s keys of %s: %v\nproperties of %s: %v", tag, typ, got, def, want)
		}
	}
}
