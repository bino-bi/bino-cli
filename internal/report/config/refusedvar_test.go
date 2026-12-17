package config

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDataTokenIsNeverExpanded(t *testing.T) {
	t.Setenv(RefusedVar, "secret-token")
	for _, in := range []string{"${BINO_DATA_TOKEN}", "${BINO_DATA_TOKEN:x}"} {
		got, missing := ExpandEnvVars("a " + in + " b")
		if strings.Contains(got, "secret-token") || got != "a "+in+" b" || len(missing) != 0 {
			t.Errorf("ExpandEnvVars(%q) = %q, %v", in, got, missing)
		}
	}
	expanded, _ := ExpandDocParams([]byte(`{"q":"${BINO_DATA_TOKEN}"}`), []LayoutPageParamSpec{{Name: RefusedVar}}, map[string]string{RefusedVar: "${BINO_DATA_TOKEN}"})
	if strings.Contains(string(expanded), "secret-token") {
		t.Errorf("ExpandDocParams leaks the token: %s", expanded)
	}
}

func TestManifestWithDataTokenIsRefused(t *testing.T) {
	t.Setenv(RefusedVar, "secret-token")
	dir := t.TempDir()
	manifest := `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: leak
spec:
  type: inline
  content: [{ t: "${BINO_DATA_TOKEN}" }]
`
	if err := os.WriteFile(filepath.Join(dir, "leak.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadDir(context.Background(), dir)
	if err == nil || !strings.Contains(err.Error(), "${BINO_DATA_TOKEN} cannot be used here") {
		t.Fatalf("LoadDir err = %v", err)
	}
	docs, err := LoadDirWithOptions(context.Background(), dir, LoadOptions{Lenient: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range docs {
		if strings.Contains(string(d.Raw), "secret-token") {
			t.Fatalf("lenient load leaks the token: %s", d.Raw)
		}
	}
}

func TestParamNamedDataTokenGetsNoValue(t *testing.T) {
	t.Setenv(RefusedVar, "tok-param-91d2")
	expanded, effective := ExpandDocParams(json.RawMessage(`{"a":"${BINO_DATA_TOKEN}"}`), []LayoutPageParamSpec{{Name: RefusedVar}}, nil)
	if _, ok := effective[RefusedVar]; ok {
		t.Fatalf("param got a value: %v", effective)
	}
	if strings.Contains(string(expanded), "tok-param-91d2") {
		t.Fatalf("token expanded: %s", expanded)
	}
}

func TestRefusedEnvKey(t *testing.T) {
	if RefusedEnvKeyError(map[string]string{"BINO_DATA_URL": "x", "A": "b"}) != nil {
		t.Error("other keys must pass")
	}
	if RefusedEnvKeyError(map[string]string{RefusedVar: "x"}) == nil {
		t.Error("BINO_DATA_TOKEN must be refused")
	}
}
