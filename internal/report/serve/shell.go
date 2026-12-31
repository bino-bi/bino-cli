package serve

import (
	"fmt"
	"slices"
	"strings"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/render"
)

// BuildShell sets the header and the footer of live as clean HTML. It returns
// the files of their images, which no report page may have.
func BuildShell(live *config.LiveArtefact, docs []config.Document) ([]render.LocalAsset, error) {
	var files []render.LocalAsset
	markup := func(text string) (string, error) {
		images := make(map[string]string)
		for _, name := range render.CollectAssetRefs(text) {
			assets, err := config.AssetsForServe(docs, live.Document, name)
			if err != nil {
				return "", fmt.Errorf("LiveReportArtefact %q: image of the shell: %w", live.Document.Name, err)
			}
			value, _, file, err := render.ResolveNamedAsset(assets, name)
			if err != nil {
				return "", fmt.Errorf("LiveReportArtefact %q: image of the shell: %w", live.Document.Name, err)
			}
			images[name] = value
			if file != nil {
				files = append(files, *file)
			}
		}
		cleaned, err := cleanMarkup(render.AddBasePathToHTML(live.BasePath, render.Markdown(text, images)))
		if err != nil {
			return "", fmt.Errorf("LiveReportArtefact %q: header or footer of the shell: %w", live.Document.Name, err)
		}
		return cleaned, nil
	}
	var err error
	if live.HeaderHTML, err = markup(live.Spec.Shell.Header); err != nil {
		return nil, err
	}
	if live.FooterHTML, err = markup(live.Spec.Shell.Footer); err != nil {
		return nil, err
	}
	return files, nil
}

// badColor is --bino-bad in tokens.css.
const badColor = "#c0392b"

// themeStyle returns the style element with the colors of the shell, or "" for
// the ones of tokens.css.
func themeStyle(theme config.ShellTheme) string {
	if theme == (config.ShellTheme{}) {
		return ""
	}
	theme = theme.WithDefaults()
	const light, dark = "#ffffff", "#11161a"
	onAccent, onCanvas, focus, scheme := light, theme.Accent, theme.Accent, "light"
	if config.ContrastRatio(light, theme.Accent) < config.ContrastRatio(dark, theme.Accent) {
		onAccent = dark
	}
	if config.ContrastRatio(theme.Accent, theme.Background) < 3 { // WCAG for the frame of a control
		focus = theme.Text
	}
	if config.ContrastRatio(theme.Accent, theme.Canvas) < 3 {
		onCanvas = light
		if config.ContrastRatio(light, theme.Canvas) < config.ContrastRatio(dark, theme.Canvas) {
			onCanvas = dark
		}
	}
	if config.ContrastRatio(light, theme.Background) > config.ContrastRatio(dark, theme.Background) {
		scheme = "dark"
	}
	// Less red until it is as easy to read as WCAG asks for text. 75 percent is the share in tokens.css.
	red := 75
	for red > 0 && config.ContrastRatio(config.MixColors(badColor, theme.Text, red), theme.Background) < 4.5 {
		red -= 5
	}
	return fmt.Sprintf("<style>:root { --bino-shell-accent: %s; --bino-shell-background: %s; --bino-shell-text: %s; --bino-shell-canvas: %s; "+
		"--bino-shell-on-accent: %s; --bino-shell-focus: %s; --bino-shell-scheme: %s; --bino-shell-soft: color-mix(in srgb, %[1]s 14%%, %[2]s); "+
		"--bino-shell-error: %[8]s; --bino-shell-on-canvas: %[9]s; }</style>\n",
		theme.Accent, theme.Background, theme.Text, theme.Canvas, onAccent, focus, scheme, config.MixColors(badColor, theme.Text, red), onCanvas)
}

// menuEntry is a route in the menu.
type menuEntry struct {
	Path   string   `json:"path"`
	Title  string   `json:"title"`
	Group  string   `json:"group,omitempty"`
	Params []string `json:"params,omitempty"` // names that the route takes from the address
}

// buildMenu returns the routes in the order of the manifest. The routes of a
// group stand where the first of them stands.
func buildMenu(live config.LiveArtefact) []menuEntry {
	paths := live.RoutePaths()
	menu := make([]menuEntry, 0, len(paths))
	for _, path := range paths {
		route := live.Spec.Routes[path]
		entry := menuEntry{Path: live.BasePath + path, Title: routeTitle(path, route), Group: route.Group}
		for _, p := range route.QueryParams {
			entry.Params = append(entry.Params, p.Name)
			if p.Type == "number_range" {
				entry.Params = append(entry.Params, p.Name+"_max")
			}
		}
		at := len(menu)
		if route.Group != "" {
			for i, other := range slices.Backward(menu) {
				if other.Group == route.Group {
					at = i + 1
					break
				}
			}
		}
		menu = slices.Insert(menu, at, entry)
	}
	return menu
}

// FixedParamsHeader is the request header of a proxy that names the parameters
// it sets itself. It only locks their controls: a viewer can still send another
// value when the proxy lets it through.
const FixedParamsHeader = "X-Bino-Fixed-Params"

// FixedParams returns the parameters of the route that header, the values of
// FixedParamsHeader, names. Each has the values of params, the ones that the page
// was made with. Other names in the header do not count.
func FixedParams(routeSpec config.LiveRouteSpec, header []string, params map[string]string) map[string][]string {
	fixed := make(map[string][]string)
	for _, name := range strings.Split(strings.Join(header, ","), ",") {
		name = strings.TrimSpace(name)
		i := slices.IndexFunc(routeSpec.QueryParams, func(p config.LiveQueryParamSpec) bool { return p.Name == name })
		if i < 0 {
			continue
		}
		fixed[name] = []string{}
		if value, ok := params[name]; ok {
			fixed[name] = strings.Split(value, "\x00")
		}
		if value, ok := params[name+"_max"]; ok && routeSpec.QueryParams[i].Type == "number_range" {
			fixed[name+"_max"] = []string{value}
		}
	}
	return fixed
}

// inLanguage picks the text for the language of a page. English is for all
// languages without a text of their own.
func inLanguage(language, english, german string) string {
	if language == "de" {
		return german
	}
	return english
}

// NotFoundRoute is the route of the page at an unknown address.
func NotFoundRoute(language string) config.LiveRouteSpec {
	return config.LiveRouteSpec{Title: inLanguage(language, "Page not found", "Seite nicht gefunden"), Language: language}
}
