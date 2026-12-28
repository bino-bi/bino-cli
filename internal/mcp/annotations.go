package mcp

import (
	"context"
	"os"

	"bino.bi/bino/internal/schema"
)

// Annotations plans and writes changes of Annotation documents. The CLI layer
// implements it, like Authoring. When nil, plan_annotation and annotate are not
// registered.
type Annotations interface {
	// PlanAnnotation checks a change and returns the file as it would be. It
	// writes nothing, renders nothing and needs no writable project.
	PlanAnnotation(ctx context.Context, in AnnotationInput) (AnnotationPlan, error)
	// ApplyAnnotation writes a plan. It refuses when the file changed since.
	ApplyAnnotation(plan AnnotationPlan) error
	// RevertAnnotation takes back what ApplyAnnotation wrote, unless the file
	// changed since.
	RevertAnnotation(plan AnnotationPlan) error
}

// AnnotationInput is one change of an Annotation document.
type AnnotationInput struct {
	Action string `json:"action" jsonschema:"create, update or delete"`
	Name   string `json:"name,omitempty" jsonschema:"metadata.name of the Annotation. Required for update and delete; create makes one up from the target when it is left out"`

	Target *schema.AnnotationTarget `json:"target,omitempty" jsonschema:"what the mark points at: kind and name of a component, for a SmallMultiple also panel, and point for one data point, with the raw values of the data. Required for create"`
	To     *schema.AnnotationTarget `json:"to,omitempty" jsonschema:"the second end, on the same page: the end of an arrow, the second value of a difference, the last row of a bracket, or the second data point of a frame"`
	Mark   string                   `json:"mark,omitempty" jsonschema:"marker (default), frame, arrow, difference, pointer or bracket"`
	Title  string                   `json:"title,omitempty" jsonschema:"printed in bold by an AnnotationList of the page"`
	Text   string                   `json:"text,omitempty" jsonschema:"inline Markdown, printed by an AnnotationList of the page. Do not write a difference as a number: use the mark difference, Bino computes it"`

	Color            string `json:"color,omitempty" jsonschema:"name of a color of the bn-annotation style"`
	MarkText         string `json:"markText,omitempty" jsonschema:"frame, bracket: a text at the mark"`
	MarkTextPosition string `json:"markTextPosition,omitempty" jsonschema:"frame: beside (default) or above"`
	Percent          *bool  `json:"percent,omitempty" jsonschema:"difference, bracket: add the relative difference"`
	Digits           *int   `json:"digits,omitempty" jsonschema:"difference: digits of the absolute difference"`
	Sentiment        string `json:"sentiment,omitempty" jsonschema:"difference: good-up (default) or good-down"`
	Highlight        *bool  `json:"highlight,omitempty" jsonschema:"difference: draw a frame around the relative difference"`

	Remove []string `json:"remove,omitempty" jsonschema:"update: spec fields to take out, e.g. [\"title\", \"to\"]. A field you leave out stays as it is"`
}

// AnnotationPlan is a checked change that is not written yet. Everything a
// server needs that writes the file itself is in it.
type AnnotationPlan struct {
	Action string `json:"action"`
	Name   string `json:"name"`
	// File is relative to the project root.
	File string `json:"file"`
	// NewFile is set when the file does not exist yet, DeleteFile when the
	// Annotation was the only document in it. Content is empty then.
	NewFile    bool   `json:"newFile,omitempty"`
	DeleteFile bool   `json:"deleteFile,omitempty"`
	Content    string `json:"content,omitempty"`
	// BaseSHA256 is the hex sha256 of the file the plan was made from, empty for
	// a new one.
	BaseSHA256 string `json:"baseSha256,omitempty"`
	// Spec is the Annotation after the change, nil for delete.
	Spec *schema.AnnotationSpec `json:"spec,omitempty"`
	// Messages say what to know about the change, e.g. that no list prints the text.
	Messages []string `json:"messages,omitempty"`

	// Before is the content of the file the plan was made from.
	Before string `json:"-"`
	// Mode and Link are those of the file, so a revert can bring them back.
	Mode os.FileMode `json:"-"`
	Link string      `json:"-"`
}
