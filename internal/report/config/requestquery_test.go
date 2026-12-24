package config

import (
	"slices"
	"testing"
)

// TestFillQuery fills ${N} with a free text and ${L} with a value that its
// type limits. want is the filled text, or empty when the value is refused.
func TestFillQuery(t *testing.T) {
	const name, quote, path = "Nord", "O'Brien", "../a"
	tests := []struct {
		name  string
		lang  queryLang
		text  string
		value string
		want  string
	}{
		{"string", langDuckDB, "SELECT 1 WHERE a = '${N}'", quote, "SELECT 1 WHERE a = 'O''Brien'"},
		{"string, backslash", langDuckDB, "SELECT 1 WHERE a = '${N}'", `a\'`, `SELECT 1 WHERE a = 'a\'''`},
		{"string, next to a quote", langDuckDB, "SELECT 1 WHERE a = 'it''s ${N}'", quote, "SELECT 1 WHERE a = 'it''s O''Brien'"},
		{"string after a line break", langDuckDB, "SELECT 1 WHERE a = 'x'\n'${N}'", quote, "SELECT 1 WHERE a = 'x'\n'O''Brien'"},
		{"string after a comment", langDuckDB, "SELECT 1 -- it's\nWHERE a = '${N}'", quote, "SELECT 1 -- it's\nWHERE a = 'O''Brien'"},
		{"string after a nested comment", langDuckDB, "SELECT 1 /* /* ' */ ' */ WHERE a = '${N}'", quote, "SELECT 1 /* /* ' */ ' */ WHERE a = 'O''Brien'"},
		{"string after a quoted name", langDuckDB, `SELECT "it's" WHERE a = '${N}'`, quote, `SELECT "it's" WHERE a = 'O''Brien'`},
		{"string in a join condition", langDuckDB, "SELECT 1 FROM a JOIN b ON a.x = '${N}'", quote, "SELECT 1 FROM a JOIN b ON a.x = 'O''Brien'"},
		{"string after IS DISTINCT FROM", langDuckDB, "SELECT 1 FROM a WHERE x IS DISTINCT FROM '${N}'", quote, "SELECT 1 FROM a WHERE x IS DISTINCT FROM 'O''Brien'"},
		{"string in a CTE", langDuckDB, "WITH a AS (SELECT '${N}') FROM a", quote, "WITH a AS (SELECT 'O''Brien') FROM a"},
		{"column named like a keyword", langDuckDB, "SELECT a.from, '${N}'", quote, "SELECT a.from, 'O''Brien'"},
		{"no quotes, number", langDuckDB, "SELECT ${N}", "-5.25", "SELECT -5.25"},
		{"no quotes, two minus signs", langDuckDB, "SELECT 1 -${N}", "-5", "SELECT 1 - -5"},
		{"no quotes, text", langDuckDB, "SELECT ${N}", "1 OR 1=1", ""},
		{"no quotes, empty", langDuckDB, "SELECT 1 LIMIT ${N}", "", ""},
		{"string, empty", langDuckDB, "SELECT 1 WHERE a = '${N}'", "", "SELECT 1 WHERE a = ''"},
		{"no quotes, exponent", langDuckDB, "SELECT ${N}", "1e5", ""},
		{"value cannot start @inline(N)", langDuckDB, "SELECT * FROM @inline(${N})", "0", ""},

		{"column with execute in its name", langDuckDB, "SELECT 1 AS executed_at, t.execute WHERE a = '${N}'", quote, "SELECT 1 AS executed_at, t.execute WHERE a = 'O''Brien'"},
		{"column that sets a filter", langDuckDB, "SELECT 'a = ''${N}''' AS _spec_table_filter", name, ""},
		{"column that sets a text", langDuckDB, "SELECT '${N}' AS _spec_table_sumTitle", quote, "SELECT 'O''Brien' AS _spec_table_sumTitle"},

		{"path", langDuckDB, "FROM '${N}.csv'", name, "FROM 'Nord.csv'"},
		{"path after a space of no width", langDuckDB, "SELECT 1 FROM\u200Ba, '${N}'", path, ""},
		{"query_table()", langDuckDB, "SELECT 1 FROM query_table('sales_${N}')", name, "SELECT 1 FROM query_table('sales_Nord')"},
		{"query_table(), refused", langDuckDB, "SELECT 1 FROM query_table('${N}')", path, ""},
		{"path, refused", langDuckDB, "FROM '${N}.csv'", path, ""},
		{"path after a comma", langDuckDB, "SELECT 1 FROM a, '${N}'", path, ""},
		{"path after a join condition", langDuckDB, "SELECT 1 FROM a JOIN b ON a.x = b.x, '${N}'", path, ""},
		{"path in a table function", langDuckDB, "SELECT 1 FROM read_csv(['a', '${N}'])", path, ""},
		{"path in a subquery", langDuckDB, "SELECT 1 WHERE x IN (FROM '${N}')", path, ""},
		{"path after UNION", langDuckDB, "SELECT 1 UNION FROM '${N}'", path, ""},
		{"VALUES", langDuckDB, "SELECT 1 FROM (VALUES ('${N}'))", quote, "SELECT 1 FROM (VALUES ('O''Brien'))"},
		{"VALUES as an alias", langDuckDB, "SELECT 1 FROM (VALUES: read_csv('${N}'))", path, ""},
		{"PIVOT", langDuckDB, "PIVOT '${N}' ON a", path, ""},
		{"SUMMARIZE", langDuckDB, "SUMMARIZE '${N}'", path, ""},
		{"DESCRIBE", langDuckDB, "DESCRIBE '${N}'", path, ""},
		{"statement that does more than read", langDuckDB, "SET a = '${N}'", name, ""},
		{"second statement", langDuckDB, "SELECT 1; SET a = '${N}'", name, ""},
		{"string after SET and LOAD", langDuckDB, "SET a = 'b'; LOAD c; SELECT 1 WHERE a = '${N}'", quote, "SET a = 'b'; LOAD c; SELECT 1 WHERE a = 'O''Brien'"},
		{"string after a macro", langDuckDB, "CREATE MACRO m(a) AS query(a); SELECT m('${N}')", name, ""},

		{"quoted name", langDuckDB, `SELECT "${N}"`, name, ""},
		{"escape string", langDuckDB, "SELECT E'${N}'", name, ""},
		{"escape string before the value", langDuckDB, `SELECT E'\'', '${N}'`, quote, `SELECT E'\'', 'O''Brien'`},
		{"line comment", langDuckDB, "SELECT 1 -- ${N}", name, ""},
		{"block comment", langDuckDB, "SELECT 1 /* /* */ ${N} */", name, ""},
		{"dollar string", langDuckDB, "SELECT $$${N}$$", name, ""},
		{"dollar string with a tag", langDuckDB, "SELECT $a$ ' $$ ${N}$a$", name, ""},
		{"string after a dollar string", langDuckDB, "SELECT $a$ ' $a$, '${N}'", quote, "SELECT $a$ ' $a$, 'O''Brien'"},
		{"query()", langDuckDB, "SELECT 1 FROM query('SELECT ''${N}''')", name, ""},
		{"query() with a space", langDuckDB, "SELECT 1 FROM query ('SELECT ''${N}''')", name, ""},
		{"postgres_query()", langDuckDB, "SELECT 1 FROM postgres_query('db', 'SELECT ''${N}''')", name, ""},
		{"sqlite_query(), number", langDuckDB, "SELECT 1 FROM sqlite_query('db', 'SELECT ${N}')", "5", "SELECT 1 FROM sqlite_query('db', 'SELECT 5')"},
		{"query(), two minus signs", langDuckDB, "SELECT 1 FROM query('SELECT 1 -${N}')", "-5", "SELECT 1 FROM query('SELECT 1 - -5')"},
		{"query() with a dollar string, two minus signs", langDuckDB, "SELECT 1 FROM query($$SELECT 1 -${N}$$)", "-5", "SELECT 1 FROM query($$SELECT 1 - -5$$)"},
		{"postgres_query(), two minus signs", langDuckDB, "SELECT 1 FROM postgres_query('db', 'SELECT 1 -${N}')", "-5", "SELECT 1 FROM postgres_query('db', 'SELECT 1 - -5')"},
		{"function that executes its text", langDuckDB, "SELECT 1 FROM json_execute_serialized_sql('${N}')", name, ""},
		{"string without an end", langDuckDB, "SELECT 'a' || '${N}", name, ""},

		{"Postgres string", langPostgres, "SELECT 1 FROM t WHERE a = '${N}'", quote, "SELECT 1 FROM t WHERE a = 'O''Brien'"},
		{"Postgres string, backslash", langPostgres, "SELECT 1 FROM t WHERE a = '${N}'", `a\b`, ""},
		{"Postgres column", langPostgres, "SELECT ${N} FROM t", name, ""},
		{"Postgres escape string goes on", langPostgres, "SELECT E'a'\n'${N}'", name, ""},
		{"Postgres function that runs its text", langPostgres, "SELECT query_to_xml('SELECT ''${N}''', true)", name, ""},
		{"Postgres crosstab()", langPostgres, "SELECT 1 FROM crosstab('SELECT ${N}')", name, ""},
		{"Postgres ts_stat()", langPostgres, "SELECT ts_stat('SELECT ''${N}''')", name, ""},
		{"Postgres to_tsquery()", langPostgres, "SELECT 1 WHERE v @@ to_tsquery('english', '${N}')", quote, "SELECT 1 WHERE v @@ to_tsquery('english', 'O''Brien')"},
		{"Postgres array", langPostgres, "SELECT 1 WHERE k = ANY(ARRAY['a']) AND a = '${N}'", quote, "SELECT 1 WHERE k = ANY(ARRAY['a']) AND a = 'O''Brien'"},
		{"MySQL string after a quoted name", langMySQL, "SELECT `Sales (net-EUR)`, '${N}'", quote, "SELECT `Sales (net-EUR)`, 'O''Brien'"},
		{"MySQL string after a name without an end", langMySQL, "SELECT `a, '${N}'", name, ""},
		{"MySQL string", langMySQL, "SELECT 1 FROM t WHERE a = '${N}'", quote, "SELECT 1 FROM t WHERE a = 'O''Brien'"},
		{"MySQL string after a backslash", langMySQL, `SELECT 'a\'', '${N}'`, name, ""},
		{"MySQL string with an escaped quote either way", langMySQL, `SELECT 'a\\', '${N}'`, quote, `SELECT 'a\\', 'O''Brien'`},
		{"MySQL string after a pattern with a backslash", langMySQL, `SELECT REGEXP_REPLACE(a, '\\s+', ' ') WHERE a = '${N}'`, quote, `SELECT REGEXP_REPLACE(a, '\\s+', ' ') WHERE a = 'O''Brien'`},
		{"MySQL string with a backslash", langMySQL, `SELECT 1 WHERE a LIKE '%\_${N}'`, quote, `SELECT 1 WHERE a LIKE '%\_O''Brien'`},
		{"MySQL string after a comment with #", langMySQL, "SELECT 1 # it's\n, '${N}'", quote, "SELECT 1 # it's\n, 'O''Brien'"},
		{"MySQL comment with #", langMySQL, "SELECT 1 # '${N}'\n", name, ""},
		{"MySQL string in double quotes", langMySQL, `SELECT "${N}"`, name, ""},

		{"filter", langAlaSQL, "region = '${N}'", quote, "region = 'O''Brien'"},
		{"filter, backslash", langAlaSQL, "region = '${N}'", `a\'`, ""},
		{"filter, double quotes", langAlaSQL, `region = "${N}"`, name, ""},
		{"filter after a quoted name", langAlaSQL, "[net-sales] > `net (EUR)` AND executed = 1 AND a = '${N}'", quote, "[net-sales] > `net (EUR)` AND executed = 1 AND a = 'O''Brien'"},
		{"filter after #", langAlaSQL, "#a = 1 AND a = '${N}'", name, ""},
		{"filter after an empty name", langAlaSQL, "`` = 1 AND a = '${N}'", name, ""},
		{"filter, number", langAlaSQL, "amount > ${N}", "5", "amount > 5"},

		{"PRQL string", langPRQL, "from a\nfilter x == '${N}'", "Nord (West)", "from a\nfilter x == 'Nord (West)'"},
		{"PRQL string, quote", langPRQL, "from a\nfilter x == '${N}'", quote, ""},
		{"PRQL string in double quotes", langPRQL, "from a\nfilter x == \"${N}\"", "Nord (West)", "from a\nfilter x == \"Nord (West)\""},
		{"PRQL step over more lines", langPRQL, "from a\nfilter (\n  x == '${N}'\n)", "Nord (West)", "from a\nfilter (\n  x == 'Nord (West)'\n)"},
		{"PRQL braces over more lines", langPRQL, "from a\nderive {\n  y = 1,\n  x = '${N}'\n}", "Nord (West)", "from a\nderive {\n  y = 1,\n  x = 'Nord (West)'\n}"},
		{"PRQL path after a step over more lines", langPRQL, "from a\nfilter (\n  y == 1\n)\njoin '${N}' (==id)", path, ""},
		{"PRQL path in the steps of a group", langPRQL, "from a\ngroup y (\n  load '${N}'\n)", path, ""},
		{"PRQL path in a subquery", langPRQL, "from a\nfilter (\n  from '${N}'\n)", path, ""},
		{"PRQL s-string, two minus signs", langPRQL, "from a\nderive x = s'1 -${N}'", "-5", "from a\nderive x = s'1 - -5'"},
		{"PRQL path", langPRQL, "from (read_csv '${N}')", path, ""},
		{"PRQL join", langPRQL, "from a | join '${N}' (==id)", path, ""},
		{"PRQL s-string", langPRQL, "from a\nderive x = s'${N}'", name, ""},
		{"PRQL f-string", langPRQL, "from a\nderive x = f\"${N}\"", name, ""},
		{"PRQL comment", langPRQL, "from a # ${N}", name, ""},
		{"PRQL no quotes", langPRQL, "from a\ntake ${N}", "5", "from a\ntake 5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := markReferences(tt.text, map[string]struct{}{"N": {}}, nil)
			values := QueryValues{Sent: map[string]QueryValue{"N": {Text: tt.value}}}
			got, refused := fillQuery(text, tt.lang, values.resolve)
			if tt.want == "" {
				if !slices.Contains(refused, "N") {
					t.Errorf("got %q, want the value refused", got)
				}
				return
			}
			if got != tt.want || len(refused) > 0 {
				t.Errorf("got %q, refused %v, want %q", got, refused, tt.want)
			}
		})
	}
}

