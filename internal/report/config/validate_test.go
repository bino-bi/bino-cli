package config

import (
	"strings"
	"testing"
)

func ptrString(s string) *string {
	return &s
}

func ptrFloat64(f float64) *float64 {
	return &f
}

func TestValidateDocumentsAllowsUnique(t *testing.T) {
	docs := []Document{
		{File: "a.yaml", Position: 1, Kind: "DataSource", Name: "source_a"},
		{File: "b.yaml", Position: 1, Kind: "DataSet", Name: "dataset_b"},
		{File: "c.yaml", Position: 1, Kind: "Asset", Name: "asset"},
		{File: "styles.yaml", Position: 1, Kind: "ComponentStyle", Name: "_default"},
	}

	if err := ValidateDocuments(docs); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidateDocumentsAllowsDuplicatesAcrossKinds(t *testing.T) {
	// With per-artefact uniqueness, duplicate names across kinds are now allowed
	// at the global level. They will be validated per-artefact after constraint filtering.
	docs := []Document{
		{File: "source.yaml", Position: 1, Kind: "DataSource", Name: "shared_name"},
		{File: "dataset.yaml", Position: 2, Kind: "DataSet", Name: "shared_name"},
	}

	err := ValidateDocuments(docs)
	if err != nil {
		t.Fatalf("expected no error for duplicate names across kinds, got %v", err)
	}
}

func TestValidateDocumentsAllowsDuplicateAssetsAndLayouts(t *testing.T) {
	// With per-artefact uniqueness, duplicate names are allowed at global level
	docs := []Document{
		{File: "asset.yaml", Position: 1, Kind: "Asset", Name: "logo"},
		{File: "another.yaml", Position: 3, Kind: "LayoutPage", Name: "logo"},
	}

	err := ValidateDocuments(docs)
	if err != nil {
		t.Fatalf("expected no error for duplicate names with constraints, got %v", err)
	}
}

func TestValidateDocumentsDetectsReportArtefactConflicts(t *testing.T) {
	// ReportArtefact names must still be globally unique
	docs := []Document{
		{File: "report1.yaml", Position: 1, Kind: "ReportArtefact", Name: "main_report"},
		{File: "report2.yaml", Position: 2, Kind: "ReportArtefact", Name: "main_report"},
	}

	err := ValidateDocuments(docs)
	if err == nil {
		t.Fatal("expected validation error for duplicate ReportArtefact names")
	}
	msg := err.Error()
	if !strings.Contains(msg, "main_report") {
		t.Fatalf("expected duplicate name reference, got %v", err)
	}
}

func TestValidateArtefactNamesDetectsConflicts(t *testing.T) {
	// Per-artefact name validation catches duplicates within the same kind
	docs := []Document{
		{File: "source1.yaml", Position: 1, Kind: "DataSource", Name: "shared_name"},
		{File: "source2.yaml", Position: 2, Kind: "DataSource", Name: "shared_name"},
	}

	err := ValidateArtefactNames("testArtefact", docs, nil)
	if err == nil {
		t.Fatal("expected validation error for duplicate names within artefact")
	}
	msg := err.Error()
	if !strings.Contains(msg, "testArtefact") || !strings.Contains(msg, "shared_name") {
		t.Fatalf("expected artefact and duplicate name reference, got %v", err)
	}
}

func TestValidateArtefactNamesAllowsDifferentKinds(t *testing.T) {
	// Same name across different kinds is allowed
	docs := []Document{
		{File: "source.yaml", Position: 1, Kind: "DataSource", Name: "data"},
		{File: "dataset.yaml", Position: 2, Kind: "DataSet", Name: "data"},
	}

	err := ValidateArtefactNames("testArtefact", docs, nil)
	if err != nil {
		t.Fatalf("expected no error for same name across kinds, got %v", err)
	}
}

// mockKindProvider implements KindProvider for testing.
type mockKindProvider struct {
	kinds map[string]KindInfo
}

func (m *mockKindProvider) PluginKindNames() []string {
	names := make([]string, 0, len(m.kinds))
	for name := range m.kinds {
		names = append(names, name)
	}
	return names
}

func (m *mockKindProvider) GetKind(name string) (KindInfo, bool) {
	k, ok := m.kinds[name]
	return k, ok
}

func TestUniqueNameKinds_NilProvider(t *testing.T) {
	kinds := UniqueNameKinds(nil)
	if _, ok := kinds["DataSource"]; !ok {
		t.Fatal("expected DataSource in built-in kinds")
	}
	if _, ok := kinds["SalesforceDataSource"]; ok {
		t.Fatal("SalesforceDataSource should not be in built-in kinds")
	}
}

func TestUniqueNameKinds_WithPluginKinds(t *testing.T) {
	provider := &mockKindProvider{
		kinds: map[string]KindInfo{
			"SalesforceDataSource": {KindName: "SalesforceDataSource", Category: KindCategoryDataSource},
		},
	}
	kinds := UniqueNameKinds(provider)
	if _, ok := kinds["DataSource"]; !ok {
		t.Fatal("expected DataSource in kinds")
	}
	if _, ok := kinds["SalesforceDataSource"]; !ok {
		t.Fatal("expected SalesforceDataSource in kinds")
	}
}

func TestValidateArtefactNames_PluginKindTracked(t *testing.T) {
	provider := &mockKindProvider{
		kinds: map[string]KindInfo{
			"SalesforceDataSource": {KindName: "SalesforceDataSource", Category: KindCategoryDataSource},
		},
	}
	docs := []Document{
		{File: "a.yaml", Position: 1, Kind: "SalesforceDataSource", Name: "dup"},
		{File: "b.yaml", Position: 2, Kind: "SalesforceDataSource", Name: "dup"},
	}
	err := ValidateArtefactNames("test", docs, provider)
	if err == nil {
		t.Fatal("expected duplicate error for plugin kind")
	}
}

func TestIsDataSourceKind(t *testing.T) {
	provider := &mockKindProvider{
		kinds: map[string]KindInfo{
			"SalesforceDataSource": {KindName: "SalesforceDataSource", Category: KindCategoryDataSource},
			"SalesforceConfig":     {KindName: "SalesforceConfig", Category: 2},
		},
	}

	tests := []struct {
		kind string
		want bool
	}{
		{"DataSource", true},
		{"SalesforceDataSource", true},
		{"SalesforceConfig", false},
		{"CustomDataSource", true}, // suffix fallback
		{"LayoutPage", false},
	}
	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			got := IsDataSourceKind(tt.kind, provider)
			if got != tt.want {
				t.Fatalf("IsDataSourceKind(%q) = %v, want %v", tt.kind, got, tt.want)
			}
		})
	}
}

