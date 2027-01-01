// Package pipeline - builder.go provides the Builder type that decouples
// CLI commands from the internal report orchestration packages (chrome,
// signing, httpserver). CLI commands create a Builder once with session-level
// configuration and call its methods instead of importing and orchestrating
// chrome, signing, and ephemeral-server lifecycles directly.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"bino.bi/bino/internal/chrome"
	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pdf"
	"bino.bi/bino/internal/report/buildlog"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/report/signing"
	"bino.bi/bino/pkg/duckdb"
)

// Builder orchestrates the report build pipeline. It holds per-session
// configuration and provides high-level methods that hide the internal
// orchestration details (ephemeral HTTP servers, Chrome headless shell,
// PDF signing) from CLI commands.
//
// Create one Builder per build/preview/serve session:
//
//	b := &pipeline.Builder{Workdir: absDir, EngineVersion: ver, ...}
//	html, assets, diags := ... // render via pipeline functions or Builder helpers
//	err := b.RenderPDF(ctx, html, assets, pdfOpts)
//	sig, err := b.SignPDF(ctx, pdfPath, profile)
type Builder struct {
	// Workdir is the absolute path to the report project directory.
	Workdir string
	// EngineVersion is the template engine version to use (e.g., "v1.2.3").
	EngineVersion string
	// CacheDir is the directory for CDN/asset caching.
	CacheDir string
	// Logger for pipeline operations. May be nil (defaults to nop).
	Logger logx.Logger

	// QueryLogger is called for each SQL query executed. May be nil.
	QueryLogger func(string)
	// QueryExecLogger is called with detailed metadata per query. May be nil.
	QueryExecLogger duckdb.QueryExecLogger

	// EmbedOptions configures CSV embedding for build logs.
	EmbedOptions buildlog.EmbedOptions
	// ExecutionPlan tracks build execution steps. May be nil.
	ExecutionPlan *buildlog.ExecutionPlan

	// DataValidation controls how data validation errors are handled.
	DataValidation dataset.DataValidationMode
	// DataValidationSampleSize limits how many rows are validated.
	DataValidationSampleSize int
	// ContinueOnQueryError downgrades dataset query failures to warnings
	// instead of failing the render. See dataset.ExecuteOptions.
	ContinueOnQueryError bool

	// PluginOptions carries plugin integration state. May be nil.
	PluginOptions *render.PluginOptions
	// PostRenderHTMLHook is called after HTML generation. May be nil.
	PostRenderHTMLHook func(ctx context.Context, html []byte) ([]byte, error)
	// PostDatasetHook is called after dataset execution. May be nil.
	PostDatasetHook func(ctx context.Context, datasets []DatasetPayload) error
	// DatasetShape counts the rows and reads the columns of every executed
	// dataset of a report artefact, for the build fact sheet.
	DatasetShape bool
	// KindProvider supplies plugin kinds for document data scoping. May be nil.
	KindProvider config.KindProvider
	// DataChecks are the checks of the data that drawn components bind.
	DataChecks DataChecks
}

func (b *Builder) logger() logx.Logger {
	if b.Logger != nil {
		return b.Logger
	}
	return logx.Nop()
}

// ---------------------------------------------------------------------------
// Render helpers - convenience wrappers that use the Builder's session config
// ---------------------------------------------------------------------------

// RenderArtefactHTML generates HTML for a specific ReportArtefact.
func (b *Builder) RenderArtefactHTML(ctx context.Context, docs []config.Document, artifact config.Artifact) (RenderResult, error) {
	return RenderArtefactHTML(ctx, b.Workdir, docs, artifact, RenderArtefactOptions{
		EngineVersion:            b.EngineVersion,
		QueryLogger:              b.QueryLogger,
		QueryExecLogger:          b.QueryExecLogger,
		EmbedOptions:             b.EmbedOptions,
		ExecutionPlan:            b.ExecutionPlan,
		DataValidation:           b.DataValidation,
		DataValidationSampleSize: b.DataValidationSampleSize,
		ContinueOnQueryError:     b.ContinueOnQueryError,
		PluginOptions:            b.PluginOptions,
		PostRenderHTMLHook:       b.PostRenderHTMLHook,
		PostDatasetHook:          b.PostDatasetHook,
		DataChecks:               b.DataChecks,
		DatasetShape:             b.DatasetShape,
	})
}

