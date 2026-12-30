package lint

import (
	"context"
	"encoding/json"
	"fmt"

	"bino.bi/bino/internal/report/config"
)

// minTextContrast is what WCAG 2.2 asks for normal text (level AA).
const minTextContrast = 4.5

// liveShellContrast warns when the text of the menu and the filters is hard to
// read on their background.
var liveShellContrast = Rule{
	ID:          "live-shell-contrast",
	Name:        "Live Shell Contrast",
	Description: "In 'shell.theme' of a LiveReportArtefact, 'text' on 'background' needs a contrast of at least 4.5:1.",
	Check: func(_ context.Context, docs []Document) []Finding {
		var findings []Finding
		for _, doc := range docs {
			if doc.Kind != "LiveReportArtefact" {
				continue
			}
			var payload struct {
				Spec config.LiveReportArtefactSpec `json:"spec"`
			}
			if err := json.Unmarshal(doc.Raw, &payload); err != nil {
				continue // Schema validation reports malformed documents.
			}
			theme := payload.Spec.Shell.Theme.WithDefaults()
			contrast := config.ContrastRatio(theme.Text, theme.Background)
			if contrast >= minTextContrast {
				continue
			}
			findings = append(findings, Finding{
				RuleID: "live-shell-contrast",
				Message: fmt.Sprintf("text %s on background %s has a contrast of %.1f:1, the menu and the filters are hard to read; use colors with at least 4.5:1",
					theme.Text, theme.Background, min(contrast, 4.4)), // not 4.5 for 4.48
				File:   doc.File,
				DocIdx: doc.Position,
				Path:   "spec.shell.theme",
			})
		}
		return findings
	},
}
