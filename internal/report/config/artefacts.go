package config

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	reportspec "bino.bi/bino/internal/report/spec"
)

// Artifact captures a validated ReportArtefact manifest.
type Artifact struct {
	Document Document
	Spec     ReportArtefactSpec
	Labels   map[string]string // metadata.labels for constraint context
	Warnings []string
}

const (
	DefaultArtefactFormat      = "xga"
	DefaultArtefactOrientation = "landscape"
	DefaultArtefactLanguage    = "de"
)

// ReportArtefactSpec mirrors the ReportArtefact manifest spec section.
type ReportArtefactSpec struct {
	Format         string            `json:"format"`
	Orientation    string            `json:"orientation"`
	Language       string            `json:"language"`
	LayoutPages    LayoutPagesOrRefs `json:"layoutPages,omitempty"` // page names, glob patterns, or objects with params
	Filename       string            `json:"filename"`
	Title          string            `json:"title"`
	Description    string            `json:"description"`
	Subject        string            `json:"subject"`
	Author         string            `json:"author"`
	Keywords       []string          `json:"keywords"`
	SigningProfile string            `json:"signingProfile,omitempty"`
	SelectedStyle  string            `json:"selectedStyle,omitempty"`
	I18nNamespace  string            `json:"i18nNamespace,omitempty"`
}

// ArtefactByName filters and orders ReportArtefact manifests.
type ArtefactByName []Artifact

func (a ArtefactByName) Len() int           { return len(a) }
func (a ArtefactByName) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ArtefactByName) Less(i, j int) bool { return a[i].Document.Name < a[j].Document.Name }

// CollectArtefacts inspects the provided documents for ReportArtefacts and ensures
// metadata.name uniqueness.
func CollectArtefacts(docs []Document) ([]Artifact, error) {
	artifacts := make([]Artifact, 0, len(docs))
	seen := make(map[string]struct{})
	for _, doc := range docs {
		if doc.Kind != "ReportArtefact" {
			continue
		}
		var payload struct {
			Spec ReportArtefactSpec `json:"spec"`
		}
		if err := json.Unmarshal(doc.Raw, &payload); err != nil {
			return nil, fmt.Errorf("parse ReportArtefact %s: %w", doc.Name, err)
		}
		if doc.Name == "" {
			return nil, fmt.Errorf("report artefact missing metadata.name")
		}
		if _, ok := seen[doc.Name]; ok {
			return nil, fmt.Errorf("multiple ReportArtefact documents share metadata.name %q", doc.Name)
		}
		seen[doc.Name] = struct{}{}
		warnings := applyReportArtefactDefaults(doc.Name, &payload.Spec)
		artifacts = append(artifacts, Artifact{Document: doc, Spec: payload.Spec, Labels: doc.Labels, Warnings: warnings})
	}
	sort.Sort(ArtefactByName(artifacts))
	return artifacts, nil
}

func applyReportArtefactDefaults(name string, spec *ReportArtefactSpec) []string {
	var warnings []string
	if spec == nil {
		return nil
	}
	if strings.TrimSpace(spec.Format) == "" {
		spec.Format = DefaultArtefactFormat
		warnings = append(warnings, fmt.Sprintf("ReportArtefact %s: spec.format not set; defaulting to %s", name, DefaultArtefactFormat))
	}
	if strings.TrimSpace(spec.Orientation) == "" {
		spec.Orientation = DefaultArtefactOrientation
		warnings = append(warnings, fmt.Sprintf("ReportArtefact %s: spec.orientation not set; defaulting to %s", name, DefaultArtefactOrientation))
	}
	if strings.TrimSpace(spec.Language) == "" {
		spec.Language = DefaultArtefactLanguage
		warnings = append(warnings, fmt.Sprintf("ReportArtefact %s: spec.language not set; defaulting to %s", name, DefaultArtefactLanguage))
	}
	// Default layoutPages to ["*"] to select all pages (current behavior)
	if len(spec.LayoutPages) == 0 {
		spec.LayoutPages = LayoutPagesOrRefs{{Page: "*"}}
	}
	return warnings
}

// LiveArtefact captures a validated LiveReportArtefact manifest for production serving.
type LiveArtefact struct {
	Document Document
	Spec     LiveReportArtefactSpec
	Warnings []string
	// BasePath is the path that bino serve runs below, like /dash, see
	// SetBasePath. The routes do not have it. Empty is the root of the host.
	BasePath string
	// HeaderHTML and FooterHTML are the header and the footer of spec.shell as
	// HTML. bino serve sets them.
	HeaderHTML, FooterHTML string
}

