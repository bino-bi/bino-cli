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

// checkServeParams reports the ${NAME} references that never get a value. What
// a route uses is checked against the params of that route, any other document
// against those of the whole app.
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

// openFixedText returns the references without a value in the titles of the app
// and in the queryParams of its routes. They do not take parameters, also not
// those that the route declares. route says where the reference is.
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
