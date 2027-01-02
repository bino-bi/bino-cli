package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"bino.bi/bino/internal/report/period"
)

// checkDataSets returns an error for each fault in a DataSet that the schema
// does not see and that is known without data: a period with "from" after "to",
// and those of CheckDerive and CheckMapping. doc has passed the schema.
func checkDataSets(doc []byte) error {
	if !bytes.Contains(doc, []byte(`"period`)) && !bytes.Contains(doc, []byte(`"derive"`)) && !bytes.Contains(doc, []byte(`"mapping"`)) {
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
			found = append(found, deriveFaults(path+".derive", v["derive"])...)
			if v["mapping"] != nil {
				found = append(found, mappingFaults(path, v)...)
			}
		}
	}
	walk("spec", root.Spec, root.Kind == "DataSet")
	if len(found) == 0 {
		return nil
	}
	return &SchemaValidationError{Errors: found}
}

// deriveFaults returns the faults of CheckDerive in the derive at path.
func deriveFaults(path string, value any) []SchemaError {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var derive map[string]DeriveDeclaration
	if json.Unmarshal(raw, &derive) != nil {
		return nil
	}
	var found []SchemaError
	for _, fault := range CheckDerive(derive) {
		field := path + "." + fault.Slot
		if fault.Field != "" {
			field += "." + fault.Field
		}
		found = append(found, SchemaError{Field: field, Description: fault.Message, Context: field})
	}
	return found
}

// mappingFaults returns the faults of CheckMapping in the DataSet at path.
func mappingFaults(path string, dataSet map[string]any) []SchemaError {
	raw, err := json.Marshal(dataSet)
	if err != nil {
		return nil
	}
	var ds InlineDataSet
	if json.Unmarshal(raw, &ds) != nil {
		return nil
	}
	var found []SchemaError
	_, faults := CheckMapping(ds)
	for _, fault := range faults {
		field := path + "." + fault.Path
		found = append(found, SchemaError{Field: field, Description: fault.Message, Context: field})
	}
	return found
}
