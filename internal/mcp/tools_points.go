package mcp

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/report/reviewmap"
	"bino.bi/bino/internal/schema"
)

// maxListedPoints caps the points of one result: a long table has thousands.
const maxListedPoints = 400

type listPointsInput struct {
	Component string `json:"component" jsonschema:"Kind/name or name of the component, e.g. ChartTime/revenue_trend: the document a page child refs, or metadata.name of an inline child"`
	Artefact  string `json:"artefact,omitempty" jsonschema:"metadata.name of the ReportArtefact to render (default: the only one, or an error when the project has several)"`
	Panel     string `json:"panel,omitempty" jsonschema:"label of one panel of a SmallMultiple (default: all panels)"`
}

type listedPoint struct {
	Panel string                 `json:"panel,omitempty"`
	Point schema.AnnotationPoint `json:"point"`
	// Ambiguous points match more than one element and draw nothing.
	Ambiguous bool `json:"ambiguous,omitempty"`
}

type listPointsOutput struct {
	Artefact string `json:"artefact"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	// Pages are the LayoutPages the component is drawn on.
	Pages  []string      `json:"pages"`
	File   string        `json:"file,omitempty"`
	Line   int           `json:"line,omitempty"`
	Panels []string      `json:"panels,omitempty"`
	Points []listedPoint `json:"points"`
	Total  int           `json:"total"`
	Note   string        `json:"note,omitempty"`
}

func (h *handlers) registerPointsTool(srv *mcpsdk.Server) {
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "list_points",
		Title:       "List rendered data points",
		Annotations: writeTool("List rendered data points"),
		Description: "List the data points (bars, value labels, table cells and rows) one component ACTUALLY shows, by rendering the report (runs headless Chrome - slow). " +
			"Each point has the exact form target.point of an Annotation takes; `part` is only there for a value label or a stack total. " +
			"A point marked ambiguous matches more than one element and cannot be a target. " +
			"Use it before you write an Annotation on a data point, instead of guessing raw values.",
	}, h.listPoints)
}

func (h *handlers) listPoints(ctx context.Context, req *mcpsdk.CallToolRequest, in listPointsInput) (*mcpsdk.CallToolResult, listPointsOutput, error) {
	buildMu.Lock()
	defer buildMu.Unlock()

	artefact, err := h.resolveArtefact(ctx, in.Artefact)
	if err != nil {
		return nil, listPointsOutput{}, err
	}
	r, err := h.renderReview(ctx, req, artefact)
	if err != nil {
		return nil, listPointsOutput{}, err
	}
	// nobody looks at these images, and kept they would push out the review a person has open
	defer h.dropReview(r)
	maps := make([]*reviewmap.Map, 0, len(r.Pages))
	for _, p := range r.Pages {
		maps = append(maps, p.Map)
	}
	out, err := pointsOf(maps, in.Component, in.Panel)
	if err != nil {
		return nil, listPointsOutput{}, err
	}
	out.Artefact = artefact
	return nil, out, nil
}

// pointsOf collects the distinct points of one component over all pages.
func pointsOf(maps []*reviewmap.Map, component, panel string) (listPointsOutput, error) {
	kind, name, err := findDrawn(maps, component)
	if err != nil {
		return listPointsOutput{}, err
	}
	out := listPointsOutput{Kind: kind, Name: name, Points: []listedPoint{}}
	type key struct {
		panel string
		point schema.AnnotationPoint
	}
	type place struct {
		file string
		line int
	}
	index := map[key]int{}
	var notes []string
	var places []place
	for _, m := range maps {
		mine := map[int]string{}
		for i, c := range m.Components {
			if c.Kind != kind || c.Name != name {
				continue
			}
			if !slices.Contains(out.Pages, m.Page) {
				out.Pages = append(out.Pages, m.Page)
			}
			// two pages can have different children with this name: then there is no one place
			if at := (place{c.File, c.Line}); !slices.Contains(places, at) {
				places = append(places, at)
			}
			if c.Panel != "" && !slices.Contains(out.Panels, c.Panel) {
				out.Panels = append(out.Panels, c.Panel)
			}
			if panel == "" || c.Panel == panel {
				mine[i] = c.Panel
			}
		}
		if len(mine) > 0 && m.Note != "" && !slices.Contains(notes, m.Note) {
			notes = append(notes, m.Note)
		}
		for _, a := range m.Areas {
			label, ok := mine[a.Component]
			if !ok {
				continue
			}
			k := key{label, a.Point}
			at, known := index[k]
			if !known {
				at = len(out.Points)
				index[k] = at
				out.Points = append(out.Points, listedPoint{Panel: label, Point: a.Point})
			}
			out.Points[at].Ambiguous = out.Points[at].Ambiguous || a.Ambiguous
		}
	}
	if panel != "" && !slices.Contains(out.Panels, panel) {
		if len(out.Panels) == 0 {
			return listPointsOutput{}, fmt.Errorf("%s %q has no panels", kind, name)
		}
		return listPointsOutput{}, fmt.Errorf("%s %q shows no panel %q, only: %s", kind, name, panel, strings.Join(out.Panels, ", "))
	}
	out.Total = len(out.Points)
	if out.Total == 0 && len(notes) == 0 {
		notes = append(notes, "This component shows no data points: use a target without point.")
	}
	if len(places) == 1 {
		out.File, out.Line = places[0].file, places[0].line
	} else {
		notes = append(notes, "It is defined at more than one place, so file and line are left out.")
	}
	if out.Total > maxListedPoints {
		out.Points = out.Points[:maxListedPoints]
		notes = append(notes, fmt.Sprintf("Only the first %d of %d points are listed. The others have the same form.", maxListedPoints, out.Total))
	}
	out.Note = strings.Join(notes, " ")
	return out, nil
}

// findDrawn resolves "Kind/name" or a name to one component that is drawn.
func findDrawn(maps []*reviewmap.Map, want string) (kind, name string, err error) {
	drawn := map[string]bool{}
	var matches []string
	for _, m := range maps {
		for _, c := range m.Components {
			if c.Name == "" {
				continue
			}
			ref := c.Kind + "/" + c.Name
			if drawn[ref] {
				continue
			}
			drawn[ref] = true
			if ref == want || c.Name == want {
				matches = append(matches, ref)
			}
		}
	}
	if slices.Contains(matches, want) {
		matches = []string{want}
	}
	switch len(matches) {
	case 1:
		kind, name, _ = strings.Cut(matches[0], "/")
		return kind, name, nil
	case 0:
		all := make([]string, 0, len(drawn))
		for ref := range drawn {
			all = append(all, ref)
		}
		sort.Strings(all)
		if len(all) == 0 {
			return "", "", fmt.Errorf("no component %q: the report draws no component with a name", want)
		}
		return "", "", fmt.Errorf("the report draws no component %q, only: %s", want, strings.Join(all, ", "))
	default:
		return "", "", fmt.Errorf("%q is not unique, use one of: %s", want, strings.Join(matches, ", "))
	}
}
