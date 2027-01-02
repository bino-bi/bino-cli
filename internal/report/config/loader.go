package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	gitignore "github.com/sabhiram/go-gitignore"
	"gopkg.in/yaml.v3"

	embedkinds "bino.bi/bino/internal/report/embed"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/runtimecfg"
	"bino.bi/bino/internal/schema"
)

// IsBinoHeader reports whether an apiVersion/kind pair identifies a bino
// manifest: the bino.bi/ apiVersion prefix, or - while the header is still
// being typed (apiVersion absent) - a kind bino recognizes, built-in or
// plugin-provided. Everything else (docker-compose, k8s, CI YAML) is foreign.
func IsBinoHeader(apiVersion, kind string, kindProvider KindProvider) bool {
	if strings.HasPrefix(apiVersion, "bino.bi/") {
		return true
	}
	if apiVersion != "" || kind == "" {
		return false
	}
	if _, ok := embedkinds.BuiltinCategory(kind); ok {
		return true
	}
	return kindProvider != nil && IsPluginKind(kind, kindProvider)
}

// isBinoDocument applies IsBinoHeader to a raw manifest document.
func isBinoDocument(rawJSON []byte, kindProvider KindProvider) bool {
	var head documentHeader
	if json.Unmarshal(rawJSON, &head) != nil {
		return false
	}
	return IsBinoHeader(head.APIVersion, head.Kind, kindProvider)
}

const bnignoreFile = ".bnignore"

var yamlExt = map[string]struct{}{
	".yaml": {},
	".yml":  {},
}

var ignoredDirNames = map[string]struct{}{
	".git":         {},
	".claude":      {},
	".hg":          {},
	".svn":         {},
	".idea":        {},
	".vscode":      {},
	".bino":        {},
	".ds_store":    {},
	"node_modules": {},
	"vendor":       {},
	"venv":         {},
	".venv":        {},
	"dist":         {},
	"build":        {},
	"target":       {},
}

// LoadOptions configures how documents are loaded from a directory.
type LoadOptions struct {
	// Lenient skips strict schema validation and continues on errors.
	// Documents that fail to parse are skipped rather than aborting the entire load.
	// This is useful for IDE/LSP integrations that need partial results.
	Lenient bool

	// Lookup is an optional custom variable lookup function for ${VAR} expansion.
	// If nil, os.LookupEnv is used. Use ChainLookup to combine multiple lookups.
	Lookup LookupFunc

	// CollectedDirs, when non-nil, receives the absolute paths of all directories
	// visited during the walk. This allows callers to reuse the directory list
	// (e.g., for file-watcher registration) without a second walk.
	CollectedDirs *[]string

	// KindProvider supplies plugin-registered kinds. Plugin kinds bypass the
	// built-in JSON schema validation (they are validated by the plugin's own schema).
	// May be nil when no plugins are loaded.
	KindProvider KindProvider

	// CollectErrors, when non-nil, receives per-document validation and parse
	// errors instead of aborting the load on the first one. Failing documents
	// are skipped and loading continues so every issue in the bundle is
	// reported in one pass. Fatal errors (context cancellation, scan limits)
	// still abort the load. Ignored when Lenient is true.
	CollectErrors *[]error

	// Overlay maps absolute, filepath.Clean'd file paths to replacement
	// content. When a file being loaded matches a key, the overlay content is
	// parsed instead of reading the file from disk. This lets callers (the
	// preview's buffer-driven embedding) reflect unsaved editor content for
	// selected files without writing them. Keys are normalized to absolute
	// clean paths on lookup, so callers should do the same on set.
	Overlay map[string]string

	// SkipForeign silently skips strict validation of documents that are not
	// bino manifests (see IsBinoHeader). Editor/daemon validation sets this so
	// non-bino YAML in the workspace (docker-compose, CI files) is not scolded
	// with "missing property 'apiVersion'" walls. CLI build/lint keep the
	// default (false): everything in a bundle is expected to validate there.
	SkipForeign bool
}

// LoadDir walks the provided directory, finds YAML manifests, validates them
// against the spec schema, and returns their normalized JSON representation.
func LoadDir(ctx context.Context, dir string) ([]Document, error) {
	return LoadDirWithOptions(ctx, dir, LoadOptions{})
}

