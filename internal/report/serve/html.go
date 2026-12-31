package serve

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/render"
	"bino.bi/bino/internal/web"
)

// BuildHTML combines frame and context HTML with seamless navigation support.
// Instead of replacing the placeholder, it keeps the loading state and embeds context
// as data to be injected after the template engine is ready.
// fixed is the result of FixedParams. readAt is when the data of the page was
// read. engineVersion is the template engine version of the project.
func BuildHTML(frameHTML, contextHTML []byte, liveArtefact config.LiveArtefact, currentPath string, routeSpec config.LiveRouteSpec, rawQuery string, fixed map[string][]string, datasetOptions DatasetOptions, readAt time.Time, engineVersion string) []byte {
	frameStr := strings.Replace(string(frameHTML), render.LoadingText, inLanguage(routeSpec.Language, render.LoadingText, "Bericht wird geladen…"), 1)

	// Encode context HTML as base64 for safe embedding
	contextBase64 := base64.StdEncoding.EncodeToString(contextHTML)

	// Inject the navigation script and embedded context before </head>
	return injectScript([]byte(frameStr), liveArtefact, currentPath, routeSpec, rawQuery, contextBase64, fixed, datasetOptions, nil, nil, PageError{}, readAt, engineVersion)
}

// BuildMissingParamsHTML generates a full HTML page with sidebar showing error indicators
// for missing required parameters and a message instead of the report content.
// missingParams has the names of invalidParams too. fixed is the result of FixedParams.
// engineVersion is the project's template engine version, the same one the report page loads.
func BuildMissingParamsHTML(liveArtefact config.LiveArtefact, currentPath string, routeSpec config.LiveRouteSpec, rawQuery string, fixed map[string][]string, missingParams []string, invalidParams []InvalidParam, datasetOptions DatasetOptions, engineVersion string) []byte {
	// Build a minimal HTML frame with the serve styles
	// Context is empty since we don't render the report
	contextBase64 := ""

	// Create a set of missing params for quick lookup
	missingSet := make(map[string]struct{}, len(missingParams))
	for _, name := range missingParams {
		missingSet[name] = struct{}{}
	}

	// Apply serve styles to the frame HTML first, then inject script
	frameHTML := WithStyles([]byte(buildMissingParamsFrameHTML(engineVersion, routeSpec.Language)))
	return injectScript(frameHTML, liveArtefact, currentPath, routeSpec, rawQuery, contextBase64, fixed, datasetOptions, missingSet, invalidParams, PageError{}, time.Time{}, engineVersion)
}

// PageError is what a page shows when it has no report.
type PageError struct {
	Status int    `json:"status"`
	ID     string `json:"id"` // the log has it too
}

// BuildErrorHTML generates a page with the menu and pageError. The filters are
// the parameters of routeSpec, but without the options that come from a DataSet.
// fixed is the result of FixedParams.
func BuildErrorHTML(liveArtefact config.LiveArtefact, currentPath string, routeSpec config.LiveRouteSpec, rawQuery string, fixed map[string][]string, pageError PageError, engineVersion string) []byte {
	options := DatasetOptions{Failed: map[string]bool{}}
	for _, p := range routeSpec.QueryParams {
		options.Failed[p.Name] = p.Options != nil && p.Options.Dataset != ""
	}
	liveArtefact.Spec.PWA = nil // its tags have relative addresses, at an unknown path they lead to more unknown paths
	frameHTML := WithStyles([]byte(buildMissingParamsFrameHTML(engineVersion, routeSpec.Language)))
	return injectScript(frameHTML, liveArtefact, currentPath, routeSpec, rawQuery, "", fixed, options, nil, nil, pageError, time.Time{}, engineVersion)
}