// RenderScreenshotHTML generates HTML for a ScreenshotArtefact.
func (b *Builder) RenderScreenshotHTML(ctx context.Context, docs []config.Document, artifact config.ScreenshotArtefact) (RenderResult, error) {
	return RenderScreenshotArtefactHTML(ctx, b.Workdir, docs, artifact, RenderScreenshotArtefactOptions{
		EngineVersion:            b.EngineVersion,
		QueryLogger:              b.QueryLogger,
		QueryExecLogger:          b.QueryExecLogger,
		EmbedOptions:             b.EmbedOptions,
		ExecutionPlan:            b.ExecutionPlan,
		DataValidation:           b.DataValidation,
		DataValidationSampleSize: b.DataValidationSampleSize,
		ContinueOnQueryError:     b.ContinueOnQueryError,
		PluginOptions:            b.PluginOptions,
		PostRenderHTMLHook:       b.PostRenderHTMLHook,
		PostDatasetHook:          b.PostDatasetHook,
		DataChecks:               b.DataChecks,
	})
}

// RenderDocumentHTML generates HTML for a DocumentArtefact.
func (b *Builder) RenderDocumentHTML(ctx context.Context, docs []config.Document, artifact config.DocumentArtefact, opts DocumentArtefactRenderOptions) (DocumentArtefactResult, error) {
	if opts.EngineVersion == "" {
		opts.EngineVersion = b.EngineVersion
	}
	if opts.PluginOptions == nil {
		opts.PluginOptions = b.PluginOptions
	}
	if opts.KindProvider == nil {
		opts.KindProvider = b.KindProvider
	}
	if opts.PostRenderHTMLHook == nil {
		opts.PostRenderHTMLHook = b.PostRenderHTMLHook
	}
	if opts.PostDatasetHook == nil {
		opts.PostDatasetHook = b.PostDatasetHook
	}
	opts.ContinueOnQueryError = opts.ContinueOnQueryError || b.ContinueOnQueryError
	opts.DataChecks = b.DataChecks
	return RenderDocumentArtefactHTML(ctx, b.Workdir, docs, artifact, opts)
}

// RenderPresentationHTML generates Reveal.js HTML for a ReportArtefact's presentation view.
func (b *Builder) RenderPresentationHTML(ctx context.Context, docs []config.Document, artifact config.Artifact) (PresentationArtefactResult, error) {
	return RenderPresentationArtefactHTML(ctx, b.Workdir, docs, artifact, PresentationArtefactRenderOptions{
		EngineVersion:            b.EngineVersion,
		QueryLogger:              b.QueryLogger,
		QueryExecLogger:          b.QueryExecLogger,
		DataValidation:           b.DataValidation,
		DataValidationSampleSize: b.DataValidationSampleSize,
		ContinueOnQueryError:     b.ContinueOnQueryError,
		PluginOptions:            b.PluginOptions,
		PostDatasetHook:          b.PostDatasetHook,
	})
}

// RenderPresentationPreviewHTML generates Reveal.js HTML for preview mode (server-relative CDN, shared session).
func (b *Builder) RenderPresentationPreviewHTML(ctx context.Context, docs []config.Document, artifact config.Artifact, session *duckdb.Session) (PresentationArtefactResult, error) {
	return RenderPresentationArtefactHTMLForPreview(ctx, b.Workdir, docs, artifact, PresentationArtefactRenderOptions{
		EngineVersion:            b.EngineVersion,
		QueryLogger:              b.QueryLogger,
		DataValidation:           b.DataValidation,
		DataValidationSampleSize: b.DataValidationSampleSize,
		ContinueOnQueryError:     b.ContinueOnQueryError,
		PluginOptions:            b.PluginOptions,
		PostDatasetHook:          b.PostDatasetHook,
		Session:                  session,
	})
}

