package cli

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/report/serve"
)

// undeclaredParamHint says how a ${NAME} gets a value, for serve and for lint.
const undeclaredParamHint = "Add the name to the queryParams of the route (NAME_max needs a number_range with options.max, NAME_LABEL needs a select with static items) " +
	"or to the metadata.params of the page or component that uses it, give the reference a default like ${NAME:x}, or set the environment variable"

// misplacedListHint says where the values of a parameter with multiple can go,
// for serve and for lint.
const misplacedListHint = "A query or a filter takes them in one form only, WHERE region IN ('${NAME}'): the string has only the reference in it and " +
	"stands directly in the brackets of an IN that compares a column. PRQL and a query that sets a _spec_*_filter column do not take them. " +
	"In the params of a page or a component, and as a value in the where of a mapping, write only the reference, NAME: \"${NAME}\". " +
	"Fields that only show a text get the values with a comma between them, all other fields take one value"

// checkServeParams reports the ${NAME} references that never get a value, and
// those with a list of values in a place that takes one. What a route uses is
// checked against the params of that route, any other document against those of
// the whole app.
func checkServeParams(ctx context.Context, live config.LiveArtefact, docs []config.Document, provider config.KindProvider) error {
	undeclared, err := undeclaredParams(ctx, live, docs, provider)
	if err != nil {
		return err
	}
	if len(undeclared) > 0 {
		lines := make([]string, len(undeclared))
		for i, u := range undeclared {
			lines[i] = fmt.Sprintf("route %q: %s %q (%s #%d) uses ${%s}", u.route, u.kind, u.doc, u.file, u.position, u.name)
		}
		return fmt.Errorf("undeclared parameters. %s:\n  %s", undeclaredParamHint, strings.Join(lines, "\n  "))
	}

	misplaced, err := misplacedLists(ctx, live, docs, provider)
	if err != nil {
		return err
	}
	if len(misplaced) > 0 {
		lines := make([]string, len(misplaced))
		for i, m := range misplaced {
			lines[i] = fmt.Sprintf("route %q: %s %q (%s #%d) %s", m.route, m.Kind, m.Doc, m.File, m.Position, m.problem())
		}
		return fmt.Errorf("parameters with multiple in a place that does not take them. %s:\n  %s", misplacedListHint, strings.Join(lines, "\n  "))
	}

	return config.CheckMissingEnvVarsExcluding(docs, appParamNames(live, docs))
}

// appParamNames returns the names that count as declared in a document that no
// route uses.
func appParamNames(live config.LiveArtefact, docs []config.Document) map[string]struct{} {
	names := live.Spec.QueryParamNames()
	maps.Copy(names, config.CollectLayoutPageParamNames(docs))
	return names
}

// undeclaredParam is a ${name} without a value in a document that a route uses.
type undeclaredParam struct {
	route, kind, doc, file string
	position               int
	name                   string
}

// undeclaredParams returns the references without a value on the routes of live.
func undeclaredParams(ctx context.Context, live config.LiveArtefact, docs []config.Document, provider config.KindProvider) ([]undeclaredParam, error) {
	templates, err := config.NewRequestTemplates(docs, live.Spec.QueryParamNames(), config.OpenNames(docs), provider)
	if err != nil {
		return nil, err
	}
	cfg := &serveRouteConfig{LiveArtefact: live, BaseDocs: docs}
	var undeclared []undeclaredParam
	for _, path := range slices.Sorted(maps.Keys(live.Spec.Routes)) {
		request := &serveRequest{cfg: cfg, templates: templates, routePath: path, routeSpec: live.Spec.Routes[path]}
		undeclared = append(undeclared, request.undeclared(ctx)...)
	}
	return undeclared, nil
}

// misplacedList is a field that does not take the values of a parameter with
// multiple.
type misplacedList struct {
	route string
	config.ListPlace
	isDefault bool // it takes other values
}

func (m misplacedList) problem() string {
	written := "${" + m.Name + "}"
	uses := "uses " + written
	if m.Param != "" && m.Param != m.Name {
		written = "${" + m.Param + "}"
		uses = fmt.Sprintf("uses %s, which has the values of ${%s},", written, m.Name)
	}
	switch {
	case m.isDefault:
		return fmt.Sprintf("%s in %s, which does not take a character in its default", uses, m.Path)
	case m.IsSQL:
		return fmt.Sprintf("%s in %s, write IN ('%s')", uses, m.Path, written)
	default:
		return fmt.Sprintf("%s in %s, which takes one value only", uses, m.Path)
	}
}

// misplacedLists fills the documents of each route of live as a request does,
// with two values for each parameter with multiple, and returns the fields that
// do not take them.
func misplacedLists(ctx context.Context, live config.LiveArtefact, docs []config.Document, provider config.KindProvider) ([]misplacedList, error) {
	templates, err := config.NewRequestTemplates(docs, live.Spec.QueryParamNames(), nil, provider)
	if err != nil {
		return nil, err
	}
	cfg := &serveRouteConfig{LiveArtefact: live, BaseDocs: docs}
	var misplaced []misplacedList
	for _, path := range slices.Sorted(maps.Keys(live.Spec.Routes)) {
		request := &serveRequest{cfg: cfg, templates: templates, routePath: path, routeSpec: live.Spec.Routes[path]}
		values := serve.ValidateAndMergeQueryParams(request.routeSpec, nil).Values
		test := values
		test.Sent = make(map[string]config.QueryValue)
		for _, p := range request.routeSpec.QueryParams {
			if p.Required() {
				values.Defaults[p.Name] = exampleValue(p)
			}
			if !p.Multiple {
				continue
			}
			test.Sent[p.Name] = config.ListValue([]string{"a", "b"}, false)
			if p.Options != nil && len(p.Options.Items) > 0 {
				test.Sent[p.Name+"_LABEL"] = test.Sent[p.Name]
			}
		}
		places := request.listPlaces(ctx, test)
		for _, place := range places {
			misplaced = append(misplaced, misplacedList{route: path, ListPlace: place})
		}
		for _, place := range request.listPlaces(ctx, values) {
			if !slices.Contains(places, place) {
				misplaced = append(misplaced, misplacedList{route: path, ListPlace: place, isDefault: true})
			}
		}
	}
	return misplaced, nil
}

