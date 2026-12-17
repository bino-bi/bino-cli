package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/lsp"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/plugin"
	"bino.bi/bino/internal/registry"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/filehash"
	reportgraph "bino.bi/bino/internal/report/graph"
	"bino.bi/bino/internal/report/layoutstate"
	"bino.bi/bino/internal/report/lint"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/version"
)

// factSheetSchemaVersion is the shape of the fact sheet. Version 1 only grows:
// a rename or a change of meaning is version 2.
const factSheetSchemaVersion = 1

// factSheetMaxBytes caps the file. Over it the document specs are dropped.
var factSheetMaxBytes = 8 << 20

// redacted replaces a value under a secret-looking key.
const redacted = "[REDACTED]"

// factSheetPath is the fact sheet next to the build logs. The name must not
// start with "bino-build-" or end in ".layout.json" / ".values.json": other
// tools pick build logs and captures by those patterns.
func factSheetPath(outputDir, shortRunID string) string {
	return filepath.Join(outputDir, "bino-factsheet-"+shortRunID+".json")
}

// FactSheet is the build fact sheet: what one successful `bino build` built
// and from what. Keys are snake_case and tables are flat, so each loads into
// a table as is.
type FactSheet struct {
	SchemaVersion  int    `json:"schema_version"`
	RunID          string `json:"run_id"`
	ReportID       string `json:"report_id,omitempty"`
	Started        string `json:"started"`
	Completed      string `json:"completed"`
	DurationMs     int64  `json:"duration_ms"`
	Overlay        bool   `json:"overlay"`
	SpecsTruncated bool   `json:"specs_truncated"`

	Tool           fsTool            `json:"tool"`
	Build          fsBuild           `json:"build"`
	Artefacts      []fsArtefact      `json:"artefacts"`
	LayoutPages    []fsLayoutPage    `json:"layout_pages"`
	SkippedPages   []fsSkippedPage   `json:"skipped_pages"`
	Components     []fsComponent     `json:"components"`
	Resources      []fsResource      `json:"resources"`
	Datasources    []fsDatasource    `json:"datasources"`
	Datasets       []fsDataset       `json:"datasets"`
	Documents      []fsDocument      `json:"documents"`
	Lint           []fsLint          `json:"lint"`
	LayoutFindings []fsLayoutFinding `json:"layout_findings"`
	Warnings       []string          `json:"warnings"`
}

type fsTool struct {
	CLIVersion    string      `json:"cli_version"`
	CLICommit     string      `json:"cli_commit"`
	EngineVersion string      `json:"engine_version"`
	EnginePinned  bool        `json:"engine_pinned"`
	Plugins       []fsVersion `json:"plugins"`
	Packages      []fsVersion `json:"packages"`
}

type fsVersion struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// fsBuild holds the effective build settings. Never [build.env] values and
// never the registry token.
type fsBuild struct {
	OutDir                string            `json:"out_dir"`
	Artefacts             []string          `json:"artefacts"`
	ExcludeArtefacts      []string          `json:"exclude_artefacts"`
	DataMode              string            `json:"data_mode"`
	DataValidation        string            `json:"data_validation"`
	NoLint                bool              `json:"no_lint"`
	NoGraph               bool              `json:"no_graph"`
	LayoutState           bool              `json:"layout_state"`
	NumberValues          bool              `json:"number_values"`
	VerifyNumbers         bool              `json:"verify_numbers"`
	WarnOnQueryErrors     bool              `json:"warn_on_query_errors"`
	EmbedDataCSV          bool              `json:"embed_data_csv"`
	DetailedExecutionPlan bool              `json:"detailed_execution_plan"`
	BuildLogFormat        string            `json:"build_log_format"`
	LintDisabled          []string          `json:"lint_disabled"`
	LintOverrides         map[string]string `json:"lint_overrides"`
	TrustRequire          string            `json:"trust_require"`
}

