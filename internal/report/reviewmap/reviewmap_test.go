package reviewmap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	path := PathFor(filepath.Join(t.TempDir(), "page-001.png"))
	if filepath.Base(path) != "page-001.map.json" {
		t.Fatalf("path %s", path)
	}
	write := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"version":1,"components":[{"kind":"Table","name":"a","box":[1,2,3,4]}],"areas":[{"component":0,"box":[1,2,1,1],"point":{"category":"A"}}],"later":true}`)
	m, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if m.Components[0].Box != (Box{1, 2, 3, 4}) || m.Areas[0].Point.Category != "A" {
		t.Errorf("got %+v", m)
	}
	write(`{"version":2}`)
	if _, err := Read(path); err == nil || !strings.Contains(err.Error(), "format version 2") {
		t.Errorf("a newer format must be refused, got %v", err)
	}
}
