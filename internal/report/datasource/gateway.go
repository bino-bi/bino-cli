package datasource

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

// Environment variables a hosting service sets to point every gateway of a
// project at one data service. They win over the [data] table in bino.toml.
const (
	EnvDataURL   = "BINO_DATA_URL"
	EnvDataToken = config.RefusedVar
)

const sourceTypeGateway = "gateway"

// LiveGatewayReuse is how long preview, serve and the editor services reuse
// a gateway answer whose DataSource has not changed.
const LiveGatewayReuse = time.Minute

// gatewayTimeout bounds one request; the gateway has its own statement limit.
const gatewayTimeout = 5 * time.Minute

var gatewayNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)

// envDataToken is BINO_DATA_TOKEN, read once and then removed from the
// environment (see config.DataToken). Tests may replace it.
var envDataToken = config.DataToken

// dataTokenVar reads a BINO_DATA_TOKEN_<NAME> kept at start. Tests may
// replace it.
var dataTokenVar = config.DataTokenVar

// gatewayHTTP is the client for gateway requests; tests may replace it.
var gatewayHTTP = &http.Client{Timeout: gatewayTimeout}

// gatewayReuse is how long a fetched answer is reused in this process.
// Zero reuses it for the life of the process: one fetch per build.
var (
	gatewayMu      sync.Mutex
	gatewayReuse   time.Duration
	gatewayEntries = map[string]*gatewayEntry{}
	gatewayByName  = map[string]GatewayFetch{}
	gatewayTempDir string
	// gatewayProjectWritable is whether the gateway cache dir of a project
	// could be written when this process first looked.
	gatewayProjectWritable = map[string]bool{}
)

// SetGatewayReuse sets how long a gateway answer is reused before the next
// view registration fetches it again. Preview and serve set a short time;
// a build keeps the default of zero and fetches each query once.
func SetGatewayReuse(d time.Duration) {
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	gatewayReuse = d
}

// GatewayFetch is what the last fetch of a gateway DataSource returned.
type GatewayFetch struct {
	Gateway string
	QueryID string
}

// LastGatewayFetch returns the last fetch for the gateway DataSource name
// in this process.
func LastGatewayFetch(name string) (GatewayFetch, bool) {
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	f, ok := gatewayByName[name]
	return f, ok
}

type gatewayEntry struct {
	mu   sync.Mutex
	done bool
	at   time.Time
	meta *gatewayMeta
	err  error
}

// gatewayMeta is stored next to the rows so a process that may not fetch
// (the editor) can still build the view.
type gatewayMeta struct {
	Gateway     string   `json:"gateway"`
	QueryID     string   `json:"query_id,omitempty"`
	Columns     []string `json:"columns"`
	ColumnTypes []string `json:"column_types"`
	RowCount    int      `json:"row_count"`
	// Truncated is set only for a probe; a cut-off report answer fails.
	Truncated bool `json:"truncated,omitempty"`
	// Rows is the file name of the rows in the cache dir. Each fetch writes
	// a new file, so a build never sees rows another process fetched later.
	Rows string `json:"rows"`
	// dir is the cache dir the rows were written to or read from.
	dir string
}

// gatewaySource is one gateway DataSource with its place resolved.
type gatewaySource struct {
	name    string
	gateway string
	query   string
	base    string
	cfgErr  error
	dir     string // where this process writes the answer
	// projectDir is the project cache dir when dir is a temp dir, so an
	// answer already in the project can still be read.
	projectDir string
	key        string
	project    string
}

func (g gatewaySource) metaPath() string { return filepath.Join(g.dir, g.key+".json") }

// rowsPath is the rows file meta names, or "" when the name is not one this
// key writes (a hand-edited meta file must not point anywhere else).
func (g gatewaySource) rowsPath(meta *gatewayMeta) string {
	if meta == nil || !strings.HasPrefix(meta.Rows, g.key+"-") || !gatewayRowsRe.MatchString(meta.Rows) {
		return ""
	}
	if meta.dir != "" {
		return filepath.Join(meta.dir, meta.Rows)
	}
	return filepath.Join(g.dir, meta.Rows)
}

