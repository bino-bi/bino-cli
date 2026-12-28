package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"bino.bi/bino/internal/report/reviewmap"
	"bino.bi/bino/internal/schema"
)

// Feedback is one remark of a person on a rendered report: a work item for
// the agent. It is never a manifest and never printed, unlike an Annotation.
//
// This struct is the format of an item, on disk and in every tool result.
// Another server that serves the review page stores and returns the same.
type Feedback struct {
	ID     string `json:"id"`
	Status string `json:"status"` // feedbackOpen or feedbackResolved
	Text   string `json:"text"`
	FeedbackPlace
	Artefact string     `json:"artefact"`
	Created  time.Time  `json:"created"`
	Resolved *time.Time `json:"resolved,omitempty"`
	// Note says how the item was resolved.
	Note string `json:"note,omitempty"`
}

// FeedbackPlace is what a remark is about: a page, a component on it or one
// data point of the component.
type FeedbackPlace struct {
	// Page is the metadata.name of the LayoutPage.
	Page string `json:"page"`
	// Target is empty when the remark is about the whole page.
	Target *FeedbackTarget `json:"target,omitempty"`
	// File is relative to the project root, Line is 1-based.
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
	// Box is where the clicked place was on the page: x, y, width and height in
	// CSS px. It tells two components without a name apart.
	Box *reviewmap.Box `json:"box,omitempty"`
}

// FeedbackTarget has the form of the target of an Annotation. Name is empty
// for a component without one.
type FeedbackTarget struct {
	Kind  string                  `json:"kind"`
	Name  string                  `json:"name"`
	Panel string                  `json:"panel,omitempty"`
	Point *schema.AnnotationPoint `json:"point,omitempty"`
}

const (
	feedbackOpen     = "open"
	feedbackResolved = "resolved"

	maxFeedbackText  = 4000
	maxFeedbackField = 4000 // a name can be a long text from the data
	maxFeedbackItems = 50
)

var feedbackID = regexp.MustCompile(`^f[0-9a-f]{12}$`)

// feedbackStore keeps one file per item, so two views that save at the same
// time never write the same file.
type feedbackStore struct{ dir string }

func (h *handlers) feedback() feedbackStore {
	return feedbackStore{filepath.Join(h.root(), filepath.FromSlash(reviewDir), "feedback")}
}

// feedbackIDFor derives the id from the key the view gave the item, so saving
// it again after a lost answer does not add a second one.
func feedbackIDFor(review, key string) string {
	sum := sha256.Sum256([]byte(review + "\x00" + key))
	return "f" + hex.EncodeToString(sum[:6])
}

// add stores a new item. An item with the same id is returned as it is.
func (s feedbackStore) add(f Feedback) (Feedback, error) {
	have, err := s.get(f.ID)
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return have, err
	}
	return f, s.write(f)
}

func (s feedbackStore) get(id string) (Feedback, error) {
	if !feedbackID.MatchString(id) {
		return Feedback{}, fmt.Errorf("%q is not a feedback id", id)
	}
	raw, err := os.ReadFile(filepath.Join(s.dir, id+".json")) //nolint:gosec // G304: the id is checked above
	if err != nil {
		return Feedback{}, fmt.Errorf("feedback %s: %w", id, err)
	}
	var f Feedback
	if err := json.Unmarshal(raw, &f); err != nil {
		return Feedback{}, fmt.Errorf("feedback %s: %w", id, err)
	}
	if f.ID != id {
		return Feedback{}, fmt.Errorf("feedback %s: the file holds the item %q", id, f.ID)
	}
	return f, nil
}

