package mcp

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/daemon"
	"bino.bi/bino/internal/logx"
)

// readTools are the tools that change nothing, so they carry ReadOnlyHint.
var readTools = []string{
	"list_kinds", "describe_kind", "describe_project", "describe_document", "validate_project",
	"get_columns", "get_rows", "graph_deps", "validate_draft", "introspect_source",
	"outline_kind", "scaffold_kind", "registry_packages", "registry_search", "registry_info",
	"registry_auth_status", "registry_publish_check", "query_data", "profile_data", "review_page", "list_feedback", "plan_annotation",
}

func fullDeps(t *testing.T) Deps {
	t.Helper()
	root, err := filepath.Abs("../../docs/samples/sales-dashboard")
	if err != nil {
		t.Fatal(err)
	}
	return Deps{
		State:        newTestState(t, root),
		Authoring:    fakeAuthoring{},
		Annotations:  fakeAnnotations{},
		Packages:     &fakePackages{},
		AllowPublish: true,
		Preview:      daemon.NewPreviewProcess(root, logx.Nop()),
	}
}

func TestEveryToolHasTitleAndHints(t *testing.T) {
	tools, err := ListTools(context.Background(), NewServer(fullDeps(t)))
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) < 44 {
		t.Fatalf("only %d tools listed", len(tools))
	}
	for _, tool := range tools {
		if tool.Title == "" || tool.Annotations == nil || tool.Annotations.Title != tool.Title {
			t.Errorf("%s: missing title or annotations", tool.Name)
			continue
		}
		ro := slices.Contains(readTools, tool.Name)
		if tool.Annotations.ReadOnlyHint != ro {
			t.Errorf("%s: ReadOnlyHint=%v, want %v", tool.Name, tool.Annotations.ReadOnlyHint, ro)
		}
		if !ro && tool.Annotations.DestructiveHint == nil {
			t.Errorf("%s: write tool without DestructiveHint", tool.Name)
		}
	}
}

func TestReadOnlyServesOnlyReadTools(t *testing.T) {
	deps := fullDeps(t)
	deps.ReadOnly = true
	tools, err := ListTools(context.Background(), NewServer(deps))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
		if !tool.Annotations.ReadOnlyHint {
			t.Errorf("read-only server lists %s", tool.Name)
		}
	}
	for _, want := range []string{"list_kinds", "describe_kind", "outline_kind", "describe_project", "describe_document", "validate_project", "validate_draft", "get_columns", "get_rows", "graph_deps", "query_data", "profile_data", "plan_annotation"} {
		if !slices.Contains(names, want) {
			t.Errorf("read-only server misses %s", want)
		}
	}
	for _, gone := range []string{"introspect_source", "registry_search", "registry_publish_check", "build", "get_layout_state", "list_points", "review_report", "review_page", "save_feedback", "list_feedback", "resolve_feedback", "annotate", "render_draft", "verify_numbers", "lint_project", "diff_builds"} {
		if slices.Contains(names, gone) {
			t.Errorf("read-only server lists %s", gone)
		}
	}
}

// A text of a read-only server that names a tool it does not have sends the agent
// into an error.
func TestReadOnlyNamesOnlyServedTools(t *testing.T) {
	ctx := context.Background()
	all, err := ListTools(ctx, NewServer(fullDeps(t)))
	if err != nil {
		t.Fatal(err)
	}
	deps := fullDeps(t)
	deps.ReadOnly = true
	srv := NewServer(deps)
	served, err := ListTools(ctx, srv)
	if err != nil {
		t.Fatal(err)
	}
	client, server := mcpsdk.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, server, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ss.Close() }()
	cs, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test"}, nil).Connect(ctx, client, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	texts := map[string]string{"instructions": cs.InitializeResult().Instructions}
	if !strings.Contains(texts["instructions"], "Report-as-Code") {
		t.Fatalf("instructions %q", texts["instructions"])
	}
	for _, tool := range served {
		raw, err := json.Marshal(tool)
		if err != nil {
			t.Fatal(err)
		}
		texts[tool.Name] = string(raw)
	}
	for _, tool := range all {
		if slices.ContainsFunc(served, func(s *mcpsdk.Tool) bool { return s.Name == tool.Name }) || !strings.Contains(tool.Name, "_") {
			continue
		}
		for where, text := range texts {
			if regexp.MustCompile(`\b` + tool.Name + `\b`).MatchString(text) {
				t.Errorf("%s names %s", where, tool.Name)
			}
		}
	}
}

type fakeAuthoring struct{ Authoring }

type fakeAnnotations struct{ Annotations }
