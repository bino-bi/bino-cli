package engine

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
)

func TestCheckCompatibility_DefaultRanges(t *testing.T) {
	t.Helper()
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-alpha.19", true},
		{"1.0.0-alpha.19", true}, // leading v optional
		{"v1.0.0-alpha.20", true},
		{"v1.0.0-rc.1", true},
		{"v1.0.0", true},
		{"v1.5.2", true},
		{"v1.0.0-alpha.14", false}, // pre-merge i18n engines are unsafe
		{"v1.0.0-alpha", false},
		{"v0.9.0", false},
		{"v2.0.0-alpha.1", false},
		{"v2.0.0", false},
	}
	for _, tc := range cases {
		t.Run(tc.version, func(t *testing.T) {
			err := CheckCompatibility(tc.version)
			if tc.ok && err != nil {
				t.Fatalf("expected %s to be supported, got %v", tc.version, err)
			}
			if !tc.ok {
				cErr, ok := errors.AsType[*CompatibilityError](err)
				if !ok {
					t.Fatalf("expected CompatibilityError for %s, got %v", tc.version, err)
				}
				if cErr.EngineVersion != tc.version {
					t.Errorf("EngineVersion = %q, want %q", cErr.EngineVersion, tc.version)
				}
				if len(cErr.Ranges) == 0 {
					t.Error("Ranges should not be empty")
				}
			}
		})
	}
}

func TestCheckCompatibility_RangeMatcher(t *testing.T) {
	t.Helper()
	prev := SupportedEngineRanges
	t.Cleanup(func() { SupportedEngineRanges = prev })

	type tc struct {
		name    string
		ranges  []string
		version string
		ok      bool
	}
	cases := []tc{
		// exact
		{"exact match", []string{"1.2.3"}, "1.2.3", true},
		{"exact mismatch", []string{"1.2.3"}, "1.2.4", false},
		{"exact eq operator", []string{"=1.2.3"}, "1.2.3", true},

		// comparators
		{">=", []string{">=1.2.0"}, "1.2.0", true},
		{">= reject", []string{">=1.2.0"}, "1.1.9", false},
		{">", []string{">1.2.0"}, "1.2.1", true},
		{"> reject equal", []string{">1.2.0"}, "1.2.0", false},
		{"<", []string{"<2.0.0"}, "1.9.9", true},
		{"<= equal", []string{"<=1.2.0"}, "1.2.0", true},
		{"!=", []string{"!=1.2.3, >=1.0.0"}, "1.2.4", true},
		{"!= reject", []string{"!=1.2.3, >=1.0.0"}, "1.2.3", false},

		// hyphen
		{"hyphen lower", []string{"1.0.0 - 1.5.0"}, "1.0.0", true},
		{"hyphen upper", []string{"1.0.0 - 1.5.0"}, "1.5.0", true},
		{"hyphen mid", []string{"1.0.0 - 1.5.0"}, "1.3.0", true},
		{"hyphen above", []string{"1.0.0 - 1.5.0"}, "1.5.1", false},
		{"hyphen below", []string{"1.0.0 - 1.5.0"}, "0.9.9", false},

		// x-range
		{"x-range patch", []string{"1.2.x"}, "1.2.99", true},
		{"x-range patch reject", []string{"1.2.x"}, "1.3.0", false},
		{"x-range minor", []string{"1.x"}, "1.99.0", true},
		{"x-range minor reject", []string{"1.x"}, "2.0.0", false},
		{"wildcard", []string{"*"}, "9.9.9", true},

		// tilde
		{"tilde patch ok", []string{"~1.2.3"}, "1.2.99", true},
		{"tilde minor reject", []string{"~1.2.3"}, "1.3.0", false},

		// caret
		{"caret minor ok", []string{"^1.2.3"}, "1.99.0", true},
		{"caret major reject", []string{"^1.2.3"}, "2.0.0", false},
		{"caret 0.x", []string{"^0.2.3"}, "0.2.99", true},
		{"caret 0.x reject minor", []string{"^0.2.3"}, "0.3.0", false},

		// AND within range, OR across array
		{"AND within", []string{">=1.0.0, <2.0.0"}, "1.5.0", true},
		{"AND within reject upper", []string{">=1.0.0, <2.0.0"}, "2.0.0", false},
		{"OR across", []string{"1.2.3", ">=2.0.0"}, "2.5.0", true},
		{"OR neither", []string{"1.2.3", ">=2.0.0"}, "1.5.0", false},

		// pre-release inclusion (npm semantics via Masterminds)
		{"pre vs >=1.0.0 rejected", []string{">=1.0.0"}, "1.0.0-alpha.14", false},
		{"pre vs >=1.0.0-0 accepted", []string{">=1.0.0-0"}, "1.0.0-alpha.14", true},
		{"pre vs >=1.0.0-alpha accepted", []string{">=1.0.0-alpha"}, "1.0.0-alpha.14", true},
		{"pre vs >=1.0.0-alpha.14 accepted", []string{">=1.0.0-alpha.14"}, "1.0.0-alpha.14", true},
		{"pre vs >=1.0.0-alpha.14 reject older", []string{">=1.0.0-alpha.14"}, "1.0.0-alpha.13", false},
		{"pre 2.0 vs <2.0.0-0", []string{"<2.0.0-0"}, "2.0.0-alpha.1", false},
		{"pre 2.0 vs <2.0.0", []string{"<2.0.0"}, "2.0.0-alpha.1", false}, // npm: no pre-release token in range → reject

		// leading v on input
		{"v prefix on version", []string{">=1.0.0-0"}, "v1.0.0-alpha.14", true},
		{"v prefix on range", []string{">=v1.0.0-0"}, "1.0.0-alpha.14", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			SupportedEngineRanges = c.ranges
			err := CheckCompatibility(c.version)
			got := err == nil
			if got != c.ok {
				t.Fatalf("ranges=%v version=%s: got ok=%v err=%v, want ok=%v",
					c.ranges, c.version, got, err, c.ok)
			}
		})
	}
}

