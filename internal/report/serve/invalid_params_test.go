package serve

import (
	"net/url"
	"slices"
	"testing"

	"bino.bi/bino/internal/report/config"
)

// The reason is a text for the reader of the page. It names the rule of the
// parameter.
func TestInvalidParams_Reason(t *testing.T) {
	limits := func(lo, hi *float64) *config.LiveQueryParamOptions {
		return &config.LiveQueryParamOptions{Min: lo, Max: hi}
	}
	lo, hi := 0.5, 1000000.0
	items := &config.LiveQueryParamOptions{Items: []config.LiveQueryParamOptionItem{{Value: "EU"}}}
	for _, tt := range []struct {
		name, query   string
		param         config.LiveQueryParamSpec
		value, reason string // no reason when the value is allowed
	}{
		{"number", "P=ten", config.LiveQueryParamSpec{Type: "number"}, "ten", "Enter a number."},
		{"number with a min", "P=0", config.LiveQueryParamSpec{Type: "number", Options: limits(&lo, nil)}, "0", "Enter a number of at least 0.5."},
		{"number with a max", "P=1000001", config.LiveQueryParamSpec{Type: "number", Options: limits(nil, &hi)}, "1000001", "Enter a number of at most 1000000."},
		{"number with both", "P=ten", config.LiveQueryParamSpec{Type: "number", Options: limits(&lo, &hi)}, "ten", "Enter a number from 0.5 to 1000000."},
		{"first of two values", "P=a&P=5", config.LiveQueryParamSpec{Type: "number"}, "a", "Enter a number."},
		{"range, lower end", "P=a&P_max=b", config.LiveQueryParamSpec{Type: "number_range"}, "a", "Enter a number."},
		{"range, upper end", "P=1&P_max=b", config.LiveQueryParamSpec{Type: "number_range"}, "b", "Enter a number."},
		{"range, ends in the wrong order", "P=9&P_max=1", config.LiveQueryParamSpec{Type: "number_range"}, "9 to 1", "The first number must not be greater than the second one."},
		{"date", "P=soon", config.LiveQueryParamSpec{Type: "date"}, "soon", "Enter a date, for example 2026-12-31."},
		{"date and time", "P=soon", config.LiveQueryParamSpec{Type: "date_time"}, "soon", "Enter a date and a time, for example 2026-12-31T14:30."},
		{"select", "P=US", config.LiveQueryParamSpec{Type: "select", Options: items}, "US", "Choose a value from the list."},
		{"text", "P=a%00b", config.LiveQueryParamSpec{}, "a\x00b", "The text has a character that is not allowed."},
		{"allowed", "P=EU", config.LiveQueryParamSpec{Type: "select", Options: items}, "", ""},
		{"missing", "", config.LiveQueryParamSpec{Type: "number"}, "", ""},
		{"empty", "P=", config.LiveQueryParamSpec{Type: "number"}, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.param.Name = "P"
			query, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatal(err)
			}
			var want []InvalidParam
			if tt.reason != "" {
				want = []InvalidParam{{Name: "P", Value: tt.value, Reason: tt.reason}}
			}
			got := ValidateAndMergeQueryParams(config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{tt.param}}, query)
			if !slices.Equal(got.Invalid, want) {
				t.Errorf("invalid = %+v, want %+v", got.Invalid, want)
			}
			if want != nil && !slices.Equal(got.MissingNames, []string{"P"}) {
				t.Errorf("missing names = %q, want P too", got.MissingNames)
			}
		})
	}
}

// A document refuses a reference. The reader gets the parameter that provides
// it, with the value from the address.
func TestRefusedParams(t *testing.T) {
	route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{
		{Name: "NOTE"}, {Name: "PRICE", Type: "number_range"}, {Name: "REGION", Type: "select"}, {Name: "OTHER"}, {Name: "LAND", Type: "select", Multiple: true},
	}}
	query := url.Values{"NOTE": {"a"}, "PRICE": {"1"}, "PRICE_max": {"2.5"}, "REGION": {"EU"}, "OTHER": {"b"}, "LAND": {"DE", "FR"}}
	const reason = "The report cannot use this value."
	got := RefusedParams(route, query, []string{"NOTE", "PRICE_max", "REGION_LABEL", "LAND"})
	want := []InvalidParam{{"NOTE", "a", reason}, {"PRICE", "2.5", reason}, {"REGION", "EU", reason}, {"LAND", "DE, FR", reason}}
	if !slices.Equal(got, want) {
		t.Errorf("refused = %+v, want %+v", got, want)
	}
}
