package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/schema"
)

// fakeBackend is a canned Backend for handler tests - no daemon, no DuckDB.
type fakeBackend struct {
	schema  json.RawMessage
	index   []IndexDoc
	columns map[string][]string
	diags   []Diag
}

func (f *fakeBackend) Start(context.Context) error { return nil }
func (f *fakeBackend) Close() error                { return nil }
func (f *fakeBackend) OnProjectChange(func())      {}
func (f *fakeBackend) Index(context.Context) ([]IndexDoc, error) {
	return f.index, nil
}
func (f *fakeBackend) MergedSchema(context.Context) (json.RawMessage, error) { return f.schema, nil }
func (f *fakeBackend) Columns(_ context.Context, name string) ([]string, error) {
	return f.columns[name], nil
}
func (f *fakeBackend) Sample(_ context.Context, name string, _ int) (DatasetSample, error) {
	return DatasetSample{Columns: f.columns[name]}, nil
}
func (f *fakeBackend) GraphDeps(context.Context, string, string, string, int) (GraphResult, error) {
	return GraphResult{}, nil
}
func (f *fakeBackend) ValidateDraft(context.Context, []byte) ([]Diag, error) { return f.diags, nil }
func (f *fakeBackend) ValidateProject(context.Context, bool) (bool, []Diag, error) {
	return len(f.diags) == 0, f.diags, nil
}

const testSchema = `{
  "properties": {"kind": {"enum": ["Table", "ChartTime", "DataSet"]}},
  "allOf": [
    {"if": {"properties": {"kind": {"const": "Table"}}},
     "then": {"properties": {"spec": {"properties": {
        "title": {"description": "The table title."},
        "type": {"enum": ["list", "sum"]},
        "dataset": {}, "scenarios": {}, "variances": {}
     }}}}}
  ]
}`

func newTestServer() *Server {
	be := &fakeBackend{
		schema: json.RawMessage(testSchema),
		index: []IndexDoc{
			{Kind: "DataSet", Name: "sales", File: "data.yaml", Position: 1},
			{Kind: "DataSource", Name: "sales_src", File: "data.yaml", Position: 2},
		},
		columns: map[string][]string{
			"sales":     {"ac1", "pp1", "category"},
			"sales_src": {"region", "amount", "period"},
		},
	}
	log := logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test")
	return NewServer(be, log, true, "/proj")
}

func openDoc(t *testing.T, s *Server, text string) uri.URI {
	t.Helper()
	u := uri.File("/proj/report.yaml")
	s.docs.Set(u, text, 1)
	return u
}

func completionLabels(t *testing.T, res protocol.CompletionResult) []string {
	t.Helper()
	var items []protocol.CompletionItem
	switch v := res.(type) {
	case protocol.CompletionItemSlice:
		items = v
	case *protocol.CompletionList:
		items = v.Items
	case nil:
		return nil
	default:
		t.Fatalf("unexpected completion result type %T", res)
	}
	labels := make([]string, len(items))
	for i, it := range items {
		labels[i] = it.Label
	}
	return labels
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

const tableDoc = `kind: Table
metadata:
  name: rev_table
spec:
  dataset: sales
  scenarios:
    - ac1
  variances:
    - dac1_pp1_pos
  title: Revenue
`

// refSchema mirrors the real schema shape: a kind's spec is a $ref to a $defs
// entry that composes a base via allOf, with enums on leaf fields.
const refSchema = `{
  "properties": {"kind": {"enum": ["Table"]}},
  "$defs": {
    "tableBase": {"properties": {"title": {"description": "The title."}}},
    "tableSpec": {"allOf": [
      {"$ref": "#/$defs/tableBase"},
      {"properties": {"orderDirection": {"enum": ["asc", "desc"]}}}
    ]}
  },
  "allOf": [
    {"if": {"properties": {"kind": {"const": "Table"}}},
     "then": {"properties": {"spec": {"$ref": "#/$defs/tableSpec"}}}}
  ]
}`

func TestCompletion_SchemaRefAndAllOf(t *testing.T) {
	be := &fakeBackend{schema: json.RawMessage(refSchema)}
	log := logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test")
	s := NewServer(be, log, true, "/proj")
	doc := "kind: Table\nmetadata:\n  name: t\nspec:\n  orderDirection: desc\n"
	u := openDoc(t, s, doc)
	// enum value completion at end of "  orderDirection: desc"
	res, _ := s.Completion(context.Background(), completionParams(u, 4, 22))
	labels := completionLabels(t, res)
	if !contains(labels, "asc") || !contains(labels, "desc") {
		t.Errorf("orderDirection enum (via $ref+allOf) should offer asc/desc, got %v", labels)
	}
	// field-name completion under spec should surface allOf-composed fields
	doc2 := "kind: Table\nmetadata:\n  name: t\nspec:\n  \n"
	u2 := openDoc(t, s, doc2)
	res2, _ := s.Completion(context.Background(), completionParams(u2, 4, 2))
	labels2 := completionLabels(t, res2)
	if !contains(labels2, "title") || !contains(labels2, "orderDirection") {
		t.Errorf("field completion should surface $ref+allOf fields title/orderDirection, got %v", labels2)
	}
}

// The bundled schema has the fields of a Live Artefact at any depth.
func TestCompletion_LiveReportArtefact(t *testing.T) {
	be := &fakeBackend{schema: schema.DocumentSchemaBytes()}
	s := NewServer(be, logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test"), true, "/proj")
	const head = "kind: LiveReportArtefact\nmetadata:\n  name: app\nspec:\n"
	for _, tt := range []struct {
		text string // the cursor is at its end
		want []string
	}{
		{"  ", []string{"shell", "routes"}},
		{"  shell:\n    ", []string{"layout", "view", "viewSwitch", "theme", "header", "footer"}},
		{"  shell:\n    layout: ", []string{"sidebar", "topbar", "stage"}},
		{"  shell:\n    view: ", []string{"fluent", "paged"}},
		{"  shell:\n    theme:\n      ", []string{"accent", "background", "text", "canvas"}},
		{"  routes:\n    /:\n      ", []string{"group", "title", "queryParams"}},
		{"  routes:\n    /:\n      queryParams:\n        - name: A\n          ", []string{"multiple", "label", "default"}},
	} {
		doc := head + tt.text
		at := strings.LastIndex(doc, "\n")
		res, _ := s.Completion(context.Background(), completionParams(openDoc(t, s, doc+"\n"), uint32(strings.Count(doc, "\n")), uint32(len(doc)-at-1)))
		labels := completionLabels(t, res)
		for _, want := range tt.want {
			if !contains(labels, want) {
				t.Errorf("after %q: no %q in %v", tt.text, want, labels)
			}
		}
	}
}

func TestCompletion_Kind(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, tableDoc)
	res, _ := s.Completion(context.Background(), completionParams(u, 0, 6)) // on "Table"
	labels := completionLabels(t, res)
	for _, want := range []string{"Table", "ChartTime", "DataSet"} {
		if !contains(labels, want) {
			t.Errorf("kind completion missing %q (got %v)", want, labels)
		}
	}
}

func TestCompletion_ScenarioFiltersToColumns(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, tableDoc)
	// Line 7 (0-based 6) is "    - ac1" under scenarios.
	res, _ := s.Completion(context.Background(), completionParams(u, 6, 7))
	labels := completionLabels(t, res)
	if !contains(labels, "ac1") || !contains(labels, "pp1") {
		t.Errorf("scenario completion should include ac1/pp1 (got %v)", labels)
	}
	if contains(labels, "fc1") {
		t.Errorf("scenario completion should be filtered to the dataset's columns; fc1 leaked (got %v)", labels)
	}
	if !contains(labels, "auto") {
		t.Errorf("scenario completion should include 'auto' (got %v)", labels)
	}
}

