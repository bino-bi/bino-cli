package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/projectlayout"
	"bino.bi/bino/internal/report/config"
	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/internal/schema"
)

// ManifestInfo holds metadata about a manifest document.
type ManifestInfo struct {
	File     string
	Position int
	Kind     string
	Name     string
}

// FilePattern describes the file organization pattern detected in the project.
type FilePattern struct {
	Mode      string // "separate-files" or "multi-document"
	Directory string // For separate-files: common directory (e.g., "datasets/")
	File      string // For multi-document: common file (e.g., "data.yaml")
	DocCount  int    // Number of documents in the file (for multi-document)
}

// ScanManifests scans the working directory for existing manifest documents.
// Uses lenient mode to handle partially valid manifests.
func ScanManifests(ctx context.Context, dir string) ([]ManifestInfo, error) {
	dir = filepath.Clean(dir)

	docs, err := config.LoadDirWithOptions(ctx, dir, config.LoadOptions{
		Lenient: true,
	})
	if err != nil {
		// If we can't load at all, return empty list rather than error
		// This allows the add command to work in empty projects
		return nil, nil //nolint:nilerr // best effort: non-fatal for suggestions
	}

	manifests := make([]ManifestInfo, 0, len(docs))
	for _, doc := range docs {
		manifests = append(manifests, ManifestInfo{
			File:     doc.File,
			Position: doc.Position,
			Kind:     doc.Kind,
			Name:     doc.Name,
		})
	}

	return manifests, nil
}

// FilterByKind returns manifests matching any of the specified kinds.
func FilterByKind(manifests []ManifestInfo, kinds ...string) []ManifestInfo {
	if len(kinds) == 0 {
		return manifests
	}

	kindSet := make(map[string]bool)
	for _, k := range kinds {
		kindSet[k] = true
	}

	filtered := make([]ManifestInfo, 0)
	for _, m := range manifests {
		if kindSet[m.Kind] {
			filtered = append(filtered, m)
		}
	}

	return filtered
}

// IsNameUnique checks if a name is unique within a kind.
func IsNameUnique(manifests []ManifestInfo, kind, name string) bool {
	for _, m := range manifests {
		if m.Kind == kind && m.Name == name {
			return false
		}
	}
	return true
}

// FindByName finds a manifest by kind and name.
func FindByName(manifests []ManifestInfo, kind, name string) *ManifestInfo {
	for _, m := range manifests {
		if m.Kind == kind && m.Name == name {
			return &m
		}
	}
	return nil
}

// DetectFilePattern analyzes existing manifests to determine file organization.
func DetectFilePattern(manifests []ManifestInfo, kind string) FilePattern {
	kindManifests := FilterByKind(manifests, kind)

	if len(kindManifests) == 0 {
		// No existing manifests of this kind - use separate-files as default
		dir := defaultDirectoryForKind(kind)
		return FilePattern{
			Mode:      "separate-files",
			Directory: dir,
		}
	}

	// Count documents per file
	fileCounts := make(map[string]int)
	for _, m := range kindManifests {
		fileCounts[m.File]++
	}

	// Calculate average documents per file
	totalFiles := len(fileCounts)
	totalDocs := len(kindManifests)
	avgDocsPerFile := float64(totalDocs) / float64(totalFiles)

	// If average is less than 2, use separate-files mode
	if avgDocsPerFile < 2.0 {
		// Find the common directory
		dir := findCommonDirectory(kindManifests)
		return FilePattern{
			Mode:      "separate-files",
			Directory: dir,
		}
	}

	// Multi-document mode: find the file with most documents
	var maxFile string
	var maxCount int
	for file, count := range fileCounts {
		if count > maxCount {
			maxFile = file
			maxCount = count
		}
	}

	return FilePattern{
		Mode:     "multi-document",
		File:     maxFile,
		DocCount: maxCount,
	}
}

// defaultDirectoryForKind returns the default directory for a kind. It delegates
// to projectlayout, the single source of truth for the canonical folder layout.
func defaultDirectoryForKind(kind string) string {
	return projectlayout.DirForKind(kind)
}

// findCommonDirectory finds the most common directory among manifests.
func findCommonDirectory(manifests []ManifestInfo) string {
	if len(manifests) == 0 {
		return ""
	}

	dirCounts := make(map[string]int)
	for _, m := range manifests {
		dir := filepath.Dir(m.File)
		dirCounts[dir]++
	}

	var maxDir string
	var maxCount int
	for dir, count := range dirCounts {
		if count > maxCount {
			maxDir = dir
			maxCount = count
		}
	}

	// Return relative path from cwd
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, maxDir); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}

	return maxDir
}

