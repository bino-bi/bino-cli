package chrome

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/cdp/jsonv2"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"

	"bino.bi/bino/internal/logx"
)

// PDFOptions controls the HTML-to-PDF export pipeline using chromedp.
type PDFOptions struct {
	URL                   string
	PDFPath               string
	ChromePath            string
	Format                string
	Orientation           string
	Timeout               time.Duration
	Debug                 bool
	WaitForComponentReady bool
	ReadyConsolePrefix    string
	// WaitForPlugins injects window.binoPlugin and waits for the plugin
	// components after the engine wait. A failed or never-defined plugin
	// element fails the render unless AllowIncompletePlugins is set, which
	// logs it as a warning instead.
	WaitForPlugins         bool
	AllowIncompletePlugins bool
	// Header/footer options for document PDFs
	DisplayHeaderFooter bool
	HeaderTemplate      string
	FooterTemplate      string
	MarginTop           string
	MarginBottom        string
	// OnLayoutState, when set, receives a getLayoutState() capture taken after
	// the page settles and before printing. It is not called when the engine
	// predates the API or the capture fails - a missing snapshot never fails a
	// build.
	OnLayoutState func(snapshot []byte)
	// OnNumberValues, when set, receives what every table and chart shows,
	// read after the layout state. Like OnLayoutState it never fails a build.
	OnNumberValues func(capture []byte)
}

// RenderPDF loads the provided URL in a headless Chrome and exports it to PDF.
// It checks ctx.Err() at entry and propagates context to waitForComponentReady.
func RenderPDF(ctx context.Context, opts PDFOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	logger := logx.FromContext(ctx).Channel("chrome")
	if opts.URL == "" {
		return fmt.Errorf("render pdf: url is required")
	}
	if opts.PDFPath == "" {
		return fmt.Errorf("render pdf: pdf path is required")
	}

	if err := os.MkdirAll(filepath.Dir(opts.PDFPath), 0o755); err != nil {
		return fmt.Errorf("render pdf: create output dir: %w", err)
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}

	allocCtx, allocCancel := newExecAllocator(ctx, opts.ChromePath, opts.Debug)
	defer allocCancel()

	taskCtx, taskCancel := chromedp.NewContext(allocCtx)
	defer taskCancel()

	taskCtx, timeoutCancel := context.WithTimeout(taskCtx, timeout)
	defer timeoutCancel()

	// Set up console listener for component readiness before navigation
	var readyCh <-chan struct{}
	if opts.WaitForComponentReady {
		readyCh = observeComponentReady(taskCtx, opts.ReadyConsolePrefix, logger)
	}

	// Navigate and wait for network idle
	actions := []chromedp.Action[chromedp.Void]{chromedp.Navigate(opts.URL), waitNetworkIdle(logger)}
	if opts.WaitForPlugins {
		actions = append([]chromedp.Action[chromedp.Void]{injectPluginRuntime()}, actions...)
	}
	if err := chromedp.Do(taskCtx, actions...); err != nil {
		if errors.Is(err, context.Canceled) {
			return err
		}
		return fmt.Errorf("load %s: %w", opts.URL, err)
	}

	// Wait for component readiness signal
	if readyCh != nil {
		if err := waitForComponentReady(ctx, readyCh, timeout, logger); err != nil {
			return err
		}
	}

	if opts.WaitForPlugins {
		if err := settlePluginComponents(taskCtx, opts.AllowIncompletePlugins, logger); err != nil {
			return err
		}
	}

	// Capture the rendered layout before printing, while the page is still the
	// one that produced the PDF.
	if opts.OnLayoutState != nil {
		if snapshot, err := captureLayoutState(taskCtx, logger); err != nil {
			logger.Warnf("layout-state capture skipped: %v", err)
		} else if len(snapshot) > 0 {
			opts.OnLayoutState(snapshot)
		}
	}
	if opts.OnNumberValues != nil {
		if capture, err := captureNumberValues(taskCtx); err != nil {
			logger.Warnf("number values capture skipped: %v", err)
		} else if len(capture) > 0 {
			opts.OnNumberValues(capture)
		}
	}

	// Build PrintToPDF parameters
	printParams := page.PrintToPDFParams{
		PrintBackground:   new(true),
		PreferCSSPageSize: new(true),
		// Older cdproto always sent these as false; Chrome's own default may differ.
		GenerateTaggedPDF:       new(false),
		GenerateDocumentOutline: new(false),
	}

	format := strings.TrimSpace(opts.Format)
	customFormat := false
	if format != "" {
		if w, h, ok := customFormatDimensions(format); ok {
			customFormat = true
			// Custom formats define landscape dimensions (width > height).
			// Orientation is handled by swapping dimensions rather than using
			// the Landscape flag, because Chrome swaps Width/Height when
			// Landscape is set - which would invert the intended orientation.
			if strings.EqualFold(opts.Orientation, "portrait") {
				w, h = h, w
			}
			printParams.PaperWidth = pxToInches(w)
			printParams.PaperHeight = pxToInches(h)
		} else {
			// Standard paper format
			pw, ph := PaperSizeInches(format)
			if pw > 0 && ph > 0 {
				printParams.PaperWidth = pw
				printParams.PaperHeight = ph
			}
		}
	}

	// Set margins
	marginTop := 0.0
	marginBottom := 0.0
	if opts.DisplayHeaderFooter {
		marginTop = mmToInches(20)    // 20mm default
		marginBottom = mmToInches(15) // 15mm default
		if opts.MarginTop != "" {
			marginTop = parseMargin(opts.MarginTop)
		}
		if opts.MarginBottom != "" {
			marginBottom = parseMargin(opts.MarginBottom)
		}
	}
	printParams.MarginTop = new(marginTop)
	printParams.MarginRight = new(0.0)
	printParams.MarginBottom = new(marginBottom)
	printParams.MarginLeft = new(0.0)

	// Only set Landscape for standard paper formats.
	// Custom formats handle orientation via dimension swapping above.
	if !customFormat && opts.Orientation != "" {
		landscape := strings.EqualFold(opts.Orientation, "landscape")
		printParams.Landscape = new(landscape)
	}

	// Header/footer support
	if opts.DisplayHeaderFooter {
		printParams.DisplayHeaderFooter = new(true)
		if opts.HeaderTemplate != "" {
			printParams.HeaderTemplate = opts.HeaderTemplate
		}
		if opts.FooterTemplate != "" {
			printParams.FooterTemplate = opts.FooterTemplate
		}
	}

	// Generate PDF
	res, err := chromedp.Run(taskCtx, func(ctx context.Context, t *chromedp.Target) (page.PrintToPDFResult, error) {
		return cdp.Call(ctx, t, page.PrintToPDF, printParams)
	})
	if err != nil {
		return fmt.Errorf("generate pdf: %w", err)
	}

	if err := os.WriteFile(opts.PDFPath, res.Data, 0o644); err != nil { //nolint:gosec // G306: PDF output files need standard read perms
		return fmt.Errorf("write pdf: %w", err)
	}

	return nil
}

