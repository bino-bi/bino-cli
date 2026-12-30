package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"

	"bino.bi/bino/internal/report/serve"
)

// serveFixedParams returns the fixed params in the data of the page.
func serveFixedParams(t *testing.T, url, header string) map[string][]string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	if header != "" {
		req.Header.Set(serve.FixedParamsHeader, header)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	page, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	m := serveConfigRe.FindSubmatch(page)
	if m == nil {
		t.Fatalf("GET %s: no config in\n%s", url, page)
	}
	var data struct {
		FixedParams map[string][]string
	}
	if err := json.Unmarshal(append(m[1], '}'), &data); err != nil {
		t.Fatal(err)
	}
	return data.FixedParams
}

// The names come from the header of each request. A page from the cache does not
// have those of the request that it was made for.
func TestServeServer_FixedParams(t *testing.T) {
	srv, _ := startServeProject(t, writeServeLinksProject(t))
	for _, tt := range []struct {
		path, header string
		want         map[string][]string
	}{
		{"/regions", "REGION", map[string][]string{"REGION": {"EU"}}},
		{"/regions", "", nil},
		{"/regions?REGION=US", " REGION ,TENANT", map[string][]string{"REGION": {"US"}}},
		{"/reports/q1", "NEEDED", map[string][]string{"NEEDED": {}}}, // the form
		{"/", "REGION", nil}, // another route has it
		{"/unknown/page", "REGION", nil},
	} {
		if got := serveFixedParams(t, srv.URL()+tt.path, tt.header); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s with %q: fixed params = %v, want %v", tt.path, tt.header, got, tt.want)
		}
	}
}
