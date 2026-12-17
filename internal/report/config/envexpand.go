package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// envVarPattern matches ${VAR} and ${VAR:default} syntax, where VAR is an identifier.
// Any other ${...} is left alone, so browser-side placeholders like ${data.kpi[0].ac1} survive.
// It does NOT match escaped sequences like \${VAR}.
var envVarPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?::([^}]*))?\}`)

// RefusedVar is never expanded: the data gateway token is read by bino
// itself and must not reach a manifest, a query or a rendered page. The
// variable [data] token names is refused the same way (see ProtectVar).
const RefusedVar = "BINO_DATA_TOKEN"

// RefusedVarError reports a ${NAME} reference in s to a data token
// variable, or nil.
func RefusedVarError(s string) error {
	for _, m := range VarRefs(s) {
		if name := s[m[2]:m[3]]; IsRefusedVar(name) {
			return fmt.Errorf("${%s} cannot be used here: bino sends the data gateway token only to data gateways", name)
		}
	}
	return nil
}

// RefusedEnvKeyError reports a bino.toml env table that sets a data token
// variable, or nil. bino removes the token from its environment, so a value
// set there would only reach plugins, hooks and Chrome.
func RefusedEnvKeyError(keys map[string]string) error {
	for name := range keys {
		if IsRefusedVar(name) {
			return fmt.Errorf("%s cannot be set in bino.toml: set it in the environment or use [data] token", name)
		}
	}
	return nil
}

// escapePlaceholder is used to temporarily replace \${ during expansion.
const escapePlaceholder = "\x00BINO_ESC_DOLLAR_BRACE\x00"

// LookupFunc is a function that looks up a variable value by name.
// It returns the value and true if found, or empty string and false if not found.
type LookupFunc func(name string) (string, bool)

// EnvLookup returns a LookupFunc that uses os.LookupEnv. It never returns
// a data token variable, so a param of that name cannot pick up the token.
func EnvLookup() LookupFunc {
	return func(name string) (string, bool) {
		if IsRefusedVar(name) {
			return "", false
		}
		return os.LookupEnv(name)
	}
}

// MapLookup returns a LookupFunc that uses a map for lookups.
func MapLookup(m map[string]string) LookupFunc {
	return func(name string) (string, bool) {
		v, ok := m[name]
		return v, ok
	}
}

// ChainLookup returns a LookupFunc that tries multiple lookups in order.
// Returns the first successful lookup.
func ChainLookup(lookups ...LookupFunc) LookupFunc {
	return func(name string) (string, bool) {
		for _, lookup := range lookups {
			if v, ok := lookup(name); ok {
				return v, true
			}
		}
		return "", false
	}
}

// VarRefs returns the submatch byte offsets of every ${VAR} and
// ${VAR:default} reference in s that ExpandVars would expand: [start, end,
// name start, name end, default start, default end] (the default pair is -1
// without a colon). Escaped \${VAR} sequences are skipped.
func VarRefs(s string) [][]int {
	all := envVarPattern.FindAllStringSubmatchIndex(s, -1)
	out := all[:0]
	for _, m := range all {
		if m[0] > 0 && s[m[0]-1] == '\\' {
			continue
		}
		out = append(out, m)
	}
	return out
}

// ExpandEnvVars replaces environment variable references in the input string.
//
// Supported syntax:
//   - ${VAR}         - replaced with the value of VAR, or empty string if not set
//   - ${VAR:default} - replaced with the value of VAR, or "default" if not set
//   - \${VAR}        - escape sequence, replaced with literal ${VAR}
//
// Returns the expanded string and a slice of variable names that were referenced
// but not set (and had no default value). The caller can use this list to warn
// or error depending on the context.
func ExpandEnvVars(s string) (expanded string, missingVars []string) {
	return ExpandVars(s, EnvLookup())
}

// ExpandVars replaces variable references in the input string using the provided lookup function.
//
// Supported syntax:
//   - ${VAR}         - replaced with the value of VAR, or empty string if not set
//   - ${VAR:default} - replaced with the value of VAR, or "default" if not set
//   - \${VAR}        - escape sequence, replaced with literal ${VAR}
//
// Returns the expanded string and a slice of variable names that were referenced
// but not set (and had no default value). The caller can use this list to warn
// or error depending on the context.
func ExpandVars(s string, lookup LookupFunc) (expanded string, missingVars []string) {
	// Step 1: Replace escaped \${ with a placeholder
	s = strings.ReplaceAll(s, `\${`, escapePlaceholder)

	// Step 2: Expand variables using the provided lookup
	seen := make(map[string]struct{})
	expanded = envVarPattern.ReplaceAllStringFunc(s, func(match string) string {
		parts := envVarPattern.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}

		varName := parts[1]
		if IsRefusedVar(varName) {
			return match
		}
		// hasDefault is true if the colon syntax was used (even with empty default)
		// The regex captures the colon group only if ":" is present.
		// We detect this by checking if the match contains ":" after the var name.
		hasDefault := strings.Contains(match, varName+":")
		defaultValue := ""
		if hasDefault && len(parts) >= 3 {
			defaultValue = parts[2]
		}

		if val, ok := lookup(varName); ok {
			return val
		}

		// Variable not set
		if hasDefault {
			return defaultValue
		}

		// Track missing variable (only once per name)
		if _, alreadySeen := seen[varName]; !alreadySeen {
			seen[varName] = struct{}{}
			missingVars = append(missingVars, varName)
		}
		return ""
	})

	// Step 3: Restore escaped sequences to literal ${
	expanded = strings.ReplaceAll(expanded, escapePlaceholder, "${")

	return expanded, missingVars
}
