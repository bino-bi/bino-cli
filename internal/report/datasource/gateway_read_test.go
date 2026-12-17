package datasource_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bino.bi/bino/internal/report/config"
	_ "bino.bi/bino/internal/report/dataset" // sets datasource.DataSetTexts
	"bino.bi/bino/internal/report/datasource"
)

func loadProject(t *testing.T, files map[string]string) []config.Document {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDir(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return docs
}

const sources = "apiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: revenue\nspec:\n  type: gateway\n  gateway: finance\n  query: SELECT 1\n" +
	"---\napiVersion: bino.bi/v1alpha1\nkind: DataSource\nmetadata:\n  name: unused\nspec:\n  type: gateway\n  gateway: finance\n  query: SELECT 2\n"

func dataSet(spec string) string {
	return "---\napiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: ds\nspec:\n" + spec
}

func TestGatewayReadByQueryForms(t *testing.T) {
	cases := map[string]map[string]string{
		"file sql": {
			"data.yaml": sources + dataSet("  query:\n    $file: ./q/ds.sql\n"),
			"q/ds.sql":  "SELECT region\nFROM revenue\n",
		},
		"file prql": {
			"data.yaml": sources + dataSet("  prql:\n    $file: ./q/ds.prql\n"),
			"q/ds.prql": "from revenue\nselect {region}\n",
		},
		"line start": {
			"data.yaml": sources + dataSet("  query: |\n    SELECT region FROM\n    revenue\n"),
		},
		"after tab": {
			"data.yaml": sources + dataSet("  query: \"SELECT region FROM\\trevenue\"\n"),
		},
		"component binding": {
			"data.yaml": sources + "---\napiVersion: bino.bi/v1alpha1\nkind: Text\nmetadata:\n  name: t\nspec:\n  dataset: $revenue\n  value: x\n",
		},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			files["bino.toml"] = ""
			read := datasource.GatewayReadBy(loadProject(t, files))
			if !read("revenue") {
				t.Error("revenue should count as read")
			}
			if read("unused") {
				t.Error("unused should not count as read")
			}
		})
	}
}

// A DataSet that does not compile makes every gateway source count as read:
// a missing view is worse than one request too many.
func TestGatewayReadByFailsSafe(t *testing.T) {
	read := datasource.GatewayReadBy(loadProject(t, map[string]string{
		"bino.toml": "",
		"data.yaml": sources + dataSet("  query:\n    $file: ./q/missing.sql\n"),
	}))
	if !read("unused") {
		t.Error("an uncompilable DataSet should make every source count as read")
	}
}