var gatewayRowsRe = regexp.MustCompile(`^gw-[0-9a-f]{32}-\d+\.ndjson$`)

// gatewayKeepRows is how long an older rows file of the same query stays, for
// a build in another process that still reads it.
const gatewayKeepRows = time.Hour

// GatewayError is a failed gateway fetch. It names the DataSource, the
// gateway and the gateway's query id (or, without one, its request id),
// never the token.
type GatewayError struct {
	DataSource string
	Gateway    string
	QueryID    string
	RequestID  string
	Msg        string
}

func (e *GatewayError) Error() string {
	msg := fmt.Sprintf("DataSource %s: gateway %s: %s", e.DataSource, e.Gateway, e.Msg)
	if e.QueryID != "" {
		msg += fmt.Sprintf(" (query id %s)", e.QueryID)
	} else if e.RequestID != "" {
		msg += fmt.Sprintf(" (request id %s)", e.RequestID)
	}
	return msg
}

// resolveGatewaySource finds where the gateway of spec is and where its
// answer is kept. A configuration error is kept in cfgErr so a process that
// does not fetch can still ignore it.
func resolveGatewaySource(spec sourceSpec, docFile string) gatewaySource {
	g := resolveGatewayTarget(spec, docFile)
	if g.cfgErr != nil {
		return g
	}
	g.dir, g.cfgErr = gatewayCacheDir(g.project)
	if g.project != "" {
		if pd := filepath.Join(g.project, ".bino", "cache", "gateway"); pd != g.dir {
			g.projectDir = pd
		}
	}
	return g
}

// resolveGatewayTarget is resolveGatewaySource without the cache dir, so a
// probe, which writes to a dir of its own, touches nothing in the project.
func resolveGatewayTarget(spec sourceSpec, docFile string) gatewaySource {
	g := gatewaySource{
		name:    spec.Name,
		gateway: strings.TrimSpace(spec.Gateway),
		query:   strings.TrimSpace(spec.Query),
	}
	if !gatewayNameRe.MatchString(g.gateway) {
		g.cfgErr = fmt.Errorf("gateway name %q is not valid: use letters, digits, '.', '_' and '-'", g.gateway)
		return g
	}
	if g.query == "" {
		g.cfgErr = fmt.Errorf("query is required for gateway datasources")
		return g
	}
	g.project = projectRootFor(docFile)
	g.base, g.cfgErr = gatewayBase(g.project, g.gateway)
	if g.cfgErr != nil {
		return g
	}
	sum := sha256.Sum256([]byte(g.gateway + "\x00" + g.query + "\x00" + g.base + "\x00" + g.project))
	g.key = "gw-" + hex.EncodeToString(sum[:16])
	return g
}

func projectRootFor(docFile string) string {
	if docFile == "" {
		return ""
	}
	root, err := pathutil.FindProjectRoot(filepath.Dir(docFile))
	if err != nil {
		return ""
	}
	return root
}

// gatewayBase returns the base URL of a gateway: {BINO_DATA_URL}/{gateway}
// when the environment sets it, else [data.gateways] or [data] url.
func gatewayBase(project, gateway string) (string, error) {
	if u := strings.TrimRight(strings.TrimSpace(os.Getenv(EnvDataURL)), "/"); u != "" {
		return u + "/" + url.PathEscape(gateway), nil
	}
	var data pathutil.DataConfig
	if project != "" {
		cfg, err := pathutil.LoadProjectConfig(project)
		if err != nil {
			return "", err
		}
		data = cfg.Data
	}
	if u := strings.TrimRight(strings.TrimSpace(data.Gateways[gateway]), "/"); u != "" {
		return u, nil
	}
	if u := strings.TrimRight(strings.TrimSpace(data.URL), "/"); u != "" {
		return u + "/" + url.PathEscape(gateway), nil
	}
	return "", fmt.Errorf("gateway %s is not configured: set %s, or [data] url or [data.gateways] %s in bino.toml", gateway, EnvDataURL, gateway)
}