func TestIsPluginKind(t *testing.T) {
	provider := &mockKindProvider{
		kinds: map[string]KindInfo{
			"SalesforceDataSource": {},
		},
	}
	if !IsPluginKind("SalesforceDataSource", provider) {
		t.Fatal("expected SalesforceDataSource to be a plugin kind")
	}
	if IsPluginKind("DataSource", provider) {
		t.Fatal("DataSource should not be a plugin kind")
	}
	if IsPluginKind("Anything", nil) {
		t.Fatal("nil provider should return false")
	}
}

func TestValidateLiveArtefact(t *testing.T) {
	artifacts := []Artifact{
		{Document: Document{Name: "main-report"}},
		{Document: Document{Name: "sales-report"}},
	}
	layoutPageNames := make(map[string]struct{})

	t.Run("valid live artefact", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/":      {Artifact: "main-report"},
					"/sales": {Artifact: "sales-report"},
				},
			},
		}
		if err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, nil); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("missing root route", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/sales": {Artifact: "sales-report"},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, nil)
		if err == nil {
			t.Fatal("expected error for missing root route")
		}
		if !strings.Contains(err.Error(), "missing mandatory root route") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("route missing leading slash", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/":     {Artifact: "main-report"},
					"sales": {Artifact: "sales-report"},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, nil)
		if err == nil {
			t.Fatal("expected error for route without leading slash")
		}
		if !strings.Contains(err.Error(), "must start with") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("unknown artefact reference", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {Artifact: "unknown-report"},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, nil)
		if err == nil {
			t.Fatal("expected error for unknown artefact")
		}
		if !strings.Contains(err.Error(), "unknown ReportArtefact") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("duplicate query param names", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {
						Artifact: "main-report",
						QueryParams: []LiveQueryParamSpec{
							{Name: "YEAR"},
							{Name: "YEAR"},
						},
					},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, nil)
		if err == nil {
			t.Fatal("expected error for duplicate query param names")
		}
		if !strings.Contains(err.Error(), "duplicate query param") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("valid layoutPages route", func(t *testing.T) {
		lpNames := map[string]struct{}{
			"page1": {},
			"page2": {},
		}
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {LayoutPages: LayoutPagesOrRefs{{Page: "page1"}, {Page: "page2"}}},
				},
			},
		}
		if err := ValidateLiveArtefact(live, artifacts, lpNames, nil, nil); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("unknown layoutPage reference", func(t *testing.T) {
		lpNames := map[string]struct{}{
			"page1": {},
		}
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {LayoutPages: LayoutPagesOrRefs{{Page: "page1"}, {Page: "unknown-page"}}},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, lpNames, nil, nil)
		if err == nil {
			t.Fatal("expected error for unknown layoutPage")
		}
		if !strings.Contains(err.Error(), "unknown LayoutPage") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("route with both artefact and layoutPages", func(t *testing.T) {
		lpNames := map[string]struct{}{
			"page1": {},
		}
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {Artifact: "main-report", LayoutPages: LayoutPagesOrRefs{{Page: "page1"}}},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, lpNames, nil, nil)
		if err == nil {
			t.Fatal("expected error for route with both artefact and layoutPages")
		}
		if !strings.Contains(err.Error(), "both artefact and layoutPages") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("route with neither artefact nor layoutPages", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, nil)
		if err == nil {
			t.Fatal("expected error for route with neither artefact nor layoutPages")
		}
		if !strings.Contains(err.Error(), "must have either artefact or layoutPages") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("reserved route path without pwa", func(t *testing.T) {
		for _, reserved := range []string{"/manifest.webmanifest", "/sw.js"} {
			live := LiveArtefact{
				Document: Document{Name: "dashboard"},
				Spec: LiveReportArtefactSpec{
					Title: "Dashboard",
					Routes: map[string]LiveRouteSpec{
						"/":      {Artifact: "main-report"},
						reserved: {Artifact: "sales-report"},
					},
				},
			}
			err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, nil)
			if err == nil {
				t.Fatalf("expected error for reserved route path %q", reserved)
			}
			if !strings.Contains(err.Error(), "reserved for PWA serving") {
				t.Fatalf("unexpected error: %v", err)
			}
		}
	})

	t.Run("reserved route path with pwa", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/":      {Artifact: "main-report"},
					"/sw.js": {Artifact: "sales-report"},
				},
				PWA: &PWASpec{
					Icons: []PWAIcon{{Asset: "app-icon", Sizes: "512x512"}},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, map[string]AssetInfo{"app-icon": {Type: "image", HasLocalPath: true}})
		if err == nil {
			t.Fatal("expected error for reserved route path")
		}
		if !strings.Contains(err.Error(), "reserved for PWA serving") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("pwa icon references unknown asset", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {Artifact: "main-report"},
				},
				PWA: &PWASpec{
					Icons: []PWAIcon{{Asset: "missing-icon", Sizes: "512x512"}},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, map[string]AssetInfo{"app-icon": {Type: "image", HasLocalPath: true}})
		if err == nil {
			t.Fatal("expected error for unknown icon asset")
		}
		if !strings.Contains(err.Error(), "unknown Asset") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("pwa icon references non-image asset", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {Artifact: "main-report"},
				},
				PWA: &PWASpec{
					Icons: []PWAIcon{{Asset: "brand-font", Sizes: "512x512"}},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, map[string]AssetInfo{"brand-font": {Type: "font", HasLocalPath: true}})
		if err == nil {
			t.Fatal("expected error for non-image icon asset")
		}
		if !strings.Contains(err.Error(), "must be \"image\"") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("pwa icon asset without localPath source", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {Artifact: "main-report"},
				},
				PWA: &PWASpec{
					Icons: []PWAIcon{{Asset: "remote-icon", Sizes: "512x512"}},
				},
			},
		}
		err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, map[string]AssetInfo{"remote-icon": {Type: "image", HasLocalPath: false}})
		if err == nil {
			t.Fatal("expected error for icon asset without localPath source")
		}
		if !strings.Contains(err.Error(), "source.localPath") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("valid pwa", func(t *testing.T) {
		live := LiveArtefact{
			Document: Document{Name: "dashboard"},
			Spec: LiveReportArtefactSpec{
				Title: "Dashboard",
				Routes: map[string]LiveRouteSpec{
					"/": {Artifact: "main-report"},
				},
				PWA: &PWASpec{
					Icons: []PWAIcon{
						{Asset: "app-icon", Sizes: "512x512", Purpose: "any"},
						{Asset: "app-icon-maskable", Sizes: "192x192", Purpose: "maskable"},
					},
				},
			},
		}
		assets := map[string]AssetInfo{
			"app-icon":          {Type: "image", HasLocalPath: true},
			"app-icon-maskable": {Type: "image", HasLocalPath: true},
		}
		if err := ValidateLiveArtefact(live, artifacts, layoutPageNames, nil, assets); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})
}

