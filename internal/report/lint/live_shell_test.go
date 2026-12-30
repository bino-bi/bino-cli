package lint

import (
	"context"
	"strings"
	"testing"
)

func TestLiveShellContrast(t *testing.T) {
	for _, tt := range []struct {
		name, shell, want string
	}{
		{"no shell", ``, ""},
		{"no theme", `,"shell":{"header":"x"}`, ""},
		{"dark theme", `,"shell":{"theme":{"background":"#1f3a2f","text":"#f5f2e4"}}`, ""},
		{"light text on the default background", `,"shell":{"theme":{"text":"#9aa7ad"}}`, "text #9aa7ad on background #ffffff has a contrast of 2.5:1"},
		{"just too little", `,"shell":{"theme":{"text":"#777777"}}`, "has a contrast of 4.4:1"},
		{"default text on a dark background", `,"shell":{"theme":{"background":"#1f3a2f"}}`, "text #11161a on background #1f3a2f has a contrast of 1.5:1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			docs := []Document{{Kind: "LiveReportArtefact", Name: "dash", File: "a.yaml", Position: 1,
				Raw: []byte(`{"kind":"LiveReportArtefact","spec":{"title":"Dash","routes":{"/":{"artefact":"r"}}` + tt.shell + `}}`)}}
			findings := liveShellContrast.Check(context.Background(), docs)
			if tt.want == "" {
				if len(findings) > 0 {
					t.Fatalf("unexpected findings: %+v", findings)
				}
				return
			}
			if len(findings) != 1 || !strings.Contains(findings[0].Message, tt.want) || findings[0].Path != "spec.shell.theme" {
				t.Fatalf("findings = %+v, want one with %q", findings, tt.want)
			}
		})
	}
}
