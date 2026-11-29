package schema

import (
	"bytes"
	"os"
	"testing"
)

// The docs site serves a copy of the schema; it must not drift.
func TestFactSheetSchemaCopy(t *testing.T) {
	b, err := os.ReadFile("../../docs/public/schemas/factsheet.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, FactSheetSchemaBytes()) {
		t.Error("docs/public/schemas/factsheet.schema.json differs from internal/schema/jsonschema/factsheet.schema.json: copy it over")
	}
}

func TestValidateFactSheetRejectsOtherVersion(t *testing.T) {
	if err := ValidateFactSheet([]byte(`{"schema_version":2}`)); err == nil {
		t.Error("a sheet of another version validated")
	}
}
