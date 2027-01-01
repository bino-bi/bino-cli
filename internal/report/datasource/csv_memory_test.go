package datasource

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
)

// TestCSVCheckMemory registers a folder again in the same process. Only the files
// that are the same as before are not read again.
func TestCSVCheckMemory(t *testing.T) {
	const (
		good    = "F;AC1\nA;10\n"
		bad     = "F;AC2\nA;10\n" // the size of good
		spec    = `{"type": "csv", "path": "*.csv", "columns": {"F": "VARCHAR", "AC1": "DOUBLE"}}`
		missing = "columns names a column the file does not have"
	)
	start := time.Now().Add(-time.Hour)
	tests := []struct {
		name    string
		change  func(t *testing.T, dir string, write func(name, body string, age time.Duration))
		wantErr string
	}{
		{"changed file", func(_ *testing.T, _ string, write func(string, string, time.Duration)) {
			write("b.csv", bad, time.Minute)
		}, "b.csv"},
		{"changed file, old time, other size", func(_ *testing.T, _ string, write func(string, string, time.Duration)) {
			write("b.csv", bad+"B;20\n", 0)
		}, "b.csv"},
		{"new file", func(_ *testing.T, _ string, write func(string, string, time.Duration)) {
			write("c.csv", bad, 0)
		}, "c.csv"},
		{"file with another name", func(t *testing.T, dir string, write func(string, string, time.Duration)) {
			write("b.csv", bad, time.Minute)
			if err := os.Rename(filepath.Join(dir, "b.csv"), filepath.Join(dir, "d.csv")); err != nil {
				t.Fatal(err)
			}
		}, "d.csv"},
		{"other file, same name, size and time", func(t *testing.T, dir string, write func(string, string, time.Duration)) {
			write("new", bad, 0)
			if err := os.Rename(filepath.Join(dir, "new"), filepath.Join(dir, "b.csv")); err != nil {
				t.Fatal(err)
			}
		}, "b.csv"},
		{"same size and time", func(_ *testing.T, _ string, write func(string, string, time.Duration)) {
			write("b.csv", bad, 0) // nothing says that it has changed, so the error is the one of the query
		}, "AC1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, body string, age time.Duration) {
				t.Helper()
				path := filepath.Join(dir, name)
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Chtimes(path, start, start.Add(age)); err != nil {
					t.Fatal(err)
				}
			}
			write("a.csv", good, 0)
			write("b.csv", good, 0)
			if _, err := querySource(t.Context(), t, dir, spec); err != nil {
				t.Fatal(err)
			}
			tt.change(t, dir, write)
			for range 2 { // an error is not kept as good
				_, err := querySource(t.Context(), t, dir, spec)
				if err == nil || !strings.Contains(err.Error(), missing) || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %v, want %q and the file %s", err, missing, tt.wantErr)
				}
			}
			for _, name := range []string{"b.csv", "c.csv", "d.csv"} {
				write(name, good, 2*time.Minute)
			}
			if _, err := querySource(t.Context(), t, dir, spec); err != nil {
				t.Errorf("error = %v after the files are right again", err)
			}
			// The same files with another declared column.
			if _, err := querySource(t.Context(), t, dir, strings.Replace(spec, "AC1", "PP1", 1)); err == nil || !strings.Contains(err.Error(), "a.csv") {
				t.Errorf("error = %v, want one for the column PP1", err)
			}
		})
	}
}

// TestCSVCheckParallel reads one folder in many sessions at the same time. With
// more than one wrong file the error is always for the first one.
func TestCSVCheckParallel(t *testing.T) {
	dir := t.TempDir()
	for i := range 40 {
		body := "F;AC1\nA;10\n"
		if i == 23 || i == 24 || i == 30 {
			body = "F;AC2\nA;10\n"
		}
		name := filepath.Join(dir, string(rune('a'+i/10))+string(rune('0'+i%10))+".csv")
		if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			_, err := querySource(t.Context(), t, dir, `{"type": "csv", "path": ".", "columns": {"F": "VARCHAR", "AC1": "DOUBLE"}}`)
			if err == nil || !strings.Contains(err.Error(), "c3.csv") {
				t.Errorf("error = %v, want the file c3.csv", err)
			}
		})
	}
	wg.Wait()
}