// ScreenshotOptions controls the HTML-to-screenshot export pipeline using chromedp.
type ScreenshotOptions struct {
	URL                   string
	OutputDir             string
	ChromePath            string
	Format                string
	Orientation           string
	Timeout               time.Duration
	Debug                 bool
	WaitForComponentReady bool
	ReadyConsolePrefix    string
	Refs                  []ScreenshotRef
	FilenamePrefix        string
	FilenamePattern       string  // "index" or "ref"
	Scale                 float64 // device scale factor (e.g. 2.0 for retina)
	// WaitForPlugins and AllowIncompletePlugins work as in PDFOptions.
	WaitForPlugins         bool
	AllowIncompletePlugins bool
	// OnLayoutState works as in PDFOptions.
	OnLayoutState func(snapshot []byte)
	// OnReviewMap, when set, receives what is where on each captured image, as
	// the JSON of captureReviewMap. Like OnLayoutState it never fails a build.
	OnReviewMap func(result ScreenshotResult, reviewMap []byte)
	// PaperViewport sizes the viewport to a paper Format (a4, letter, ...)
	// instead of the XGA fallback, so a paper page lays out as in its PDF.
	PaperViewport bool
}

// ScreenshotRef identifies a component to capture a screenshot of.
//
// Kind "LayoutPage" captures every rendered page with that name, or every
// page when Name is empty. Each page is one result.
type ScreenshotRef struct {
	Kind string
	Name string
	// FileBase, when set, is the file name without ".png" and replaces
	// FilenamePrefix and FilenamePattern. Page captures add "-001", "-002", ...
	// when Name is empty or the page is rendered more than once.
	FileBase string
}

