package cli

import (
	"context"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
)

// LoadDraft implements mcp.Deps.LoadDraft. It loads the tree a build with this
// overlay reads, with the variables a build has.
func (a *cliAuthoring) LoadDraft(ctx context.Context, dir string) (docs []config.Document, problems []error, err error) {
	overlay, err := newBuildOverlay(a.root, dir)
	if err != nil {
		return nil, nil, err
	}
	defer overlay.Close() //nolint:errcheck // a temporary tree
	opts := config.LoadOptions{KindProvider: a.kinds, CollectErrors: &problems}
	// the build itself reports a bino.toml that cannot be read
	if cfg, err := pathutil.LoadProjectConfig(a.root); err == nil {
		// the real environment wins, see pathutil.CommandEnv.Apply
		opts.Lookup = config.ChainLookup(config.EnvLookup(), config.MapLookup(cfg.Build.Env.Values))
	}
	docs, err = config.LoadDirWithOptions(ctx, overlay.Root, opts)
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if err != nil {
		problems = append(problems, err)
	}
	for i := range problems {
		problems[i] = overlay.WrapError(problems[i])
	}
	return docs, problems, nil
}
