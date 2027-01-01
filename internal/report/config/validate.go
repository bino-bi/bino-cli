package config

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"bino.bi/bino/internal/schema"
)

// KindProvider provides additional kind names from plugins.
// This interface avoids an import cycle between config/ and plugin/.
type KindProvider interface {
	PluginKindNames() []string
	GetKind(kindName string) (KindInfo, bool)
}

// KindInfo describes a plugin-registered kind. Mirrors plugin.KindRegistration
// without importing the plugin package.
type KindInfo struct {
	KindName       string
	Category       int // 0=DataSource, 1=Component, 2=Config, 3=Artifact
	DataSourceType string
	PluginName     string
}

// KindCategoryDataSource is the category value for DataSource kinds.
const KindCategoryDataSource = 0

// KindCategoryComponent is the category value for component kinds.
const KindCategoryComponent = 1

// DocumentValidatorProvider is implemented by kind providers that can validate
// documents against a schema that includes plugin kinds. A nil validator means
// no plugin kinds are loaded and the embedded schema applies.
type DocumentValidatorProvider interface {
	DocumentValidator(ctx context.Context) (*schema.Validator, error)
}

var builtinUniqueNameKinds = map[string]struct{}{
	"DataSource":           {},
	"DataSet":              {},
	"ConnectionSecret":     {},
	"Asset":                {},
	"LayoutPage":           {},
	"LayoutCard":           {},
	"ChartStructure":       {},
	"ChartTime":            {},
	"ChartScatter":         {},
	"ChartBubble":          {},
	"ChartBullet":          {},
	"Table":                {},
	"Text":                 {},
	"SigningProfile":       {},
	"ComponentStyle":       {},
	"RuleSet":              {},
	"Annotation":           {},
	"AnnotationList":       {},
	"Internationalization": {},
	"ScalingGroup":         {},
}

// UniqueNameKinds returns the set of kinds that require unique names.
// It merges built-in kinds with any kinds registered by plugins.
func UniqueNameKinds(provider KindProvider) map[string]struct{} {
	kinds := make(map[string]struct{}, len(builtinUniqueNameKinds)+10)
	for k, v := range builtinUniqueNameKinds {
		kinds[k] = v
	}
	if provider != nil {
		for _, name := range provider.PluginKindNames() {
			kinds[name] = struct{}{}
		}
	}
	return kinds
}

// IsPluginKind returns true if the kind is registered by a plugin.
func IsPluginKind(kind string, provider KindProvider) bool {
	if provider == nil {
		return false
	}
	_, ok := provider.GetKind(kind)
	return ok
}

// ValidateManifest validates one YAML manifest against the embedded schema, or
// against the schema merged with plugin kinds when kindProvider has any.
func ValidateManifest(ctx context.Context, kindProvider KindProvider, yamlBytes []byte) error {
	if vp, ok := kindProvider.(DocumentValidatorProvider); ok {
		v, err := vp.DocumentValidator(ctx)
		if err != nil {
			return err
		}
		if v != nil {
			return v.Validate(yamlBytes)
		}
	}
	return schema.Validate(yamlBytes)
}

// IsPluginComponentKind reports whether kind is a plugin-provided component kind.
func IsPluginComponentKind(kind string, provider KindProvider) bool {
	if provider == nil {
		return false
	}
	k, ok := provider.GetKind(kind)
	return ok && k.Category == KindCategoryComponent
}

// IsDataSourceKind returns true if the kind represents a DataSource.
func IsDataSourceKind(kind string, provider KindProvider) bool {
	if kind == "DataSource" {
		return true
	}
	if provider != nil {
		if info, ok := provider.GetKind(kind); ok {
			return info.Category == KindCategoryDataSource
		}
	}
	return strings.HasSuffix(kind, "DataSource")
}

// ValidateDocuments performs basic validation on loaded documents.
// NOTE: Name uniqueness is no longer enforced globally. Instead, names must be
// unique per ReportArtefact after applying metadata.constraints filtering.
// This validation now only checks for ReportArtefact name uniqueness (which
// is still required globally) and basic document integrity.
func ValidateDocuments(docs []Document) error {
	// ReportArtefact names must still be globally unique
	artefactNames := make(map[string]Document)
	for _, doc := range docs {
		if doc.Kind != "ReportArtefact" {
			continue
		}
		if doc.Name == "" {
			continue
		}
		if existing, found := artefactNames[doc.Name]; found {
			return fmt.Errorf(
				"%s #%d (ReportArtefact) reuses name %q already defined by %s #%d",
				doc.File,
				doc.Position,
				doc.Name,
				existing.File,
				existing.Position,
			)
		}
		artefactNames[doc.Name] = doc
	}
	return nil
}

