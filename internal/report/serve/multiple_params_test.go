package serve

import (
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

// A param with multiple takes a repeated name. The same choice is always the
// same list, whatever the order in the address.
func TestValidateAndMergeQueryParams_Multiple(t *testing.T) {
	items := &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "FR", Label: "France"}, {Value: "DE", Label: "Germany"}, {Value: "IT"}}}
	dataSet := &config.LiveQueryParamOptions{Dataset: "regions", ValueColumn: "region"}
	many := func(n int) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, "&P=%d", i)
		}
		return b.String()
	}
	const missing, sent = true, false
	tests := []struct {
		name, query string
		param       config.LiveQueryParamSpec
		want        []string
		missing     bool
		invalid     *InvalidParam
	}{
		{"by text", "P=b&P=a&P=B", config.LiveQueryParamSpec{Options: dataSet}, []string{"B", "a", "b"}, sent, nil},
		{"in the order of the items", "P=IT&P=DE&P=FR", config.LiveQueryParamSpec{Options: items}, []string{"FR", "DE", "IT"}, sent, nil},
		{"each value once", "P=b&P=a&P=b", config.LiveQueryParamSpec{Options: dataSet}, []string{"a", "b"}, sent, nil},
		{"one value", "P=a", config.LiveQueryParamSpec{Options: dataSet}, []string{"a"}, sent, nil},
		{"spaces and quotes stay", "P=+O'Brien+", config.LiveQueryParamSpec{Options: dataSet}, []string{" O'Brien "}, sent, nil},
		{"no options", "P=b&P=a", config.LiveQueryParamSpec{}, []string{"a", "b"}, sent, nil},
		{"an empty value next to others", "P=&P=a&P=", config.LiveQueryParamSpec{Options: dataSet, Optional: true}, []string{"a"}, sent, nil},
		{"nothing chosen", "P=", config.LiveQueryParamSpec{Options: dataSet, Optional: true}, []string{""}, sent, nil},
		{"nothing chosen instead of the default", "P=", config.LiveQueryParamSpec{Options: items, Optional: true, Defaults: []string{"DE"}}, []string{""}, sent, nil},
		{"empty, not optional", "P=", config.LiveQueryParamSpec{Options: dataSet, Defaults: []string{"b", "a"}}, []string{"a", "b"}, sent, nil},
		{"empty, required", "P=", config.LiveQueryParamSpec{Options: dataSet}, nil, missing, nil},
		{"not sent, required", "", config.LiveQueryParamSpec{Options: dataSet}, nil, missing, nil},
		{"not sent, optional", "", config.LiveQueryParamSpec{Options: dataSet, Optional: true}, nil, sent, nil},
		{"default", "", config.LiveQueryParamSpec{Options: items, Defaults: []string{"DE", "FR", "DE"}}, []string{"FR", "DE"}, sent, nil},
		{"empty default", "", config.LiveQueryParamSpec{Options: items, Defaults: []string{""}}, []string{""}, sent, nil},
		{"a wrong value", "P=DE&P=US&P=XX", config.LiveQueryParamSpec{Options: items}, nil, missing,
			&InvalidParam{Name: "P", Value: "US", Reason: `Choose values from the list. "US" is not one of them.`}},
		{"a character that is not allowed", "P=a&P=a%00b", config.LiveQueryParamSpec{Options: dataSet}, nil, missing,
			&InvalidParam{Name: "P", Value: "a\x00b", Reason: `Choose values from the list. "a\x00b" is not one of them.`}},
		{"201 values", many(201), config.LiveQueryParamSpec{Options: dataSet}, nil, missing,
			&InvalidParam{Name: "P", Value: "201 values", Reason: "Choose at most 200 values."}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.param.Name, tt.param.Type, tt.param.Multiple = "P", "select", true
			query, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatal(err)
			}
			got := ValidateAndMergeQueryParams(config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{tt.param}}, query)
			if got.IsValid() == tt.missing {
				t.Errorf("missing = %q, want missing: %v", got.MissingNames, tt.missing)
			}
			if tt.invalid != nil && !reflect.DeepEqual(got.Invalid, []InvalidParam{*tt.invalid}) || tt.invalid == nil && got.Invalid != nil {
				t.Errorf("invalid = %+v, want %+v", got.Invalid, tt.invalid)
			}
			if value := got.Values.Sent["P"]; !reflect.DeepEqual(value.List, tt.want) {
				t.Errorf("values = %q, want %q", value.List, tt.want)
			}
			if tt.invalid == nil && got.Params["P"] != strings.Join(tt.want, "\x00") {
				t.Errorf("cache key = %q", got.Params["P"])
			}
		})
	}

	t.Run("200 values", func(t *testing.T) {
		query, err := url.ParseQuery(many(200))
		if err != nil {
			t.Fatal(err)
		}
		route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{{Name: "P", Type: "select", Multiple: true, Options: dataSet}}}
		if got := ValidateAndMergeQueryParams(route, query); !got.IsValid() || len(got.Values.Sent["P"].List) != 200 {
			t.Errorf("invalid = %+v, %d values", got.Invalid, len(got.Values.Sent["P"].List))
		}
	})
	t.Run("labels", func(t *testing.T) {
		route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{{Name: "P", Type: "select", Multiple: true, Options: items, Defaults: []string{"DE"}}}}
		got := ValidateAndMergeQueryParams(route, url.Values{"P": {"IT", "FR"}}).Values
		want := config.QueryValues{
			Sent:      map[string]config.QueryValue{"P": config.ListValue([]string{"FR", "IT"}, true), "P_LABEL": config.ListValue([]string{"France", "IT"}, true)},
			Defaults:  map[string]string{"P": "DE", "P_LABEL": "Germany"},
			RangeEnds: map[string]string{},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("values = %+v, want %+v", got, want)
		}
	})
}

// The panel gets the default as a list, and whether a request can choose nothing.
func TestBuildQueryParamsJSON_Multiple(t *testing.T) {
	items := &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "DE"}}}
	route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{
		{Name: "A", Type: "select", Multiple: true, Defaults: []string{"DE"}, Options: items},
		{Name: "B", Type: "select", Multiple: true, Optional: true, Options: items},
		{Name: "C", Type: "select", Multiple: true, Options: items},
	}}
	var got []struct {
		Default                        *string
		Multiple, Required, AllowEmpty bool
		Defaults                       []string
	}
	if err := json.Unmarshal(buildQueryParamsJSON(route, DatasetOptions{}), &got); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"<nil> [DE] multiple:true required:false empty:false", "<nil> [] multiple:true required:false empty:true", "<nil> [] multiple:true required:true empty:false"} {
		if text := fmt.Sprintf("%v %v multiple:%v required:%v empty:%v", got[i].Default, got[i].Defaults, got[i].Multiple, got[i].Required, got[i].AllowEmpty); text != want {
			t.Errorf("param %d: %s, want %s", i, text, want)
		}
	}
}