// ScreenshotResult contains the result of a single screenshot capture.
type ScreenshotResult struct {
	Ref      ScreenshotRef
	FilePath string
	// Page is the 1-based position of a page capture among the pages the ref
	// matched; 0 for a component.
	Page int
	// PageName is the LayoutPage shown by a page capture.
	PageName string
	// Width and Height are the image size in pixels.
	Width  int
	Height int
	Error  error
}

// RenderScreenshots loads the provided URL in a headless Chrome and captures screenshots of specified elements.
func RenderScreenshots(ctx context.Context, opts ScreenshotOptions) ([]ScreenshotResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	logger := logx.FromContext(ctx).Channel("chrome")
	if opts.URL == "" {
		return nil, fmt.Errorf("render screenshots: url is required")
	}
	if opts.OutputDir == "" {
		return nil, fmt.Errorf("render screenshots: output dir is required")
	}
	if len(opts.Refs) == 0 {
		return nil, fmt.Errorf("render screenshots: at least one ref is required")
	}

	if err := os.MkdirAll(opts.OutputDir, 0o755); err != nil {
		return nil, fmt.Errorf("render screenshots: create output dir: %w", err)
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}

	// Set viewport size based on format and orientation
	viewportWidth, viewportHeight := 1024, 768 // default XGA
	if w, h, ok := customFormatDimensions(opts.Format); ok {
		viewportWidth, viewportHeight = w, h
	} else if pw, ph := PaperSizeInches(opts.Format); opts.PaperViewport && pw > 0 {
		// Paper sizes are portrait; the swap below turns them for portrait.
		viewportWidth, viewportHeight = int(math.Round(ph*96)), int(math.Round(pw*96))
	}
	if strings.EqualFold(opts.Orientation, "portrait") {
		viewportWidth, viewportHeight = viewportHeight, viewportWidth
	}

	// Apply device scale factor for high-DPI screenshots
	scaleFactor := opts.Scale
	if scaleFactor <= 0 {
		scaleFactor = 1.0
	}

	allocCtx, allocCancel := newExecAllocator(ctx, opts.ChromePath, opts.Debug)
	defer allocCancel()

	taskCtx, taskCancel := chromedp.NewContext(allocCtx)
	defer taskCancel()

	taskCtx, timeoutCancel := context.WithTimeout(taskCtx, timeout)
	defer timeoutCancel()

	// Set up console listener before navigation
	var readyCh <-chan struct{}
	if opts.WaitForComponentReady {
		readyCh = observeComponentReady(taskCtx, opts.ReadyConsolePrefix, logger)
	}

	// Navigate with viewport emulation and wait for network idle
	actions := []chromedp.Action[chromedp.Void]{
		chromedp.EmulateViewport(int64(viewportWidth), int64(viewportHeight), chromedp.EmulateScale(scaleFactor)),
		chromedp.Navigate(opts.URL),
		waitNetworkIdle(logger),
	}
	if opts.WaitForPlugins {
		actions = append([]chromedp.Action[chromedp.Void]{injectPluginRuntime()}, actions...)
	}
	if err := chromedp.Do(taskCtx, actions...); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, err
		}
		return nil, fmt.Errorf("load %s: %w", opts.URL, err)
	}

	if readyCh != nil {
		if err := waitForComponentReady(ctx, readyCh, timeout, logger); err != nil {
			return nil, err
		}
	}

	if opts.WaitForPlugins {
		if err := settlePluginComponents(taskCtx, opts.AllowIncompletePlugins, logger); err != nil {
			return nil, err
		}
	}

	if opts.OnLayoutState != nil {
		if snapshot, err := captureLayoutState(taskCtx, logger); err != nil {
			logger.Warnf("layout-state capture skipped: %v", err)
		} else if len(snapshot) > 0 {
			opts.OnLayoutState(snapshot)
		}
	}

	if opts.OnReviewMap != nil {
		if err := prepareReviewMap(taskCtx); err != nil {
			logger.Warnf("review map skipped: %v", err)
			opts.OnReviewMap = nil
		}
	}

	// Capture screenshots for each ref
	results := make([]ScreenshotResult, 0, len(opts.Refs))
	for i, ref := range opts.Refs {
		if err := ctx.Err(); err != nil {
			return results, err
		}

		if ref.Kind == "LayoutPage" {
			pageResults, err := capturePages(taskCtx, opts, i, ref)
			if err != nil {
				results = append(results, ScreenshotResult{Ref: ref, Error: err})
				continue
			}
			results = append(results, pageResults...)
			continue
		}

		result := ScreenshotResult{Ref: ref}

		selector := elementIDSelector("bino-" + strings.ToLower(ref.Kind) + "-" + ref.Name)

		// Build output filename (always PNG)
		var filename string
		switch {
		case ref.FileBase != "":
			filename = ref.FileBase + ".png"
		case opts.FilenamePattern == "index":
			filename = fmt.Sprintf("%s-%03d.png", opts.FilenamePrefix, i+1)
		default:
			filename = fmt.Sprintf("%s-%s.png", opts.FilenamePrefix, filenamePart(ref.Name))
		}
		result.FilePath = filepath.Join(opts.OutputDir, filename)

		// The screenshot action waits until the element shows up, so a
		// component that is not on the page would hold until the timeout.
		found, err := chromedp.Run(taskCtx, chromedp.Evaluate[bool](fmt.Sprintf("document.querySelector(%s) !== null", jsString(selector))))
		if err == nil && !found {
			err = errors.New("element not found on the rendered page")
		}
		if err != nil {
			result.Error = fmt.Errorf("capture screenshot of %s/%s: %w", ref.Kind, ref.Name, err)
			results = append(results, result)
			continue
		}

		results = append(results, captureElement(taskCtx, opts, result, selector))
	}

	return results, nil
}

