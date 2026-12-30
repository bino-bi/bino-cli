//go:build integration && !windows

package cli

import (
	"net/url"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestIntegration_ServeMultipleFilter reads the rows that the engine shows for
// the chosen values. The first Table has the plain filter, the second one the
// pattern that shows all rows when nothing is chosen.
func TestIntegration_ServeMultipleFilter(t *testing.T) {
	unsetServeValueEnv(t)
	table := func(filter string) string {
		return "\n    - {kind: Table, spec: {dataset: rows, filter: \"" + filter + "\"}}"
	}
	workdir := writeServeValueProject(t, multipleParam("optional: true, "), "main", regionsDoc+
		serveValueDoc("DataSet", "rows", "  dependencies: [sales]\n  query: SELECT region, region AS category, amount AS ac1 FROM sales")+
		serveValueDoc("LayoutPage", "main", "  children:"+table("region IN ('${NOTE}')")+table("('' IN ('${NOTE}') OR region IN ('${NOTE}'))")))
	writeFiles(t, workdir, map[string]string{
		"bino.toml": serveToml(t),
		"sales.csv": "region,amount\nEU,5\nJohn,6\nNord,2\nO'Brien,1\nSmith,4\n\"Smith, John\",3\n",
	})
	address := startServeCommand(t, workdir)
	ctx := openServePage(t, address)

	for _, tt := range []struct {
		name       string
		chosen     []string
		plain, all string // the rows of the two tables
	}{
		{"two values", []string{"Nord", "EU"}, "EU | Nord", "EU | Nord"},
		{"value with a quote", []string{"O'Brien"}, "O'Brien", "O'Brien"},
		{"value with a comma", []string{"Smith, John"}, "Smith, John", "Smith, John"},
		{"values with a quote and a comma", []string{"Smith, John", "O'Brien"}, "O'Brien | Smith, John", "O'Brien | Smith, John"},
		{"one value", []string{"EU"}, "EU", "EU"},
		{"nothing chosen", []string{""}, "no data", "EU | John | Nord | O'Brien | Smith | Smith, John"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := chromedp.Do(ctx, chromedp.Navigate(address+"/?"+url.Values{"NOTE": tt.chosen}.Encode())); err != nil {
				t.Fatal(err)
			}
			want := tt.plain + "\n" + tt.all
			var got string
			for deadline := time.Now().Add(15 * time.Second); got != want && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
				got = evalJS[string](ctx, t, `[...document.querySelectorAll('bn-table')].map(table => {
					const root = table.shadowRoot?.querySelector('bn-table-renderer')?.shadowRoot;
					if (root?.querySelector('.empty-state')) return 'no data';
					return [...root?.querySelectorAll('tbody tr') || []].map(row => row.cells[0].textContent).sort().join(' | ') || 'not drawn';
				}).join('\n')`)
			}
			if got != want {
				t.Errorf("the tables show\n%s\nwant\n%s", got, want)
			}
		})
	}
}
