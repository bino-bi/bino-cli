package period

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for value, want := range map[string]string{
		`2026`:                                 "2026",
		`"2026"`:                               "2026",
		`"2026-Q3"`:                            "2026-Q3",
		`"2026-q3"`:                            "2026-Q3",
		`"2026-09"`:                            "2026-09",
		`"latest month"`:                       "latest month",
		`"latest quarter"`:                     "latest quarter",
		`"latest year"`:                        "latest year",
		`"latest 3 months"`:                    "latest 3 months",
		`"latest 1 month"`:                     "latest 1 month",
		`"ytd"`:                                "ytd",
		`"ytd 2026-09"`:                        "ytd 2026-09",
		`{"ytd":"2026-09"}`:                    "ytd 2026-09",
		`{"from":"2026-01","to":"2026-09"}`:    "from 2026-01 to 2026-09",
		`{"from":2025,"to":"2026-q2"}`:         "from 2025 to 2026-Q2",
		`{"from":"2026-Q3","to":"2026-07"}`:    "from 2026-Q3 to 2026-07",
		`{"from":"2026-01"}`:                   "from 2026-01",
		`{"to":"2026-09"}`:                     "to 2026-09",
		`{"from":"2026-01","to":"2026-01"}`:    "2026-01",
		`[2025,"2026-Q1","latest month"]`:      "2025, 2026-Q1, latest month",
		`[{"to":"2025-03"},{"ytd":"2026-03"}]`: "to 2025-03, ytd 2026-03",
	} {
		got, err := Parse(decode(t, value))
		if err != nil {
			t.Errorf("%s: %v", value, err)
			continue
		}
		texts := make([]string, 0, len(got))
		for _, p := range got {
			texts = append(texts, p.String())
		}
		if text := strings.Join(texts, ", "); text != want {
			t.Errorf("%s = %q, want %q", value, text, want)
		}
	}
}

func TestParse_Refused(t *testing.T) {
	for value, want := range map[string]string{
		`"2026-09-01"`:                        `"2026-09-01" is a day`,
		`"2026-09-01T00:00:00Z"`:              "is a day",
		`{"from":"2026-09-01"}`:               `from "2026-09-01" is not a year`,
		`{"ytd":"2026-09-01"}`:                `ytd "2026-09-01" is not a month`,
		`{"ytd":2026}`:                        "ytd 2026 is not a month",
		`{"ytd":"2026-Q3"}`:                   "is not a month",
		`{"from":"latest month"}`:             "is not a year",
		`{"from":"2026-09","to":"2026-01"}`:   "from 2026-09 is after to 2026-01",
		`{"from":"2026-01","until":"2026-9"}`: "cannot read",
		`{"ytd":"2026-09","to":"2026-09"}`:    "cannot read",
		`{}`:                                  "cannot read {}",
		`[]`:                                  "the list is empty",
		`[["2026"]]`:                          "cannot read",
		`[2026,"Q1"]`:                         `cannot read "Q1"`,
		`null`:                                "cannot read an empty value",
		`""`:                                  "cannot read",
		`true`:                                "cannot read",
		`26`:                                  "cannot read 26",
		`2026.5`:                              "cannot read",
		`-2026`:                               "cannot read",
		`12026`:                               "cannot read",
		`202609`:                              "cannot read",
		`"2026-13"`:                           "cannot read",
		`"2026-00"`:                           "cannot read",
		`"2026-9"`:                            "cannot read",
		`"2026-Q5"`:                           "cannot read",
		`"Q4-2024"`:                           "cannot read",
		`"0026"`:                              "cannot read",
		`"latest"`:                            "cannot read",
		`"latest months"`:                     "cannot read",
		`"latest 0 months"`:                   "cannot read",
		`"latest 12345 months"`:               "cannot read",
		`"latest week"`:                       "cannot read",
		`"Latest month"`:                      "cannot read",
		`"ytd 2026"`:                          "cannot read",
		`" 2026"`:                             "cannot read",
		`"2026\n"`:                            "cannot read",
		`"2026'); DROP TABLE t; --"`:          "cannot read",
	} {
		_, err := Parse(decode(t, value))
		if err == nil {
			t.Errorf("%s: no error, want %q", value, want)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %q does not contain %q", value, err, want)
		}
	}
}

func TestPeriod_Relative(t *testing.T) {
	for text, want := range map[string]bool{"ytd": true, "latest 2 years": true, "ytd 2026-09": false, "2026": false} {
		p, err := Parse(text)
		if err != nil || p[0].Relative() != want {
			t.Errorf("%s: relative = %v, %v, want %v", text, p[0].Relative(), err, want)
		}
	}
}

func decode(t *testing.T, value string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(value), &v); err != nil {
		t.Fatalf("%s: %v", value, err)
	}
	return v
}