// RenderPreviewFrame generates a two-phase frame+context render for preview mode.
func (b *Builder) RenderPreviewFrame(ctx context.Context, docs []config.Document) (FrameRenderResult, error) {
	return RenderHTMLFrameAndContext(ctx, docs, RenderOptions{
		Workdir:                  b.Workdir,
		Language:                 "de",
		Mode:                     RenderModePreview,
		EngineVersion:            b.EngineVersion,
		QueryLogger:              b.QueryLogger,
		DataValidation:           b.DataValidation,
		DataValidationSampleSize: b.DataValidationSampleSize,
		ContinueOnQueryError:     b.ContinueOnQueryError,
		PluginOptions:            b.PluginOptions,
		PostRenderHTMLHook:       b.PostRenderHTMLHook,
		PostDatasetHook:          b.PostDatasetHook,
	})
}

// RenderArtefactPreviewFrame generates a two-phase artifact frame+context for preview.
func (b *Builder) RenderArtefactPreviewFrame(ctx context.Context, docs []config.Document, artifact config.Artifact) (FrameRenderResult, error) {
	return RenderArtefactFrameAndContextWithOptions(ctx, b.Workdir, docs, artifact, FrameRenderOptions{
		QueryLogger:              b.QueryLogger,
		EngineVersion:            b.EngineVersion,
		DataValidation:           b.DataValidation,
		DataValidationSampleSize: b.DataValidationSampleSize,
		ContinueOnQueryError:     b.ContinueOnQueryError,
		PluginOptions:            b.PluginOptions,
		PostRenderHTMLHook:       b.PostRenderHTMLHook,
		PostDatasetHook:          b.PostDatasetHook,
	})
}

// ---------------------------------------------------------------------------
// Chrome PDF rendering
// ---------------------------------------------------------------------------

// PDFRenderOptions configures a single Chrome PDF capture.
type PDFRenderOptions struct {
	PDFPath               string
	ChromePath            string
	Format                string
	Orientation           string
	Debug                 bool
	WaitForComponentReady bool
	ReadyConsolePrefix    string
	// WaitForPlugins waits for plugin components without the engine wait.
	// Document PDFs set it. The report PDF waits for them through
	// WaitForComponentReady.
	WaitForPlugins bool
	// AllowIncompletePlugins logs a failed or never-defined plugin element
	// as a warning instead of failing the render.
	AllowIncompletePlugins bool
	// Document-specific header/footer options.
	DisplayHeaderFooter bool
	HeaderTemplate      string
	FooterTemplate      string
	MarginTop           string
	MarginBottom        string
	// OnLayoutState, when set, receives a getLayoutState() capture of the page
	// that produced the PDF. Nil disables the capture.
	OnLayoutState func(snapshot []byte)
	// OnNumberValues, when set, receives what the tables and charts of that
	// page show. Nil disables the capture.
	OnNumberValues func(capture []byte)
}

// RenderPDF starts an ephemeral HTTP server with the given HTML and assets,
// then uses Chrome headless shell to capture a PDF. The server is shut down
// automatically after the PDF is generated (or on error/cancellation).
func (b *Builder) RenderPDF(ctx context.Context, html []byte, assets []render.LocalAsset, opts PDFRenderOptions) error {
	return b.RenderPDFWithData(ctx, html, assets, nil, opts)
}

// RenderPDFWithData is RenderPDF that additionally registers dataset/datasource
// payloads on the ephemeral server's data store. Pass the EmittedData returned
// by the renderer when DataMode == "url"; pass nil for inline mode.
func (b *Builder) RenderPDFWithData(ctx context.Context, html []byte, assets []render.LocalAsset, emitted []render.EmittedData, opts PDFRenderOptions) error {
	srv, err := newEphemeralServer(ctx, b.CacheDir, b.logger(), html, ConvertLocalAssets(assets), emitted, b.pluginAssetHandler())
	if err != nil {
		return fmt.Errorf("start ephemeral server: %w", err)
	}

	pdfErr := chrome.RenderPDF(ctx, b.chromePDFOptions(srv.URL(), opts))
	closeErr := srv.Close()

	if pdfErr != nil {
		return pdfErr
	}
	if closeErr != nil && !errors.Is(closeErr, context.Canceled) {
		return fmt.Errorf("stop ephemeral server: %w", closeErr)
	}
	return normalizePDFIfRequested(opts.PDFPath)
}

