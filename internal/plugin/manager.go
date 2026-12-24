package plugin

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Masterminds/semver/v3"
	pluginv1 "github.com/bino-bi/bino-plugin-sdk/proto/v1"
	"github.com/hashicorp/go-hclog"
	goplugin "github.com/hashicorp/go-plugin"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/pkg/duckdb"
)

// Manager handles plugin discovery, launching, and lifecycle.
type Manager struct {
	registry    *PluginRegistry
	logger      logx.Logger
	verbose     bool
	hostService *BinoHostServer // shared host service for bidirectional calls

	// mu guards the fields below. Changed runs on a poll goroutine while
	// Reload runs on the refresh goroutine.
	mu          sync.Mutex
	clients     []*goplugin.Client // track for shutdown
	unbind      []func() bool      // see OutliveContext
	projectRoot string
	binoVersion string
	configStamp fileStamp
	binaries    []binaryStamp
	macros      []duckdb.PluginMacro // session macros of the plugins loaded so far
}

// fileStamp identifies one version of a file. The zero value means the file
// was missing.
type fileStamp struct {
	path    string
	modTime int64
	size    int64
}

func stampFile(path string) fileStamp {
	info, err := os.Stat(path)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{path: path, modTime: info.ModTime().UnixNano(), size: info.Size()}
}

// binaryStamp is the plugin binary a load used. Changed discovers it again,
// so a binary that was missing, or now resolves to another file, counts too.
type binaryStamp struct {
	name         string
	explicitPath string
	stamp        fileStamp
}

func stampBinary(name, explicitPath, projectRoot string) fileStamp {
	path, err := DiscoverBinary(name, explicitPath, projectRoot)
	if err != nil {
		return fileStamp{}
	}
	return stampFile(path)
}

// NewManager creates a new plugin Manager.
func NewManager(logger logx.Logger) *Manager {
	hostService := NewBinoHostServer()
	return &Manager{
		registry:    NewRegistry(),
		logger:      logger,
		hostService: hostService,
	}
}

// HostService returns the shared BinoHost service.
// Callers use this to update documents, datasets, and DuckDB state
// as the pipeline progresses.
func (m *Manager) HostService() *BinoHostServer {
	return m.hostService
}

// SetVerbose enables verbose go-plugin logging (stderr passthrough).
func (m *Manager) SetVerbose(v bool) {
	m.verbose = v
}

// Registry returns the plugin registry (available after LoadAll).
func (m *Manager) Registry() *PluginRegistry {
	return m.registry
}

// LoadAll discovers, launches, and initializes all declared plugins.
// Plugins are loaded in alphabetical order by name for deterministic hook chaining.
// Returns an error if any declared plugin fails to load.
func (m *Manager) LoadAll(ctx context.Context, cfg *pathutil.ProjectConfig, projectRoot string, binoVersion string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.projectRoot = projectRoot
	m.binoVersion = binoVersion
	m.configStamp = stampFile(pathutil.ProjectConfigPath(projectRoot))
	if err := m.loadAllLocked(ctx, cfg); err != nil {
		return err
	}
	m.publishMacrosLocked(ctx)
	return nil
}

// publishMacrosLocked makes the loaded plugins' macros the set every DuckDB
// session has, open ones included. The macros already passed the load check,
// so a failure here only concerns one open session and is logged.
func (m *Manager) publishMacrosLocked(ctx context.Context) {
	if err := duckdb.SetPluginMacros(ctx, m.macros); err != nil {
		m.logger.Warnf("updating plugin macros in open DuckDB sessions: %v", err)
	}
}

func (m *Manager) loadAllLocked(ctx context.Context, cfg *pathutil.ProjectConfig) error {
	m.binaries = nil
	m.macros = nil
	if len(cfg.Plugins) == 0 {
		return nil
	}

	// Sort plugin names for deterministic order.
	names := make([]string, 0, len(cfg.Plugins))
	for name := range cfg.Plugins {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		decl := cfg.Plugins[name]
		if err := m.loadPlugin(ctx, name, decl, m.projectRoot, m.binoVersion); err != nil {
			m.shutdownAllLocked(ctx)
			m.macros = nil
			return fmt.Errorf("loading plugin %q: %w", name, err)
		}
	}
	return nil
}