// TestFillQuery_Limited fills ${N} with a value that its type limits. Every
// place takes it, but it must not end a string.
func TestFillQuery_Limited(t *testing.T) {
	tests := []struct {
		name, text, value string
		want              string // empty when the value is refused
	}{
		{"no quotes", "SELECT ${N}", "region = 'EU'", "SELECT region = 'EU'"},
		{"string", "SELECT '${N}'", "O'Brien", "SELECT 'O''Brien'"},
		{"string next to a filter", "SELECT 'a = 1' AS _spec_table_filter WHERE a = '${N}'", "O'Brien", "SELECT 'a = 1' AS _spec_table_filter WHERE a = 'O''Brien'"},
		{"string in a filter", "SELECT 'a = ''${N}''' AS _spec_table_filter", "Nord (West)", "SELECT 'a = ''Nord (West)''' AS _spec_table_filter"},
		{"string in a filter, quote", "SELECT 'a = ''${N}''' AS _spec_table_filter", "O'Brien", ""},
		{"string in query()", "SELECT 1 FROM query('SELECT ''${N}''')", "O'Brien", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := QueryValues{Sent: map[string]QueryValue{"N": {Text: tt.value, Limited: true}}}
			got, refused := fillQuery(markReferences(tt.text, map[string]struct{}{"N": {}}, nil), langDuckDB, values.resolve)
			if tt.want == "" && !slices.Contains(refused, "N") || tt.want != "" && (got != tt.want || len(refused) > 0) {
				t.Errorf("got %q, refused %v, want %q", got, refused, tt.want)
			}
		})
	}
}

