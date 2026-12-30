// Package serve generates the HTML shell, navigation script, and query
// parameter handling for serving LiveReportArtefacts over HTTP. It contains
// the render-side logic of `bino serve`; the HTTP handlers and caching live
// in internal/cli.
package serve

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// QueryParamValidationResult holds the result of query parameter validation.
type QueryParamValidationResult struct {
	Params       map[string]string  // Merged parameters (request values + defaults) for the cache key, more values of one with "\x00" between them
	Values       config.QueryValues // The same parameters, with request values and defaults apart
	MissingNames []string           // Names of missing required parameters and of parameters with a rejected value
	Invalid      []InvalidParam     // The rejected values
}

// InvalidParam is a request value that the page cannot use.
type InvalidParam struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Reason string `json:"reason"` // a sentence for the reader of the page
}

// IsValid returns true if no required parameter is missing and no value was rejected.
func (r QueryParamValidationResult) IsValid() bool {
	return len(r.MissingNames) == 0
}

// ValidateAndMergeQueryParams validates query parameters against route spec.
// Returns merged params (request values + defaults) and list of missing required params.
// Missing params are reported in the result, not as an error.
// A request value that breaks the declared type or options is not merged; its param is listed as missing too.
// Defaults are not checked here, config.ValidateLiveArtefact does it at startup. A request value that equals the default counts as the default.
// For select type params with static items, also adds {name}_LABEL with the label from the option item.
// The values of a param with multiple are data also when they are the default: Values.Sent has them as a list.
func ValidateAndMergeQueryParams(routeSpec config.LiveRouteSpec, requestQuery map[string][]string) QueryParamValidationResult {
	result := QueryParamValidationResult{
		Params:       make(map[string]string),
		Values:       config.QueryValues{Sent: make(map[string]config.QueryValue), Defaults: make(map[string]string), RangeEnds: make(map[string]string)},
		MissingNames: nil,
	}

	// Build param spec lookup for label resolution
	paramSpecs := make(map[string]config.LiveQueryParamSpec)
	for _, p := range routeSpec.QueryParams {
		paramSpecs[p.Name] = p
		if p.Type == "number_range" && p.Options != nil && p.Options.Max != nil {
			result.Values.RangeEnds[p.Name+"_max"] = strconv.FormatFloat(*p.Options.Max, 'f', -1, 64)
		}
	}

	// Apply defaults first
	defaults := routeSpec.GetQueryParamDefaults()
	for name, defaultVal := range defaults {
		result.Params[name] = defaultVal
		// Add _LABEL for select params with static items
		if s, ok := paramSpecs[name]; ok && s.Type == "select" && s.Options != nil && len(s.Options.Items) > 0 {
			result.Params[name+"_LABEL"] = lookupLiveSelectLabel(s.Options.Items, defaultVal)
		}
	}
	maps.Copy(result.Values.Defaults, result.Params)

	// Override with request values (only for declared params)
	for _, p := range routeSpec.QueryParams {
		if p.Multiple {
			list, invalid := requestList(p, requestQuery[p.Name], routeSpec.Language)
			if invalid != nil {
				result.MissingNames = append(result.MissingNames, p.Name)
				result.Invalid = append(result.Invalid, *invalid)
				continue
			}
			result.setList(p, list)
			continue
		}
		spec := config.ValueCheckSpec(p)
		value, sent, valid := requestValue(requestQuery, p.Name, spec)
		refused, reason := value, valueRule(p, routeSpec.Language)
		var maxValue string
		var maxSent bool
		if valid && p.Type == "number_range" {
			// The range slider sends its upper end as NAME_max.
			maxValue, maxSent, valid = requestValue(requestQuery, p.Name+"_max", spec)
			refused = maxValue
			if valid && sent && maxSent {
				refused = value + inLanguage(routeSpec.Language, " to ", " bis ") + maxValue
				reason = inLanguage(routeSpec.Language, "The first number must not be greater than the second one.",
					"Die erste Zahl darf nicht größer sein als die zweite.")
				lo, errLo := strconv.ParseFloat(value, 64)
				hi, errHi := strconv.ParseFloat(maxValue, 64)
				valid = errLo == nil && errHi == nil && lo <= hi
			}
		}
		if !valid {
			result.MissingNames = append(result.MissingNames, p.Name)
			result.Invalid = append(result.Invalid, InvalidParam{Name: p.Name, Value: refused, Reason: reason})
			continue
		}
		send := func(name, text string) {
			result.Params[name] = text
			result.Values.Sent[name] = config.QueryValue{Text: text, Limited: !isFreeText(p)}
		}
		if maxSent {
			send(p.Name+"_max", maxValue)
		}
		// The parameter form trims a default before it sends it back.
		if sent && (p.Default == nil || value != *p.Default && value != strings.TrimSpace(*p.Default)) {
			send(p.Name, value)
			// Add _LABEL for select params with static items
			if p.Type == "select" && p.Options != nil && len(p.Options.Items) > 0 {
				send(p.Name+"_LABEL", lookupLiveSelectLabel(p.Options.Items, value))
			}
		}
	}

	// Check for missing required params (params with no default)
	for _, requiredName := range routeSpec.GetRequiredQueryParams() {
		if _, ok := result.Params[requiredName]; !ok && !slices.Contains(result.MissingNames, requiredName) {
			result.MissingNames = append(result.MissingNames, requiredName)
		}
	}

	return result
}

