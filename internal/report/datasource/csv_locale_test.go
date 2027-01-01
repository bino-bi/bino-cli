package datasource

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

// TestCSVLocale reads German files with locale: de, alone and with the other
// options of the reader.
func TestCSVLocale(t *testing.T) {
	const (
		german = "Filiale;Umsatz;Datum\nKiel;1.234,56;31.12.2025\nBonn;-7,5;01.02.2025\n"
		want   = `[{"Datum":"2025-12-31","Filiale":"Kiel","Umsatz":1234.56},{"Datum":"2025-02-01","Filiale":"Bonn","Umsatz":-7.5}]`
		types  = `, "columns": {"Umsatz": "DECIMAL(10,2)", "Datum": "DATE"}`
	)
	tests := []struct {
		name, csv, spec, want string
	}{
		{"alone", german, ``, want},
		{"types", german, types, want},
		{"rows to skip", "Bericht, 2025\n" + german, `, "skipRows": 1`, want},
		{"names and types, no header row", "Kiel;1.234,56;31.12.2025\nBonn;-7,5;01.02.2025\n",
			`, "header": false, "columnNames": ["Filiale", "Umsatz", "Datum"]` + types, want},
		{"new names for the header row", "a;b;c\nKiel;1.234,56;31.12.2025\nBonn;-7,5;01.02.2025\n",
			`, "header": true, "columnNames": ["Filiale", "Umsatz", "Datum"]` + types, want},
		{"empty value", "Filiale;Umsatz;Datum\nKiel;;31.12.2025\nBonn;0;\n", types,
			`[{"Datum":"2025-12-31","Filiale":"Kiel","Umsatz":null},{"Datum":null,"Filiale":"Bonn","Umsatz":0}]`},
		{"own delimiter", strings.ReplaceAll(german, ";", "|"), `, "delimiter": "|"`, want},
		{"own delimiter, comma", "Filiale,Umsatz,Datum\nKiel,\"1.234,56\",31.12.2025\nBonn,\"-7,5\",01.02.2025\n", `, "delimiter": ","`, want},
		{"own dateFormat", strings.NewReplacer("31.12.2025", "12/31/2025", "01.02.2025", "02/01/2025").Replace(german), `, "dateFormat": "%m/%d/%Y"` + types, want},
		{"own thousands", strings.ReplaceAll(german, "1.234", "1'234"), `, "thousands": "'"`, want},
		// DuckDB refuses one character for both separators, so the value of the
		// locale gives way to the one in the manifest.
		{"own decimalSeparator, the thousands of the locale", "Filiale;Umsatz;Datum\nKiel;1234.56;31.12.2025\nBonn;-7.5;01.02.2025\n", `, "decimalSeparator": "."`, want},
		{"own thousands, the decimalSeparator of the locale", "Filiale;Umsatz;Datum\nKiel;1,234.56;31.12.2025\nBonn;-7.5;01.02.2025\n", `, "thousands": ","`, want},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readSource(t, `{"type": "csv", "path": "data.csv", "locale": "de"`+tt.spec+`}`, map[string]string{"data.csv": tt.csv})
			if err != nil || got != tt.want {
				t.Errorf("rows = %s, error = %v\nwant   %s", got, err, tt.want)
			}
		})
	}
}

// TestCSVLocaleGlob reads a folder where the files differ and where no date
// says on its own which number is the day.
func TestCSVLocaleGlob(t *testing.T) {
	files := map[string]string{
		"1.csv": "Filiale;Umsatz;Datum\nKiel;1.234,56;03.02.2025\n",
		"2.csv": "Datum;Notiz;Umsatz;Filiale\n04.02.2025;\"a; b\";7,5;Bonn\n",
	}
	const want = `[{"Datum":"2025-02-03","Filiale":"Kiel","Notiz":null,"Umsatz":1234.56},{"Datum":"2025-02-04","Filiale":"Bonn","Notiz":"a; b","Umsatz":7.5}]`
	got, err := readSource(t, `{"type": "csv", "path": "*.csv", "locale": "de", "columns": {"Umsatz": "DOUBLE", "Datum": "DATE"}}`, files)
	if err != nil {
		t.Fatal(err)
	}
	if got = sortRows(t, got); got != want {
		t.Errorf("rows = %s\nwant   %s", got, want)
	}
}

func TestCSVLocaleUnknown(t *testing.T) {
	_, err := readSource(t, `{"type": "csv", "path": "a.csv", "locale": "fr"}`, map[string]string{"a.csv": "a\n1\n"})
	if err == nil || !strings.Contains(err.Error(), `"fr"`) {
		t.Errorf("error = %v, want the locale in it", err)
	}
	// Other types do not use the option, so lint warns and the source is read.
	got, err := readSource(t, `{"type": "excel", "path": "a.xlsx", "locale": "fr"}`, nil)
	if err == nil || strings.Contains(err.Error(), `"fr"`) {
		t.Errorf("rows = %s, error = %v, want only the one of the missing file", got, err)
	}
}

// The file check and the probe of the editor read the file as the build does.
func TestCSVLocaleCheckAndProbe(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.csv"), []byte("Filiale;Umsatz;Datum\nKiel;1.234,56;31.12.2025\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const spec = `{"type": "csv", "path": "a.csv", "locale": "de"}`
	types := func(cols []ProbeColumn) string {
		out := make([]string, len(cols))
		for i, c := range cols {
			out[i] = c.Type
		}
		return strings.Join(out, " ")
	}
	const want = "VARCHAR DOUBLE DATE"

	path, declared, ok := LocalCSV(config.Document{Kind: "DataSource", File: filepath.Join(dir, "ds.yaml"), Raw: json.RawMessage(`{"spec": ` + spec + `}`)})
	if !ok {
		t.Fatal("not a local CSV")
	}
	ctx := context.Background()
	session := openProbeSession(ctx, t)
	rep, err := InspectCSV(ctx, session.DB(), path, declared)
	if err != nil || len(rep.Issues) != 0 || types(rep.Columns) != want {
		t.Errorf("check: %+v, error = %v", rep, err)
	}
	probe, err := Probe(ctx, session, ProbeRequest{SpecJSON: json.RawMessage(spec), BaseDir: dir})
	if err != nil || types(probe.Columns) != want {
		t.Errorf("probe: %+v, error = %v", probe, err)
	}
}
