package dataset

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The columns of the random source. A cell is a text as in the file, and "" is
// an empty one.
const (
	colRegion = iota // text with quotes and umlauts
	colKonto         // text with numbers, some with a leading zero
	colTag           // date
	colNr            // whole number
	colWert          // German number
	colBetrag        // number in a text column
	colAktiv         // boolean
	randomColumns
)

var (
	randomNames  = []string{"Region", `Konto "Nr."`, "Tag", "Nr", "Umsatz Größe", "Betrag's", "Aktiv"}
	randomValues = [][]string{
		{"Nord", "Süd", "O'Brien", `"Ost"`, "a;b", "nord", "WÄHRUNG -- x", ""},
		{"0400", "400", "4999", "40000", "5", "ab", ""},
		{"01.01.2026", "31.01.2026", "15.02.2026", "28.02.2025", ""},
		{"1", "3", "40", "400", "-7", ""},
		{"1.234,56", "-0,5", "12", "0", "999,9999", ""},
		{"1234.56", "-0.5", " 12 ", "0", "99.0001", ""},
		{"true", "false", ""},
	}
)

type (
	randomRow  [randomColumns]string
	randomCond struct {
		column   int
		not      bool
		values   []string // "" is null
		from, to string
	}
)

func germanNumber(s string) float64 {
	return plainFloat(strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", "."))
}

func plainFloat(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return math.NaN()
	}
	return v
}

func isoDay(s string) string {
	if len(s) != 10 {
		return s
	}
	return s[6:] + "-" + s[3:5] + "-" + s[:2]
}

// compare compares a cell with a value of a condition, as the type of the
// column does it.
func (c randomCond) compare(cell, value string) int {
	number := func(a, b float64) int {
		switch {
		case a < b:
			return -1
		case a > b:
			return 1
		}
		return 0
	}
	switch c.column {
	case colTag:
		return strings.Compare(isoDay(cell), value)
	case colNr:
		return number(plainFloat(cell), plainFloat(value))
	case colWert:
		return number(germanNumber(cell), plainFloat(value))
	case colKonto:
		if c.from != "" || c.to != "" { // the bounds are numbers
			return number(plainFloat(cell), plainFloat(value))
		}
	}
	return strings.Compare(cell, value)
}

func (c randomCond) matches(row randomRow) bool {
	cell := row[c.column]
	if c.from != "" || c.to != "" {
		if cell == "" || c.column == colKonto && math.IsNaN(plainFloat(cell)) {
			return false
		}
		return (c.from == "" || c.compare(cell, c.from) >= 0) && (c.to == "" || c.compare(cell, c.to) <= 0)
	}
	found := slices.ContainsFunc(c.values, func(value string) bool {
		if cell == "" || value == "" {
			return cell == value
		}
		return c.compare(cell, value) == 0
	})
	return found != c.not
}

func matchesAll(where []randomCond, row randomRow) bool {
	return !slices.ContainsFunc(where, func(c randomCond) bool { return !c.matches(row) })
}