// requestValue returns the first request value sent under name and whether it
// satisfies spec. An empty value that the declared type cannot hold counts as
// not sent, so the default applies.
func requestValue(requestQuery map[string][]string, name string, spec config.LayoutPageParamSpec) (value string, sent, valid bool) {
	values := requestQuery[name]
	if len(values) == 0 {
		return "", false, true
	}
	err := config.CheckParamValue("query", name, values[0], spec)
	switch {
	case !config.ValidRequestText(values[0]):
		return values[0], true, false
	case err == nil:
		return values[0], true, true
	case values[0] == "":
		return "", false, true
	default:
		return values[0], true, false
	}
}

// setList adds the values that a request sent for p, a param with multiple, or
// the default when list is nil.
func (r *QueryParamValidationResult) setList(p config.LiveQueryParamSpec, list []string) {
	labelsOf := func(list []string) []string {
		labels := make([]string, len(list))
		for i, value := range list {
			labels[i] = lookupLiveSelectLabel(p.Options.Items, value)
		}
		return labels
	}
	hasLabels := p.Options != nil && len(p.Options.Items) > 0
	if p.Defaults != nil {
		defaults := sortedValues(p, p.Defaults)
		r.Values.Defaults[p.Name] = strings.Join(defaults, ", ")
		if hasLabels {
			r.Values.Defaults[p.Name+"_LABEL"] = strings.Join(labelsOf(defaults), ", ")
		}
		if list == nil {
			list = defaults
		}
	}
	if list == nil {
		return
	}
	r.Params[p.Name] = strings.Join(list, "\x00")
	r.Values.Sent[p.Name] = config.ListValue(list, !isFreeText(p))
	if hasLabels {
		r.Values.Sent[p.Name+"_LABEL"] = config.ListValue(labelsOf(list), !isFreeText(p))
	}
}

// requestList returns the values that a request sent for p, a param with
// multiple, or nil when the default applies. invalid is the first refused value.
// language is the one of the page.
func requestList(p config.LiveQueryParamSpec, values []string, language string) (list []string, invalid *InvalidParam) {
	if len(values) > config.MaxQueryParamValues {
		return nil, &InvalidParam{
			Name:   p.Name,
			Value:  fmt.Sprintf(inLanguage(language, "%d values", "%d Werte"), len(values)),
			Reason: fmt.Sprintf(inLanguage(language, "Choose at most %d values.", "Bitte höchstens %d Werte wählen."), config.MaxQueryParamValues),
		}
	}
	spec := config.ValueCheckSpec(p)
	for _, value := range values {
		if value != "" && (!config.ValidRequestText(value) || config.CheckParamValue("query", p.Name, value, spec) != nil) {
			reason := inLanguage(language, "Choose values from the list. %q is not one of them.", "Bitte Werte aus der Liste wählen. %q gehört nicht dazu.")
			return nil, &InvalidParam{Name: p.Name, Value: value, Reason: fmt.Sprintf(reason, value)}
		}
	}
	list = sortedValues(p, values)
	if len(values) == 0 || list[0] == "" && !p.Optional {
		return nil, nil
	}
	return list, nil
}

// sortedValues returns each of values once, in the order of the static items or
// by text. So the same choice is always the same query. Empty values do not
// count next to others, alone they are one: nothing is chosen.
func sortedValues(p config.LiveQueryParamSpec, values []string) []string {
	list := slices.DeleteFunc(slices.Clone(values), func(value string) bool { return value == "" })
	if len(list) == 0 {
		return []string{""}
	}
	position := func(value string) int {
		if p.Options == nil || p.Options.Dataset != "" {
			return 0
		}
		return slices.IndexFunc(p.Options.Items, func(item config.LiveQueryParamOptionItem) bool { return item.Value == value })
	}
	slices.SortFunc(list, func(a, b string) int {
		return cmp.Or(cmp.Compare(position(a), position(b)), cmp.Compare(a, b))
	})
	return slices.Compact(list)
}

