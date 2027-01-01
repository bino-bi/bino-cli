package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestCollectArtefacts(t *testing.T) {
	doc := Document{
		File:     "report.yaml",
		Position: 1,
		Kind:     "ReportArtefact",
		Name:     "weekly",
	}
	payload := map[string]any{
		"spec": map[string]any{
			"format":      "a4",
			"orientation": "portrait",
			"language":    "de",
			"filename":    "weekly.pdf",
			"title":       "Weekly",
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	doc.Raw = raw

	artifacts, err := CollectArtefacts([]Document{doc})
	if err != nil {
		t.Fatalf("CollectArtefacts returned error: %v", err)
	}
	if len(artifacts) != 1 {
		t.Fatalf("expected 1 artefact, got %d", len(artifacts))
	}
	got := artifacts[0]
	if got.Document.Name != "weekly" {
		t.Fatalf("unexpected artefact name %q", got.Document.Name)
	}
	if got.Spec.Filename != "weekly.pdf" {
		t.Fatalf("unexpected filename %q", got.Spec.Filename)
	}
}

func TestCollectArtefactsDuplicateNames(t *testing.T) {
	payload := map[string]any{
		"spec": map[string]any{
			"format":      "a4",
			"orientation": "portrait",
			"language":    "de",
			"filename":    "a.pdf",
			"title":       "A",
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	docs := []Document{
		{File: "report.yaml", Position: 1, Kind: "ReportArtefact", Name: "dup", Raw: raw},
		{File: "report2.yaml", Position: 1, Kind: "ReportArtefact", Name: "dup", Raw: raw},
	}
	if _, err := CollectArtefacts(docs); err == nil {
		t.Fatalf("expected duplicate error")
	}
}

func TestApplyReportArtefactDefaults(t *testing.T) {
	spec := ReportArtefactSpec{}
	warnings := applyReportArtefactDefaults("demo", &spec)
	if spec.Format != DefaultArtefactFormat {
		t.Fatalf("expected default format %q, got %q", DefaultArtefactFormat, spec.Format)
	}
	if spec.Orientation != DefaultArtefactOrientation {
		t.Fatalf("expected default orientation %q, got %q", DefaultArtefactOrientation, spec.Orientation)
	}
	if spec.Language != DefaultArtefactLanguage {
		t.Fatalf("expected default language %q, got %q", DefaultArtefactLanguage, spec.Language)
	}
	if len(spec.LayoutPages) != 1 || spec.LayoutPages[0].Page != "*" {
		t.Fatalf("expected default layoutPages [\"*\"], got %v", spec.LayoutPages)
	}
	if len(warnings) != 3 {
		t.Fatalf("expected 3 warnings, got %d", len(warnings))
	}

	explicit := ReportArtefactSpec{Format: "a4", Orientation: "portrait", Language: "en", LayoutPages: LayoutPagesOrRefs{{Page: "cover"}, {Page: "summary"}}}
	if warns := applyReportArtefactDefaults("demo", &explicit); len(warns) != 0 {
		t.Fatalf("expected no warnings when fields are set, got %d", len(warns))
	}
	// Explicit layoutPages should not be overwritten
	if len(explicit.LayoutPages) != 2 || explicit.LayoutPages[0].Page != "cover" {
		t.Fatalf("explicit layoutPages should not be changed, got %v", explicit.LayoutPages)
	}
}

func TestReportArtefactSpecLayoutPages(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedLen   int
		expectedFirst string
	}{
		{
			name:          "string array format",
			input:         `{"spec": {"layoutPages": ["cover", "sales-*", "appendix-*"]}}`,
			expectedLen:   3,
			expectedFirst: "cover",
		},
		{
			name:          "single string format",
			input:         `{"spec": {"layoutPages": "cover"}}`,
			expectedLen:   1,
			expectedFirst: "cover",
		},
		{
			name:          "omitted uses default",
			input:         `{"spec": {}}`,
			expectedLen:   1,
			expectedFirst: "*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := Document{
				File:     "report.yaml",
				Position: 1,
				Kind:     "ReportArtefact",
				Name:     "test",
				Raw:      json.RawMessage(tt.input),
			}

			artifacts, err := CollectArtefacts([]Document{doc})
			if err != nil {
				t.Fatalf("CollectArtefacts returned error: %v", err)
			}

			if len(artifacts) != 1 {
				t.Fatalf("expected 1 artefact, got %d", len(artifacts))
			}

			if len(artifacts[0].Spec.LayoutPages) != tt.expectedLen {
				t.Errorf("expected %d layoutPages, got %d", tt.expectedLen, len(artifacts[0].Spec.LayoutPages))
			}

			if artifacts[0].Spec.LayoutPages[0].Page != tt.expectedFirst {
				t.Errorf("expected first layoutPage %q, got %q", tt.expectedFirst, artifacts[0].Spec.LayoutPages[0].Page)
			}
		})
	}
}

func TestCollectLiveArtefacts(t *testing.T) {
	defaultVal := "all"
	payload := map[string]any{
		"spec": map[string]any{
			"title": "Dashboard",
			"routes": map[string]any{
				"/": map[string]any{
					"artefact": "main-report",
					"queryParams": []any{
						map[string]any{
							"name":        "REGION",
							"default":     defaultVal,
							"description": "Filter region",
						},
						map[string]any{
							"name":        "YEAR",
							"description": "Year filter",
						},
					},
				},
				"/sales": map[string]any{
					"artefact": "sales-report",
					"title":    "Sales",
				},
			},
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	doc := Document{
		File:     "live.yaml",
		Position: 1,
		Kind:     "LiveReportArtefact",
		Name:     "dashboard",
		Raw:      raw,
	}

	liveArtefacts, err := CollectLiveArtefacts([]Document{doc})
	if err != nil {
		t.Fatalf("CollectLiveArtefacts returned error: %v", err)
	}
	if len(liveArtefacts) != 1 {
		t.Fatalf("expected 1 live artefact, got %d", len(liveArtefacts))
	}
	live := liveArtefacts[0]
	if live.Document.Name != "dashboard" {
		t.Fatalf("unexpected name %q", live.Document.Name)
	}
	if live.Spec.Title != "Dashboard" {
		t.Fatalf("unexpected title %q", live.Spec.Title)
	}
	if len(live.Spec.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(live.Spec.Routes))
	}
	if live.Spec.Routes["/"].Artifact != "main-report" {
		t.Fatalf("unexpected root artefact %q", live.Spec.Routes["/"].Artifact)
	}
	if len(live.Spec.Routes["/"].QueryParams) != 2 {
		t.Fatalf("expected 2 query params on root route, got %d", len(live.Spec.Routes["/"].QueryParams))
	}
	if live.Spec.PWA != nil {
		t.Fatalf("expected nil PWA when spec.pwa is unset, got %+v", live.Spec.PWA)
	}
}

func TestCollectLiveArtefactsDefault(t *testing.T) {
	const items = "\n          options: {items: [{value: \"EU \"}, {value: US}]}"
	tests := []struct {
		name, paramType, yaml string
		want                  string
	}{
		{"date without quotes", "date", `2024-12-31`, "2024-12-31"},
		{"date in quotes", "date", `"2024-12-31"`, "2024-12-31"},
		{"date from the environment", "date", `${LIVE_YEAR}-12-31`, "2024-12-31"},
		{"empty date", "date", `""`, ""},
		// Midnight is a time, not a leftover of the YAML parser.
		{"date_time without quotes", "date_time", `2024-12-31T00:00:00Z`, "2024-12-31T00:00:00Z"},

		{"date_time without a time", "date_time", `2024-12-31`, "2024-12-31T00:00:00Z"},

		{"date with a space", "date", `"2024-12-31 "`, "2024-12-31"},
		{"date as a time with a space", "date", `"2024-12-31T00:00:00Z "`, "2024-12-31"},
		{"date_time with a space", "date_time", `" 2024-12-31T08:00"`, "2024-12-31T08:00"},
		{"number with a space", "number", `"2024 "`, "2024"},
		{"range with a line break", "number_range", `"10\n"`, "10"},
		{"select with a line break", "select", `"EU\n"` + items, "EU"},
		{"select with the space of an item", "select", `"EU "` + items, "EU "},
		{"select from a DataSet", "select", `"EU\n"` + "\n          options: {dataset: regions, valueColumn: id}", "EU"},
		{"select from a DataSet with spaces", "select", `"EU  \n"` + "\n          options: {dataset: regions, valueColumn: id}", "EU  "},
		{"date with a DataSet, which only a select uses", "date", `2024-12-31` + "\n          options: {dataset: regions, valueColumn: id}", "2024-12-31"},
		{"select from a DATE column", "select", `2024-12-31` + "\n          options: {dataset: days, valueColumn: day}", "2024-12-31"},
		{"select from a TIMESTAMP column", "select", `"2024-12-31T00:00:00Z"` + "\n          options: {dataset: times, valueColumn: ts}", "2024-12-31T00:00:00Z"},
		{"string", "string", `" x "`, " x "},
		{"string that is a date", "string", `2024-12-31`, "2024-12-31"},
		{"no type that is a date", "", `2024-12-31`, "2024-12-31"},
		{"no type", "", `" x "`, " x "},
	}
	t.Setenv("LIVE_YEAR", "2024")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			typeLine := ""
			if tt.paramType != "" {
				typeLine = "\n          type: " + tt.paramType
			}
			manifest := `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata:
  name: dashboard
spec:
  title: Dashboard
  routes:
    "/":
      artefact: main-report
      queryParams:
        - name: DAY` + typeLine + `
          default: ` + tt.yaml + `
`
			if err := os.WriteFile(filepath.Join(dir, "live.yaml"), []byte(manifest), 0o600); err != nil {
				t.Fatalf("write live.yaml: %v", err)
			}
			docs, err := LoadDir(t.Context(), dir)
			if err != nil {
				t.Fatalf("load docs: %v", err)
			}
			liveArtefacts, err := CollectLiveArtefacts(docs)
			if err != nil {
				t.Fatalf("CollectLiveArtefacts returned error: %v", err)
			}
			got := liveArtefacts[0].Spec.Routes["/"].QueryParams[0].Default
			if got == nil || *got != tt.want {
				t.Fatalf("default = %v, want %q", got, tt.want)
			}
		})
	}
}

