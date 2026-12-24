package cli

import (
	"net/http"
	"strings"
	"testing"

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
		srv, log := startServeProject(t, workdir, func(cfg *serveRouteConfig) { cfg.DataValidation = tc.mode })
		for _, path := range serveValueRoutes {
			log.take()
			status := serveGet(t, srv, path).status
			if (status != http.StatusOK) != tc.wantErr {
				t.Errorf("%s route %s: status = %d, want an error: %v", tc.mode, path, status, tc.wantErr)
			}
			logged := strings.Join(log.take(), "\n")
			if got := strings.Contains(logged, "data validation"); got != tc.wantLogs {
				t.Errorf("%s route %s: log names the data validation = %v, want %v:\n%s", tc.mode, path, got, tc.wantLogs, logged)
			}
		}
	}
}