// chromePDFOptions maps opts to the Chrome options for the page at url.
func (b *Builder) chromePDFOptions(url string, opts PDFRenderOptions) chrome.PDFOptions {
	return chrome.PDFOptions{
		URL:                    url,
		PDFPath:                opts.PDFPath,
		ChromePath:             opts.ChromePath,
		Format:                 opts.Format,
		Orientation:            opts.Orientation,
		Timeout:                2 * time.Minute,
		Debug:                  opts.Debug,
		WaitForComponentReady:  opts.WaitForComponentReady,
		ReadyConsolePrefix:     opts.ReadyConsolePrefix,
		WaitForPlugins:         b.waitForPlugins(opts.WaitForComponentReady || opts.WaitForPlugins),
		AllowIncompletePlugins: opts.AllowIncompletePlugins,
		DisplayHeaderFooter:    opts.DisplayHeaderFooter,
		HeaderTemplate:         opts.HeaderTemplate,
		FooterTemplate:         opts.FooterTemplate,
		MarginTop:              opts.MarginTop,
		MarginBottom:           opts.MarginBottom,
		OnLayoutState:          opts.OnLayoutState,
		OnNumberValues:         opts.OnNumberValues,
	}
}

// waitForPlugins reports whether a Chrome render that wants to wait for
// plugin components does so. It only does when a loaded plugin provides a
// component kind, so other projects render exactly as without plugins.
func (b *Builder) waitForPlugins(want bool) bool {
	return want && b.PluginOptions != nil && b.PluginOptions.HasComponentKinds
}

// normalizePDFIfRequested strips nondeterministic metadata (timestamps,
// document ID) from the PDF when SOURCE_DATE_EPOCH is set, following the
// reproducible-builds.org convention.
func normalizePDFIfRequested(pdfPath string) error {
	ts, ok := pdf.SourceDateEpoch()
	if !ok {
		return nil
	}
	return pdf.NormalizeForReproducibility(pdfPath, ts)
}

// RenderPDFToTempFile renders HTML to a temporary PDF file and returns its
// path. The caller is responsible for removing the temp file.
func (b *Builder) RenderPDFToTempFile(ctx context.Context, html []byte, assets []render.LocalAsset, opts PDFRenderOptions) (string, error) {
	return b.RenderPDFToTempFileWithData(ctx, html, assets, nil, opts)
}

