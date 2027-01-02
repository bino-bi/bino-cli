package dataset

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/pkg/duckdb"
)

// A wizard shows the rows of a mapping before anything is written, with the
// warnings and the faults of the build.
func TestPreviewMapping(t *testing.T) {
	dir := t.TempDir()
	csv := "Region;Monat;Version;Umsatz\nNord;2026-01;Ist;1.000,50\nNord;2026-01;Plan;1.100\nWest;2026-01;Hochrechnung;70\n"
	if err := os.WriteFile(filepath.Join(dir, "sales.csv"), []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	preview := func(where, mapping string) (*datasource.PreviewResult, error) {
		t.Helper()
		opts, err := duckdb.DefaultOptions()
		if err != nil {
			t.Fatal(err)
		}
		session, err := duckdb.OpenSession(t.Context(), opts)
		if err != nil {
			t.Fatal(err)
		}
		defer session.Close()
		var conditions, targets map[string]any
		if err := json.Unmarshal([]byte(where), &conditions); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(mapping), &targets); err != nil {
			t.Fatal(err)
		}
		return PreviewMapping(t.Context(), session, datasource.PreviewRequest{
			SpecJSON: json.RawMessage(`{"type":"csv","path":"sales.csv","locale":"de"}`), SourceName: "sales_csv", BaseDir: dir,
		}, conditions, targets)
	}

	const mapping = `{"category": "Region", "ac1": {"column": "Umsatz", "where": {"Version": "Ist"}}, "pl1": {"column": "Umsatz", "where": {"Version": "Plan"}}}`
	res, err := preview(`null`, mapping)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(res.Rows); got != "[map[ac1:1000.5 category:Nord categoryIndex:1 pl1:1100] map[ac1:<nil> category:West categoryIndex:2 pl1:<nil>]]" {
		t.Errorf("rows %s", got)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "1 row with Version = Hochrechnung is in no slot") {
		t.Errorf("warnings %q", res.Warnings)
	}
	if res, err := preview(`{"Version": ["Ist", "Plan"]}`, mapping); err != nil || len(res.Rows) != 1 || len(res.Warnings) != 0 {
		t.Errorf("with where: %+v, %v", res, err)
	}
	for bad, want := range map[string]string{
		`{"category": "Regoin"}`: `no column "Regoin", did you mean "Region"`,
		`{"ac1": "Region"}`:      "Nord",
		`{"ac1": {}}`:            "needs column",
	} {
		if _, err := preview(`null`, bad); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}