// gatewayToken returns the token for the project: BINO_DATA_TOKEN, else the
// [data] token (a literal, or ${BINO_DATA_TOKEN_<NAME>}).
func gatewayToken(project string) (string, error) {
	if token := envDataToken(); token != "" {
		return token, nil
	}
	if project != "" {
		cfg, err := pathutil.LoadProjectConfig(project)
		if err != nil {
			return "", err
		}
		token := strings.TrimSpace(cfg.Data.Token)
		if name := config.TokenVarName(token); name != "" {
			if !config.IsRefusedVar(name) {
				return "", fmt.Errorf("[data] token cannot read ${%s}: use %s or a variable named %s_<NAME>", name, EnvDataToken, EnvDataToken)
			}
			val, ok := dataTokenVar(name)
			if !ok {
				return "", fmt.Errorf("[data] token references ${%s} but %s is not set", name, name)
			}
			token = strings.TrimSpace(val)
		}
		return token, nil
	}
	return "", nil
}

// gatewayCacheDir is .bino/cache/gateway in the project, or a private
// directory of this process when there is no project or it is not writable.
// The choice is made once per project, so every reader finds the answer
// where it was written. It is not the inline scratch dir
// .bino/cache/datasources: the DataSet run removes that one.
func gatewayCacheDir(project string) (string, error) {
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	if project != "" {
		dir := filepath.Join(project, ".bino", "cache", "gateway")
		writable, ok := gatewayProjectWritable[project]
		if !ok {
			writable = ProbeWritable(dir, 0o700) == nil
			gatewayProjectWritable[project] = writable
		}
		if writable {
			return dir, nil
		}
	}
	if gatewayTempDir == "" {
		// MkdirTemp creates the dir with mode 0700.
		dir, err := os.MkdirTemp("", "bino-datasources-")
		if err != nil {
			return "", err
		}
		gatewayTempDir = dir
	}
	return gatewayTempDir, nil
}

// RemoveGatewayTempDir removes the temp dir that holds gateway answers of
// this process, if one was made. The CLI calls it on exit.
func RemoveGatewayTempDir() error {
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	if gatewayTempDir == "" {
		return nil
	}
	err := os.RemoveAll(gatewayTempDir)
	gatewayTempDir = ""
	return err
}

// fetchGateway returns the answer for g, fetching it unless this process
// fetched it within the reuse time. Concurrent callers share one request.
func fetchGateway(ctx context.Context, session *duckdb.Session, g gatewaySource) (*gatewayMeta, error) {
	scope, ok := ctx.Value(gatewayScopeKey{}).(*gatewayScope)
	if ok {
		scope.mu.Lock()
		defer scope.mu.Unlock()
		if m := scope.metas[g.key]; m != nil {
			if _, err := os.Stat(g.rowsPath(m)); err == nil {
				recordGatewayFetch(g, m)
				return m, nil
			}
		}
	}
	var meta *gatewayMeta
	var err error
	if heldOnly(ctx) {
		meta = heldGatewayMeta(g, false)
		if meta == nil {
			err = &GatewayError{DataSource: g.name, Gateway: g.gateway, Msg: "no answer fetched yet"}
		} else {
			recordGatewayFetch(g, meta)
		}
	} else {
		meta, err = fetchGatewayOnce(ctx, session, g)
	}
	if ok && err == nil {
		scope.metas[g.key] = meta
	}
	return meta, err
}

type gatewayScopeKey struct{}

// gatewayScope pins the answer of each gateway query for one render, so
// every DataSet, payload and pass of it reads the same rows.
type gatewayScope struct {
	mu    sync.Mutex
	metas map[string]*gatewayMeta
}

// WithGatewayScope returns ctx with a scope in which each gateway query is
// answered once, whatever the reuse time. An existing scope is kept, so an
// outer caller can span several renders.
func WithGatewayScope(ctx context.Context) context.Context {
	if _, ok := ctx.Value(gatewayScopeKey{}).(*gatewayScope); ok {
		return ctx
	}
	return context.WithValue(ctx, gatewayScopeKey{}, &gatewayScope{metas: map[string]*gatewayMeta{}})
}

type gatewayHeldOnlyKey struct{}

// WithGatewayHeldOnly returns ctx in which a gateway source never fetches:
// it gets the answer this process holds, however old, and a view that
// already reads that query on the session is left as it is. A render that
// does not own refetching (a preview embed) uses it, so it never moves a
// shared view to another answer.
func WithGatewayHeldOnly(ctx context.Context) context.Context {
	return context.WithValue(ctx, gatewayHeldOnlyKey{}, true)
}

