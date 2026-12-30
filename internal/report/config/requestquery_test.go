package config

import (
	"slices"
	"strings"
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

// TestFillQuery_List fills ${X} with the values of a parameter with multiple.
// A place that does not take them refuses one value too.
func TestFillQuery_List(t *testing.T) {
	const accepted, refused = true, false
	tests := []struct {
		name string
		lang queryLang
		text string
		want bool
	}{
		{"IN", langDuckDB, "SELECT 1 FROM t WHERE region IN ('${X}')", accepted},
		{"IN, lower case and no space", langDuckDB, "select 1 from t where region in('${X}')", accepted},
		{"NOT IN", langDuckDB, "SELECT 1 FROM t WHERE region NOT IN ('${X}')", accepted},
		{"inline default", langDuckDB, "SELECT 1 FROM t WHERE region IN ('${X:Germany}')", accepted},
		{"comments and line breaks", langDuckDB, "SELECT 1 FROM t WHERE region IN -- a\n ( /* ( */ '${X}' /* || */\n)", accepted},
		{"other items", langDuckDB, "SELECT 1 FROM t WHERE region IN ('it''s', 1, 2.5, '${X}', upper('a'))", accepted},
		{"twice", langDuckDB, "SELECT 1 FROM t WHERE region IN ('${X}', '${X}')", accepted},
		{"nothing chosen means all", langDuckDB, "SELECT 1 FROM t WHERE ('' IN ('${X}') OR region IN ('${X}'))", accepted},
		{"cast in front", langDuckDB, "SELECT 1 FROM t WHERE CAST(year AS VARCHAR) IN ('${X}') OR year::VARCHAR IN ('${X}')", accepted},
		{"HAVING", langDuckDB, "SELECT region FROM t GROUP BY region HAVING region IN ('${X}')", accepted},
		{"CASE", langDuckDB, "SELECT CASE WHEN region IN ('${X}') THEN 1 END FROM t", accepted},
		{"FILTER", langDuckDB, "SELECT sum(a) FILTER (WHERE region IN ('${X}')) FROM t", accepted},
		{"join condition", langDuckDB, "SELECT 1 FROM t JOIN u ON t.id = u.id AND u.region IN ('${X}')", accepted},
		{"CTE", langDuckDB, "WITH a AS (SELECT 1 FROM t WHERE region IN ('${X}')) FROM a", accepted},
		{"after a column that is named like IN", langDuckDB, `SELECT "in", t.in FROM t WHERE region IN ('${X}')`, accepted},
		{"after FOR in brackets", langDuckDB, "SELECT 1 FROM t WHERE substring(region FROM 1 FOR 2) IN ('${X}')", accepted},
		{"after a list comprehension", langDuckDB, "SELECT [x FOR x IN l] FROM t WHERE region IN ('${X}')", accepted},
		{"WHERE in a subquery of a PIVOT", langDuckDB, "PIVOT (SELECT * FROM t WHERE region IN ('${X}')) ON year USING sum(a)", accepted},
		{"WHERE after a PIVOT", langDuckDB, "SELECT * FROM t PIVOT (sum(a) FOR year IN (2024, 2025)) WHERE region IN ('${X}')", accepted},
		{"PostgreSQL", langPostgres, "SELECT 1 FROM t WHERE region IN ('${X}') AND a::text IN ('${X}')", accepted},
		{"negative numbers", langDuckDB, "SELECT 1 FROM t WHERE a IN (-1, 5, -2.5, '${X}', -3)", accepted},
		{"MySQL", langMySQL, "SELECT 1 FROM t WHERE region IN ('${X}') # it's", accepted},
		{"MySQL, a comment in the brackets", langMySQL, "SELECT 1 FROM t WHERE region IN ('${X}' # )\n)", accepted},
		{"filter", langAlaSQL, "region IN ('${X}') AND year = 2024", accepted},
		{"filter, nothing chosen means all", langAlaSQL, "('' IN ('${X}') OR region IN ('${X}'))", accepted},

		{"equals", langDuckDB, "SELECT 1 FROM t WHERE region = '${X}'", refused},
		{"LIKE", langDuckDB, "SELECT 1 FROM t WHERE region LIKE '%${X}%'", refused},
		{"IN without brackets", langDuckDB, "SELECT 1 FROM t WHERE region IN '${X}'", refused},
		{"no quotes", langDuckDB, "SELECT 1 FROM t WHERE region IN (${X})", refused},
		{"double quotes", langDuckDB, `SELECT 1 FROM t WHERE region IN ("${X}")`, refused},
		{"dollar quotes", langDuckDB, "SELECT 1 FROM t WHERE region IN ($$${X}$$)", refused},
		{"escape string", langDuckDB, "SELECT 1 FROM t WHERE region IN (E'${X}')", refused},
		{"typed string", langDuckDB, "SELECT 1 FROM t WHERE day IN (DATE '${X}')", refused},
		{"text in front", langDuckDB, "SELECT 1 FROM t WHERE region IN ('x${X}')", refused},
		{"text behind", langDuckDB, "SELECT 1 FROM t WHERE region IN ('${X}x')", refused},
		{"space in the string", langDuckDB, "SELECT 1 FROM t WHERE region IN (' ${X}')", refused},
		{"two references in a string", langDuckDB, "SELECT 1 FROM t WHERE region IN ('${X}${X}')", refused},
		{"SELECT", langDuckDB, "SELECT '${X}'", refused},
		{"SELECT with an alias", langDuckDB, "SELECT '${X}' AS r", refused},
		{"concat", langDuckDB, "SELECT '${X}' || 'a'", refused},
		{"concat in front", langDuckDB, "SELECT 1 FROM t WHERE region IN ('x' || '${X}')", refused},
		{"concat in front, after an item", langDuckDB, "SELECT 1 FROM t WHERE region IN ('a', 'x' || '${X}', 'b')", refused},
		{"number and operator in front", langDuckDB, "SELECT 1 FROM t WHERE region IN (1 - 2, '${X}')", refused},
		{"minus in front", langDuckDB, "SELECT 1 FROM t WHERE region IN (-'${X}')", refused},
		{"minus in front of another string", langDuckDB, "SELECT 1 FROM t WHERE region IN (-'a', '${X}')", refused},
		{"negative number and no comma", langDuckDB, "SELECT 1 FROM t WHERE region IN (-1 '${X}')", refused},
		{"concat behind", langDuckDB, "SELECT 1 FROM t WHERE region IN ('${X}' || 'x')", refused},
		{"cast behind", langDuckDB, "SELECT 1 FROM t WHERE region IN ('${X}'::VARCHAR)", refused},
		{"two strings", langDuckDB, "SELECT 1 FROM t WHERE region IN ('a'\n'${X}')", refused},
		{"two strings, the other order", langDuckDB, "SELECT 1 FROM t WHERE region IN ('${X}'\n'a')", refused},
		{"coalesce", langDuckDB, "SELECT 1 FROM t WHERE region IN (coalesce('${X}','z'))", refused},
		{"lower", langDuckDB, "SELECT 1 FROM t WHERE region IN (lower('${X}'))", refused},
		{"after a function", langDuckDB, "SELECT 1 FROM t WHERE region IN (lower('a'), '${X}')", refused},
		{"after a column", langDuckDB, "SELECT 1 FROM t WHERE region IN (a, '${X}')", refused},
		{"brackets in brackets", langDuckDB, "SELECT 1 FROM t WHERE region IN (('${X}'))", refused},
		{"subquery", langDuckDB, "SELECT 1 FROM t WHERE region IN ((SELECT '${X}'))", refused},
		{"SELECT in the brackets", langDuckDB, "SELECT 1 FROM t WHERE region IN (SELECT 'a', '${X}')", refused},
		{"rows", langDuckDB, "SELECT 1 FROM t WHERE (a,b) IN (('${X}',1))", refused},
		{"list in IN", langDuckDB, "SELECT 1 FROM t WHERE region IN (['${X}'])", refused},
		{"list after IN", langDuckDB, "SELECT 1 FROM t WHERE region IN ['${X}']", refused},
		{"name IN after a dot", langDuckDB, "SELECT t.in('${X}')", refused},
		{"name IN in quotes", langDuckDB, `SELECT "in"('${X}')`, refused},
		{"IN in a longer word", langDuckDB, "SELECT ${X:a}IN ('${X}')", refused},
		{"IN after a digit", langDuckDB, "SELECT 1IN ('${X}')", refused},
		{"function", langDuckDB, "SELECT list_value('${X}')", refused},
		{"PIVOT", langDuckDB, "PIVOT t ON region IN ('${X}') USING sum(a)", refused},
		{"PIVOT in FROM", langDuckDB, "SELECT * FROM t PIVOT (sum(a) FOR region IN ('${X}'))", refused},
		{"PIVOT_WIDER", langDuckDB, "SELECT * FROM (PIVOT_WIDER t ON region IN ('${X}') USING sum(a))", refused},
		{"UNPIVOT", langDuckDB, "SELECT * FROM t UNPIVOT (a FOR b IN ('${X}'))", refused},
		{"PIVOT after a subquery with WHERE", langDuckDB, "PIVOT (SELECT * FROM t WHERE a = 1) ON region IN ('${X}')", refused},
		{"list comprehension", langDuckDB, "SELECT [x FOR x IN ('${X}')]", refused},
		{"COLUMNS", langDuckDB, "SELECT COLUMNS(c -> c IN ('${X}')) FROM t", refused},
		{"position", langDuckDB, "SELECT position('a' IN ('${X}'))", refused},
		{"table function", langDuckDB, "SELECT 1 FROM read_csv(['${X}'])", refused},
		{"table", langDuckDB, "SELECT 1 FROM '${X}'", refused},
		{"query()", langDuckDB, "SELECT 1 FROM query('SELECT 1 FROM t WHERE region IN (''${X}'')')", refused},
		{"after query text", langDuckDB, "SELECT 1 FROM query('SELECT 1' || (SELECT 1 WHERE region IN ('${X}')))", refused},
		{"after SET", langDuckDB, "SET a = (1 IN ('${X}'))", refused},
		{"comment", langDuckDB, "SELECT 1 -- region IN ('${X}')", refused},
		{"column that sets a filter", langDuckDB, "SELECT 'a' AS _spec_table_filter FROM t WHERE region IN ('${X}')", refused},
		{"LIMIT", langDuckDB, "SELECT 1 LIMIT ${X}", refused},
		{"PostgreSQL, equals", langPostgres, "SELECT 1 FROM t WHERE region = '${X}'", refused},
		{"PostgreSQL, position", langPostgres, "SELECT position('a' IN ('${X}'))", refused},
		{"MySQL, a comment that runs", langMySQL, "SELECT 1 FROM t WHERE region IN ('${X}' /*! || 'a' */)", refused},
		{"MySQL, double quotes", langMySQL, `SELECT 1 FROM t WHERE region IN ("${X}")`, refused},
		{"filter, equals", langAlaSQL, "region = '${X}'", refused},
		{"PRQL", langPRQL, "from t | filter region == '${X}'", refused},
		{"PRQL, in", langPRQL, "from t | filter (region | in ['${X}'])", refused},
		{"PRQL, s-string", langPRQL, "from t | filter s\"region IN ('${X}')\"", refused},
	}
	lists := []struct {
		values []string
		sql    string
	}{
		{[]string{"Germany"}, "Germany"},
		{[]string{"France", "Germany"}, "France','Germany"},
		{[]string{"O'Brien", "a, b"}, "O''Brien','a, b"},
		{[]string{""}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := markReferences(tt.text, map[string]struct{}{"X": {}}, nil)
			for _, list := range lists {
				for _, limited := range []bool{false, true} {
					value := QueryValue{Text: strings.Join(list.values, ", "), List: list.values, Limited: limited}
					got, names := fillQuery(text, tt.lang, func(reference) resolvedValue {
						return resolvedValue{QueryValue: value, sent: true, found: true}
					})
					if !tt.want {
						if len(names) == 0 || names[0] != "X" {
							t.Errorf("%q, limited %v: got %q, want it refused", list.values, limited, got)
						}
						continue
					}
					want := strings.NewReplacer("${X}", list.sql, "${X:Germany}", list.sql).Replace(tt.text)
					if len(names) > 0 || got != want {
						t.Errorf("%q, limited %v:\n got %q, refused %v\nwant %q", list.values, limited, got, names, want)
					}
				}
			}
		})
	}
}