// valueRule says in language which values p takes.
func valueRule(p config.LiveQueryParamSpec, language string) string {
	say := func(english, german string) string { return inLanguage(language, english, german) }
	number := func(value float64) string {
		text := strconv.FormatFloat(value, 'f', -1, 64)
		return say(text, strings.Replace(text, ".", ",", 1))
	}
	switch p.Type {
	case "number", "number_range":
		var lo, hi string
		if p.Options != nil && p.Options.Min != nil {
			lo = number(*p.Options.Min)
		}
		if p.Options != nil && p.Options.Max != nil {
			hi = number(*p.Options.Max)
		}
		switch {
		case lo != "" && hi != "":
			return say("Enter a number from "+lo+" to "+hi+".", "Bitte eine Zahl von "+lo+" bis "+hi+" eingeben.")
		case lo != "":
			return say("Enter a number of at least "+lo+".", "Bitte eine Zahl ab "+lo+" eingeben.")
		case hi != "":
			return say("Enter a number of at most "+hi+".", "Bitte eine Zahl bis "+hi+" eingeben.")
		}
		return say("Enter a number.", "Bitte eine Zahl eingeben.")
	case "date":
		return say("Enter a date, for example 2026-12-31.", "Bitte ein Datum eingeben, zum Beispiel 2026-12-31.")
	case "date_time":
		return say("Enter a date and a time, for example 2026-12-31T14:30.", "Bitte ein Datum mit Uhrzeit eingeben, zum Beispiel 2026-12-31T14:30.")
	case "select":
		return say("Choose a value from the list.", "Bitte einen Wert aus der Liste wählen.")
	default:
		return say("The text has a character that is not allowed.", "Der Text hat ein Zeichen, das nicht erlaubt ist.")
	}
}

// RefusedParams returns the params of a route whose value from query a document
// refuses. names are references that a param provides, like NAME_max.
func RefusedParams(routeSpec config.LiveRouteSpec, query url.Values, names []string) []InvalidParam {
	reason := inLanguage(routeSpec.Language, "The report cannot use this value.", "Der Bericht kann diesen Wert nicht verwenden.")
	var refused []InvalidParam
	for _, p := range routeSpec.QueryParams {
		value := query.Get(p.Name)
		if p.Multiple {
			value = strings.Join(query[p.Name], ", ")
		}
		if !slices.Contains(names, p.Name) && !slices.Contains(names, p.Name+"_LABEL") {
			if !slices.Contains(names, p.Name+"_max") {
				continue
			}
			value = query.Get(p.Name + "_max")
		}
		refused = append(refused, InvalidParam{Name: p.Name, Value: value, Reason: reason})
	}
	return refused
}

// isFreeText reports whether neither the type nor a static option list limits the values of p.
func isFreeText(p config.LiveQueryParamSpec) bool {
	switch p.Type {
	case "number", "number_range", "date", "date_time":
		return false
	case "select":
		return p.Options == nil || p.Options.Dataset != "" || len(p.Options.Items) == 0
	default:
		return true
	}
}

// lookupLiveSelectLabel finds the label for a given value in a list of live select option items.
// If the value is not found or has no label, the value itself is returned.
func lookupLiveSelectLabel(items []config.LiveQueryParamOptionItem, value string) string {
	for _, item := range items {
		if item.Value == value {
			if item.Label != "" {
				return item.Label
			}
			return value // No label defined, use value
		}
	}
	return value // Value not found in items, use value as-is
}

// queryParamInfo holds info about a query parameter for JSON serialization.
type queryParamInfo struct {
	Name        string             `json:"name"`
	Label       string             `json:"label,omitempty"`
	Type        string             `json:"type"` // string, number, number_range, select, date, date_time
	Default     *string            `json:"default,omitempty"`
	Multiple    bool               `json:"multiple,omitempty"`
	Defaults    []string           `json:"defaults,omitempty"` // the default of a parameter with multiple
	Description string             `json:"description,omitempty"`
	Required    bool               `json:"required"`
	Options     *queryParamOptions `json:"options,omitempty"`
	// OptionsFailed is set when the options of a dataset-backed select could not be loaded.
	OptionsFailed bool `json:"optionsFailed,omitempty"`
	// AllowEmpty is set when an empty request value is a value, with multiple it
	// means that nothing is chosen. Else the page uses the default.
	AllowEmpty bool `json:"allowEmpty,omitempty"`
}

