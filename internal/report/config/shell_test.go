package config

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestLiveArtefactRoutePaths has the routes in the order of the text, also when
// another document of the file has params, which the loader reads in another way.
func TestLiveArtefactRoutePaths(t *testing.T) {
	const page = `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: {name: page, params: [{name: TITLE, default: x}]}
spec: {children: [{kind: Text, spec: {value: "${TITLE}"}}]}
---
`
	live := func(routes string) string {
		return `apiVersion: bino.bi/v1alpha1
kind: LiveReportArtefact
metadata: {name: dash}
spec:
  title: Dash
  routes:
` + routes
	}
	const two = `    /z: &z {artefact: r}
    /b: *z
    /: *z
    /a: *z
`
	t.Setenv("LIVE_PATH", "/m")
	for _, tt := range []struct {
		name, manifest string
		want           []string
	}{
		{"order of the text", live(two), []string{"/z", "/b", "/", "/a"}},
		{"with params in the file", page + live(two), []string{"/z", "/b", "/", "/a"}},
		{"path from the environment", live("    \"${LIVE_PATH}\": {artefact: r}\n    /: {artefact: r}\n    /a: {artefact: r}\n"), []string{"/m", "/", "/a"}},
		{"merge", live("    /c: {artefact: r}\n    <<: {/b: {artefact: r}, /a: {artefact: r}}\n    /: {artefact: r}\n    /a: {artefact: r}\n"), []string{"/c", "/b", "/a", "/"}},
		{"path from the environment that is also a param in the file", strings.Replace(page, "TITLE", "LIVE_PATH", 2) +
			live("    /z: {artefact: r}\n    \"${LIVE_PATH}\": {artefact: r}\n    /: {artefact: r}\n"), []string{"/z", "/m", "/"}},
		{"routes of a merge do not count next to own ones", live(two) + "  <<: {language: en, routes: {/: {artefact: r}}}\n", []string{"/z", "/b", "/", "/a"}},
		{"first merge of a list", strings.Replace(live(""), "  routes:\n", "  <<: [{routes: {/z: {artefact: r}, /: {artefact: r}}}, {routes: {/: {artefact: r}, /z: {artefact: r}}}]\n", 1), []string{"/z", "/"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "live.yaml"), []byte(tt.manifest), 0o600); err != nil {
				t.Fatal(err)
			}
			docs, err := LoadDir(t.Context(), dir)
			if err != nil {
				t.Fatal(err)
			}
			live, err := CollectLiveArtefacts(docs)
			if err != nil {
				t.Fatal(err)
			}
			if got := live[0].RoutePaths(); !slices.Equal(got, tt.want) {
				t.Errorf("route paths = %q, want %q", got, tt.want)
			}
		})
	}

	unordered := LiveArtefact{Spec: LiveReportArtefactSpec{Routes: map[string]LiveRouteSpec{"/b": {}, "/": {}, "/a": {}}}}
	if got, want := unordered.RoutePaths(), []string{"/", "/a", "/b"}; !slices.Equal(got, want) {
		t.Errorf("without the order of a text: %q, want %q", got, want)
	}
}

func TestContrastRatio(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want float64
	}{
		{"#000000", "#ffffff", 21},
		{"#ffffff", "#ffffff", 1},
		{"#767676", "#ffffff", 4.54},
		{"#FFFFFF", "#777777", 4.48},
	} {
		if got := ContrastRatio(tt.a, tt.b); math.Abs(got-tt.want) > 0.01 {
			t.Errorf("contrast of %s and %s = %.2f, want %.2f", tt.a, tt.b, got, tt.want)
		}
	}
}