// LoadDirWithOptions walks the provided directory with configurable options.
// When opts.Lenient is true, validation errors are skipped and partial results returned.
func LoadDirWithOptions(ctx context.Context, dir string, opts LoadOptions) ([]Document, error) {
	dir = filepath.Clean(dir)
	cfg := runtimecfg.Current()

	// Default to env lookup if no custom lookup provided
	lookup := opts.Lookup
	if lookup == nil {
		lookup = EnvLookup()
	}

	ignore := loadBnignore(dir)

	// With plugin kinds loaded, validate against the merged schema, compiled once
	// per provider. Lenient loads skip validation, so they skip the compile too.
	var validator *schema.Validator
	if vp, ok := opts.KindProvider.(DocumentValidatorProvider); ok && !opts.Lenient {
		v, err := vp.DocumentValidator(ctx)
		if err != nil {
			return nil, err
		}
		validator = v
	}

	var (
		docs       []Document
		fileCount  int
		totalBytes int64
	)

	skipDirNames := true
	walkFn := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if skipDirNames && shouldSkipDir(dir, path, d) {
				return filepath.SkipDir
			}
			if shouldIgnorePath(dir, path, true, ignore) {
				return filepath.SkipDir
			}
			if opts.CollectedDirs != nil {
				*opts.CollectedDirs = append(*opts.CollectedDirs, path)
			}
			return nil
		}

		if _, ok := yamlExt[strings.ToLower(filepath.Ext(path))]; !ok {
			return nil
		}

		if shouldIgnorePath(dir, path, false, ignore) {
			return nil
		}

		fileCount++
		if cfg.MaxManifestFiles > 0 && fileCount > cfg.MaxManifestFiles {
			return fmt.Errorf("manifest scan exceeded max files (%d)", cfg.MaxManifestFiles)
		}

		if cfg.MaxManifestBytes > 0 {
			size, sizeErr := entrySize(path, d)
			if sizeErr != nil {
				return sizeErr
			}
			totalBytes += size
			if totalBytes > cfg.MaxManifestBytes {
				return fmt.Errorf("manifest scan exceeded max bytes (%d)", cfg.MaxManifestBytes)
			}
		}

		fileDocs, err := loadFileWithLookup(ctx, path, cfg.MaxManifestDocs, opts.Lenient, opts.SkipForeign, lookup, opts.KindProvider, validator, opts.CollectErrors, opts.Overlay)
		if err != nil {
			if opts.Lenient {
				// Skip file on error in lenient mode
				return nil
			}
			if opts.CollectErrors != nil && ctx.Err() == nil {
				*opts.CollectErrors = append(*opts.CollectErrors, err)
				return nil
			}
			return err
		}

		docs = append(docs, fileDocs...)
		return nil
	}

	walkErr := filepath.WalkDir(dir, walkFn)

	// Second pass: .bino is machine-managed state and skipped above, but
	// .bino/registry holds installed registry packages that must join the
	// manifest set. Installed packages are lock-managed content, so neither
	// name-based dir skips (a scope may legitimately be named "vendor") nor
	// .bnignore apply here - a project ignoring `.bino/` (mirroring the
	// recommended .gitignore) must not silently lose its dependencies.
	// Excluding a package goes through `bino registry remove`. Only the scan
	// limits keep counting across both passes.
	if walkErr == nil {
		regDir := filepath.Join(dir, ".bino", "registry")
		if info, statErr := os.Stat(regDir); statErr == nil && info.IsDir() {
			skipDirNames = false
			ignore = nil
			walkErr = filepath.WalkDir(regDir, walkFn)
		}
	}

	if walkErr != nil {
		return nil, walkErr
	}

	// Materialize inline definitions before validation.
	// This converts inline DataSet/DataSource definitions into synthetic documents
	// and rewrites references to use generated names.
	docs, err := MaterializeInlineDefinitions(docs)
	if err != nil {
		return nil, fmt.Errorf("materialize inline definitions: %w", err)
	}

	if !opts.Lenient {
		if err := ValidateDocuments(docs); err != nil {
			if opts.CollectErrors != nil {
				*opts.CollectErrors = append(*opts.CollectErrors, err)
			} else {
				return nil, err
			}
		}
	}

	return docs, nil
}

