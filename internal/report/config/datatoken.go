package config

import (
	"os"
	"strings"
	"sync"
)

// protectedVars are the environment variables that hold a data gateway
// token: BINO_DATA_TOKEN and the one [data] token names. Each is read once
// and then removed from the environment, so plugins, hooks, Chrome and other
// children never inherit it; bino children get it back from ChildEnv.
var protectedVars = struct {
	sync.Mutex
	vals map[string]protectedVar
}{vals: map[string]protectedVar{}}

type protectedVar struct {
	val string
	set bool
}

// ProtectVar reads name from the environment, keeps its value and removes
// it from the environment. Later calls for the same name do nothing.
func ProtectVar(name string) {
	if name == "" {
		return
	}
	protectedVars.Lock()
	defer protectedVars.Unlock()
	if _, ok := protectedVars.vals[name]; ok {
		return
	}
	val, set := os.LookupEnv(name)
	os.Unsetenv(name) //nolint:errcheck // unsetting cannot fail for a valid name
	protectedVars.vals[name] = protectedVar{val: strings.TrimSpace(val), set: set}
}

// ProtectedVar returns the value name had when ProtectVar read it.
func ProtectedVar(name string) (string, bool) {
	protectedVars.Lock()
	defer protectedVars.Unlock()
	v, ok := protectedVars.vals[name]
	return v.val, ok && v.set
}

// IsRefusedVar reports whether name holds a data gateway token.
func IsRefusedVar(name string) bool {
	protectedVars.Lock()
	defer protectedVars.Unlock()
	_, ok := protectedVars.vals[name]
	return ok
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
	val, _ := ProtectedVar(RefusedVar)
	return val
}

// Read the token before anything can start a child process.
func init() { ProtectVar(RefusedVar) }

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
	protectedVars.Lock()
	defer protectedVars.Unlock()
	for name, v := range protectedVars.vals {
		if v.set {
			env = append(env, name+"="+v.val)
		}
	}
	return env
}