// TestFillQuery_ListWithOthers checks a list next to other values.
func TestFillQuery_ListWithOthers(t *testing.T) {
	values := map[string]resolvedValue{
		"X":      {QueryValue: QueryValue{Text: "a, b", List: []string{"a", "b"}}, sent: true, found: true},
		"FREE":   {QueryValue: QueryValue{Text: "it's"}, sent: true, found: true},
		"YEAR":   {QueryValue: QueryValue{Text: "2024", Limited: true}, sent: true, found: true},
		"MINUS":  {QueryValue: QueryValue{Text: "-2"}, sent: true, found: true},
		"EMPTY":  {sent: true, found: true},
		"AUTHOR": {QueryValue: QueryValue{Text: "'c', 'd'"}, found: true},
		"NONE":   {},
	}
	tests := []struct {
		name, text, want string
	}{
		{"free value in the list", "SELECT 1 WHERE r IN ('${FREE}', '${X}')", "SELECT 1 WHERE r IN ('it''s', 'a','b')"},
		{"number in the list", "SELECT 1 WHERE r IN (${YEAR}, '${X}')", "SELECT 1 WHERE r IN (2024, 'a','b')"},
		{"text of the author in the list", "SELECT 1 WHERE r IN (${AUTHOR}, '${X}')", "SELECT 1 WHERE r IN ('c', 'd', 'a','b')"},
		{"free value behind the list", "SELECT 1 WHERE r IN ('${X}') AND s = '${FREE}'", "SELECT 1 WHERE r IN ('a','b') AND s = 'it''s'"},
		{"negative number in the list", "SELECT 1 WHERE r IN (${MINUS}, '${X}')", "SELECT 1 WHERE r IN (-2, 'a','b')"},
		{"two references in a string", "SELECT 1 WHERE r IN ('${X}${YEAR}')", ""},
		{"empty reference in front", "SELECT 1 WHERE r IN ('${EMPTY}${X}')", ""},
		{"empty reference behind", "SELECT 1 WHERE r IN ('${X}${EMPTY}')", ""},
		{"empty reference of the author in front", "SELECT 1 WHERE r IN ('${NONE}${X}')", ""},
		{"empty reference of the author behind", "SELECT 1 WHERE r IN ('${X}${NONE}')", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			names := make(map[string]struct{})
			for name := range values {
				names[name] = struct{}{}
			}
			text := markReferences(tt.text, names, nil)
			got, refused := fillQuery(text, langDuckDB, func(ref reference) resolvedValue { return values[ref.name] })
			if tt.want == "" {
				if !slices.Equal(slices.Compact(refused), []string{"X"}) {
					t.Errorf("got %q, refused %v, want X refused", got, refused)
				}
				return
			}
			if got != tt.want || len(refused) > 0 {
				t.Errorf("got %q, refused %v, want %q", got, refused, tt.want)
			}
		})
	}
}

