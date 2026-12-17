package config

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// The token is read at start and then gone from the environment, so no child
// inherits it; ChildEnv hands it back to a bino child only.
func TestDataTokenLeavesTheEnvironment(t *testing.T) {
	if os.Getenv("BINO_TEST_DATA_TOKEN_CHILD") == "1" {
		if v, ok := os.LookupEnv(RefusedVar); ok {
			t.Fatalf("still in the environment: %q", v)
		}
		if DataToken() != "tok-child" {
			t.Fatalf("DataToken = %q", DataToken())
		}
		if !slices.Contains(ChildEnv(), RefusedVar+"=tok-child") {
			t.Fatal("ChildEnv misses the token")
		}
		if v, ok := os.LookupEnv("BINO_DATA_TOKEN_X"); ok {
			t.Fatalf("BINO_DATA_TOKEN_X still in the environment: %q", v)
		}
		if v, ok := DataTokenVar("BINO_DATA_TOKEN_X"); !ok || v != "tok-x" {
			t.Fatalf("DataTokenVar = %q, %v", v, ok)
		}
		if !slices.Contains(ChildEnv(), "BINO_DATA_TOKEN_X=tok-x") {
			t.Fatal("ChildEnv misses BINO_DATA_TOKEN_X")
		}
		if os.Getenv("BINO_REGISTRY_TOKEN") != "reg" {
			t.Fatal("another token variable was removed")
		}
		return
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestDataTokenLeavesTheEnvironment$") //nolint:gosec // re-runs this test binary
	cmd.Env = append(os.Environ(), "BINO_TEST_DATA_TOKEN_CHILD=1", RefusedVar+"=tok-child", "BINO_DATA_TOKEN_X=tok-x", "BINO_REGISTRY_TOKEN=reg")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child: %v\n%s", err, out)
	}
}

func TestWithoutDataToken(t *testing.T) {
	got := WithoutDataToken([]string{"A=1", RefusedVar + "=x", "BINO_DATA_TOKEN_X=2", "BINO_DATA_TOKENS=3"})
	if strings.Join(got, ",") != "A=1,BINO_DATA_TOKENS=3" {
		t.Errorf("got %v", got)
	}
}

func TestIsRefusedVarCase(t *testing.T) {
	for _, c := range []struct {
		name       string
		exact, any bool
	}{
		{"BINO_DATA_TOKEN", true, true},
		{"BINO_DATA_TOKEN_FINANCE", true, true},
		{"bino_data_token", false, true},
		{"Bino_Data_Token_Finance", false, true},
		{"bino_data_token_", false, false},
		{"BINO_DATA_TOKENS", false, false},
		{"HOME", false, false},
	} {
		if got := isRefusedVar(c.name, false); got != c.exact {
			t.Errorf("isRefusedVar(%q, exact) = %v", c.name, got)
		}
		if got := isRefusedVar(c.name, true); got != c.any {
			t.Errorf("isRefusedVar(%q, fold) = %v", c.name, got)
		}
	}
}
