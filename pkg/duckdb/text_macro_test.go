package duckdb

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

func TestBinoNum(t *testing.T) {
	ctx, s := openTestSession(t)
	num := func(v float64) *float64 { return &v }
	tests := map[string]*float64{
		"0":               num(0),
		"7":               num(7),
		"007":             num(7),
		"1234":            num(1234),
		"1234,5":          num(1234.5),
		"1.234":           num(1234),
		"1.234,56":        num(1234.56),
		"12.345.678,90":   num(12345678.90),
		"0,1234567":       num(0.1234567),
		"  1.234,56  ":    num(1234.56),
		"+5":              num(5),
		"-5":              num(-5),
		"- 1.234,56":      num(-1234.56),
		"1.234,56-":       num(-1234.56),
		"1.234,56 -":      num(-1234.56),
		"(1.234,56)":      num(-1234.56),
		"( 5 )":           num(-5),
		"0,00-":           num(0),
		"12.5":            nil,
		"12.50":           nil,
		"1234.56":         nil,
		"1,234.56":        nil,
		"1.23.456":        nil,
		"1234.567":        nil,
		"0.123":           nil,
		"012.345":         nil,
		"1 234,56":        nil,
		"-5-":             nil,
		"+5-":             nil,
		"(5":              nil,
		"5)":              nil,
		"(-5)":            nil,
		"5+":              nil,
		"--5":             nil,
		",5":              nil,
		"5,":              nil,
		"1,2,3":           nil,
		"1e5":             nil,
		"5 %":             nil,
		"5 EUR":           nil,
		"":                nil,
		"-":               nil,
		"k.A.":            nil,
		"5\n6":            nil,
		"-\n5":            nil,
		"-\r\n5":          nil,
		"(\n5)":           nil,
		"(5\n)":           nil,
		"5\n-":            nil,
		"\n5":             nil,
		"5\n":             nil,
		"-\t5":            nil,
		"1.234,56\x00abc": nil,
	}
	for in, want := range tests {
		var got *float64
		if err := s.DB().QueryRowContext(ctx, "SELECT bino_num(?::VARCHAR)", in).Scan(&got); err != nil {
			t.Errorf("bino_num(%q): %v", in, err)
			continue
		}
		switch {
		case want == nil && got != nil:
			t.Errorf("bino_num(%q) = %v, want NULL", in, *got)
		case want != nil && got == nil:
			t.Errorf("bino_num(%q) = NULL, want %v", in, *want)
		case want != nil && (*got != *want || strconv.FormatFloat(*got, 'f', -1, 64) != strconv.FormatFloat(*want, 'f', -1, 64)):
			t.Errorf("bino_num(%q) = %v, want %v", in, *got, *want)
		}
	}
}

// A column that is a number already has no German notation to read: 1.234 as a
// DOUBLE must not become 1234.
func TestBinoNum_NumbersStayAsTheyAre(t *testing.T) {
	ctx, s := openTestSession(t)
	wantLines(ctx, t, s, `SELECT bino_num(1.234::DOUBLE), bino_num(-12.5::DECIMAL(9,3)), bino_num(1234567), bino_num(3::HUGEINT), bino_num(2::UTINYINT)`,
		"1.234|-12.5|1.234567e+06|3|2")
	wantLines(ctx, t, s, `SELECT bino_num(NULL), bino_num(NULL::DOUBLE), bino_num(true), bino_num(DATE '2024-01-31'), typeof(bino_num('5'))`,
		"-|-|-|-|DOUBLE")
}

// Every amount reads as the same DOUBLE that Go parses.
func TestBinoNum_MatchesParseFloat(t *testing.T) {
	ctx, s := openTestSession(t)
	rnd := rand.New(rand.NewSource(3))
	for range 500 {
		plain := strconv.FormatInt(rnd.Int63n(1_000_000_000_000_000), 10)
		whole, cents := plain[:max(len(plain)-2, 1)], plain[max(len(plain)-2, 1):]
		var grouped strings.Builder
		for i, c := range whole {
			if i > 0 && (len(whole)-i)%3 == 0 {
				grouped.WriteByte('.')
			}
			grouped.WriteRune(c)
		}
		want, err := strconv.ParseFloat(whole+"."+cents+"5", 64)
		if err != nil {
			t.Fatal(err)
		}
		in := grouped.String() + "," + cents + "5"
		var got float64
		if err := s.DB().QueryRowContext(ctx, "SELECT bino_num(?::VARCHAR)", in).Scan(&got); err != nil || got != want {
			t.Fatalf("bino_num(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
}

func TestBinoMonth(t *testing.T) {
	ctx, s := openTestSession(t)
	tests := map[int][]string{
		1:  {"Jan", "Januar", "January", "JAN", " jan. ", "Jän", "Jänner", "Jan 2026", "Jan. 26", "Jan-26"},
		2:  {"Feb", "Februar", "February", "Feb."},
		3:  {"Mrz", "Mär", "März", "MÄRZ", "Maerz", "Mar", "March", "mrz.", "Mrz 2026", "März 26"},
		4:  {"Apr", "April"},
		5:  {"Mai", "May", "MAI"},
		6:  {"Jun", "Juni", "June"},
		7:  {"Jul", "Juli", "July"},
		8:  {"Aug", "August"},
		9:  {"Sep", "Sept", "Sept.", "September"},
		10: {"Okt", "Oct", "Oktober", "October"},
		11: {"Nov", "November"},
		12: {"Dez", "Dec", "Dezember", "December", "Dez-2026"},
		// Not one clear month name.
		0: {"", " ", "J", "Ja", "Ju", "3", "03", "2026-03", "Marketing", "Mark", "Junk", "Decke", "Sepp", "Maintenance", "Jan-Mrz", "Jan Feb", "Jan 2", "Jan 202", "Jan 20266", "Q1", "Summe", "Januarr"},
	}
	for want, inputs := range tests {
		for _, in := range inputs {
			var got *int
			if err := s.DB().QueryRowContext(ctx, "SELECT bino_month(?::VARCHAR)", in).Scan(&got); err != nil {
				t.Errorf("bino_month(%q): %v", in, err)
				continue
			}
			switch {
			case want == 0 && got != nil:
				t.Errorf("bino_month(%q) = %d, want NULL", in, *got)
			case want != 0 && (got == nil || *got != want):
				t.Errorf("bino_month(%q) = %v, want %d", in, got, want)
			}
		}
	}
	wantLines(ctx, t, s, `SELECT bino_month(NULL), bino_month(3), make_date(2026, bino_month('Mrz'), 1)::VARCHAR`, "-|-|2026-03-01")
}
