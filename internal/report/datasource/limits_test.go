package datasource

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/runtimecfg"
)

// Only a caller that asks for it, bino serve, gets the limits of a DataSet
// query on the sources it reads. build and preview read every row.
func TestCollectQueryLimits(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "five.csv"), []byte("n\n1\n2\n3\n4\n5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := func(name, spec string) config.Document {
		return config.Document{
			File: filepath.Join(dir, "sources.yaml"),
			Kind: "DataSource",
			Name: name,
			Raw:  json.RawMessage(`{"kind":"DataSource","metadata":{"name":"` + name + `"},"spec":` + spec + `}`),
		}
	}
	docs := []config.Document{
		doc("five", `{"type":"csv","path":"five.csv"}`),
		doc("one", `{"type":"inline","content":[{"n":1}]}`),
	}

	for _, tc := range []struct {
		name    string
		opts    *CollectOptions
		maxRows int
		wantErr bool
	}{
		{name: "no options", maxRows: 4},
		{name: "without limits", opts: &CollectOptions{}, maxRows: 4},
		{name: "more rows than the limit", opts: &CollectOptions{QueryLimits: true}, maxRows: 4, wantErr: true},
		{name: "as many rows as the limit", opts: &CollectOptions{QueryLimits: true}, maxRows: 5},
		{name: "limit 0 means unlimited", opts: &CollectOptions{QueryLimits: true}, maxRows: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer runtimecfg.SetForTests(runtimecfg.Config{MaxQueryRows: tc.maxRows})()
			results, diags, err := Collect(context.Background(), docs, tc.opts)
			if err != nil {
				t.Fatalf("Collect: %v", err)
			}
			rows := map[string]int{}
			for _, r := range results {
				var data []map[string]any
				if err := json.Unmarshal(r.Data, &data); err != nil {
					t.Fatalf("decode %s: %v", r.Name, err)
				}
				rows[r.Name] = len(data)
			}
			if rows["one"] != 1 {
				t.Errorf("source one has %d rows, want 1", rows["one"])
			}
			if !tc.wantErr {
				if len(diags) > 0 || rows["five"] != 5 {
					t.Errorf("source five has %d rows and diagnostics %v, want 5 rows", rows["five"], diags)
				}
				return
			}
			if _, ok := rows["five"]; ok {
				t.Error("source five has rows, want none")
			}
			if len(diags) != 1 || diags[0].Datasource != "five" || !strings.Contains(diags[0].Error(), "more than 4 rows (BNR_MAX_QUERY_ROWS)") {
				t.Errorf("diagnostics = %v, want one for five that names BNR_MAX_QUERY_ROWS", diags)
			}
		})
	}
}

func TestQueryViewDurationLimit(t *testing.T) {
	ctx := context.Background()
	session := openProbeSession(ctx, t)
	if _, err := session.DB().ExecContext(ctx, `CREATE VIEW slow AS SELECT sum(hash(a.range + b.range) % 7)::DOUBLE AS n FROM range(1000000) a, range(1000000) b`); err != nil {
		t.Fatalf("create view: %v", err)
	}
	_, err := queryViewWithin(ctx, session.DB(), session, "slow", runtimecfg.Config{MaxQueryDuration: 50 * time.Millisecond})
	if err == nil || !strings.Contains(err.Error(), "exceeded max query duration 50ms (BNR_MAX_QUERY_DURATION_MS)") {
		t.Errorf("err = %v, want one that names BNR_MAX_QUERY_DURATION_MS", err)
	}
}
