package dataset

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/spec"
)

func TestUndecidedNames(t *testing.T) {
	doc := func(kind, name, specJSON, constraint string) config.Document {
		d := config.Document{Kind: kind, Name: name, Raw: json.RawMessage(`{"spec":` + specJSON + `}`)}
		if constraint != "" {
			c, err := spec.ParseConstraint(constraint)
			if err != nil {
				t.Fatal(err)
			}
			d.Constraints = []*spec.Constraint{c}
		}
		return d
	}
	const a, b = "labels.customer==a", "labels.customer==b"
	docs := []config.Document{
		doc("DataSource", "raw", `{}`, a),
		doc("DataSource", "raw", `{}`, b),
		doc("DataSource", "single", `{}`, a),
		doc("DataSet", "by_query", `{"query":"SELECT * FROM \"raw\""}`, ""),
		doc("DataSet", "by_query_upper", `{"query":"SELECT * FROM RAW"}`, ""),
		doc("DataSet", "by_prql", `{"prql":"from raw"}`, ""),
		doc("DataSet", "by_source", `{"source":"raw"}`, ""),
		doc("DataSet", "by_dependency", `{"query":"SELECT * FROM query_table('raw')","dependencies":["raw"]}`, ""),
		doc("DataSet", "column_only", `{"query":"SELECT raw FROM single"}`, ""),
		doc("Text", "", `{}`, a),
		doc("Text", "", `{}`, b),
		// Decided names: config.ValidateArtefactNames reports them.
		doc("Tree", "twice", `{}`, "mode==serve"),
		doc("Tree", "twice", `{}`, ""),
	}

	got := UndecidedNames(docs, &spec.ConstraintContext{Mode: spec.ModeServe, KeepUnknown: true})
	want := []string{"DataSet:by_dependency", "DataSet:by_prql", "DataSet:by_query", "DataSet:by_query_upper", "DataSet:by_source", "DataSource:raw"}
	if keys := slices.Sorted(maps.Keys(got)); !slices.Equal(keys, want) {
		t.Errorf("UndecidedNames() = %v, want %v", keys, want)
	}
	if got := UndecidedNames(docs, &spec.ConstraintContext{Mode: spec.ModeServe}); got != nil {
		t.Errorf("UndecidedNames() without KeepUnknown = %v, want none", got)
	}
}
