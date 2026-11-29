package schema

import (
	"bytes"
	_ "embed"
	"fmt"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed jsonschema/factsheet.schema.json
var factSheetSchema []byte

// FactSheetSchemaBytes returns the JSON Schema of the build fact sheet.
func FactSheetSchemaBytes() []byte {
	return factSheetSchema
}

var (
	factSheetOnce      sync.Once
	factSheetSchObj    *jsonschema.Schema
	errFactSheetSchema error
)

// ValidateFactSheet checks a fact sheet file against its schema.
func ValidateFactSheet(data []byte) error {
	factSheetOnce.Do(func() {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(factSheetSchema))
		if err != nil {
			errFactSheetSchema = err
			return
		}
		c := jsonschema.NewCompiler()
		c.AssertFormat()
		const url = "https://cli.bino.bi/schemas/factsheet.schema.json"
		if err := c.AddResource(url, doc); err != nil {
			errFactSheetSchema = err
			return
		}
		factSheetSchObj, errFactSheetSchema = c.Compile(url)
	})
	if errFactSheetSchema != nil {
		return fmt.Errorf("compile fact sheet schema: %w", errFactSheetSchema)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("parse fact sheet: %w", err)
	}
	return factSheetSchObj.Validate(inst)
}