// TestCSVGlobQuotes reads files that DuckDB splits in another way one by one.
func TestCSVGlobQuotes(t *testing.T) {
	lines := func(n int, last string) string { return "F;AC1\n" + strings.Repeat("A;1\n", n) + last }
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"no quotes, then quotes", map[string]string{"a.csv": lines(3, ""), "b.csv": lines(5000, "\"x;y\";2\n")}, `[{"F":"A","n":5003},{"F":"x;y","n":1}]`},
		{"quotes, then an inch sign", map[string]string{"a.csv": lines(3, "\"x;y\";2\n"), "b.csv": lines(5000, "\"5 x;2\n")}, `[{"F":"\"5 x","n":1},{"F":"A","n":5003},{"F":"x;y","n":1}]`},
		{"quotes, then other quotes", map[string]string{"a.csv": lines(3, "\"x;y\";2\n"), "b.csv": lines(5000, "'x;z';2\n")}, `[{"F":"A","n":5003},{"F":"x;y","n":1},{"F":"x;z","n":1}]`},
		{"other delimiter", map[string]string{"a.csv": lines(3, ""), "b.csv": strings.ReplaceAll(lines(3, ""), ";", ",")}, `[{"F":"A","n":6}]`},
		{"quotes after the first rows", map[string]string{"a.csv": lines(3, "\"x;y\";2\n"), "b.csv": lines(25000, "\"x;y\";2\n")}, `[{"F":"A","n":25003},{"F":"x;y","n":2}]`},
		{"quotes after the first rows, no quotes", map[string]string{"a.csv": lines(3, ""), "b.csv": lines(25000, "\"x\";2\n"), "c.csv": lines(3, "\"x\";2\n")}, `[{"F":"A","n":25006},{"F":"x","n":2}]`},
		{"double quotes after the first rows", map[string]string{"a.csv": lines(3, "\"x;y\";2\n"), "b.csv": lines(25000, "\"x \"\"y\"\"\";2\n")}, `[{"F":"A","n":25003},{"F":"x \"y\"","n":1},{"F":"x;y","n":1}]`},
		{"quotes with a backslash, then without", map[string]string{"a.csv": lines(3, "\"x \\\"y\\\"\";2\n"), "b.csv": lines(3, "\"x \"\"y\"\"\";2\n")}, `[{"F":"A","n":6},{"F":"x \"y\"","n":2}]`},
		{"rows above the header of the first file", map[string]string{"a.csv": "Report 2026\nby region\n" + lines(3, ""), "b.csv": lines(3, "")}, `[{"F":"A","n":6}]`},
		{"other line ends", map[string]string{"a.csv": strings.ReplaceAll(lines(3, "\"x;y\";2\n"), "\n", "\r\n"), "b.csv": lines(0, "\"x;y\";2\n")}, `[{"F":"A","n":3},{"F":"x;y","n":2}]`},
		{"quotes, then inch signs", map[string]string{"a.csv": lines(3, "\"x;y\";2\n"), "b.csv": lines(3, "\"5 x;2\n\"6 y;2\n")}, `[{"F":"\"5 x","n":1},{"F":"\"6 y","n":1},{"F":"A","n":6},{"F":"x;y","n":1}]`},
		{"quotes in all files", map[string]string{"a.csv": lines(3, "\"x;y\";2\n"), "b.csv": lines(3, "\"x;y\";2\n")}, `[{"F":"A","n":6},{"F":"x;y","n":2}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := readSource(t, `{"type": "csv", "path": "*.csv", "columns": {"F": "VARCHAR", "AC1": "DOUBLE"}}`, tt.files)
			if err != nil {
				t.Fatal(err)
			}
			if got := countByF(t, rows); got != tt.want {
				t.Errorf("rows = %s\nwant   %s", got, tt.want)
			}
		})
	}
}

// TestCSVGlobSQL checks what makes the reader fast: no union_by_name when the
// files are the same, and the delimiter and the quotes of all files. A view that
// lives long has neither.
func TestCSVGlobSQL(t *testing.T) {
	const (
		plain  = "F;AC1\nA;1\n"
		quoted = "F;AC1\n\"x;y\";1\n"
	)
	tests := []struct {
		name            string
		files           []string
		want            []string
		longLived, glob []string // what is not in both
	}{
		{"no quotes", []string{plain, plain}, []string{"delim = ';'", "quote = ''"}, nil, []string{"union_by_name"}},
		{"all quoted", []string{quoted, quoted}, []string{"delim = ';'", `quote = '"', escape = '"'`}, nil, []string{"union_by_name"}},
		{"first quoted", []string{quoted, plain, quoted, plain}, []string{"delim = ';'", `quote = '"', escape = '"'`}, nil, []string{"union_by_name"}},
		{"second quoted", []string{plain, quoted, plain}, []string{"delim = ';'", `quote = '"', escape = '"'`, "union_by_name"}, []string{"union_by_name"}, nil},
		{"other order", []string{plain, "AC1;F\n1;A\n"}, []string{"delim = ';'", "quote = ''", "union_by_name"}, []string{"union_by_name"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for i, body := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.csv", i)), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			for _, longLived := range []bool{false, true} {
				spec := sourceSpec{Type: sourceTypeCSV, BaseDir: dir, Path: "*.csv", Columns: map[string]string{"F": "VARCHAR", "AC1": "DOUBLE"}, longLived: longLived}
				got, err := buildViewSourceSQL(t.Context(), openTestSession(t, nil).DB(), spec)
				if err != nil {
					t.Fatal(err)
				}
				want, notWant := tt.want, tt.glob
				if longLived {
					want, notWant = tt.longLived, append([]string{"delim =", "quote =", "escape ="}, tt.glob...)
				}
				for _, s := range want {
					if !strings.Contains(got, s) {
						t.Errorf("longLived %t: SQL = %s, want %s in it", longLived, got, s)
					}
				}
				for _, s := range notWant {
					if strings.Contains(got, s) {
						t.Errorf("longLived %t: SQL = %s, want no %s in it", longLived, got, s)
					}
				}
			}
		})
	}
}

// TestCSVLongLivedView changes the files of a view that stays registered.
func TestCSVLongLivedView(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.csv", "F;AC1\nA;1\n")
	write("b.csv", "F;AC1\nB;2\n")
	session := openTestSession(t, nil)
	docs := []config.Document{{
		File: filepath.Join(dir, "main.yaml"), Kind: "DataSource", Name: "src",
		Raw: json.RawMessage(`{"spec": {"type": "csv", "path": "*.csv", "columns": {"F": "VARCHAR", "AC1": "DOUBLE"}}}`),
	}}
	if diags, err := RegisterViews(t.Context(), session, docs, &ViewsOptions{LongLived: true}); err != nil || len(diags) > 0 {
		t.Fatal(err, diags)
	}
	steps := []struct{ name, file, body, want string }{
		{"no change", "b.csv", "F;AC1\nB;2\n", `[{"AC1":1,"F":"A"},{"AC1":2,"F":"B"}]`},
		{"new file with quotes", "c.csv", "F;AC1\n\"x;y\";3\n", `[{"AC1":1,"F":"A"},{"AC1":2,"F":"B"},{"AC1":3,"F":"x;y"}]`},
		{"quotes in the first file", "a.csv", "F;AC1\n\"A\";1\n", `[{"AC1":1,"F":"A"},{"AC1":2,"F":"B"},{"AC1":3,"F":"x;y"}]`},
		{"other delimiter", "b.csv", "F,AC1\nB,2\n", `[{"AC1":1,"F":"A"},{"AC1":2,"F":"B"},{"AC1":3,"F":"x;y"}]`},
		{"changed value", "c.csv", "F;AC1\n\"x;y\";9\n", `[{"AC1":1,"F":"A"},{"AC1":2,"F":"B"},{"AC1":9,"F":"x;y"}]`},
		// Only a view that is made again has the type of AC1 here.
		{"other order", "c.csv", "AC1;F\n3;C\n", `[{"AC1":"1","F":"A"},{"AC1":"2","F":"B"},{"AC1":"3","F":"C"}]`},
	}
	for _, step := range steps {
		write(step.file, step.body)
		rows, err := QueryView(t.Context(), session.DB(), nil, "src", 0)
		if err != nil || string(rows) != step.want {
			t.Errorf("%s: rows = %s, error = %v\nwant   %s", step.name, rows, err, step.want)
		}
	}
}

// countByF returns how many rows have each value of F.
func countByF(t *testing.T, rows string) string {
	t.Helper()
	var all []struct{ F string }
	if err := json.Unmarshal([]byte(rows), &all); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, row := range all {
		counts[row.F]++
	}
	out := make([]string, 0, len(counts))
	for _, f := range slices.Sorted(maps.Keys(counts)) {
		out = append(out, fmt.Sprintf(`{"F":%q,"n":%d}`, f, counts[f]))
	}
	return "[" + strings.Join(out, ",") + "]"
}
