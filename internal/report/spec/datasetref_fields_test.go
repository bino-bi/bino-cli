package spec

import (
	"testing"

	"bino.bi/bino/internal/schema/schematest"
)

// An inline DataSet is written back from this struct.
func TestInlineDataSet_HasEveryField(t *testing.T) {
	schematest.CheckFields(t, "inlineDataSetSpec", InlineDataSet{})
}
