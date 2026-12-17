package config

import (
	"os"
	"strings"
	"sync"
)

// DataToken returns BINO_DATA_TOKEN as the process started with it. The
// first call removes it from the environment, so plugins, hooks, Chrome and
// other children never inherit it; bino children get it back from ChildEnv.
var DataToken = sync.OnceValue(func() string {
	token := strings.TrimSpace(os.Getenv(RefusedVar))
	os.Unsetenv(RefusedVar) //nolint:errcheck // unsetting cannot fail for a valid name
	return token
})

// Read the token before anything can start a child process.
func init() { DataToken() }

// WithoutDataToken returns env without a BINO_DATA_TOKEN entry.
func WithoutDataToken(env []string) []string {
	out := make([]string, 0, len(env))
	for _, e := range env {
		if !strings.HasPrefix(e, RefusedVar+"=") {
			out = append(out, e)
		}
	}
	return out
}

// ChildEnv is the environment for a child bino process: the current one
// plus extra, with the data token passed on so the child can read gateways.
func ChildEnv(extra ...string) []string {
	env := append(WithoutDataToken(os.Environ()), extra...)
	if token := DataToken(); token != "" {
		env = append(env, RefusedVar+"="+token)
	}
	return env
}
