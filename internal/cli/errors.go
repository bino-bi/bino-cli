package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/fatih/color"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/spec"
)

// ErrorKind categorizes CLI errors for appropriate exit codes and user messaging.
type ErrorKind string

const (
	// ErrorKindConfig indicates user-fixable configuration issues (YAML, flags, paths).
	ErrorKindConfig ErrorKind = "config"
	// ErrorKindRuntime indicates errors during command execution (rendering, I/O).
	ErrorKindRuntime ErrorKind = "runtime"
	// ErrorKindExternal indicates failures in external dependencies (Chrome, network).
	ErrorKindExternal ErrorKind = "external"
	// ErrorKindUnknown is the fallback for unclassified errors.
	ErrorKindUnknown ErrorKind = "unknown"
)

// exitError wraps an error with a classification kind for exit code mapping.
type exitError struct {
	kind ErrorKind
	err  error
	hint string // optional override hint
}

func (e *exitError) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *exitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

// wrapError creates an exitError with the given kind.
func wrapError(kind ErrorKind, err error) error {
	if err == nil {
		return nil
	}
	return &exitError{kind: kind, err: err}
}

// wrapErrorWithHint creates an exitError with a custom hint message.
func wrapErrorWithHint(kind ErrorKind, err error, hint string) error {
	if err == nil {
		return nil
	}
	return &exitError{kind: kind, err: err, hint: hint}
}

// ConfigError wraps an error as a configuration error (exit code 1).
// Use for: invalid YAML, missing required fields, bad flag values, invalid paths.
func ConfigError(err error) error {
	return wrapError(ErrorKindConfig, err)
}

// ConfigErrorf creates a formatted configuration error.
func ConfigErrorf(format string, args ...any) error {
	return wrapError(ErrorKindConfig, fmt.Errorf(format, args...))
}

// RuntimeError wraps an error as a runtime error (exit code 2).
// Use for: rendering failures, I/O errors, internal processing errors.
func RuntimeError(err error) error {
	return wrapError(ErrorKindRuntime, err)
}

// RuntimeErrorf creates a formatted runtime error.
func RuntimeErrorf(format string, args ...any) error {
	return wrapError(ErrorKindRuntime, fmt.Errorf(format, args...))
}

// ExternalError wraps an error as an external dependency error (exit code 3).
// Use for: Chrome failures, network errors, third-party tool issues.
func ExternalError(err error) error {
	return wrapError(ErrorKindExternal, err)
}

// ExternalErrorf creates a formatted external error.
func ExternalErrorf(format string, args ...any) error {
	return wrapError(ErrorKindExternal, fmt.Errorf(format, args...))
}

// ExternalErrorWithHint wraps an error as external with a custom hint.
func ExternalErrorWithHint(err error, hint string) error {
	return wrapErrorWithHint(ErrorKindExternal, err, hint)
}

// ExitCodeError carries a subprocess exit code to the top of the CLI without
// printing an additional error message - the subprocess already streamed its
// own output. Returning it (instead of calling os.Exit inside a RunE) lets
// deferred cleanup such as plugin shutdown run before the process exits.
type ExitCodeError struct {
	Code int
}

func (e *ExitCodeError) Error() string {
	return fmt.Sprintf("exit code %d", e.Code)
}

// ExitCodeFromError reports the exit code carried by an ExitCodeError in the
// chain, if any. main() checks it before printing a formatted error.
func ExitCodeFromError(err error) (int, bool) {
	var ee *ExitCodeError
	if errors.As(err, &ee) {
		return ee.Code, true
	}
	return 0, false
}

// errorKind extracts the ErrorKind from an error chain.
func errorKind(err error) ErrorKind {
	var ee *exitError
	if errors.As(err, &ee) {
		return ee.kind
	}
	return ErrorKindUnknown
}

// errorHint extracts a custom hint from the error chain, if present.
func errorHint(err error) string {
	var ee *exitError
	if errors.As(err, &ee) && ee.hint != "" {
		return ee.hint
	}
	return ""
}