// RenderPDFToTempFileWithData mirrors RenderPDFToTempFile but registers
// EmittedData on the ephemeral server when the renderer ran in url mode.
func (b *Builder) RenderPDFToTempFileWithData(ctx context.Context, html []byte, assets []render.LocalAsset, emitted []render.EmittedData, opts PDFRenderOptions) (string, error) {
	tmpFile, err := os.CreateTemp("", "bino-doc-*.pdf")
	if err != nil {
		return "", fmt.Errorf("create temp pdf file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close() //nolint:errcheck // reserves a temp name; the file is still empty and the PDF renderer rewrites it

	renderOpts := opts
	renderOpts.PDFPath = tmpPath
	if err := b.RenderPDFWithData(ctx, html, assets, emitted, renderOpts); err != nil {
		os.Remove(tmpPath)
		return "", err
	}
	return tmpPath, nil
}

// MergePDFs concatenates multiple PDF files into a single output file.
func (b *Builder) MergePDFs(_ context.Context, inFiles []string, outFile string) error {
	if err := pdf.MergeFiles(inFiles, outFile); err != nil {
		return err
	}
	return normalizePDFIfRequested(outFile)
}

// SetPDFInfo writes title, author, subject and keywords into the PDF at
// pdfPath. Call it on the final file, before signing.
func (b *Builder) SetPDFInfo(pdfPath string, info pdf.Info) error {
	if err := pdf.SetInfo(pdfPath, info); err != nil {
		return err
	}
	return normalizePDFIfRequested(pdfPath)
}

// ---------------------------------------------------------------------------
// Chrome screenshot capture
// ---------------------------------------------------------------------------

// ScreenshotRef identifies a component to capture a screenshot of.
type ScreenshotRef struct {
	Kind string
	Name string
	// FileBase works as in chrome.ScreenshotRef.
	FileBase string
}

// ScreenshotCaptureResult holds the result of capturing a single screenshot.
type ScreenshotCaptureResult struct {
	Ref      ScreenshotRef
	FilePath string
	// Page, PageName, Width and Height work as in chrome.ScreenshotResult.
	Page     int
	PageName string
	Width    int
	Height   int
	Error    error
}

// ScreenshotRenderOptions configures a Chrome screenshot capture session.
type ScreenshotRenderOptions struct {
	OutputDir             string
	ChromePath            string
	Format                string
	Orientation           string
	Debug                 bool
	WaitForComponentReady bool
	ReadyConsolePrefix    string
	Refs                  []ScreenshotRef
	FilenamePrefix        string
	FilenamePattern       string
	Scale                 float64
	// AllowIncompletePlugins works as in PDFRenderOptions.
	AllowIncompletePlugins bool
	// OnLayoutState works as in PDFRenderOptions.
	OnLayoutState func(snapshot []byte)
	// OnReviewMap, when set, receives what is where on each captured image.
	OnReviewMap func(result ScreenshotCaptureResult, reviewMap []byte)
	// PaperViewport works as in chrome.ScreenshotOptions.
	PaperViewport bool
}

// CaptureScreenshots starts an ephemeral HTTP server with the given HTML and
// assets, then uses Chrome headless shell to capture screenshots of the
// specified elements. The server is shut down automatically.
func (b *Builder) CaptureScreenshots(ctx context.Context, html []byte, assets []render.LocalAsset, opts ScreenshotRenderOptions) ([]ScreenshotCaptureResult, error) {
	return b.CaptureScreenshotsWithData(ctx, html, assets, nil, opts)
}

// CaptureScreenshotsWithData is CaptureScreenshots that registers EmittedData
// on the ephemeral server when the renderer ran in url mode.
func (b *Builder) CaptureScreenshotsWithData(ctx context.Context, html []byte, assets []render.LocalAsset, emitted []render.EmittedData, opts ScreenshotRenderOptions) ([]ScreenshotCaptureResult, error) {
	srv, err := newEphemeralServer(ctx, b.CacheDir, b.logger(), html, ConvertLocalAssets(assets), emitted, b.pluginAssetHandler())
	if err != nil {
		return nil, fmt.Errorf("start ephemeral server: %w", err)
	}

	// Convert our refs to chrome refs
	chromeRefs := make([]chrome.ScreenshotRef, len(opts.Refs))
	for i, ref := range opts.Refs {
		chromeRefs[i] = chrome.ScreenshotRef{Kind: ref.Kind, Name: ref.Name, FileBase: ref.FileBase}
	}

	chromeOpts := chrome.ScreenshotOptions{
		URL:                    srv.URL(),
		OutputDir:              opts.OutputDir,
		ChromePath:             opts.ChromePath,
		Format:                 opts.Format,
		Orientation:            opts.Orientation,
		Timeout:                2 * time.Minute,
		Debug:                  opts.Debug,
		WaitForComponentReady:  opts.WaitForComponentReady,
		ReadyConsolePrefix:     opts.ReadyConsolePrefix,
		Refs:                   chromeRefs,
		FilenamePrefix:         opts.FilenamePrefix,
		FilenamePattern:        opts.FilenamePattern,
		Scale:                  opts.Scale,
		WaitForPlugins:         b.waitForPlugins(opts.WaitForComponentReady),
		AllowIncompletePlugins: opts.AllowIncompletePlugins,
		OnLayoutState:          opts.OnLayoutState,
		PaperViewport:          opts.PaperViewport,
	}

	if opts.OnReviewMap != nil {
		chromeOpts.OnReviewMap = func(r chrome.ScreenshotResult, reviewMap []byte) {
			opts.OnReviewMap(screenshotCaptureResult(r), reviewMap)
		}
	}

	chromeResults, screenshotErr := chrome.RenderScreenshots(ctx, chromeOpts)
	closeErr := srv.Close()

	if screenshotErr != nil {
		return nil, screenshotErr
	}
	if closeErr != nil && !errors.Is(closeErr, context.Canceled) {
		return nil, fmt.Errorf("stop ephemeral server: %w", closeErr)
	}

	// Convert chrome results to our type
	results := make([]ScreenshotCaptureResult, len(chromeResults))
	for i, r := range chromeResults {
		results[i] = screenshotCaptureResult(r)
	}
	return results, nil
}

// ---------------------------------------------------------------------------
// PDF signing
// ---------------------------------------------------------------------------

// SignPDF applies a digital signature to a PDF file using the given signing profile.
func (b *Builder) SignPDF(ctx context.Context, pdfPath string, profile config.SigningProfile) (signing.Signature, error) {
	return signing.Apply(ctx, profile, pdfPath)
}

// ---------------------------------------------------------------------------
// Ephemeral server - internal helper for Builder methods
// ---------------------------------------------------------------------------

// ephemeralServer is a short-lived HTTP server used to serve rendered HTML
// to Chrome headless shell during PDF generation and screenshot capture.
type ephemeralServer struct {
	server *httpserver.Server
	cancel context.CancelFunc
	errCh  chan error
}

// pluginAssetHandler returns the handler for plugin assets, or nil.
func (b *Builder) pluginAssetHandler() http.Handler {
	if b.PluginOptions == nil {
		return nil
	}
	return b.PluginOptions.AssetHandler
}

func newEphemeralServer(ctx context.Context, cacheDir string, logger logx.Logger, html []byte, assets []httpserver.LocalAsset, emitted []render.EmittedData, pluginAssets http.Handler) (*ephemeralServer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	srv, err := httpserver.New(httpserver.Config{
		ListenAddr: "127.0.0.1:0",
		CacheDir:   cacheDir,
		Logger:     logger,
	})
	if err != nil {
		return nil, fmt.Errorf("create server: %w", err)
	}
	srv.SetLocalAssets(assets)
	srv.SetPluginAssets(pluginAssets)
	// Register dataset/datasource payloads BEFORE installing the HTML so the
	// browser can never hit /__bino/data/... before the data is available.
	for _, e := range emitted {
		switch e.Kind {
		case render.EmittedKindDatasource:
			srv.PutDatasource(e.Name, e.Hash, e.Body)
		case render.EmittedKindDataset:
			srv.PutDataset(e.Name, e.Hash, e.Body)
		}
	}
	srv.SetContentFunc(httpserver.StaticContent(append([]byte(nil), html...), "text/html; charset=utf-8"))

	runCtx, cancel := context.WithCancel(ctx)
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start(runCtx)
	}()
	return &ephemeralServer{server: srv, cancel: cancel, errCh: errCh}, nil
}

func (s *ephemeralServer) URL() string {
	if s == nil || s.server == nil {
		return ""
	}
	return s.server.URL()
}

func (s *ephemeralServer) Close() error {
	if s == nil {
		return nil
	}
	s.cancel()
	select {
	case err := <-s.errCh:
		return err
	case <-time.After(5 * time.Second):
		return fmt.Errorf("server shutdown timed out")
	}
}

func screenshotCaptureResult(r chrome.ScreenshotResult) ScreenshotCaptureResult {
	return ScreenshotCaptureResult{
		Ref:      ScreenshotRef{Kind: r.Ref.Kind, Name: r.Ref.Name, FileBase: r.Ref.FileBase},
		FilePath: r.FilePath,
		Page:     r.Page,
		PageName: r.PageName,
		Width:    r.Width,
		Height:   r.Height,
		Error:    r.Error,
	}
}