// capturePages captures every bn-layout-page that matches ref, in document
// order. Each page gets a unique data-bino-shot attribute first, so one
// selector names exactly one page even when a page is rendered more than once.
func capturePages(ctx context.Context, opts ScreenshotOptions, refIndex int, ref ScreenshotRef) ([]ScreenshotResult, error) {
	tag := fmt.Sprintf("%d-", refIndex)
	// The page name travels as base64, so no name can end the JS literal.
	script := fmt.Sprintf(`(() => {
  const want = new TextDecoder().decode(Uint8Array.from(atob("%s"), (c) => c.charCodeAt(0)));
  const pages = Array.from(document.querySelectorAll("bn-layout-page"))
    .filter((p) => want === "" || p.getAttribute("data-bino-page") === want);
  pages.forEach((p, i) => p.setAttribute("data-bino-shot", "%d-" + (i + 1)));
  return pages.map((p) => p.getAttribute("data-bino-page") || "");
})()`, base64.StdEncoding.EncodeToString([]byte(ref.Name)), refIndex)
	names, err := chromedp.Run(ctx, chromedp.Evaluate[[]string](script))
	if err != nil {
		return nil, fmt.Errorf("find pages: %w", err)
	}
	if len(names) == 0 {
		if ref.Name == "" {
			return nil, errors.New("no page was rendered")
		}
		return nil, fmt.Errorf("page %s was not rendered (check its pageFormat and constraints)", ref.Name)
	}

	base := ref.FileBase
	if base == "" {
		base = opts.FilenamePrefix + "-" + filenamePart(ref.Name)
	}
	numbered := ref.Name == "" || len(names) > 1
	results := make([]ScreenshotResult, 0, len(names))
	for i, name := range names {
		result := ScreenshotResult{Ref: ref, Page: i + 1, PageName: name}
		filename := base + ".png"
		if numbered {
			filename = fmt.Sprintf("%s-%03d.png", base, i+1)
		} else {
			result.Page = 0
		}
		result.FilePath = filepath.Join(opts.OutputDir, filename)
		selector := `[data-bino-shot="` + tag + strconv.Itoa(i+1) + `"]`
		results = append(results, captureElement(ctx, opts, result, selector))
	}
	return results, nil
}

// captureElement screenshots the element at selector into result.FilePath and
// records the image size, and hands its review map to opts.OnReviewMap.
func captureElement(ctx context.Context, opts ScreenshotOptions, result ScreenshotResult, selector string) ScreenshotResult {
	buf, err := chromedp.Run(ctx, chromedp.Screenshot(chromedp.CSS(selector)))
	if err != nil {
		result.Error = fmt.Errorf("capture screenshot of %s: %w", selector, err)
		return result
	}
	if cfg, err := png.DecodeConfig(bytes.NewReader(buf)); err == nil {
		result.Width, result.Height = cfg.Width, cfg.Height
	}
	if err := os.WriteFile(result.FilePath, buf, 0o644); err != nil { //nolint:gosec // G306: screenshot output files need standard read perms
		result.Error = fmt.Errorf("write screenshot %s: %w", result.FilePath, err)
		return result
	}
	if opts.OnReviewMap != nil {
		if raw, err := captureReviewMap(ctx, selector); err != nil {
			logx.FromContext(ctx).Channel("chrome").Warnf("review map of %s skipped: %v", filepath.Base(result.FilePath), err)
		} else if raw != nil {
			opts.OnReviewMap(result, raw)
		}
	}
	return result
}