func loadFileWithLookup(ctx context.Context, path string, maxDocs int, lenient, skipForeign bool, lookup LookupFunc, kindProvider KindProvider, validator *schema.Validator, collect *[]error, overlay map[string]string) ([]Document, error) { //nolint:gocognit // grandfathered complexity - refactor before extending
	var content []byte
	if ov, ok := overlayContent(overlay, path); ok {
		content = []byte(ov)
	} else {
		c, err := os.ReadFile(path)
		if err != nil {
			return nil, &DocumentError{Op: "read", File: path, Err: err}
		}
		content = c
	}

	source := string(content)
	if err := RefusedVarError(source); err != nil {
		docErr := &DocumentError{Op: "expand", File: path, Err: err}
		switch {
		case lenient:
			// ExpandVars keeps the reference as written, so nothing leaks.
		case collect != nil:
			*collect = append(*collect, docErr)
		default:
			return nil, docErr
		}
	}

	// First pass: parse WITHOUT expansion to find param definitions
	// This allows us to preserve param references for later expansion
	paramNames := collectParamNamesFromYAML(source)

	// Create lookup that skips param names (preserves them as-is for later expansion)
	paramPreservingLookup := func(name string) (string, bool) {
		if _, isParam := paramNames[name]; isParam {
			// Return a placeholder that will be preserved and expanded later
			return "${" + name + "}", true
		}
		return lookup(name)
	}

	// Expand variables before YAML parsing, but preserve param references
	expanded, missingVars := ExpandVars(source, paramPreservingLookup)

	// Filter out param names from missingVars since they're intentionally preserved
	filteredMissingVars := make([]string, 0, len(missingVars))
	for _, v := range missingVars {
		if _, isParam := paramNames[v]; !isParam {
			filteredMissingVars = append(filteredMissingVars, v)
		}
	}

	decoder := yaml.NewDecoder(strings.NewReader(expanded))
	// A param counts for its own document only. So the same text is read again
	// with markers for the names of the params.
	marked, _ := ExpandVars(markReferences(source, paramNames, nil), paramPreservingLookup)
	markedDecoder := yaml.NewDecoder(strings.NewReader(marked))
	var (
		docs  []Document
		index int
	)

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var manifest map[string]any
		var node yaml.Node // it knows the order of the keys
		decodeErr := decoder.Decode(&node)
		if decodeErr == nil {
			mappingTexts(&node, kindProvider)
			spec.PlainDays(&node)
			decodeErr = node.Decode(&manifest)
		}
		if len(paramNames) > 0 {
			filled, err := decodeMarked(markedDecoder, kindProvider)
			if decodeErr == nil {
				manifest, decodeErr = resolveParams(filled, lookup, nil), err
			}
		}
		if errors.Is(decodeErr, io.EOF) {
			break
		}
		if decodeErr != nil {
			// Only a *yaml.TypeError leaves the parser positioned after the
			// failing document; any other decode error (e.g. a syntax error)
			// leaves it stuck on the same input, so continuing to decode
			// would loop forever - abandon the rest of the file instead.
			var typeErr *yaml.TypeError
			canContinue := errors.As(decodeErr, &typeErr)
			if lenient {
				if canContinue {
					continue
				}
				break
			}
			if collect != nil {
				*collect = append(*collect, &DocumentError{Op: "decode", File: path, Err: decodeErr})
				if canContinue {
					continue
				}
				break
			}
			return nil, &DocumentError{Op: "decode", File: path, Err: decodeErr}
		}

		if len(manifest) == 0 {
			continue
		}

		index++
		if maxDocs > 0 && index > maxDocs {
			if lenient {
				break
			}
			if collect != nil {
				*collect = append(*collect, fmt.Errorf("%s contains more than %d manifest documents", path, maxDocs))
				break
			}
			return nil, fmt.Errorf("%s contains more than %d manifest documents", path, maxDocs)
		}

		rawJSON, err := json.Marshal(manifest)
		if err != nil {
			if lenient {
				continue
			}
			if collect != nil {
				*collect = append(*collect, &DocumentError{Op: "marshal", File: path, Err: err})
				continue
			}
			return nil, &DocumentError{Op: "marshal", File: path, Err: err}
		}

		// In lenient mode, check for bino apiVersion before validation
		if lenient {
			var header documentHeader
			if err := json.Unmarshal(rawJSON, &header); err != nil {
				continue
			}
			if !strings.HasPrefix(header.APIVersion, "bino.bi/") {
				continue
			}
			constraints, err := spec.ParseMixedConstraints(header.Metadata.Constraints)
			if err != nil {
				continue // Skip documents with invalid constraints in lenient mode
			}
			docs = append(docs, Document{
				File:           path,
				Position:       index,
				Kind:           header.Kind,
				Name:           header.Metadata.Name,
				Labels:         header.Metadata.Labels,
				Constraints:    constraints,
				Params:         header.Metadata.Params,
				Raw:            rawJSON,
				MissingEnvVars: filteredMissingVars,
				source:         source,
			})
			continue
		}

		// Foreign-document gate: skip strict validation of YAML that is not a
		// bino manifest at all (opt-in; see LoadOptions.SkipForeign).
		if skipForeign && !isBinoDocument(rawJSON, kindProvider) {
			continue
		}

		// Check if this is a plugin kind - if so, skip built-in schema validation.
		// Plugin kinds are validated by their own JSON Schema via the schema aggregator.
		if kindProvider != nil {
			var peek struct {
				Kind string `json:"kind"`
			}
			if json.Unmarshal(rawJSON, &peek) == nil && IsPluginKind(peek.Kind, kindProvider) {
				if validator != nil {
					if err := validationError(spec.ValidateDocumentWith(validator, rawJSON), path, index, expanded); err != nil {
						if collect != nil {
							*collect = append(*collect, err)
							continue
						}
						return nil, err
					}
				}
				var header documentHeader
				if err := json.Unmarshal(rawJSON, &header); err != nil {
					if collect != nil {
						*collect = append(*collect, &DocumentError{Op: "header", File: path, Position: index, Err: err})
						continue
					}
					return nil, &DocumentError{Op: "header", File: path, Position: index, Err: err}
				}
				constraints, err := spec.ParseMixedConstraints(header.Metadata.Constraints)
				if err != nil {
					if collect != nil {
						*collect = append(*collect, fmt.Errorf("%s document %d: invalid constraints: %w", path, index, err))
						continue
					}
					return nil, fmt.Errorf("%s document %d: invalid constraints: %w", path, index, err)
				}
				docs = append(docs, Document{
					File:           path,
					Position:       index,
					Kind:           header.Kind,
					Name:           header.Metadata.Name,
					Labels:         header.Metadata.Labels,
					Constraints:    constraints,
					Params:         header.Metadata.Params,
					Raw:            rawJSON,
					MissingEnvVars: filteredMissingVars,
					source:         source,
				})
				continue
			}
		}

		var verr error
		if validator != nil {
			verr = spec.ValidateDocumentWith(validator, rawJSON)
		} else {
			verr = spec.ValidateDocument(rawJSON)
		}
		if err := validationError(verr, path, index, expanded); err != nil {
			if collect != nil {
				*collect = append(*collect, err)
				continue
			}
			return nil, err
		}

		var header documentHeader
		if err := json.Unmarshal(rawJSON, &header); err != nil {
			if collect != nil {
				*collect = append(*collect, &DocumentError{Op: "header", File: path, Position: index, Err: err})
				continue
			}
			return nil, &DocumentError{Op: "header", File: path, Position: index, Err: err}
		}

		constraints, err := spec.ParseMixedConstraints(header.Metadata.Constraints)
		if err != nil {
			if collect != nil {
				*collect = append(*collect, fmt.Errorf("%s document %d: invalid constraints: %w", path, index, err))
				continue
			}
			return nil, fmt.Errorf("%s document %d: invalid constraints: %w", path, index, err)
		}

		docs = append(docs, Document{
			File:           path,
			Position:       index,
			Kind:           header.Kind,
			Name:           header.Metadata.Name,
			Labels:         header.Metadata.Labels,
			Constraints:    constraints,
			Params:         header.Metadata.Params,
			Raw:            rawJSON,
			MissingEnvVars: filteredMissingVars,
			RouteOrder:     routeOrder(&node, lookup),
			source:         source,
		})
	}

	return docs, nil
}

