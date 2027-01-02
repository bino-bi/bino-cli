package lint

import (
	"context"
	"strings"
	"testing"

	"bino.bi/bino/pkg/duckdb"
)

func TestDatasetDeriveConflict(t *testing.T) {
	decl := map[string]any{"from": "ac1", "shift": "1 year", "grain": "month"}

	t.Run("slot in both maps is reported once with its path", func(t *testing.T) {
		docs := []Document{{
			File: "ds.yaml", Kind: "DataSet", Name: "sales",
			Raw: rawDoc("DataSet", "sales", map[string]any{
				"query":  "SELECT 1",
				"derive": map[string]any{"pp1": decl, "pp2": decl},
				"assert": map[string]any{"pp2": decl, "pp3": decl},
			}),
		}}
		findings := datasetDeriveConflict.Check(context.Background(), docs)
		if len(findings) != 1 {
			t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
		}
		f := findings[0]
		if f.RuleID != "dataset-derive-conflict" || f.Path != "spec.assert.pp2" {
			t.Errorf("unexpected finding %+v", f)
		}
		want := "slot pp2 is declared in both 'derive' and 'assert'; derive it or assert it, not both"
		if f.Message != want {
			t.Errorf("message = %q, want %q", f.Message, want)
		}
	})

	t.Run("disjoint maps are fine", func(t *testing.T) {
		docs := []Document{{
			Kind: "DataSet", Name: "sales",
			Raw: rawDoc("DataSet", "sales", map[string]any{
				"query":  "SELECT 1",
				"derive": map[string]any{"pp1": decl},
				"assert": map[string]any{"pp2": decl},
			}),
		}}
		if findings := datasetDeriveConflict.Check(context.Background(), docs); len(findings) != 0 {
			t.Fatalf("expected 0 findings, got %+v", findings)
		}
	})
}

func TestReservedNamePrefix(t *testing.T) {
	docs := []Document{
		{Kind: "DataSet", Name: "bino_sales", Raw: rawDoc("DataSet", "bino_sales", map[string]any{"query": "SELECT 1"})},
		{Kind: "DataSource", Name: "_bino_ds_x", Raw: rawDoc("DataSource", "_bino_ds_x", map[string]any{"type": "csv"})},
		{Kind: "DataSet", Name: "sales", Raw: rawDoc("DataSet", "sales", map[string]any{"query": "SELECT 1"})},
		{Kind: "Table", Name: "bino_table", Raw: rawDoc("Table", "bino_table", nil)},
		{Kind: "DataSet", Name: "_bino_generated", Labels: map[string]string{"bino.bi/generated": "true"},
			Raw: rawDoc("DataSet", "_bino_generated", map[string]any{"query": "SELECT 1"})},
	}
	findings := reservedNamePrefix.Check(context.Background(), docs)
	if len(findings) != 2 {
		t.Fatalf("expected 2 findings, got %d: %+v", len(findings), findings)
	}
	if findings[0].Message != `DataSet name "bino_sales" starts with the reserved prefix "bino_"; choose another name` {
		t.Errorf("unexpected message %q", findings[0].Message)
	}
	if findings[1].Path != "metadata.name" || findings[1].RuleID != "reserved-name-prefix" {
		t.Errorf("unexpected finding %+v", findings[1])
	}
}

func TestReservedNamePrefix_PluginMacros(t *testing.T) {
	// Not parallel: sets the process-wide plugin macros.
	ctx := context.Background()
	docs := []Document{
		{Kind: "DataSet", Name: "stats_sales", Raw: rawDoc("DataSet", "stats_sales", map[string]any{"query": "SELECT 1"})},
		{Kind: "DataSet", Name: "statistics", Raw: rawDoc("DataSet", "statistics", map[string]any{"query": "SELECT 1"})},
	}
	if findings := reservedNamePrefix.Check(ctx, docs); len(findings) != 0 {
		t.Fatalf("no plugin registers macros, got %+v", findings)
	}

	t.Cleanup(func() { _ = duckdb.SetPluginMacros(ctx, nil) })
	if err := duckdb.SetPluginMacros(ctx, []duckdb.PluginMacro{
		{Plugin: "stats", Name: "stats_twice", SQL: "CREATE OR REPLACE MACRO stats_twice(x) AS x * 2"},
	}); err != nil {
		t.Fatal(err)
	}
	findings := reservedNamePrefix.Check(ctx, docs)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	want := `DataSet name "stats_sales" starts with "stats_", which is reserved for the DuckDB macros of plugin "stats"; choose another name`
	if findings[0].Message != want || findings[0].RuleID != "reserved-name-prefix" || findings[0].Path != "metadata.name" {
		t.Errorf("unexpected finding %+v", findings[0])
	}
}

