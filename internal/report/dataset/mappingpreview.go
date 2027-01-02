package dataset

import (
	"context"
	"encoding/json"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/pkg/duckdb"
)

// PreviewMapping returns rows of a DataSet with this where and mapping over the
// source of req, before either is written. It runs the SQL and the checks of the
// build, so req has no SQL.
func PreviewMapping(ctx context.Context, session *duckdb.Session, req datasource.PreviewRequest, where, mapping map[string]any) (*datasource.PreviewResult, error) {
	raw, err := json.Marshal(map[string]any{"spec": map[string]any{"source": req.SourceName, "where": where, "mapping": mapping}})
	if err != nil {
		return nil, err
	}
	c, err := Compile(config.Document{Kind: "DataSet", Raw: raw})
	if err != nil {
		return nil, err
	}
	var notes []mappingNote
	req.SQL = c.Query
	req.Check = func(ctx context.Context) (err error) {
		notes, err = checkMappingData(ctx, session, c.mapping)
		return err
	}
	res, err := datasource.PreviewDataSet(ctx, session, req)
	if err != nil {
		return nil, err
	}
	res.Warnings = noteTexts(notes)
	return res, nil
}
