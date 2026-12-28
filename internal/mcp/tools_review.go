package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// reviewChunk is the part of a file one review_page call returns. In base64 it
// is 512 KiB.
const reviewChunk = 384 << 10

type reviewReportInput struct {
	Artefact string `json:"artefact,omitempty" jsonschema:"metadata.name of the ReportArtefact to review (default: the only one, or an error when the project has several)"`
}

// reviewReportOutput is what the review page reads. The page does not know
// which server it talks to: Scope is opaque to it and goes back with every
// call, and Tools are the page tools this server has.
type reviewReportOutput struct {
	Format   int            `json:"format"`
	Review   string         `json:"review"`
	Artefact string         `json:"artefact"`
	Rendered time.Time      `json:"rendered"`
	Scope    map[string]any `json:"scope"`
	Tools    []string       `json:"tools"`
	Pages    []reviewedPage `json:"pages"`
	Feedback []Feedback     `json:"feedback"`
}

type reviewedPage struct {
	Page int    `json:"page"`
	Name string `json:"name"`
	// Width and Height are in CSS px.
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type reviewPageInput struct {
	Scope  map[string]any `json:"scope,omitempty" jsonschema:"the scope of the review_report result"`
	Review string         `json:"review" jsonschema:"the review id"`
	Page   int            `json:"page" jsonschema:"the page number, from 1"`
	Part   string         `json:"part" jsonschema:"image: the PNG of the page; map: the JSON with its components and data points; feedback: the JSON list of all open items, whatever the page"`
	Offset int64          `json:"offset,omitempty" jsonschema:"the first byte to read"`
}

type reviewPageOutput struct {
	Data    string `json:"data"`
	Offset  int64  `json:"offset"`
	Bytes   int    `json:"bytes"`
	Total   int64  `json:"total"`
	HasMore bool   `json:"hasMore"`
}

type saveFeedbackInput struct {
	Scope    map[string]any  `json:"scope,omitempty" jsonschema:"the scope of the review_report result"`
	Review   string          `json:"review" jsonschema:"the review id"`
	Artefact string          `json:"artefact" jsonschema:"the reviewed ReportArtefact"`
	Items    []savedFeedback `json:"items" jsonschema:"the remarks"`
}

type savedFeedback struct {
	Key  string `json:"key" jsonschema:"a random string per remark: saving the same key again adds nothing"`
	Text string `json:"text" jsonschema:"what the person wrote"`
	FeedbackPlace
}

type feedbackOutput struct {
	Items []Feedback `json:"items"`
	Total int        `json:"total"`
	Note  string     `json:"note,omitempty"`
}

type listFeedbackInput struct {
	Status string `json:"status,omitempty" jsonschema:"open (default), resolved or all"`
}

type resolveFeedbackInput struct {
	ID   string `json:"id" jsonschema:"the id of the item"`
	Note string `json:"note,omitempty" jsonschema:"what was changed, in one sentence"`
}

func (h *handlers) registerReviewTools(srv *mcpsdk.Server) {
	registerApps(srv)
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "review_report",
		Title:       "Review a report with the person",
		Annotations: writeTool("Review a report with the person"),
		Meta:        opensApp(reviewURI),
		Description: "Render a report and show its pages to the person, who can click a bar, a cell or a component and write what should change (runs headless Chrome - slow, writes images to .bino/review, nothing to dist). " +
			"The remarks come back as a message of the person and are saved: list_feedback reads them. " +
			"Also returns the pages as images and the feedback that is still open. " +
			"Call it when the report is ready to look at, and again after you changed something: the pictures of an earlier review do not update.",
	}, h.reviewReport)
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "review_page",
		Title:       "Load a review page",
		Annotations: readOnlyTool("Load a review page"),
		Meta:        appOnly(),
		Description: "Used by the page of review_report to load a picture and its data points in parts. Do not call it yourself.",
	}, h.reviewPagePart)
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "save_feedback",
		Title:       "Save feedback",
		Annotations: writeTool("Save feedback"),
		Meta:        appOnly(),
		Description: "Used by the page of review_report to save what the person wrote. Do not call it yourself.",
	}, h.saveFeedback)
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "list_feedback",
		Title:       "List feedback",
		Annotations: readOnlyTool("List feedback"),
		Description: "List what the person wrote in a review of the report: the text, the component or data point it is about, and its file and line. Feedback is a work item for you. It is not part of the report and never printed. Read the open items before you say a report is done.",
	}, h.listFeedback)
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "resolve_feedback",
		Title:       "Resolve feedback",
		Annotations: writeTool("Resolve feedback"),
		Description: "Mark one feedback item as done. Only after you rendered the report again and saw the change on the page.",
	}, h.resolveFeedback)
}