// exitCode returns the CLI exit code for a given error kind.
func exitCode(kind ErrorKind) int {
	switch kind {
	case ErrorKindConfig:
		return 1
	case ErrorKindRuntime:
		return 2
	case ErrorKindExternal:
		return 3
	default:
		return 2
	}
}

// prefix returns the error header label for a given kind.
func prefix(kind ErrorKind) string {
	switch kind {
	case ErrorKindConfig:
		return "Configuration Error"
	case ErrorKindRuntime:
		return "Runtime Error"
	case ErrorKindExternal:
		return "External Dependency Error"
	default:
		return "Unexpected Error"
	}
}

// kindColor returns the color scheme for a given error kind.
func kindColor(kind ErrorKind) *color.Color {
	switch kind {
	case ErrorKindConfig:
		return color.New(color.FgYellow, color.Bold)
	case ErrorKindRuntime:
		return color.New(color.FgRed, color.Bold)
	case ErrorKindExternal:
		return color.New(color.FgMagenta, color.Bold)
	default:
		return color.New(color.FgRed, color.Bold)
	}
}

// defaultHint returns the default hint message for a given error kind.
func defaultHint(kind ErrorKind) string {
	switch kind {
	case ErrorKindConfig:
		return "Check your YAML manifests for syntax errors or missing required fields"
	case ErrorKindRuntime:
		return "An error occurred during execution; check the logs for more details"
	case ErrorKindExternal:
		return "Ensure external dependencies (like Chrome headless shell) are properly installed"
	default:
		return ""
	}
}

// FormatError prepares a user-facing error message and exit code based on the wrapped error kind.
// Enhanced formatting is always enabled; colors respect NO_COLOR env and --no-color flag.
func FormatError(ctx context.Context, err error) (msg string, code int) {
	if err == nil {
		return "", 0
	}

	// Use the global style (already initialized by root command)
	style := GetStyle()

	kind := errorKind(err)
	code = exitCode(kind)

	var b strings.Builder

	// Error header with symbol and colored prefix
	errColor := kindColor(kind)

	b.WriteString("\n")
	style.RedBold.Fprint(&b, SymbolError)
	b.WriteString(" ")
	errColor.Fprint(&b, prefix(kind))

	// Check for schema validation error (special formatting)
	var schemaErr *spec.SchemaValidationError
	if errors.As(err, &schemaErr) {
		// Show file and document position in the header
		if schemaErr.File != "" {
			b.WriteString(" in ")
			style.Cyan.Fprint(&b, schemaErr.File)
			if schemaErr.DocPosition > 0 {
				style.Dim.Fprintf(&b, " (document #%d)", schemaErr.DocPosition)
			}
		}
		b.WriteString("\n\n")
		b.WriteString(formatSchemaValidationError(schemaErr))
	} else {
		b.WriteString("\n\n")
		// Regular error message
		message := extractCoreMessage(err)
		b.WriteString("  ")
		b.WriteString(message)
		b.WriteString("\n")
	}

	// Hint section: prefer custom hint from error, fall back to kind default
	h := errorHint(err)
	if h == "" {
		h = defaultHint(kind)
	}
	if h != "" {
		b.WriteString("\n")
		style.Dim.Fprint(&b, "  "+SymbolArrow+" ")
		style.Dim.Fprint(&b, h)
		b.WriteString("\n")
	}

	var oe *overlayError
	if errors.As(err, &oe) {
		if note := oe.Note(); note != "" {
			style.Dim.Fprint(&b, "  "+SymbolArrow+" ")
			style.Dim.Fprint(&b, note)
			b.WriteString("\n")
		}
	}

	// Verbose mode: show error chain
	if logx.DebugEnabled(ctx) {
		if detail := buildErrorChain(err); detail != "" {
			b.WriteString("\n")
			style.Dim.Fprint(&b, "  Error chain:\n")
			b.WriteString(detail)
		}
	}

	b.WriteString("\n")

	return b.String(), code
}