func TestCompletion_DatasetRef(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, tableDoc)
	res, _ := s.Completion(context.Background(), completionParams(u, 4, 12)) // on "sales"
	labels := completionLabels(t, res)
	if !contains(labels, "sales") {
		t.Errorf("dataset completion should include the DataSet 'sales' (got %v)", labels)
	}
	if contains(labels, "sales_src") {
		t.Errorf("dataset completion should be filtered to DataSet kind; sales_src leaked (got %v)", labels)
	}
}

func TestCompletion_SpecFields(t *testing.T) {
	s := newTestServer()
	// A blank line under spec invites a new field.
	doc := "kind: Table\nmetadata:\n  name: t\nspec:\n  dataset: sales\n  \n"
	u := openDoc(t, s, doc)
	res, _ := s.Completion(context.Background(), completionParams(u, 5, 2))
	labels := completionLabels(t, res)
	if !contains(labels, "title") || !contains(labels, "scenarios") {
		t.Errorf("field completion should surface spec fields title/scenarios (got %v)", labels)
	}
}

func TestCompletion_InQueryColumns(t *testing.T) {
	s := newTestServer()
	doc := "kind: DataSet\nmetadata:\n  name: ds\nspec:\n  source: sales_src\n  query: |\n    SELECT \n"
	u := openDoc(t, s, doc)
	// Cursor inside the query block scalar, after "SELECT ".
	res, _ := s.Completion(context.Background(), completionParams(u, 6, 11))
	labels := completionLabels(t, res)
	for _, want := range []string{"region", "amount", "period"} {
		if !contains(labels, want) {
			t.Errorf("in-query completion should offer source column %q (got %v)", want, labels)
		}
	}
}

func TestHover_Scenario(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, tableDoc)
	h, _ := s.Hover(context.Background(), hoverParams(u, 6, 7))
	if h == nil {
		t.Fatal("expected hover for scenario token")
	}
	mc, ok := h.Contents.(*protocol.MarkupContent)
	if !ok || !strings.Contains(mc.Value, "Actual") {
		t.Errorf("scenario hover should explain ac1 as Actual (got %+v)", h.Contents)
	}
}

func TestHover_FieldDescription(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, tableDoc)
	// "title:" value on the last content line.
	h, _ := s.Hover(context.Background(), hoverParams(u, 9, 10))
	if h == nil {
		t.Fatal("expected hover for the title field")
	}
	mc, ok := h.Contents.(*protocol.MarkupContent)
	if !ok || !strings.Contains(mc.Value, "table title") {
		t.Errorf("field hover should carry the schema description (got %q)", mc.Value)
	}
}

// capturingClient records every PublishDiagnostics call so tests can inspect
// what was actually sent to the editor.
type capturingClient struct {
	protocol.UnimplementedClient
	mu    sync.Mutex
	calls []*protocol.PublishDiagnosticsParams
}

func (c *capturingClient) PublishDiagnostics(_ context.Context, p *protocol.PublishDiagnosticsParams) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, p)
	return nil
}

func (c *capturingClient) last() *protocol.PublishDiagnosticsParams {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls[len(c.calls)-1]
}

func (c *capturingClient) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.calls)
}

// TestRefreshProjectDiagnostics_MergesWithDraftAndClearsWhenClean guards the
// live-diagnostics gap: ValidateProject (lint/env-var/engine-compat, whole
// project on disk) must actually reach the editor, and must not be clobbered
// by - nor clobber - the per-keystroke ValidateDraft publishes, since
// PublishDiagnostics fully replaces a document's diagnostic set per call.
func TestRefreshProjectDiagnostics_MergesWithDraftAndClearsWhenClean(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "report.yaml")
	if err := os.WriteFile(file, []byte(tableDoc), 0o644); err != nil {
		t.Fatal(err)
	}

	be := &fakeBackend{diags: []Diag{
		{File: file, Line: 1, Column: 1, Severity: "warning", Message: "lint: something", Code: "lint-rule"},
	}}
	log := logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test")
	s := NewServer(be, log, true, dir)
	s.ctx = context.Background()
	client := &capturingClient{}
	s.client = client

	s.refreshProjectDiagnostics()
	if len(client.calls) != 1 {
		t.Fatalf("expected 1 publish call from refreshProjectDiagnostics, got %d", len(client.calls))
	}
	if got := len(client.last().Diagnostics); got != 1 {
		t.Fatalf("expected 1 project diagnostic published, got %d", got)
	}

	// A subsequent draft (per-keystroke) publish for the same file must merge
	// with, not replace, the cached project diagnostic.
	u := uri.File(file)
	s.publishDraft(u, 2, []protocol.Diagnostic{{Message: protocol.String("schema error")}})
	if got := len(client.last().Diagnostics); got != 2 {
		t.Fatalf("draft publish should merge with cached project diagnostics, got %d: %+v", got, client.last().Diagnostics)
	}

	// A follow-up project refresh that finds the file clean must clear the
	// stale project diagnostic while preserving the still-current draft one.
	be.diags = nil
	s.refreshProjectDiagnostics()
	if got := len(client.last().Diagnostics); got != 1 {
		t.Fatalf("clean project revalidation should clear the stale lint diagnostic, got %d: %+v", got, client.last().Diagnostics)
	}
}