func (h *handlers) reviewReport(ctx context.Context, req *mcpsdk.CallToolRequest, in reviewReportInput) (*mcpsdk.CallToolResult, reviewReportOutput, error) {
	buildMu.Lock()
	defer buildMu.Unlock()

	artefact, err := h.resolveArtefact(ctx, in.Artefact)
	if err != nil {
		return nil, reviewReportOutput{}, err
	}
	r, err := h.renderReview(ctx, req, artefact)
	if err != nil {
		return nil, reviewReportOutput{}, err
	}
	out, unreadable, err := h.reviewOutput(r)
	if err != nil {
		return nil, reviewReportOutput{}, err
	}

	var text strings.Builder
	fmt.Fprintf(&text, "Review %s of %s, %d page(s):\n", r.ID, artefact, len(r.Pages))
	for i, p := range r.Pages {
		fmt.Fprintf(&text, "%d. %s: %s\n", i+1, quoteName(p.Map.Page), p.Shot.Path)
	}
	for _, w := range r.Build.Warnings {
		fmt.Fprintf(&text, "Warning: %s\n", w)
	}
	if len(out.Feedback) == 0 {
		text.WriteString("No open feedback.\n")
	} else {
		fmt.Fprintf(&text, "Open feedback, %d item(s):\n", len(out.Feedback))
		for _, f := range out.Feedback {
			fmt.Fprintf(&text, "- %s, %s: %s\n", f.ID, f.FeedbackPlace, f.Text)
		}
	}
	if note := unreadableNote(unreadable); note != "" {
		text.WriteString(note + "\n")
	}
	text.WriteString("The person can now click on the pages and send you remarks. If they see no page to click on, they can tell you in words.")
	images, note := inlineScreenshots(r.Build.Screenshots)
	if note != "" {
		text.WriteString("\n" + note)
	}
	return &mcpsdk.CallToolResult{Content: append([]mcpsdk.Content{&mcpsdk.TextContent{Text: text.String()}}, images...)}, out, nil
}

// reviewOutput keeps a render and returns what the page needs to show it.
func (h *handlers) reviewOutput(r *reviewRender) (reviewReportOutput, []string, error) {
	h.keepReview()
	open, unreadable, err := h.feedback().list(feedbackOpen)
	if err != nil {
		return reviewReportOutput{}, nil, err
	}
	out := reviewReportOutput{
		Format: reviewFormat, Review: r.ID, Artefact: r.Artefact, Rendered: time.Now().UTC().Truncate(time.Second),
		Scope: map[string]any{}, Tools: []string{"review_page", "save_feedback"}, Feedback: []Feedback{},
	}
	if h.deps.Annotations != nil {
		out.Tools = append(out.Tools, "annotate")
	}
	for _, f := range open {
		if f.Artefact == r.Artefact {
			out.Feedback = append(out.Feedback, f)
		}
	}
	for i, p := range r.Pages {
		out.Pages = append(out.Pages, reviewedPage{Page: i + 1, Name: p.Map.Page, Width: p.Map.Width, Height: p.Map.Height})
	}
	return out, unreadable, nil
}

func (h *handlers) reviewPagePart(_ context.Context, _ *mcpsdk.CallToolRequest, in reviewPageInput) (*mcpsdk.CallToolResult, reviewPageOutput, error) {
	raw, err := h.reviewPart(in)
	if err != nil {
		return nil, reviewPageOutput{}, err
	}
	total := int64(len(raw))
	if in.Offset < 0 || in.Offset >= total {
		return nil, reviewPageOutput{}, fmt.Errorf("offset %d is outside of the %d bytes", in.Offset, total)
	}
	part := raw[in.Offset:min(in.Offset+reviewChunk, total)]
	out := reviewPageOutput{
		Data: base64.StdEncoding.EncodeToString(part), Offset: in.Offset, Bytes: len(part),
		Total: total, HasMore: in.Offset+int64(len(part)) < total,
	}
	// without this text the SDK would send the data twice
	text := fmt.Sprintf("%d of %d bytes, page %d, %s.", out.Bytes, out.Total, in.Page, in.Part)
	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: text}}}, out, nil
}

var errReviewGone = errors.New("this review is not there any more: ask for a new one")