// formatSchemaValidationError formats schema errors with colors and structure.
func formatSchemaValidationError(schemaErr *spec.SchemaValidationError) string {
	var b strings.Builder

	style := GetStyle()

	for i, err := range schemaErr.Errors {
		if i > 0 {
			b.WriteString("\n")
		}

		// Field path with optional line:col
		b.WriteString("  ")
		style.Red.Fprint(&b, SymbolError)
		b.WriteString(" ")
		if err.Field != "" && err.Field != "(root)" {
			style.Cyan.Fprint(&b, err.Field)
		} else {
			style.Dim.Fprint(&b, "(document root)")
		}
		if err.Line > 0 {
			style.Dim.Fprintf(&b, " (line %d, col %d)", err.Line, err.Column)
		}
		b.WriteString("\n")

		// Description
		b.WriteString("    ")
		b.WriteString(err.Description)
		b.WriteString("\n")

		// Value if present and short
		if err.Value != nil {
			valStr := fmt.Sprintf("%v", err.Value)
			if len(valStr) <= 50 && valStr != "" && valStr != "<nil>" {
				b.WriteString("    ")
				style.Dim.Fprint(&b, "got: ")
				style.Yellow.Fprint(&b, valStr)
				b.WriteString("\n")
			}
		}

		if hint := spec.Hint(err); hint != "" {
			b.WriteString("    ")
			style.Dim.Fprint(&b, "hint: ")
			b.WriteString(hint)
			b.WriteString("\n")
		}

		// Source snippet
		if err.Line > 0 && schemaErr.Source != "" {
			snippet := spec.ExtractSourceSnippet(schemaErr.Source, err.Line, 2)
			if snippet != "" {
				b.WriteString("\n")
				// Render snippet with dim line numbers
				for _, line := range strings.Split(strings.TrimRight(snippet, "\n"), "\n") {
					// Each line is formatted as "    N │ content"
					// Dim the line number prefix, keep content normal
					if sep := strings.Index(line, "│"); sep >= 0 {
						style.Dim.Fprint(&b, line[:sep+len("│")])
						b.WriteString(line[sep+len("│"):])
					} else {
						b.WriteString(line)
					}
					b.WriteString("\n")
				}
			}
		}
	}

	return b.String()
}

// extractCoreMessage returns the full error message for display. It used to
// keep only the last two ": "-separated fragments, which dropped the outer
// frames naming the artefact/dataset the user asked for and mis-split
// messages that legitimately contain ": ".
func extractCoreMessage(err error) string {
	if err == nil {
		return "no additional details"
	}
	return strings.TrimSpace(err.Error())
}

func buildErrorChain(err error) string {
	var chain []string
	var visit func(error)
	visit = func(e error) {
		if e == nil {
			return
		}
		if multi, ok := e.(interface{ Unwrap() []error }); ok {
			// A joined error's own message is just its branches concatenated
			// with newlines - render each branch as its own entry instead.
			for _, child := range multi.Unwrap() {
				visit(child)
			}
			return
		}
		msg := strings.TrimSpace(e.Error())
		if msg != "" && !containsAny(chain, msg) {
			chain = append(chain, msg)
		}
		visit(errors.Unwrap(e))
	}
	// Skip the top-level message itself - it is already displayed.
	if _, ok := err.(interface{ Unwrap() []error }); ok {
		visit(err)
	} else {
		visit(errors.Unwrap(err))
	}
	if len(chain) == 0 {
		return ""
	}

	style := GetStyle()

	var b strings.Builder
	for _, msg := range chain {
		b.WriteString("    ")
		style.Dim.Fprint(&b, SymbolBullet)
		b.WriteString(" ")
		style.Dim.Fprint(&b, msg)
		b.WriteString("\n")
	}
	return b.String()
}

func containsAny(slice []string, s string) bool {
	for _, item := range slice {
		if strings.Contains(item, s) || strings.Contains(s, item) {
			return true
		}
	}
	return false
}