// buildMissingParamsFrameHTML generates a minimal HTML frame for the missing params page and the error pages.
// It includes the template engine so that navigation to other routes works properly.
// After the form is filled the shell swaps only the content, so the head must
// load the same engine version as the report page.
func buildMissingParamsFrameHTML(engineVersion, language string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%[2]s">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<script type="module" src="/cdn/bn-template-engine/%[1]s/bn-template-engine.esm.js"></script>
<script nomodule src="/cdn/bn-template-engine/%[1]s/bn-template-engine.esm.js"></script>
</head>
<body>
</body>
</html>`, engineVersion, cmp.Or(language, "en"))
}

// injectScript adds the navigation script and embedded context before </head>.
// If missingParams is non-nil, it indicates which parameters are missing and should be highlighted with errors.
func injectScript(htmlBytes []byte, liveArtefact config.LiveArtefact, currentPath string, routeSpec config.LiveRouteSpec, rawQuery, contextBase64 string, fixed map[string][]string, datasetOptions DatasetOptions, missingParams map[string]struct{}, invalidParams []InvalidParam, pageError PageError, readAt time.Time, engineVersion string) []byte {
	htmlStr := render.AddBasePathToHTML(liveArtefact.BasePath, string(htmlBytes))
	script := buildScript(liveArtefact, currentPath, routeSpec, rawQuery, contextBase64, fixed, datasetOptions, missingParams, invalidParams, pageError, readAt, engineVersion)

	headClose := strings.Index(htmlStr, "</head>")
	if headClose == -1 {
		return htmlBytes
	}

	var b strings.Builder
	b.WriteString(htmlStr[:headClose])
	b.WriteString("<title>" + html.EscapeString(routeTitle(currentPath, routeSpec)+" | "+liveArtefact.Spec.Title) + "</title>\n")
	b.WriteString(themeStyle(liveArtefact.Spec.Shell.Theme))
	if liveArtefact.Spec.PWA != nil {
		b.WriteString(buildPWAHeadTags(liveArtefact.Spec.PWA, pwaPrefix(liveArtefact.BasePath)))
	}
	b.WriteString(script)
	b.WriteString(htmlStr[headClose:])
	return []byte(b.String())
}

// routeTitle is the name of a route in the menu and in the browser title.
func routeTitle(path string, route config.LiveRouteSpec) string {
	return cmp.Or(route.Title, route.Artifact, path)
}

// buildRoutesJSON builds the routes map for navigation and returns JSON.
func buildRoutesJSON(liveArtefact config.LiveArtefact) []byte {
	routes := make(map[string]string)
	for path, route := range liveArtefact.Spec.Routes {
		routes[liveArtefact.BasePath+path] = routeTitle(path, route)
	}
	routesJSON, _ := json.Marshal(routes) //nolint:errcheck // map of strings cannot fail to marshal
	return routesJSON
}

// buildMissingParamsJSON builds a sorted list of missing parameter names and returns JSON.
func buildMissingParamsJSON(missingParams map[string]struct{}) []byte {
	missingList := make([]string, 0, len(missingParams))
	for name := range missingParams {
		missingList = append(missingList, name)
	}
	sort.Strings(missingList)                         // for consistent output
	missingParamsJSON, _ := json.Marshal(missingList) //nolint:errcheck // slice of strings cannot fail to marshal
	return missingParamsJSON
}

// buildQueryParamsJSON builds the query params array for the filters and returns JSON.
func buildQueryParamsJSON(routeSpec config.LiveRouteSpec, datasetOptions DatasetOptions) []byte {
	queryParams := make([]queryParamInfo, 0, len(routeSpec.QueryParams))
	for _, p := range routeSpec.QueryParams {
		paramType := p.Type
		if paramType == "" {
			paramType = "string"
		}

		info := queryParamInfo{
			Name:        p.Name,
			Label:       p.Label,
			Type:        paramType,
			Default:     p.Default,
			Multiple:    p.Multiple,
			Defaults:    p.Defaults,
			Description: p.Description,
			Required:    p.Required(),
			AllowEmpty:  config.CheckParamValue("query", p.Name, "", config.ValueCheckSpec(p)) == nil,
		}
		if p.Multiple {
			info.AllowEmpty = p.Optional
		}

		// Add options if present
		if p.Options != nil {
			opts := &queryParamOptions{
				Min:  p.Options.Min,
				Max:  p.Options.Max,
				Step: p.Options.Step,
			}
			// Use dataset options if available, otherwise use static items
			if dsItems, ok := datasetOptions.Items[p.Name]; ok && len(dsItems) > 0 {
				opts.Items = dsItems
			} else if len(p.Options.Items) > 0 {
				// Convert static items
				opts.Items = make([]QueryParamOptionItem, 0, len(p.Options.Items))
				for _, item := range p.Options.Items {
					label := item.Label
					if label == "" {
						label = item.Value
					}
					opts.Items = append(opts.Items, QueryParamOptionItem{
						Value: item.Value,
						Label: label,
					})
				}
			}
			info.Options = opts
			info.OptionsFailed = datasetOptions.Failed[p.Name]
		}

		queryParams = append(queryParams, info)
	}
	queryParamsJSON, _ := json.Marshal(queryParams) //nolint:errcheck // slice of plain string structs cannot fail to marshal
	return queryParamsJSON
}

// buildScript generates an inline config script and a reference to the external serve runtime.
// If missingParams is non-nil, it indicates which parameters are missing and should be highlighted with errors.
func buildScript(liveArtefact config.LiveArtefact, currentPath string, routeSpec config.LiveRouteSpec, rawQuery, contextBase64 string, fixed map[string][]string, datasetOptions DatasetOptions, missingParams map[string]struct{}, invalidParams []InvalidParam, pageError PageError, readAt time.Time, engineVersion string) string {
	routesJSON := buildRoutesJSON(liveArtefact)
	missingParamsJSON := buildMissingParamsJSON(missingParams)
	queryParamsJSON := buildQueryParamsJSON(routeSpec, datasetOptions)

	// Build full URL with query string for initial state
	currentPath = liveArtefact.BasePath + currentPath
	currentURL := currentPath
	if rawQuery != "" {
		currentURL = currentPath + "?" + rawQuery
	}

	// Build the config object as JSON. The contextBase64 field is emitted
	// separately (not via json.Marshal) because it can be very large and
	// we want to avoid double-escaping.
	// A tab that is open during an update reads these fields with the script of
	// the older version. So a field keeps its name and type, and new data gets a
	// new name.
	type shellConfig struct {
		Layout     string `json:"layout"`
		Title      string `json:"title"`
		Header     string `json:"header,omitempty"`
		Footer     string `json:"footer,omitempty"`
		View       string `json:"view"`
		ViewSwitch bool   `json:"viewSwitch"`
	}
	type serveConfig struct {
		ID            string              `json:"id"` // names the Live Artefact in the storage of the browser
		Routes        json.RawMessage     `json:"routes"`
		Menu          []menuEntry         `json:"menu"`
		Shell         shellConfig         `json:"shell"`
		QueryParams   json.RawMessage     `json:"queryParams"`
		MissingParams json.RawMessage     `json:"missingParams"`
		InvalidParams []InvalidParam      `json:"invalidParams,omitempty"`
		FixedParams   map[string][]string `json:"fixedParams,omitempty"`
		Error         PageError           `json:"error,omitzero"`
		CurrentPath   string              `json:"currentPath"`
		CurrentURL    string              `json:"currentURL"`
		ReadAt        time.Time           `json:"readAt,omitzero"`
		Version       string              `json:"version"`
	}
	shell := liveArtefact.Spec.Shell
	cfg := serveConfig{
		ID:     liveArtefact.Document.Name + liveArtefact.BasePath,
		Routes: routesJSON,
		Menu:   buildMenu(liveArtefact),
		Shell: shellConfig{
			Layout:     cmp.Or(shell.Layout, "sidebar"),
			Title:      liveArtefact.Spec.Title,
			Header:     liveArtefact.HeaderHTML,
			Footer:     liveArtefact.FooterHTML,
			View:       cmp.Or(shell.View, "fluent"),
			ViewSwitch: shell.ViewSwitch == nil || *shell.ViewSwitch,
		},
		QueryParams:   queryParamsJSON,
		MissingParams: missingParamsJSON,
		InvalidParams: invalidParams,
		FixedParams:   fixed,
		Error:         pageError,
		CurrentPath:   currentPath,
		CurrentURL:    currentURL,
		ReadAt:        readAt.UTC().Truncate(time.Millisecond), // JavaScript knows no shorter time
		Version:       serviceWorkerVersion(engineVersion),
	}
	cfgJSON, _ := json.Marshal(cfg) //nolint:errcheck // plain string struct cannot fail to marshal

	// Strip the closing "}" so we can append the contextBase64 field manually.
	// This avoids JSON-encoding the (potentially huge) base64 string twice.
	cfgStr := string(cfgJSON[:len(cfgJSON)-1])

	var sb strings.Builder
	sb.WriteString(`<script id="bino-serve-config">window.__binoServeConfig = `)
	sb.WriteString(cfgStr)
	sb.WriteString(`,"initialContextBase64":"`)
	sb.WriteString(contextBase64)
	sb.WriteString(`"};</script>`)
	sb.WriteString("\n")
	sb.WriteString(`<script type="module" src="` + liveArtefact.BasePath + `/__bino/static/serve.js` + web.VersionQuery() + `"></script>`)
	return sb.String()
}

