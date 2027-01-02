package config

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"bino.bi/bino/internal/report/spec"
)

// DocumentError locates a loader failure in a manifest file. Editor
// diagnostic converters unwrap it with errors.As to position squiggles
// without parsing the error message text - rewording a loader message can
// then never silently downgrade diagnostics to unpositioned.
//
// Error() reproduces the exact strings the loader has always emitted
// ("<op> <file>: <err>" / "<op> <file> document <n>: <err>"), so callers that
// still match on text keep working.
type DocumentError struct {
	// Op names the failing loader stage: "read", "decode", "marshal", "header".
	Op string
	// File is the manifest path as the loader reports it.
	File string
	// Position is the 1-based document index within a multi-doc file;
	// 0 means the failure concerns the whole file.
	Position int
	// Err is the underlying cause.
	Err error
}

func (e *DocumentError) Error() string {
	if e.Position > 0 {
		return fmt.Sprintf("%s %s document %d: %v", e.Op, e.File, e.Position, e.Err)
	}
	return fmt.Sprintf("%s %s: %v", e.Op, e.File, e.Err)
}

func (e *DocumentError) Unwrap() error { return e.Err }

// SourceError ties a build-time failure (a query, a render) to the manifest
// document it came from, so `--log-format json` can report file and line.
// Error() is the cause's message unchanged.
type SourceError struct {
	File     string
	Position int
	// Line and Column are set when the place in the document is known.
	Line, Column int
	Err          error
}

// WithSource wraps err with the location of doc. A nil err stays nil.
func WithSource(doc Document, err error) error {
	if err == nil {
		return nil
	}
	return &SourceError{File: doc.File, Position: doc.Position, Err: err}
}

func (e *SourceError) Error() string { return e.Err.Error() }

func (e *SourceError) Unwrap() error { return e.Err }

// FieldPlace is where a field is written in a manifest file.
type FieldPlace struct {
	Position     int    // of the document in the file
	Path         string // from the top of this document
	Line, Column int    // 0 when the file does not have the document any more
}

var pathIndex = regexp.MustCompile(`\[(\d+)\]`)

// holderOf returns the document that holds an inline definition, and the path
// there, like spec.children.1.spec.dataset.0.
func holderOf(doc Document) (position int, path string) {
	var header struct {
		Metadata struct {
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
	}
	_ = json.Unmarshal(doc.Raw, &header)                                               //nolint:errcheck // no annotations, no place
	position, _ = strconv.Atoi(header.Metadata.Annotations["bino.bi/source-position"]) //nolint:errcheck // 0 means unknown
	return position, pathIndex.ReplaceAllString(header.Metadata.Annotations["bino.bi/source-path"], ".$1")
}

// PlaceOf returns where the field at path, like spec.source, is written. An inline
// definition is in the document that holds it.
func PlaceOf(doc Document, path string) FieldPlace {
	place, holder := FieldPlace{Position: doc.Position, Path: path}, ""
	if doc.Position < 1 {
		place.Position, holder = holderOf(doc)
	}
	data, err := os.ReadFile(doc.File)
	if err != nil {
		return place
	}
	nodes, _ := spec.ParseYAMLNodes(string(data)) //nolint:errcheck // the documents before a parse error are enough
	nodes = spec.ManifestNodes(nodes)
	if place.Position < 1 || place.Position > len(nodes) {
		return place
	}
	root := nodes[place.Position-1]
	if holder != "" {
		// The path has an index for the one DataSet that is no list, too. A field
		// that is not there has the place of the field above.
		if key, isFirst := strings.CutSuffix(holder, ".0"); isFirst {
			line, column, _ := spec.ResolvePathPosition(root, key+".?")
			if l, c, _ := spec.ResolvePathPosition(root, holder); l == line && c == column {
				holder = key
			}
		}
		place.Path = holder + strings.TrimPrefix(path, "spec")
	}
	place.Line, place.Column, _ = spec.ResolvePathPosition(root, place.Path)
	return place
}