func TestValidateLiveArtefactQueryParams(t *testing.T) {
	artifacts := []Artifact{{Document: Document{Name: "main-report"}}}
	dataSetNames := map[string]struct{}{"regions": {}, "@acme/kit/regions": {}}
	limits := &LiveQueryParamOptions{Min: ptrFloat64(0), Max: ptrFloat64(100)}
	items := &LiveQueryParamOptions{Items: []LiveQueryParamOptionItem{{Value: "EU", Label: "Europe"}, {Value: "US"}}}

	tests := []struct {
		name    string
		param   LiveQueryParamSpec
		wantErr string // empty means the report starts
	}{
		{"string default", LiveQueryParamSpec{Default: ptrString("region DESC")}, ""},
		{"number default", LiveQueryParamSpec{Type: "number", Default: ptrString("50"), Options: limits}, ""},
		{"number default in words", LiveQueryParamSpec{Type: "number", Default: ptrString("all")}, `value "all" is not a valid number`},
		{"number default above max", LiveQueryParamSpec{Type: "number", Default: ptrString("101"), Options: limits}, "above maximum"},
		{"number_range default", LiveQueryParamSpec{Type: "number_range", Default: ptrString("10"), Options: limits}, ""},
		{"number_range default with both ends", LiveQueryParamSpec{Type: "number_range", Default: ptrString("10-20"), Options: limits}, `value "10-20" is not a valid number`},
		{"number_range default below min", LiveQueryParamSpec{Type: "number_range", Default: ptrString("-1"), Options: limits}, "below minimum"},
		{"date default", LiveQueryParamSpec{Type: "date", Default: ptrString("2024-12-31")}, ""},
		{"date default in words", LiveQueryParamSpec{Type: "date", Default: ptrString("today")}, "not a valid date"},
		{"date_time default", LiveQueryParamSpec{Type: "date_time", Default: ptrString("2024-12-31T10:30")}, ""},
		{"date_time default in words", LiveQueryParamSpec{Type: "date_time", Default: ptrString("now")}, "not a valid date_time"},
		{"select default", LiveQueryParamSpec{Type: "select", Default: ptrString("US"), Options: items}, ""},
		{"select default is a label", LiveQueryParamSpec{Type: "select", Default: ptrString("Europe"), Options: items}, "not a valid option"},
		{"select default without options", LiveQueryParamSpec{Type: "select", Default: ptrString("EU")}, ""},
		{"empty number default", LiveQueryParamSpec{Type: "number", Default: ptrString(""), Options: limits}, ""},
		{"empty number_range default", LiveQueryParamSpec{Type: "number_range", Default: ptrString("")}, ""},
		{"empty date default", LiveQueryParamSpec{Type: "date", Default: ptrString("")}, ""},
		{"empty select default", LiveQueryParamSpec{Type: "select", Default: ptrString(""), Options: items}, ""},
		{"default with a reference that stays", LiveQueryParamSpec{Type: "number", Default: ptrString("${YEAR}")}, ""},
		{"options from a DataSet", LiveQueryParamSpec{Type: "select", Options: &LiveQueryParamOptions{Dataset: "regions"}}, ""},
		{"options from a DataSet of a package", LiveQueryParamSpec{Type: "select", Options: &LiveQueryParamOptions{Dataset: "@acme/kit/regions"}}, ""},
		{"options from a DataSet take any default", LiveQueryParamSpec{Type: "select", Default: ptrString("APAC"), Options: &LiveQueryParamOptions{Dataset: "regions", Items: items.Items}}, ""},
		{"options from an unknown DataSet", LiveQueryParamSpec{Type: "select", Options: &LiveQueryParamOptions{Dataset: "region"}}, `unknown DataSet "region"`},
		{"multiple", LiveQueryParamSpec{Type: "select", Multiple: true, Defaults: []string{"EU", "US"}, Options: items}, ""},
		{"multiple with an empty default", LiveQueryParamSpec{Type: "select", Multiple: true, Defaults: []string{""}, Options: items}, ""},
		{"multiple with options from a DataSet", LiveQueryParamSpec{Type: "select", Multiple: true, Defaults: []string{"APAC"}, Options: &LiveQueryParamOptions{Dataset: "regions"}}, ""},
		{"multiple with a wrong default", LiveQueryParamSpec{Type: "select", Multiple: true, Defaults: []string{"EU", "Europe"}, Options: items}, `value "Europe" is not a valid option`},
		{"multiple with too many defaults", LiveQueryParamSpec{Type: "select", Multiple: true, Defaults: make([]string, 201)}, "201 values, at most 200"},
		{"multiple with a character that no request can send", LiveQueryParamSpec{Type: "select", Multiple: true, Defaults: []string{"a\x00b"}}, "character that is not allowed"},
		{"multiple with an empty option", LiveQueryParamSpec{Type: "select", Multiple: true, Options: &LiveQueryParamOptions{Items: []LiveQueryParamOptionItem{{Value: "", Label: "All"}}}}, "option without a value"},
		{"multiple on a string", LiveQueryParamSpec{Multiple: true}, "only the type select can have it (type: string)"},
		{"multiple on a number", LiveQueryParamSpec{Type: "number", Multiple: true}, "only the type select can have it (type: number)"},
		{"list without multiple", LiveQueryParamSpec{Type: "select", Defaults: []string{"EU"}, Options: items}, "a list needs multiple: true"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.param.Name = "P"
			live := LiveArtefact{
				Document: Document{Name: "dashboard"},
				Spec: LiveReportArtefactSpec{Routes: map[string]LiveRouteSpec{
					"/": {Artifact: "main-report", QueryParams: []LiveQueryParamSpec{tt.param}},
				}},
			}
			checkLiveArtefactError(t, ValidateLiveArtefact(live, artifacts, nil, dataSetNames, nil), tt.wantErr, `"dashboard"`, `"/"`, `"P"`)
		})
	}
}

