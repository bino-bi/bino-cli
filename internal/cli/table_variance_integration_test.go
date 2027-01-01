//go:build integration

package cli

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"

	"bino.bi/bino/internal/report/numbervalues"
)

// West has no actual value in February. In the DataSet "split" actual and plan
// stand in separate rows, so no row has both values.
var varianceProject = map[string]string{
	"data.yaml": `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales
spec:
  type: inline
  content:
    - { region: Nord, idx: 1, day: "2024-01-31", ac: 110, ref: 100 }
    - { region: Nord, idx: 1, day: "2024-02-29", ac: 120, ref: 100 }
    - { region: West, idx: 2, day: "2024-01-31", ac: 60, ref: 50 }
    - { region: West, idx: 2, day: "2024-02-29", ref: 50 }
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: gaps
spec:
  query: SELECT region AS category, idx AS categoryIndex, day AS date, ac::DOUBLE AS ac1, ref::DOUBLE AS pp1 FROM sales
  dependencies: [sales]
---
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: split
spec:
  query: |
    SELECT region AS category, idx AS categoryIndex, day AS date, ac::DOUBLE AS ac1, NULL::DOUBLE AS pl1 FROM sales
    UNION ALL
    SELECT region, idx, day, NULL, ref::DOUBLE FROM sales
  dependencies: [sales]
`,
	"report.yaml": `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  titleBusinessUnit: Sales
  pageLayout: split-vertical
  children:
    - kind: Table
      spec:
        dataset: gaps
        type: sum
        scenarios: [ac1, pp1]
        variances: [dac1_pp1_pos, drac1_pp1_pos]
    - kind: Table
      spec:
        dataset: split
        type: sum
        scenarios: [ac1, pl1]
        variances: [dac1_pl1_pos, drac1_pl1_pos]
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata:
  name: report
spec:
  format: xga
  orientation: landscape
  language: en
  filename: report.pdf
  title: Report
  layoutPages: [page]
`,
}

// A table variance is base minus delta of the values in its own row, also when
// the data has gaps.
func TestBuildTableVarianceWithGaps(t *testing.T) {
	requireRenderStack(t)
	t.Setenv("CI", "1")

	dockerfile, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	pin := dockerfileEnginePin.FindSubmatch(dockerfile)
	if pin == nil {
		t.Fatal("no ARG ENGINE_VERSION pin in Dockerfile")
	}
	project, outDir := t.TempDir(), t.TempDir()
	writeFiles(t, project, varianceProject)
	writeFiles(t, project, map[string]string{"bino.toml": "report-id = \"variance-test\"\nengine-version = \"" + string(pin[1]) + "\"\n"})

	root := newRootCommand()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"build", "--work-dir", project, "--out-dir", outDir, "--verify-numbers", "--no-graph"})
	if err := root.ExecuteContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(outDir, "report.values.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file numbervalues.File
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Components) != 2 {
		t.Fatalf("%d components, want 2: %s", len(file.Components), data)
	}

	want := map[string][2]float64{ // absolute, relative
		"Nord":  {30, 0.15},
		"West":  {-40, -0.4},
		"total": {-10, -10.0 / 300},
	}
	for i, ref := range []string{"pp1", "pl1"} {
		got := map[string]any{}
		for _, v := range file.Components[i].Values {
			row := v.Point["category"]
			if v.Point["row"] != "" {
				row = v.Point["row"]
			}
			got[row+" "+v.Key] = v.Value
		}
		for row, pair := range want {
			for j, key := range []string{"dac1_" + ref + "_pos", "drac1_" + ref + "_pos"} {
				if n, ok := got[row+" "+key].(float64); !ok || math.Abs(n-pair[j]) > 1e-9 {
					t.Errorf("%s %s = %v, want %v", row, key, got[row+" "+key], pair[j])
				}
			}
		}
	}
	if file.Check == nil || file.Check.Matched != 24 || file.Check.Matched != file.Check.Values {
		t.Errorf("check = %+v, differences = %+v", file.Check, file.Differences)
	}
}