// RoutePaths returns the paths of the routes in the order of the manifest.
func (l LiveArtefact) RoutePaths() []string {
	known := slices.DeleteFunc(slices.Clone(l.Document.RouteOrder), func(path string) bool {
		_, ok := l.Spec.Routes[path]
		return !ok
	})
	for _, path := range slices.Sorted(maps.Keys(l.Spec.Routes)) {
		if !slices.Contains(known, path) {
			known = append(known, path)
		}
	}
	return known
}

// LiveReportArtefactSpec mirrors the LiveReportArtefact manifest spec section.
type LiveReportArtefactSpec struct {
	Title       string                   `json:"title"`
	Description string                   `json:"description,omitempty"`
	Language    string                   `json:"language,omitempty"` // of the layoutPages routes, empty is "de"
	Routes      map[string]LiveRouteSpec `json:"routes"`
	PWA         *PWASpec                 `json:"pwa,omitempty"`
	Shell       ShellSpec                `json:"shell,omitzero"`
}

// PWASpec configures Progressive Web App serving for a LiveReportArtefact.
type PWASpec struct {
	Name            string    `json:"name,omitempty"`            // full app name (default: spec.title)
	ShortName       string    `json:"shortName,omitempty"`       // home screen name (default: name)
	Description     string    `json:"description,omitempty"`     // install prompt description (default: spec.description)
	ThemeColor      string    `json:"themeColor,omitempty"`      // browser UI theme color
	BackgroundColor string    `json:"backgroundColor,omitempty"` // splash screen background color
	Display         string    `json:"display,omitempty"`         // standalone, fullscreen, minimal-ui, browser (default: standalone)
	Icons           []PWAIcon `json:"icons"`
}

// PWAIcon references an Asset document used as an installable app icon.
type PWAIcon struct {
	Asset   string `json:"asset"`             // name of an Asset document with spec.type "image" and a source.localPath
	Sizes   string `json:"sizes"`             // WIDTHxHEIGHT, e.g. "512x512"
	Purpose string `json:"purpose,omitempty"` // any or maskable (default: any)
}

// LiveRouteSpec defines a route mapping to a ReportArtefact or LayoutPages.
// Either Artifact or LayoutPages must be set, but not both.
type LiveRouteSpec struct {
	Artifact    string               `json:"artefact,omitempty"`
	LayoutPages LayoutPagesOrRefs    `json:"layoutPages,omitempty"` // one or more LayoutPage names with optional params
	Title       string               `json:"title,omitempty"`
	Group       string               `json:"group,omitempty"` // heading in the menu
	QueryParams []LiveQueryParamSpec `json:"queryParams,omitempty"`
	Language    string               `json:"-"` // of the page. bino serve sets it, empty is "en"
}

// StringOrSlice is an alias for reportspec.StringOrSlice.
type StringOrSlice = reportspec.StringOrSlice

// LiveQueryParamSpec defines an allowed query parameter for live serving.
type LiveQueryParamSpec struct {
	Name        string                 `json:"name"`
	Label       string                 `json:"label,omitempty"`    // shown instead of the name
	Type        string                 `json:"type,omitempty"`     // string, number, number_range, select, date, date_time (default: string)
	Multiple    bool                   `json:"multiple,omitempty"` // a request can choose more than one value of a select
	Default     *string                `json:"default,omitempty"`  // nil means required (HTTP 400 if missing), unless optional is true
	Defaults    []string               `json:"-"`                  // the default of a parameter with multiple, or written as a list. Default is nil then
	Optional    bool                   `json:"optional,omitempty"` // if true, parameter is optional even without default
	Description string                 `json:"description,omitempty"`
	Options     *LiveQueryParamOptions `json:"options,omitempty"` // options for select, number, number_range types
}

// MaxQueryParamValues is how many values a request can choose for a parameter with multiple.
const MaxQueryParamValues = 200

