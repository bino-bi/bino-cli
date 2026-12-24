package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"bino.bi/bino/internal/httpserver"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/report/dataset"
)

func TestDataValidationFlagDefault(t *testing.T) {
	want := newBuildCommand().Flags().Lookup("data-validation").DefValue
	if got := newServeCommand().Flags().Lookup("data-validation").DefValue; got != want || got != "warn" {
		t.Errorf("serve --data-validation default = %q, build has %q, want warn", got, want)
	}
}

// The mode counts on both kinds of routes. "x" is no value for operation.
func TestServeRoutes_DataValidation(t *testing.T) {
	workdir := writeServeValueProject(t, "[]", "main",
		serveValueTable("  query: SELECT 'EU' AS category, 'x' AS operation, 5 AS ac1"))
	for _, tc := range []struct {
		mode              dataset.DataValidationMode
		wantErr, wantLogs bool
	}{
		{mode: dataset.DataValidationOff},
		{mode: dataset.DataValidationWarn, wantLogs: true},
		{mode: dataset.DataValidationFail, wantErr: true, wantLogs: true},
	} {
		var log bytes.Buffer
		srv := newServeTestServer(t, workdir, func(cfg *serveRouteConfig) {
			cfg.DataValidation = tc.mode
			cfg.Logger = logx.NewJSON(&log, &log, false)
		})
		for _, path := range serveValueRoutes {
			log.Reset()
			_, _, err := srv.routes[path](httpserver.WithRequestInfo(context.Background(), httpserver.RequestInfo{Path: path}))
			if (err != nil) != tc.wantErr {
				t.Errorf("%s route %s: err = %v, want an error: %v", tc.mode, path, err, tc.wantErr)
			}
			if got := strings.Contains(log.String(), "data validation"); got != tc.wantLogs {
				t.Errorf("%s route %s: log names the data validation = %v, want %v:\n%s", tc.mode, path, got, tc.wantLogs, log.String())
			}
		}
	}
}