// jsString quotes s as a JavaScript string literal.
func jsString(s string) string {
	b, _ := json.Marshal(s) //nolint:errcheck // a string always marshals
	return string(b)
}

// newExecAllocator creates a chromedp ExecAllocator with the appropriate flags.
func newExecAllocator(parentCtx context.Context, chromePath string, debug bool) (context.Context, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("font-render-hinting", "none"),
		chromedp.Flag("disable-web-security", true),
		chromedp.Flag("disable-device-discovery-notifications", true),
	)

	if chromePath != "" {
		opts = append(opts, chromedp.ExecPath(chromePath))
	}

	if debug {
		return chromedp.NewExecAllocator(parentCtx, opts...)
	}

	return chromedp.NewExecAllocator(parentCtx, opts...)
}

// waitNetworkIdle returns a chromedp action that enables lifecycle events and
// waits for the "networkIdle" event, indicating no pending network requests.
// A timeout is tolerated (some pages never fire networkIdle) but logged as a
// warning, since the rendered output may be incomplete.
func waitNetworkIdle(logger logx.Logger) chromedp.Action[chromedp.Void] {
	if logger == nil {
		logger = logx.Nop()
	}
	return chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		// Enable lifecycle events
		if _, err := cdp.Call(ctx, t, page.SetLifecycleEventsEnabled, page.SetLifecycleEventsEnabledParams{Enabled: true}); err != nil {
			return err
		}

		for le, err := range cdp.Events(ctx, t, page.LifecycleEvent) {
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) {
					logger.Warnf("Timed out waiting for network idle; rendered output may be incomplete")
				}
				return nil
			}
			if le.Name == "networkIdle" {
				return nil
			}
		}
		return nil
	})
}

// observeComponentReady sets up a listener for console messages that signal
// component readiness. Returns a channel that receives when the component is ready.
func observeComponentReady(ctx context.Context, prefix string, logger logx.Logger) <-chan struct{} {
	ready := make(chan struct{}, 1)
	if prefix == "" {
		prefix = "componentregisterisrendered:"
	} else {
		prefix = strings.ToLower(prefix)
	}
	if logger == nil {
		logger = logx.Nop()
	}

	events := chromedp.Events(ctx, runtime.ConsoleAPICalled)
	go func() {
		for ev, err := range events {
			if err != nil {
				return
			}
			// Join all console.log arguments into a single string,
			// matching Playwright's behavior. In CDP, console.log("prefix:", value)
			// arrives as separate args rather than a single concatenated string.
			var parts []string
			for _, arg := range ev.Args {
				text := strings.TrimSpace(unquoteJSValue(arg.Value))
				if text != "" {
					parts = append(parts, text)
				}
			}
			joined := strings.Join(parts, " ")
			logger.Debugf("Console log: %q", joined)
			if joined == "" {
				continue
			}
			lower := strings.ToLower(joined)
			if !strings.HasPrefix(lower, prefix) {
				continue
			}
			value := strings.TrimSpace(joined[len(prefix):])
			value = strings.Trim(value, "\"'")
			if isTruthy(value) {
				select {
				case ready <- struct{}{}:
				default:
				}
			}
		}
	}()
	return ready
}

// unquoteJSValue extracts a string from a JSON-encoded runtime.RemoteObject value.
func unquoteJSValue(raw jsonv2.Value) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		// If it's not a JSON string, return the raw bytes
		return string(raw)
	}
	return s
}

// waitForComponentReady blocks until the component signals readiness or a timeout/cancellation occurs.
// A timeout is tolerated (the page may never emit the readiness signal) but logged
// as a warning, since the rendered output may be incomplete.
func waitForComponentReady(ctx context.Context, ready <-chan struct{}, timeout time.Duration, logger logx.Logger) error {
	if logger == nil {
		logger = logx.Nop()
	}
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case <-ready:
		return nil
	case <-waitCtx.Done():
		if errors.Is(waitCtx.Err(), context.DeadlineExceeded) {
			logger.Warnf("Component readiness signal not received within %s; rendered output may be incomplete", timeout)
			return nil
		}
		return waitCtx.Err()
	}
}

func isTruthy(value string) bool {
	switch strings.ToLower(value) {
	case "1", "true", "yes", "y":
		return true
	default:
		return false
	}
}

