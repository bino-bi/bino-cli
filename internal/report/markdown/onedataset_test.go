package markdown

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yuin/goldmark"

	"bino.bi/bino/internal/report/config"
)

// A :ref that cannot be rendered becomes an empty placeholder. A chart on
// several datasets must fail the build instead of vanishing.
func TestRenderRef_SeveralDatasetsFail(t *testing.T) {
	docs := []config.Document{{Kind: "Table", Name: "t", Raw: json.RawMessage(`{"kind":"Table","metadata":{"name":"t"},"spec":{"dataset":["a","b"]}}`)}}
	md := goldmark.New(goldmark.WithExtensions(NewRefExtensionWithContext(NewRenderContext(docs, nil, nil, "v1.0.0"))))
	var buf bytes.Buffer
	err := md.Convert([]byte(":ref[Table:t]"), &buf)
	if err == nil || !strings.Contains(err.Error(), `Table "t": dataset lists 2 datasets (a, b)`) {
		t.Errorf("error = %v, html = %s", err, buf.String())
	}
}