// Changed reports whether bino.toml or a plugin binary used by the last load
// has changed since. It only stats files, so it is cheap enough to poll.
func (m *Manager) Changed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.projectRoot == "" {
		return false
	}
	if stampFile(pathutil.ProjectConfigPath(m.projectRoot)) != m.configStamp {
		return true
	}
	for _, b := range m.binaries {
		if stampBinary(b.name, b.explicitPath, m.projectRoot) != b.stamp {
			return true
		}
	}
	return false
}

// Reload stops all plugins, reads [plugins] from bino.toml again and loads
// them into the same registry and host service, so holders of either need no
// rewiring. On failure the registry is left empty, not half loaded. ctx must
// live as long as the plugins: it ends their processes.
func (m *Manager) Reload(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shutdownAllLocked(ctx)
	m.registry.reset()

	// Stamped before reading, so an edit during the reload triggers another.
	m.configStamp = stampFile(pathutil.ProjectConfigPath(m.projectRoot))
	cfg, err := pathutil.LoadProjectConfig(m.projectRoot)
	if err != nil {
		m.binaries = nil
		m.macros = nil
		m.publishMacrosLocked(ctx)
		return err
	}
	err = m.loadAllLocked(ctx, cfg)
	if err != nil {
		m.registry.reset()
	}
	// Before the caller runs DataSets again, so they see the new macro bodies.
	m.publishMacrosLocked(ctx)
	return err
}

func (m *Manager) loadPlugin(ctx context.Context, name string, decl pathutil.PluginDeclaration, projectRoot string, binoVersion string) error {
	// 0. Validate the declaration before launching anything.
	var hookTimeout time.Duration
	if decl.HookTimeout != "" {
		parsed, err := time.ParseDuration(decl.HookTimeout)
		if err != nil || parsed <= 0 {
			return fmt.Errorf("invalid hook_timeout %q in bino.toml (want a positive duration like \"60s\")", decl.HookTimeout)
		}
		hookTimeout = parsed
	}

	// 1. Discover binary. The stamp is taken before launch, so a binary that
	// fails to load does not look changed on every poll.
	binaryPath, err := DiscoverBinary(name, decl.Path, projectRoot)
	stamp := binaryStamp{name: name, explicitPath: decl.Path}
	if err == nil {
		stamp.stamp = stampFile(binaryPath)
	}
	m.binaries = append(m.binaries, stamp)
	if err != nil {
		return err
	}
	m.logger.Debugf("discovered plugin %q at %s", name, binaryPath)

	// 2. Launch via go-plugin.
	hcLogger := hclog.NewNullLogger()
	var stderr *os.File
	if m.verbose {
		hcLogger = hclog.New(&hclog.LoggerOptions{
			Name:   "plugin." + name,
			Level:  hclog.Debug,
			Output: os.Stderr,
		})
		stderr = os.Stderr
	}

	processCtx, kill := context.WithCancel(context.WithoutCancel(ctx))
	m.unbind = append(m.unbind, context.AfterFunc(ctx, kill))

	client := goplugin.NewClient(&goplugin.ClientConfig{
		HandshakeConfig:  Handshake,
		Plugins:          pluginMapWithHost(m.hostService),
		Cmd:              exec.CommandContext(processCtx, binaryPath),
		AllowedProtocols: []goplugin.Protocol{goplugin.ProtocolGRPC},
		Logger:           hcLogger,
		StartTimeout:     15 * time.Second,
		Stderr:           stderr,
	})
	m.clients = append(m.clients, client)

	// 3. Connect (launches the subprocess).
	rpcClient, err := client.Client()
	if err != nil {
		return fmt.Errorf("connecting to plugin: %w", err)
	}

	// 4. Get gRPC stub and host service ID from the dispensed client.
	raw, err := rpcClient.Dispense("bino")
	if err != nil {
		return fmt.Errorf("dispensing gRPC client: %w", err)
	}
	cwh, ok := raw.(*clientWithHost)
	if !ok {
		return fmt.Errorf("unexpected client type: %T", raw)
	}

	// 5. Call Init with host service broker ID.
	initCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	manifest, err := cwh.client.Init(initCtx, &pluginv1.InitRequest{
		Config:        decl.Config,
		ProjectRoot:   projectRoot,
		BinoVersion:   binoVersion,
		HostServiceId: cwh.hostServiceID,
	})
	if err != nil {
		return fmt.Errorf("plugin Init: %w", err)
	}

	// 6. Wrap in grpcClient adapter.
	p := &grpcClient{
		client:   cwh.client,
		manifest: manifestFromProto(manifest),
		process:  client,
	}
	p.manifest.HookTimeout = hookTimeout
	warnUndispatchedHooks(m.logger, p.manifest)

	// 7. Enforce the bino.toml version pin against the reported version.
	if decl.Version != "" {
		if err := checkVersionPin(decl.Version, p.manifest.Version); err != nil {
			return err
		}
	}

	// 8. Refuse kinds that a built-in kind hides, then check the DuckDB macros.
	if err := checkBuiltinKinds(p.manifest); err != nil {
		return err
	}
	macros, err := checkSessionMacros(ctx, p.manifest)
	if err != nil {
		return err
	}
	for _, macro := range macros {
		for _, other := range m.macros {
			if other.Name == macro.Name {
				return fmt.Errorf("macro %q is already registered by plugin %q", macro.Name, other.Plugin)
			}
		}
	}
	m.macros = append(m.macros, macros...)

	// 9. Register in registry.
	m.registry.Register(p)

	m.logger.Infof("loaded plugin %q v%s (%d kinds)", p.manifest.Name, p.manifest.Version, len(p.manifest.Kinds))
	return nil
}