func TestCheckCompatibility_MalformedInput(t *testing.T) {
	err := CheckCompatibility("not-a-version")
	if err == nil {
		t.Fatal("expected error for malformed input")
	}
	if _, ok := errors.AsType[*CompatibilityError](err); ok {
		t.Errorf("malformed input should not produce CompatibilityError, got %v", err)
	}
}

func TestCheckCompatibility_EmptyInput(t *testing.T) {
	err := CheckCompatibility("")
	if err == nil {
		t.Fatal("expected error for empty input")
	}
	if _, ok := errors.AsType[*CompatibilityError](err); ok {
		t.Errorf("empty input should not produce CompatibilityError, got %v", err)
	}
}

func TestCheckCompatibility_MalformedRange(t *testing.T) {
	prev := SupportedEngineRanges
	t.Cleanup(func() { SupportedEngineRanges = prev })
	SupportedEngineRanges = []string{"!!!"}
	err := CheckCompatibility("1.0.0")
	if err == nil {
		t.Fatal("expected error for malformed range")
	}
	if _, ok := errors.AsType[*CompatibilityError](err); ok {
		t.Errorf("malformed range should not produce CompatibilityError, got %v", err)
	}
}

func TestCompatibilityError_Message(t *testing.T) {
	cErr := &CompatibilityError{
		CLIVersion:    "0.9.2",
		EngineVersion: "v0.5.0",
		Ranges:        []string{">=1.0.0-alpha, <2.0.0-0"},
	}
	msg := cErr.Error()
	for _, want := range []string{
		"template engine v0.5.0",
		"bino v0.9.2",
		">=1.0.0-alpha, <2.0.0-0",
		"engine-version",
	} {
		if !contains(msg, want) {
			t.Errorf("message missing %q\nfull: %s", want, msg)
		}
	}
}

