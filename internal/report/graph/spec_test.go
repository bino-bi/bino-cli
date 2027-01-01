package graph

import (
	"testing"

	"bino.bi/bino/internal/schema/schematest"
)

func TestDataSetSpec_HasEveryField(t *testing.T) {
	schematest.CheckFields(t, "dataSetSpec", dataSetSpec{})
}
