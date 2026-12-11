package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"bino.bi/bino/internal/runtimecfg"
)

const statelessChildEnv = "BINO_TEST_STATELESS_CHILD"

// TestStatelessChildProcess is not a test on its own: the stderr test re-runs
// the test binary with statelessChildEnv set, and this then acts as `bino`.
func TestStatelessChildProcess(t *testing.T) {
	if os.Getenv(statelessChildEnv) == "" {
		t.Skip("helper process only")
	}
	app := New()
	app.root.SetArgs(strings.Split(os.Getenv(statelessChildEnv), " "))
	err := app.Execute(context.Background())
	if code, ok := ExitCodeFromError(err); ok {
		os.Exit(code)
	}
	if err != nil {
		os.Exit(99)
	}
	os.Exit(0)
}

// The whole root command runs in a separate process with an empty profile
// (setup not done, update check enabled), so anything it prints is seen.
func TestStatelessBuild_StderrIsOneJSONObject(t *testing.T) {
	home := t.TempDir()
	missing := filepath.Join(home, "missing.yaml")

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestStatelessChildProcess$")
	env := []string{}
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "CI=") || strings.HasPrefix(kv, "BINO_DISABLE_UPDATE_CHECK=") ||
			strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "XDG_CONFIG_HOME=") {
			continue
		}
		env = append(env, kv)
	}
	cmd.Env = append(env,
		"HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"),
		statelessChildEnv+"=build --stateless "+missing,
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("exit = %v, want exit code 1; stderr=%q", err, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	dec := json.NewDecoder(bytes.NewReader(stderr.Bytes()))
	var got statelessError
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("stderr is not JSON: %v; stderr=%q", err, stderr.String())
	}
	if dec.More() {
		t.Fatalf("stderr has more than one JSON value: %q", stderr.String())
	}
	if rest := strings.TrimSpace(stderr.String()[dec.InputOffset():]); rest != "" {
		t.Fatalf("stderr has trailing output %q", rest)
	}
	if got.Code != statelessErrInvalidInput {
		t.Errorf("code = %q, want %q", got.Code, statelessErrInvalidInput)
	}
}

func TestReadStatelessInput_Limit(t *testing.T) {
	const limit = 16
	restore := runtimecfg.SetForTests(runtimecfg.Config{MaxManifestBytes: limit})
	defer restore()

	read := func(t *testing.T, fromFile bool, data string) ([]byte, *statelessError) {
		t.Helper()
		cmd := &cobra.Command{}
		if !fromFile {
			cmd.SetIn(strings.NewReader(data))
			return readStatelessInput(cmd, "-")
		}
		path := filepath.Join(t.TempDir(), "report.yaml")
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return readStatelessInput(cmd, path)
	}

	for _, fromFile := range []bool{false, true} {
		name := "stdin"
		if fromFile {
			name = "file"
		}
		t.Run(name, func(t *testing.T) {
			atLimit := strings.Repeat("a", limit)
			got, serr := read(t, fromFile, atLimit)
			if serr != nil {
				t.Fatalf("input at limit: unexpected error %v", serr)
			}
			if string(got) != atLimit {
				t.Errorf("input at limit: got %d bytes, want %d", len(got), limit)
			}

			_, serr = read(t, fromFile, atLimit+"b")
			if serr == nil || serr.Code != statelessErrInvalidInput {
				t.Fatalf("input over limit: got %v, want invalid_input", serr)
			}
			if !strings.Contains(serr.Message, "16") {
				t.Errorf("message %q does not name the limit", serr.Message)
			}
		})
	}
}

func TestReadStatelessInput_NoLimit(t *testing.T) {
	restore := runtimecfg.SetForTests(runtimecfg.Config{MaxManifestBytes: 0})
	defer restore()
	cmd := &cobra.Command{}
	big := strings.Repeat("a", 1<<20)
	cmd.SetIn(strings.NewReader(big))
	got, serr := readStatelessInput(cmd, "-")
	if serr != nil || len(got) != len(big) {
		t.Fatalf("got %d bytes, err %v; want %d bytes", len(got), serr, len(big))
	}
}