func contains(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

func TestCheckAnnotationSupport(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.30", true},
		{"1.0.0-next.32", true},
		{"v1.0.0", true},
		{"v1.2.2", true},
		{"v1.0.0-next.29", false},
		{"v1.0.0-alpha.19", false},
		{"", true}, // nothing resolved: not this check's job
		{"junk", true},
	}
	for _, c := range cases {
		if err := CheckAnnotationSupport(c.version); (err == nil) != c.ok {
			t.Errorf("CheckAnnotationSupport(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
	}
}

func TestCheckServeSupport(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.28", true},
		{"1.0.0-next.100", true},
		{"v0.50.0", true},
		{"v1.0.0", true},
		{"v1.0.0-next.27", false},
		{"v1.0.0-next.3", false},
		{"v1.0.0-alpha.19", false},
		{"v0.49.0", false},
		{"", true}, // nothing resolved: not this check's job
		{"junk", true},
	}
	for _, c := range cases {
		if err := CheckServeSupport(c.version); (err == nil) != c.ok {
			t.Errorf("CheckServeSupport(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
	}
}

func TestCheckGridCellLayoutSupport(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.32", true},
		{"1.0.0-next.33", true},
		{"v1.0.0", true},
		{"v1.0.0-next.31", false},
		{"v1.0.0-next.30", false},
		{"v1.0.0-alpha.19", false},
		{"", true}, // nothing resolved: not this check's job
		{"junk", true},
	}
	for _, c := range cases {
		if err := CheckGridCellLayoutSupport(c.version); (err == nil) != c.ok {
			t.Errorf("CheckGridCellLayoutSupport(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
	}
}

func TestCheckSmallMultipleCardSupport(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.33", true},
		{"v1.0.0", true},
		{"v1.0.0-next.32", false},
		{"", true},
	}
	for _, c := range cases {
		if err := CheckSmallMultipleCardSupport(c.version); (err == nil) != c.ok {
			t.Errorf("CheckSmallMultipleCardSupport(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
	}
	if err := GridCellLayoutCheck(false)("v1.0.0-next.32"); err != nil {
		t.Errorf("without a card next.32 is enough: %v", err)
	}
	if err := GridCellLayoutCheck(true)("v1.0.0-next.32"); err == nil {
		t.Error("with a card next.32 is too old")
	}
}

func TestCheckOperationSentimentSupport(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.34", true},
		{"v1.0.0", true},
		{"v1.0.0-next.33", false},
		{"v1.0.0-alpha.19", false},
		{"", true}, // nothing resolved: not this check's job
		{"junk", true},
	}
	for _, c := range cases {
		if err := CheckOperationSentimentSupport(c.version); (err == nil) != c.ok {
			t.Errorf("CheckOperationSentimentSupport(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
	}
}

func TestCheckTableOrderMeasureSupport(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.35", true},
		{"v1.0.0", true},
		{"v1.0.0-next.34", false},
		{"v1.0.0-alpha.19", false},
		{"", true}, // nothing resolved: not this check's job
		{"junk", true},
	}
	for _, c := range cases {
		if err := CheckTableOrderMeasureSupport(c.version); (err == nil) != c.ok {
			t.Errorf("CheckTableOrderMeasureSupport(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
	}
}

func TestCheckCategoryIntervalPositionSupport(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.39", true},
		{"v1.0.0", true},
		{"v1.0.0-next.38", false},
		{"v1.0.0-alpha.19", false},
		{"", true}, // nothing resolved: not this check's job
		{"junk", true},
	}
	for _, c := range cases {
		if err := CheckCategoryIntervalPositionSupport(c.version); (err == nil) != c.ok {
			t.Errorf("CheckCategoryIntervalPositionSupport(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
	}
}

func TestTableCalculationSchemeCheck(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.40", true},
		{"v1.0.0", true},
		{"v1.0.0-next.39", false},
		{"v1.0.0-alpha.19", false},
		{"", true}, // nothing resolved: not this check's job
		{"junk", true},
	}
	check := TableCalculationSchemeCheck([]string{"runningSum", "varianceWaterfall"})
	for _, c := range cases {
		err := check(c.version)
		if (err == nil) != c.ok {
			t.Errorf("TableCalculationSchemeCheck(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
		if err != nil && !strings.Contains(err.Error(), "a Table with runningSum, varianceWaterfall needs template engine v1.0.0-next.40") {
			t.Errorf("message does not name the fields: %v", err)
		}
	}
}

func TestSmallMultipleSpanCheck(t *testing.T) {
	cases := []struct {
		version string
		ok      bool
	}{
		{"v1.0.0-next.46", true},
		{"v1.0.0-next.960", true},
		{"v1.0.0", true},
		{"v1.0.0-next.45", false},
		{"v1.0.0-next.33", false},
		{"", true}, // nothing resolved: not this check's job
		{"junk", true},
	}
	check := SmallMultipleSpanCheck([]string{"Grid rowSpan", "SmallMultiple axisTitles"})
	for _, c := range cases {
		err := check(c.version)
		if (err == nil) != c.ok {
			t.Errorf("SmallMultipleSpanCheck(%q) = %v, want ok=%v", c.version, err, c.ok)
		}
		if err != nil && !strings.Contains(err.Error(), "Grid rowSpan, SmallMultiple axisTitles: template engine v1.0.0-next.46 or newer is needed") {
			t.Errorf("message does not name the features: %v", err)
		}
	}
}

// The VS Code extension tells the user which engine makes annotation marks
// clickable; its copy of the floor must be this one.
func TestAnnotationNamesMinVersionMatchesExtension(t *testing.T) {
	src, err := os.ReadFile("../../vscode-bino/src/annotations/annotationModel.ts")
	if err != nil {
		t.Fatal(err)
	}
	want := "ANNOTATION_NAMES_MIN_ENGINE = '" + AnnotationNamesMinVersion + "'"
	if !strings.Contains(string(src), want) {
		t.Fatalf("annotationModel.ts has no %s", want)
	}
	if !semver.MustParse(AnnotationNamesMinVersion).GreaterThan(semver.MustParse(AnnotationsMinVersion)) {
		t.Fatalf("the names floor %s must be above the annotations floor %s", AnnotationNamesMinVersion, AnnotationsMinVersion)
	}
}

func TestCompareVersions_ReleaseLine(t *testing.T) {
	// oldest first
	order := []string{"v0.41.11", "v1.0.0-alpha.19", "v1.0.0-next.88", "v0.50.0", "v0.51.0", "v1.0.0", "v1.1.0"}
	for i := range order {
		for j := range order {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := CompareVersions(order[i], order[j]); got != want {
				t.Errorf("CompareVersions(%s, %s) = %d, want %d", order[i], order[j], got, want)
			}
		}
	}
}

func TestCheckCompatibility_ReleaseLine(t *testing.T) {
	for _, v := range []string{"v0.50.0", "0.50.0", "v0.51.3"} {
		if err := CheckCompatibility(v); err != nil {
			t.Errorf("%s: %v", v, err)
		}
	}
	for _, v := range []string{"v0.41.11", "v0.49.0", "v1.0.0-alpha.18"} {
		if err := CheckCompatibility(v); err == nil {
			t.Errorf("%s: want an error", v)
		}
	}
}

// v0.50.0 holds every engine feature up to v1.0.0-next.88, so no gate fires.
func TestFeatureGates_ReleaseLine(t *testing.T) {
	all := []string{
		"ChartStructure varianceWaterfall", "ChartStructure rowLines as a list",
		TimeTotalsFeature, "ChartTime stacked area by series", "ChartTime periodLines",
	}
	checks := map[string]func(string) error{
		"annotations":        CheckAnnotationSupport,
		"serve":              CheckServeSupport,
		"grid cell layout":   CheckGridCellLayoutSupport,
		"small multiple":     CheckSmallMultipleCardSupport,
		"op sentiment":       CheckOperationSentimentSupport,
		"table order":        CheckTableOrderMeasureSupport,
		"category interval":  CheckCategoryIntervalPositionSupport,
		"calculation scheme": TableCalculationSchemeCheck([]string{"runningSum"}),
		"span":               SmallMultipleSpanCheck([]string{"Grid rowSpan"}),
		"stack series":       StackSeriesCheck([]string{"ChartTime stack"}),
		"structure":          StructureSumsCheck(all),
		"time":               TimeTotalsCheck(all),
	}
	for name, check := range checks {
		if err := check(ReleaseLineMinVersion); err != nil {
			t.Errorf("%s on %s: %v", name, ReleaseLineMinVersion, err)
		}
		if err := check("v0.41.11"); err == nil {
			t.Errorf("%s on v0.41.11: want an error", name)
		}
	}
	if before(semver.MustParse(ReleaseLineMinVersion), AnnotationNamesMinVersion) {
		t.Errorf("%s must hold %s", ReleaseLineMinVersion, AnnotationNamesMinVersion)
	}
	err := CheckAnnotationSupport("v1.0.0-next.29")
	if err == nil || !strings.Contains(err.Error(), `engine-version = "v0.50.0"`) {
		t.Errorf("want a pin of v0.50.0, got %v", err)
	}
}
