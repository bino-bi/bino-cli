package datasource

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
)

// readSource returns the rows of a DataSource spec as JSON, read the way a build
// reads them. files go next to the manifest.
func readSource(t *testing.T, spec string, files map[string]string) (string, error) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return querySource(ctx, t, dir, spec)
}

func querySource(ctx context.Context, t *testing.T, dir, spec string) (string, error) {
	t.Helper()
	session := openTestSession(t, nil)
	docs := []config.Document{{
		File: filepath.Join(dir, "main.yaml"), Kind: "DataSource", Name: "src",
		Raw: json.RawMessage(fmt.Sprintf(`{"spec": %s}`, spec)),
	}}
	diags, err := RegisterViews(ctx, session, docs, nil)
	if err != nil {
		t.Fatalf("register views: %v", err)
	}
	if len(diags) > 0 {
		return "", diags[0].Err
	}
	rows, err := QueryView(ctx, session.DB(), nil, "src", 0)
	return string(rows), err
}

func TestCSVColumns(t *testing.T) {
	tests := []struct {
		name    string
		csv     string
		spec    string
		want    string
		wantErr []string
	}{
		{
			// The names are in alphabetical order when they reach the reader.
			name: "types go by name, not by position",
			csv:  "Filiale;Plan;Ist\nA;10;20\nB;11;21\n",
			spec: `"columns": {"Filiale": "VARCHAR", "Ist": "DOUBLE", "Plan": "DOUBLE"}`,
			want: `[{"Filiale":"A","Ist":20,"Plan":10},{"Filiale":"B","Ist":21,"Plan":11}]`,
		},
		{
			name: "columns for some of the columns",
			csv:  "code;amount\n007;1\n008;2\n",
			spec: `"columns": {"code": "VARCHAR"}`,
			want: `[{"amount":1,"code":"007"},{"amount":2,"code":"008"}]`,
		},
		{
			name: "a header of numbers",
			csv:  "2024;2025\n1;2\n3;4\n",
			spec: `"columns": {"2024": "INTEGER", "2025": "INTEGER"}`,
			want: `[{"2024":1,"2025":2},{"2024":3,"2025":4}]`,
		},
		{
			name: "no header, names and types",
			csv:  "A;10;20\nB;11;21\n",
			spec: `"header": false, "columnNames": ["Filiale", "Plan", "Ist"], "columns": {"Ist": "DOUBLE", "Plan": "VARCHAR"}`,
			want: `[{"Filiale":"A","Ist":20,"Plan":"10"},{"Filiale":"B","Ist":21,"Plan":"11"}]`,
		},
		{
			name: "new names for a header, types by the new names",
			csv:  "Filiale;Plan;Ist\nA;10;20\n",
			spec: `"header": true, "columnNames": ["store", "pl1", "ac1"], "columns": {"ac1": "VARCHAR"}`,
			want: `[{"ac1":"20","pl1":10,"store":"A"}]`,
		},
		{
			name: "no header, only text",
			csv:  "A;x\nB;y\n",
			spec: `"header": false, "columnNames": ["store", "code"], "columns": {"code": "VARCHAR"}`,
			want: `[{"code":"x","store":"A"},{"code":"y","store":"B"}]`,
		},
		{
			// DuckDB would take the first row for a header and drop it.
			name:    "only text, names and types, header not declared",
			csv:     "A;x\nB;y\n",
			spec:    `"columnNames": ["store", "code"], "columns": {"code": "VARCHAR"}`,
			wantErr: []string{"columnNames with columns needs header", "header: false", "header: true"},
		},
		{
			name:    "unknown column name",
			csv:     "Filiale;Plan;Ist\nA;10;20\n",
			spec:    `"columns": {"Filliale": "VARCHAR"}`,
			wantErr: []string{"columns names a column the file does not have", `"Filliale"`},
		},
		{
			name:    "no header and header not declared",
			csv:     "A;10;20\nB;11;21\n",
			spec:    `"columns": {"Filiale": "VARCHAR", "Ist": "DOUBLE", "Plan": "DOUBLE"}`,
			wantErr: []string{"columns names a column the file does not have", "header: false and columnNames"},
		},
		{
			name:    "no header, types without names",
			csv:     "A;10;20\nB;11;21\n",
			spec:    `"header": false, "columns": {"Filiale": "VARCHAR", "Ist": "DOUBLE", "Plan": "DOUBLE"}`,
			wantErr: []string{"header: false with columns needs columnNames"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readSource(t, `{"type": "csv", "path": "data.csv", `+tt.spec+`}`, map[string]string{"data.csv": tt.csv})
			if len(tt.wantErr) > 0 {
				if err == nil {
					t.Fatalf("rows = %s, want an error", got)
				}
				for _, want := range tt.wantErr {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error = %v, want it to contain %q", err, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("rows = %s\nwant   %s", got, tt.want)
			}
		})
	}
}

// TestCSVDelimiterFromColumns reads files without a declared delimiter where the
// rows fit more than one. The names say which one it is.
func TestCSVDelimiterFromColumns(t *testing.T) {
	const (
		rows       = "Hauptstr. 1, 10115 Berlin, Deutschland;10\nNebenstr. 2, 20095 Hamburg, Deutschland;20\n"
		addresses  = "Adresse;Umsatz\n" + rows
		types      = `"columns": {"Adresse": "VARCHAR", "Umsatz": "DOUBLE"}`
		names      = `"columnNames": ["Adresse", "Umsatz"], `
		want       = `[{"Adresse":"Hauptstr. 1, 10115 Berlin, Deutschland","Umsatz":10},{"Adresse":"Nebenstr. 2, 20095 Hamburg, Deutschland","Umsatz":20}]`
		amounts    = "Plan;Ist\n1,5;2,5\n3,5;4,5\n"
		amountType = `"columns": {"Plan": "DOUBLE", "Ist": "DOUBLE"}, "decimalSeparator": ","`
		wantAmount = `[{"Ist":2.5,"Plan":1.5},{"Ist":4.5,"Plan":3.5}]`
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "data.csv", time.Time{}, strings.NewReader(addresses))
	}))
	defer server.Close()

	tests := []struct {
		name, csv, path, spec string
		want                  string
	}{
		{"text with commas", addresses, "", types, want},
		{"text with commas, tab", strings.ReplaceAll(addresses, ";", "\t"), "", types, want},
		{"text with commas, pipe", strings.ReplaceAll(addresses, ";", "|"), "", types, want},
		{"only the text column declared", addresses, "", `"columns": {"Adresse": "VARCHAR"}`, want},
		{"rows to skip", "Report, 2026, all\nx, y, z\n" + addresses, "", types + `, "skipRows": 2`, want},
		{"glob", addresses, "*.csv", types, want},
		{"URL", "", server.URL + "/data.csv", types, want},
		{"one column", "Adresse\nNebenstr. 2\nHauptstr. 1, 10115 Berlin, Deutschland\n", "", `"columns": {"Adresse": "VARCHAR"}`,
			`[{"Adresse":"Nebenstr. 2"},{"Adresse":"Hauptstr. 1, 10115 Berlin, Deutschland"}]`},
		{"decimal commas", amounts, "", amountType, wantAmount},
		{"decimal commas in quotes", "Plan,Ist\n\"1,5\",\"2,5\"\n\"3,5\",\"4,5\"\n", "", amountType, wantAmount},
		{"no header row", rows, "", names + types + `, "header": false`, want},
		{"new names for the header row", "a;b\n" + rows, "", names + types + `, "header": true`, want},
		{"no header row, decimal comma", "A;1,5\nB;2,5\n", "", `"columnNames": ["store", "ac1"], "columns": {"ac1": "DOUBLE"}, "decimalSeparator": ",", "header": false`,
			`[{"ac1":1.5,"store":"A"},{"ac1":2.5,"store":"B"}]`},
		{"no header row, more columns than names", "A, x;1;;\nB, y;2;;\n", "", names + types + `, "header": false`,
			`[{"Adresse":"A, x","Umsatz":1,"column2":null,"column3":null},{"Adresse":"B, y","Umsatz":2,"column2":null,"column3":null}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if strings.HasPrefix(tt.path, "http") {
				if err := openTestSession(t, nil).InstallAndLoadExtensions(t.Context(), []string{"httpfs"}); err != nil {
					t.Skip("httpfs extension unavailable:", err)
				}
			}
			path := tt.path
			if path == "" {
				path = "data.csv"
			}
			got, err := readSource(t, `{"type": "csv", "path": "`+path+`", `+tt.spec+`}`, map[string]string{"data.csv": tt.csv})
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("rows = %s\nwant   %s", got, tt.want)
			}
		})
	}
}

// TestCSVDelimiterInError checks that the message for an unknown name has the
// delimiter as a reason, and that a file that is not there gives its own error.
func TestCSVDelimiterInError(t *testing.T) {
	files := map[string]string{"data.csv": "Adresse~Umsatz\nHauptstr. 1, 10115 Berlin~10\nNebenstr. 2, 20095 Hamburg~20\n"}
	_, err := readSource(t, `{"type": "csv", "path": "data.csv", "columns": {"Umsatz": "DOUBLE"}}`, files)
	if err == nil || !strings.Contains(err.Error(), "set delimiter") {
		t.Errorf("error = %v, want the delimiter in it", err)
	}
	for _, header := range []string{"true", "false"} {
		_, err = readSource(t, `{"type": "csv", "path": "data.csv", "header": `+header+`, "columnNames": ["a", "b"], "columns": {"b": "DOUBLE"}}`,
			map[string]string{"data.csv": "A~1\nB~2\n"})
		if err == nil || !strings.Contains(err.Error(), "set delimiter") {
			t.Errorf("names and header: %s: error = %v, want the delimiter in it", header, err)
		}
	}
	_, err = readSource(t, `{"type": "csv", "path": "http://127.0.0.1:1/data.csv", "columns": {"Umsatz": "DOUBLE"}}`, nil)
	if err == nil || strings.Contains(err.Error(), "columns names a column") {
		t.Errorf("error = %v, want the one of the connection", err)
	}
}