// newRealSchemaServer builds a server over the SHIPPED document schema, so the
// end-to-end completion cases exercise the real composition shapes.
func newRealSchemaServer(t *testing.T) *Server {
	t.Helper()
	raw, err := os.ReadFile("../schema/jsonschema/document.schema.json")
	if err != nil {
		t.Fatalf("read real schema: %v", err)
	}
	be := &fakeBackend{
		schema: json.RawMessage(raw),
		index:  []IndexDoc{{Kind: "Table", Name: "rev_table", File: "components.yaml", Position: 1}},
	}
	log := logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test")
	return NewServer(be, log, true, "/proj")
}

const pageDoc = `kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: Table
      ref: rev_table
`

// TestCompletion_NestedChildKind is the screenshot bug end to end: `kind:`
// inside a layout's children must offer the child-kind enum, not nothing.
func TestCompletion_NestedChildKind(t *testing.T) {
	s := newRealSchemaServer(t)
	u := openDoc(t, s, pageDoc)
	res, err := s.Completion(context.Background(), completionParams(u, 5, 12)) // on "Table"
	if err != nil {
		t.Fatal(err)
	}
	labels := completionLabels(t, res)
	for _, want := range []string{"Table", "Text", "ChartTime", "Tree"} {
		if !contains(labels, want) {
			t.Errorf("nested kind completion missing %q (got %v)", want, labels)
		}
	}
}

// TestCompletion_NestedChildKindEmpty: the same position with nothing typed
// yet (`- kind: `) - the exact "No suggestions." state.
func TestCompletion_NestedChildKindEmpty(t *testing.T) {
	s := newRealSchemaServer(t)
	doc := "kind: LayoutPage\nmetadata:\n  name: page\nspec:\n  children:\n    - kind: \n"
	u := openDoc(t, s, doc)
	res, err := s.Completion(context.Background(), completionParams(u, 5, 12))
	if err != nil {
		t.Fatal(err)
	}
	labels := completionLabels(t, res)
	if !contains(labels, "Table") || !contains(labels, "Text") {
		t.Fatalf("empty nested kind completion should offer the child enum (got %v)", labels)
	}
}

// A period is a text or a map. After "period: " only a text is valid, and on a
// line of its own only a key is offered. The text replaces all typed words.
func TestCompletion_Period(t *testing.T) {
	words, keys := "latest month,latest 3 months,latest quarter,latest year,ytd", "from,to,ytd"
	for typed, want := range map[string]string{
		"  period: |":                 words,
		"  period:|":                  words,
		"  period: latest m|":         words,
		"  period: \"l|\"":            words,
		"  period: [2025, |]":         words,
		"  period:\n    - |":          words + "," + keys,
		"  period: [2025, l|]":        words + "," + keys,
		"  periods:\n    A: |":        words,
		"  period:\n    |":            keys,
		"  period: { f| }":            keys,
		"  periods:\n    A:\n      |": keys,
	} {
		s := newRealSchemaServer(t)
		before, after, _ := strings.Cut("kind: DataSet\nmetadata:\n  name: ds\nspec:\n"+typed, "|")
		u := openDoc(t, s, before+after+"\n")
		line := strings.Count(before, "\n")
		start := strings.LastIndex(before, "\n") + 1
		res, err := s.Completion(context.Background(), completionParams(u, uint32(line), uint32(len(before)-start)))
		if got := strings.Join(completionLabels(t, res), ","); err != nil || got != want {
			t.Errorf("%q: %s, error %v, want %s", typed, got, err, want)
		}
		if typed != "  period: latest m|" {
			continue
		}
		edit, _ := res.(protocol.CompletionItemSlice)[0].TextEdit.(*protocol.TextEdit)
		if edit == nil || edit.NewText != "latest month" || edit.Range.Start.Character != 10 || edit.Range.End.Character != 18 {
			t.Errorf("edit %+v", edit)
		}
	}
}

// TestCompletion_ChildKeys: key completion inside a layout child offers the
// child's own keys (ref/params/...), not the component's spec fields, and
// filters keys already present.
func TestCompletion_ChildKeys(t *testing.T) {
	s := newRealSchemaServer(t)
	doc := "kind: LayoutPage\nmetadata:\n  name: page\nspec:\n  children:\n    - kind: Table\n      \n"
	u := openDoc(t, s, doc)
	res, err := s.Completion(context.Background(), completionParams(u, 6, 6))
	if err != nil {
		t.Fatal(err)
	}
	labels := completionLabels(t, res)
	for _, want := range []string{"ref", "optional", "params", "spec"} {
		if !contains(labels, want) {
			t.Errorf("child key completion missing %q (got %v)", want, labels)
		}
	}
	if contains(labels, "dataset") {
		t.Errorf("component spec fields leaked into the child key position (got %v)", labels)
	}
	if contains(labels, "kind") {
		t.Errorf("already-present key 'kind' re-offered (got %v)", labels)
	}
}

// shift fills only the previous-period slots, so the other slots do not offer it.
func TestCompletion_DeriveKeys(t *testing.T) {
	s := newRealSchemaServer(t)
	head := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: sales\nspec:\n  query: SELECT 1\n  derive:\n"
	for _, tt := range []struct {
		below     string
		line, col uint32
		has, lack []string
	}{
		{"    \n", 7, 4, []string{"ac1", "ac2", "pp2", "fc4", "pl1"}, []string{"from", "dc1"}},
		{"    ac2:\n      \n", 8, 6, []string{"from", "cumulate", "rolling", "grain"}, []string{"shift"}},
		{"    pp2:\n      \n", 8, 6, []string{"from", "shift", "cumulate", "rolling", "grain"}, nil},
	} {
		u := openDoc(t, s, head+tt.below)
		res, err := s.Completion(context.Background(), completionParams(u, tt.line, tt.col))
		if err != nil {
			t.Fatal(err)
		}
		labels := completionLabels(t, res)
		for _, want := range tt.has {
			if !contains(labels, want) {
				t.Errorf("%q: no %q in %v", tt.below, want, labels)
			}
		}
		for _, no := range tt.lack {
			if contains(labels, no) {
				t.Errorf("%q: %q in %v", tt.below, no, labels)
			}
		}
	}
}