// SuggestOutputPath suggests an output path based on the file pattern.
func SuggestOutputPath(pattern FilePattern, name, kind string) string {
	switch pattern.Mode {
	case "multi-document":
		return pattern.File
	case "separate-files":
		dir := pattern.Directory
		if dir == "" {
			dir = defaultDirectoryForKind(kind)
		}
		return filepath.Join(dir, name+".yaml")
	default:
		return filepath.Join(defaultDirectoryForKind(kind), name+".yaml")
	}
}

// WriteManifest writes a manifest to a new file.
func WriteManifest(path, content string) error {
	// Ensure parent directory exists
	dir := filepath.Dir(path)
	if err := pathutil.EnsureDir(dir); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}

	// Check if file exists
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("file %s already exists", path)
	}

	// Write file atomically (tmp + rename) so a crash mid-write cannot leave a
	// partially written manifest.
	if err := atomicWriteFile(path, []byte(content)); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

// atomicWriteFile writes data to path via a temp file in the same directory
// followed by an atomic rename, so an interrupted write never corrupts the
// destination file. The destination is created with 0o644 permissions.
func atomicWriteFile(path string, data []byte) error {
	const perm os.FileMode = 0o644
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".bino-write-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once the rename succeeds

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close() //nolint:errcheck // best-effort close on the error path; the primary error is returned
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}

// AppendToManifest appends a manifest to an existing multi-document file.
func AppendToManifest(path, content string) error {
	// Read existing content
	existing, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	// Write back atomically.
	if err := atomicWriteFile(path, []byte(appendedManifest(string(existing), content))); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

// appendedManifest adds a document to the text of a manifest file.
func appendedManifest(existing, content string) string {
	if !strings.HasSuffix(existing, "\n") {
		existing += "\n"
	}
	return existing + "---\n" + content
}

// WriteSchemaDocument validates and writes a schema.Document to a file.
// It handles both creating new files and appending to existing multi-document files.
// The out writer is used to print success messages.
func WriteSchemaDocument(doc *schema.Document, workdir, outputPath string, appendMode bool, out io.Writer) error {
	manifestBytes, err := renderValidDocument(doc)
	if err != nil {
		return err
	}
	return writeManifestBytes(manifestBytes, workdir, outputPath, appendMode, out)
}

// renderValidDocument returns the text of a document that passes the schema.
func renderValidDocument(doc *schema.Document) ([]byte, error) {
	// Validate the document name
	if err := ValidateName(doc.Metadata.Name); err != nil {
		return nil, ConfigError(err)
	}

	// Marshal to YAML
	manifestBytes, err := yaml.Marshal(doc)
	if err != nil {
		return nil, RuntimeError(fmt.Errorf("render manifest: %w", err))
	}

	// Validate against JSON schema
	if err := schema.Validate(manifestBytes); err != nil {
		return nil, ConfigError(fmt.Errorf("generated manifest is invalid: %w", err))
	}
	if doc.Kind == schema.KindDataSet {
		if err := checkDataSet(manifestBytes); err != nil {
			return nil, ConfigError(fmt.Errorf("generated manifest is invalid: %w", err))
		}
	}
	return manifestBytes, nil
}

// checkDataSet returns the faults of a DataSet that the schema does not see, as
// bino lint does.
func checkDataSet(manifestBytes []byte) error {
	var doc any
	if err := yaml.Unmarshal(manifestBytes, &doc); err != nil {
		return err
	}
	docJSON, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return reportspec.ValidateDocument(docJSON)
}

// WriteRawDocument validates and writes a map-based manifest document. It is
// the sibling of WriteSchemaDocument for builders that need YAML shapes a
// *schema.Document cannot express (parameterized page refs); both go through
// the same validate-then-write gate.
func WriteRawDocument(doc map[string]any, workdir, outputPath string, appendMode bool, out io.Writer) error {
	name := ""
	if meta, ok := doc["metadata"].(map[string]any); ok {
		name, _ = meta["name"].(string)
	}
	if err := ValidateName(name); err != nil {
		return ConfigError(err)
	}

	manifestBytes, err := yaml.Marshal(doc)
	if err != nil {
		return RuntimeError(fmt.Errorf("render manifest: %w", err))
	}

	if err := schema.Validate(manifestBytes); err != nil {
		return ConfigError(fmt.Errorf("generated manifest is invalid: %w", err))
	}

	return writeManifestBytes(manifestBytes, workdir, outputPath, appendMode, out)
}

// writeManifestBytes resolves the output path and writes (or appends) the
// already-validated manifest bytes.
func writeManifestBytes(manifestBytes []byte, workdir, outputPath string, appendMode bool, out io.Writer) error {
	manifest := string(manifestBytes)

	absPath := outputPath
	if !filepath.IsAbs(outputPath) {
		absPath = filepath.Join(workdir, outputPath)
	}

	if appendMode {
		if err := AppendToManifest(absPath, manifest); err != nil {
			return RuntimeError(err)
		}
		fmt.Fprintf(out, "Appended to %s\n", outputPath)
	} else {
		if err := WriteManifest(absPath, manifest); err != nil {
			return RuntimeError(err)
		}
		fmt.Fprintf(out, "Created %s\n", outputPath)
	}

	return nil
}

// RenderSchemaDocument renders a schema.Document to YAML bytes.
// Useful for previewing before writing.
func RenderSchemaDocument(doc *schema.Document) ([]byte, error) {
	return yaml.Marshal(doc)
}

// DataSetManifestData holds data for rendering a DataSet manifest.
type DataSetManifestData struct {
	Name         string
	Description  string
	Constraints  []string
	Dependencies []string
	Query        string // SQL query content (inline)
	QueryFile    string // SQL file path (external)
	PRQL         string // PRQL query content (inline)
	PRQLFile     string // PRQL file path (external)
	Source       string // DataSource name (pass-through, or the source of Mapping)
	Where        map[string]any
	Mapping      map[string]any
}

// DataSourceManifestData holds data for rendering a DataSource manifest.
type DataSourceManifestData struct {
	Name        string
	Description string
	Constraints []string
	Type        DataSourceType

	// For file-based sources (csv, parquet, excel, json)
	Path string

	// For database sources (postgres_query, mysql_query)
	DBHost     string
	DBPort     int
	DBDatabase string
	DBSchema   string
	DBUser     string
	DBSecret   string // ConnectionSecret name
	DBQuery    string

	// Gateway names the data gateway of a gateway source; DBQuery is its query.
	Gateway string

	// Excel-specific options
	Sheet string

	// For excel: optional cell range (A4:D7).
	Range string

	// CSV-specific options
	CSVLocale           string
	CSVDelimiter        string
	CSVHeader           *bool
	CSVSkipRows         int
	CSVThousands        string
	CSVDecimalSeparator string
	CSVDateFormat       string
	CSVColumnNames      []string

	// Columns maps column name to DuckDB type.
	Columns map[string]string

	// Ephemeral, when set, marks the datasource as non-cacheable.
	Ephemeral *bool
}

// quoteYAMLIfNeeded adds quotes to a string if it contains special characters.
func quoteYAMLIfNeeded(s string) string {
	// Check if quoting is needed
	needsQuotes := false
	for _, r := range s {
		switch r {
		case ':', '#', '[', ']', '{', '}', '&', '*', '!', '|', '>', '\'', '"', '%', '@', '`', ',', '?':
			needsQuotes = true
		}
	}
	if strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ") {
		needsQuotes = true
	}

	if needsQuotes {
		return fmt.Sprintf("%q", s)
	}

	return s
}

