package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/reviewmap"
)

// reviewDir holds the renders of the review tools, one folder per render,
// below the project root. .bino is ignored by git and by the file watcher.
const reviewDir = ".bino/review"

// maxReviewRenders is how many renders are kept.
const maxReviewRenders = 5

// reviewScale makes the text of a page readable when it is zoomed.
const reviewScale = "2"

// reviewID is the name of a render folder. It sorts by time.
var reviewID = regexp.MustCompile(`^r\d{8}-\d{6}-[0-9a-f]{8}$`)

// reviewRender is one render of a report: a PNG and a review map per page.
type reviewRender struct {
	ID       string
	Artefact string
	Pages    []reviewPage
	Build    buildOutput
}

type reviewPage struct {
	Shot buildlog.ScreenshotEntry
	Map  *reviewmap.Map
}

// renderReview renders every page of a report into its own folder below
// reviewDir. Nothing is written to dist, and the post-build hook does not run.
// The caller holds buildMu, and either keeps the render (keepReview) or drops it.
func (h *handlers) renderReview(ctx context.Context, req *mcpsdk.CallToolRequest, artefact string) (_ *reviewRender, err error) {
	id, err := newReviewID(time.Now())
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(h.root(), filepath.FromSlash(reviewDir), id)
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir) //nolint:errcheck // best effort; the render error is returned
		}
	}()

	r, err := h.renderPages(ctx, req, artefact, dir, nil)
	if err != nil {
		return nil, err
	}
	r.ID = id
	return r, nil
}

// renderPages renders every page of a report with its review map into dir.
func (h *handlers) renderPages(ctx context.Context, req *mcpsdk.CallToolRequest, artefact, dir string, env []string) (*reviewRender, error) {
	out, err := h.binoBuildEnv(ctx, req, dir, env, "--screenshot", "ReportArtefact/"+artefact, "--screenshot-scale", reviewScale, "--review-map", "--skip-post-build")
	if err != nil {
		return nil, err
	}
	if !out.Success {
		return nil, fmt.Errorf("render of %s failed with exit code %d:\n%s", artefact, out.ExitCode, out.Output)
	}
	r := &reviewRender{Artefact: artefact, Build: out}
	for _, shot := range out.Screenshots {
		if shot.ReviewMap == "" {
			return nil, fmt.Errorf("the render of %s has no map of page %d", artefact, shot.Page)
		}
		m, err := reviewmap.Read(shot.ReviewMap)
		if err != nil {
			return nil, err
		}
		r.Pages = append(r.Pages, reviewPage{Shot: shot, Map: m})
	}
	if len(r.Pages) == 0 {
		return nil, errors.New("the render wrote no page")
	}
	return r, nil
}

// keepReview makes room for the newest render: only the last ones stay.
func (h *handlers) keepReview() {
	pruneReviews(filepath.Join(h.root(), filepath.FromSlash(reviewDir)), maxReviewRenders)
}

// dropReview deletes a render that nobody needs any more.
func (h *handlers) dropReview(r *reviewRender) {
	_ = os.RemoveAll(filepath.Join(h.root(), filepath.FromSlash(reviewDir), r.ID)) //nolint:errcheck // a leftover render is only disk space
}

func newReviewID(now time.Time) (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("review id: %w", err)
	}
	return "r" + now.UTC().Format("20060102-150405") + "-" + hex.EncodeToString(b[:]), nil
}

// pruneReviews keeps the newest render folders of dir. Anything else in dir is
// left alone.
func pruneReviews(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() && reviewID.MatchString(e.Name()) {
			ids = append(ids, e.Name())
		}
	}
	sort.Strings(ids)
	for len(ids) > keep {
		_ = os.RemoveAll(filepath.Join(dir, ids[0])) //nolint:errcheck // a leftover render is only disk space
		ids = ids[1:]
	}
}