func customFormatDimensions(name string) (width, height int, ok bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "xga":
		return 1024, 768, true
	case "hd":
		return 1280, 720, true
	case "full_hd", "full-hd", "fullhd":
		return 1920, 1080, true
	case "4k":
		return 3840, 2160, true
	case "4k2k":
		return 4096, 2160, true
	default:
		return 0, 0, false
	}
}

// formatDimensionsPx returns the pixel dimensions (width, height) for a given
// page format and orientation. It supports both custom screen formats and
// standard paper sizes at 96 DPI.
func formatDimensionsPx(format, orientation string) (width, height int, ok bool) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		return 0, 0, false
	}

	var w, h int

	if cw, ch, cok := customFormatDimensions(format); cok {
		w, h = cw, ch
	} else {
		switch format {
		case "a3":
			w, h = 1123, 1587
		case "a4":
			w, h = 794, 1123
		case "a5":
			w, h = 559, 794
		case "letter":
			w, h = 816, 1056
		case "legal":
			w, h = 816, 1344
		case "tabloid":
			w, h = 1056, 1632
		default:
			return 0, 0, false
		}

		if strings.EqualFold(orientation, "landscape") {
			w, h = h, w
		}
		return w, h, true
	}

	if strings.EqualFold(orientation, "portrait") {
		w, h = h, w
	}
	return w, h, true
}

// Unit conversion helpers for chromedp PrintToPDF (which uses inches).

// pxToInches converts CSS pixels (96 DPI) to inches.
func pxToInches(px int) float64 {
	return float64(px) / 96.0
}

// mmToInches converts millimeters to inches.
func mmToInches(mm float64) float64 {
	return mm / 25.4
}

// cmToInches converts centimeters to inches.
func cmToInches(cm float64) float64 {
	return cm / 2.54
}

// parseMargin parses a margin string with unit suffix (e.g., "20mm", "1in", "2cm", "96px")
// and returns the value in inches. Defaults to treating bare numbers as millimeters.
func parseMargin(s string) float64 {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0
	}

	var value float64
	switch {
	case strings.HasSuffix(s, "in"):
		_, _ = fmt.Sscanf(strings.TrimSuffix(s, "in"), "%f", &value) //nolint:errcheck // zero on parse failure is the documented fallback
		return value
	case strings.HasSuffix(s, "mm"):
		_, _ = fmt.Sscanf(strings.TrimSuffix(s, "mm"), "%f", &value) //nolint:errcheck // zero on parse failure is the documented fallback
		return mmToInches(value)
	case strings.HasSuffix(s, "cm"):
		_, _ = fmt.Sscanf(strings.TrimSuffix(s, "cm"), "%f", &value) //nolint:errcheck // zero on parse failure is the documented fallback
		return cmToInches(value)
	case strings.HasSuffix(s, "px"):
		_, _ = fmt.Sscanf(strings.TrimSuffix(s, "px"), "%f", &value) //nolint:errcheck // zero on parse failure is the documented fallback
		return value / 96.0
	default:
		// Default: treat as millimeters
		_, _ = fmt.Sscanf(s, "%f", &value) //nolint:errcheck // zero on parse failure is the documented fallback
		return mmToInches(value)
	}
}

// PaperSizeInches returns the portrait paper dimensions in inches for standard formats, or 0, 0 for an unknown one.
func PaperSizeInches(format string) (width, height float64) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "a3":
		return mmToInches(297), mmToInches(420)
	case "a4":
		return mmToInches(210), mmToInches(297)
	case "a5":
		return mmToInches(148), mmToInches(210)
	case "letter":
		return 8.5, 11
	case "legal":
		return 8.5, 14
	case "tabloid":
		return 11, 17
	default:
		return 0, 0
	}
}

// idSelectorEscaper escapes the two characters that end a CSS string.
var idSelectorEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// elementIDSelector matches the element whose id is exactly id. A "#id"
// selector breaks on ids built from scoped names such as "@acme/table", since
// "@" and "/" are not valid in a CSS identifier.
func elementIDSelector(id string) string {
	return `[id="` + idSelectorEscaper.Replace(id) + `"]`
}

// filenamePart makes a component name safe as one file name segment: a scoped
// name such as "@acme/kit/table" must not become a path below the output dir.
// Percent-encoding keeps distinct names apart ("@acme/kit/a-b" and
// "@acme/kit-a/b" must not overwrite each other's file).
func filenamePart(name string) string {
	return url.PathEscape(name)
}
