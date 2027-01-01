package datasource

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/pkg/duckdb"
)

// TestBuildAttachSQLQuotesSpecialNames proves that a DataSource name
// containing characters outside a bare SQL identifier (as allowed for a
// "@scope/name" registry identity, e.g. "@acme/revenue-table") produces a
// correctly quoted ATTACH statement rather than a broken one. Before this
// fix, postgresAttachName/mysqlAttachName spliced the name straight into
// "AS <name>" unquoted, which only stayed safe because the schema forbade
// hyphens, '@', and '/' in a DataSource name - now that scoped names are
// allowed, the AS clause must be quoted.
func TestBuildAttachSQLQuotesSpecialNames(t *testing.T) {
	tests := []struct {
		name           string
		wantAttachName string
		build          func(sourceSpec) (string, string)
	}{
		{"postgres, no secret", "_pg_@acme/revenue-table", func(s sourceSpec) (string, string) {
			return buildPostgresAttachSQL(s)
		}},
		{"mysql, no secret", "_mysql_@acme/revenue-table", func(s sourceSpec) (string, string) {
			return buildMySQLAttachSQL(s)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := sourceSpec{
				Name:       "@acme/revenue-table",
				Connection: &sqlConnection{Host: "db.example.com", Database: "app"},
			}
			attachName, attachSQL := tt.build(spec)
			if attachName != tt.wantAttachName {
				t.Errorf("attachName = %q, want %q", attachName, tt.wantAttachName)
			}
			wantClause := `AS "` + tt.wantAttachName + `"`
			if !strings.Contains(attachSQL, wantClause) {
				t.Errorf("attachSQL = %q, want it to contain quoted %q", attachSQL, wantClause)
			}
		})
	}
}

func TestBuildAttachSQLQuotesSpecialNamesWithSecret(t *testing.T) {
	spec := sourceSpec{
		Name:       "@acme/revenue-table",
		Connection: &sqlConnection{Host: "db.example.com", Database: "app", Secret: "acme-secret"},
	}
	attachName, attachSQL := buildPostgresAttachSQL(spec)
	wantAttachName := "_pg_@acme/revenue-table"
	if attachName != wantAttachName {
		t.Errorf("attachName = %q, want %q", attachName, wantAttachName)
	}
	if !strings.Contains(attachSQL, `AS "`+wantAttachName+`"`) {
		t.Errorf("attachSQL = %q, want a quoted AS clause", attachSQL)
	}
	if !strings.Contains(attachSQL, `SECRET "acme-secret"`) {
		t.Errorf("attachSQL = %q, want a quoted SECRET clause", attachSQL)
	}
}

// TestBuildAttachSQLIsReadOnly checks that a report cannot write to its source.
func TestBuildAttachSQLIsReadOnly(t *testing.T) {
	for _, secret := range []string{"", "acme-secret"} {
		spec := sourceSpec{Name: "sales", Connection: &sqlConnection{Host: "db.example.com", Database: "app", Secret: secret}}
		for sourceType, build := range map[string]func(sourceSpec) (string, string){
			"postgres": buildPostgresAttachSQL,
			"mysql":    buildMySQLAttachSQL,
		} {
			if _, attachSQL := build(spec); !strings.Contains(attachSQL, "(TYPE "+sourceType+", READ_ONLY") {
				t.Errorf("attachSQL = %q, want READ_ONLY", attachSQL)
			}
		}
	}
}