// WithStyles applies production-appropriate styles to the frame HTML.
func WithStyles(frameHTML []byte) []byte {
	if len(frameHTML) == 0 {
		return frameHTML
	}

	// Check if already has serve styles
	if strings.Contains(string(frameHTML), "bn-serve-style") {
		return frameHTML
	}

	version := web.VersionQuery()
	styleBlock := []byte(`
<link id="bn-serve-style" rel="stylesheet" href="/__bino/shared/tokens.css` + version + `">
<link rel="stylesheet" href="/__bino/shared/fonts.css` + version + `">
<link rel="stylesheet" href="/__bino/serve/serve.css` + version + `">
<link rel="icon" type="image/png" href="/__bino/assets/favicon.png` + version + `">
`)

	// Find </head> and inject styles before it
	headClose := bytes.Index(frameHTML, []byte("</head>"))
	if headClose == -1 {
		// No </head> found, prepend styles
		return append(styleBlock, frameHTML...)
	}

	result := make([]byte, 0, len(frameHTML)+len(styleBlock))
	result = append(result, frameHTML[:headClose]...)
	result = append(result, styleBlock...)
	result = append(result, frameHTML[headClose:]...)

	// Inject bino-serve-shell wrapper after <body>
	resultStr := string(result)
	bodyOpen := strings.Index(resultStr, "<body")
	if bodyOpen == -1 {
		return result
	}
	// Find the closing > of the body tag
	bodyClose := strings.Index(resultStr[bodyOpen:], ">")
	if bodyClose == -1 {
		return result
	}
	bodyEnd := bodyOpen + bodyClose + 1

	// Find </body> to wrap content
	bodyCloseTag := strings.Index(resultStr, "</body>")
	if bodyCloseTag == -1 {
		return result
	}

	// Extract original body content and wrap in shell
	originalBodyContent := resultStr[bodyEnd:bodyCloseTag]

	var sb strings.Builder
	sb.WriteString(resultStr[:bodyEnd])
	sb.WriteString(`<bino-serve-shell>`)
	sb.WriteString(originalBodyContent)
	sb.WriteString(`</bino-serve-shell>`)
	sb.WriteString(resultStr[bodyCloseTag:])

	return []byte(sb.String())
}
