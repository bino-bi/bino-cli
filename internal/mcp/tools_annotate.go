package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/engine"
	"bino.bi/bino/internal/schema"
)

type annotateInput struct {
	AnnotationInput
	Artefact   string `json:"artefact,omitempty" jsonschema:"metadata.name of the ReportArtefact to render for the check (default: the only one, or an error when the project has several)"`
	SkipRender bool   `json:"skip_render,omitempty" jsonschema:"do not render: the result then does not say whether the mark is drawn"`
	DryRun     bool   `json:"dry_run,omitempty" jsonschema:"check only, write and render nothing"`

	Scope  map[string]any `json:"scope,omitempty" jsonschema:"only for the page of review_report"`
	Review string         `json:"review,omitempty" jsonschema:"only for the page of review_report: return the new pages"`
}

type annotateOutput struct {
	Action  string                 `json:"action"`
	Name    string                 `json:"name"`
	File    string                 `json:"file"`
	Written bool                   `json:"written"`
	Spec    *schema.AnnotationSpec `json:"spec,omitempty"`
	// Drawn is nil when no render looked, or the engine does not say.
	Drawn    *bool    `json:"drawn,omitempty"`
	Pages    []string `json:"pages,omitempty"`
	Messages []string `json:"messages,omitempty"`
	// NewReview replaces what the page of review_report shows.
	NewReview *reviewReportOutput `json:"newReview,omitempty"`
}

func (h *handlers) registerPlanAnnotationTool(srv *mcpsdk.Server) {
	if h.deps.Annotations == nil {
		return
	}
	use := ""
	if !h.deps.ReadOnly {
		use = " To write it, use annotate."
	}
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "plan_annotation",
		Title:       "Plan an annotation",
		Annotations: readOnlyTool("Plan an annotation"),
		Description: "Check a new, changed or deleted Annotation and write nothing: returns the file, its full new content, the sha256 of the file it was made from, and messages. " +
			"It looks at the project and its data, not at a render, so it cannot see a point that more than one element answers to." + use,
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in AnnotationInput) (*mcpsdk.CallToolResult, AnnotationPlan, error) {
		plan, err := h.deps.Annotations.PlanAnnotation(ctx, in)
		if err != nil {
			return nil, AnnotationPlan{}, err
		}
		return nil, plan, nil
	})
}

func (h *handlers) registerAnnotateTool(srv *mcpsdk.Server) {
	if h.deps.Annotations == nil {
		return
	}
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "annotate",
		Title:       "Annotate the report",
		Annotations: destructiveTool("Annotate the report"),
		Description: "Create, change or delete an Annotation: a marker, frame, arrow, difference, pointer or bracket that PRINTS in the report at a component or one data point of it. " +
			"Take the point from list_points. Picks the name and the file (that of the target), checks the target and the point against the project and the data, writes, and then renders the report to say whether the mark is drawn (headless Chrome - slow; skip_render leaves that out). " +
			"A point that is not in the data is refused. After the render also one that no element or more than one answers to, with the points that work: nothing stays written then. skip_render and dry_run cannot see that. " +
			"A title or text prints only when the page has an AnnotationList: the result says when it has none. For a remark that must not print, see list_feedback.",
	}, h.annotate)
}

func (h *handlers) annotate(ctx context.Context, req *mcpsdk.CallToolRequest, in annotateInput) (*mcpsdk.CallToolResult, annotateOutput, error) {
	// also covers the file: two calls at once would plan from the same content
	buildMu.Lock()
	defer buildMu.Unlock()

	render := !in.SkipRender && !in.DryRun && (in.Action != "delete" || in.Review != "")
	artefact := ""
	if render {
		var err error
		if artefact, err = h.resolveArtefact(ctx, in.Artefact); err != nil {
			return nil, annotateOutput{}, err
		}
	}
	plan, err := h.deps.Annotations.PlanAnnotation(ctx, in.AnnotationInput)
	if err != nil {
		return nil, annotateOutput{}, err
	}
	out := annotateOutput{Action: plan.Action, Name: plan.Name, File: plan.File, Spec: plan.Spec, Messages: plan.Messages}
	if in.DryRun {
		return nil, out, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, annotateOutput{}, err
	}
	if err := h.deps.Annotations.ApplyAnnotation(plan); err != nil {
		return nil, annotateOutput{}, err
	}
	out.Written = true
	if !render {
		return nil, out, nil
	}

	r, err := h.renderReview(ctx, req, artefact)
	if ctx.Err() != nil {
		// nobody gets the answer, and the call will be repeated
		if err := h.deps.Annotations.RevertAnnotation(plan); err != nil {
			return nil, annotateOutput{}, fmt.Errorf("canceled, and the change could not be taken back: %w", err)
		}
		return nil, annotateOutput{}, ctx.Err()
	}
	if err != nil {
		out.Messages = append(out.Messages, fmt.Sprintf("The change is written, but the render to check it failed: %v", err))
		return nil, out, nil
	}
	if plan.Spec != nil {
		if refusal := out.look(r, *plan.Spec); refusal != "" {
			h.dropReview(r)
			if err := h.deps.Annotations.RevertAnnotation(plan); err != nil {
				return nil, annotateOutput{}, fmt.Errorf("%s The change could not be taken back: %w", refusal, err)
			}
			return nil, annotateOutput{}, errors.New(refusal + " Nothing was written.")
		}
	}
	if in.Review == "" {
		h.dropReview(r)
		return nil, out, nil
	}
	review, _, err := h.reviewOutput(r)
	if err != nil {
		out.Messages = append(out.Messages, fmt.Sprintf("The change is written, but its review could not be read: %v", err))
		return nil, out, nil
	}
	out.NewReview = &review
	text := fmt.Sprintf("Annotation %s: %s in %s.", out.Name, map[string]string{"create": "created", "update": "changed", "delete": "deleted"}[out.Action], out.File)
	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: text}}}, out, nil
}

