package lint

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// dataSourceOptionTypes maps a reader option to the DataSource types that use it.
var dataSourceOptionTypes = map[string][]string{
	"columnNames":      {"csv"},
	"columns":          {"csv"},
	"dateFormat":       {"csv"},
	"decimalSeparator": {"csv"},
	"delimiter":        {"csv"},
	"header":           {"csv", "excel"},
	"locale":           {"csv"},
	"range":            {"excel"},
	"sheet":            {"excel"},
	"skipRows":         {"csv", "excel"},
	"thousands":        {"csv"},
}

var dataSourceTypes = []string{"csv", "excel", "parquet", "inline", "postgres_query", "mysql_query", "gateway"}

// dataSourceOptionUnused reports reader options that the type of the DataSource ignores.
var dataSourceOptionUnused = Rule{
	ID:   "datasource-option-unused",
	Name: "DataSource Option Unused",
	Description: "The reader options of a DataSource work only with some types: 'sheet' and 'range' with 'excel', " +
		"'header' and 'skipRows' with 'csv' and 'excel', the other ones with 'csv'.",
	Check: func(_ context.Context, docs []Document) []Finding {
		var findings []Finding
		for _, doc := range docs {
			if doc.Kind != "DataSource" {
				continue
			}
			var payload struct {
				Metadata struct {
					Annotations map[string]string `json:"annotations"`
				} `json:"metadata"`
				Spec map[string]json.RawMessage `json:"spec"`
			}
			if err := json.Unmarshal(doc.Raw, &payload); err != nil {
				continue // Schema validation reports malformed documents.
			}
			var sourceType string
			if err := json.Unmarshal(payload.Spec["type"], &sourceType); err != nil || !slices.Contains(dataSourceTypes, sourceType) {
				continue
			}

			position, path := doc.Position, "spec"
			if position < 0 { // an inline definition: point at the document that holds it
				position, _ = strconv.Atoi(payload.Metadata.Annotations["bino.bi/source-position"]) //nolint:errcheck // 0 means unknown
				path = payload.Metadata.Annotations["bino.bi/source-path"]
			}
			for _, option := range slices.Sorted(maps.Keys(dataSourceOptionTypes)) {
				types := dataSourceOptionTypes[option]
				if _, set := payload.Spec[option]; !set || slices.Contains(types, sourceType) {
					continue
				}
				users := "type " + types[0] + " uses"
				if len(types) > 1 {
					users = "types " + strings.Join(types, " and ") + " use"
				}
				findings = append(findings, Finding{
					RuleID:  "datasource-option-unused",
					Message: fmt.Sprintf("'%s' has no effect on 'type: %s'; only %s it", option, sourceType, users),
					File:    doc.File,
					DocIdx:  position,
					Path:    joinLintPath(path, option),
				})
			}
		}
		return findings
	},
}