// The MySQL extension of DuckDB knows only " as a quote.
func TestBuildMySQLConnection(t *testing.T) {
	got := buildMySQLConnection(sqlConnection{Host: "db.example.com", Port: 3306, User: `o'd "x\`, Database: "analytics"})
	want := `host="db.example.com" port="3306" user="o'd \"x\\" database="analytics"`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// TestRegisterViews_DropsOldView registers a DataSource twice on one session.
// The second version has no view, so the rows of the first one must be gone.
func TestRegisterViews_DropsOldView(t *testing.T) {
	ctx := context.Background()
	for name, broken := range map[string]string{
		"file":           `{"type": "csv", "path": "missing.csv"}`,
		"pattern":        `{"type": "parquet", "path": "missing-*.parquet"}`,
		"sample":         `{"type": "csv", "path": "good.csv", "sample": "x"}`,
		"type":           `{"type": ""}`,
		"inline content": `{"type": "inline"}`,
		"inline rows":    `{"type": "inline", "content": [{"region": {"a": "b"}}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "good.csv"), []byte("region\nBerlin\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			session := openTestSession(t, nil)
			register := func(spec string) []Diagnostic {
				t.Helper()
				doc := config.Document{File: filepath.Join(dir, "main.yaml"), Kind: "DataSource", Name: "@acme/raw", Raw: []byte(`{"spec": ` + spec + `}`)}
				diags, err := RegisterViews(ctx, session, []config.Document{doc}, &ViewsOptions{TempDir: dir})
				if err != nil {
					t.Fatal(err)
				}
				return diags
			}
			if diags := register(`{"type": "csv", "path": "good.csv"}`); len(diags) != 0 {
				t.Fatal(diags)
			}
			if diags := register(broken); len(diags) != 1 || diags[0].Datasource != "@acme/raw" {
				t.Errorf("diagnostics = %v, want one", diags)
			}
			if rows, err := QueryView(ctx, session.DB(), session, "@acme/raw", 0); err == nil {
				t.Errorf("the old view answers with %s", rows)
			}
		})
	}
}

// TestRegisterViews_UnreachableDatabase has one error for a database that does
// not answer: the reason, not the view that is missing because of it.
func TestRegisterViews_UnreachableDatabase(t *testing.T) {
	ctx := t.Context()
	session := openTestSession(t, nil)
	if err := session.InstallAndLoadExtensions(ctx, []string{"postgres"}); err != nil {
		t.Skip("postgres extension unavailable:", err)
	}
	if _, err := session.DB().ExecContext(ctx, `CREATE VIEW raw AS SELECT 'old' AS region`); err != nil {
		t.Fatal(err)
	}
	doc := config.Document{File: "main.yaml", Kind: "DataSource", Name: "raw", Raw: []byte(
		`{"spec": {"type": "postgres_query", "query": "SELECT 1", "connection": {"host": "127.0.0.1", "port": 1, "database": "app", "user": "report"}}}`)}
	diags, err := RegisterViews(ctx, session, []config.Document{doc}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Error(), "127.0.0.1") {
		t.Errorf("diagnostics = %v, want one with the reason", diags)
	}
	if rows, err := QueryView(ctx, session.DB(), session, "raw", 0); err == nil {
		t.Errorf("the old view answers with %s", rows)
	}
}

// TestUnregister registers a ConnectionSecret and a DataSource for each run on
// one session. Between the runs both are gone, a secret from somewhere else is
// not. A page registers more than once in a run, that is no error.
func TestUnregister(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "good.csv"), []byte("region\nBerlin\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "main.yaml")
	docs := []config.Document{
		{File: file, Kind: "ConnectionSecret", Name: "@acme/Api", Raw: []byte(`{"spec": {"type": "http", "http": {"bearerToken": "x"}}}`)},
		{File: file, Kind: "DataSource", Name: "@acme/raw", Raw: []byte(`{"spec": {"type": "csv", "path": "good.csv"}}`)},
	}
	session := openTestSession(t, nil)
	if err := session.InstallAndLoadExtensions(ctx, []string{"httpfs"}); err != nil {
		t.Skip("httpfs extension unavailable:", err)
	}
	if _, err := session.DB().ExecContext(ctx, "CREATE SECRET other (TYPE http, BEARER_TOKEN 'y')"); err != nil {
		t.Fatal(err)
	}
	for run := range 2 {
		for range 2 {
			if diags, err := RegisterViews(ctx, session, docs, nil); err != nil || len(diags) != 0 {
				t.Errorf("run %d: diagnostics = %v, error = %v", run+1, diags, err)
			}
		}
		if err := Unregister(ctx, session, docs); err != nil {
			t.Fatal(err)
		}
		if rows, err := QueryView(ctx, session.DB(), session, "@acme/raw", 0); err == nil {
			t.Errorf("run %d: the old view answers with %s", run+1, rows)
		}
		var secrets string
		if err := session.DB().QueryRowContext(ctx, "SELECT string_agg(name) FROM duckdb_secrets()").Scan(&secrets); err != nil || secrets != "other" {
			t.Errorf("run %d: secrets = %s, error = %v, want other", run+1, secrets, err)
		}
	}
}

// TestAttachDatabase attaches databases under one name, as requests with other
// values of a connection do.
func TestAttachDatabase(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	session := openTestSession(t, nil)
	attach := func(city string) error {
		attachSQL := "ATTACH '" + filepath.ToSlash(filepath.Join(dir, city)) + `.db' AS "_pg_raw" (READ_ONLY)`
		return attachDatabase(ctx, session, "raw", "_pg_raw", attachSQL, attachSQL)
	}
	for _, city := range []string{"Berlin", "Boston"} {
		for _, stmt := range []string{"ATTACH '" + filepath.ToSlash(filepath.Join(dir, city)) + ".db' AS new", "CREATE TABLE new.t AS SELECT '" + city + "' AS city", "DETACH new"} {
			if _, err := session.DB().ExecContext(ctx, stmt); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, city := range []string{"Berlin", "Berlin", "Boston", "missing", "Boston", "missing", "Berlin"} {
		err := attach(city)
		if (err == nil) != (city != "missing") {
			t.Errorf("attach %s: error = %v", city, err)
		}
		var got string
		if err := session.DB().QueryRowContext(ctx, `SELECT city FROM "_pg_raw".t`).Scan(&got); err != nil {
			got = "missing"
		}
		if got != city {
			t.Errorf("attached %s, got the rows of %s", city, got)
		}
	}
}

// TestRegisterViews_AttachesForTheSecret has a database that is attached with
// the ConnectionSecret "Pw". Only the same secret uses it again. DuckDB does not
// look at the case of its name.
func TestRegisterViews_AttachesForTheSecret(t *testing.T) {
	t.Setenv("SAME_PASSWORD", "one")
	secret := func(name, auth string) config.Document {
		return config.Document{File: "main.yaml", Kind: "ConnectionSecret", Name: name, Raw: []byte(`{"spec": {"type": "postgres", "postgres": ` + auth + `}}`)}
	}
	first := secret("Pw", `{"password": "one"}`)
	source := config.Document{File: "main.yaml", Kind: "DataSource", Name: "raw", Raw: []byte(
		`{"spec": {"type": "postgres_query", "query": "SELECT 1", "connection": {"host": "127.0.0.1", "port": 1, "database": "app", "user": "report", "secret": "pw"}}}`)}
	spec, err := parseSpec(source.Raw)
	if err != nil {
		t.Fatal(err)
	}
	spec.Name = "raw"
	name, attachSQL := buildAttachSQL(spec)
	key := attachKey(attachSQL, "pw", []config.Document{first})
	if strings.Contains(key, "one") {
		t.Errorf("the key has the password: %s", key)
	}

	for _, tt := range []struct {
		name    string
		secrets []config.Document
		again   bool
	}{
		{"same", []config.Document{first}, false},
		{"one more", []config.Document{first, secret("other", `{"password": "two"}`)}, false},
		{"same password from the environment", []config.Document{secret("Pw", `{"passwordFromEnv": "SAME_PASSWORD"}`)}, false},
		{"other password", []config.Document{secret("Pw", `{"password": "two"}`)}, true},
		{"none", nil, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs []duckdb.QueryExecMeta
			session := openTestSession(t, &logs)
			if err := session.InstallAndLoadExtensions(t.Context(), []string{"postgres"}); err != nil {
				t.Skip("postgres extension unavailable:", err)
			}
			session.MarkDBAttached(name, key)
			if _, err := RegisterViews(t.Context(), session, append(tt.secrets, source), nil); err != nil {
				t.Fatal(err)
			}
			again := false
			for _, log := range logs {
				again = again || log.QueryType == "attach"
				if strings.Contains(log.Query+log.Error, "two") {
					t.Errorf("the log has the password: %+v", log)
				}
			}
			if again != tt.again {
				t.Errorf("attached again = %v, want %v", again, tt.again)
			}
		})
	}
}