// ValidateArtefactNames checks that all included documents for a specific artifact
// have unique names per kind. This should be called after constraint filtering.
// The provider parameter is optional (nil uses built-in kinds only).
// Returns an error if duplicate names are found within the same kind.
func ValidateArtefactNames(artefactName string, docs []Document, provider KindProvider) error {
	// Group by kind, then check name uniqueness within each kind
	byKind := make(map[string]map[string]Document)
	tracked := UniqueNameKinds(provider)

	for _, doc := range docs {
		if _, ok := tracked[doc.Kind]; !ok {
			continue
		}
		if doc.Name == "" {
			continue
		}

		if byKind[doc.Kind] == nil {
			byKind[doc.Kind] = make(map[string]Document)
		}

		if existing, found := byKind[doc.Kind][doc.Name]; found {
			return fmt.Errorf(
				"artefact %q: duplicate %s name %q - defined in %s #%d and %s #%d (after applying constraints)",
				artefactName,
				doc.Kind,
				doc.Name,
				existing.File,
				existing.Position,
				doc.File,
				doc.Position,
			)
		}
		byKind[doc.Kind][doc.Name] = doc
	}

	return nil
}

// ReservedLiveRoutePaths are serving paths claimed by PWA support. Hosting
// infrastructure serves them uncredentialed, so a tenant data route at one of
// these paths would leak; they are rejected even when spec.pwa is unset.
var ReservedLiveRoutePaths = map[string]struct{}{
	"/manifest.webmanifest": {},
	"/sw.js":                {},
}

// reservedLiveRoute reports whether the server of `bino serve` answers path
// itself, so a route there never renders.
func reservedLiveRoute(path string) bool {
	if path == "/healthz" {
		return true
	}
	// With the slash also /assets counts, the server redirects it to /assets/.
	return slices.ContainsFunc([]string{"/assets/", "/cdn/", "/plugins/", "/__"}, func(prefix string) bool {
		return strings.HasPrefix(path+"/", prefix)
	})
}

// AssetInfo describes an Asset document for LiveReportArtefact validation.
type AssetInfo struct {
	// Type is the Asset's spec.type.
	Type string
	// HasLocalPath reports whether the Asset's spec.source.localPath is set.
	HasLocalPath bool
}

