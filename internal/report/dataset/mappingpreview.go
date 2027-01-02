package dataset

import (
	"context"
	"encoding/json"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// PreviewMapping returns rows of a DataSet with this where and mapping over the
// source of req, before either is written. It runs the SQL and the checks of the
// build, so req has no SQL.
func PreviewMapping(ctx context.Context, session *duckdb.Session, req datasource.PreviewRequest, where, mapping map[string]any) (*datasource.PreviewResult, error) {
	c, err := compileDraft(req.SourceName, where, mapping)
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

// CheckDraftMapping checks a mapping that is not written yet on a source that has
// its view on the session, and returns the warnings.
func CheckDraftMapping(ctx context.Context, session *duckdb.Session, source string, where, mapping map[string]any) ([]string, error) {
	c, err := compileDraft(source, where, mapping)
	if err != nil {
		return nil, err
	}
	return CheckMapping(ctx, session, c)
}

func compileDraft(source string, where, mapping map[string]any) (Compiled, error) {
	if len(mapping) == 0 {
		return Compiled{}, reportspec.MappingError{Path: "mapping", Message: "mapping has no entry. Write for example category: Region"}
	}
	raw, err := json.Marshal(map[string]any{"spec": map[string]any{"source": source, "where": where, "mapping": mapping}})
	if err != nil {
		return Compiled{}, err
	}
	return Compile(config.Document{Kind: "DataSet", Raw: raw})
}