// UnmarshalJSON reads default as one text or as a list.
func (p *LiveQueryParamSpec) UnmarshalJSON(data []byte) error {
	type fields LiveQueryParamSpec
	payload := struct {
		*fields
		Default json.RawMessage `json:"default"`
	}{fields: (*fields)(p)}
	if err := json.Unmarshal(data, &payload); err != nil || len(payload.Default) == 0 {
		return err
	}
	if !p.Multiple && payload.Default[0] != '[' {
		return json.Unmarshal(payload.Default, &p.Default)
	}
	return json.Unmarshal(payload.Default, (*StringOrSlice)(&p.Defaults))
}

// Required reports whether each request has to send a value.
func (p LiveQueryParamSpec) Required() bool {
	return p.Default == nil && p.Defaults == nil && !p.Optional
}

// LayoutPageParamSpec defines a parameter for a LayoutPage.
// Parameters act like environment variables but with higher precedence and type validation.
type LayoutPageParamSpec struct {
	Name        string                  `json:"name"`
	Type        string                  `json:"type,omitempty"`     // string, number, boolean, select, date, date_time (default: string)
	Default     *string                 `json:"default,omitempty"`  // nil means required
	Required    bool                    `json:"required,omitempty"` // true means param must be provided
	Description string                  `json:"description,omitempty"`
	Options     *LayoutPageParamOptions `json:"options,omitempty"` // options for select, number types
}

// LayoutPageParamOptions defines constraints for param values.
type LayoutPageParamOptions struct {
	Items []LayoutPageParamOptionItem `json:"items,omitempty"` // for select
	Min   *float64                    `json:"min,omitempty"`   // for number
	Max   *float64                    `json:"max,omitempty"`   // for number
}

// LayoutPageParamOptionItem defines a select option.
type LayoutPageParamOptionItem struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
}

// LayoutPageRef references a LayoutPage with optional params.
// Supports both string form (just the page name) and object form (page + params).
type LayoutPageRef struct {
	Page   string            `json:"page,omitempty"`
	Params map[string]string `json:"params,omitempty"`
}

// IsGlob returns true if this reference is a glob pattern (string-only, no params).
func (r LayoutPageRef) IsGlob() bool {
	return len(r.Params) == 0 && containsGlobChars(r.Page)
}

// containsGlobChars checks if a string contains glob wildcard characters.
func containsGlobChars(s string) bool {
	return strings.ContainsAny(s, "*?[")
}

// LayoutPagesOrRefs is the type for spec.layoutPages that supports both:
// - String items: "cover", "sales-*"
// - Object items: {page: "regional-sales", params: {REGION: "EU"}}
type LayoutPagesOrRefs []LayoutPageRef

// UnmarshalJSON implements json.Unmarshaler for LayoutPagesOrRefs.
// It accepts:
// - A single string: "cover" -> [{Page: "cover"}]
// - A string array: ["cover", "sales-*"] -> [{Page: "cover"}, {Page: "sales-*"}]
// - A mixed array: ["cover", {page: "sales", params: {REGION: "EU"}}]
func (l *LayoutPagesOrRefs) UnmarshalJSON(data []byte) error {
	// Try single string first
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*l = []LayoutPageRef{{Page: single}}
		return nil
	}

	// Try array
	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return fmt.Errorf("layoutPages must be a string or array: %w", err)
	}

	result := make([]LayoutPageRef, 0, len(items))
	for i, item := range items {
		// Try string first
		var str string
		if err := json.Unmarshal(item, &str); err == nil {
			result = append(result, LayoutPageRef{Page: str})
			continue
		}

		// Try object
		var ref LayoutPageRef
		if err := json.Unmarshal(item, &ref); err != nil {
			return fmt.Errorf("layoutPages[%d] must be string or {page, params}: %w", i, err)
		}
		if ref.Page == "" {
			return fmt.Errorf("layoutPages[%d]: 'page' field is required in object form", i)
		}
		// Validate: globs cannot have params
		if len(ref.Params) > 0 && containsGlobChars(ref.Page) {
			return fmt.Errorf("layoutPages[%d]: glob pattern %q cannot have params; use explicit page name", i, ref.Page)
		}
		result = append(result, ref)
	}
	*l = result
	return nil
}

// MarshalJSON implements json.Marshaler for LayoutPagesOrRefs.
// Returns a single string if only one element with no params, otherwise an array.
func (l LayoutPagesOrRefs) MarshalJSON() ([]byte, error) {
	if len(l) == 1 && len(l[0].Params) == 0 {
		return json.Marshal(l[0].Page)
	}

	// Build array representation
	items := make([]any, len(l))
	for i, ref := range l {
		if len(ref.Params) == 0 {
			items[i] = ref.Page
		} else {
			items[i] = ref
		}
	}
	return json.Marshal(items)
}

