package datasource

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
)

const infinityRowsSQL = `SELECT * FROM (VALUES
  (1, 'infinity'::DATE, 'infinity'::TIMESTAMP, 'infinity'::TIMESTAMPTZ),
  (2, '-infinity'::DATE, '-infinity'::TIMESTAMP, '-infinity'::TIMESTAMPTZ),
  (3, '2024-01-15'::DATE, '2024-01-15 08:30:00'::TIMESTAMP, '2024-01-15 08:30:00+00'::TIMESTAMPTZ),
  (4, NULL, NULL, NULL)
) AS t(id, d, ts, tstz) ORDER BY id`

const infinityRowsJSON = `[` +
	`{"d":"infinity","id":1,"ts":"infinity","tstz":"infinity"},` +
	`{"d":"-infinity","id":2,"ts":"-infinity","tstz":"-infinity"},` +
	`{"d":"2024-01-15T00:00:00Z","id":3,"ts":"2024-01-15T08:30:00Z","tstz":"2024-01-15T08:30:00Z"},` +
	`{"d":null,"id":4,"ts":null,"tstz":null}]`

func TestQueryViewInfiniteDatesAndTimestamps(t *testing.T) {
	ctx := context.Background()
	session := openProbeSession(ctx, t)
	if _, err := session.DB().ExecContext(ctx, `CREATE VIEW bounds AS `+infinityRowsSQL); err != nil {
		t.Fatalf("create view: %v", err)
	}
	data, err := QueryView(ctx, session.DB(), nil, "bounds", 0)
	if err != nil {
		t.Fatalf("query view: %v", err)
	}
	if got := string(data); got != infinityRowsJSON {
		t.Errorf("data =\n%s\nwant\n%s", got, infinityRowsJSON)
	}
}

func TestProbeInfiniteDatesAndTimestamps(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	session := openProbeSession(ctx, t)
	copySQL := fmt.Sprintf("COPY (%s) TO '%s' (FORMAT parquet)",
		infinityRowsSQL, escapeSQLString(filepath.Join(dir, "bounds.parquet")))
	if _, err := session.DB().ExecContext(ctx, copySQL); err != nil {
		t.Fatalf("write parquet: %v", err)
	}
	res, err := Probe(ctx, session, ProbeRequest{
		SpecJSON: json.RawMessage(`{"type":"parquet","path":"bounds.parquet"}`),
		BaseDir:  dir,
	})
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	got, err := json.Marshal(res.SampleRows)
	if err != nil {
		t.Fatalf("marshal sample rows: %v", err)
	}
	if string(got) != infinityRowsJSON {
		t.Errorf("sample rows =\n%s\nwant\n%s", got, infinityRowsJSON)
	}
}