// TestCollectLiveArtefactsMultiple reads the default of a select with multiple,
// one text or a list.
func TestCollectLiveArtefactsMultiple(t *testing.T) {
	tests := []struct {
		name, yaml string
		def        *string
		defaults   []string
		required   bool
	}{
		{"list", "multiple: true, default: [Germany, France]", nil, []string{"Germany", "France"}, false},
		{"one text", "multiple: true, default: Germany", nil, []string{"Germany"}, false},
		{"empty text", `multiple: true, default: ""`, nil, []string{""}, false},
		{"line break and environment", `multiple: true, default: ["Germany\n", "${LIVE_LAND}"]`, nil, []string{"Germany", "Italy"}, false},
		{"dates", "multiple: true, default: [2026-01-31, 2026-02-28]", nil, []string{"2026-01-31", "2026-02-28"}, false},
		{"no default", "multiple: true", nil, nil, true},
		{"optional", "multiple: true, optional: true", nil, nil, false},
		{"without multiple", "default: Germany", ptrString("Germany"), nil, false},
		{"multiple is off", "multiple: false, default: Germany", ptrString("Germany"), nil, false},
	}
	t.Setenv("LIVE_LAND", "Italy")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			manifest := `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: dashboard}
spec:
  title: Dashboard
  routes:
    /:
      artefact: main-report
      queryParams:
        - {name: REGION, type: select, options: {dataset: regions, valueColumn: region}, ` + tt.yaml + `}
`
			if err := os.WriteFile(filepath.Join(dir, "live.yaml"), []byte(manifest), 0o600); err != nil {
				t.Fatal(err)
			}
			docs, err := LoadDir(t.Context(), dir)
			if err != nil {
				t.Fatalf("load docs: %v", err)
			}
			live, err := CollectLiveArtefacts(docs)
			if err != nil {
				t.Fatalf("CollectLiveArtefacts returned error: %v", err)
			}
			route := live[0].Spec.Routes["/"]
			got := route.QueryParams[0]
			if !reflect.DeepEqual(got.Default, tt.def) || !slices.Equal(got.Defaults, tt.defaults) {
				t.Errorf("default = %v and %q, want %v and %q", got.Default, got.Defaults, tt.def, tt.defaults)
			}
			if required := len(route.GetRequiredQueryParams()) == 1; required != tt.required {
				t.Errorf("required = %v, want %v", required, tt.required)
			}
		})
	}
}

