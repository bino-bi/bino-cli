package schema_test

import (
	"testing"

	"bino.bi/bino/internal/schema"
	"bino.bi/bino/internal/schema/schematest"
)

func TestDataSetSpec_HasEveryField(t *testing.T) {
	schematest.CheckFields(t, "dataSetSpec", schema.DataSetSpec{})
	schematest.CheckFields(t, "inlineDataSetSpec", schema.DataSetSpec{})
}