// ToStringSlice converts LayoutPagesOrRefs to a simple string slice for backward compatibility.
// This loses param information but is useful for functions that only need page names/patterns.
func (l LayoutPagesOrRefs) ToStringSlice() []string {
	result := make([]string, len(l))
	for i, ref := range l {
		result[i] = ref.Page
	}
	return result
}

// LiveQueryParamOptions defines options for select, number, and number_range type parameters.
type LiveQueryParamOptions struct {
	Items       []LiveQueryParamOptionItem `json:"items,omitempty"`       // static options for select
	Dataset     string                     `json:"dataset,omitempty"`     // dataset name for dynamic options
	ValueColumn string                     `json:"valueColumn,omitempty"` // column to use as value
	LabelColumn string                     `json:"labelColumn,omitempty"` // column to use as label (defaults to valueColumn)
	Min         *float64                   `json:"min,omitempty"`         // min for number/number_range
	Max         *float64                   `json:"max,omitempty"`         // max for number/number_range
	Step        *float64                   `json:"step,omitempty"`        // step for number/number_range
}

// LiveQueryParamOptionItem defines a single option for select type parameters.
type LiveQueryParamOptionItem struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"` // defaults to value if empty
}

// LiveArtefactByName filters and orders LiveReportArtefact manifests.
type LiveArtefactByName []LiveArtefact

func (a LiveArtefactByName) Len() int           { return len(a) }
func (a LiveArtefactByName) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a LiveArtefactByName) Less(i, j int) bool { return a[i].Document.Name < a[j].Document.Name }

// CollectLiveArtefacts inspects the provided documents for LiveReportArtefacts and ensures
// metadata.name uniqueness.
func CollectLiveArtefacts(docs []Document) ([]LiveArtefact, error) {
	artifacts := make([]LiveArtefact, 0, len(docs))
	seen := make(map[string]Document)
	for _, doc := range docs {
		if doc.Kind != "LiveReportArtefact" {
			continue
		}
		var payload struct {
			Spec LiveReportArtefactSpec `json:"spec"`
		}
		if err := json.Unmarshal(doc.Raw, &payload); err != nil {
			return nil, WithSource(doc, fmt.Errorf("parse LiveReportArtefact %s: %w", doc.Name, err))
		}
		if doc.Name == "" {
			return nil, fmt.Errorf("live report artefact missing metadata.name")
		}
		if first, ok := seen[doc.Name]; ok {
			return nil, WithSource(doc, fmt.Errorf("multiple LiveReportArtefact documents share metadata.name %q: %s #%d and %s #%d",
				doc.Name, first.File, first.Position, doc.File, doc.Position))
		}
		seen[doc.Name] = doc
		applyLiveArtefactDefaults(&payload.Spec)
		normalizeDefaults(payload.Spec.Routes)
		var warnings []string
		artifacts = append(artifacts, LiveArtefact{Document: doc, Spec: payload.Spec, Warnings: warnings})
	}
	sort.Sort(LiveArtefactByName(artifacts))
	return artifacts, nil
}

const DefaultPWADisplay = "standalone"

func applyLiveArtefactDefaults(spec *LiveReportArtefactSpec) {
	if spec == nil || spec.PWA == nil {
		return
	}
	pwa := spec.PWA
	if strings.TrimSpace(pwa.Name) == "" {
		pwa.Name = spec.Title
	}
	if strings.TrimSpace(pwa.ShortName) == "" {
		pwa.ShortName = pwa.Name
	}
	if strings.TrimSpace(pwa.Description) == "" {
		pwa.Description = spec.Description
	}
	if strings.TrimSpace(pwa.Display) == "" {
		pwa.Display = DefaultPWADisplay
	}
	for i := range pwa.Icons {
		if strings.TrimSpace(pwa.Icons[i].Purpose) == "" {
			pwa.Icons[i].Purpose = "any"
		}
	}
}

