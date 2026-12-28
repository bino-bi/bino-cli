package spec

import "testing"

func TestRemoveYAMLDocument(t *testing.T) {
	const a, b, c = "# a\nkind: A   # keep\n\n", "kind: B\nspec: {x: 1}\n", "# c\nkind: C\n"
	for name, tc := range map[string]struct {
		content  string
		position int
		want     string
	}{
		"first":                    {a + "---\n" + b + "---\n" + c, 1, b + "---\n" + c},
		"middle":                   {a + "---\n" + b + "--- # x\n" + c, 2, a + "--- # x\n" + c},
		"last":                     {a + "---\n" + b + "---\n" + c, 3, a + "---\n" + b},
		"own marker comment":       {a + "--- # b\n" + b + "---\n" + c, 2, a + "---\n" + c},
		"first, next has comment":  {a + "--- # b\n" + b, 1, "--- # b\n" + b},
		"comment before marker":    {"# top\n---\n" + a + "---\n" + b, 1, "# top\n---\n" + b},
		"only, comment before":     {"# top\n---\n" + b, 1, "# top\n"},
		"only, after a marker":     {"\n---\n" + b, 1, ""},
		"only":                     {a, 1, ""},
		"first after a marker":     {"---\n" + a + "---\n" + b, 1, "---\n" + b},
		"last after a marker":      {"---\n" + a + "---\n" + b, 2, "---\n" + a},
		"windows line endings":     {"kind: A\r\n---\r\nkind: B\r\n", 2, "kind: A\r\n"},
		"no line break at the end": {"kind: A\n---\nkind: B", 1, "kind: B"},
	} {
		got, ok := RemoveYAMLDocument(tc.content, tc.position)
		if !ok || got != tc.want {
			t.Errorf("%s: %v\n%q\nwant\n%q", name, ok, got, tc.want)
		}
	}
	if _, ok := RemoveYAMLDocument(a, 2); ok {
		t.Error("position 2 of 1")
	}
}

func TestFindYAMLDocuments(t *testing.T) {
	const content = "---\n# only a comment\n---\nkind: A\nmetadata: {name: x}\n---\n---\n- a list\n---\nkind: B\nmetadata: {name: x}\nspec: {text: \"${Y}\"}\n"
	at, err := FindYAMLDocuments(content, "B", "x")
	if err != nil || len(at) != 1 || at[0] != 5 {
		t.Fatalf("got %v, %v", at, err)
	}
	if v, err := YAMLDocumentValue(content, 5, "spec.text"); err != nil || v != "${Y}" {
		t.Errorf("value %v, %v", v, err)
	}
	if v, err := YAMLDocumentValue(content, 5, "spec.title"); err != nil || v != nil {
		t.Errorf("absent value %v, %v", v, err)
	}
}