type fsArtefact struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	File       string `json:"file"`
	Pages      int    `json:"pages"`
	Bytes      int64  `json:"bytes"`
	DurationMs int64  `json:"duration_ms"`

	Format        string   `json:"format,omitempty"`
	Orientation   string   `json:"orientation,omitempty"`
	Language      string   `json:"language,omitempty"`
	Locale        string   `json:"locale,omitempty"`
	Title         string   `json:"title,omitempty"`
	Author        string   `json:"author,omitempty"`
	Subject       string   `json:"subject,omitempty"`
	Keywords      []string `json:"keywords,omitempty"`
	SelectedStyle string   `json:"selected_style,omitempty"`
	I18nNamespace string   `json:"i18n_namespace,omitempty"`
	Defaulted     []string `json:"defaulted,omitempty"`
	Sources       []string `json:"sources,omitempty"`

	ImageFormat string   `json:"image_format,omitempty"`
	Scale       string   `json:"scale,omitempty"`
	Files       []fsFile `json:"files,omitempty"`

	Signing *fsSigning `json:"signing"`
	Numbers *fsNumbers `json:"numbers"`
}

type fsFile struct {
	Path   string `json:"path"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type fsSigning struct {
	Profile      string `json:"profile"`
	CertSubject  string `json:"cert_subject"`
	CertIssuer   string `json:"cert_issuer"`
	CertNotAfter string `json:"cert_not_after"`
	SignedAt     string `json:"signed_at"`
}

type fsNumbers struct {
	Values      int `json:"values"`
	Matched     int `json:"matched"`
	Unmatched   int `json:"unmatched"`
	Differences int `json:"differences"`
}

type fsLayoutPage struct {
	Artefact      string            `json:"artefact"`
	Index         int               `json:"index"`
	Name          string            `json:"name"`
	Page          string            `json:"page"`
	Params        map[string]string `json:"params"`
	Format        string            `json:"format"`
	Orientation   string            `json:"orientation"`
	RuleSet       string            `json:"ruleset"`
	SelectedStyle string            `json:"selected_style"`
}

type fsSkippedPage struct {
	Artefact string `json:"artefact"`
	Name     string `json:"name"`
	Reason   string `json:"reason"`
}

type fsComponent struct {
	Artefact        string       `json:"artefact"`
	LayoutPage      string       `json:"layout_page"`
	LayoutPageIndex int          `json:"layout_page_index"`
	ID              string       `json:"id"`
	Kind            string       `json:"kind"`
	Name            string       `json:"name"`
	Ref             string       `json:"ref"`
	Dataset         []string     `json:"dataset"`
	Scenarios       []string     `json:"scenarios"`
	Variances       []fsVariance `json:"variances"`
	Columns         []fsColumn   `json:"columns"`
	Drawn           *fsDrawn     `json:"drawn"`
}

type fsVariance struct {
	Token     string `json:"token"`
	Type      string `json:"type"`
	Base      string `json:"base"`
	Delta     string `json:"delta"`
	Sentiment string `json:"sentiment"`
}

type fsColumn struct {
	Dataset string `json:"dataset"`
	Column  string `json:"column"`
	Role    string `json:"role"`
}

// fsDrawn is what the engine reported for a component after render. Only
// named fields are copied, so an engine change cannot change this shape.
type fsDrawn struct {
	Scenarios  []string `json:"scenarios"`
	Variances  []string `json:"variances"`
	Title      string   `json:"title"`
	HasNoData  *bool    `json:"has_no_data"`
	ChartMode  string   `json:"chart_mode"`
	Rows       *int     `json:"rows"`
	Columns    *int     `json:"columns"`
	Cells      *int     `json:"cells"`
	Bars       *int     `json:"bars"`
	Points     *int     `json:"points"`
	Nodes      *int     `json:"nodes"`
	Edges      *int     `json:"edges"`
	FontSizePx float64  `json:"font_size_px"`
	Scale      float64  `json:"scale_factor"`
	ScaleMode  string   `json:"scale_mode"`
	UnitMode   string   `json:"unit_mode"`
	Error      string   `json:"error"`
}

type fsResource struct {
	Artefact string `json:"artefact"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	UsedBy   string `json:"used_by"`
}

type fsDatasource struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Ephemeral bool   `json:"ephemeral"`
	Path      string `json:"path,omitempty"`
	Host      string `json:"host,omitempty"`
	Gateway   string `json:"gateway,omitempty"`
	QueryID   string `json:"query_id,omitempty"`
}

