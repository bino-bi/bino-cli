package config

import "testing"

func TestSetBasePath(t *testing.T) {
	routes := map[string]LiveRouteSpec{"/": {}, "/dashboard": {}, "/sales/eu": {}, "/sales/us": {}}
	for _, tt := range []struct {
		basePath, want, err string
	}{
		{basePath: "", want: ""},
		{basePath: "/", want: ""},
		{basePath: "/dash", want: "/dash"},
		{basePath: "/dash/", want: "/dash"},
		{basePath: "/apps/dash-1_a.b~c", want: "/apps/dash-1_a.b~c"},
		{basePath: "/dash/healthz", want: "/dash/healthz"},
		{basePath: "/sales/e", want: "/sales/e"},
		{basePath: "/.dash", want: "/.dash"},

		{basePath: "dash", err: "must be a path like /dash"},
		{basePath: "https://example.com/dash", err: "must be a path like /dash"},
		{basePath: "//", err: "must be a path like /dash"},
		{basePath: "//dash", err: "must be a path like /dash"},
		{basePath: "/dash//", err: "must be a path like /dash"},
		{basePath: "/apps//dash", err: "must be a path like /dash"},
		{basePath: "/apps/../dash", err: "must be a path like /dash"},
		{basePath: "/apps/..", err: "must be a path like /dash"},
		{basePath: "/./dash", err: "must be a path like /dash"},
		{basePath: "/dash?x=1", err: "must be a path like /dash"},
		{basePath: "/dash#top", err: "must be a path like /dash"},
		{basePath: "/my dash", err: "must be a path like /dash"},
		{basePath: " /dash", err: "must be a path like /dash"},
		{basePath: "/dash\n", err: "must be a path like /dash"},
		{basePath: `/"dash"`, err: "must be a path like /dash"},
		{basePath: "/'dash'", err: "must be a path like /dash"},
		{basePath: "/a%20b", err: "must be a path like /dash"},

		{basePath: "/assets", err: "is reserved"},
		{basePath: "/plugins/demo", err: "is reserved"},
		{basePath: "/__bino", err: "is reserved"},
		{basePath: "/healthz", err: "is reserved"},
		{basePath: "/sw.js", err: "is reserved"},

		{basePath: "/dashboard", err: `route "/dashboard" begins with it`},
		{basePath: "/dashboard/", err: `route "/dashboard" begins with it`},
		{basePath: "/sales", err: `route "/sales/eu" begins with it`},
	} {
		t.Run(tt.basePath, func(t *testing.T) {
			live := LiveArtefact{Document: Document{Name: "dashboard"}, Spec: LiveReportArtefactSpec{Routes: routes}}
			checkLiveArtefactError(t, live.SetBasePath(tt.basePath), tt.err)
			if live.BasePath != tt.want {
				t.Errorf("BasePath = %q, want %q", live.BasePath, tt.want)
			}
		})
	}
}
