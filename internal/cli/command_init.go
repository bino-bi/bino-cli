package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"bino.bi/bino/internal/engine"
	"bino.bi/bino/internal/hooks"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/plugin"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/runtimecfg"
	"bino.bi/bino/internal/version"
)

// commandEnv holds common state produced by initCommandEnv. The build, preview,
// and serve commands all share the same startup sequence; this struct captures
// its result so each command's RunE can focus on command-specific logic.
type commandEnv struct {
	// ProjectRoot is the resolved absolute path (directory containing bino.toml).
	ProjectRoot string
	// ProjectCfg is the loaded bino.toml configuration.
	ProjectCfg *pathutil.ProjectConfig
	// CacheDir is the resolved cache directory for CDN assets.
	CacheDir string
	// EngineVersion is the resolved template engine version string.
	EngineVersion string
	// EngineVersionPinned is true when bino.toml declares an explicit engine-version.
	EngineVersionPinned bool
	// HookRunner runs lifecycle hooks for the active command.
	HookRunner *hooks.Runner
	// Resolver resolves CLI flag values with bino.toml defaults.
	Resolver *pathutil.ArgResolver
	// PluginManager manages plugin lifecycle. May be nil if no plugins are declared.
	PluginManager *plugin.Manager
	// PluginRegistry holds loaded plugins. May be nil if no plugins are declared.
	PluginRegistry *plugin.PluginRegistry
	// PluginLoadErr is the plugin load failure, set only by initEditorCommandEnv.
	PluginLoadErr error
}

// initCommandEnv performs the initialization sequence shared by build, preview,
// and serve: resolve project root, load bino.toml, apply env vars, create a
// hook runner and arg resolver, and ensure the template engine is available.
//
// mode selects the [build], [preview], or [serve] section from bino.toml.
func initCommandEnv(ctx context.Context, cmd *cobra.Command, workdir, mode string, logger logx.Logger) (*commandEnv, error) {
	return initEnv(ctx, cmd, workdir, mode, logger, false)
}

// initEditorCommandEnv is initCommandEnv for editor surfaces (the daemon): a
// plugin that does not load is kept in PluginLoadErr instead of failing, so
// the editor can show it as a diagnostic.
func initEditorCommandEnv(ctx context.Context, cmd *cobra.Command, workdir, mode string, logger logx.Logger) (*commandEnv, error) {
	return initEnv(ctx, cmd, workdir, mode, logger, true)
}

func initEnv(ctx context.Context, cmd *cobra.Command, workdir, mode string, logger logx.Logger, keepGoingWithoutPlugins bool) (*commandEnv, error) {
	cacheDir, err := pathutil.CacheDir("cdn")
	if err != nil {
		return nil, RuntimeError(err)
	}
	logger.Debugf("Using cache directory %s", cacheDir)

	projectRoot, err := pipeline.ResolveProjectRoot(workdir)
	if err != nil {
		return nil, ConfigError(err)
	}

	projectCfg, err := pathutil.LoadProjectConfig(projectRoot)
	if err != nil {
		logger.Debugf("Could not load bino.toml defaults: %v", err)
		projectCfg = &pathutil.ProjectConfig{}
	}

	cmdCfg := commandConfigForMode(projectCfg, mode)
	if err := config.RefusedEnvKeyError(cmdCfg.Env.Values); err != nil {
		return nil, ConfigError(fmt.Errorf("bino.toml [%s.env]: %w", mode, err))
	}
	applyCommandEnv(cmdCfg, logger)

	hookRunner := hooks.NewRunner(
		hooks.Resolve(projectCfg.Hooks, cmdCfg.Hooks, logger.Channel("hooks")),
		logger.Channel("hooks"), projectRoot,
	)

	resolver := pathutil.NewArgResolver(cmd, cmdCfg.Args, func(format string, args ...any) {
		logger.Infof(format, args...)
	})

	engineVersion := projectCfg.EngineVersion
	engineVersionPinned := engineVersion != ""
	engineMgr, err := engine.NewManager()
	if err != nil {
		return nil, RuntimeError(fmt.Errorf("initialize engine manager: %w", err))
	}
	engineInfo, err := engineMgr.EnsureVersion(ctx, engineVersion)
	if err != nil {
		return nil, ConfigError(fmt.Errorf("template engine: %w", err))
	}
	engineVersion = engineInfo.Version
	if err := engine.CheckCompatibility(engineVersion); err != nil {
		return nil, ConfigError(err)
	}
	logger.Infof("Using template engine %s", engineVersion)

	env := &commandEnv{
		ProjectRoot:         projectRoot,
		ProjectCfg:          projectCfg,
		CacheDir:            cacheDir,
		EngineVersion:       engineVersion,
		EngineVersionPinned: engineVersionPinned,
		HookRunner:          hookRunner,
		Resolver:            resolver,
	}

	pluginMgr, err := loadProjectPlugins(ctx, logger, projectCfg, projectRoot)
	if err != nil {
		if !keepGoingWithoutPlugins {
			return nil, err
		}
		logger.Errorf("%v", err)
		env.PluginLoadErr = err
	}
	if pluginMgr != nil {
		env.PluginManager = pluginMgr
		env.PluginRegistry = pluginMgr.Registry()
	}
	return env, nil
}