// ValidateLiveArtefact validates a LiveReportArtefact spec.
// It checks:
//   - Root route "/" is present
//   - All route paths are unique, valid, and not reserved for PWA serving or
//     the server's own paths
//   - Each route has either artifact or layoutPages (not both, not neither)
//   - All referenced artifacts, layoutPages and DataSets of options exist
//   - Each default of a query param is a value that a request could send
//   - PWA icons reference existing Asset documents of spec.type "image"
//     backed by a source.localPath
//
// Of several mistakes it reports the first one, in the order of the route paths.
// assets maps Asset document names to their validation-relevant fields.
func ValidateLiveArtefact(live LiveArtefact, artifacts []Artifact, layoutPageNames, dataSetNames map[string]struct{}, assets map[string]AssetInfo) error {
	spec := live.Spec

	// Check for mandatory root route
	if _, ok := spec.Routes["/"]; !ok {
		return fmt.Errorf("LiveReportArtefact %q: missing mandatory root route \"/\"", live.Document.Name)
	}

	// Build set of valid artifact names
	artefactNames := make(map[string]struct{}, len(artifacts))
	for _, a := range artifacts {
		artefactNames[a.Document.Name] = struct{}{}
	}

	// Validate each route
	for _, path := range slices.Sorted(maps.Keys(spec.Routes)) {
		route := spec.Routes[path]
		// Validate route path format
		if path == "" {
			return fmt.Errorf("LiveReportArtefact %q: empty route path", live.Document.Name)
		}
		if path[0] != '/' {
			return fmt.Errorf("LiveReportArtefact %q: route path %q must start with \"/\"", live.Document.Name, path)
		}
		if _, reserved := ReservedLiveRoutePaths[path]; reserved {
			return fmt.Errorf("LiveReportArtefact %q: route path %q is reserved for PWA serving", live.Document.Name, path)
		}
		if reservedLiveRoute(path) {
			return fmt.Errorf("LiveReportArtefact %q: route path %q is reserved, bino serve uses it itself", live.Document.Name, path)
		}

		// Check that exactly one of artefact or layoutPages is set
		hasArtefact := route.Artifact != ""
		hasLayoutPages := len(route.LayoutPages) > 0

		if hasArtefact && hasLayoutPages {
			return fmt.Errorf("LiveReportArtefact %q: route %q has both artefact and layoutPages; only one is allowed", live.Document.Name, path)
		}
		if !hasArtefact && !hasLayoutPages {
			return fmt.Errorf("LiveReportArtefact %q: route %q must have either artefact or layoutPages", live.Document.Name, path)
		}

		// Validate referenced artifact exists
		if hasArtefact {
			if _, ok := artefactNames[route.Artifact]; !ok {
				return fmt.Errorf("LiveReportArtefact %q: route %q references unknown ReportArtefact %q", live.Document.Name, path, route.Artifact)
			}
		}

		// Validate referenced layoutPages exist
		if hasLayoutPages && layoutPageNames != nil {
			for _, lpRef := range route.LayoutPages {
				if lpRef.Page == "" {
					return fmt.Errorf("LiveReportArtefact %q: route %q has empty layoutPages entry", live.Document.Name, path)
				}
				// Skip glob patterns - they'll be validated at runtime
				if lpRef.IsGlob() {
					continue
				}
				if _, ok := layoutPageNames[lpRef.Page]; !ok {
					return fmt.Errorf("LiveReportArtefact %q: route %q references unknown LayoutPage %q", live.Document.Name, path, lpRef.Page)
				}
			}
		}

		if err := validateLiveQueryParams(live.Document.Name, path, route.QueryParams, dataSetNames); err != nil {
			return err
		}
	}

	// Validate PWA icon assets. Icons are served at the relative path
	// assets/files/<name>, so they must be image assets backed by a local file.
	if spec.PWA != nil {
		for i, icon := range spec.PWA.Icons {
			info, ok := assets[icon.Asset]
			if !ok {
				return fmt.Errorf("LiveReportArtefact %q: pwa icon[%d] references unknown Asset %q", live.Document.Name, i, icon.Asset)
			}
			if info.Type != "image" {
				return fmt.Errorf("LiveReportArtefact %q: pwa icon[%d] Asset %q has spec.type %q; must be \"image\"", live.Document.Name, i, icon.Asset, info.Type)
			}
			if !info.HasLocalPath {
				return fmt.Errorf("LiveReportArtefact %q: pwa icon[%d] Asset %q must use a source.localPath (PWA icons are served as local files)", live.Document.Name, i, icon.Asset)
			}
		}
	}

	return nil
}

// validateLiveQueryParams checks the params of one route: their names, their
// defaults and the DataSets of their options.
func validateLiveQueryParams(liveName, path string, params []LiveQueryParamSpec, dataSetNames map[string]struct{}) error {
	// Validate query param names are unique within this route
	paramNames := make(map[string]struct{}, len(params))
	for _, p := range params {
		if p.Name == "" {
			return fmt.Errorf("LiveReportArtefact %q: route %q has query param with empty name", liveName, path)
		}
		if _, ok := paramNames[p.Name]; ok {
			return fmt.Errorf("LiveReportArtefact %q: route %q has duplicate query param name %q", liveName, path, p.Name)
		}
		paramNames[p.Name] = struct{}{}

		if err := validateMultiple(p); err != nil {
			return fmt.Errorf("LiveReportArtefact %q: route %q: query param %q %w", liveName, path, p.Name, err)
		}
		defaults := p.Defaults
		if p.Default != nil {
			defaults = []string{*p.Default}
		}
		for _, value := range defaults {
			if value == "" {
				continue
			}
			subject := fmt.Sprintf("LiveReportArtefact %q: wrong default on route %q", liveName, path)
			if err := validateParamValue(subject, p.Name, value, ValueCheckSpec(p)); err != nil {
				return err
			}
		}
		if dataSetNames != nil && p.Options != nil && p.Options.Dataset != "" {
			if _, ok := dataSetNames[p.Options.Dataset]; !ok {
				return fmt.Errorf("LiveReportArtefact %q: route %q takes the options of query param %q from unknown DataSet %q", liveName, path, p.Name, p.Options.Dataset)
			}
		}
	}
	return nil
}