// SearchQueryFiles searches for SQL and PRQL files in the project.
func SearchQueryFiles(dir string, ext string) ([]string, error) {
	var files []string

	// Search in common locations
	searchDirs := []string{
		".",
		"queries",
		"sql",
		"prql",
	}

	for _, searchDir := range searchDirs {
		searchPath := filepath.Join(dir, searchDir)
		if _, err := os.Stat(searchPath); os.IsNotExist(err) {
			continue
		}

		err := filepath.WalkDir(searchPath, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil //nolint:nilerr // best effort: non-fatal for suggestions
			}
			if d.IsDir() {
				// Skip hidden directories and common ignores
				name := d.Name()
				if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.EqualFold(filepath.Ext(path), ext) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			continue
		}
	}

	// Sort by path
	sort.Strings(files)

	return files, nil
}

// ManifestsToFuzzyItems converts manifest infos to fuzzy search items.
func ManifestsToFuzzyItems(manifests []ManifestInfo) []FuzzyItem {
	items := make([]FuzzyItem, len(manifests))
	for i, m := range manifests {
		items[i] = FuzzyItem{
			Name:     m.Name,
			Kind:     m.Kind,
			File:     m.File,
			Position: m.Position,
		}
	}
	return items
}

// FilesToFuzzyItems converts file paths to fuzzy search items.
func FilesToFuzzyItems(files []string, kind string) []FuzzyItem {
	items := make([]FuzzyItem, len(files))
	for i, f := range files {
		// Get relative path for display
		rel := f
		if wd, err := os.Getwd(); err == nil {
			if r, err := filepath.Rel(wd, f); err == nil && !strings.HasPrefix(r, "..") {
				rel = r
			}
		}
		items[i] = FuzzyItem{
			Name:     rel,
			Kind:     kind,
			File:     f,
			Position: 0,
		}
	}
	return items
}

// GetMultiDocFiles returns a list of multi-document YAML files.
func GetMultiDocFiles(manifests []ManifestInfo) []string {
	fileCounts := make(map[string]int)
	for _, m := range manifests {
		fileCounts[m.File]++
	}

	var files []string
	for file, count := range fileCounts {
		if count > 1 {
			files = append(files, file)
		}
	}

	sort.Strings(files)
	return files
}
