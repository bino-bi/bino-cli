package schema

import "testing"

func TestValidate_ArtefactKindConstraint(t *testing.T) {
	onDataSet := func(constraint string) string {
		return `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: test_dataset
  constraints:
    - ` + constraint + `
spec:
  query: SELECT 1
`
	}
	onChild := func(constraint string) string {
		return `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: test_page
spec:
  children:
    - kind: Text
      ref: header_text
      metadata:
        constraints:
          - ` + constraint + `
`
	}

	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{name: "string form equals", yaml: onDataSet("artefactKind==report")},
		{name: "string form not-in", yaml: onDataSet("artefactKind not-in [screenshot]")},
		{name: "object form", yaml: onDataSet("{field: artefactKind, operator: \"==\", value: report}")},
		{name: "child string form", yaml: onChild("artefactKind==report")},
		{name: "child object form", yaml: onChild("{field: artefactKind, operator: in, value: [report, document]}")},
		{name: "longer name refused", yaml: onDataSet("artefactKindx==report"), wantErr: true},
		{name: "prefix refused", yaml: onDataSet("artefact==report"), wantErr: true},
		{name: "object form longer name refused", yaml: onDataSet("{field: artefactKindx, operator: \"==\", value: report}"), wantErr: true},
		{name: "child longer name refused", yaml: onChild("artefactKindx==report"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr && err == nil {
				t.Errorf("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}