// exampleValue is a value that a request can send for p. It is empty for a free
// text and for a date, which stand next to a list only in quotes. It goes into
// a query as it is, so an option with a quote is no example.
func exampleValue(p config.LiveQueryParamSpec) string {
	if p.Options != nil {
		for _, item := range p.Options.Items {
			if !strings.ContainsAny(item.Value, `'\`) {
				return item.Value
			}
		}
	}
	if p.Type == "number" || p.Type == "number_range" {
		return "1"
	}
	return ""
}

// listPlaces returns the fields on the route that do not take the lists in values.
func (r *serveRequest) listPlaces(ctx context.Context, values config.QueryValues) []config.ListPlace {
	if len(values.Sent) == 0 {
		return nil
	}
	values.Lists = &config.ListCheck{}
	if docs, err := r.fill(ctx, values); err == nil {
		// The params of a page or a component are filled when it is drawn. A
		// request reports the error.
		_, _ = r.draw(ctx, docs, values, pipeline.FrameRenderOptions{UsesOnly: true}) //nolint:errcheck // see above
	}
	return values.Lists.Places
}

// openFixedText returns the references without a value in the titles of the app,
// in its shell and in the queryParams of its routes. They do not take parameters,
// also not those that the route declares. route says where the reference is.
func openFixedText(live config.LiveArtefact, docs []config.Document, provider config.KindProvider) ([]undeclaredParam, error) {
	templates, err := config.NewRequestTemplates(docs, live.Spec.QueryParamNames(), config.OpenNames(docs), provider)
	if err != nil {
		return nil, err
	}
	var open []undeclaredParam
	add := func(place string, doc config.Document, path ...string) {
		for _, name := range templates.OpenReferences(doc, nil, path...) {
			open = append(open, undeclaredParam{route: place, kind: doc.Kind, doc: doc.Name, file: doc.File, position: doc.Position, name: name})
		}
	}
	add("the title", live.Document, "spec", "title")
	add("the shell", live.Document, "spec", "shell")
	for _, path := range slices.Sorted(maps.Keys(live.Spec.Routes)) {
		route := live.Spec.Routes[path]
		add(fmt.Sprintf("the queryParams of route %q", path), live.Document, "spec", "routes", path, "queryParams")
		title := fmt.Sprintf("the title of route %q", path)
		add(title, live.Document, "spec", "routes", path, "title")
		if route.Title != "" || route.Artifact == "" {
			continue
		}
		request := &serveRequest{cfg: &serveRouteConfig{LiveArtefact: live}, routePath: path, routeSpec: route}
		if artefact, err := request.artefactDoc(docs); err == nil {
			add(title, artefact, "spec", "title")
		}
	}
	return open, nil
}

// undeclared returns the references without a value in the documents that the
// route uses.
func (r *serveRequest) undeclared(ctx context.Context) []undeclaredParam {
	values := serve.ValidateAndMergeQueryParams(r.routeSpec, nil).Values
	for _, name := range r.routeSpec.GetRequiredQueryParams() {
		values.Defaults[name] = "" // each request has a value
	}
	docs, err := r.fill(ctx, values)
	if err != nil {
		docs = r.cfg.BaseDocs // a default does not fit its place, a request reports it
	}
	artefact, err := r.artefactDoc(docs)
	if err != nil {
		return nil // the check of the artefact reports it
	}
	constraintCtx, err := config.ServeConstraintContext(artefact)
	if err != nil {
		return nil // a request reports it
	}
	opts := pipeline.FrameRenderOptions{UsesOnly: true}
	for _, p := range r.routeSpec.QueryParams {
		if p.Options != nil && p.Options.Dataset != "" {
			opts.OptionSets = append(opts.OptionSets, p.Options.Dataset)
		}
	}
	result, err := r.draw(ctx, docs, values, opts)
	if err != nil {
		result.Uses = nil // a request reports it
	}

	declared := r.routeSpec.DeclaredNames()
	var undeclared []undeclaredParam
	add := func(doc config.Document, names []string) {
		docName, _, _ := strings.Cut(doc.Name, "#") // the values of its params follow the name of a page
		for _, name := range names {
			u := undeclaredParam{route: r.routePath, kind: doc.Kind, doc: docName, file: doc.File, position: doc.Position, name: name}
			if _, ok := declared[name]; !ok && !slices.Contains(undeclared, u) {
				undeclared = append(undeclared, u)
			}
		}
	}
	if r.routeSpec.Artifact != "" {
		add(artefact, r.templates.OpenReferences(artefact, constraintCtx, "spec", "layoutPages"))
	} else {
		add(artefact, r.templates.OpenReferences(artefact, constraintCtx, "spec", "routes", r.routePath, "layoutPages"))
	}
	for _, doc := range result.Uses {
		add(doc, r.templates.OpenReferences(doc, constraintCtx))
	}
	return undeclared
}
