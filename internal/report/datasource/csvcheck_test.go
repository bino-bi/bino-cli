package datasource

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"bino.bi/bino/internal/report/config"
)

func inspect(t *testing.T, body string, declared CSVOptions) CSVReport {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data.csv")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	session := openProbeSession(ctx, t)
	rep, err := InspectCSV(ctx, session.DB(), path, declared)
	if err != nil {
		t.Fatalf("InspectCSV: %v", err)
	}
	return rep
}

func issueOptions(rep CSVReport) []string {
	out := make([]string, 0, len(rep.Issues))
	for _, i := range rep.Issues {
		out = append(out, i.Option+": "+i.Message)
	}
	return out
}

func TestInspectCSVClean(t *testing.T) {
	rep := inspect(t, "id,name,amount,date\n1,Ada,42.5,2024-01-03\n2,Nik,37.0,2024-02-03\n", CSVOptions{Delimiter: ",", DateFormat: "%Y-%m-%d"})
	if len(rep.Issues) != 0 {
		t.Errorf("clean file has issues: %v", issueOptions(rep))
	}
	if rep.Delimiter != "," || !rep.HasHeader || rep.DateFormat != "%Y-%m-%d" || len(rep.Columns) != 4 {
		t.Errorf("unexpected report %+v", rep)
	}
}

func TestInspectCSVNoHeader(t *testing.T) {
	rep := inspect(t, "1,Ada,42.5\n2,Nik,37.0\n3,Bo,1.5\n", CSVOptions{})
	if len(rep.Issues) != 1 || rep.Issues[0].Option != "header" || !strings.Contains(rep.Issues[0].Message, "no header row") {
		t.Fatalf("issues = %v", issueOptions(rep))
	}
	// A declared header: false with columnNames is intended.
	f := false
	rep = inspect(t, "1,Ada,42.5\n2,Nik,37.0\n", CSVOptions{Header: &f, ColumnNames: []string{"id", "name", "amount"}})
	if len(rep.Issues) != 0 {
		t.Errorf("columnNames without a header row is fine, got %v", issueOptions(rep))
	}
}

func TestInspectCSVColumnTypes(t *testing.T) {
	no := false
	tests := []struct {
		name     string
		body     string
		declared CSVOptions
		want     string // "" means no issue
	}{
		{"types in another order than the file", "name,id\nAda,1\nNik,2\n", CSVOptions{Columns: map[string]string{"id": "BIGINT", "name": "VARCHAR"}}, ""},
		{"name that the file does not have", "name,id\nAda,1\nNik,2\n", CSVOptions{Columns: map[string]string{"amount": "DOUBLE"}}, "amount"},
		{"types without names or header", "Ada,1\nNik,2\n", CSVOptions{Header: &no, Columns: map[string]string{"id": "BIGINT"}}, "columnNames"},
		{"names and types without header", "Ada,x\nNik,y\n", CSVOptions{ColumnNames: []string{"name", "code"}, Columns: map[string]string{"code": "VARCHAR"}}, "header: false"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(issueOptions(inspect(t, tt.body, tt.declared)), "\n")
			if tt.want == "" && got != "" {
				t.Errorf("issues = %s, want none", got)
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("issues = %q, want %q in it", got, tt.want)
			}
		})
	}
}

func TestInspectCSVHeaderReadAsData(t *testing.T) {
	f := false
	rep := inspect(t, "id,amount\n1,42.5\n2,37.0\n", CSVOptions{Header: &f})
	if len(rep.Issues) != 1 || rep.Issues[0].Option != "header" || !strings.Contains(rep.Issues[0].Message, "read as data") {
		t.Fatalf("issues = %v", issueOptions(rep))
	}
}

func TestInspectCSVHeaderValueInData(t *testing.T) {
	tr := true
	rep := inspect(t, "EU,North\nEU,South\nUS,East\n", CSVOptions{Header: &tr})
	if len(rep.Issues) != 1 || !strings.Contains(rep.Issues[0].Message, `"EU"`) {
		t.Fatalf("issues = %v", issueOptions(rep))
	}
}

func TestInspectCSVDelimiter(t *testing.T) {
	rep := inspect(t, "id;name;amount\n1;Ada;42\n2;Nik;37\n", CSVOptions{Delimiter: ","})
	if len(rep.Issues) != 1 || rep.Issues[0].Option != "delimiter" || !strings.Contains(rep.Issues[0].Message, `";"`) {
		t.Fatalf("issues = %v", issueOptions(rep))
	}
}

