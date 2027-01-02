package watchers

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
	gitignore "github.com/sabhiram/go-gitignore"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/config"
)

const ignoreFileName = ".bnignore"

// Event represents a file update notification once filters have been applied.
type Event struct {
	Path         string
	RelativePath string
	Op           fsnotify.Op
}

// Handler reacts to watcher events.
type Handler func(Event)

// Config configures the Watcher.
type Config struct {
	Root    string
	Logger  logx.Logger
	Handler Handler

	// Dirs, when non-empty, provides a pre-collected list of directories to watch.
	// This avoids a redundant filesystem walk when the caller already walked the tree
	// (e.g., config.LoadDirWithOptions with CollectedDirs). When empty, the watcher
	// walks the Root directory tree itself.
	Dirs []string
}

// Watcher monitors a directory tree for file changes and emits events for relevant files.
type Watcher struct {
	watcher *fsnotify.Watcher
	cfg     Config

	ignoreMu sync.RWMutex
	ignore   *gitignore.GitIgnore
}

// NewWatcher constructs a watcher and registers the directory tree immediately.
func NewWatcher(cfg Config) (*Watcher, error) {
	if cfg.Root == "" {
		return nil, fmt.Errorf("watcher: root directory is required")
	}
	if cfg.Logger == nil {
		cfg.Logger = logx.Nop()
	}
	if cfg.Handler == nil {
		cfg.Handler = func(Event) {}
	}

	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("watcher: init file watcher: %w", err)
	}

	absRoot, err := filepath.Abs(filepath.Clean(cfg.Root))
	if err != nil {
		fw.Close() //nolint:errcheck // best-effort teardown on the init error path
		return nil, fmt.Errorf("watcher: resolve root: %w", err)
	}
	cfg.Root = absRoot
	yw := &Watcher{watcher: fw, cfg: cfg}
	if err := yw.refreshIgnorePatterns(); err != nil {
		fw.Close() //nolint:errcheck // best-effort teardown on the init error path
		return nil, err
	}
	if len(cfg.Dirs) > 0 {
		// Use pre-collected directories instead of walking the tree again.
		if err := yw.registerDirs(cfg.Dirs); err != nil {
			fw.Close() //nolint:errcheck // best-effort teardown on the init error path
			return nil, err
		}
	} else {
		if err := yw.addTree(cfg.Root); err != nil {
			fw.Close() //nolint:errcheck // best-effort teardown on the init error path
			return nil, err
		}
	}
	// Watch .bino itself (best-effort) so the creation of .bino/registry by a
	// first 'bino registry add' during a running session is observed even
	// though the rest of .bino is ignored.
	binoDir := filepath.Join(cfg.Root, ".bino")
	if info, err := os.Stat(binoDir); err == nil && info.IsDir() {
		_ = yw.watcher.Add(binoDir) //nolint:errcheck // best-effort; .bino may not exist yet
	}

	cfg.Logger.Infof("Watching %s for changes", cfg.Root)
	return yw, nil
}

// Close releases watcher resources.
func (y *Watcher) Close() error {
	if y.watcher == nil {
		return nil
	}
	return y.watcher.Close()
}

// Run begins processing events until the context is canceled.
func (y *Watcher) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-y.watcher.Events:
			if !ok {
				return
			}
			y.process(event)
		case err, ok := <-y.watcher.Errors:
			if !ok {
				return
			}
			y.cfg.Logger.Errorf("watcher: %v", err)
		}
	}
}

// registerDirs registers a pre-collected list of directories with the fsnotify watcher,
// skipping any that match ignore patterns. This is O(n) in the number of directories.
func (y *Watcher) registerDirs(dirs []string) error {
	for _, d := range dirs {
		if y.inIgnoredDir(d) {
			continue
		}
		if y.shouldIgnorePath(d, true) && d != y.cfg.Root {
			continue
		}
		if err := y.watcher.Add(d); err != nil {
			return fmt.Errorf("watcher: add %s: %w", d, err)
		}
	}
	return nil
}

func (y *Watcher) addTree(root string) error {
	return filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			if y.shouldIgnorePath(p, false) {
				return nil
			}
			return nil
		}
		if y.inIgnoredDir(p) {
			return filepath.SkipDir
		}
		if y.shouldIgnorePath(p, true) && root != p {
			return filepath.SkipDir
		}
		if err := y.watcher.Add(p); err != nil {
			return fmt.Errorf("watcher: add %s: %w", p, err)
		}
		return nil
	})
}