func (h *handlers) reviewPart(in reviewPageInput) ([]byte, error) {
	if in.Part == "feedback" {
		// a chat that is opened again shows the old result: the page asks for the items of now
		items, _, err := h.feedback().list(feedbackOpen)
		if err != nil {
			return nil, err
		}
		if items == nil {
			items = []Feedback{}
		}
		return json.Marshal(items)
	}
	path, err := h.reviewFile(in.Review, in.Page, in.Part)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path) //nolint:gosec // G304: reviewFile only returns files of a render folder
	if err != nil {
		return nil, errReviewGone
	}
	return raw, nil
}

// reviewFile returns the PNG or the map of one page. The files come from the
// build log of the render, never from the caller.
func (h *handlers) reviewFile(id string, page int, part string) (string, error) {
	if !reviewID.MatchString(id) {
		return "", fmt.Errorf("%q is not a review id", id)
	}
	dir := filepath.Join(h.root(), filepath.FromSlash(reviewDir), id)
	_, log := newestBuildLog(dir, nil)
	if log == nil {
		return "", errReviewGone
	}
	if page < 1 || page > len(log.Screenshots) {
		return "", fmt.Errorf("the review has pages 1 to %d, not %d", len(log.Screenshots), page)
	}
	shot := log.Screenshots[page-1]
	var name string
	switch part {
	case "image":
		name = shot.Path
	case "map":
		name = shot.ReviewMap
	default:
		return "", fmt.Errorf("part must be image, map or feedback, not %q", part)
	}
	return filepath.Join(dir, "screenshots", filepath.Base(name)), nil
}

func (h *handlers) saveFeedback(_ context.Context, _ *mcpsdk.CallToolRequest, in saveFeedbackInput) (*mcpsdk.CallToolResult, feedbackOutput, error) {
	if !reviewID.MatchString(in.Review) {
		return nil, feedbackOutput{}, fmt.Errorf("%q is not a review id", in.Review)
	}
	if len(in.Items) == 0 || len(in.Items) > maxFeedbackItems {
		return nil, feedbackOutput{}, fmt.Errorf("save 1 to %d items at once, not %d", maxFeedbackItems, len(in.Items))
	}
	for i, it := range in.Items {
		if it.Key == "" {
			return nil, feedbackOutput{}, fmt.Errorf("remark %d needs a key", i+1)
		}
		if err := it.check(it.Text); err != nil {
			return nil, feedbackOutput{}, fmt.Errorf("remark %d: %w", i+1, err)
		}
	}
	out := feedbackOutput{Items: []Feedback{}}
	now := time.Now().UTC()
	for i, it := range in.Items {
		f, err := h.feedback().add(Feedback{
			ID: feedbackIDFor(in.Review, it.Key), Status: feedbackOpen, Text: strings.TrimSpace(it.Text),
			FeedbackPlace: it.FeedbackPlace, Artefact: in.Artefact,
			Created: now.Add(time.Duration(i) * time.Microsecond), // keeps the order of the person
		})
		if err != nil {
			return nil, feedbackOutput{}, err
		}
		out.Items = append(out.Items, f)
	}
	out.Total = len(out.Items)
	return nil, out, nil
}

// maxListedFeedback caps one result of list_feedback; the newest items stay.
const maxListedFeedback = 100

func (h *handlers) listFeedback(_ context.Context, _ *mcpsdk.CallToolRequest, in listFeedbackInput) (*mcpsdk.CallToolResult, feedbackOutput, error) {
	status := in.Status
	switch status {
	case "":
		status = feedbackOpen
	case "all":
		status = ""
	case feedbackOpen, feedbackResolved:
	default:
		return nil, feedbackOutput{}, fmt.Errorf("status must be open, resolved or all, not %q", in.Status)
	}
	items, unreadable, err := h.feedback().list(status)
	if err != nil {
		return nil, feedbackOutput{}, err
	}
	out := feedbackOutput{Items: items, Total: len(items), Note: unreadableNote(unreadable)}
	if out.Items == nil {
		out.Items = []Feedback{}
	}
	if len(items) > maxListedFeedback {
		out.Items = items[len(items)-maxListedFeedback:]
		out.Note = strings.TrimSpace(fmt.Sprintf("Only the newest %d of %d items. %s", maxListedFeedback, len(items), out.Note))
	}
	return nil, out, nil
}

func unreadableNote(files []string) string {
	if len(files) == 0 {
		return ""
	}
	return fmt.Sprintf("Could not read %s in %s/feedback.", strings.Join(files, ", "), reviewDir)
}

func (h *handlers) resolveFeedback(_ context.Context, _ *mcpsdk.CallToolRequest, in resolveFeedbackInput) (*mcpsdk.CallToolResult, Feedback, error) {
	f, err := h.feedback().resolve(in.ID, in.Note, time.Now().UTC())
	return nil, f, err
}