// TestFillQuery_Order checks that the text of one value counts when the place
// of the next one is read.
func TestFillQuery_Order(t *testing.T) {
	names := map[string]struct{}{"A": {}, "L": {}, "N": {}}
	values := QueryValues{
		Sent:     map[string]QueryValue{"N": {Text: "O'Brien"}, "L": {Text: "region", Limited: true}},
		Defaults: map[string]string{"A": "a = 'x' AND"},
	}
	got, refused := fillQuery(markReferences("SELECT ${L} FROM t WHERE ${A} b = '${N}'", names, nil), langDuckDB, values.resolve)
	if want := "SELECT region FROM t WHERE a = 'x' AND b = 'O''Brien'"; got != want || len(refused) > 0 {
		t.Errorf("got %q, refused %v, want %q", got, refused, want)
	}

	// The author's text opens a string, so the value stands in one.
	values.Defaults["A"] = "a = '"
	got, refused = fillQuery(markReferences("SELECT 1 FROM t WHERE ${A}${N}'", names, nil), langDuckDB, values.resolve)
	if want := "SELECT 1 FROM t WHERE a = 'O''Brien'"; got != want || len(refused) > 0 {
		t.Errorf("got %q, refused %v, want %q", got, refused, want)
	}

	// A backslash of the author would escape the first character of the value.
	values.Defaults["A"] = `\`
	got, refused = fillQuery(markReferences("SELECT 1 FROM t WHERE a = '${A}${N}'", names, nil), langMySQL, values.resolve)
	if !slices.Contains(refused, "N") {
		t.Errorf("got %q, want the value refused", got)
	}
}