func TestValidateLiveArtefactReservedPaths(t *testing.T) {
	artifacts := []Artifact{{Document: Document{Name: "main-report"}}}

	tests := []struct {
		path     string
		reserved bool
	}{
		{"/healthz", true},
		{"/assets", true},
		{"/assets/files/logo", true},
		{"/cdn", true},
		{"/cdn/engine", true},
		{"/plugins", true},
		{"/plugins/sci/app.js", true},
		{"/__bino", true},
		{"/__bino/data/dataset/sales", true},
		{"/__preview/events", true},
		{"/__sales", true},
		// The server passes these on to the routes.
		{"/healthz/history", false},
		{"/healthzone", false},
		{"/assets-2024", false},
		{"/cdn-costs", false},
		{"/pluginsales", false},
		{"/_sales", false},
		{"/sales/assets/", false},
		{"/sales__eu", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			live := LiveArtefact{
				Document: Document{Name: "dashboard"},
				Spec: LiveReportArtefactSpec{Routes: map[string]LiveRouteSpec{
					"/":     {Artifact: "main-report"},
					tt.path: {Artifact: "main-report"},
				}},
			}
			wantErr := ""
			if tt.reserved {
				wantErr = "is reserved"
			}
			checkLiveArtefactError(t, ValidateLiveArtefact(live, artifacts, nil, nil, nil), wantErr, `"dashboard"`, tt.path)
		})
	}
}

