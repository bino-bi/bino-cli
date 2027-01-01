package cli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"bino.bi/bino/internal/report/config"
)

// A name that nothing defines fails before the PDF, with the code of a
// DataSource that cannot be read.
func TestStatelessBuilder_UndefinedDataset(t *testing.T) {
	load := func(t *testing.T, text string) (string, []config.Document) {
		t.Helper()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "report.yaml"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		docs, err := config.LoadDir(t.Context(), dir)
		if err != nil {
			t.Fatal(err)
		}
		return dir, docs
	}
	for name, tt := range map[string]struct{ text, want string }{
		"undefined":   {checkedTypo, `report.yaml:11:37: DataSet "slaes" is not defined, so the component shows no data; did you mean "sales"? (dataset-reference-undefined)`},
		"unreadable":  {strings.Replace(checkedTypo, "slaes", "$gone", 1) + "---\napiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata: {name: gone}\nspec: {type: csv, path: gone.csv}\n", `DataSource "gone" cannot be read`},
		"total":       {strings.Replace(checkedTypo, "{kind: Table, spec: {dataset: slaes,", "{kind: ChartStructure, spec: {dataset: sales, sumDataset: slaes,", 1), "so the total row has no values"},
		"a parameter": {strings.NewReplacer("slaes", `"${DS}"`, "metadata: {name: p}", "metadata: {name: p, params: [{name: DS, default: slaes}]}").Replace(checkedTypo), `DataSet "slaes" is not defined`},
	} {
		t.Run(name, func(t *testing.T) {
			dir, docs := load(t, tt.text)
			cmd := &cobra.Command{}
			cmd.SetOut(io.Discard)
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute) // a render that goes on needs Chrome
			defer cancel()
			serr := statelessRenderPDF(ctx, cmd, newStatelessBuilder(dir, "v1.0.0", ""), docs)
			if serr == nil || serr.Code != statelessErrRenderFailed || serr.exitCode() != 2 || !strings.Contains(serr.Message, tt.want) {
				t.Errorf("error = %+v, want %s with %q", serr, statelessErrRenderFailed, tt.want)
			}
		})
	}
	for name, text := range map[string]string{
		"defined":           strings.Replace(checkedTypo, "slaes", "sales", 1),
		"a parameter":       strings.NewReplacer("slaes", `"${DS}"`, "metadata: {name: p}", "metadata: {name: p, params: [{name: DS, default: sales}]}").Replace(checkedTypo),
		"for the preview":   strings.Replace(checkedTypo, "slaes", "draft", 1) + "---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata: {name: draft, constraints: [\"mode==preview\"]}\nspec: {query: SELECT 1 AS ac1}\n",
		"wrong but unused":  strings.Replace(checkedTypo, "slaes", "sales", 1) + "---\napiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata: {name: t}\nspec: {dataset: slaes, scenarios: [ac1]}\n",
		"a missing column":  strings.NewReplacer("slaes", "sales", "[ac1]}}", "[pp1]}}").Replace(checkedTypo),
		"another lint rule": strings.Replace(strings.Replace(checkedTypo, "slaes", "sales", 1), "title: R}", "title: R, format: a4}", 1),
	} {
		t.Run("green: "+name, func(t *testing.T) {
			dir, docs := load(t, text)
			arts, err := config.CollectArtefacts(docs)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := newStatelessBuilder(dir, "v1.0.0", "").RenderArtefactHTML(t.Context(), docs, arts[0]); err != nil {
				t.Error(err)
			}
		})
	}
}