// normalizeDefaults brings the defaults that are no free text into the form that
// a request sends. It removes the spaces and line breaks around them, and the time
// that YAML adds to a date without quotes: 2024-12-31 is 2024-12-31T00:00:00Z. The
// values of a DataSet are not known here and can have spaces.
func normalizeDefaults(routes map[string]LiveRouteSpec) {
	for _, route := range routes {
		for _, p := range route.QueryParams {
			if p.Default != nil {
				*p.Default = p.normalizeDefault(*p.Default)
			}
			for i, text := range p.Defaults {
				p.Defaults[i] = p.normalizeDefault(text)
			}
		}
	}
}

func (p LiveQueryParamSpec) normalizeDefault(text string) string {
	isItem := func(item LiveQueryParamOptionItem) bool { return item.Value == text }
	switch {
	case p.Type == "" || p.Type == "string":
		return text
	case p.Options != nil && slices.ContainsFunc(p.Options.Items, isItem):
		return text // the spaces are a part of the option
	case p.Type == "select" && p.Options != nil && p.Options.Dataset != "":
		return strings.Trim(text, "\r\n")
	case p.Type == "date":
		return reportspec.NormalizeDateString(strings.TrimSpace(text))
	default:
		return strings.TrimSpace(text)
	}
}

// FindLiveArtefact finds a LiveReportArtefact by name.
// Returns nil if not found.
func FindLiveArtefact(artifacts []LiveArtefact, name string) *LiveArtefact {
	for i := range artifacts {
		if artifacts[i].Document.Name == name {
			return &artifacts[i]
		}
	}
	return nil
}

// GetQueryParamDefaults returns a map of query param names to their default values.
// Parameters without defaults and those with a list are not included in the map.
func (r *LiveRouteSpec) GetQueryParamDefaults() map[string]string {
	defaults := make(map[string]string)
	for _, p := range r.QueryParams {
		if p.Default != nil {
			defaults[p.Name] = *p.Default
		}
	}
	return defaults
}

// GetRequiredQueryParams returns a list of query param names that have no default and are not optional.
func (r *LiveRouteSpec) GetRequiredQueryParams() []string {
	var required []string
	for _, p := range r.QueryParams {
		if p.Required() {
			required = append(required, p.Name)
		}
	}
	return required
}

// ScreenshotArtefact captures a validated ScreenshotArtefact manifest.
type ScreenshotArtefact struct {
	Document Document
	Spec     ScreenshotArtefactSpec
	Labels   map[string]string
	Warnings []string
}

const (
	DefaultScreenshotFilenamePattern = "ref"
	DefaultScreenshotImageFormat     = "png"
)

// ScreenshotArtefactSpec mirrors the ScreenshotArtefact manifest spec section.
type ScreenshotArtefactSpec struct {
	Refs            []ScreenshotRef `json:"refs"`
	LayoutPages     StringOrSlice   `json:"layoutPages"` // one or more LayoutPage names to render
	Format          string          `json:"format"`
	Orientation     string          `json:"orientation"`
	Language        string          `json:"language"`
	FilenamePrefix  string          `json:"filenamePrefix"`
	FilenamePattern string          `json:"filenamePattern,omitempty"` // "index" or "ref"
	ImageFormat     string          `json:"imageFormat,omitempty"`     // "png" or "jpeg"
	Quality         *int            `json:"quality,omitempty"`         // JPEG quality 1-100
	OmitBackground  bool            `json:"omitBackground,omitempty"`
	Scale           string          `json:"scale,omitempty"` // "css" or "device"
}

// ScreenshotRef identifies a component to capture a screenshot of.
type ScreenshotRef struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// ScreenshotArtefactByName filters and orders ScreenshotArtefact manifests.
type ScreenshotArtefactByName []ScreenshotArtefact

func (a ScreenshotArtefactByName) Len() int           { return len(a) }
func (a ScreenshotArtefactByName) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ScreenshotArtefactByName) Less(i, j int) bool { return a[i].Document.Name < a[j].Document.Name }