type fsDataset struct {
	Artefact    string   `json:"artefact"`
	Name        string   `json:"name"`
	Datasources []string `json:"datasources"`
	RowCount    int      `json:"row_count"`
	Columns     []string `json:"columns"`
	Cached      bool     `json:"cached"`
	DurationMs  int64    `json:"duration_ms"`
}

type fsDocument struct {
	Kind        string            `json:"kind"`
	Name        string            `json:"name"`
	File        string            `json:"file"`
	Position    int               `json:"position"`
	Origin      string            `json:"origin"`
	Artefacts   []string          `json:"artefacts"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	Description string            `json:"description"`
	Constraints json.RawMessage   `json:"constraints"`
	Digest      string            `json:"digest"`
	Spec        json.RawMessage   `json:"spec"`
}

type fsLint struct {
	RuleID   string `json:"rule_id"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Path     string `json:"path"`
}

type fsLayoutFinding struct {
	Artefact    string `json:"artefact"`
	ComponentID string `json:"component_id"`
	Rule        string `json:"rule"`
	Severity    string `json:"severity"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Message     string `json:"message"`
	Hint        string `json:"hint"`
}

// factSheetInput is everything RunE knows at the end of a successful build.
type factSheetInput struct {
	RunID, ReportID string
	Started         time.Time
	Overlay         bool
	ProjectRoot     string
	EngineVersion   string
	EnginePinned    bool
	Plugins         *plugin.PluginRegistry
	ProjectCfg      *pathutil.ProjectConfig
	Build           fsBuild
	Manifests       *buildManifestData
	// Documents are the loaded documents with project paths; SpecDocs loads
	// the same files with ${VAR} kept, for the spec column. It runs only when
	// the sheet is written.
	Documents []config.Document
	SpecDocs  func() []config.Document
	Results   *buildAllResults
	Lint      []lint.Finding
	Warnings  []string
}

// writeFactSheetUnless writes the fact sheet unless skip is set. A failure
// is a warning: the facts never fail a build.
func writeFactSheetUnless(skip bool, path string, logger logx.Logger, in factSheetInput) {
	if skip {
		return
	}
	if err := writeFactSheet(path, in); err != nil {
		logger.Warnf("failed to write fact sheet: %v", err)
		return
	}
	logger.Debugf("Fact sheet: %s", path)
}

// writeFactSheet writes the fact sheet to path.
func writeFactSheet(path string, in factSheetInput) error {
	sheet := assembleFactSheet(in)
	data, err := marshalFactSheet(sheet)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644) //nolint:gosec // G306: build output files need standard read perms
}

// marshalFactSheet encodes the sheet; over the size cap the document specs
// are dropped first.
func marshalFactSheet(sheet *FactSheet) ([]byte, error) {
	data, err := json.MarshalIndent(sheet, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode fact sheet: %w", err)
	}
	if len(data) <= factSheetMaxBytes {
		return data, nil
	}
	for i := range sheet.Documents {
		sheet.Documents[i].Spec = nil
	}
	sheet.SpecsTruncated = true
	data, err = json.MarshalIndent(sheet, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode fact sheet: %w", err)
	}
	return data, nil
}

func assembleFactSheet(in factSheetInput) *FactSheet {
	completed := time.Now()
	sheet := &FactSheet{
		SchemaVersion: factSheetSchemaVersion,
		RunID:         in.RunID,
		ReportID:      in.ReportID,
		Started:       in.Started.UTC().Format(time.RFC3339Nano),
		Completed:     completed.UTC().Format(time.RFC3339Nano),
		DurationMs:    completed.Sub(in.Started).Milliseconds(),
		Overlay:       in.Overlay,
		Tool:          factSheetTool(in),
		Build:         in.Build,
		Warnings:      nonNil(in.Warnings),
	}
	results := in.Results
	if results == nil {
		results = &buildAllResults{}
	}

	used := map[string]map[string]bool{} // "Kind/name" -> artefacts
	use := func(kind, name, artefact string) {
		if name == "" {
			return
		}
		key := kind + "/" + name
		if used[key] == nil {
			used[key] = map[string]bool{}
		}
		used[key][artefact] = true
	}

	for _, a := range in.Manifests.selectedReports() {
		r, ok := findReport(results.Reports, a.Document.Name)
		if !ok {
			continue
		}
		use("ReportArtefact", a.Document.Name, a.Document.Name)
		sheet.Artefacts = append(sheet.Artefacts, reportArtefactRow(in.ProjectRoot, a, r))
		addRenderFacts(sheet, a.Document.Name, r, use)
		for _, f := range r.LayoutFindings {
			sheet.LayoutFindings = append(sheet.LayoutFindings, fsLayoutFinding{
				Artefact: a.Document.Name, ComponentID: f.ComponentID, Rule: f.Rule, Severity: string(f.Severity),
				Kind: f.Kind, Name: f.Name, Message: f.Message, Hint: f.Hint,
			})
		}
	}
	for _, a := range in.Manifests.selectedDocuments() {
		r, ok := findDocument(results.Documents, a.Document.Name)
		if !ok {
			continue
		}
		use("DocumentArtefact", a.Document.Name, a.Document.Name)
		sheet.Artefacts = append(sheet.Artefacts, documentArtefactRow(in.ProjectRoot, a, r))
	}
	for _, a := range in.Manifests.selectedScreenshots() {
		use("ScreenshotArtefact", a.Document.Name, a.Document.Name)
		sheet.Artefacts = append(sheet.Artefacts, screenshotArtefactRow(in.ProjectRoot, a, results.Screenshots))
	}

	specs := map[docKey]json.RawMessage{}
	if in.SpecDocs != nil {
		for _, d := range in.SpecDocs() {
			specs[keyOf(d)] = d.Raw
		}
	}
	for _, doc := range in.Documents {
		raw := specs[keyOf(doc)]
		sheet.Documents = append(sheet.Documents, documentRow(in, doc, raw, used[doc.Kind+"/"+doc.Name]))
		if doc.Kind == "DataSource" {
			sheet.Datasources = append(sheet.Datasources, datasourceRow(in.ProjectRoot, doc, raw))
		}
	}
	addDatasetSources(sheet, in.Documents)

	for _, f := range in.Lint {
		sheet.Lint = append(sheet.Lint, fsLint{
			RuleID: f.RuleID, Severity: factLintSeverity(f.Severity), Message: f.Message, File: pathutil.RelPath(in.ProjectRoot, f.File),
			Line: f.Line, Column: f.Column, Path: f.Path,
		})
	}
	sheet.fillEmpty()
	return sheet
}

// factLintSeverity names the empty severity, which means warning.
func factLintSeverity(s string) string {
	if s == "" {
		return "warning"
	}
	return s
}

// docKey matches a document of the placeholder load to the loaded one.
// Generated inline documents share their parent's file and position, so kind
// and name are part of the key. A document whose name holds a ${VAR} does not
// match and gets no spec.
type docKey struct {
	file       string
	pos        int
	kind, name string
}

func keyOf(d config.Document) docKey {
	return docKey{d.File, d.Position, d.Kind, d.Name}
}

func factSheetTool(in factSheetInput) fsTool {
	t := fsTool{
		CLIVersion:    version.Version,
		CLICommit:     version.Commit,
		EngineVersion: in.EngineVersion,
		EnginePinned:  in.EnginePinned,
		Plugins:       []fsVersion{},
		Packages:      []fsVersion{},
	}
	for _, p := range in.Plugins.AllPlugins() {
		m := p.Manifest()
		t.Plugins = append(t.Plugins, fsVersion{Name: m.Name, Version: m.Version})
	}
	if lf, err := registry.LoadLockfile(in.ProjectRoot); err == nil {
		for _, e := range lf.Packages {
			t.Packages = append(t.Packages, fsVersion{Name: e.Name, Version: e.Version})
		}
	}
	return t
}

func reportArtefactRow(root string, a config.Artifact, r artefactResult) fsArtefact {
	s := a.Spec
	row := fsArtefact{
		Kind: "ReportArtefact", Name: a.Document.Name, File: relOut(root, r.PDFPath),
		Pages: r.Output.Pages, Bytes: r.Output.Bytes, DurationMs: r.Output.Duration.Milliseconds(),
		Format: s.Format, Orientation: s.Orientation, Language: s.Language,
		Title: s.Title, Author: s.Author, Subject: s.Subject, Keywords: s.Keywords,
		SelectedStyle: s.SelectedStyle, I18nNamespace: s.I18nNamespace,
		Defaulted: defaultedFields(a.Document.Raw, "format", "orientation", "language"),
		Signing:   signingRow(s.SigningProfile, r.Output),
	}
	if c := r.NumberCheck; c != nil {
		row.Numbers = &fsNumbers{Values: c.Values, Matched: c.Matched, Unmatched: c.Unmatched, Differences: c.Differences}
	}
	return row
}

func documentArtefactRow(root string, a config.DocumentArtefact, r documentArtefactResult) fsArtefact {
	s := a.Spec
	return fsArtefact{
		Kind: "DocumentArtefact", Name: a.Document.Name, File: relOut(root, r.PDFPath),
		Pages: r.Output.Pages, Bytes: r.Output.Bytes, DurationMs: r.Output.Duration.Milliseconds(),
		Format: s.Format, Orientation: s.Orientation, Locale: s.Locale,
		Title: s.Title, Author: s.Author, Subject: s.Subject, Keywords: s.Keywords,
		Sources:   s.Sources,
		Defaulted: defaultedFields(a.Document.Raw, "format", "orientation", "locale"),
		Signing:   signingRow(s.SigningProfile, r.Output),
	}
}

func screenshotArtefactRow(root string, a config.ScreenshotArtefact, shots []screenshotArtefactResult) fsArtefact {
	row := fsArtefact{
		Kind: "ScreenshotArtefact", Name: a.Document.Name,
		Format: a.Spec.Format, Orientation: a.Spec.Orientation, Language: a.Spec.Language,
		ImageFormat: a.Spec.ImageFormat, Scale: a.Spec.Scale, Files: []fsFile{},
	}
	for _, s := range shots {
		if s.ArtefactName != a.Document.Name || s.Error != nil {
			continue
		}
		row.Files = append(row.Files, fsFile{Path: relOut(root, s.FilePath), Width: s.Width, Height: s.Height})
		row.DurationMs = s.Duration.Milliseconds()
		if info, err := os.Stat(s.FilePath); err == nil {
			row.Bytes += info.Size()
		}
	}
	row.Pages = len(row.Files)
	return row
}

func signingRow(profile string, out outputFacts) *fsSigning {
	if out.Signature == nil {
		return nil
	}
	sig := out.Signature
	return &fsSigning{
		Profile:      strings.TrimSpace(profile),
		CertSubject:  sig.Subject,
		CertIssuer:   sig.Issuer,
		CertNotAfter: sig.NotAfter.UTC().Format(time.RFC3339),
		SignedAt:     sig.SignedAt.UTC().Format(time.RFC3339),
	}
}

// addRenderFacts adds the pages, components, resources and datasets of one
// report artefact.
func addRenderFacts(sheet *FactSheet, artefact string, r artefactResult, use func(kind, name, artefact string)) {
	for _, ds := range r.Datasets {
		sheet.Datasets = append(sheet.Datasets, fsDataset{
			Artefact: artefact, Name: ds.Name, Datasources: []string{}, RowCount: ds.RowCount,
			Columns: nonNil(ds.Columns), Cached: ds.Cached, DurationMs: ds.Duration.Milliseconds(),
		})
	}
	f := r.Facts
	if f == nil {
		return
	}
	pageNames := map[string]string{}
	for _, p := range f.Pages {
		use("LayoutPage", p.Page, artefact)
		params, page := redactParams(p.Params, p.Page)
		pageNames[p.Name] = page
		sheet.LayoutPages = append(sheet.LayoutPages, fsLayoutPage{
			Artefact: artefact, Index: p.Index, Name: p.Page, Page: page, Params: params,
			Format: p.Format, Orientation: p.Orientation, RuleSet: p.RuleSet, SelectedStyle: p.SelectedStyle,
		})
	}
	for _, p := range f.SkippedPages {
		sheet.SkippedPages = append(sheet.SkippedPages, fsSkippedPage{Artefact: artefact, Name: p.Name, Reason: p.Reason})
	}
	drawn := newDrawnIndex(r.Layout)
	for _, c := range f.Components {
		use(c.Kind, c.Ref, artefact)
		for _, ds := range c.Datasets {
			if name, ok := strings.CutPrefix(ds, "$"); ok {
				use("DataSource", name, artefact)
			} else {
				use("DataSet", ds, artefact)
			}
		}
		d := reportgraph.DeclaredReads(c.Kind, c.Spec, c.Datasets, c.Containers)
		row := fsComponent{
			Artefact: artefact, LayoutPage: pageNames[c.Page], LayoutPageIndex: c.PageIndex, ID: c.ID,
			Kind: c.Kind, Name: c.Name, Ref: c.Ref, Dataset: nonNil(c.Datasets),
			Scenarios: nonNil(d.Scenarios), Variances: []fsVariance{}, Columns: []fsColumn{},
		}
		for _, tok := range d.Variances {
			v, ok := reportgraph.ParseVariance(tok)
			if !ok {
				v = reportgraph.Variance{Token: tok}
			}
			row.Variances = append(row.Variances, fsVariance{Token: v.Token, Type: v.Type, Base: v.Base, Delta: v.Delta, Sentiment: v.Sentiment})
		}
		for _, col := range d.Columns {
			row.Columns = append(row.Columns, fsColumn{Dataset: col.Dataset, Column: col.Column, Role: col.Role})
		}
		if !c.Nested {
			row.Drawn = drawn.take(c)
		}
		sheet.Components = append(sheet.Components, row)
	}
	for _, res := range f.Resources {
		use(res.Kind, res.Name, artefact)
		sheet.Resources = append(sheet.Resources, fsResource{Artefact: artefact, Kind: res.Kind, Name: res.Name, UsedBy: res.UsedBy})
	}
}

// componentTags maps a built-in kind to the element the engine reports it as.
var componentTags = map[string]string{
	"Text": "bn-text", "Table": "bn-table", "ChartStructure": "bn-chart-structure",
	"ChartTime": "bn-chart-time", "ChartScatter": "bn-chart-scatter", "ChartBubble": "bn-chart-bubble",
	"ChartBullet": "bn-chart-bullet", "Tree": "bn-tree", "Grid": "bn-grid", "Image": "bn-image",
	"LayoutCard": "bn-layout-card", "AnnotationList": "bn-annotation-list",
}

// drawnIndex joins rendered components to the engine's layout state. The
// engine ids carry no link to the YAML, so a component is matched by the
// kind, name and ref the capture read from the DOM, in document order. A
// component the engine reports under another owner (a Grid cell, a panel)
// gets no match.
type drawnIndex struct {
	byKey map[string][]layoutstate.Component
}

func newDrawnIndex(snap *layoutstate.Snapshot) *drawnIndex {
	idx := &drawnIndex{byKey: map[string][]layoutstate.Component{}}
	if snap == nil {
		return idx
	}
	for _, c := range snap.State.Components {
		src, ok := snap.Sources[c.ID]
		if !ok || src.Kind == "" {
			continue
		}
		if tag, known := componentTags[src.Kind]; known && tag != c.Tag {
			continue
		}
		key := src.Kind + "\x00" + src.Name + "\x00" + src.Ref
		idx.byKey[key] = append(idx.byKey[key], c)
	}
	return idx
}

func (d *drawnIndex) take(c render.ComponentFact) *fsDrawn {
	if c.Kind == "SmallMultiple" {
		return nil
	}
	key := c.Kind + "\x00" + c.Name + "\x00" + c.Ref
	list := d.byKey[key]
	if len(list) == 0 {
		return nil
	}
	d.byKey[key] = list[1:]
	lc := list[0]
	m := lc.Metadata
	out := &fsDrawn{
		Scenarios: nonNil(m.Scenarios), Variances: nonNil(m.Variances), Title: m.Title,
		HasNoData: m.HasNoData, ChartMode: m.ChartMode,
		Rows: m.RowCount, Columns: m.ColumnCount, Cells: m.CellCount, Bars: m.BarCount,
		Points: m.PointCount, Nodes: m.NodeCount, Edges: m.EdgeCount,
		FontSizePx: lc.Em.FontSizePx, Scale: lc.Em.AppliedScaleFactor, ScaleMode: lc.Em.ScaleMode,
		Error: lc.Error,
	}
	if lc.Scaling != nil {
		out.UnitMode = lc.Scaling.UnitMode
	}
	return out
}

func documentRow(in factSheetInput, doc config.Document, raw json.RawMessage, artefacts map[string]bool) fsDocument {
	// Labels, annotations, description, constraints and spec come only from
	// the load that keeps ${VAR}: the loaded document holds substituted
	// values. Without a match they stay empty.
	var meta struct {
		Metadata struct {
			Labels      map[string]string `json:"labels"`
			Annotations map[string]string `json:"annotations"`
			Description string            `json:"description"`
			Constraints json.RawMessage   `json:"constraints"`
		} `json:"metadata"`
		Spec json.RawMessage `json:"spec"`
	}
	if raw != nil {
		_ = json.Unmarshal(raw, &meta) //nolint:errcheck // a document that does not decode gets empty metadata
	}

	row := fsDocument{
		Kind: doc.Kind, Name: doc.Name, File: pathutil.RelPath(in.ProjectRoot, doc.File), Position: doc.Position,
		Origin: documentOrigin(in.ProjectRoot, doc), Artefacts: sortedKeys(artefacts),
		Labels: nonNilMap(meta.Metadata.Labels), Annotations: nonNilMap(meta.Metadata.Annotations),
		Description: meta.Metadata.Description, Constraints: meta.Metadata.Constraints,
	}
	if node := in.Manifests.Graph.NodeByManifest(doc.Kind, doc.Name); node != nil {
		row.Digest = node.Hash
	}
	// Credential kinds never carry a spec.
	if !slices.Contains(credentialKinds, doc.Kind) && len(meta.Spec) > 0 {
		row.Spec = redactSecrets(meta.Spec)
	}
	return row
}

func documentOrigin(root string, doc config.Document) string {
	switch {
	case config.IsGeneratedInline(doc):
		return "inline"
	case strings.HasPrefix(doc.File, filepath.Join(root, ".bino", "registry")+string(filepath.Separator)):
		return "registry"
	default:
		return "project"
	}
}

func datasourceRow(root string, doc config.Document, raw json.RawMessage) fsDatasource {
	row := fsDatasource{Name: doc.Name, Ephemeral: filehash.IsEphemeralSource(doc, root)}
	var p struct {
		Spec struct {
			Type       string `json:"type"`
			Path       string `json:"path"`
			Gateway    string `json:"gateway"`
			Connection struct {
				Host string `json:"host"`
			} `json:"connection"`
		} `json:"spec"`
	}
	// Only the source form: the loaded one may hold a substituted value.
	if raw != nil && json.Unmarshal(raw, &p) == nil {
		row.Type, row.Path, row.Host, row.Gateway = p.Spec.Type, p.Spec.Path, p.Spec.Connection.Host, p.Spec.Gateway
	}
	if f, ok := datasource.LastGatewayFetch(doc.Name); ok {
		row.Gateway, row.QueryID = f.Gateway, f.QueryID
	}
	return row
}

// addDatasetSources fills the DataSources each dataset row reads.
func addDatasetSources(sheet *FactSheet, docs []config.Document) {
	sources := map[string][]string{}
	for _, doc := range docs {
		if doc.Kind != "DataSet" {
			continue
		}
		var p struct {
			Spec struct {
				Source       string   `json:"source"`
				Dependencies []string `json:"dependencies"`
			} `json:"spec"`
		}
		if json.Unmarshal(doc.Raw, &p) != nil {
			continue
		}
		list := slices.Clone(p.Spec.Dependencies)
		if p.Spec.Source != "" && !slices.Contains(list, p.Spec.Source) {
			list = append(list, p.Spec.Source)
		}
		sources[doc.Name] = list
	}
	for i := range sheet.Datasets {
		sheet.Datasets[i].Datasources = nonNil(sources[sheet.Datasets[i].Name])
	}
}

// redactParams returns the page params with the values of secret-looking
// params redacted, and the page name made from base and those params, sorted
// by name. A param without a value or default reads the environment, so its
// value can be a secret.
func redactParams(params map[string]string, base string) (out map[string]string, page string) {
	out = make(map[string]string, len(params))
	pairs := make([]string, 0, len(params))
	for k, v := range params {
		if lsp.SecretName(k) {
			v = redacted
		}
		out[k] = v
		pairs = append(pairs, k+"="+v)
	}
	if len(pairs) == 0 {
		return out, base
	}
	sort.Strings(pairs)
	return out, base + "#" + strings.Join(pairs, ",")
}

// redactSecrets replaces every value under a secret-looking key.
func redactSecrets(raw json.RawMessage) json.RawMessage {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	out, err := json.Marshal(redactValue(v))
	if err != nil {
		return nil
	}
	return out
}

func redactValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			if lsp.SecretName(k) {
				x[k] = redacted
				continue
			}
			x[k] = redactValue(child)
		}
		return x
	case []any:
		for i, child := range x {
			x[i] = redactValue(child)
		}
		return x
	default:
		return v
	}
}

// defaultedFields lists the spec fields the manifest leaves to their default.
func defaultedFields(raw json.RawMessage, fields ...string) []string {
	var p struct {
		Spec map[string]any `json:"spec"`
	}
	_ = json.Unmarshal(raw, &p) //nolint:errcheck // an unreadable spec counts as all defaulted
	var out []string
	for _, f := range fields {
		if s, _ := p.Spec[f].(string); strings.TrimSpace(s) == "" {
			out = append(out, f)
		}
	}
	return out
}

// relOut is an output path relative to the project root.
func relOut(root, path string) string {
	if path == "" {
		return ""
	}
	return filepath.ToSlash(pathutil.RelPath(root, path))
}

func findReport(rs []artefactResult, name string) (artefactResult, bool) {
	for _, r := range rs {
		if r.Name == name {
			return r, true
		}
	}
	return artefactResult{}, false
}

func findDocument(rs []documentArtefactResult, name string) (documentArtefactResult, bool) {
	for _, r := range rs {
		if r.Name == name {
			return r, true
		}
	}
	return documentArtefactResult{}, false
}

func (m *buildManifestData) selectedReports() []config.Artifact {
	if m == nil {
		return nil
	}
	return m.Selected
}

func (m *buildManifestData) selectedDocuments() []config.DocumentArtefact {
	if m == nil {
		return nil
	}
	return m.SelectedDocuments
}

func (m *buildManifestData) selectedScreenshots() []config.ScreenshotArtefact {
	if m == nil {
		return nil
	}
	return m.SelectedScreenshots
}

// withoutRows drops the rows of executed datasets: the fact sheet keeps only
// their shape, and rows would stay in memory until the build ends.
func withoutRows(ds []pipeline.DatasetPayload) []pipeline.DatasetPayload {
	out := make([]pipeline.DatasetPayload, len(ds))
	for i, d := range ds {
		d.JSONRows = nil
		out[i] = d
	}
	return out
}

// loadSpecDocuments loads the manifests again with every ${VAR} left as
// written, so the fact sheet shows placeholders and never a value.
func loadSpecDocuments(ctx context.Context, root string, kinds config.KindProvider) []config.Document {
	docs, err := config.LoadDirWithOptions(ctx, root, config.LoadOptions{
		Lenient:      true,
		KindProvider: kinds,
		Lookup:       func(name string) (string, bool) { return "${" + name + "}", true },
	})
	if err != nil {
		return nil
	}
	return docs
}

// fillEmpty turns nil tables into empty arrays, so every key is an array.
func (s *FactSheet) fillEmpty() {
	s.Artefacts = nonNil(s.Artefacts)
	s.LayoutPages = nonNil(s.LayoutPages)
	s.SkippedPages = nonNil(s.SkippedPages)
	s.Components = nonNil(s.Components)
	s.Resources = nonNil(s.Resources)
	s.Datasources = nonNil(s.Datasources)
	s.Datasets = nonNil(s.Datasets)
	s.Documents = nonNil(s.Documents)
	s.Lint = nonNil(s.Lint)
	s.LayoutFindings = nonNil(s.LayoutFindings)
	s.Build.Artefacts = nonNil(s.Build.Artefacts)
	s.Build.ExcludeArtefacts = nonNil(s.Build.ExcludeArtefacts)
	s.Build.LintDisabled = nonNil(s.Build.LintDisabled)
	s.Build.LintOverrides = nonNilMap(s.Build.LintOverrides)
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func nonNilMap(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