// dispatchedHooks are the only checkpoints bino dispatches.
var dispatchedHooks = []string{"post-dataset-execute", "post-render-html"}

// warnUndispatchedHooks logs one warning when a plugin subscribes to
// checkpoints that never fire, so the author does not wait for them.
func warnUndispatchedHooks(logger logx.Logger, manifest PluginManifest) {
	var unknown []string
	for _, h := range manifest.Hooks {
		if !slices.Contains(dispatchedHooks, h) {
			unknown = append(unknown, h)
		}
	}
	if len(unknown) > 0 {
		logger.Warnf("plugin %q subscribes to hooks that never fire: %s (bino dispatches only %s)",
			manifest.Name, strings.Join(unknown, ", "), strings.Join(dispatchedHooks, ", "))
	}
}

// checkVersionPin validates a plugin's reported version against the bino.toml
// version pin. The pin is a Masterminds/semver constraint, so both exact pins
// ("1.2.3") and ranges (">=1.0 <2.0", "^1.2") work.
func checkVersionPin(pin, reported string) error {
	constraint, err := semver.NewConstraint(pin)
	if err != nil {
		return fmt.Errorf("invalid version pin %q in bino.toml: %w", pin, err)
	}
	version, err := semver.NewVersion(reported)
	if err != nil {
		return fmt.Errorf("plugin reports unparseable version %q, cannot check pin %q: %w", reported, pin, err)
	}
	if !constraint.Check(version) {
		return fmt.Errorf("plugin version %s does not satisfy the bino.toml pin %q", reported, pin)
	}
	return nil
}

// ShutdownAll gracefully shuts down all loaded plugins via Shutdown RPC, then kills processes.
func (m *Manager) ShutdownAll(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shutdownAllLocked(ctx)
}

func (m *Manager) shutdownAllLocked(ctx context.Context) {
	for _, p := range m.registry.AllPlugins() {
		shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		if err := p.Shutdown(shutdownCtx); err != nil {
			m.logger.Warnf("plugin %q shutdown error: %v", p.Manifest().Name, err)
		}
		cancel()
	}
	m.killAllLocked()
}

// OutliveContext keeps the loaded plugins when the context of their load ends.
// ShutdownAll or KillAll must end them then.
func (m *Manager) OutliveContext() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, unbind := range m.unbind {
		unbind()
	}
}

// KillAll kills all plugin processes in the background and returns immediately.
// go-plugin's Kill() can block waiting for I/O drain, so we fire-and-forget.
// When the host process exits, orphaned plugin processes detect it and self-terminate.
// It also removes the host service's dataset files.
func (m *Manager) KillAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.killAllLocked()
}

func (m *Manager) killAllLocked() {
	for _, c := range m.clients {
		go c.Kill()
	}
	m.clients, m.unbind = nil, nil
	m.hostService.Close()
}
