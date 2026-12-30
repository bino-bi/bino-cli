package serve

import (
	"fmt"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

// The images are registered with the server, and every address on the server
// has the base path.
func TestBuildShell(t *testing.T) {
	live := config.LiveArtefact{BasePath: "/dash", Spec: config.LiveReportArtefactSpec{Shell: config.ShellSpec{
		Header: "![Logo](asset:logo) **Company** <small>Sales</small>",
		Footer: "[Controlling](https://example.com) [Detail](/detail?A=1)",
	}}}
	files, err := BuildShell(&live, []config.Document{localIconAssetDoc(t, "logo")})
	if err != nil {
		t.Fatal(err)
	}
	if want := `<p><img src="/dash/assets/files/logo" alt="Logo"> <strong>Company</strong> <small>Sales</small></p>`; live.HeaderHTML != want {
		t.Errorf("header = %s, want %s", live.HeaderHTML, want)
	}
	if want := `<p><a href="https://example.com">Controlling</a> <a href="/dash/detail?A=1">Detail</a></p>`; live.FooterHTML != want {
		t.Errorf("footer = %s, want %s", live.FooterHTML, want)
	}
	if len(files) != 1 || files[0].URLPath != "/assets/files/logo" {
		t.Errorf("files = %+v, want the logo", files)
	}

	if _, err := BuildShell(&live, nil); err == nil || !strings.Contains(err.Error(), `asset "logo" not found`) {
		t.Errorf("unknown image: error = %v", err)
	}
	empty := config.LiveArtefact{}
	if files, err := BuildShell(&empty, nil); err != nil || files != nil || empty.HeaderHTML != "" || empty.FooterHTML != "" {
		t.Errorf("without a shell: %v, %v, %+v", files, err, empty)
	}
}

func TestBuildMenu(t *testing.T) {
	live := config.LiveArtefact{BasePath: "/dash", Spec: config.LiveReportArtefactSpec{Routes: map[string]config.LiveRouteSpec{
		"/z":       {Title: "Z", Group: "Details"},
		"/":        {Title: "Home", QueryParams: []config.LiveQueryParamSpec{{Name: "PRICE", Type: "number_range"}, {Name: "REGION"}}},
		"/a":       {Title: "A", Group: "Details"},
		"/b":       {Title: "B", Group: "Other"},
		"/details": {Artifact: "details", Group: "Details"},
	}}}
	live.Document.RouteOrder = []string{"/z", "/", "/b", "/details", "/a"}
	want := []menuEntry{
		{Path: "/dash/z", Title: "Z", Group: "Details"},
		{Path: "/dash/details", Title: "details", Group: "Details"},
		{Path: "/dash/a", Title: "A", Group: "Details"},
		{Path: "/dash/", Title: "Home", Params: []string{"PRICE", "PRICE_max", "REGION"}},
		{Path: "/dash/b", Title: "B", Group: "Other"},
	}
	if got := buildMenu(live); !reflect.DeepEqual(got, want) {
		t.Errorf("menu = %+v, want %+v", got, want)
	}
}

func TestThemeStyle(t *testing.T) {
	if got := themeStyle(config.ShellTheme{}); got != "" {
		t.Errorf("without a theme: %s", got)
	}
	for _, tt := range []struct {
		name  string
		theme config.ShellTheme
		want  []string
	}{
		{"one color", config.ShellTheme{Accent: "#1f3a2f"}, []string{"accent: #1f3a2f", "background: #ffffff", "text: #11161a", "canvas: #eef2f3", "on-accent: #ffffff", "focus: #1f3a2f", "scheme: light"}},
		{"dark", config.ShellTheme{Accent: "#ecc152", Background: "#1f3a2f", Text: "#f5f2e4"}, []string{"on-accent: #11161a", "focus: #ecc152", "scheme: dark"}},
		{"accent that does not show on the background", config.ShellTheme{Accent: "#ffe783"}, []string{"on-accent: #11161a", "focus: #11161a", "scheme: light"}},
	} {
		got := themeStyle(tt.theme)
		for _, want := range tt.want {
			if !strings.Contains(got, "--bino-shell-"+want+";") {
				t.Errorf("%s: no %q in %s", tt.name, want, got)
			}
		}
	}
}

// Without a theme the page takes the colors of tokens.css. They are the
// defaults that lint and the documentation know.
func TestDefaultThemeInTokens(t *testing.T) {
	tokens, err := os.ReadFile("../../web/shared/tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	theme := config.ShellTheme{}.WithDefaults()
	for name, color := range map[string]string{"accent": theme.Accent, "background": theme.Background, "text": theme.Text, "canvas": theme.Canvas} {
		if want := fmt.Sprintf("--bino-shell-%s: %s;", name, color); !strings.Contains(string(tokens), want) {
			t.Errorf("no %q in tokens.css", want)
		}
	}
}

// The header names what the proxy sets. The values are the ones of the page.
func TestFixedParams(t *testing.T) {
	lo, hi := 1.0, 9.0
	route := config.LiveRouteSpec{QueryParams: []config.LiveQueryParamSpec{
		{Name: "REGION", Type: "select", Multiple: true, Defaults: []string{"EU"}, Options: &config.LiveQueryParamOptions{Dataset: "regions"}},
		{Name: "PRICE", Type: "number_range", Options: &config.LiveQueryParamOptions{Min: &lo, Max: &hi}},
		{Name: "NOTE", Optional: true},
		{Name: "YEAR"},
	}}
	for _, tt := range []struct {
		name, query string
		header      []string
		want        map[string][]string
	}{
		{"no header", "REGION=US&YEAR=1", nil, map[string][]string{}},
		{"values", "REGION=US&REGION=DE&PRICE=2&PRICE_max=5&YEAR=1", []string{"REGION, PRICE"},
			map[string][]string{"REGION": {"DE", "US"}, "PRICE": {"2"}, "PRICE_max": {"5"}}},
		{"two headers", "YEAR=1", []string{"REGION", "YEAR"}, map[string][]string{"REGION": {"EU"}, "YEAR": {"1"}}},
		{"no value", "YEAR=1", []string{"NOTE"}, map[string][]string{"NOTE": {}}},
		{"refused value", "PRICE=x", []string{"PRICE"}, map[string][]string{"PRICE": {}}},
		{"unknown and broken", "YEAR=1", []string{"region,,TENANT, PRICE_max ;=\x00"}, map[string][]string{}},
	} {
		query, err := url.ParseQuery(tt.query)
		if err != nil {
			t.Fatal(err)
		}
		got := FixedParams(route, tt.header, ValidateAndMergeQueryParams(route, query).Params)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: fixed = %#v, want %#v", tt.name, got, tt.want)
		}
	}
}

func TestInvalidParams_German(t *testing.T) {
	lo, hi := 0.5, 5.0
	items := []config.LiveQueryParamOptionItem{{Value: "EU"}}
	route := config.LiveRouteSpec{Language: "de", QueryParams: []config.LiveQueryParamSpec{
		{Name: "A", Type: "number", Options: &config.LiveQueryParamOptions{Min: &lo, Max: &hi}},
		{Name: "B", Type: "number_range"},
		{Name: "C", Type: "date"},
		{Name: "D", Type: "select", Options: &config.LiveQueryParamOptions{Items: items}},
		{Name: "E", Type: "select", Multiple: true, Options: &config.LiveQueryParamOptions{Items: items}},
	}}
	query := url.Values{"A": {"x"}, "B": {"5"}, "B_max": {"3"}, "C": {"x"}, "D": {"x"}, "E": {"x"}}
	want := []InvalidParam{
		{"A", "x", "Bitte eine Zahl von 0,5 bis 5 eingeben."},
		{"B", "5 bis 3", "Die erste Zahl darf nicht größer sein als die zweite."},
		{"C", "x", "Bitte ein Datum eingeben, zum Beispiel 2026-12-31."},
		{"D", "x", "Bitte einen Wert aus der Liste wählen."},
		{"E", "x", `Bitte Werte aus der Liste wählen. "x" gehört nicht dazu.`},
	}
	if got := ValidateAndMergeQueryParams(route, query).Invalid; !slices.Equal(got, want) {
		t.Errorf("invalid = %+v, want %+v", got, want)
	}
	if got := RefusedParams(route, query, []string{"A"}); got[0].Reason != "Der Bericht kann diesen Wert nicht verwenden." {
		t.Errorf("refused = %+v", got)
	}
}