// look says whether a render draws the mark. It returns a refusal when an end
// names no element or several.
func (o *annotateOutput) look(r *reviewRender, spec schema.AnnotationSpec) string {
	named := false
	for _, p := range r.Pages {
		for _, m := range p.Map.Marks {
			named = true
			if m.Name == o.Name && m.Box != nil && !slices.Contains(o.Pages, p.Map.Page) {
				o.Pages = append(o.Pages, p.Map.Page)
			}
		}
	}
	drawn := len(o.Pages) > 0
	if drawn {
		o.Drawn = &drawn
		return ""
	}
	ends := []schema.AnnotationTarget{spec.Target}
	if spec.To != nil {
		ends = append(ends, *spec.To)
	}
	for _, end := range ends {
		if refusal := pointRefusal(r, end); refusal != "" {
			return refusal
		}
	}
	if !named {
		o.Messages = append(o.Messages, fmt.Sprintf("The render does not say whether the mark is drawn: this needs template engine %s or newer.", engine.AnnotationNamesMinVersion))
		return ""
	}
	o.Drawn = &drawn
	o.Messages = append(o.Messages, "The mark is not drawn in the report "+r.Artefact+".")
	for _, w := range r.Build.Warnings {
		if strings.Contains(w, o.Name) {
			o.Messages = append(o.Messages, w)
		}
	}
	return ""
}

// maxRefusalPoints is how many points a refusal lists.
const maxRefusalPoints = 20

// pointRefusal says why a point cannot be marked, "" when it can: the
// component is drawn, but the point fits none or several of its elements.
func pointRefusal(r *reviewRender, end schema.AnnotationTarget) string {
	if end.Point == nil || *end.Point == (schema.AnnotationPoint{}) {
		return ""
	}
	var all, fits []schema.AnnotationPoint
	twice := false
	for _, p := range r.Pages {
		for _, a := range p.Map.Areas {
			c := p.Map.Components[a.Component]
			if c.Kind != end.Kind || c.Name != end.Name || c.Panel != end.Panel {
				continue
			}
			if a.Point == *end.Point {
				if !a.Ambiguous {
					return ""
				}
				twice = true
				continue
			} else if a.Ambiguous {
				continue
			}
			if !slices.Contains(all, a.Point) {
				all = append(all, a.Point)
			}
			if pointFits(a.Point, *end.Point) && !slices.Contains(fits, a.Point) {
				fits = append(fits, a.Point)
			}
		}
	}
	want := pointJSON(*end.Point)
	where := end.Kind + "/" + end.Name
	switch {
	case twice:
		return fmt.Sprintf("%s draws the point %s more than once, so a mark cannot name it. Points that work: %s.", where, want, pointList(all))
	case len(all) == 0 || len(fits) == 1:
		return ""
	case len(fits) > 1:
		return fmt.Sprintf("The point %s fits %d elements of %s, a mark needs exactly one. Use one of: %s.", want, len(fits), where, pointList(fits))
	default:
		return fmt.Sprintf("%s shows no element for the point %s. It shows: %s.", where, want, pointList(all))
	}
}

// pointFits reports whether an element has every value a point names. element
// is the part that a point means when it names none.
func pointFits(element, want schema.AnnotationPoint) bool {
	part := func(p schema.AnnotationPoint) string {
		if p.Part == "element" {
			return ""
		}
		return p.Part
	}
	free := func(want, got string) bool { return want == "" || want == got }
	return part(element) == part(want) && free(want.RowGroup, element.RowGroup) && free(want.Category, element.Category) &&
		free(want.SubCategory, element.SubCategory) && free(want.Date, element.Date) && free(want.Scenario, element.Scenario) && free(want.Row, element.Row)
}

func pointJSON(p schema.AnnotationPoint) string {
	raw, err := json.Marshal(p)
	if err != nil {
		return ""
	}
	return string(raw)
}

func pointList(points []schema.AnnotationPoint) string {
	var out []string
	for i, p := range points {
		if i == maxRefusalPoints {
			out = append(out, fmt.Sprintf("and %d more", len(points)-i))
			break
		}
		out = append(out, pointJSON(p))
	}
	return strings.Join(out, ", ")
}