// loadProjectPlugins starts the plugins declared in bino.toml. It returns
// (nil, nil) when none are declared, and a ConfigError when one does not load:
// running without it would produce incomplete output or confusing schema errors.
func loadProjectPlugins(ctx context.Context, logger logx.Logger, cfg *pathutil.ProjectConfig, projectRoot string) (*plugin.Manager, error) {
	if len(cfg.Plugins) == 0 {
		return nil, nil
	}
	mgr := plugin.NewManager(logger.Channel("plugin"))
	mgr.SetVerbose(logx.DebugEnabled(ctx))
	if err := mgr.LoadAll(ctx, cfg, projectRoot, version.Version); err != nil {
		return nil, ConfigError(pluginLoadError(err))
	}
	return mgr, nil
}

func pluginLoadError(err error) error {
	return fmt.Errorf("plugin declared in bino.toml did not load: %w", err)
}

// pluginLoadDiagnostic reports a failed plugin load on bino.toml for editor
// surfaces, which keep running without plugins. Plugins load once per process,
// so the diagnostic stays until a restart.
func pluginLoadDiagnostic(projectRoot string, err error) LSPDiagnostic {
	return LSPDiagnostic{
		File:     pathutil.ProjectConfigPath(projectRoot),
		Line:     1,
		Column:   1,
		Severity: "error",
		Message:  err.Error() + ". Reload the editor window after fixing it (in VS Code: Developer: Reload Window).",
		Code:     "plugin-load-failed",
	}
}

// applyCommandEnv exports the bino.toml [<mode>.env] values into the process
// environment, then re-snapshots runtime limits: BNR_* values set via
// bino.toml would otherwise be ignored because runtimecfg captures the
// environment once at process init, before bino.toml is loaded.
func applyCommandEnv(cmdCfg pathutil.CommandConfig, logger logx.Logger) {
	cmdCfg.Env.Apply(func(key, tomlVal, envVal string) {
		logger.Infof("Environment variable %s overrides bino.toml (%q -> %q)", key, tomlVal, envVal)
	})
	runtimecfg.Reload()
	for _, warning := range runtimecfg.Warnings() {
		logger.Warnf("%s", warning)
	}
}

// commandConfigForMode returns the CommandConfig section from bino.toml
// for the given command mode.
func commandConfigForMode(cfg *pathutil.ProjectConfig, mode string) pathutil.CommandConfig {
	switch mode {
	case "build":
		return cfg.Build
	case "preview":
		return cfg.Preview
	case "serve":
		return cfg.Serve
	default:
		return pathutil.CommandConfig{}
	}
}

// newQueryLogger creates a SQL query logger function that respects verbose mode.
// Returns nil when logSQL is false.
func newQueryLogger(ctx context.Context, logger logx.Logger, logSQL bool) func(string) {
	if !logSQL {
		return nil
	}
	return func(query string) {
		if logx.DebugEnabled(ctx) {
			logger.Infof("SQL query:\n%s", query)
		} else {
			logger.Infof("SQL: %s", strings.ReplaceAll(strings.TrimSpace(query), "\n", " "))
		}
	}
}