func TestCollectLiveArtefactsPWADefaults(t *testing.T) {
	payload := map[string]any{
		"spec": map[string]any{
			"title":       "Sales Dashboard",
			"description": "Daily sales figures",
			"routes": map[string]any{
				"/": map[string]any{"artefact": "main-report"},
			},
			"pwa": map[string]any{
				"icons": []any{
					map[string]any{"asset": "app-icon", "sizes": "512x512"},
					map[string]any{"asset": "app-icon-maskable", "sizes": "192x192", "purpose": "maskable"},
				},
			},
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	doc := Document{
		File:     "live.yaml",
		Position: 1,
		Kind:     "LiveReportArtefact",
		Name:     "dashboard",
		Raw:      raw,
	}

	liveArtefacts, err := CollectLiveArtefacts([]Document{doc})
	if err != nil {
		t.Fatalf("CollectLiveArtefacts returned error: %v", err)
	}
	if len(liveArtefacts) != 1 {
		t.Fatalf("expected 1 live artefact, got %d", len(liveArtefacts))
	}
	pwa := liveArtefacts[0].Spec.PWA
	if pwa == nil {
		t.Fatal("expected PWA to be set")
	}
	if pwa.Name != "Sales Dashboard" {
		t.Errorf("expected name defaulted to spec.title, got %q", pwa.Name)
	}
	if pwa.ShortName != "Sales Dashboard" {
		t.Errorf("expected shortName defaulted to name, got %q", pwa.ShortName)
	}
	if pwa.Description != "Daily sales figures" {
		t.Errorf("expected description defaulted to spec.description, got %q", pwa.Description)
	}
	if pwa.Display != "standalone" {
		t.Errorf("expected display defaulted to standalone, got %q", pwa.Display)
	}
	if len(pwa.Icons) != 2 {
		t.Fatalf("expected 2 icons, got %d", len(pwa.Icons))
	}
	if pwa.Icons[0].Purpose != "any" {
		t.Errorf("expected icon[0] purpose defaulted to any, got %q", pwa.Icons[0].Purpose)
	}
	if pwa.Icons[1].Purpose != "maskable" {
		t.Errorf("expected icon[1] purpose preserved as maskable, got %q", pwa.Icons[1].Purpose)
	}
}

func TestCollectLiveArtefactsPWAExplicitFieldsPreserved(t *testing.T) {
	payload := map[string]any{
		"spec": map[string]any{
			"title": "Sales Dashboard",
			"routes": map[string]any{
				"/": map[string]any{"artefact": "main-report"},
			},
			"pwa": map[string]any{
				"name":      "Custom Name",
				"shortName": "Custom",
				"display":   "fullscreen",
				"icons": []any{
					map[string]any{"asset": "app-icon", "sizes": "512x512"},
				},
			},
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	doc := Document{
		File:     "live.yaml",
		Position: 1,
		Kind:     "LiveReportArtefact",
		Name:     "dashboard",
		Raw:      raw,
	}

	liveArtefacts, err := CollectLiveArtefacts([]Document{doc})
	if err != nil {
		t.Fatalf("CollectLiveArtefacts returned error: %v", err)
	}
	pwa := liveArtefacts[0].Spec.PWA
	if pwa.Name != "Custom Name" {
		t.Errorf("expected explicit name preserved, got %q", pwa.Name)
	}
	if pwa.ShortName != "Custom" {
		t.Errorf("expected explicit shortName preserved, got %q", pwa.ShortName)
	}
	if pwa.Display != "fullscreen" {
		t.Errorf("expected explicit display preserved, got %q", pwa.Display)
	}
}

func TestLiveRouteSpec_GetQueryParamDefaults(t *testing.T) {
	defaultVal := "2024"
	route := LiveRouteSpec{
		Artifact: "test-report",
		QueryParams: []LiveQueryParamSpec{
			{Name: "YEAR", Default: &defaultVal},
			{Name: "REGION"}, // no default
		},
	}
	defaults := route.GetQueryParamDefaults()
	if len(defaults) != 1 {
		t.Fatalf("expected 1 default, got %d", len(defaults))
	}
	if defaults["YEAR"] != "2024" {
		t.Fatalf("unexpected default for YEAR: %q", defaults["YEAR"])
	}
}

func TestLiveRouteSpec_GetRequiredQueryParams(t *testing.T) {
	defaultVal := "2024"
	route := LiveRouteSpec{
		Artifact: "test-report",
		QueryParams: []LiveQueryParamSpec{
			{Name: "YEAR", Default: &defaultVal},
			{Name: "REGION"}, // no default = required
		},
	}
	required := route.GetRequiredQueryParams()
	if len(required) != 1 {
		t.Fatalf("expected 1 required, got %d", len(required))
	}
	if required[0] != "REGION" {
		t.Fatalf("expected REGION to be required, got %q", required[0])
	}
}

func TestFindLiveArtefact(t *testing.T) {
	artifacts := []LiveArtefact{
		{Document: Document{Name: "alpha"}},
		{Document: Document{Name: "beta"}},
	}
	found := FindLiveArtefact(artifacts, "beta")
	if found == nil {
		t.Fatalf("expected to find beta")
	}
	if found.Document.Name != "beta" {
		t.Fatalf("unexpected name %q", found.Document.Name)
	}

	notFound := FindLiveArtefact(artifacts, "gamma")
	if notFound != nil {
		t.Fatalf("expected nil for non-existent artefact")
	}
}

func TestSourcesOrStrings_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
		wantErr  bool
	}{
		{
			name:     "string array format",
			input:    `["./docs/intro.md", "./docs/chapter1.md"]`,
			expected: []string{"./docs/intro.md", "./docs/chapter1.md"},
			wantErr:  false,
		},
		{
			name:     "string array with glob pattern",
			input:    `["./docs/*.md", "./appendix/a.md"]`,
			expected: []string{"./docs/*.md", "./appendix/a.md"},
			wantErr:  false,
		},
		{
			name:     "legacy object array format",
			input:    `[{"file": "./docs/intro.md"}, {"file": "./docs/chapter1.md"}]`,
			expected: []string{"./docs/intro.md", "./docs/chapter1.md"},
			wantErr:  false,
		},
		{
			name:     "empty array",
			input:    `[]`,
			expected: []string{},
			wantErr:  false,
		},
		{
			name:    "invalid format - object",
			input:   `{"file": "test.md"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sources SourcesOrStrings
			err := json.Unmarshal([]byte(tt.input), &sources)

			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(sources) != len(tt.expected) {
					t.Errorf("UnmarshalJSON() got %d items, want %d", len(sources), len(tt.expected))
					return
				}
				for i, v := range sources {
					if v != tt.expected[i] {
						t.Errorf("UnmarshalJSON()[%d] = %v, want %v", i, v, tt.expected[i])
					}
				}
			}
		})
	}
}

func TestSourcesOrStrings_MarshalJSON(t *testing.T) {
	sources := SourcesOrStrings{"./docs/intro.md", "./docs/*.md"}
	data, err := json.Marshal(sources)
	if err != nil {
		t.Fatalf("MarshalJSON() error = %v", err)
	}

	expected := `["./docs/intro.md","./docs/*.md"]`
	if string(data) != expected {
		t.Errorf("MarshalJSON() = %s, want %s", string(data), expected)
	}
}

func TestCollectDocumentArtefacts(t *testing.T) {
	tests := []struct {
		name           string
		sources        any
		expectedCount  int
		expectedSource string
	}{
		{
			name:           "string array format",
			sources:        []string{"./docs/intro.md", "./docs/chapter1.md"},
			expectedCount:  2,
			expectedSource: "./docs/intro.md",
		},
		{
			name: "legacy object array format",
			sources: []map[string]string{
				{"file": "./docs/intro.md"},
				{"file": "./docs/chapter1.md"},
			},
			expectedCount:  2,
			expectedSource: "./docs/intro.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := map[string]any{
				"spec": map[string]any{
					"format":   "a4",
					"filename": "test.pdf",
					"title":    "Test",
					"sources":  tt.sources,
				},
			}
			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("marshal payload: %v", err)
			}

			doc := Document{
				File:     "test.yaml",
				Position: 1,
				Kind:     "DocumentArtefact",
				Name:     "test-doc",
				Raw:      raw,
			}

			artifacts, err := CollectDocumentArtefacts([]Document{doc})
			if err != nil {
				t.Fatalf("CollectDocumentArtefacts() error = %v", err)
			}

			if len(artifacts) != 1 {
				t.Fatalf("expected 1 artefact, got %d", len(artifacts))
			}

			if len(artifacts[0].Spec.Sources) != tt.expectedCount {
				t.Errorf("expected %d sources, got %d", tt.expectedCount, len(artifacts[0].Spec.Sources))
			}

			if len(artifacts[0].Spec.Sources) > 0 && artifacts[0].Spec.Sources[0] != tt.expectedSource {
				t.Errorf("first source = %q, want %q", artifacts[0].Spec.Sources[0], tt.expectedSource)
			}
		})
	}
}

func TestLayoutPagesOrRefs_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedLen   int
		expectedFirst string
		expectedError bool
	}{
		{
			name:          "single string",
			input:         `"cover"`,
			expectedLen:   1,
			expectedFirst: "cover",
		},
		{
			name:          "string array",
			input:         `["cover", "sales-*", "appendix"]`,
			expectedLen:   3,
			expectedFirst: "cover",
		},
		{
			name:          "object with params",
			input:         `[{"page": "regional-sales", "params": {"REGION": "EU"}}]`,
			expectedLen:   1,
			expectedFirst: "regional-sales",
		},
		{
			name:          "mixed array",
			input:         `["cover", {"page": "sales", "params": {"YEAR": "2024"}}]`,
			expectedLen:   2,
			expectedFirst: "cover",
		},
		{
			name:          "object without params",
			input:         `[{"page": "simple"}]`,
			expectedLen:   1,
			expectedFirst: "simple",
		},
		{
			name:          "glob with params - error",
			input:         `[{"page": "sales-*", "params": {"REGION": "EU"}}]`,
			expectedError: true,
		},
		{
			name:          "empty page name - error",
			input:         `[{"page": "", "params": {"REGION": "EU"}}]`,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var refs LayoutPagesOrRefs
			err := json.Unmarshal([]byte(tt.input), &refs)

			if tt.expectedError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(refs) != tt.expectedLen {
				t.Errorf("expected %d refs, got %d", tt.expectedLen, len(refs))
			}

			if len(refs) > 0 && refs[0].Page != tt.expectedFirst {
				t.Errorf("expected first page %q, got %q", tt.expectedFirst, refs[0].Page)
			}
		})
	}
}

func TestLayoutPagesOrRefs_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		refs     LayoutPagesOrRefs
		expected string
	}{
		{
			name:     "single page no params",
			refs:     LayoutPagesOrRefs{{Page: "cover"}},
			expected: `"cover"`,
		},
		{
			name:     "multiple pages no params",
			refs:     LayoutPagesOrRefs{{Page: "cover"}, {Page: "sales"}},
			expected: `["cover","sales"]`,
		},
		{
			name:     "page with params",
			refs:     LayoutPagesOrRefs{{Page: "sales", Params: map[string]string{"REGION": "EU"}}},
			expected: `[{"page":"sales","params":{"REGION":"EU"}}]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.refs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(data) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, string(data))
			}
		})
	}
}

func TestLayoutPageRef_IsGlob(t *testing.T) {
	tests := []struct {
		name     string
		ref      LayoutPageRef
		expected bool
	}{
		{name: "simple name", ref: LayoutPageRef{Page: "cover"}, expected: false},
		{name: "asterisk glob", ref: LayoutPageRef{Page: "sales-*"}, expected: true},
		{name: "question glob", ref: LayoutPageRef{Page: "chapter-?"}, expected: true},
		{name: "bracket glob", ref: LayoutPageRef{Page: "[abc]"}, expected: true},
		{name: "with params", ref: LayoutPageRef{Page: "sales", Params: map[string]string{"REGION": "EU"}}, expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ref.IsGlob(); got != tt.expected {
				t.Errorf("IsGlob() = %v, want %v", got, tt.expected)
			}
		})
	}
}
