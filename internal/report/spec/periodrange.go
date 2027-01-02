package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"bino.bi/bino/internal/report/period"
)

// checkPeriods returns an error for each period of a DataSet that the schema
// takes and the period package does not: a range with "from" after "to". doc has
// passed the schema.
func checkPeriods(doc []byte) error {
	if !bytes.Contains(doc, []byte(`"period`)) {
		return nil
	}
	var root struct {
		Kind string `json:"kind"`
		Spec any    `json:"spec"`
	}
	if err := json.Unmarshal(doc, &root); err != nil {
		return err
	}
	var found []SchemaError
	check := func(path string, value any) {
		if _, err := period.Parse(value); err != nil {
			found = append(found, SchemaError{Field: path, Description: err.Error(), Context: path})
		}
	}
	var walk func(path string, node any, isDataSet bool)
	walk = func(path string, node any, isDataSet bool) {
		switch v := node.(type) {
		case []any:
			for i, item := range v {
				walk(fmt.Sprintf("%s.%d", path, i), item, isDataSet)
			}
		case map[string]any:
			if !isDataSet {
				for _, key := range slices.Sorted(maps.Keys(v)) {
					walk(path+"."+key, v[key], key == "dataset")
				}
				return
			}
			if value, ok := v["period"]; ok {
				check(path+".period", value)
			}
			names, _ := v["periods"].(map[string]any)
			for _, name := range slices.Sorted(maps.Keys(names)) {
				check(path+".periods."+name, names[name])
			}
		}
	}
	walk("spec", root.Spec, root.Kind == "DataSet")
	if len(found) == 0 {
		return nil
	}
	return &SchemaValidationError{Errors: found}
}
