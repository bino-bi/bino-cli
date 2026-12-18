package datasource

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
)

var (
	projectCacheOff    atomic.Bool
	errProjectCacheOff = errors.New("project cache is off")
)

// SetProjectCacheOff keeps this process from writing cache and scratch files
// into the project: they then go to a temp dir.
func SetProjectCacheOff(off bool) { projectCacheOff.Store(off) }

// ProbeWritable creates dir with perm and writes a probe file in it. MkdirAll
// alone succeeds on an existing read-only dir.
func ProbeWritable(dir string, perm os.FileMode) error {
	if projectCacheOff.Load() {
		return errProjectCacheOff
	}
	// dir is built with filepath.Join, which removes "..": refuse anything else.
	dir = filepath.Clean(dir)
	if hasDotDotElement(dir) {
		return fmt.Errorf("path %s is not clean", dir)
	}
	if err := os.MkdirAll(dir, perm); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".probe-*")
	if err != nil {
		return err
	}
	return errors.Join(f.Close(), os.Remove(f.Name()))
}
