package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
)

const docsDir = "../../docs/src/content/docs/"

var (
	docFence       = regexp.MustCompile("(?s)```([^\n]*)\n(.*?)```")
	docCommands    = regexp.MustCompile("(?s)```bash\n.*?```\n")
	docDataSetName = regexp.MustCompile(`(?m)^kind: DataSet\nmetadata:\n  name: (\S+)$`)
	docHeading     = regexp.MustCompile(`\n###? `)
	docFileName    = regexp.MustCompile(`^# (manifests/\S+)\n`)
)

func readDoc(t *testing.T, page string) string {
	t.Helper()
	raw, err := os.ReadFile(docsDir + page)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestCalculationsRecipe(t *testing.T) {
	testDocExamples(t, docHeading.Split(readDoc(t, "recipes/common-calculations.mdx"), -1), 12)
}

func TestPeriodReference(t *testing.T) {
	_, section, _ := strings.Cut(readDoc(t, "reference/dataset.mdx"), "\n## Reporting period\n")
	section, _, _ = strings.Cut(section, "\n## ")
	section = docCommands.ReplaceAllString(section, "")
	testDocExamples(t, strings.Split(section, "\n### "), 2)
}

func TestRunningTotalReference(t *testing.T) {
	_, section, _ := strings.Cut(readDoc(t, "reference/dataset.mdx"), "\n### Running totals and rolling sums\n")
	section, _, _ = strings.Cut(section, "\n### ")
	testDocExamples(t, []string{section}, 1)
}

// TestPreviousPeriodRecipe runs the manifests of the page with two years of
// data. The lint run finds a derive that leaves the prior year in the result.
func TestPreviousPeriodRecipe(t *testing.T) {
	files := map[string]string{"bino.toml": "report-id = \"recipe\"\n"}
	for _, fence := range docFence.FindAllStringSubmatch(readDoc(t, "recipes/previous-period-from-actuals.mdx"), -1) {
		if name := docFileName.FindStringSubmatch(fence[2]); name != nil {
			files[name[1]] = fence[2]
		}
	}
	csv := "date,region,regionIndex,ac1\n"
	for year := 2023; year <= 2024; year++ {
		for month := time.January; month <= time.December; month++ {
			day := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
			csv += fmt.Sprintf("%s,North,1,%d.5\n%[1]s,South,2,%[2]d.25\n", day, year+int(month))
		}
	}
	files["data/actuals.csv"] = csv

	workdir := t.TempDir()
	writeFiles(t, workdir, files)
	if out, err := runLintCommand(t, workdir, "--execute-queries"); err != nil || !strings.Contains(out, "No lint warnings found") {
		t.Errorf("bino lint: %v\n%s", err, out)
	}
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	results, warnings, err := dataset.Execute(context.Background(), workdir, docs, nil)
	if err != nil || len(warnings) != 0 || len(results) != 1 {
		t.Fatalf("%d results, warnings %v, error %v", len(results), warnings, err)
	}
	var rows []map[string]any
	if err := json.Unmarshal(results[0].Data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 24 {
		t.Errorf("%d rows, want the 24 of 2024", len(rows))
	}
	for _, row := range rows {
		if date, _ := row["date"].(string); !strings.HasPrefix(date, "2024-") || row["pp1"] == nil || row["pp2"] == nil {
			t.Errorf("row %v, want one of 2024 with both previous periods", row)
		}
	}
}

// testDocExamples runs every example of the sections and compares the rows with
// the result table that stands below it. A table row with "..." in the first
// cell stands for rows that the page leaves out.
func testDocExamples(t *testing.T, sections []string, want int) {
	t.Helper()
	files := map[string]string{"bino.toml": "report-id = \"recipe\"\n[lint]\ndisable = [\"report-artefact-required\"]\n"}
	tables := map[string][][]string{} // by DataSet
	for i, section := range sections {
		for j, fence := range docFence.FindAllStringSubmatch(section, -1) {
			if fence[1] != "yaml" {
				t.Errorf("section %d has a block of the type %q, which this test does not run", i, fence[1])
			}
			files[fmt.Sprintf("s%d_%d.yaml", i, j)] = fence[2]
		}
		names := docDataSetName.FindAllStringSubmatch(section, -1)
		if len(names) == 0 {
			continue
		}
		_, after, _ := strings.Cut(section, "\nResult:\n")
		table := markdownTable(after)
		if len(names) != 1 || len(table) < 2 {
			t.Fatalf("section %d: want one DataSet and a result table, got %d and %q", i, len(names), table)
		}
		tables[names[0][1]] = table
	}
	if len(tables) != want {
		t.Errorf("%d examples on the page, want %d", len(tables), want)
	}

	workdir := t.TempDir()
	writeFiles(t, workdir, files)
	if out, err := runLintCommand(t, workdir, "--execute-queries"); err != nil || !strings.Contains(out, "No lint warnings found") {
		t.Errorf("bino lint: %v\n%s", err, out)
	}
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatal(err)
	}
	results, warnings, err := dataset.Execute(context.Background(), workdir, docs, nil)
	if err != nil || len(warnings) != 0 || len(results) != len(tables) {
		t.Fatalf("%d results, warnings %v, error %v", len(results), warnings, err)
	}
	for _, res := range results {
		t.Run(res.Name, func(t *testing.T) { compareRecipeRows(t, tables[res.Name], res.Data) })
	}
}

// compareRecipeRows compares the rows in any order. An empty cell is null.
func compareRecipeRows(t *testing.T, table [][]string, data json.RawMessage) {
	t.Helper()
	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	columns, want := table[0], []string{}
	partial := false
	for _, cells := range table[1:] {
		if cells[0] == "..." {
			partial = true
			continue
		}
		want = append(want, strings.Join(cells, "|"))
	}
	var got []string
	for _, row := range rows {
		cells := make([]string, len(columns))
		for i, c := range columns {
			if v, ok := row[c]; !ok {
				t.Fatalf("the page shows the columns %v, the row is %v", columns, row)
			} else if v != nil {
				cells[i] = fmt.Sprint(v)
			}
			delete(row, c)
		}
		delete(row, "categoryIndex") // only one table of the page has it
		if len(row) != 0 {
			t.Errorf("the page does not show %v", row)
		}
		got = append(got, strings.Join(cells, "|"))
	}
	if partial {
		got = slices.DeleteFunc(got, func(row string) bool { return !slices.Contains(want, row) })
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got:\n  %s\nthe page shows:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// markdownTable returns the cells of the first table in text, header first and
// without the line below it.
func markdownTable(text string) [][]string {
	var table [][]string
	for line := range strings.Lines(strings.TrimSpace(text)) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			break
		}
		if strings.HasPrefix(line, "| :") || strings.HasPrefix(line, "| -") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i, c := range cells {
			cells[i] = strings.Trim(strings.TrimSpace(c), "`")
		}
		table = append(table, cells)
	}
	return table
}