// validateMultiple checks what belongs to the field multiple of a query param.
func validateMultiple(p LiveQueryParamSpec) error {
	switch {
	case !p.Multiple && p.Defaults != nil:
		return errors.New("has a list as default, a list needs multiple: true")
	case !p.Multiple:
		return nil
	case p.Type != "select":
		return fmt.Errorf("has multiple: true, only the type select can have it (type: %s)", cmp.Or(p.Type, "string"))
	case len(p.Defaults) > MaxQueryParamValues:
		return fmt.Errorf("has a default with %d values, at most %d are allowed", len(p.Defaults), MaxQueryParamValues)
	case slices.ContainsFunc(p.Defaults, func(text string) bool { return !ValidRequestText(text) }):
		return errors.New("has a default with a character that is not allowed")
	case p.Options != nil && slices.ContainsFunc(p.Options.Items, func(item LiveQueryParamOptionItem) bool { return item.Value == "" }):
		return errors.New("has multiple: true and an option without a value. An empty value means that nothing is chosen, use optional: true for it")
	default:
		return nil
	}
}

// ValidLayoutPageParamTypes lists valid types for LayoutPage params.
var ValidLayoutPageParamTypes = map[string]struct{}{
	"":          {}, // default to string
	"string":    {},
	"number":    {},
	"boolean":   {},
	"select":    {},
	"date":      {},
	"date_time": {},
}

// ValidateLayoutPageParams validates the parameter definitions in a param-capable
// document (LayoutPage or a referenceable component kind).
// Returns a list of warnings and an error if validation fails.
func ValidateLayoutPageParams(doc Document) (warnings []string, err error) {
	if _, ok := ParamCapableKinds[doc.Kind]; !ok {
		return nil, nil
	}

	seenNames := make(map[string]struct{})
	for i, param := range doc.Params {
		// Name is required
		if param.Name == "" {
			return warnings, fmt.Errorf("%s %q: param[%d] missing required 'name' field", doc.Kind, doc.Name, i)
		}

		// Check for duplicate names
		if _, seen := seenNames[param.Name]; seen {
			return warnings, fmt.Errorf("%s %q: duplicate param name %q", doc.Kind, doc.Name, param.Name)
		}
		seenNames[param.Name] = struct{}{}

		// Validate type
		if _, valid := ValidLayoutPageParamTypes[param.Type]; !valid {
			return warnings, fmt.Errorf("%s %q: param %q has invalid type %q (valid: string, number, boolean, select, date, date_time)", doc.Kind, doc.Name, param.Name, param.Type)
		}

		// Validate select type has options
		if param.Type == "select" && (param.Options == nil || len(param.Options.Items) == 0) {
			return warnings, fmt.Errorf("%s %q: param %q of type 'select' requires options.items", doc.Kind, doc.Name, param.Name)
		}

		// Validate number type constraints
		if param.Type == "number" && param.Options != nil {
			if param.Options.Min != nil && param.Options.Max != nil && *param.Options.Min > *param.Options.Max {
				return warnings, fmt.Errorf("%s %q: param %q has min > max", doc.Kind, doc.Name, param.Name)
			}
		}
	}

	return warnings, nil
}

// ValidateLayoutPageRefParams validates parameter values against parameter definitions.
// Returns warnings for unknown params (params passed but not defined) and errors for:
// - Missing required params
// - Invalid param values (type mismatch, out of range, etc.)
//
// The pageDocs map should contain all LayoutPage documents keyed by name.
func ValidateLayoutPageRefParams(ref LayoutPageRef, pageDocs map[string]Document) (warnings []string, err error) {
	pageDoc, found := pageDocs[ref.Page]
	if !found {
		// Page not found - this will be caught elsewhere
		return nil, nil
	}

	return ValidateRefParams("LayoutPage", ref.Page, ref.Params, pageDoc.Params)
}

// ValidateRefParams validates parameter values passed by a reference against the
// target document's parameter definitions.
// Returns warnings for unknown params (params passed but not defined) and errors for:
// - Missing required params
// - Invalid param values (type mismatch, out of range, etc.)
func ValidateRefParams(targetKind, targetName string, refParams map[string]string, declared []LayoutPageParamSpec) (warnings []string, err error) {
	subject := fmt.Sprintf("%s %q", targetKind, targetName)

	// Build param definitions map
	paramDefs := make(map[string]LayoutPageParamSpec)
	for _, p := range declared {
		paramDefs[p.Name] = p
	}

	// Check for unknown params (warn but don't error)
	for paramName := range refParams {
		if _, defined := paramDefs[paramName]; !defined {
			warnings = append(warnings, fmt.Sprintf("%s: unknown param %q passed (not defined in metadata.params)", subject, paramName))
		}
	}

	// Check required params are provided
	for _, paramDef := range declared {
		_, provided := refParams[paramDef.Name]
		hasDefault := paramDef.Default != nil

		if paramDef.Required && !provided && !hasDefault {
			return warnings, fmt.Errorf("%s: missing required param %q", subject, paramDef.Name)
		}
	}

	// Validate param values
	for paramName, paramValue := range refParams {
		paramDef, defined := paramDefs[paramName]
		if !defined {
			continue // Already warned about unknown params
		}

		if err := validateParamValue(subject, paramName, paramValue, paramDef); err != nil {
			return warnings, err
		}
	}

	return warnings, nil
}

