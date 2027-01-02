package schema_test

import (
	"encoding/json"
	"testing"

	"bino.bi/bino/internal/report/period"
	"bino.bi/bino/internal/schema"
	"bino.bi/bino/internal/schema/schematest"
)

func TestDataSetSpec_HasEveryField(t *testing.T) {
	schematest.CheckFields(t, "dataSetSpec", schema.DataSetSpec{})
	schematest.CheckFields(t, "inlineDataSetSpec", schema.DataSetSpec{})
	schematest.CheckFields(t, "shiftDeclaration", schema.ShiftDeclaration{})
	schematest.CheckFields(t, "deriveDeclaration", schema.DeriveDeclaration{})
}

// The schema takes the same texts for a period as the code that reads them.
func TestReportingPeriod_PatternIsTheGrammar(t *testing.T) {
	var doc struct {
		Defs map[string]struct {
			Pattern string `json:"pattern"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(schema.DocumentSchemaBytes(), &doc); err != nil {
		t.Fatal(err)
	}
	for def, pattern := range map[string]string{"reportingPeriod": period.TextPattern, "fixedPeriod": period.FixedPattern} {
		if got, want := doc.Defs[def].Pattern, "^("+pattern+")$"; got != want {
			t.Errorf("pattern of %s is %s, want %s", def, got, want)
		}
	}
}
