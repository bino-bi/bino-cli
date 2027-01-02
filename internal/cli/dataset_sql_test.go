package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
)

const datasetSQLSource = `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: { name: sales_csv }
spec:
  type: csv
  path: ./sales.csv
`

func runDatasetSQL(t *testing.T, dir string, args ...string) (stdout string, err error) {
	t.Helper()
	t.Setenv("BINO_DISABLE_UPDATE_CHECK", "1")
	var out, errOut bytes.Buffer
	root := newRootCommand()
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs(append([]string{"dataset", "sql", "--work-dir", dir}, args...))
	err = root.ExecuteContext(context.Background())
	return out.String(), err
}

// The printed SQL gives the rows of the mapping, in the same order, when it is
// the query of the DataSet. What is next to the mapping stays as it is.
func TestDatasetSQL_Paste(t *testing.T) {
	const csv = "Region;Monat;Version;Umsatz\nNord;2025-01;Ist;90\nNord;2026-01;Ist;100\nNord;2026-01;Ist;20\nNord;2026-01;Plan;110\nSüd;2026-01;Plan;50\n" +
		"O'Brien \"x\" -- y;2026-01;Ist;7\nWest;2026-01;Hochrechnung;70\n"
	const mapping = "  mapping:\n    category: { column: Region, order: [Süd, Nord, O'Brien \"x\" -- y] }\n    date: Monat\n" +
		"    ac1: { column: Umsatz, where: { Version: Ist } }\n    pl1: { column: Umsatz, where: { Version: Plan } }\n"
	for name, tt := range map[string]struct{ mapping, rest string }{
		"example":          {mapping, ""},
		"where":            {mapping + "  where: { Version: [Ist, Plan] }\n", ""},
		"steps and values": {mapping, "  derive: { pp1: { from: ac1, shift: 1 year, grain: month } }\n  period: latest month\n  constants: { unit: EUR }\n"},
		"own order":        {mapping, "  constants: { spec: { any: { order: category } } }\n"},
	} {
		t.Run(name, func(t *testing.T) {
			const head = "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: sales }\nspec:\n"
			run := func(spec string) (dir string, rows []string) {
				dir = writeLintProject(t, "report-id = \"t\"\n", map[string]string{"sales.csv": csv, "source.yaml": datasetSQLSource, "sales.yaml": head + spec})
				docs, err := config.LoadDir(t.Context(), dir)
				if err != nil {
					t.Fatal(err)
				}
				results, warnings, err := dataset.Execute(t.Context(), dir, docs, nil)
				if err != nil || len(results) != 1 {
					t.Fatalf("results %v, %v", results, err)
				}
				for _, w := range warnings {
					if !strings.Contains(w.Message, "in no slot") {
						t.Errorf("warning %v", w)
					}
				}
				var all []json.RawMessage
				if err := json.Unmarshal(results[0].Data, &all); err != nil {
					t.Fatal(err)
				}
				for _, row := range all {
					rows = append(rows, string(row))
				}
				return dir, rows
			}
			dir, want := run("  source: sales_csv\n" + tt.mapping + tt.rest)
			sql, err := runDatasetSQL(t, dir, "sales")
			if err != nil {
				t.Fatal(err)
			}
			_, got := run("  dependencies: [sales_csv]\n  query: |\n    " + strings.ReplaceAll(strings.TrimSpace(sql), "\n", "\n    ") + "\n" + tt.rest)
			if len(want) < 3 || !slices.Equal(got, want) {
				t.Errorf("rows of the SQL\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

func TestDatasetSQL_Errors(t *testing.T) {
	dir := writeLintProject(t, "report-id = \"t\"\n", map[string]string{
		"sales.csv": "a\n1\n", "source.yaml": datasetSQLSource,
		"plain.yaml": "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: { name: plain }\nspec: { query: SELECT 1 AS ac1 }\n",
	})
	for name, want := range map[string]string{"plain": "has no mapping", "nobody": "DataSet nobody not found", "sales_csv": "DataSet sales_csv not found"} {
		if out, err := runDatasetSQL(t, dir, name); err == nil || !strings.Contains(err.Error(), want) || out != "" {
			t.Errorf("%s: %v, output %q", name, err, out)
		}
	}
}