func TestDatasetDeriveWithoutPeriod(t *testing.T) {
	derive := map[string]any{"pp1": map[string]any{"from": "ac1", "shift": "1 year", "grain": "month"}}
	dataSet := func(extra map[string]any) Document {
		spec := map[string]any{"query": "SELECT 1", "derive": derive}
		for k, v := range extra {
			spec[k] = v
		}
		return Document{File: "ds.yaml", Position: 1, Kind: "DataSet", Name: "sales", Raw: rawDoc("DataSet", "sales", spec)}
	}
	doc := func(kind, name string, spec map[string]any) Document {
		return Document{Kind: kind, Name: name, Raw: rawDoc(kind, name, spec)}
	}
	child := func(kind, ref string, spec map[string]any) Document {
		c := map[string]any{"kind": kind, "spec": spec}
		if ref != "" {
			c["ref"] = ref
		}
		return doc("LayoutPage", "page", map[string]any{"children": []any{c}})
	}
	table := doc("Table", "t", map[string]any{"dataset": "sales"})
	tests := []struct {
		name string
		docs []Document
		hint bool
	}{
		{"nothing limits the date", []Document{dataSet(nil), table}, true},
		{"no component reads it", []Document{dataSet(nil)}, false},
		{"period", []Document{dataSet(map[string]any{"period": "ytd"}), table}, false},
		{"periods", []Document{dataSet(map[string]any{"periods": map[string]any{"A": 2026}}), table}, false},
		{"no derive", []Document{doc("DataSet", "sales", map[string]any{"query": "SELECT 1"}), table}, false},
		{"filter on the date", []Document{dataSet(nil), doc("Table", "t", map[string]any{"dataset": "sales", "filter": "[Date] >= '2026-01-01'"})}, false},
		{"filter of an inline component", []Document{dataSet(nil), child("ChartTime", "", map[string]any{"dataset": "sales", "filter": "YEAR(date) = 2026"})}, false},
		{"filter at a ref", []Document{dataSet(nil), table, child("Table", "t", map[string]any{"filter": "date > '2026'"})}, false},
		{"filter of a panel", []Document{dataSet(nil), doc("SmallMultiple", "s", map[string]any{"dataset": "sales", "filter": "date > '2026'",
			"base": map[string]any{"kind": "ChartTime", "spec": map[string]any{}}, "panels": map[string]any{"by": "category"}})}, false},
		{"filter on something else", []Document{dataSet(nil), doc("Table", "t", map[string]any{"dataset": "sales", "filter": "update = 1"})}, true},
		{"filter of another dataset", []Document{dataSet(nil), table, doc("Table", "o", map[string]any{"dataset": "other", "filter": "date > '2026'"})}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := datasetDeriveWithoutPeriod.Check(context.Background(), tt.docs)
			if !tt.hint {
				if len(findings) != 0 {
					t.Errorf("findings %+v, want none", findings)
				}
				return
			}
			if len(findings) != 1 {
				t.Fatalf("findings %+v, want one", findings)
			}
			f := findings[0]
			if f.RuleID != "dataset-derive-without-period" || f.Severity != "info" || f.Path != "spec.derive" || f.File != "ds.yaml" || f.DocIdx != 1 ||
				!strings.Contains(f.Message, "period: latest month") || !IsHint(f) {
				t.Errorf("finding %+v", f)
			}
		})
	}
}

// A hint about a running total says something else than the one about a prior
// period: the earlier months are in it already.
func TestDatasetDeriveWithoutPeriod_Sums(t *testing.T) {
	docs := []Document{
		{File: "ds.yaml", Kind: "DataSet", Name: "sales", Raw: rawDoc("DataSet", "sales", map[string]any{"query": "SELECT 1",
			"derive": map[string]any{"ac2": map[string]any{"from": "ac1", "cumulate": "year", "grain": "quarter"}}})},
		{File: "t.yaml", Kind: "Table", Name: "t", Raw: rawDoc("Table", "t", map[string]any{"dataset": "sales"})},
	}
	findings := datasetDeriveWithoutPeriod.Check(context.Background(), docs)
	if len(findings) != 1 || !strings.Contains(findings[0].Message, "a table adds up the sums of all periods") {
		t.Errorf("findings = %+v", findings)
	}
}