// The routes are a map. The same mistake must be reported each time.
func TestValidateLiveArtefactReportsFirstRoute(t *testing.T) {
	routes := map[string]LiveRouteSpec{}
	for _, path := range []string{"/", "/a", "/b", "/c", "/d", "/e"} {
		routes[path] = LiveRouteSpec{Artifact: "unknown-report"}
	}
	live := LiveArtefact{Document: Document{Name: "dashboard"}, Spec: LiveReportArtefactSpec{Routes: routes}}
	for range 20 {
		checkLiveArtefactError(t, ValidateLiveArtefact(live, nil, nil, nil, nil), `route "/" references unknown ReportArtefact`)
	}
}

// checkLiveArtefactError checks that err holds want and names all of parts, or
// that there is none when want is empty.
func checkLiveArtefactError(t *testing.T, err error, want string, parts ...string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", want)
	}
	for _, part := range append(parts, want) {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q does not contain %q", err, part)
		}
	}
}

func TestValidateLayoutPageParams(t *testing.T) {
	t.Run("valid params", func(t *testing.T) {
		doc := Document{
			Kind: "LayoutPage",
			Name: "regional-sales",
			Params: []LayoutPageParamSpec{
				{Name: "REGION", Type: "string", Required: true},
				{Name: "YEAR", Type: "number", Default: ptrString("2024")},
			},
		}
		warnings, err := ValidateLayoutPageParams(doc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(warnings) > 0 {
			t.Fatalf("unexpected warnings: %v", warnings)
		}
	})

	t.Run("missing param name", func(t *testing.T) {
		doc := Document{
			Kind: "LayoutPage",
			Name: "test-page",
			Params: []LayoutPageParamSpec{
				{Type: "string"},
			},
		}
		_, err := ValidateLayoutPageParams(doc)
		if err == nil {
			t.Fatal("expected error for missing param name")
		}
		if !strings.Contains(err.Error(), "missing required 'name' field") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("duplicate param name", func(t *testing.T) {
		doc := Document{
			Kind: "LayoutPage",
			Name: "test-page",
			Params: []LayoutPageParamSpec{
				{Name: "REGION"},
				{Name: "REGION"},
			},
		}
		_, err := ValidateLayoutPageParams(doc)
		if err == nil {
			t.Fatal("expected error for duplicate param name")
		}
		if !strings.Contains(err.Error(), "duplicate param name") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("invalid param type", func(t *testing.T) {
		doc := Document{
			Kind: "LayoutPage",
			Name: "test-page",
			Params: []LayoutPageParamSpec{
				{Name: "REGION", Type: "invalid"},
			},
		}
		_, err := ValidateLayoutPageParams(doc)
		if err == nil {
			t.Fatal("expected error for invalid param type")
		}
		if !strings.Contains(err.Error(), "invalid type") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("select type without options", func(t *testing.T) {
		doc := Document{
			Kind: "LayoutPage",
			Name: "test-page",
			Params: []LayoutPageParamSpec{
				{Name: "REGION", Type: "select"},
			},
		}
		_, err := ValidateLayoutPageParams(doc)
		if err == nil {
			t.Fatal("expected error for select without options")
		}
		if !strings.Contains(err.Error(), "requires options.items") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("valid select type", func(t *testing.T) {
		doc := Document{
			Kind: "LayoutPage",
			Name: "test-page",
			Params: []LayoutPageParamSpec{
				{
					Name: "REGION",
					Type: "select",
					Options: &LayoutPageParamOptions{
						Items: []LayoutPageParamOptionItem{
							{Value: "EU", Label: "Europe"},
							{Value: "US", Label: "North America"},
						},
					},
				},
			},
		}
		_, err := ValidateLayoutPageParams(doc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("number type min > max", func(t *testing.T) {
		doc := Document{
			Kind: "LayoutPage",
			Name: "test-page",
			Params: []LayoutPageParamSpec{
				{
					Name: "YEAR",
					Type: "number",
					Options: &LayoutPageParamOptions{
						Min: ptrFloat64(2030),
						Max: ptrFloat64(2020),
					},
				},
			},
		}
		_, err := ValidateLayoutPageParams(doc)
		if err == nil {
			t.Fatal("expected error for min > max")
		}
		if !strings.Contains(err.Error(), "min > max") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("non-LayoutPage returns nil", func(t *testing.T) {
		doc := Document{
			Kind: "DataSource",
			Name: "test",
		}
		warnings, err := ValidateLayoutPageParams(doc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if warnings != nil {
			t.Fatalf("unexpected warnings: %v", warnings)
		}
	})
}

func TestValidateLayoutPageRefParams(t *testing.T) {
	pageDocs := map[string]Document{
		"regional-sales": {
			Kind: "LayoutPage",
			Name: "regional-sales",
			Params: []LayoutPageParamSpec{
				{
					Name:     "REGION",
					Type:     "select",
					Required: true,
					Options: &LayoutPageParamOptions{
						Items: []LayoutPageParamOptionItem{
							{Value: "EU"},
							{Value: "US"},
						},
					},
				},
				{Name: "YEAR", Type: "number", Default: ptrString("2024")},
			},
		},
	}

	t.Run("valid params", func(t *testing.T) {
		ref := LayoutPageRef{
			Page:   "regional-sales",
			Params: map[string]string{"REGION": "EU"},
		}
		warnings, err := ValidateLayoutPageRefParams(ref, pageDocs)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(warnings) > 0 {
			t.Fatalf("unexpected warnings: %v", warnings)
		}
	})

	t.Run("missing required param", func(t *testing.T) {
		ref := LayoutPageRef{
			Page:   "regional-sales",
			Params: map[string]string{},
		}
		_, err := ValidateLayoutPageRefParams(ref, pageDocs)
		if err == nil {
			t.Fatal("expected error for missing required param")
		}
		if !strings.Contains(err.Error(), "missing required param") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("unknown param warns", func(t *testing.T) {
		ref := LayoutPageRef{
			Page:   "regional-sales",
			Params: map[string]string{"REGION": "EU", "UNKNOWN": "value"},
		}
		warnings, err := ValidateLayoutPageRefParams(ref, pageDocs)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(warnings) != 1 {
			t.Fatalf("expected 1 warning, got %d", len(warnings))
		}
		if !strings.Contains(warnings[0], "unknown param") {
			t.Fatalf("unexpected warning: %v", warnings[0])
		}
	})

	t.Run("invalid select value", func(t *testing.T) {
		ref := LayoutPageRef{
			Page:   "regional-sales",
			Params: map[string]string{"REGION": "INVALID"},
		}
		_, err := ValidateLayoutPageRefParams(ref, pageDocs)
		if err == nil {
			t.Fatal("expected error for invalid select value")
		}
		if !strings.Contains(err.Error(), "not a valid option") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("page not found returns nil", func(t *testing.T) {
		ref := LayoutPageRef{
			Page:   "nonexistent",
			Params: map[string]string{},
		}
		warnings, err := ValidateLayoutPageRefParams(ref, pageDocs)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if warnings != nil {
			t.Fatalf("unexpected warnings: %v", warnings)
		}
	})

	t.Run("var reference skips validation", func(t *testing.T) {
		ref := LayoutPageRef{
			Page:   "regional-sales",
			Params: map[string]string{"REGION": "${DEFAULT_REGION}"},
		}
		warnings, err := ValidateLayoutPageRefParams(ref, pageDocs)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(warnings) > 0 {
			t.Fatalf("unexpected warnings: %v", warnings)
		}
	})
}

func TestCheckParamValue(t *testing.T) {
	number := LayoutPageParamSpec{Name: "YEAR", Type: "number", Options: &LayoutPageParamOptions{Min: ptrFloat64(-10), Max: ptrFloat64(2030)}}
	boolean := LayoutPageParamSpec{Name: "FLAG", Type: "boolean"}
	choice := LayoutPageParamSpec{Name: "REGION", Type: "select", Options: &LayoutPageParamOptions{
		Items: []LayoutPageParamOptionItem{{Value: "EU"}, {Value: "US"}},
	}}
	date := LayoutPageParamSpec{Name: "DAY", Type: "date"}
	dateTime := LayoutPageParamSpec{Name: "AT", Type: "date_time"}

	tests := []struct {
		name    string
		def     LayoutPageParamSpec
		value   string
		wantErr string // empty means the value is accepted
	}{
		{"number", number, "2024", ""},
		{"negative number", number, "-5", ""},
		{"decimal number", number, "12.5", ""},
		{"number with exponent", number, "1e3", ""},
		{"number at min", number, "-10", ""},
		{"number at max", number, "2030", ""},
		{"number with trailing text", number, "2024 OR 1=1", "not a valid number"},
		{"number with unit", number, "12abc", "not a valid number"},
		{"number as hex float", number, "0x1p4", "not a valid number"},
		{"number as upper-case hex float", number, "0X1P4", "not a valid number"},
		{"number with leading space", number, " 2024", "not a valid number"},
		{"number with trailing space", number, "2024 ", "not a valid number"},
		{"number with digit underscore", number, "1_000", "not a valid number"},
		{"number NaN", number, "NaN", "not a valid number"},
		{"number Inf", number, "Inf", "not a valid number"},
		{"empty number", number, "", "not a valid number"},
		{"number var reference", number, "${YEAR}", "not a valid number"},
		{"number below min", number, "-11", "below minimum"},
		{"number above max", number, "2031", "above maximum"},
		{"boolean true", boolean, "true", ""},
		{"boolean false", boolean, "false", ""},
		{"boolean in words", boolean, "yes", "not a valid boolean"},
		{"boolean var reference", boolean, "${FLAG}", "not a valid boolean"},
		{"select item", choice, "US", ""},
		{"select value outside items", choice, "MARS", "not a valid option"},
		{"select var reference", choice, "${REGION}", "not a valid option"},
		{"date", date, "2024-02-29", ""},
		{"date not on the calendar", date, "2024-02-30", "not a valid date"},
		{"date in words", date, "yesterday", "not a valid date"},
		{"date without leading zeros", date, "2024-1-5", "not a valid date"},
		{"date with time", date, "2024-01-31T10:30", "not a valid date"},
		{"date var reference", date, "${DAY}", "not a valid date"},
		{"date_time from picker", dateTime, "2024-01-31T10:30", ""},
		{"date_time with seconds", dateTime, "2024-01-31T10:30:15", ""},
		{"date_time with fraction", dateTime, "2024-01-31T10:30:15.123", ""},
		{"date_time RFC 3339 UTC", dateTime, "2024-01-31T10:30:15Z", ""},
		{"date_time RFC 3339 offset", dateTime, "2024-01-31T10:30:15+02:00", ""},
		{"date_time date only", dateTime, "2024-01-31", "not a valid date_time"},
		{"date_time with space", dateTime, "2024-01-31 10:30:15", "not a valid date_time"},
		{"date_time zone without seconds", dateTime, "2024-01-31T10:30Z", "not a valid date_time"},
		{"date_time with trailing text", dateTime, "2024-01-31T10:30' OR '1'='1", "not a valid date_time"},
		{"string takes anything", LayoutPageParamSpec{Name: "NOTE"}, "a ${b} c", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckParamValue(`LayoutPage "sales"`, tt.def.Name, tt.value, tt.def)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateRefParamsChecksValues(t *testing.T) {
	declared := []LayoutPageParamSpec{
		{Name: "YEAR", Type: "number"},
		{Name: "FLAG", Type: "boolean"},
		{Name: "DAY", Type: "date"},
		{Name: "AT", Type: "date_time"},
	}

	t.Run("var references are skipped", func(t *testing.T) {
		refParams := map[string]string{"YEAR": "${YEAR}", "FLAG": "${FLAG}", "DAY": "${DAY}", "AT": "${AT}"}
		if _, err := ValidateRefParams("LayoutPage", "sales", refParams, declared); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("number with trailing text", func(t *testing.T) {
		_, err := ValidateRefParams("LayoutPage", "sales", map[string]string{"YEAR": "12abc"}, declared)
		if err == nil || !strings.Contains(err.Error(), "not a valid number") {
			t.Fatalf("expected a not-a-number error, got %v", err)
		}
	})

	t.Run("bad date", func(t *testing.T) {
		_, err := ValidateRefParams("LayoutPage", "sales", map[string]string{"DAY": "yesterday"}, declared)
		if err == nil || !strings.Contains(err.Error(), "not a valid date") {
			t.Fatalf("expected a not-a-date error, got %v", err)
		}
	})
}
