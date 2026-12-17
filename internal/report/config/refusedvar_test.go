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

// Every BINO_DATA_TOKEN_<NAME> is a token like BINO_DATA_TOKEN; other names
// are not.
func TestPrefixedTokenVarIsRefused(t *testing.T) {
	const name = "BINO_DATA_TOKEN_FINANCE"
	t.Setenv(name, "tok-prefixed-5e1")
	for n, want := range map[string]bool{name: true, RefusedVar: true, "BINO_DATA_TOKEN_": false, "BINO_DATA_TOKENX": false, "HOME": false, "BINO_REGISTRY_TOKEN": false} {
		if IsRefusedVar(n) != want {
			t.Errorf("IsRefusedVar(%q) = %v", n, !want)
		}
	}
	if got, _ := ExpandEnvVars("${" + name + "}"); strings.Contains(got, "tok-prefixed") {
		t.Errorf("ExpandEnvVars leaks the token: %q", got)
	}
	if RefusedVarError("x ${"+name+"} y") == nil {
		t.Error("RefusedVarError: want an error")
	}
	if RefusedEnvKeyError(map[string]string{name: "x"}) == nil {
		t.Error("RefusedEnvKeyError: want an error")
	}
	for _, e := range WithoutDataToken(os.Environ()) {
		if strings.HasPrefix(e, name+"=") {
			t.Error("WithoutDataToken keeps the variable")
		}
	}

	dir := t.TempDir()
	manifest := "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: leak\nspec:\n  type: inline\n  content: [{ t: \"${" + name + "}\" }]\n"
	if err := os.WriteFile(filepath.Join(dir, "leak.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDir(context.Background(), dir); err == nil || !strings.Contains(err.Error(), "cannot be used here") {
		t.Fatalf("LoadDir err = %v", err)
	}
}