// CollectScreenshotArtefacts inspects the provided documents for ScreenshotArtefacts and ensures
// metadata.name uniqueness.
func CollectScreenshotArtefacts(docs []Document) ([]ScreenshotArtefact, error) {
	artifacts := make([]ScreenshotArtefact, 0, len(docs))
	seen := make(map[string]struct{})
	for _, doc := range docs {
		if doc.Kind != "ScreenshotArtefact" {
			continue
		}
		var payload struct {
			Spec ScreenshotArtefactSpec `json:"spec"`
		}
		if err := json.Unmarshal(doc.Raw, &payload); err != nil {
			return nil, fmt.Errorf("parse ScreenshotArtefact %s: %w", doc.Name, err)
		}
		if doc.Name == "" {
			return nil, fmt.Errorf("screenshot artefact missing metadata.name")
		}
		if _, ok := seen[doc.Name]; ok {
			return nil, fmt.Errorf("multiple ScreenshotArtefact documents share metadata.name %q", doc.Name)
		}
		seen[doc.Name] = struct{}{}
		warnings := applyScreenshotArtefactDefaults(doc.Name, &payload.Spec)
		artifacts = append(artifacts, ScreenshotArtefact{Document: doc, Spec: payload.Spec, Labels: doc.Labels, Warnings: warnings})
	}
	sort.Sort(ScreenshotArtefactByName(artifacts))
	return artifacts, nil
}

func applyScreenshotArtefactDefaults(name string, spec *ScreenshotArtefactSpec) []string {
	var warnings []string
	if spec == nil {
		return nil
	}
	if strings.TrimSpace(spec.Format) == "" {
		spec.Format = DefaultArtefactFormat
		warnings = append(warnings, fmt.Sprintf("ScreenshotArtefact %s: spec.format not set; defaulting to %s", name, DefaultArtefactFormat))
	}
	if strings.TrimSpace(spec.Orientation) == "" {
		spec.Orientation = DefaultArtefactOrientation
		warnings = append(warnings, fmt.Sprintf("ScreenshotArtefact %s: spec.orientation not set; defaulting to %s", name, DefaultArtefactOrientation))
	}
	if strings.TrimSpace(spec.Language) == "" {
		spec.Language = DefaultArtefactLanguage
		warnings = append(warnings, fmt.Sprintf("ScreenshotArtefact %s: spec.language not set; defaulting to %s", name, DefaultArtefactLanguage))
	}
	if strings.TrimSpace(spec.FilenamePattern) == "" {
		spec.FilenamePattern = DefaultScreenshotFilenamePattern
	}
	if strings.TrimSpace(spec.ImageFormat) == "" {
		spec.ImageFormat = DefaultScreenshotImageFormat
	}
	return warnings
}

// DocumentArtefact captures a validated DocumentArtefact manifest.
type DocumentArtefact struct {
	Document Document
	Spec     DocumentArtefactSpec
	Labels   map[string]string
	Warnings []string
}

const (
	DefaultDocumentFormat      = "a4"
	DefaultDocumentOrientation = "portrait"
	DefaultDocumentLocale      = "de"
)

// DocumentArtefactSpec mirrors the DocumentArtefact manifest spec section.
type DocumentArtefactSpec struct {
	Format                  string           `json:"format"`
	Orientation             string           `json:"orientation"`
	Locale                  string           `json:"locale"`
	Filename                string           `json:"filename"`
	Title                   string           `json:"title"`
	Author                  string           `json:"author"`
	Subject                 string           `json:"subject"`
	Keywords                []string         `json:"keywords"`
	Sources                 SourcesOrStrings `json:"sources"`
	Stylesheet              string           `json:"stylesheet"`
	TableOfContents         bool             `json:"tableOfContents"`
	PageBreakBetweenSources bool             `json:"pageBreakBetweenSources"`
	SigningProfile          string           `json:"signingProfile,omitempty"`
	// Header/footer options for PDF output
	DisplayHeaderFooter bool   `json:"displayHeaderFooter"`
	HeaderTemplate      string `json:"headerTemplate,omitempty"`
	FooterTemplate      string `json:"footerTemplate,omitempty"`
	MarginTop           string `json:"marginTop,omitempty"`
	MarginBottom        string `json:"marginBottom,omitempty"`
	// Math enables LaTeX math rendering via KaTeX ($...$, $$...$$).
	// Pointer to distinguish unset (nil -> default true) from explicit false.
	Math *bool `json:"math,omitempty"`
	// TOCNumbering enables hierarchical chapter numbering in the table of contents
	// (e.g. 1, 1.1, 1.1.1, 1.1.1 a). Defaults to true when tableOfContents is enabled.
	// Pointer to distinguish unset (nil -> default true) from explicit false.
	TOCNumbering *bool `json:"tocNumbering,omitempty"`
	// CodeHighlight configures syntax highlighting of fenced code blocks.
	// Nil means highlighting with the default theme and no line numbers.
	CodeHighlight *CodeHighlightSpec `json:"codeHighlight,omitempty"`
	// Cover adds pages before and after the content that get no page number,
	// header or footer.
	Cover *CoverSpec `json:"cover,omitempty"`
}

