package config

import (
	"encoding/json"
	"fmt"
	"strings"

	"bino.bi/bino/internal/report/spec"
)

// Document captures the minimal metadata needed by the CLI to orchestrate
// downstream stages without committing to a full internal representation yet.
type Document struct {
	File           string                // Absolute path to the YAML file that produced this document.
	Position       int                   // 1-based index within the source file for multi-doc manifests.
	Kind           string                // Kind extracted from the manifest header.
	Name           string                // metadata.name value.
	Labels         map[string]string     // metadata.labels for constraint evaluation.
	Constraints    []*spec.Constraint    // metadata.constraints for conditional inclusion (parsed).
	Params         []LayoutPageParamSpec // metadata.params for LayoutPage parameter definitions.
	Raw            json.RawMessage       // Validated JSON payload for downstream consumers.
	OriginalRaw    json.RawMessage       // Original JSON before param expansion (for LayoutPages with params).
	MissingEnvVars []string              // Environment variables referenced but not set (no default).
	PageParams     map[string]string     // Effective param values of a LayoutPage expanded with params.
	Given          Given                 // What the use of the document gives it, for OpenReferences.

	source  string           // Text of File as the loader read it, shared by its documents.
	request *documentRequest // Set on a document that takes params and was filled for a request.
	varies  bool             // See VariesByRequest.
}

// Given is what a layoutPages entry, a query parameter of the route or a ref
// gives to a document.
type Given struct {
	Params []string        // Names of params that get a value, so their default does not count.
	Spec   json.RawMessage // The spec of a ref, merged over the spec of the document.
}

type documentHeader struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Metadata   struct {
		Name        string                `json:"name"`
		Labels      map[string]string     `json:"labels"`
		Constraints []any                 `json:"constraints"` // Supports string or object format
		Params      []LayoutPageParamSpec `json:"params"`      // Parameter definitions for LayoutPage
	} `json:"metadata"`
}

// MissingEnvVar represents an unresolved environment variable reference.
type MissingEnvVar struct {
	VarName string // Name of the missing environment variable.
	File    string // File where the variable was referenced.
}

// CheckMissingEnvVars aggregates all missing environment variables across documents.
// Returns an error if any documents have unresolved environment variables.
// The error message includes the variable names and their source files.
func CheckMissingEnvVars(docs []Document) error {
	var missing []MissingEnvVar
	seen := make(map[string]struct{})

	for _, doc := range docs {
		for _, varName := range doc.MissingEnvVars {
			key := varName + ":" + doc.File
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			missing = append(missing, MissingEnvVar{VarName: varName, File: doc.File})
		}
	}

	if len(missing) == 0 {
		return nil
	}

	var parts []string
	for _, m := range missing {
		parts = append(parts, fmt.Sprintf("%s in %s", m.VarName, m.File))
	}
	return fmt.Errorf("unresolved environment variables: %s", strings.Join(parts, ", "))
}

// CheckMissingEnvVarsExcluding aggregates all missing environment variables across documents,
// excluding any variable names in the provided set. Returns an error if any unresolved variables remain.
func CheckMissingEnvVarsExcluding(docs []Document, exclude map[string]struct{}) error {
	var missing []MissingEnvVar
	seen := make(map[string]struct{})

	for _, doc := range docs {
		for _, varName := range doc.MissingEnvVars {
			// Skip if this var is in the exclude list
			if _, ok := exclude[varName]; ok {
				continue
			}
			key := varName + ":" + doc.File
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			missing = append(missing, MissingEnvVar{VarName: varName, File: doc.File})
		}
	}

	if len(missing) == 0 {
		return nil
	}

	var parts []string
	for _, m := range missing {
		parts = append(parts, fmt.Sprintf("%s in %s", m.VarName, m.File))
	}
	return fmt.Errorf("unresolved environment variables: %s", strings.Join(parts, ", "))
}

// RefersToMissingEnvVar reports whether the text of doc has a reference to an
// environment variable that is not set, other than the names in exclude.
// MissingEnvVars alone is not enough: it is about all documents of the file.
func RefersToMissingEnvVar(doc Document, exclude map[string]struct{}) bool {
	missing := make(map[string]struct{})
	for _, name := range doc.MissingEnvVars {
		if _, ok := exclude[name]; !ok {
			missing[name] = struct{}{}
		}
	}
	if len(missing) == 0 {
		return false
	}
	trees, err := parseTemplates(doc.source, missing, nil)
	if err != nil || doc.Position > len(trees) {
		return true
	}
	raw, err := json.Marshal(trees[doc.Position-1])
	return err != nil || strings.Contains(string(raw), markerStart)
}

// CollectMissingEnvVars returns all missing environment variables across documents.
// Unlike CheckMissingEnvVars, it returns the list instead of an error.
func CollectMissingEnvVars(docs []Document) []MissingEnvVar {
	return CollectMissingEnvVarsExcluding(docs, nil)
}

// CollectMissingEnvVarsExcluding returns all missing environment variables across documents,
// excluding any variable names in the provided set.
func CollectMissingEnvVarsExcluding(docs []Document, exclude map[string]struct{}) []MissingEnvVar {
	var missing []MissingEnvVar
	seen := make(map[string]struct{})

	for _, doc := range docs {
		for _, varName := range doc.MissingEnvVars {
			// Skip if this var is in the exclude list
			if exclude != nil {
				if _, ok := exclude[varName]; ok {
					continue
				}
			}
			key := varName + ":" + doc.File
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			missing = append(missing, MissingEnvVar{VarName: varName, File: doc.File})
		}
	}
	return missing
}

// CollectLayoutPageParamNames returns a set of all parameter names defined in
// param-capable documents (LayoutPages and referenceable component kinds).
// These names can be used to exclude expected variables from the missing env var check.
// For select type params, also includes {name}_LABEL variant.
func CollectLayoutPageParamNames(docs []Document) map[string]struct{} {
	paramNames := make(map[string]struct{})
	for _, doc := range docs {
		if _, ok := ParamCapableKinds[doc.Kind]; !ok {
			continue
		}
		for _, param := range doc.Params {
			if param.Name != "" {
				paramNames[param.Name] = struct{}{}
				// For select params, also add the _LABEL variant
				if param.Type == "select" {
					paramNames[param.Name+"_LABEL"] = struct{}{}
				}
			}
		}
	}
	return paramNames
}
