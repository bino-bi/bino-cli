package config

import (
	"os"
	"runtime"
	"strings"
)

// dataTokens are the data gateway tokens bino started with: BINO_DATA_TOKEN
// and every BINO_DATA_TOKEN_<NAME>. init reads them once and removes them
// from the environment, so plugins, hooks, Chrome and other children never
// inherit them; bino children get them back from ChildEnv. The set is fixed
// for the life of the process.
var dataTokens = map[string]string{}

func init() {
	for _, e := range os.Environ() {
		name, val, _ := strings.Cut(e, "=")
		if IsRefusedVar(name) {
			dataTokens[tokenKey(name)] = strings.TrimSpace(val)
			os.Unsetenv(name) //nolint:errcheck // unsetting cannot fail for a valid name
		}
	}
}

// envFoldCase is true where environment names ignore case.
var envFoldCase = runtime.GOOS == "windows"

// IsRefusedVar reports whether name holds a data gateway token:
// BINO_DATA_TOKEN or BINO_DATA_TOKEN_<NAME>, in any case on Windows.
func IsRefusedVar(name string) bool { return isRefusedVar(name, envFoldCase) }

func isRefusedVar(name string, foldCase bool) bool {
	if foldCase {
		name = strings.ToUpper(name)
	}
	return name == RefusedVar || strings.HasPrefix(name, RefusedVar+"_") && len(name) > len(RefusedVar)+1
}

// tokenKey is the key of name in dataTokens: upper case where the
// environment ignores case.
func tokenKey(name string) string {
	if envFoldCase {
		return strings.ToUpper(name)
	}
	return name
}

// DataTokenVar returns the value the data token variable name had when
// bino started.
func DataTokenVar(name string) (string, bool) {
	v, ok := dataTokens[tokenKey(name)]
	return v, ok
}

// TokenVarName is NAME when a [data] token value is "${NAME}", else "".
func TokenVarName(token string) string {
	token = strings.TrimSpace(token)
	if strings.HasPrefix(token, "${") && strings.HasSuffix(token, "}") {
		return token[2 : len(token)-1]
	}
	return ""
}

// DataToken returns BINO_DATA_TOKEN as the process started with it.
func DataToken() string {
	return dataTokens[RefusedVar]
}

// WithoutDataToken returns env without any data token variable.
func WithoutDataToken(env []string) []string {
	out := make([]string, 0, len(env))
	for _, e := range env {
		name, _, _ := strings.Cut(e, "=")
		if !IsRefusedVar(name) {
			out = append(out, e)
		}
	}
	return out
}

// ChildEnv is the environment for a child bino process: the current one
// plus extra, with the data token variables passed on so the child can read
// gateways.
func ChildEnv(extra ...string) []string {
	env := append(WithoutDataToken(os.Environ()), extra...)
	for name, val := range dataTokens {
		env = append(env, name+"="+val)
	}
	return env
}
