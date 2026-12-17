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
		return
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestDataTokenLeavesTheEnvironment$") //nolint:gosec // re-runs this test binary
	cmd.Env = append(os.Environ(), "BINO_TEST_DATA_TOKEN_CHILD=1", RefusedVar+"=tok-child")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child: %v\n%s", err, out)
	}
}

func TestWithoutDataToken(t *testing.T) {
	got := WithoutDataToken([]string{"A=1", RefusedVar + "=x", "BINO_DATA_TOKEN_X=2"})
	if strings.Join(got, ",") != "A=1,BINO_DATA_TOKEN_X=2" {
		t.Errorf("got %v", got)
	}
}