// CoverSpec mirrors spec.cover of a DocumentArtefact.
type CoverSpec struct {
	Front []CoverPage `json:"front,omitempty"`
	Back  []CoverPage `json:"back,omitempty"`
}

// CoverPage is one cover page. Exactly one of Image, PDF, Template and HTML is set.
type CoverPage struct {
	// Image names an Asset of type image, shown full bleed.
	Image string `json:"image,omitempty"`
	// Fit is the object-fit of the image: cover (default) or contain.
	Fit string `json:"fit,omitempty"`
	// PDF names an Asset holding a PDF; Page selects one page (1-based, default 1).
	PDF  string `json:"pdf,omitempty"`
	Page int    `json:"page,omitempty"`
	// Template names a built-in cover template.
	Template string `json:"template,omitempty"`
	// HTML is a Go html/template body.
	HTML string `json:"html,omitempty"`
	// CSS is added to the cover page after the template styles.
	CSS    string         `json:"css,omitempty"`
	Params map[string]any `json:"params,omitempty"`
}

// HasCover reports whether any front or back cover page is set.
func (s *DocumentArtefactSpec) HasCover() bool {
	return s.Cover != nil && len(s.Cover.Front)+len(s.Cover.Back) > 0
}

// CodeHighlightSpec mirrors spec.codeHighlight of a DocumentArtefact.
type CodeHighlightSpec struct {
	// Theme is a chroma style name, or "none" to disable highlighting.
	Theme       string `json:"theme,omitempty"`
	LineNumbers bool   `json:"lineNumbers,omitempty"`
}

// MathEnabled returns whether math rendering is enabled (defaults to true).
func (s *DocumentArtefactSpec) MathEnabled() bool {
	if s.Math == nil {
		return true // default
	}
	return *s.Math
}

// TOCNumberingEnabled returns whether hierarchical numbering in the TOC is enabled (defaults to true).
func (s *DocumentArtefactSpec) TOCNumberingEnabled() bool {
	if s.TOCNumbering == nil {
		return true // default
	}
	return *s.TOCNumbering
}

// SourcesOrStrings is a flexible type for document sources that supports both:
// - New format: ["./docs/*.md", "./other.md"] (string array with glob support)
// - Legacy format: [{file: "./path.md"}] (object array for backward compatibility)
type SourcesOrStrings []string

// UnmarshalJSON implements json.Unmarshaler for SourcesOrStrings.
// It accepts both a string array and an array of DocumentSource objects.
func (s *SourcesOrStrings) UnmarshalJSON(data []byte) error {
	// Try string array first (new format)
	var strs []string
	if err := json.Unmarshal(data, &strs); err == nil {
		*s = strs
		return nil
	}

	// Try object array (legacy format)
	var sources []DocumentSource
	if err := json.Unmarshal(data, &sources); err != nil {
		return fmt.Errorf("sources must be either a string array or array of {file: string} objects: %w", err)
	}

	// Convert to string array
	result := make([]string, len(sources))
	for i, src := range sources {
		result[i] = src.File
	}
	*s = result
	return nil
}

// MarshalJSON implements json.Marshaler for SourcesOrStrings.
// It always marshals as a string array (new format).
func (s SourcesOrStrings) MarshalJSON() ([]byte, error) {
	return json.Marshal([]string(s))
}

// DocumentSource specifies a markdown file to include in the document.
//
// Deprecated: Use string paths directly in the sources array instead.
type DocumentSource struct {
	File string `json:"file"`
}

// DocumentArtefactByName filters and orders DocumentArtefact manifests.
type DocumentArtefactByName []DocumentArtefact

func (a DocumentArtefactByName) Len() int           { return len(a) }
func (a DocumentArtefactByName) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a DocumentArtefactByName) Less(i, j int) bool { return a[i].Document.Name < a[j].Document.Name }