func yamlText(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// yaml writes a condition, and numbers sometimes without quotes.
func (c randomCond) yaml(r *rand.Rand) string {
	scalar := func(s string) string {
		switch {
		case s == "":
			return "null"
		case r.Intn(2) == 0 && (!math.IsNaN(plainFloat(s)) || s == "true" || s == "false" || c.column == colTag):
			return s
		}
		return yamlText(s)
	}
	form := ""
	switch {
	case c.from != "" && c.to != "":
		form = "{ from: " + scalar(c.from) + ", to: " + scalar(c.to) + " }"
	case c.from != "":
		form = "{ from: " + scalar(c.from) + " }"
	case c.to != "":
		form = "{ to: " + scalar(c.to) + " }"
	case len(c.values) == 1 && r.Intn(2) == 0:
		form = scalar(c.values[0])
	default:
		texts := make([]string, len(c.values))
		for i, v := range c.values {
			texts[i] = scalar(v)
		}
		form = "[" + strings.Join(texts, ", ") + "]"
	}
	if c.not {
		form = "{ not: " + form + " }"
	}
	return yamlText(randomNames[c.column]) + ": " + form
}

func randomWhere(r *rand.Rand, most int) []randomCond {
	var where []randomCond
	for _, column := range r.Perm(randomColumns)[:r.Intn(most+1)] {
		if column == colBetrag {
			continue // a text, as the region
		}
		pick := func() string {
			value := randomValues[column][r.Intn(len(randomValues[column]))]
			switch {
			case value == "":
				return ""
			case column == colTag:
				return isoDay(value)
			case column == colWert:
				return strconv.FormatFloat(germanNumber(value), 'f', -1, 64)
			}
			return value
		}
		c := randomCond{column: column}
		if r.Intn(3) == 0 {
			if r.Intn(3) > 0 {
				c.from = pick()
			}
			if r.Intn(3) > 0 {
				c.to = pick()
			}
			if column == colKonto {
				c.from = strings.TrimLeft(strings.ReplaceAll(c.from, "ab", "300"), "0")
				c.to = strings.TrimLeft(strings.ReplaceAll(c.to, "ab", "4999"), "0")
			}
		}
		if c.from == "" && c.to == "" {
			c.not = r.Intn(3) == 0
			for range 1 + r.Intn(3) {
				c.values = append(c.values, pick())
			}
		}
		where = append(where, c)
	}
	slices.SortFunc(where, func(a, b randomCond) int { return a.column - b.column })
	return where
}

func whereYAML(r *rand.Rand, where []randomCond) string {
	entries := make([]string, len(where))
	for i, c := range where {
		entries[i] = c.yaml(r)
	}
	return "{ " + strings.Join(entries, ", ") + " }"
}

// The rows of a mapping are those of a calculation that is written by hand. From
// the seed 60 on, the source keeps the days as texts.
func TestMapping_Random(t *testing.T) {
	for seed := range int64(120) {
		tagType, tagFormat := "DATE", ""
		if seed >= 60 {
			tagType, tagFormat = "VARCHAR", ", format: '%d.%m.%Y'"
		}
		r := rand.New(rand.NewSource(seed)) //nolint:gosec // the same rows each time
		rows := make([]randomRow, 1+r.Intn(60))
		var csv strings.Builder
		quote := func(s string) string {
			if s == "" {
				return ""
			}
			return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
		}
		for i, name := range randomNames {
			csv.WriteString(strings.Repeat(";", min(i, 1)) + quote(name))
		}
		csv.WriteString("\n")
		for i := range rows {
			for column := range rows[i] {
				rows[i][column] = randomValues[column][r.Intn(len(randomValues[column]))]
				csv.WriteString(strings.Repeat(";", min(column, 1)) + quote(rows[i][column]))
			}
			csv.WriteString("\n")
		}

		type slot struct {
			name    string
			column  int // -1 counts
			where   []randomCond
			negate  bool
			negated []randomCond
		}
		slots := []slot{
			{name: "ac1", column: colWert, where: randomWhere(r, 2)},
			{name: "ac2", column: colWert, where: randomWhere(r, 1), negate: true},
			{name: "pl1", column: colBetrag, where: randomWhere(r, 2), negated: randomWhere(r, 2)},
			{name: "fc1", column: -1, where: randomWhere(r, 2)},
			{name: "fc2", column: colNr, negated: randomWhere(r, 1)},
		}
		where := randomWhere(r, 1)
		order := []string{"not there", "Süd", "O'Brien", `"Ost"`}[:r.Intn(5)]

		var spec strings.Builder
		spec.WriteString("  source: sales_csv\n")
		if len(where) > 0 {
			spec.WriteString("  where: " + whereYAML(r, where) + "\n")
		}
		spec.WriteString("  mapping:\n    date: { column: Tag, grain: month" + tagFormat + " }\n    _konto: 'Konto \"Nr.\"'\n    rowGroup: { value: 'It''s' }\n")
		if len(order) == 0 {
			spec.WriteString("    category: Region\n")
		} else {
			texts := make([]string, len(order))
			for i, v := range order {
				texts[i] = yamlText(v)
			}
			spec.WriteString("    category: { column: Region, order: [" + strings.Join(texts, ", ") + "] }\n")
		}
		for _, s := range slots {
			source := "count: true"
			if s.column >= 0 {
				source = "column: " + yamlText(randomNames[s.column])
			}
			fmt.Fprintf(&spec, "    %s: { %s", s.name, source)
			if len(s.where) > 0 {
				spec.WriteString(", where: " + whereYAML(r, s.where))
			}
			if s.negate {
				spec.WriteString(", negate: true")
			} else if len(s.negated) > 0 {
				spec.WriteString(", negate: " + whereYAML(r, s.negated))
			}
			spec.WriteString(" }\n")
		}

		// By hand.
		type group struct {
			key  [3]string // region, month, account
			sums map[string]*float64
		}
		var groups []*group
		index, numbers := map[string]int{}, len(order)
		for i, v := range order {
			index[v] = i + 1
		}
		for _, row := range rows {
			if !matchesAll(where, row) {
				continue
			}
			key := [3]string{row[colRegion], isoDay(row[colTag]), row[colKonto]}
			if key[1] != "" {
				key[1] = key[1][:8] + "01"
			}
			if _, known := index[key[0]]; !known && key[0] != "" {
				numbers++
				index[key[0]] = numbers
			}
			at := slices.IndexFunc(groups, func(g *group) bool { return g.key == key })
			if at < 0 {
				at = len(groups)
				groups = append(groups, &group{key: key, sums: map[string]*float64{}})
			}
			for _, s := range slots {
				if !matchesAll(s.where, row) {
					continue
				}
				value := 1.0
				if s.column >= 0 {
					if row[s.column] == "" {
						continue
					}
					value = plainFloat(row[s.column])
					if s.column == colWert {
						value = germanNumber(row[s.column])
					}
				}
				if s.negate || len(s.negated) > 0 && matchesAll(s.negated, row) {
					value = -value
				}
				if groups[at].sums[s.name] == nil {
					groups[at].sums[s.name] = new(float64)
				}
				*groups[at].sums[s.name] += value
			}
		}

		workdir, docs := mappingProject(t, csv.String(), spec.String())
		for i := range docs {
			if docs[i].Kind == "DataSource" {
				docs[i].Raw = []byte(`{"apiVersion":"bino.bi/v1alpha1","kind":"DataSource","metadata":{"name":"sales_csv"},"spec":{"type":"csv","path":"./sales.csv","locale":"de",` +
					`"columns":{"Region":"VARCHAR","Konto \"Nr.\"":"VARCHAR","Tag":"` + tagType + `","Nr":"BIGINT","Umsatz Größe":"DOUBLE","Betrag's":"VARCHAR","Aktiv":"BOOLEAN"}}}`)
			}
		}
		got, _ := executeRows(t, workdir, docs)
		if len(got) != len(groups) {
			t.Fatalf("seed %d: %d rows, want %d\n%s\n%s", seed, len(got), len(groups), spec.String(), csv.String())
		}
		for i, g := range groups {
			row := got[i]
			text := func(s string) any {
				if s == "" {
					return nil
				}
				return s
			}
			date, _ := row["date"].(string)
			if row["category"] != text(g.key[0]) || date[:min(len(date), 10)] != g.key[1] || row["_konto"] != text(g.key[2]) || row["rowGroup"] != "It's" || row["rowGroupIndex"] != 1.0 {
				t.Fatalf("seed %d: row %d is %v, want %v", seed, i, row, g.key)
			}
			if want, has := index[g.key[0]]; has && row["categoryIndex"] != float64(want) || !has && row["categoryIndex"] != nil {
				t.Errorf("seed %d: row %d: index %v, want %d", seed, i, row["categoryIndex"], want)
			}
			for _, s := range slots {
				want := g.sums[s.name]
				value, isNumber := row[s.name].(float64)
				if isNumber != (want != nil) || want != nil && math.Abs(value-*want) > 1e-6 {
					t.Errorf("seed %d: row %d %v: %s = %v, want a value %v %v\n%s", seed, i, g.key, s.name, row[s.name], want != nil, g.sums, spec.String())
				}
			}
		}
		if t.Failed() {
			return
		}
	}
}
