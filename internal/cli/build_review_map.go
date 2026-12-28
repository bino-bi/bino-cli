package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"bino.bi/bino/internal/engine"
	"bino.bi/bino/internal/report/annotation"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/reviewmap"
	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

// reviewMapWriter writes the review map of each --screenshot PNG.
type reviewMapWriter struct {
	projectRoot string
	// projectPath, with --overlay, returns the project path of a file that was
	// read from the overlay.
	projectPath func(file string) string
	scale       float64
	note        string
	docs        []config.Document
}

func newReviewMapWriter(docs []config.Document, cfg buildExecutionConfig, scale float64) *reviewMapWriter {
	w := &reviewMapWriter{projectRoot: cfg.ProjectRoot, projectPath: cfg.ProjectPath, scale: scale, docs: docs}
	engineVersion := cfg.Builder.EngineVersion
	if err := engine.CheckAnnotationSupport(engineVersion); err != nil {
		w.note = fmt.Sprintf("Template engine %s does not report data points (%s or newer does): only whole components are listed.", engineVersion, engine.AnnotationsMinVersion)
	}
	return w
}

// locatorFor looks components up in the documents that job renders.
func (w *reviewMapWriter) locatorFor(job screenshotJob) *render.SourceLocator {
	var ctx reportspec.ConstraintContext
	var raw json.RawMessage
	if job.Report != nil {
		ctx = reportspec.ConstraintContext{Labels: job.Report.Labels, ArtefactKind: "report"}
		raw = job.Report.Document.Raw
	} else {
		ctx = reportspec.ConstraintContext{Labels: job.Shot.Labels, ArtefactKind: "screenshot"}
		raw = job.Shot.Document.Raw
	}
	specMap, err := reportspec.ToMap(raw)
	if err != nil {
		return render.NewSourceLocator(w.docs, nil)
	}
	ctx.Spec, ctx.Mode = specMap, reportspec.ModeBuild
	return render.NewSourceLocator(w.docs, &ctx)
}

// page returns the LayoutPage a job of a single component renders, "" when it
// has none.
func (j screenshotJob) page() string {
	if j.Report == nil || len(j.Report.Spec.LayoutPages) == 0 {
		return ""
	}
	return j.Report.Spec.LayoutPages[0].Page
}

// removeOldReviewMaps deletes the maps of earlier images of the jobs. It runs
// before the first capture: also a build that fails halfway, or has no
// --review-map, leaves no map next to an image it does not describe.
func removeOldReviewMaps(dir string, jobs []screenshotJob) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read screenshots: %w", err)
	}
	bases := make(map[string]bool, len(jobs))
	for _, job := range jobs {
		bases[job.Capture.FileBase] = true
	}
	for _, e := range entries {
		base, isMap := strings.CutSuffix(e.Name(), reviewmap.Suffix)
		if isMap && (bases[base] || bases[pageNumberSuffix.ReplaceAllString(base, "")]) {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return fmt.Errorf("remove old review map: %w", err)
			}
		}
	}
	return nil
}

var pageNumberSuffix = regexp.MustCompile(`-\d{3,}$`)

// write completes a capture with what only the CLI knows and writes it next to
// the image. It returns the path of the file.
func (w *reviewMapWriter) write(shot pipeline.ScreenshotCaptureResult, capture []byte, locator *render.SourceLocator, jobPage string) (string, error) {
	var m reviewmap.Map
	if err := json.Unmarshal(capture, &m); err != nil {
		return "", fmt.Errorf("read review map: %w", err)
	}
	m.Version = reviewmap.Version
	m.Page = shot.PageName
	m.Scale = w.scale
	m.Note = w.note
	if m.OmittedAreas > 0 {
		m.Note = fmt.Sprintf("The image shows more than %d data points: %d are not listed.", reviewmap.MaxAreas, m.OmittedAreas)
	}
	page := cmpOr(m.Page, jobPage)
	for i := range m.Components {
		c := &m.Components[i]
		file, line := locator.Locate(page, c.Kind, c.Name)
		if rel := w.relative(file); rel != "" {
			c.File, c.Line = rel, line
		}
	}
	for i := range m.Marks {
		file, line := locator.Locate("", schema.KindAnnotation, m.Marks[i].Name)
		if rel := w.relative(file); rel != "" {
			m.Marks[i].File, m.Marks[i].Line = rel, line
			m.Marks[i].Spec = w.annotation(file, m.Marks[i].Name)
		}
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "", fmt.Errorf("encode review map: %w", err)
	}
	path := reviewmap.PathFor(shot.FilePath)
	if err := os.WriteFile(path, raw, 0o644); err != nil { //nolint:gosec // G306: build output files need standard read perms
		return "", fmt.Errorf("write review map: %w", err)
	}
	return path, nil
}

// annotation returns the spec of an Annotation, nil when it is not readable.
func (w *reviewMapWriter) annotation(file, name string) *schema.AnnotationSpec {
	for _, d := range w.docs {
		if d.Kind == schema.KindAnnotation && d.Name == name && d.File == file {
			if s, err := annotation.Parse(d.Raw); err == nil {
				return &s
			}
		}
	}
	return nil
}

// relative returns a file as a slash path below the project root, "" for a
// file outside of it.
func (w *reviewMapWriter) relative(file string) string {
	if file == "" {
		return ""
	}
	if w.projectPath != nil {
		file = w.projectPath(file)
	}
	rel, err := filepath.Rel(w.projectRoot, file)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return filepath.ToSlash(rel)
}