func (s feedbackStore) write(f Feedback) error {
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("feedback %s: %w", f.ID, err)
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil { //nolint:gosec // G301: same mode as the other folders in .bino
		return fmt.Errorf("feedback folder: %w", err)
	}
	tmp, err := os.CreateTemp(s.dir, "."+f.ID+"-*")
	if err != nil {
		return fmt.Errorf("feedback %s: %w", f.ID, err)
	}
	_, err = tmp.Write(raw)
	err = errors.Join(err, tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(s.dir, f.ID+".json"))
	}
	if err != nil {
		_ = os.Remove(tmp.Name()) //nolint:errcheck // best effort; the write error is returned
		return fmt.Errorf("feedback %s: %w", f.ID, err)
	}
	return nil
}

// list returns the items with a status (all when empty), oldest first, and the
// names of files it could not read.
func (s feedbackStore) list(status string) (items []Feedback, unreadable []string, err error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("feedback folder: %w", err)
	}
	for _, e := range entries {
		id, isItem := strings.CutSuffix(e.Name(), ".json")
		if !isItem || !feedbackID.MatchString(id) {
			continue
		}
		f, err := s.get(id)
		if err != nil {
			unreadable = append(unreadable, e.Name())
			continue
		}
		if status == "" || f.Status == status {
			items = append(items, f)
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Created.Before(items[j].Created) })
	return items, unreadable, nil
}

func (s feedbackStore) resolve(id, note string, now time.Time) (Feedback, error) {
	f, err := s.get(id)
	if errors.Is(err, os.ErrNotExist) {
		return Feedback{}, fmt.Errorf("no feedback %s: list_feedback shows the ids", id)
	}
	if err != nil || f.Status == feedbackResolved {
		return f, err
	}
	f.Status, f.Resolved, f.Note = feedbackResolved, &now, note
	return f, s.write(f)
}

// check refuses an item that is empty or far too long.
func (p FeedbackPlace) check(text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("a feedback item needs a text")
	}
	if n := utf8.RuneCountInString(text); n > maxFeedbackText {
		return fmt.Errorf("the text has %d characters, the limit is %d", n, maxFeedbackText)
	}
	fields := []string{p.Page, p.File}
	if t := p.Target; t != nil {
		if t.Kind == "" {
			return errors.New("the target of a feedback item needs a kind")
		}
		fields = append(fields, t.Kind, t.Name, t.Panel)
		if pt := t.Point; pt != nil {
			fields = append(fields, pt.RowGroup, pt.Category, pt.SubCategory, pt.Date, pt.Scenario, pt.Row, pt.Part)
		}
	}
	for _, f := range fields {
		if utf8.RuneCountInString(f) > maxFeedbackField {
			return fmt.Errorf("a name in the feedback item is longer than %d characters", maxFeedbackField)
		}
	}
	return nil
}

var plainName = regexp.MustCompile(`^[A-Za-z0-9_.@/#=:-]{1,200}$`)

// quoteName quotes a name that is more than a plain word. A name comes from
// the report, so it must not pass for text of the person or the tool.
func quoteName(s string) string {
	if plainName.MatchString(s) {
		return s
	}
	return strconv.Quote(s)
}

// String names the place in words, for the agent.
func (p FeedbackPlace) String() string {
	var b strings.Builder
	if t := p.Target; t == nil {
		b.WriteString("the whole page")
	} else {
		b.WriteString(quoteName(t.Kind))
		if t.Name == "" {
			b.WriteString(" without a name")
		} else {
			b.WriteString("/" + quoteName(t.Name))
		}
		if t.Panel != "" {
			b.WriteString(", panel " + quoteName(t.Panel))
		}
		if t.Point != nil {
			if point, err := json.Marshal(t.Point); err == nil {
				fmt.Fprintf(&b, ", point %s", point)
			}
		}
		if p.Box != nil {
			fmt.Fprintf(&b, ", at x %.0f, y %.0f px", p.Box[0], p.Box[1])
		}
	}
	b.WriteString(", page " + quoteName(p.Page))
	if p.File != "" {
		fmt.Fprintf(&b, " (%s:%d)", quoteName(p.File), p.Line)
	}
	return b.String()
}
