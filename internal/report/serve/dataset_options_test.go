package serve

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

func loadOptionDocs(t *testing.T, query string) (string, []config.Document) {
	t.Helper()
	return loadDataSets(t, map[string]string{"cities": query})
}

func loadDataSets(t *testing.T, queries map[string]string) (string, []config.Document) {
	t.Helper()
	workdir := t.TempDir()
	for name, query := range queries {
		yaml := "apiVersion: bino.bi/v1alpha1\nkind: DataSet\nmetadata:\n  name: " + name + "\nspec:\n  query: " + query + "\n"
		if err := os.WriteFile(filepath.Join(workdir, name+".yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := config.LoadDir(context.Background(), workdir)
	if err != nil {
		t.Fatalf("load docs: %v", err)
	}
	return workdir, docs
}

// Two params on one DataSet each get their own option list.
func TestResolveDatasetOptions_SharedDataset(t *testing.T) {
	workdir, docs := loadOptionDocs(t, "SELECT 'Berlin' AS id, 'Berlin (DE)' AS name")
	route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{
		{Name: "from", Type: "select", Options: &config.LiveQueryParamOptions{Dataset: "cities", ValueColumn: "id"}},
		{Name: "to", Type: "select", Options: &config.LiveQueryParamOptions{Dataset: "cities", ValueColumn: "id", LabelColumn: "name"}},
	}}

	got := ResolveDatasetOptions(context.Background(), workdir, docs, nil, route, nil)

	if len(got.Failed) != 0 {
		t.Errorf("failed = %v, want none", got.Failed)
	}
	want := map[string]QueryParamOptionItem{
		"from": {Value: "Berlin", Label: "Berlin"},
		"to":   {Value: "Berlin", Label: "Berlin (DE)"},
	}
	for name, item := range want {
		if items := got.Items[name]; len(items) != 1 || items[0] != item {
			t.Errorf("%s options = %v, want [%v]", name, items, item)
		}
	}
}

// A failing options query is reported, not shown as an empty list.
func TestResolveDatasetOptions_QueryFails(t *testing.T) {
	workdir, docs := loadOptionDocs(t, "SELECT * FROM no_such_table")
	route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{
		{Name: "from", Type: "select", Options: &config.LiveQueryParamOptions{Dataset: "cities", ValueColumn: "id"}},
		{Name: "to", Type: "select", Options: &config.LiveQueryParamOptions{Dataset: "cities", ValueColumn: "id"}},
		{Name: "region", Type: "select", Options: &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "EU"}}}},
	}}

	got := ResolveDatasetOptions(context.Background(), workdir, docs, nil, route, nil)

	if !got.Failed["from"] || !got.Failed["to"] || got.Failed["region"] {
		t.Errorf("failed = %v, want from and to", got.Failed)
	}
	js := string(buildQueryParamsJSON(route, got))
	if want := `"name":"from","type":"select","required":true,"options":{},"optionsFailed":true`; !strings.Contains(js, want) {
		t.Errorf("query params JSON %s does not contain %s", js, want)
	}
}

// A broken DataSet that no option reads does not mark the options as failed.
func TestResolveDatasetOptions_OtherDatasetFails(t *testing.T) {
	workdir, docs := loadDataSets(t, map[string]string{
		"cities": "SELECT 'Berlin' AS id",
		"sales":  "SELECT * FROM no_such_table",
	})
	route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{
		{Name: "from", Type: "select", Options: &config.LiveQueryParamOptions{Dataset: "cities", ValueColumn: "id"}},
	}}

	got := ResolveDatasetOptions(context.Background(), workdir, docs, nil, route, nil)

	if got.Failed["from"] {
		t.Errorf("from marked failed, failed = %v", got.Failed)
	}
	if items := got.Items["from"]; len(items) != 1 || items[0].Value != "Berlin" {
		t.Errorf("from options = %v, want [Berlin]", items)
	}
}

// An option keeps a number as the query returned it.
func TestResolveDatasetOptions_Numbers(t *testing.T) {
	workdir, docs := loadOptionDocs(t, "SELECT id, id AS name, id::DOUBLE AS amount, 0.5::DOUBLE AS share FROM (VALUES (4711000001), (4711000002)) v(id) ORDER BY id")
	option := func(value, label string) *config.LiveQueryParamOptions {
		return &config.LiveQueryParamOptions{Dataset: "cities", ValueColumn: value, LabelColumn: label}
	}
	route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{
		{Name: "customer", Type: "select", Options: option("id", "name")},
		{Name: "amount", Type: "select", Options: option("amount", "share")},
	}}

	got := ResolveDatasetOptions(context.Background(), workdir, docs, nil, route, nil)

	want := map[string][]QueryParamOptionItem{
		"customer": {{Value: "4711000001", Label: "4711000001"}, {Value: "4711000002", Label: "4711000002"}},
		"amount":   {{Value: "4711000001", Label: "0.5"}, {Value: "4711000002", Label: "0.5"}},
	}
	for name, items := range want {
		if !slices.Equal(got.Items[name], items) {
			t.Errorf("%s options = %v, want %v", name, got.Items[name], items)
		}
	}
}
