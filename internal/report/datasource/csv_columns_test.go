package datasource

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
