package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
)

// errorLines records the error lines of a log.
type errorLines struct {
	logx.Logger
	lines []string
}

func (l *errorLines) Errorf(format string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}
func (l *errorLines) Channel(string) logx.Logger { return l }

// TestSourceErrors_Once has a DataSource that a component binds and a DataSet
// reads. Each part of a render finds out that it is broken, and it is reported
// once.
func TestSourceErrors_Once(t *testing.T) {
	for _, tt := range []struct{ name, spec string }{
		{"no type", `{"type": ""}`},
		{"missing file", `{"type": "csv", "path": "missing.csv"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, text := range map[string]string{"good.csv": "category,ac1\na,1\n", "doc.md": ":ref[Table:bad]\n\n:ref[Table:good]\n\n:ref[Table:sales]\n"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			docs := []config.Document{
				boundDoc(t, dir, "DataSource", "broken", tt.spec),
				boundDoc(t, dir, "DataSource", "csv", `{"type": "csv", "path": "good.csv"}`),
				boundDoc(t, dir, "DataSet", "set", `{"query": "SELECT * FROM broken", "dependencies": ["broken"]}`),
				boundDoc(t, dir, "Table", "bad", `{"dataset": "$broken"}`),
				boundDoc(t, dir, "Table", "good", `{"dataset": "$csv"}`),
				boundDoc(t, dir, "Table", "sales", `{"dataset": "set"}`),
				boundDoc(t, dir, "LayoutPage", "p", `{"children": [{"kind": "Table", "ref": "bad"}, {"kind": "Table", "ref": "good"}, {"kind": "Table", "ref": "sales"}]}`),
				boundDoc(t, dir, "DocumentArtefact", "doc", `{"sources": ["doc.md"]}`),
			}
			report := config.Artifact{Document: usesDoc("ReportArtefact", "r", `{}`)}
			document := config.DocumentArtefact{Document: docs[len(docs)-1]}
			document.Spec.Sources = []string{"doc.md"}
			once := func(lines []string) {
				t.Helper()
				n := 0
				for _, line := range lines {
					if strings.HasPrefix(line, "broken (") {
						n++
					}
				}
				if n != 1 {
					t.Errorf("the log names the DataSource %d times: %q", n, lines)
				}
			}

			b := &Builder{Workdir: dir, EngineVersion: "v1.0.0", ContinueOnQueryError: true}
			res, err := b.RenderArtefactHTML(context.Background(), docs, report)
			if err != nil {
				t.Fatal(err)
			}
			log := &errorLines{Logger: logx.Nop()}
			LogDiagnostics(log, res.Diagnostics)
			once(log.lines)

			log = &errorLines{Logger: logx.Nop()}
			if _, err := b.RenderDocumentHTML(logx.WithLogger(context.Background(), log), docs, document, DocumentArtefactRenderOptions{}); err != nil {
				t.Fatal(err)
			}
			once(log.lines)

			b.ContinueOnQueryError = false
			_, err = b.RenderArtefactHTML(context.Background(), append(docs[:2:2], docs[3], docs[4], boundDoc(t, dir, "LayoutPage", "p", `{"children": [{"kind": "Table", "ref": "bad"}, {"kind": "Table", "ref": "good"}]}`)), report)
			if err == nil || strings.Count(err.Error(), `DataSource "broken"`) != 1 {
				t.Errorf("error = %v, want one of the DataSource", err)
			}
		})
	}
}
