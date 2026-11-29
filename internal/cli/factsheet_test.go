package cli

import (
	"maps"
	"testing"
)

func TestRedactParams(t *testing.T) {
	params, page := redactParams(map[string]string{"TOKEN": "abc", "API_TOKEN": "abc", "REGION": "EU"}, "sales")
	if want := "sales#API_TOKEN=[REDACTED],REGION=EU,TOKEN=[REDACTED]"; page != want {
		t.Errorf("page = %q, want %q", page, want)
	}
	if !maps.Equal(params, map[string]string{"TOKEN": redacted, "API_TOKEN": redacted, "REGION": "EU"}) {
		t.Errorf("params = %v", params)
	}
	if _, page := redactParams(nil, "plain"); page != "plain" {
		t.Errorf("page without params = %q", page)
	}
}