// The editor offers the targets of a mapping and the keys of each, and none for
// the columns of a where.
func TestCompletion_MappingKeys(t *testing.T) {
	s := newRealSchemaServer(t)
	head := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: sales\nspec:\n  source: sales_csv\n"
	for _, tt := range []struct {
		below     string
		line, col uint32
		has, lack []string
	}{
		{"  \n", 6, 2, []string{"mapping", "where", "derive"}, nil},
		{"  mapping:\n    \n", 7, 4, []string{"ac1", "pl1", "category", "rowGroupIndex", "date", "operation"}, []string{"column", "source"}},
		{"  mapping:\n    ac1:\n      \n", 8, 6, []string{"column", "where", "count", "negate"}, []string{"order", "format"}},
		{"  mapping:\n    category:\n      \n", 8, 6, []string{"column", "value", "order"}, []string{"count", "negate"}},
		{"  mapping:\n    date:\n      \n", 8, 6, []string{"column", "format", "year", "grain"}, []string{"order"}},
		{"  mapping:\n    ac1:\n      column: N\n      where:\n        \n", 10, 8, nil, []string{"column", "ac1", "from", "source"}},
	} {
		u := openDoc(t, s, head+tt.below)
		res, err := s.Completion(context.Background(), completionParams(u, tt.line, tt.col))
		if err != nil {
			t.Fatal(err)
		}
		labels := completionLabels(t, res)
		for _, want := range tt.has {
			if !contains(labels, want) {
				t.Errorf("%q: no %q in %v", tt.below, want, labels)
			}
		}
		for _, no := range tt.lack {
			if contains(labels, no) {
				t.Errorf("%q: %q in %v", tt.below, no, labels)
			}
		}
	}
}

// The editor offers the columns of the source where a mapping names one: on the
// right side and as a key of a condition. It offers none for a value of the data.
func TestCompletion_MappingColumns(t *testing.T) {
	s := newRealSchemaServer(t)
	s.backend.(*fakeBackend).columns = map[string][]string{
		"sales_csv": {"Region", "Umsatz netto", "Jahr", "2024", "on"}, "other_csv": {"Fremd"},
	}
	const named = "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: sales\nspec:\n  source: sales_csv\n  dependencies: [other_csv]\n"
	const inline = "apiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata:\n  name: t\nspec:\n  dataset:\n    source: $sales_csv\n"
	for _, head := range []string{named, inline} {
		for _, tt := range []struct {
			below     string // the cursor is at the |
			has, lack []string
		}{
			{"mapping:\n  category: |\n", []string{"Region", "Umsatz netto"}, []string{"Fremd", "column"}},
			{"mapping:\n  category: Reg|\n", []string{"Region"}, nil},
			{"mapping:\n  ac1:\n    column: |\n", []string{"Region"}, nil},
			{"mapping:\n  ac1: { column: U| }\n", []string{"Umsatz netto"}, nil},
			{"mapping:\n  date: { column: Monat, year: | }\n", []string{"Jahr"}, nil},
			{"mapping:\n  ac1:\n    column: Umsatz\n    where:\n      |\n", []string{"Region", "Jahr"}, []string{"column", "from"}},
			{"mapping:\n  ac1:\n    column: Umsatz\n    where:\n      Region: Nord\n      |\n", []string{"Jahr"}, []string{"Region"}},
			{"mapping:\n  ac1:\n    column: Umsatz\n    negate:\n      Re|\n", []string{"Region"}, nil},
			{"mapping:\n  ac1: Umsatz\nwhere:\n  |\n", []string{"Region"}, nil},
			{"mapping:\n  ac1: Umsatz\nwhere:\n  Region: |\n", nil, []string{"Region"}},
			{"mapping:\n  ac1: Umsatz\nwhere:\n  Region: [|]\n", nil, []string{"Region"}},
			{"mapping:\n  category: { value: | }\n", nil, []string{"Region"}},
			{"mapping:\n  date: { column: Monat, grain: | }\n", []string{"month"}, []string{"Region"}},
			{"mapping:\n  |\n", []string{"ac1"}, []string{"Region"}},
		} {
			indent := "  "
			if head == inline {
				indent = "    "
			}
			text := head + indent + strings.ReplaceAll(strings.TrimSpace(tt.below), "\n", "\n"+indent) + "\n"
			before, after, _ := strings.Cut(text, "|")
			line := uint32(strings.Count(before, "\n"))
			col := uint32(len(before) - strings.LastIndex(before, "\n") - 1)
			res, err := s.Completion(t.Context(), completionParams(openDoc(t, s, before+after), line, col))
			if err != nil {
				t.Fatal(err)
			}
			labels := completionLabels(t, res)
			for _, want := range tt.has {
				if !contains(labels, want) {
					t.Errorf("%q: no %q in %v", text, want, labels)
				}
			}
			for _, no := range tt.lack {
				if contains(labels, no) {
					t.Errorf("%q: %q in %v", text, no, labels)
				}
			}
		}
	}
}

// A column that YAML would read as a number or a boolean is put in quotes, and
// the whole name that is typed is replaced.
func TestCompletion_MappingColumnText(t *testing.T) {
	s := newRealSchemaServer(t)
	s.backend.(*fakeBackend).columns = map[string][]string{"sales_csv": {"Umsatz netto", "2024", "a: b"}}
	head := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: sales\nspec:\n  source: sales_csv\n  mapping:\n"
	for _, tt := range []struct{ line, label, want string }{
		{"    ac1: Umsatz n|", "Umsatz netto", "    ac1: Umsatz netto"},
		{"    ac1: 2|", "2024", `    ac1: "2024"`},
		{`    ac1: "2|"`, "2024", `    ac1: "2024"`},
		{"    ac1: a|", "a: b", "    ac1: 'a: b'"},
		{"    ac1: |", "2024", `    ac1: "2024"`},
		{"    ac1:|", "2024", `    ac1: "2024"`},
		{"    ac1: { column: N, where: { | } }", "2024", `    ac1: { column: N, where: { "2024":  } }`},
	} {
		before, after, _ := strings.Cut(tt.line, "|")
		res, err := s.Completion(t.Context(), completionParams(openDoc(t, s, head+before+after+"\n"), 7, uint32(len(before))))
		if err != nil {
			t.Fatal(err)
		}
		var items []protocol.CompletionItem
		switch res := res.(type) {
		case protocol.CompletionItemSlice:
			items = res
		case *protocol.CompletionList:
			items = res.Items
		}
		i := slices.IndexFunc(items, func(item protocol.CompletionItem) bool { return item.Label == tt.label })
		if i < 0 {
			t.Errorf("%s: no %s in %v", tt.line, tt.label, items)
			continue
		}
		got := before + after
		if edit, ok := items[i].TextEdit.(*protocol.TextEdit); ok {
			got = got[:edit.Range.Start.Character] + edit.NewText + got[edit.Range.End.Character:]
		} else if text, ok := items[i].InsertText.Get(); ok {
			got = before + text + after
		}
		if got != tt.want {
			t.Errorf("%s gives %s, want %s", tt.line, got, tt.want)
		}
	}
}