func heldOnly(ctx context.Context) bool {
	v, _ := ctx.Value(gatewayHeldOnlyKey{}).(bool) //nolint:errcheck // a missing value is false
	return v
}

// heldGatewayMeta is the last good answer of this process for g, or nil.
// With fresh set it is nil also when the answer is older than the reuse
// time.
func heldGatewayMeta(g gatewaySource, fresh bool) *gatewayMeta {
	gatewayMu.Lock()
	e := gatewayEntries[g.key]
	reuse := gatewayReuse
	gatewayMu.Unlock()
	if e == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.done || e.err != nil || !fileExists(g.rowsPath(e.meta)) {
		return nil
	}
	if fresh && reuse > 0 && time.Since(e.at) >= reuse {
		return nil
	}
	return e.meta
}

// GatewaysHeld reports whether this process holds an answer within the
// reuse time for every gateway DataSource in docs that a render would fetch
// (read and configured), so a render with WithGatewayHeldOnly can run.
// When it is false the caller fetches, under the lock of whoever owns
// refetching.
func GatewaysHeld(docs []config.Document) bool {
	read := gatewayReadBy(docs)
	for _, doc := range docs {
		if doc.Kind != "DataSource" {
			continue
		}
		spec, err := parseSpec(doc.Raw)
		if err != nil || spec.Type != sourceTypeGateway {
			continue
		}
		spec.Name = doc.Name
		g := resolveGatewaySource(spec, doc.File)
		if g.cfgErr != nil || !read(doc.Name) {
			continue
		}
		if heldGatewayMeta(g, true) == nil {
			return false
		}
	}
	return true
}

func fetchGatewayOnce(ctx context.Context, session *duckdb.Session, g gatewaySource) (*gatewayMeta, error) {
	gatewayMu.Lock()
	e := gatewayEntries[g.key]
	if e == nil {
		e = &gatewayEntry{}
		gatewayEntries[g.key] = e
	}
	reuse := gatewayReuse
	gatewayMu.Unlock()

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.done && (reuse == 0 || time.Since(e.at) < reuse) {
		if e.err != nil {
			return nil, e.err
		}
		if _, err := os.Stat(g.rowsPath(e.meta)); err == nil {
			recordGatewayFetch(g, e.meta)
			return e.meta, nil
		}
	}

	start := time.Now()
	meta, rowsBytes, err := requestGateway(ctx, g, false)
	// A failed local write says nothing about the gateway: it is not kept
	// as the answer, so the next call tries again.
	writeFailed := false
	if err == nil {
		err = writeGatewayFiles(g, meta, rowsBytes)
		writeFailed = err != nil
	}
	if session != nil {
		m := duckdb.QueryExecMeta{
			Query:      g.query,
			QueryType:  "gateway_fetch",
			Datasource: g.name,
			Gateway:    g.gateway,
			StartTime:  start,
			DurationMs: time.Since(start).Milliseconds(),
		}
		var ge *GatewayError
		if meta != nil {
			m.GatewayQueryID, m.RowCount, m.Columns = meta.QueryID, meta.RowCount, meta.Columns
		} else if errors.As(err, &ge) {
			m.GatewayQueryID = ge.QueryID
		}
		if err != nil {
			m.Error = err.Error()
		}
		session.LogQueryExec(m)
	}
	if err != nil && (writeFailed || ctx.Err() != nil) {
		// A cancelled build says nothing about the gateway either.
		return nil, err
	}
	e.done, e.at, e.meta, e.err = true, time.Now(), meta, err
	if err != nil {
		return nil, err
	}
	recordGatewayFetch(g, meta)
	return meta, nil
}

func recordGatewayFetch(g gatewaySource, meta *gatewayMeta) {
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	gatewayByName[g.name] = GatewayFetch{Gateway: g.gateway, QueryID: meta.QueryID}
}