// validationError adds file, document position and line/column info to a
// schema validation error. Returns nil when err is nil.
func validationError(err error, path string, index int, expanded string) error {
	if err == nil {
		return nil
	}
	var schemaErr *spec.SchemaValidationError
	if !errors.As(err, &schemaErr) {
		return fmt.Errorf("%s document %d: %w", path, index, err)
	}
	schemaErr.File = path
	schemaErr.DocPosition = index
	schemaErr.Source = expanded

	// Parse YAML nodes to resolve line/column positions
	nodes, parseErr := spec.ParseYAMLNodes(expanded)
	nodes = spec.ManifestNodes(nodes)
	if parseErr == nil && index-1 >= 0 && index-1 < len(nodes) {
		docNode := nodes[index-1]
		for i := range schemaErr.Errors {
			line, col, ok := spec.ResolvePathPosition(docNode, schemaErr.Errors[i].Field)
			if ok {
				schemaErr.Errors[i].Line = line
				schemaErr.Errors[i].Column = col
			}
		}
	}
	return schemaErr
}

// overlayContent looks up replacement content for path in the overlay map,
// normalizing both the map keys and the lookup path to absolute, clean form so
// callers and the loader agree on a single canonical key. A nil/empty overlay
// returns ("", false), preserving the disk-read path.
func overlayContent(overlay map[string]string, path string) (string, bool) {
	if len(overlay) == 0 {
		return "", false
	}
	want := overlayKey(path)
	for k, v := range overlay {
		if overlayKey(k) == want {
			return v, true
		}
	}
	return "", false
}