// queryParamOptions holds options for select, number, and number_range type parameters.
type queryParamOptions struct {
	Items []QueryParamOptionItem `json:"items,omitempty"`
	Min   *float64               `json:"min,omitempty"`
	Max   *float64               `json:"max,omitempty"`
	Step  *float64               `json:"step,omitempty"`
}

// QueryParamOptionItem holds a single option for select type parameters.
type QueryParamOptionItem struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// DatasetOptions holds the select options loaded from DataSets.
type DatasetOptions struct {
	Items  map[string][]QueryParamOptionItem // options per parameter name
	Failed map[string]bool                   // parameters whose options could not be loaded
}

// ResolveDatasetOptions resolves select options from datasets for a route's query parameters.
// Each DataSet runs once, even when several parameters read it. A DataSet that
// fails is logged and its parameters are marked in Failed, so the panel can tell
// it apart from a query that returned no rows. No other DataSet runs.
// constraintCtx is what the page checks the constraints of docs against. A
// DataSet that they leave undecided fails.
func ResolveDatasetOptions(ctx context.Context, workdir string, docs []config.Document, constraintCtx *reportspec.ConstraintContext, routeSpec config.LiveRouteSpec, session *duckdb.Session) DatasetOptions {
	result := DatasetOptions{Items: make(map[string][]QueryParamOptionItem), Failed: make(map[string]bool)}

	// Find parameters that need dataset resolution
	var params []config.LiveQueryParamSpec
	for _, p := range routeSpec.QueryParams {
		if p.Options != nil && p.Options.Dataset != "" {
			params = append(params, p)
		}
	}

	if len(params) == 0 {
		return result
	}

	docs = dataset.RunDocs(docs, func(name string) bool {
		return slices.ContainsFunc(params, func(p config.LiveQueryParamSpec) bool { return p.Options.Dataset == name })
	})
	docs = slices.DeleteFunc(docs, func(doc config.Document) bool {
		match, err := reportspec.EvaluateParsedConstraints(doc.Constraints, constraintCtx)
		return err == nil && !match
	})
	undecided := dataset.UndecidedNames(docs, constraintCtx)
	docs = dataset.WithoutUndecidedSecrets(ctx, docs, undecided)

	// Execute datasets
	execOpts := &dataset.ExecuteOptions{Session: session, ContinueOnQueryError: true, NoCache: true}
	datasetResults, _, err := dataset.Execute(ctx, workdir, docs, execOpts)
	// The errors are not logged: they can carry DataSource connection details.
	if err != nil {
		logx.FromContext(ctx).Warnf("serve: loading select options failed")
		for _, p := range params {
			result.Failed[p.Name] = true
		}
		return result
	}

	// Build lookup of dataset results
	datasetResultMap := make(map[string]json.RawMessage)
	for _, r := range datasetResults {
		datasetResultMap[r.Name] = r.Data
	}

	// Resolve options for each parameter
	for _, paramSpec := range params {
		// Parse dataset result as array of objects
		var rows []map[string]any
		data, ok := datasetResultMap[paramSpec.Options.Dataset]
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber() // a float64 prints 4711000001 as 4.711000001e+09
		if !ok || undecided["DataSet:"+paramSpec.Options.Dataset] != nil || dec.Decode(&rows) != nil {
			result.Failed[paramSpec.Name] = true
			logx.FromContext(ctx).Warnf("serve: options of %s could not be loaded from DataSet %s", paramSpec.Name, paramSpec.Options.Dataset)
			continue
		}

		valueCol := paramSpec.Options.ValueColumn
		labelCol := paramSpec.Options.LabelColumn
		if labelCol == "" {
			labelCol = valueCol
		}

		items := make([]QueryParamOptionItem, 0, len(rows))
		for _, row := range rows {
			valueRaw, ok := row[valueCol]
			if !ok {
				continue
			}
			value := fmt.Sprintf("%v", valueRaw)

			label := value
			if labelRaw, ok := row[labelCol]; ok {
				label = fmt.Sprintf("%v", labelRaw)
			}

			items = append(items, QueryParamOptionItem{
				Value: value,
				Label: label,
			})
		}

		result.Items[paramSpec.Name] = items
	}

	return result
}
