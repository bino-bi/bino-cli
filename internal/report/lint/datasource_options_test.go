package lint

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestDataSourceOptionUnused(t *testing.T) {
	source := func(spec string) Document {
		return Document{File: "a.yaml", Position: 2, Kind: "DataSource", Name: "src", Raw: json.RawMessage(`{"spec": ` + spec + `}`)}
	}
	tests := []struct {
		name string
		doc  Document
		want []string // paths
	}{
		{"csv with its options", source(`{"type": "csv", "path": "a.csv", "delimiter": ";", "header": true, "skipRows": 1, "thousands": ".",
			"decimalSeparator": ",", "dateFormat": "%d.%m.%Y", "columnNames": ["a"], "columns": {"a": "DATE"}}`), nil},
		{"excel with its options", source(`{"type": "excel", "path": "a.xlsx", "sheet": "S", "range": "A1:B2", "header": false}`), nil},
		{"excel with skipRows", source(`{"type": "excel", "path": "a.xlsx", "skipRows": 2}`), nil},
		{"excel with CSV options", source(`{"type": "excel", "path": "a.xlsx", "delimiter": ";", "thousands": ".", "decimalSeparator": ",",
			"dateFormat": "%d.%m.%Y", "columnNames": ["a"], "columns": {"a": "DATE"}}`),
			[]string{"spec.columnNames", "spec.columns", "spec.dateFormat", "spec.decimalSeparator", "spec.delimiter", "spec.thousands"}},
		{"csv with a locale", source(`{"type": "csv", "path": "a.csv", "locale": "de"}`), nil},
		{"excel with a locale", source(`{"type": "excel", "path": "a.xlsx", "locale": "de"}`), []string{"spec.locale"}},
		{"csv with Excel options", source(`{"type": "csv", "path": "a.csv", "sheet": "S", "range": "A1:B2"}`), []string{"spec.range", "spec.sheet"}},
		{"parquet", source(`{"type": "parquet", "path": "a.parquet", "header": true, "skipRows": 1, "columns": {"a": "DATE"}}`),
			[]string{"spec.columns", "spec.header", "spec.skipRows"}},
		{"query", source(`{"type": "postgres_query", "query": "SELECT 1", "connection": {}, "dateFormat": "%Y"}`), []string{"spec.dateFormat"}},
		{"unknown type", source(`{"type": "crm", "header": true}`), nil},
		{"inline source of a DataSet", Document{
			File: "b.yaml", Position: -1, Kind: "DataSource", Name: "_inline_datasource_1",
			Raw: json.RawMessage(`{"metadata": {"annotations": {"bino.bi/source-position": "3", "bino.bi/source-path": "spec.source"}},
				"spec": {"type": "excel", "path": "a.xlsx", "delimiter": ";"}}`),
		}, []string{"spec.source.delimiter"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, f := range dataSourceOptionUnused.Check(context.Background(), []Document{tt.doc}) {
				got = append(got, f.Path)
				if want := max(tt.doc.Position, 3); tt.doc.Position < 0 && f.DocIdx != want {
					t.Errorf("DocIdx = %d, want %d", f.DocIdx, want)
				}
				if f.Severity != "" {
					t.Errorf("severity = %q, want the default (warning)", f.Severity)
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("paths = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDataSourceOptionUnusedMessage(t *testing.T) {
	doc := Document{Kind: "DataSource", Name: "src", Raw: json.RawMessage(`{"spec": {"type": "parquet", "delimiter": ";", "header": true}}`)}
	findings := dataSourceOptionUnused.Check(context.Background(), []Document{doc})
	if len(findings) != 2 {
		t.Fatalf("findings = %v, want 2", findings)
	}
	for i, want := range []string{"'delimiter' has no effect on 'type: parquet'; only type csv uses it", "'header' has no effect on 'type: parquet'; only types csv and excel use it"} {
		if !strings.Contains(findings[i].Message, want) {
			t.Errorf("message = %q, want %q in it", findings[i].Message, want)
		}
	}
}