// The rows have a comma in the text, so DuckDB takes it for the delimiter.
func TestInspectCSVDelimiterFromColumns(t *testing.T) {
	body := "Adresse;Tag\nHauptstr. 1, 10115 Berlin, Deutschland;31.01.2026\nNebenstr. 2, 20095 Hamburg, Deutschland;28.02.2026\n"
	columns := map[string]string{"Adresse": "VARCHAR", "Tag": "DATE"}
	for _, delimiter := range []string{"", ";"} {
		rep := inspect(t, body, CSVOptions{Delimiter: delimiter, Columns: columns, DateFormat: "%d.%m.%Y"})
		if len(rep.Issues) != 0 || rep.Delimiter != ";" || len(rep.Columns) != 2 {
			t.Errorf("delimiter %q: issues = %v, report %+v", delimiter, issueOptions(rep), rep)
		}
	}
	rep := inspect(t, body, CSVOptions{Delimiter: "|", Columns: columns})
	if got := issueOptions(rep); len(got) != 1 || !strings.HasPrefix(got[0], "delimiter:") {
		t.Errorf("wrong delimiter: issues = %v", got)
	}
	rep = inspect(t, body, CSVOptions{Columns: map[string]string{"Umsatz": "DOUBLE"}})
	if got := issueOptions(rep); len(got) != 1 || !strings.Contains(got[0], "set delimiter") {
		t.Errorf("unknown name: issues = %v", got)
	}
}

func TestInspectCSVDateFormat(t *testing.T) {
	rep := inspect(t, "id,date\n1,2024-01-03\n2,2024-02-03\n", CSVOptions{DateFormat: "%d.%m.%Y"})
	if len(rep.Issues) != 1 || rep.Issues[0].Option != "dateFormat" || !strings.Contains(rep.Issues[0].Message, "2024-01-03") {
		t.Fatalf("issues = %v", issueOptions(rep))
	}
}

func TestLocalCSV(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.csv"), []byte("x\n1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	doc := config.Document{Kind: "DataSource", File: filepath.Join(dir, "ds.yaml"),
		Raw: json.RawMessage(`{"spec":{"type":"csv","path":"a.csv","delimiter":";","dateFormat":"%d.%m.%Y"}}`)}
	path, opts, ok := LocalCSV(doc)
	if !ok || path != filepath.Join(dir, "a.csv") || opts.Delimiter != ";" || opts.DateFormat != "%d.%m.%Y" {
		t.Errorf("LocalCSV = %q %+v %v", path, opts, ok)
	}
	doc.Raw = json.RawMessage(`{"spec":{"type":"csv","path":"missing.csv"}}`)
	if _, _, ok := LocalCSV(doc); ok {
		t.Error("a missing file is not a local CSV")
	}
}

func TestInspectCSVSkipRows(t *testing.T) {
	body := "exported by tool x\nexported on 2024-01-01\nid;date\n1;2024-01-03\n2;2024-02-03\n"
	rep := inspect(t, body, CSVOptions{Delimiter: ";", SkipRows: 2})
	if len(rep.Issues) != 0 || rep.Delimiter != ";" || !rep.HasHeader {
		t.Errorf("skipRows must apply to the sniffer, got %+v %v", rep, issueOptions(rep))
	}
}

// The check and the probe show a column as the build reads it, with the name in
// columns.
func TestCSVColumnsCaseInCheckAndProbe(t *testing.T) {
	const body = "F;AC1\nA;10\n"
	columns := map[string]string{"ac1": "DOUBLE"}
	want := []ProbeColumn{{Name: "F", Type: "VARCHAR"}, {Name: "ac1", Type: "DOUBLE"}}
	rep := inspect(t, body, CSVOptions{Columns: columns})
	if len(rep.Issues) != 0 || !reflect.DeepEqual(rep.Columns, want) {
		t.Errorf("check: columns = %v, issues = %v, want %v", rep.Columns, issueOptions(rep), want)
	}
	rep = inspect(t, "AC1;ac1\n1;2\n", CSVOptions{Columns: columns})
	if len(rep.Issues) != 1 || !strings.Contains(rep.Issues[0].Message, "ac1_1") {
		t.Errorf("check: issues = %v, want the two columns", issueOptions(rep))
	}

	ctx := context.Background()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "data.csv"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Probe(ctx, openProbeSession(ctx, t), ProbeRequest{
		SpecJSON: json.RawMessage(`{"type": "csv", "path": "data.csv", "columns": {"ac1": "DOUBLE"}}`), BaseDir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Columns, want) {
		t.Errorf("probe: columns = %v, want %v", res.Columns, want)
	}
}