// Only DuckDB takes a list with a \ in one of its values.
func TestFillQuery_ListWithBackslash(t *testing.T) {
	value := QueryValue{Text: `a, b\`, List: []string{"a", `b\`}}
	text := markReferences("SELECT 1 FROM t WHERE region IN ('${X}')", map[string]struct{}{"X": {}}, nil)
	for lang, want := range map[queryLang]string{langDuckDB: `SELECT 1 FROM t WHERE region IN ('a','b\')`, langPostgres: "", langMySQL: "", langAlaSQL: ""} {
		got, refused := fillQuery(text, lang, func(reference) resolvedValue {
			return resolvedValue{QueryValue: value, sent: true, found: true}
		})
		if want == "" && len(refused) == 0 || want != "" && (got != want || len(refused) > 0) {
			t.Errorf("language %d: got %q, refused %v, want %q", lang, got, refused, want)
		}
	}
}

// The IN of a filter refuses values that the browser does not take as they are.
// The query of a DataSet takes all of them.
func TestFillQuery_FilterIn(t *testing.T) {
	fill := func(text string, lang queryLang, value QueryValue) (string, bool) {
		got, refused := fillQuery(markReferences(text, map[string]struct{}{"X": {}}, nil), lang, func(reference) resolvedValue {
			return resolvedValue{QueryValue: value, sent: true, found: true}
		})
		return got, len(refused) == 0
	}
	for _, tt := range []struct {
		value        string
		list, single bool // a filter takes it
	}{
		{"O'Brien", true, true},
		{"", true, true},
		{"Smith, John", true, true},
		{"a  b", true, true},
		{"Bolts,Nuts", false, true},
		{"Bolts, Nuts,", false, true},
		{" Nuts", false, true},
		{`19" Monitor`, false, false},
		{"a\nb", false, false},
		{"a\rb", false, false},
		{"a\u2028b", false, false},
		{`a\b`, false, false},
	} {
		for _, text := range []string{"region IN ('${X}')", "region NOT IN ('x', '${X}')", "('' IN ('${X}') OR region IN ('${X}'))"} {
			for _, limited := range []bool{false, true} {
				list := []string{"5", tt.value}
				if got, ok := fill(text, langAlaSQL, ListValue(list, limited)); ok != tt.list {
					t.Errorf("%s with the list %q, limited %v: got %q, want it accepted: %v", text, list, limited, got, tt.list)
				}
				if _, ok := fill("SELECT 1 WHERE "+text, langDuckDB, ListValue(list, limited)); !ok {
					t.Errorf("%s with the list %q, limited %v: refused in DuckDB", text, list, limited)
				}
			}
			if got, ok := fill(text, langAlaSQL, QueryValue{Text: tt.value}); ok != tt.single {
				t.Errorf("%s with %q: got %q, want it accepted: %v", text, tt.value, got, tt.single)
			}
		}
	}

	// The other places take one value as before.
	quote := QueryValue{Text: `19" Monitor`}
	for text, want := range map[string]bool{
		"region = '${X}'":                        true,
		"region LIKE '%${X}%'":                   true,
		"region IN ('a') AND region = '${X}'":    true,
		"lower(region) = lower('${X}')":          true,
		"region IN ('a', 'x${X}')":               false,
		"region in/**/(lower('a'), '${X}')":      false,
		"region IN (('${X}'))":                   false,
		"region = {name: '${X}'}":                false,
		"region = @'${X}'":                       false,
		"region IN ('a') AND region <> ('${X}')": true,
	} {
		if got, ok := fill(text, langAlaSQL, quote); ok != want {
			t.Errorf("%s: got %q, want it accepted: %v", text, got, want)
		}
	}
	if got, ok := fill("region IN ('${X}')", langAlaSQL, QueryValue{Text: quote.Text, Limited: true}); !ok {
		t.Errorf("a static option is refused: %q", got)
	}
}

// TestQueryValueText_List checks that a list has one spot only.
func TestQueryValueText_List(t *testing.T) {
	value := QueryValue{Text: "5, 6", List: []string{"5", "6"}, Limited: true}
	for lang := range langPRQL { // PRQL has no such spot
		for at := range spotListItem + 1 {
			if got, ok := queryValueText(value, lang, at); ok != (at == spotListItem) {
				t.Errorf("language %d, spot %d: %q, %v", lang, at, got, ok)
			}
		}
	}
}
