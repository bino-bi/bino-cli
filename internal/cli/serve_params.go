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

// checkServeParams reports the ${NAME} references that never get a value. What
// a route uses is checked against the params of that route, any other document
// against those of the whole app.
func checkServeParams(ctx context.Context, live config.LiveArtefact, docs []config.Document, provider config.KindProvider) error {
	queryNames := live.Spec.QueryParamNames()
	templates, err := config.NewRequestTemplates(docs, queryNames, config.OpenNames(docs), provider)
	if err != nil {
		return err
	}
	cfg := &serveRouteConfig{LiveArtefact: live, BaseDocs: docs}
	var undeclared []string
	for _, path := range slices.Sorted(maps.Keys(live.Spec.Routes)) {
		request := &serveRequest{cfg: cfg, templates: templates, routePath: path, routeSpec: live.Spec.Routes[path]}
		undeclared = append(undeclared, request.undeclared(ctx)...)
	}
	if len(undeclared) > 0 {
		return fmt.Errorf("undeclared parameters. Add each name to the queryParams of the route (NAME_max needs a number_range with options.max, NAME_LABEL needs a select with static items) or to the metadata.params of the page or component that uses it, give the reference a default like ${NAME:x}, or set the environment variable:\n  %s", strings.Join(undeclared, "\n  "))
	}

	maps.Copy(queryNames, config.CollectLayoutPageParamNames(docs))
	return config.CheckMissingEnvVarsExcluding(docs, queryNames)
}

// undeclared returns a line for each reference without a value in the documents
// that the route uses.
func (r *serveRequest) undeclared(ctx context.Context) []string {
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
	var lines []string
	add := func(doc config.Document, names []string) {
		docName, _, _ := strings.Cut(doc.Name, "#") // the values of its params follow the name of a page
		for _, name := range names {
			line := fmt.Sprintf("route %q: %s %q (%s #%d) uses ${%s}", r.routePath, doc.Kind, docName, doc.File, doc.Position, name)
			if _, ok := declared[name]; !ok && !slices.Contains(lines, line) {
				lines = append(lines, line)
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
	return lines
}