func (y *Watcher) process(event fsnotify.Event) {
	if event.Op&fsnotify.Create == fsnotify.Create {
		if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
			if y.shouldIgnorePath(event.Name, true) || y.inIgnoredDir(event.Name) {
				return
			}
			_ = y.addTree(event.Name) //nolint:errcheck // a failed subtree add loses its events, not the watcher
			y.reportFiles(event.Name)
			return
		}
	}

	if y.handleIgnoreUpdate(event) {
		return
	}

	if y.shouldIgnorePath(event.Name, false) {
		return
	}

	if event.Op&(fsnotify.Create|fsnotify.Write) == 0 {
		return
	}

	rel, _ := y.relativePath(event.Name)

	y.cfg.Handler(Event{
		Path:         event.Name,
		RelativePath: rel,
		Op:           event.Op,
	})
}

// reportFiles reports the files of a new directory. They can be older than the
// watch on it, and then they have sent no event.
func (y *Watcher) reportFiles(root string) {
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error { //nolint:errcheck // the callback returns only SkipDir
		if err != nil {
			return nil //nolint:nilerr // gone again, or not readable
		}
		if !d.IsDir() {
			y.process(fsnotify.Event{Name: p, Op: fsnotify.Create})
		} else if y.inIgnoredDir(p) || y.shouldIgnorePath(p, true) {
			return filepath.SkipDir
		}
		return nil
	})
}

func (y *Watcher) handleIgnoreUpdate(event fsnotify.Event) bool {
	if y.cfg.Root == "" {
		return false
	}
	rel, ok := y.relativePath(event.Name)
	if !ok || rel != ignoreFileName {
		return false
	}
	if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) == 0 {
		return true
	}
	if err := y.refreshIgnorePatterns(); err != nil {
		y.cfg.Logger.Warnf("watcher: reload %s failed: %v", ignoreFileName, err)
	} else if y.cfg.Logger != nil {
		y.cfg.Logger.Infof("watcher: updated ignore patterns from %s", ignoreFileName)
	}
	return true
}

func (y *Watcher) refreshIgnorePatterns() error {
	path := filepath.Join(y.cfg.Root, ignoreFileName)
	ignore, err := compileIgnoreFile(path)
	if err != nil {
		return err
	}
	y.ignoreMu.Lock()
	y.ignore = ignore
	y.ignoreMu.Unlock()
	return nil
}

func compileIgnoreFile(path string) (*gitignore.GitIgnore, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory", path)
	}
	ignore, err := gitignore.CompileIgnoreFile(path)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return ignore, nil
}

func (y *Watcher) shouldIgnorePath(path string, isDir bool) bool {
	rel, ok := y.relativePath(path)
	if !ok || rel == "" {
		return false
	}
	rel = filepath.ToSlash(rel)

	// Always ignore .bino state (cache, daemon state, plugins, config -
	// built-in, not configurable), except .bino/registry: installed registry
	// packages live there and must trigger refreshes. .bino itself stays
	// watchable so creating .bino/registry mid-session is observed. The
	// registry paths also bypass the user's .bnignore below - installed
	// packages are lock-managed content, and a project ignoring `.bino/`
	// (mirroring the recommended .gitignore) must not lose refreshes for its
	// dependencies (same contract as the loader's registry second pass).
	if rel == ".bino" || strings.HasPrefix(rel, ".bino/") {
		isRegistry := rel == ".bino" || rel == ".bino/registry" || strings.HasPrefix(rel, ".bino/registry/")
		return !isRegistry
	}

	y.ignoreMu.RLock()
	ignore := y.ignore
	y.ignoreMu.RUnlock()
	if ignore == nil {
		return false
	}
	if ignore.MatchesPath(rel) {
		return true
	}
	if isDir {
		return ignore.MatchesPath(rel + "/")
	}
	return false
}

// inIgnoredDir reports whether path lies in a directory the manifest loader
// skips by name. Every component below the root is checked, so addTree on a
// nested path is caught too. .bino is handled by shouldIgnorePath, and
// .bino/registry is exempt like in the loader's registry pass.
func (y *Watcher) inIgnoredDir(path string) bool {
	rel, ok := y.relativePath(path)
	if !ok {
		return false
	}
	rel = filepath.ToSlash(rel)
	if rel == ".bino" || strings.HasPrefix(rel, ".bino/") {
		return false
	}
	for _, name := range strings.Split(rel, "/") {
		if config.IsIgnoredDirName(name) {
			return true
		}
	}
	return false
}

func (y *Watcher) relativePath(path string) (string, bool) {
	if y.cfg.Root == "" {
		return "", false
	}
	rel, err := filepath.Rel(y.cfg.Root, path)
	if err != nil {
		return "", false
	}
	if rel == "." || strings.HasPrefix(rel, "..") {
		return "", false
	}
	return rel, true
}