// gatewayAnswer is the JSON answer of POST /v1/query with typed values.
// Cells stay raw so wide numbers keep every digit.
type gatewayAnswer struct {
	QueryID     string              `json:"query_id"`
	Columns     []string            `json:"columns"`
	ColumnTypes []string            `json:"column_types"`
	Rows        [][]json.RawMessage `json:"rows"`
	RowCount    int                 `json:"row_count"`
	Truncated   bool                `json:"truncated"`
}

// requestGateway sends the query and returns the answer as the scratch rows
// (one JSON object per line, every cell as text or null) and its metadata.
func requestGateway(ctx context.Context, g gatewaySource, partialOK bool) (*gatewayMeta, []byte, error) {
	requestID := ""
	fail := func(queryID, format string, args ...any) (*gatewayMeta, []byte, error) {
		return nil, nil, &GatewayError{DataSource: g.name, Gateway: g.gateway, QueryID: queryID, RequestID: requestID, Msg: fmt.Sprintf(format, args...)}
	}
	token, err := gatewayToken(g.project)
	if err != nil {
		return fail("", "%v", err)
	}
	if token == "" {
		return fail("", "no token: set %s or [data] token in bino.toml", EnvDataToken)
	}
	body, err := json.Marshal(map[string]any{"sql": g.query, "format": "json", "typed_values": true})
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.base+"/v1/query", bytes.NewReader(body))
	if err != nil {
		return fail("", "build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := gatewayHTTP.Do(req)
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() || errors.Is(err, context.DeadlineExceeded) {
			return fail("", "no answer within the time limit")
		}
		return fail("", "cannot reach %s: %v", redactURL(g.base), unwrapURLError(err))
	}
	defer resp.Body.Close() //nolint:errcheck // read-only body
	queryID := resp.Header.Get("X-Query-Id")
	requestID = resp.Header.Get("X-Request-Id")
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fail(queryID, "read answer: %v", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var e struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			QueryID string `json:"query_id"`
		}
		_ = json.Unmarshal(data, &e) //nolint:errcheck // a body that is not JSON leaves the fields empty
		if e.QueryID != "" {
			queryID = e.QueryID
		}
		detail := strings.TrimSpace(strings.Join(nonEmpty(e.Code, e.Message), ": "))
		if detail == "" {
			detail = http.StatusText(resp.StatusCode)
		}
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			return fail(queryID, "the token was not accepted (401 %s); check %s or [data] token in bino.toml", detail, EnvDataToken)
		case http.StatusForbidden:
			return fail(queryID, "the gateway policy denied the query (403 %s)", detail)
		case http.StatusGatewayTimeout, http.StatusRequestTimeout:
			return fail(queryID, "the query ran out of time (%d %s)", resp.StatusCode, detail)
		default:
			return fail(queryID, "the gateway answered %d %s", resp.StatusCode, detail)
		}
	}

	var ans gatewayAnswer
	if err := json.Unmarshal(data, &ans); err != nil {
		return fail(queryID, "the answer is not valid JSON: %v", err)
	}
	if ans.QueryID != "" {
		queryID = ans.QueryID
	}
	// A probe is partial by design; only a report answer must be whole.
	if ans.Truncated && !partialOK {
		return fail(queryID, "the gateway cut the answer off after %d rows, and a report is never built from a partial result. Aggregate in the query (GROUP BY, filters) so the result fits the gateway's row limit", len(ans.Rows))
	}
	if len(ans.Columns) == 0 {
		return fail(queryID, "the answer has no columns")
	}
	if len(ans.ColumnTypes) != len(ans.Columns) {
		return fail(queryID, "the answer has no column types for all columns; the gateway must be sluice v0.1.0 or newer")
	}
	for i, t := range ans.ColumnTypes {
		ans.ColumnTypes[i] = readableType(t)
		if !validDuckDBType(ans.ColumnTypes[i]) {
			return fail(queryID, "the answer has a column type bino cannot read: %q", t)
		}
	}

	var out bytes.Buffer
	for i, row := range ans.Rows {
		if len(row) != len(ans.Columns) {
			return fail(queryID, "row %d has %d values for %d columns", i+1, len(row), len(ans.Columns))
		}
		out.WriteByte('{')
		for c, cell := range row {
			if c > 0 {
				out.WriteByte(',')
			}
			out.WriteString(`"c` + strconv.Itoa(c) + `":`)
			out.Write(cellText(cell))
		}
		out.WriteString("}\n")
	}
	return &gatewayMeta{
		Gateway:     g.gateway,
		QueryID:     queryID,
		Columns:     ans.Columns,
		ColumnTypes: ans.ColumnTypes,
		RowCount:    len(ans.Rows),
		Truncated:   ans.Truncated,
	}, out.Bytes(), nil
}