// overlayKey normalizes a file path to an absolute, filepath.Clean'd form for
// use as an overlay map key. Paths that cannot be made absolute fall back to a
// plain Clean so a best-effort match is still possible.
func overlayKey(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return filepath.Clean(path)
}

// collectParamNamesFromYAML does a quick parse of YAML content to find all
// parameter names defined in metadata.params sections of param-capable
// documents (LayoutPages and referenceable component kinds).
// This is used to preserve param references during variable expansion.
func collectParamNamesFromYAML(content string) map[string]struct{} {
	paramNames := make(map[string]struct{})

	decoder := yaml.NewDecoder(strings.NewReader(content))
	for {
		var doc map[string]any
		if err := decoder.Decode(&doc); err != nil {
			break
		}
		if doc == nil {
			continue
		}

		for name := range declaredParamNames(doc) {
			paramNames[name] = struct{}{}
		}
	}

	return paramNames
}

// declaredParamNames returns the metadata.params names of a param-capable
// document, with the _LABEL variants for the select type.
func declaredParamNames(doc map[string]any) map[string]struct{} {
	kind, _ := doc["kind"].(string)
	if _, ok := ParamCapableKinds[kind]; !ok {
		return nil
	}
	metadata, ok := doc["metadata"].(map[string]any)
	if !ok {
		return nil
	}
	params, ok := metadata["params"].([]any)
	if !ok {
		return nil
	}

	names := make(map[string]struct{})
	for _, p := range params {
		param, ok := p.(map[string]any)
		if !ok {
			continue
		}
		name, ok := param["name"].(string)
		if ok && name != "" {
			names[name] = struct{}{}
			paramType, _ := param["type"].(string)
			if paramType == "select" {
				names[name+"_LABEL"] = struct{}{}
			}
		}
	}
	return names
}

func shouldSkipDir(root, current string, entry fs.DirEntry) bool {
	if entry == nil {
		return false
	}
	cleanRoot := filepath.Clean(root)
	cleanCurrent := filepath.Clean(current)
	if cleanRoot == cleanCurrent {
		return false
	}
	return IsIgnoredDirName(entry.Name())
}

// IsIgnoredDirName reports whether a directory with this base name is skipped
// when scanning a project for manifests.
func IsIgnoredDirName(name string) bool {
	_, ignored := ignoredDirNames[strings.ToLower(name)]
	return ignored
}

func entrySize(path string, entry fs.DirEntry) (int64, error) {
	info, err := entry.Info()
	if err != nil {
		return 0, fmt.Errorf("stat %s: %w", path, err)
	}
	return info.Size(), nil
}

// loadBnignore reads the .bnignore file from the root directory and compiles
// the gitignore-style patterns. Returns nil if the file does not exist.
func loadBnignore(root string) *gitignore.GitIgnore {
	path := filepath.Join(root, bnignoreFile)
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil
	}
	ignore, err := gitignore.CompileIgnoreFile(path)
	if err != nil {
		return nil
	}
	return ignore
}

// shouldIgnorePath checks whether a path matches the .bnignore patterns.
func shouldIgnorePath(root, path string, isDir bool, ignore *gitignore.GitIgnore) bool {
	if ignore == nil {
		return false
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return false
	}
	rel = filepath.ToSlash(rel)
	if ignore.MatchesPath(rel) {
		return true
	}
	if isDir {
		return ignore.MatchesPath(rel + "/")
	}
	return false
}