// TestCompletion_RootAndMetadataKeys: key completion is depth-aware - the
// document root offers apiVersion/metadata/spec, and metadata offers its own
// fields, never the component's spec fields.
func TestCompletion_RootAndMetadataKeys(t *testing.T) {
	s := newRealSchemaServer(t)

	u := openDoc(t, s, "kind: Table\n\n")
	res, err := s.Completion(context.Background(), completionParams(u, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	labels := completionLabels(t, res)
	for _, want := range []string{"apiVersion", "metadata", "spec"} {
		if !contains(labels, want) {
			t.Errorf("root key completion missing %q (got %v)", want, labels)
		}
	}
	if contains(labels, "dataset") {
		t.Errorf("spec fields leaked into the root key position (got %v)", labels)
	}
	if contains(labels, "kind") {
		t.Errorf("already-present root key 'kind' re-offered (got %v)", labels)
	}

	u2 := openDoc(t, s, "kind: Table\nmetadata:\n  \nspec:\n  dataset: sales\n")
	res2, err := s.Completion(context.Background(), completionParams(u2, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	labels2 := completionLabels(t, res2)
	if !contains(labels2, "name") {
		t.Errorf("metadata key completion missing name (got %v)", labels2)
	}
	if contains(labels2, "dataset") {
		t.Errorf("spec fields leaked into the metadata key position (got %v)", labels2)
	}
}

// TestCompletion_RequiredFirstWithDetail: required fields sort first and carry
// a type/required/default detail.
func TestCompletion_RequiredFirstWithDetail(t *testing.T) {
	s := newRealSchemaServer(t)
	u := openDoc(t, s, "kind: Table\nmetadata:\n  name: t\nspec:\n  \n")
	res, err := s.Completion(context.Background(), completionParams(u, 4, 2))
	if err != nil {
		t.Fatal(err)
	}
	var items []protocol.CompletionItem
	switch v := res.(type) {
	case protocol.CompletionItemSlice:
		items = v
	case *protocol.CompletionList:
		items = v.Items
	}
	var checked bool
	for _, it := range items {
		if it.Label != "dataset" {
			continue
		}
		if st, ok := it.SortText.Get(); !ok || !strings.HasPrefix(st, "0_") {
			t.Errorf("required field dataset must sort first, SortText=%q", st)
		}
		if d, ok := it.Detail.Get(); !ok || !strings.Contains(d, "required") {
			t.Errorf("required field dataset must say so in its detail, Detail=%q", d)
		}
		checked = true
	}
	if !checked {
		t.Fatalf("dataset item not found in spec key completion")
	}
}

// TestHover_NestedChildKindAndKey: hover works at depth - a child `kind:`
// value explains the component slot, a spec key shows its schema metadata.
func TestHover_NestedChildKindAndKey(t *testing.T) {
	s := newRealSchemaServer(t)
	u := openDoc(t, s, pageDoc)
	h, err := s.Hover(context.Background(), hoverParams(u, 5, 12))
	if err != nil {
		t.Fatal(err)
	}
	if h == nil {
		t.Fatal("expected hover for the child kind value")
	}
	mc, ok := h.Contents.(*protocol.MarkupContent)
	if !ok || mc.Value == "" {
		t.Fatalf("child kind hover should carry the schema description, got %+v", h.Contents)
	}

	u2 := openDoc(t, s, "kind: Table\nmetadata:\n  name: t\nspec:\n  grouped: true\n")
	h2, err := s.Hover(context.Background(), hoverParams(u2, 4, 3)) // on the `grouped` key
	if err != nil {
		t.Fatal(err)
	}
	if h2 == nil {
		t.Fatal("expected hover for the grouped key")
	}
	mc2, ok := h2.Contents.(*protocol.MarkupContent)
	if !ok || !strings.Contains(mc2.Value, "grouped") {
		t.Fatalf("key hover should name the field, got %+v", h2.Contents)
	}
}

// TestCompletion_EmptyBufferOffersRootKeys: a brand-new file must offer the
// manifest skeleton instead of "No suggestions.".
func TestCompletion_EmptyBufferOffersRootKeys(t *testing.T) {
	s := newRealSchemaServer(t)
	u := openDoc(t, s, "")
	res, err := s.Completion(context.Background(), completionParams(u, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	labels := completionLabels(t, res)
	for _, want := range []string{"apiVersion", "kind", "metadata", "spec"} {
		if !contains(labels, want) {
			t.Errorf("empty-buffer completion missing %q (got %v)", want, labels)
		}
	}
}

// TestCompletion_PartialKey: a key typed without its colon yet must offer the
// keys of the mapping it is indented into.
func TestCompletion_PartialKey(t *testing.T) {
	s := newRealSchemaServer(t)
	for _, tt := range []struct {
		name       string
		doc        string
		line, char uint32
		want, not  string
	}{
		{"after a scalar sibling", "kind: Table\nmetadata:\n  name: t\nspec:\n  dataset: sales\n  or\n", 5, 4, "order", "dataset"},
		{"first key under spec", "kind: Table\nmetadata:\n  name: t\nspec:\n  da\n", 4, 4, "dataset", "apiVersion"},
		{"after a nested map", "kind: Table\nmetadata:\n  name: t\n  labels:\n    a: b\n  de\n", 5, 4, "description", "apiVersion"},
		{"after a nested sequence", "kind: Table\nmetadata:\n  name: t\nspec:\n  scenarios:\n    - ac1\n  or\n", 6, 4, "order", "apiVersion"},
		{"root after a nested map", "kind: Table\nmetadata:\n  name: t\nsp\n", 3, 2, "spec", "description"},
		{"after a block scalar", "kind: Text\nmetadata:\n  name: t\n  description: |\n    Long text.\n  la\n", 5, 4, "labels", "apiVersion"},
		{"cursor mid-token", "kind: Table\nmetadata:\n  name: t\nspec:\n  da\n", 4, 3, "dataset", "apiVersion"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u := openDoc(t, s, tt.doc)
			res, err := s.Completion(context.Background(), completionParams(u, tt.line, tt.char))
			if err != nil {
				t.Fatal(err)
			}
			labels := completionLabels(t, res)
			if !contains(labels, tt.want) || contains(labels, tt.not) {
				t.Errorf("want %q and no %q (got %v)", tt.want, tt.not, labels)
			}
		})
	}
}

func TestResolvePartialKey_BlockScalarLineKeepsValueContext(t *testing.T) {
	doc := "kind: DataSet\nmetadata:\n  name: d\nspec:\n  query: |\n    SELECT\n"
	if pc, ok := resolvePartialKey(doc, 6, 11); ok {
		t.Errorf("a word inside a block scalar resolved as a key position: %+v", pc)
	}
}

// TestCompletion_SurvivesBrokenSiblingDoc: a syntax error in document 1 must
// not darken completion in document 2 of the same file.
func TestCompletion_SurvivesBrokenSiblingDoc(t *testing.T) {
	s := newTestServer()
	doc := "kind: Table\nspec: [\n---\nkind: Table\nmetadata:\n  name: t\nspec:\n  dataset: sales\n"
	u := openDoc(t, s, doc)
	res, err := s.Completion(context.Background(), completionParams(u, 7, 11)) // on "sales"
	if err != nil {
		t.Fatal(err)
	}
	labels := completionLabels(t, res)
	if !contains(labels, "sales") {
		t.Fatalf("completion in the healthy document must survive a broken sibling (got %v)", labels)
	}
}

// snippetInitParams builds InitializeParams declaring snippet support.
func snippetInitParams() *protocol.InitializeParams {
	sup := true
	p := &protocol.InitializeParams{}
	p.Capabilities = protocol.ClientCapabilities{
		TextDocument: &protocol.TextDocumentClientCapabilities{
			Completion: &protocol.CompletionClientCapabilities{
				CompletionItem: &protocol.ClientCompletionItemOptions{SnippetSupport: &sup},
			},
		},
	}
	return p
}

// TestCompletion_DocumentScaffolds: a fresh document offers full-manifest
// snippets; the body shape follows the client's snippet capability.
func TestCompletion_DocumentScaffolds(t *testing.T) {
	findScaffold := func(t *testing.T, res protocol.CompletionResult, label string) protocol.CompletionItem {
		t.Helper()
		var items []protocol.CompletionItem
		switch v := res.(type) {
		case protocol.CompletionItemSlice:
			items = v
		case *protocol.CompletionList:
			items = v.Items
		}
		for _, it := range items {
			if it.Label == label {
				return it
			}
		}
		t.Fatalf("scaffold %q not offered", label)
		return protocol.CompletionItem{}
	}

	t.Run("snippet client", func(t *testing.T) {
		s := newRealSchemaServer(t)
		if _, err := s.Initialize(context.Background(), snippetInitParams()); err != nil {
			t.Fatal(err)
		}
		u := openDoc(t, s, "")
		res, err := s.Completion(context.Background(), completionParams(u, 0, 0))
		if err != nil {
			t.Fatal(err)
		}
		it := findScaffold(t, res, "Table manifest")
		body, _ := it.InsertText.Get()
		for _, want := range []string{"apiVersion: bino.bi/", "kind: Table", "${1:name}", "dataset: ${"} {
			if !strings.Contains(body, want) {
				t.Errorf("snippet scaffold missing %q:\n%s", want, body)
			}
		}
		if it.InsertTextFormat != protocol.InsertTextFormatSnippet {
			t.Errorf("scaffold format = %v, want snippet", it.InsertTextFormat)
		}
	})

	t.Run("plain-text client", func(t *testing.T) {
		s := newRealSchemaServer(t) // no Initialize → no snippet support
		u := openDoc(t, s, "")
		res, err := s.Completion(context.Background(), completionParams(u, 0, 0))
		if err != nil {
			t.Fatal(err)
		}
		it := findScaffold(t, res, "Table manifest")
		body, _ := it.InsertText.Get()
		if strings.Contains(body, "${") {
			t.Errorf("plain-text scaffold must carry no tabstops:\n%s", body)
		}
		if it.InsertTextFormat != protocol.InsertTextFormatPlainText {
			t.Errorf("scaffold format = %v, want plain text", it.InsertTextFormat)
		}
	})

	t.Run("fresh doc after separator", func(t *testing.T) {
		s := newRealSchemaServer(t)
		u := openDoc(t, s, pageDoc+"---\n")
		res, err := s.Completion(context.Background(), completionParams(u, 8, 0))
		if err != nil {
			t.Fatal(err)
		}
		findScaffold(t, res, "DataSet manifest")
	})
}

// TestCompletion_ChildScaffolds: a bare `- ` slot under children offers the
// kind+ref and kind+spec child templates alongside the child keys.
func TestCompletion_ChildScaffolds(t *testing.T) {
	s := newRealSchemaServer(t)
	doc := "kind: LayoutPage\nmetadata:\n  name: page\nspec:\n  children:\n    - \n"
	u := openDoc(t, s, doc)
	res, err := s.Completion(context.Background(), completionParams(u, 5, 6))
	if err != nil {
		t.Fatal(err)
	}
	labels := completionLabels(t, res)
	if !contains(labels, "kind + ref (referenced component)") || !contains(labels, "kind + spec (inline component)") {
		t.Fatalf("child scaffolds missing (got %v)", labels)
	}
	if !contains(labels, "kind") {
		t.Fatalf("child keys should accompany the scaffolds (got %v)", labels)
	}
}

// TestCompletion_KindItemsCarryDocs / TestHover_KindProse: the per-kind schema
// prose reaches kind completion documentation and kind-value hover.
func TestCompletion_KindItemsCarryDocs(t *testing.T) {
	s := newRealSchemaServer(t)
	u := openDoc(t, s, "kind: ")
	res, err := s.Completion(context.Background(), completionParams(u, 0, 6))
	if err != nil {
		t.Fatal(err)
	}
	var items []protocol.CompletionItem
	switch v := res.(type) {
	case protocol.CompletionItemSlice:
		items = v
	case *protocol.CompletionList:
		items = v.Items
	}
	for _, it := range items {
		if it.Label != "Table" {
			continue
		}
		doc, ok := it.Documentation.(protocol.String)
		if !ok || !strings.Contains(string(doc), "IBCS report table") {
			t.Fatalf("Table kind item should carry the spec prose, got %v", it.Documentation)
		}
		if !strings.Contains(string(doc), "dataset") {
			t.Fatalf("Table kind item should list required fields, got %q", string(doc))
		}
		return
	}
	t.Fatal("Table kind item not found")
}

func TestHover_KindProse(t *testing.T) {
	s := newRealSchemaServer(t)
	u := openDoc(t, s, tableDoc)
	h, err := s.Hover(context.Background(), hoverParams(u, 0, 7)) // on "Table"
	if err != nil {
		t.Fatal(err)
	}
	if h == nil {
		t.Fatal("expected hover on the kind value")
	}
	mc, ok := h.Contents.(*protocol.MarkupContent)
	if !ok || !strings.Contains(mc.Value, "IBCS report table") {
		t.Fatalf("kind hover should carry the spec prose, got %+v", h.Contents)
	}
}

// errSchemaBackend simulates a backend whose schema fetch fails (cold daemon).
type errSchemaBackend struct{ fakeBackend }

func (e *errSchemaBackend) MergedSchema(context.Context) (json.RawMessage, error) {
	return nil, errors.New("schema not warm")
}

// slowSchemaBackend simulates a wedged backend that never answers until the
// request context is cancelled.
type slowSchemaBackend struct{ fakeBackend }

func (b *slowSchemaBackend) MergedSchema(ctx context.Context) (json.RawMessage, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// TestCompletion_ColdSchemaIncomplete: a failed schema fetch must yield an
// incomplete list - never a cacheable complete empty result - so the client
// re-queries once the backend warms instead of showing "No suggestions." for
// the rest of the typing session.
func TestCompletion_ColdSchemaIncomplete(t *testing.T) {
	log := logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test")
	s := NewServer(&errSchemaBackend{}, log, true, "/proj")
	u := openDoc(t, s, tableDoc)
	res, err := s.Completion(context.Background(), completionParams(u, 0, 6))
	if err != nil {
		t.Fatal(err)
	}
	list, ok := res.(*protocol.CompletionList)
	if !ok || !list.IsIncomplete {
		t.Fatalf("cold-schema completion should be an incomplete list, got %T: %+v", res, res)
	}
}

// TestCompletion_SlowBackendWithinBudget: a wedged backend must not block the
// completion popup; the fetch budget bounds the wait and the result is marked
// incomplete for a later retry.
func TestCompletion_SlowBackendWithinBudget(t *testing.T) {
	log := logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test")
	s := NewServer(&slowSchemaBackend{}, log, true, "/proj")
	u := openDoc(t, s, tableDoc)
	start := time.Now()
	res, err := s.Completion(context.Background(), completionParams(u, 0, 6))
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("completion blocked %v on a wedged backend; fetch budget not applied", elapsed)
	}
	list, ok := res.(*protocol.CompletionList)
	if !ok || !list.IsIncomplete {
		t.Fatalf("slow-backend completion should be an incomplete list, got %T: %+v", res, res)
	}
}

// TestCompletion_ColdIndexIncomplete: reference completion with no index yet
// must be marked incomplete so the client re-queries once the index warms.
func TestCompletion_ColdIndexIncomplete(t *testing.T) {
	be := &fakeBackend{schema: json.RawMessage(testSchema)} // index deliberately nil
	log := logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test")
	s := NewServer(be, log, true, "/proj")
	u := openDoc(t, s, tableDoc)
	res, err := s.Completion(context.Background(), completionParams(u, 4, 12)) // on the dataset value
	if err != nil {
		t.Fatal(err)
	}
	list, ok := res.(*protocol.CompletionList)
	if !ok || !list.IsIncomplete {
		t.Fatalf("cold-index ref completion should be an incomplete list, got %T: %+v", res, res)
	}
}

// TestCompletion_PadsAfterColon: with ':' as a trigger character (and ' ' no
// longer one), accepting a value completion fired directly on the colon must
// insert a leading space so the result is `kind: Table`, not `kind:Table`.
func TestCompletion_PadsAfterColon(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, "kind:")
	res, err := s.Completion(context.Background(), completionParams(u, 0, 5))
	if err != nil {
		t.Fatal(err)
	}
	labels := completionLabels(t, res)
	if !contains(labels, "Table") {
		t.Fatalf("kind completion right after the colon should offer Table (got %v)", labels)
	}
	var items []protocol.CompletionItem
	switch v := res.(type) {
	case protocol.CompletionItemSlice:
		items = v
	case *protocol.CompletionList:
		items = v.Items
	}
	for _, it := range items {
		if it.Label != "Table" {
			continue
		}
		got, ok := it.InsertText.Get()
		if !ok || got != " Table" {
			t.Fatalf("item after ':' should insert %q, got %q (present=%v)", " Table", got, ok)
		}
		return
	}
	t.Fatal("Table item not found")
}

// TestCompletion_NoPadAfterSpace: the same value completion with a space
// already typed must insert the bare label.
func TestCompletion_NoPadAfterSpace(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, "kind: ")
	res, err := s.Completion(context.Background(), completionParams(u, 0, 6))
	if err != nil {
		t.Fatal(err)
	}
	var items []protocol.CompletionItem
	switch v := res.(type) {
	case protocol.CompletionItemSlice:
		items = v
	case *protocol.CompletionList:
		items = v.Items
	}
	for _, it := range items {
		if it.Label != "Table" {
			continue
		}
		if got, ok := it.InsertText.Get(); ok && strings.HasPrefix(got, " ") {
			t.Fatalf("item after 'kind: ' must not be space-padded, got insert text %q", got)
		}
		return
	}
	t.Fatal("Table item not found")
}

// projectDiagServer builds a server whose backend reports one project-level
// diagnostic (code `code`) for an on-disk copy of tableDoc, with a capturing
// client wired in. It returns the server, client, and the file path.
func projectDiagServer(t *testing.T, code string) (*Server, *capturingClient, string) {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "report.yaml")
	if err := os.WriteFile(file, []byte(tableDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	be := &fakeBackend{diags: []Diag{
		{File: file, Line: 1, Column: 1, Severity: "warning", Message: "finding", Code: code},
	}}
	log := logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test")
	s := NewServer(be, log, true, dir)
	s.ctx = context.Background()
	client := &capturingClient{}
	s.client = client
	return s, client, file
}

// TestPublishFile_DedupesDraftCoveredProjectDiags: while a draft entry exists
// for an open file, project diagnostics of the classes ValidateDraft
// reproduces (schema-validation etc.) must be dropped from the merge - an
// open-and-saved invalid file otherwise shows every schema error twice.
func TestPublishFile_DedupesDraftCoveredProjectDiags(t *testing.T) {
	s, client, file := projectDiagServer(t, "schema-validation")
	s.refreshProjectDiagnostics()
	if got := len(client.last().Diagnostics); got != 1 {
		t.Fatalf("expected the project diagnostic alone before any draft, got %d", got)
	}

	u := uri.File(file)
	s.publishDraft(u, 1, []protocol.Diagnostic{{
		Message: protocol.String("missing property 'spec'"),
		Code:    protocol.String("schema-validation"),
	}})
	diags := client.last().Diagnostics
	if len(diags) != 1 {
		t.Fatalf("draft + same-class project diagnostic must dedupe to 1, got %d: %+v", len(diags), diags)
	}
	if msg := diags[0].Message; msg != protocol.String("missing property 'spec'") {
		t.Fatalf("the draft diagnostic must win the merge, got %v", msg)
	}

	// Closing the buffer clears the draft entry; the project diagnostic returns.
	s.clearDraft(u)
	if got := len(client.last().Diagnostics); got != 1 {
		t.Fatalf("after close the project diagnostic must be republished, got %d", got)
	}
	if msg := client.last().Diagnostics[0].Message; msg != protocol.String("finding") {
		t.Fatalf("after close the project diagnostic must remain, got %v", msg)
	}
}

// TestServer_DidCloseClearsDraftDiagnostics: closing a buffer must clear its
// draft diagnostics and keep the on-disk project findings.
func TestServer_DidCloseClearsDraftDiagnostics(t *testing.T) {
	s, client, file := projectDiagServer(t, "lint-rule")
	s.analyzer = NewAnalyzer(context.Background(), s.backend, s.docs, s.publishDraft, s.log, 0)
	s.refreshProjectDiagnostics()

	u := uri.File(file)
	s.docs.Set(u, tableDoc, 1)
	s.publishDraft(u, 1, []protocol.Diagnostic{{
		Message: protocol.String("schema error"),
		Code:    protocol.String("schema-validation"),
	}})
	if got := len(client.last().Diagnostics); got != 2 {
		t.Fatalf("expected draft + lint project diagnostic before close, got %d", got)
	}

	err := s.DidClose(context.Background(), &protocol.DidCloseTextDocumentParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: u},
	})
	if err != nil {
		t.Fatal(err)
	}
	diags := client.last().Diagnostics
	if len(diags) != 1 {
		t.Fatalf("close must clear draft diagnostics and keep project ones, got %d: %+v", len(diags), diags)
	}
	if msg := diags[0].Message; msg != protocol.String("finding") {
		t.Fatalf("the surviving diagnostic must be the project finding, got %v", msg)
	}
}

// TestInitialized_PublishesProjectDiagnosticsAtStartup: project-wide findings
// must reach the editor after the handshake, not only after the first on-disk
// change.
func TestInitialized_PublishesProjectDiagnosticsAtStartup(t *testing.T) {
	s, client, _ := projectDiagServer(t, "lint-rule")
	if err := s.Initialized(context.Background(), &protocol.InitializedParams{}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if client.count() > 0 {
			if got := len(client.last().Diagnostics); got != 1 {
				t.Fatalf("expected the startup project diagnostic, got %d", got)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("Initialized never published the project diagnostics")
}

func completionParams(u uri.URI, line, char uint32) *protocol.CompletionParams {
	return &protocol.CompletionParams{
		TextDocumentPositionParams: protocol.TextDocumentPositionParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: u},
			Position:     protocol.Position{Line: line, Character: char},
		},
	}
}

func hoverParams(u uri.URI, line, char uint32) *protocol.HoverParams {
	return &protocol.HoverParams{
		TextDocumentPositionParams: protocol.TextDocumentPositionParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: u},
			Position:     protocol.Position{Line: line, Character: char},
		},
	}
}

const ppTableDoc = `kind: Table
metadata:
  name: pp_table
spec:
  dataset: sales
  scenarios:
    - ac1
    - pp1
`

func TestHover_PreviousPeriodExplainsDerive(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, ppTableDoc)
	h, _ := s.Hover(context.Background(), hoverParams(u, 7, 7))
	if h == nil {
		t.Fatal("expected hover for the pp1 scenario token")
	}
	mc, ok := h.Contents.(*protocol.MarkupContent)
	if !ok || !strings.Contains(mc.Value, "derive:") || !strings.Contains(mc.Value, "PY") {
		t.Errorf("pp hover should point at derive:/assert: and the PY default (got %+v)", h.Contents)
	}
	for _, slot := range []string{"ac2", "fc1", "pl2"} {
		if doc := scenarioMeaning(slot); !strings.Contains(doc, "cumulate") || !strings.Contains(doc, "rolling") {
			t.Errorf("%s: %q does not name the sums of derive", slot, doc)
		}
	}
}