func nonEmpty(parts ...string) []string {
	var out []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

// readableType is the type a column is read as. ENUM and UNION stay text:
// their values cannot be cast back from the gateway's text. A BLOB inside a
// LIST, STRUCT or MAP stays its base64 text, because a JSON cast would keep
// that text as the bytes.
func readableType(t string) string {
	u := strings.ToUpper(strings.TrimSpace(t))
	if strings.HasPrefix(u, "ENUM(") || strings.HasPrefix(u, "UNION(") {
		return "VARCHAR"
	}
	if !strings.ContainsAny(t, "([") {
		return t
	}
	// Only outside quoted field names, and only in type position.
	parts := strings.Split(t, `"`)
	for i := 0; i < len(parts); i += 2 {
		parts[i] = nestedBlobRe.ReplaceAllString(parts[i], "${1}VARCHAR$3")
	}
	return strings.Join(parts, `"`)
}

var nestedBlobRe = regexp.MustCompile(`(?i)(^|[\s(,])(BLOB|BYTEA|VARBINARY|BINARY)(\s*(?:[,)\[]|$))`)

// redactURL hides a password in a URL for error text.
func redactURL(raw string) string {
	if u, err := url.Parse(raw); err == nil {
		return u.Redacted()
	}
	return raw
}

// unwrapURLError drops the method and URL that *url.Error repeats.
func unwrapURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

// cellText turns a typed cell into a JSON string or null. Numbers and
// booleans keep their exact text; the view casts it to the column type.
func cellText(cell json.RawMessage) []byte {
	cell = bytes.TrimSpace(cell)
	switch {
	case len(cell) == 0 || bytes.Equal(cell, []byte("null")):
		return []byte("null")
	case cell[0] == '"':
		return cell
	default:
		quoted, _ := json.Marshal(string(cell)) //nolint:errcheck // marshaling a string cannot fail
		return quoted
	}
}

// writeGatewayFiles writes a new rows file, then renames the metadata that
// names it into place. That rename is the one commit point: a reader that
// reads the metadata once gets columns, types and rows of the same answer.
// A rows file is never written again.
func writeGatewayFiles(g gatewaySource, meta *gatewayMeta, rows []byte) error {
	dir := g.dir
	if hasDotDotElement(dir) {
		return fmt.Errorf("gateway cache dir %s is not clean", dir)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	meta.Rows = fmt.Sprintf("%s-%d.ndjson", g.key, time.Now().UnixNano())
	meta.dir = dir
	metaBytes, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(g.rowsPath(meta), rows); err != nil {
		return err
	}
	if err := writeFileAtomic(g.metaPath(), metaBytes); err != nil {
		return err
	}
	pruneGatewayRows(g, meta.Rows)
	return nil
}

// pruneGatewayRows removes rows files of g older than gatewayKeepRows,
// except keep and the file the metadata on disk names now (another process
// may have committed since). A file still open on Windows stays.
func pruneGatewayRows(g gatewaySource, keep string) {
	dir := g.dir
	if hasDotDotElement(dir) {
		return
	}
	current := ""
	if meta, ok := readGatewayMetaIn(g, g.dir); ok {
		current = meta.Rows
	}
	old, _ := filepath.Glob(filepath.Join(dir, g.key+"-*.ndjson")) //nolint:errcheck // the pattern is valid
	for _, f := range old {
		if base := filepath.Base(f); base == keep || base == current || hasDotDotElement(f) {
			continue
		}
		if info, err := os.Stat(f); err == nil && time.Since(info.ModTime()) > gatewayKeepRows {
			os.Remove(f) //nolint:errcheck // best-effort cleanup
		}
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// hasDotDotElement reports a ".." element in p. A name that only contains
// two dots, like reports..2024, is fine.
func hasDotDotElement(p string) bool {
	for _, e := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if e == ".." {
			return true
		}
	}
	return false
}

func writeFileAtomic(path string, data []byte) error {
	// Every path here is built with filepath.Join, which removes "..".
	if hasDotDotElement(path) {
		return fmt.Errorf("path %s is not clean", path)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, werr := f.Write(data)
	cerr := f.Close()
	if werr != nil || cerr != nil {
		os.Remove(tmp) //nolint:errcheck // best-effort cleanup
		return errors.Join(werr, cerr)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp) //nolint:errcheck // best-effort cleanup
		return err
	}
	return nil
}

// readGatewayMeta reads the metadata of the last fetch of g, if any: the
// one this process writes, else one already in the project.
func readGatewayMeta(g gatewaySource) (*gatewayMeta, bool) {
	if meta, ok := readGatewayMetaIn(g, g.dir); ok {
		return meta, true
	}
	if g.projectDir != "" {
		return readGatewayMetaIn(g, g.projectDir)
	}
	return nil, false
}

func readGatewayMetaIn(g gatewaySource, dir string) (*gatewayMeta, bool) {
	if g.cfgErr != nil {
		return nil, false
	}
	data, err := os.ReadFile(filepath.Join(dir, g.key+".json"))
	if err != nil {
		return nil, false
	}
	var meta gatewayMeta
	if json.Unmarshal(data, &meta) != nil || len(meta.Columns) == 0 || len(meta.Columns) != len(meta.ColumnTypes) {
		return nil, false
	}
	for _, t := range meta.ColumnTypes {
		if !validDuckDBType(t) {
			return nil, false
		}
	}
	meta.dir = dir
	return &meta, true
}

// gatewaySelectSQL reads the scratch rows with the exact column types.
func gatewaySelectSQL(rowsPath string, meta *gatewayMeta) string {
	cols := make([]string, len(meta.Columns))
	exprs := make([]string, len(meta.Columns))
	for i, name := range meta.Columns {
		c := "c" + strconv.Itoa(i)
		cols[i] = fmt.Sprintf("'%s': 'VARCHAR'", c)
		exprs[i] = castExpr(c, meta.ColumnTypes[i]) + " AS " + quoteIdentifier(name)
	}
	return fmt.Sprintf("SELECT %s FROM read_json('%s', columns = {%s}, format = 'newline_delimited')",
		strings.Join(exprs, ", "), escapeSQLString(filepath.ToSlash(rowsPath)), strings.Join(cols, ", "))
}

// castExpr turns the text of a cell back into its DuckDB type, following
// how the gateway writes typed values.
func castExpr(col, typ string) string {
	t := strings.ToUpper(strings.TrimSpace(typ))
	switch {
	case t == "NULL" || t == `"NULL"`:
		return "NULL"
	case t == "VARCHAR":
		return col
	case t == "BLOB" || t == "BYTEA":
		return "from_base64(" + col + ")"
	case t == "JSON":
		return "CAST(" + col + " AS JSON)"
	case strings.HasSuffix(t, "]") || strings.HasPrefix(t, "STRUCT") || strings.HasPrefix(t, "MAP"):
		return "CAST(CAST(" + col + " AS JSON) AS " + typ + ")"
	default:
		return "CAST(" + col + " AS " + typ + ")"
	}
}

func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

var (
	duckDBTypeRe    = regexp.MustCompile(`^[A-Za-z0-9_ ,()\[\]"]+$`)
	gatewayQuotedRe = regexp.MustCompile(`^[A-Za-z0-9_ ]$`)
)

// validDuckDBType accepts a type name as DuckDB prints it and refuses
// anything that could end the CAST it is put in.
func validDuckDBType(t string) bool {
	if t == "" || len(t) > 1024 || !duckDBTypeRe.MatchString(t) {
		return false
	}
	depth, quoted := 0, false
	for _, r := range t {
		switch {
		case r == '"':
			quoted = !quoted
		case quoted:
			if !gatewayQuotedRe.MatchString(string(r)) {
				return false
			}
		case r == '(' || r == '[':
			depth++
		case r == ')' || r == ']':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0 && !quoted
}

// gatewayView is the CREATE VIEW for a gateway DataSource and the answer it
// reads. With fetch false it only reads the metadata on disk, once, and
// never sends the query; with no answer there yet it returns a nil meta, so
// the name has no columns.
func gatewayView(ctx context.Context, session *duckdb.Session, spec sourceSpec, g gatewaySource, fetch bool) (viewSQL string, meta *gatewayMeta, err error) {
	if fetch {
		if g.cfgErr != nil {
			return "", nil, &GatewayError{DataSource: g.name, Gateway: g.gateway, Msg: g.cfgErr.Error()}
		}
		meta, err = fetchGateway(ctx, session, g)
		if err != nil {
			return "", nil, err
		}
	} else {
		m, ok := readGatewayMeta(g)
		if !ok || !fileExists(g.rowsPath(m)) {
			return "", nil, nil
		}
		meta = m
	}
	sampleClause, err := buildSampleClause(spec.Sample)
	if err != nil {
		return "", nil, fmt.Errorf("datasource %q: %w", spec.Name, err)
	}
	return fmt.Sprintf("CREATE OR REPLACE VIEW %s AS %s%s", quoteIdentifier(spec.Name), gatewaySelectSQL(g.rowsPath(meta), meta), sampleClause), meta, nil
}

// probeGateway runs the query of a draft DataSource with a LIMIT through
// POST /v1/query and returns its select over a file in a temporary
// directory. The caller removes the directory.
func probeGateway(ctx context.Context, spec sourceSpec, baseDir string, limit int) (selectSQL, tmpDir string, truncated bool, err error) {
	g := resolveGatewayTarget(spec, filepath.Join(baseDir, "probe.yaml"))
	if g.cfgErr != nil {
		return "", "", false, &GatewayError{DataSource: g.name, Gateway: g.gateway, Msg: g.cfgErr.Error()}
	}
	g.query = fmt.Sprintf("SELECT * FROM (\n%s\n) AS q LIMIT %d", trimSQLTail(g.query), limit)
	meta, rows, err := requestGateway(ctx, g, true)
	if err != nil {
		return "", "", false, err
	}
	tmpDir, err = os.MkdirTemp("", "bino-probe-gateway-")
	if err != nil {
		return "", "", false, err
	}
	// The probe writes under a fresh key in its own dir: nothing of the
	// request names a path it writes.
	var rnd [16]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		os.RemoveAll(tmpDir) //nolint:errcheck // best-effort cleanup
		return "", "", false, err
	}
	w := gatewaySource{name: g.name, gateway: g.gateway, dir: tmpDir, key: "gw-" + hex.EncodeToString(rnd[:])}
	if err := writeGatewayFiles(w, meta, rows); err != nil {
		os.RemoveAll(tmpDir) //nolint:errcheck // best-effort cleanup
		return "", "", false, err
	}
	return gatewaySelectSQL(w.rowsPath(meta), meta), tmpDir, meta.Truncated, nil
}

// trimSQLTail drops the semicolons, comments and space after the last
// statement, so the query can sit inside a subquery.
func trimSQLTail(q string) string {
	end := 0
	for i := 0; i < len(q); {
		c := q[i]
		switch {
		case c == '-' && strings.HasPrefix(q[i:], "--"):
			j := strings.IndexByte(q[i:], '\n')
			if j < 0 {
				i = len(q)
			} else {
				i += j
			}
		case c == '/' && strings.HasPrefix(q[i:], "/*"):
			j := strings.Index(q[i+2:], "*/")
			if j < 0 {
				i = len(q)
			} else {
				i += j + 4
			}
		case c == '\'' || c == '"':
			i = quotedEnd(q, i)
			end = i
		case c == ';' || c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		default:
			i++
			end = i
		}
	}
	return q[:end]
}

// quotedEnd returns the index after the quoted text that starts at q[i];
// a doubled quote is part of the text.
func quotedEnd(q string, i int) int {
	quote := q[i]
	for j := i + 1; j < len(q); j++ {
		if q[j] != quote {
			continue
		}
		if j+1 < len(q) && q[j+1] == quote {
			j++
			continue
		}
		return j + 1
	}
	return len(q)
}