// validateParamValue validates a single param value written in a manifest against its definition.
func validateParamValue(subject, paramName, value string, def LayoutPageParamSpec) error {
	// Value might contain ${VAR} which can't be validated statically
	if containsVarReference(value) {
		return nil
	}
	return CheckParamValue(subject, paramName, normalizeDateParam(def.Type, value), def)
}

// dateTimeLayouts are the accepted date_time forms: what a datetime-local input sends, and RFC 3339.
var dateTimeLayouts = []string{"2006-01-02T15:04", "2006-01-02T15:04:05", time.RFC3339}

// CheckParamValue checks a final param value against the declared type and options.
// Unlike manifest validation it does not skip a value that contains ${VAR}.
// The subject identifies the target document in messages, e.g. `LayoutPage "sales"`.
func CheckParamValue(subject, paramName, value string, def LayoutPageParamSpec) error {
	switch def.Type {
	case "number":
		// The whole value must be a decimal number. ParseFloat also takes hex floats
		// and digit underscores, which SQL reads differently.
		num, err := strconv.ParseFloat(value, 64)
		if err != nil || strings.ContainsAny(value, "xXpP_") || math.IsNaN(num) || math.IsInf(num, 0) {
			return fmt.Errorf("%s: param %q value %q is not a valid number", subject, paramName, value)
		}
		// Check range constraints
		if def.Options != nil {
			if def.Options.Min != nil && num < *def.Options.Min {
				return fmt.Errorf("%s: param %q value %v is below minimum %v", subject, paramName, num, *def.Options.Min)
			}
			if def.Options.Max != nil && num > *def.Options.Max {
				return fmt.Errorf("%s: param %q value %v is above maximum %v", subject, paramName, num, *def.Options.Max)
			}
		}

	case "boolean":
		if value != "true" && value != "false" {
			return fmt.Errorf("%s: param %q value %q is not a valid boolean (must be 'true' or 'false')", subject, paramName, value)
		}

	case "date":
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			return fmt.Errorf("%s: param %q value %q is not a valid date (expected YYYY-MM-DD)", subject, paramName, value)
		}

	case "date_time":
		valid := false
		for _, layout := range dateTimeLayouts {
			if _, err := time.Parse(layout, value); err == nil {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("%s: param %q value %q is not a valid date_time (expected YYYY-MM-DDTHH:MM, YYYY-MM-DDTHH:MM:SS or RFC 3339)", subject, paramName, value)
		}

	case "select":
		if def.Options == nil || len(def.Options.Items) == 0 {
			return nil // No items to validate against
		}
		valid := false
		for _, item := range def.Options.Items {
			if item.Value == value {
				valid = true
				break
			}
		}
		if !valid {
			var validValues []string
			for _, item := range def.Options.Items {
				validValues = append(validValues, item.Value)
			}
			return fmt.Errorf("%s: param %q value %q is not a valid option (valid: %v)", subject, paramName, value, validValues)
		}
	}

	return nil
}

// ValueCheckSpec adapts a query param to the spec CheckParamValue takes.
// Both ends of a number_range are plain numbers.
func ValueCheckSpec(p LiveQueryParamSpec) LayoutPageParamSpec {
	spec := LayoutPageParamSpec{Type: p.Type}
	if p.Type == "number_range" {
		spec.Type = "number"
	}
	if p.Options != nil {
		spec.Options = &LayoutPageParamOptions{Min: p.Options.Min, Max: p.Options.Max}
		// The sidebar offers the dataset rows when a dataset is set, so the static items are not the valid set.
		if p.Options.Dataset == "" {
			for _, item := range p.Options.Items {
				spec.Options.Items = append(spec.Options.Items, LayoutPageParamOptionItem(item))
			}
		}
	}
	return spec
}

// containsVarReference checks if a string contains ${VAR} syntax.
func containsVarReference(s string) bool {
	return len(s) >= 4 && (s[0] == '$' && s[1] == '{' || containsSubstr(s, "${"))
}

// containsSubstr is a simple substring check.
func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