const opTableDoc = `kind: Table
metadata:
  name: pnl
spec:
  dataset: pnl
  scenarios: [ac1, pl1]
  variances:
    - dac1_pl1_op
    - drac1_pl1_opinv
`

func TestHover_OperationSentiment(t *testing.T) {
	s := newTestServer()
	u := openDoc(t, s, opTableDoc)
	for _, c := range []struct {
		line uint32
		want string
	}{
		{7, "operation sentiment - the color"},
		{8, "inverse operation sentiment"},
	} {
		h, _ := s.Hover(context.Background(), hoverParams(u, c.line, 8))
		if h == nil {
			t.Fatalf("line %d: expected hover for the variance token", c.line)
		}
		mc, ok := h.Contents.(*protocol.MarkupContent)
		if !ok || !strings.Contains(mc.Value, c.want) || !strings.Contains(mc.Value, "operation") {
			t.Errorf("line %d: hover should explain the operation sentiment (got %+v)", c.line, h.Contents)
		}
	}
}

func TestHover_OrderKeywordsAreNotTheWholeList(t *testing.T) {
	const orderSchema = `{
  "allOf": [
    {"if": {"properties": {"kind": {"const": "Table"}}},
     "then": {"properties": {"spec": {"properties": {
        "dataset": {},
        "order": {"type": "string", "description": "Sort keys.", "anyOf": [{"enum": ["auto", "category"]}, {"pattern": "^[a-z0-9_]+$"}]},
        "orderDirection": {"enum": ["asc", "desc"]}
     }}}}}
  ]
}`
	be := &fakeBackend{schema: json.RawMessage(orderSchema)}
	s := NewServer(be, logx.NewTerminalWithColor(io.Discard, io.Discard, false, true).Channel("test"), true, "/proj")
	u := openDoc(t, s, "kind: Table\nmetadata:\n  name: t\nspec:\n  dataset: sales\n  order: dac1_pp1\n  orderDirection: asc\n")
	for _, c := range []struct {
		name      string
		line, col uint32
		want      string
	}{
		{"order value", 5, 12, "Keywords: `auto`"},
		{"enum-only value", 6, 20, "One of: `asc`"},
		{"order key", 5, 3, "Keywords: `auto`"},
		{"enum-only key", 6, 3, "One of: `asc`"},
	} {
		h, _ := s.Hover(context.Background(), hoverParams(u, c.line, c.col))
		if h == nil {
			t.Fatalf("%s: expected hover", c.name)
		}
		mc, ok := h.Contents.(*protocol.MarkupContent)
		if !ok || !strings.Contains(mc.Value, c.want) {
			t.Errorf("%s: hover should contain %q (got %+v)", c.name, c.want, h.Contents)
		}
	}
}