// CollectDocumentArtefacts inspects the provided documents for DocumentArtefacts and ensures
// metadata.name uniqueness.
func CollectDocumentArtefacts(docs []Document) ([]DocumentArtefact, error) {
	artifacts := make([]DocumentArtefact, 0, len(docs))
	seen := make(map[string]struct{})
	for _, doc := range docs {
		if doc.Kind != "DocumentArtefact" {
			continue
		}
		var payload struct {
			Spec DocumentArtefactSpec `json:"spec"`
		}
		if err := json.Unmarshal(doc.Raw, &payload); err != nil {
			return nil, fmt.Errorf("parse DocumentArtefact %s: %w", doc.Name, err)
		}
		if doc.Name == "" {
			return nil, fmt.Errorf("document artefact missing metadata.name")
		}
		if _, ok := seen[doc.Name]; ok {
			return nil, fmt.Errorf("multiple DocumentArtefact documents share metadata.name %q", doc.Name)
		}
		seen[doc.Name] = struct{}{}
		warnings := applyDocumentArtefactDefaults(doc.Name, &payload.Spec)
		artifacts = append(artifacts, DocumentArtefact{Document: doc, Spec: payload.Spec, Labels: doc.Labels, Warnings: warnings})
	}
	sort.Sort(DocumentArtefactByName(artifacts))
	return artifacts, nil
}

func applyDocumentArtefactDefaults(name string, spec *DocumentArtefactSpec) []string {
	var warnings []string
	if spec == nil {
		return nil
	}
	if strings.TrimSpace(spec.Format) == "" {
		spec.Format = DefaultDocumentFormat
		warnings = append(warnings, fmt.Sprintf("DocumentArtefact %s: spec.format not set; defaulting to %s", name, DefaultDocumentFormat))
	}
	if strings.TrimSpace(spec.Orientation) == "" {
		spec.Orientation = DefaultDocumentOrientation
		warnings = append(warnings, fmt.Sprintf("DocumentArtefact %s: spec.orientation not set; defaulting to %s", name, DefaultDocumentOrientation))
	}
	if strings.TrimSpace(spec.Locale) == "" {
		spec.Locale = DefaultDocumentLocale
		warnings = append(warnings, fmt.Sprintf("DocumentArtefact %s: spec.locale not set; defaulting to %s", name, DefaultDocumentLocale))
	}
	// Default to page breaks between sources
	if !spec.PageBreakBetweenSources && len(spec.Sources) > 1 {
		spec.PageBreakBetweenSources = true
	}
	return warnings
}

// PresentationConfig holds presentation settings extracted from ReportArtefact labels.
// All fields have sensible defaults; labels are optional fine-tuning knobs for reveal.js.
type PresentationConfig struct {
	Theme           string
	Transition      string
	TransitionSpeed string
	AutoSlide       int
	Loop            bool
	Controls        bool
	Progress        bool
	Hash            bool
	CustomCSS       string
	Format          string // slide dimensions format; falls back to artifact's spec.format
}

// ExtractPresentationConfig reads pres.* labels from a ReportArtefact and returns
// a PresentationConfig with sensible defaults applied. defaultFormat is used when
// pres.format is not set (typically the artifact's spec.format).
func ExtractPresentationConfig(labels map[string]string, defaultFormat string) PresentationConfig {
	cfg := PresentationConfig{
		Theme:           "white",
		Transition:      "slide",
		TransitionSpeed: "default",
		Controls:        true,
		Progress:        true,
		Hash:            true,
		Format:          defaultFormat,
	}
	if cfg.Format == "" {
		cfg.Format = "hd"
	}
	if v, ok := labels["presentation.theme"]; ok && v != "" {
		cfg.Theme = v
	}
	if v, ok := labels["presentation.transition"]; ok && v != "" {
		cfg.Transition = v
	}
	if v, ok := labels["presentation.transitionSpeed"]; ok && v != "" {
		cfg.TransitionSpeed = v
	}
	if v, ok := labels["presentation.autoSlide"]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.AutoSlide = n
		}
	}
	if v, ok := labels["presentation.loop"]; ok {
		cfg.Loop = v == "true"
	}
	if v, ok := labels["presentation.controls"]; ok {
		cfg.Controls = v != "false"
	}
	if v, ok := labels["presentation.progress"]; ok {
		cfg.Progress = v != "false"
	}
	if v, ok := labels["presentation.hash"]; ok {
		cfg.Hash = v != "false"
	}
	if v, ok := labels["presentation.customCSS"]; ok && v != "" {
		cfg.CustomCSS = v
	}
	if v, ok := labels["presentation.format"]; ok && v != "" {
		cfg.Format = v
	}
	return cfg
}
