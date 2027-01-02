package schema_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

const docsDir = "../../docs/src/content/docs"

// docPages are the pages whose YAML examples must pass the schema. The value
// lists the examples that do not pass on purpose: a text that only this example
// of the page has, and the reason.
var docPages = map[string]map[string]string{
	"appendix/lint-rules.mdx": {
		"apiVersion: bino.bi/v1\n":             "wrong on purpose",
		"# Missing dataset!":                   "wrong on purpose",
		"# 3 slots: a, b, c":                   "two values of one field",
		"kind: Image":                          "a child of a page",
		"level: rowgroup, columns: 6":          "without the measures of the chart",
		"name: revenue_table # not namespaced": "shows only the name",
		"localPath: /home/you/assets/logo.svg": "shows only the path",
		"localPath: logo.svg":                  "shows only the path",
	},
	"cli/dataset.mdx":                  {},
	"concepts/data-model.mdx":          {},
	"getting-started/first-report.mdx": {},
	"getting-started/key-ideas.mdx": {
		`# ... kind-specific fields`: "shows only the envelope",
	},
	"guides/data-from-csv-and-excel.mdx": {},
	"recipes/common-calculations.mdx":    {},
	"reference/dataset.mdx": {
		`filter: "date <= '2024-01-15'"`: "one field of a component",
	},
	"reference/live-report-artefact.mdx": {},
}

var (
	docYAMLFence = regexp.MustCompile("(?ms)^([ \t]*)```yaml\n(.*?)^[ \t]*```")
	docYAMLOpen  = regexp.MustCompile("(?m)^[ \t]*```ya?ml")
	docSplit     = regexp.MustCompile(`(?m)^---\n`)
	docVariable  = regexp.MustCompile(`\$\{\w+:([^}]*)\}`)
)

// TestValidate_DocExamples is a regression gate: no other CI step validates the
// YAML in the docs, so an example can drift from the schema.
func TestValidate_DocExamples(t *testing.T) {
	for page, known := range docPages {
		t.Run(page, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(docsDir, page))
			if err != nil {
				t.Fatal(err)
			}
			blocks := docYAMLFence.FindAllStringSubmatch(string(raw), -1)
			if open := len(docYAMLOpen.FindAllString(string(raw), -1)); len(blocks) == 0 || len(blocks) != open {
				t.Fatalf("read %d of %d YAML blocks", len(blocks), open)
			}
			examples := docExamples(blocks)
			used := map[string]int{}
			for _, example := range examples {
				reason := ""
				for text, why := range known {
					if strings.Contains(example, text) {
						used[text]++
						reason = why
					}
				}
				err := validateDocExample(example)
				switch {
				case err != nil && reason == "":
					t.Errorf("%v\n%s", err, example)
				case err == nil && reason != "":
					t.Errorf("passes now, but is listed as %q:\n%s", reason, example)
				}
			}
			for text := range known {
				if used[text] != 1 {
					t.Errorf("%d examples contain %q, want 1", used[text], text)
				}
			}
		})
	}
}

// docExamples returns every YAML document in the code blocks of a page.
func docExamples(blocks [][]string) []string {
	var examples []string
	for _, block := range blocks {
		lines := strings.SplitAfter(block[2], "\n")
		for i := range lines {
			lines[i] = strings.TrimPrefix(lines[i], block[1])
		}
		for _, doc := range docSplit.Split(strings.Join(lines, ""), -1) {
			if strings.TrimSpace(doc) != "" {
				examples = append(examples, doc)
			}
		}
	}
	return examples
}

// validateDocExample checks a document, or a part of one that is filled up to a
// document.
func validateDocExample(example string) error {
	// A project is validated after the variables are expanded.
	example = docVariable.ReplaceAllString(example, "$1")
	example = strings.ReplaceAll(example, "[...]", "[]")
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(example), &doc); err != nil {
		return err
	}
	completeDocExample(doc)
	full, err := yaml.Marshal(doc)
	if err != nil {
		return err
	}
	if err := schema.Validate(full); err != nil {
		return err
	}
	return checkDocMappings(doc)
}

// completeDocExample adds what a part of a document leaves out: the envelope,
// the kind, and the fields that the kind requires. A document with apiVersion is
// whole and stays as it is.
func completeDocExample(doc map[string]any) {
	if _, whole := doc["apiVersion"]; whole {
		return
	}
	doc["apiVersion"] = "bino.bi/v1alpha1"
	if _, ok := doc["metadata"]; !ok {
		doc["metadata"] = map[string]any{"name": "example"}
	}
	fields, hasSpec := doc["spec"].(map[string]any)
	kind, hasKind := doc["kind"].(string)
	if !hasSpec {
		fields = map[string]any{}
		doc["spec"] = fields
	}
	if !hasKind {
		for key, value := range doc {
			if key != "apiVersion" && key != "metadata" && key != "spec" {
				fields[key] = value
				delete(doc, key)
			}
		}
		kind = docKind(fields)
		doc["kind"] = kind
	}

	add := func(key string, value any) {
		if _, ok := fields[key]; !ok {
			fields[key] = value
		}
	}
	switch kind {
	case "DataSet":
		if fields["query"] == nil && fields["prql"] == nil {
			add("source", "example")
		}
	case "ReportArtefact":
		add("title", "Example")
		add("filename", "example.pdf")
	case "Internationalization":
		add("code", "en")
		add("content", map[string]any{})
	case "SmallMultiple":
		add("dataset", "example")
		add("base", map[string]any{"kind": "ChartTime", "spec": map[string]any{}})
	case "LiveReportArtefact":
		add("title", "Example")
		route := map[string]any{"layoutPages": "example"}
		if params, ok := fields["queryParams"]; ok {
			route["queryParams"] = params
			delete(fields, "queryParams")
		}
		add("routes", map[string]any{"/": route})
	}
}

// docKind tells the kind of an example that shows only fields of spec.
func docKind(fields map[string]any) string {
	for _, kind := range []struct{ field, name string }{
		{"routes", "LiveReportArtefact"}, {"queryParams", "LiveReportArtefact"}, {"shell", "LiveReportArtefact"},
		{"layoutPages", "ReportArtefact"}, {"target", "Annotation"}, {"content", "Internationalization"},
		{"code", "Internationalization"}, {"rowHeaders", "Grid"}, {"panels", "SmallMultiple"}, {"i18nNamespace", "LayoutPage"},
		{"children", "LayoutPage"}, {"pageLayout", "LayoutPage"}, {"dataset", "Table"}, {"filter", "Table"},
		{"type", "DataSource"},
	} {
		if _, ok := fields[kind.field]; ok {
			return kind.name
		}
	}
	return "DataSet"
}

// checkDocMappings runs the checks of a mapping that the schema cannot do, also
// on a DataSet inside a component.
func checkDocMappings(value any) error {
	switch v := value.(type) {
	case map[string]any:
		if _, ok := v["mapping"]; ok {
			raw, err := json.Marshal(v)
			if err != nil {
				return err
			}
			var ds spec.InlineDataSet
			if err := json.Unmarshal(raw, &ds); err != nil {
				return err
			}
			if _, faults := spec.CheckMapping(ds); len(faults) > 0 {
				return faults[0]
			}
		}
		for _, child := range v {
			if err := checkDocMappings(child); err != nil {
				return err
			}
		}
	case []any:
		for i, child := range v {
			if err := checkDocMappings(child); err != nil {
				return fmt.Errorf("%d: %w", i, err)
			}
		}
	}
	return nil
}
