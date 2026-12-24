package config

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// basePathRe allows only characters that are the same in a URL, in HTML and in
// JavaScript.
var basePathRe = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)*$`)

// SetBasePath checks basePath, the --base-path of bino serve, and keeps it
// without a slash at the end.
func (a *LiveArtefact) SetBasePath(basePath string) error {
	base := strings.TrimSuffix(basePath, "/")
	if parts := strings.Split(base, "/"); !basePathRe.MatchString(base) || slices.Contains(parts, ".") || slices.Contains(parts, "..") {
		return fmt.Errorf(`base-path %q must be a path like /dash, of letters, digits, "-", "_", "." and "~"`, basePath)
	}
	if _, reserved := ReservedLiveRoutePaths[base]; reserved || reservedLiveRoute(base) {
		return fmt.Errorf("base-path %q is reserved, bino serve uses it itself", basePath)
	}
	// Such a route has no address of its own when a proxy removes the prefix.
	for _, route := range slices.Sorted(maps.Keys(a.Spec.Routes)) {
		if base != "" && strings.HasPrefix(route+"/", base+"/") {
			return fmt.Errorf("LiveReportArtefact %q: base-path %q cannot be used, route %q begins with it", a.Document.Name, basePath, route)
		}
	}
	a.BasePath = base
	return nil
}
