package engine

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The README tells users which engine version to pin. It must be one this
// CLI accepts.
func TestReadmeEngineVersionExamplesAreSupported(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`engine-version(?: = "|\s+)(v[0-9][0-9A-Za-z.+-]*[0-9A-Za-z])`)
	matches := re.FindAllSubmatch(data, -1)
	if len(matches) == 0 {
		t.Fatal("no engine-version example found in README.md")
	}
	for _, m := range matches {
		if err := CheckCompatibility(string(m[1])); err != nil {
			t.Errorf("README.md example %s: %v", m[1], err)
		}
	}
}
