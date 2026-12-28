// Package reviewmap is the format of the file `bino build --review-map` writes
// next to a PNG: which component and which data point is where on the image.
//
// The MCP tools read it, and so does a host that runs bino in a container and
// has only files and flags. Everything they need is in it, and no absolute path.
package reviewmap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"bino.bi/bino/internal/schema"
)

// Version is the format version. It goes up only when an older reader would
// read the file wrong; a new field alone does not change it.
const Version = 1

// MaxAreas is the number of data point boxes kept per image.
const MaxAreas = 5000

// Suffix replaces ".png" in the name of the image.
const Suffix = ".map.json"

// Map describes one image.
type Map struct {
	Version int `json:"version"`
	// Page is the metadata.name of the LayoutPage, with "#A=1" at the end when
	// the report gives it params. Empty for the image of a single component.
	Page string `json:"page,omitempty"`
	// Width and Height are the size in CSS px. The image is Scale times larger.
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Scale  float64 `json:"scale"`
	// Components has one entry per place a component is drawn at.
	Components []Component `json:"components"`
	// Areas are the data points. Boxes overlap (a label lies on its bar): the
	// smallest one under a position is the one that is meant.
	Areas []Area `json:"areas"`
	// OmittedAreas counts the data points over MaxAreas that are missing.
	OmittedAreas int `json:"omittedAreas,omitempty"`
	// Marks are the annotations of the page, one entry per drawn mark.
	Marks []Mark `json:"marks,omitempty"`
	// Note says why data points are missing, if they are.
	Note string `json:"note,omitempty"`
}

// Box is x, y, width and height in CSS px from the top-left corner. That of a
// component ends where the cell around it cuts it off.
type Box [4]float64

// Component is one drawn component, named as an Annotation target names it.
type Component struct {
	Kind string `json:"kind"`
	// Name is empty for an inline child without one. It cannot be a target,
	// and File and Line are then those of the page.
	Name  string `json:"name"`
	Panel string `json:"panel,omitempty"`
	Box   Box    `json:"box"`
	// File is relative to the project root. Line is 1-based.
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
}

// Area is one drawn data point.
type Area struct {
	// Component is an index into Map.Components.
	Component int `json:"component"`
	Box       Box `json:"box"`
	// Point is what target.point of an Annotation takes.
	Point schema.AnnotationPoint `json:"point"`
	// Value is the number behind the element, Text what is printed there. A
	// bar has only the first, its label only the second.
	Value *float64 `json:"value,omitempty"`
	Text  string   `json:"text,omitempty"`
	// Ambiguous marks a point that an Annotation cannot name: more than one
	// element answers to it, its chart has no name of its own, or it is the row
	// REST that sums up what is over a limit.
	Ambiguous bool `json:"ambiguous,omitempty"`
}

// Mark is what an Annotation draws. Box is nil when the page shows no mark for it.
type Mark struct {
	Name string `json:"name"`
	Box  *Box   `json:"box,omitempty"`
	// Spec is the document, so a reader can offer to change it.
	Spec *schema.AnnotationSpec `json:"spec,omitempty"`
	File string                 `json:"file,omitempty"`
	Line int                    `json:"line,omitempty"`
}

// PathFor returns the path of the map of an image.
func PathFor(pngPath string) string {
	return strings.TrimSuffix(pngPath, filepath.Ext(pngPath)) + Suffix
}

// Read reads a map file and refuses a version this build does not know.
func Read(path string) (*Map, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the caller names a file of its own build
	if err != nil {
		return nil, fmt.Errorf("read review map: %w", err)
	}
	var m Map
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("read review map %s: %w", filepath.Base(path), err)
	}
	if m.Version != Version {
		return nil, fmt.Errorf("review map %s has format version %d, this bino reads %d", filepath.Base(path), m.Version, Version)
	}
	return &m, nil
}
