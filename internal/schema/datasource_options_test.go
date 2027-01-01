package schema

import (
	"fmt"
	"strings"
	"testing"
)

// TestValidate_DataSourceReaderOptions checks the option rules in both copies
// of the DataSource spec: the document and the one inside a DataSet.
func TestValidate_DataSourceReaderOptions(t *testing.T) {
	const document = `
apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata: { name: src }
spec: %s
`
	const inline = `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata: { name: rows }
spec:
  source: %s
`
	tests := []struct {
		name    string
		spec    string
		wantErr string // "" means valid
	}{
		{"csv types", `{type: csv, path: a.csv, columns: {a: INTEGER}}`, ""},
		{"csv names and types", `{type: csv, path: a.csv, header: false, columnNames: [a], columns: {a: INTEGER}}`, ""},
		{"csv new names for a header", `{type: csv, path: a.csv, columnNames: [a], columns: {a: INTEGER}}`, ""},
		{"csv types without names or header", `{type: csv, path: a.csv, header: false, columns: {a: INTEGER}}`, "columnNames"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for copyName, manifest := range map[string]string{"document": document, "inline": inline} {
				err := Validate([]byte(fmt.Sprintf(manifest, tt.spec)))
				if tt.wantErr == "" {
					if err != nil {
						t.Errorf("%s: %v", copyName, err)
					}
					continue
				}
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("%s: error = %v, want it to contain %q", copyName, err, tt.wantErr)
				}
			}
		})
	}
}
