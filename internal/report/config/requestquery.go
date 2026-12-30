package config

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// queryLang is the language of a text that takes values.
type queryLang int

const (
	langDuckDB   queryLang = iota // query of a DataSet
	langPostgres                  // query of a postgres_query or gateway DataSource
	langMySQL                     // query of a mysql_query DataSource
	langAlaSQL                    // filter of a component
	langPRQL                      // prql of a DataSet
)

// mysqlLike reports whether the language reads strings and comments like
// MySQL: \' does not end a string, comments do not nest, $$ is no quote.
func (q queryLang) mysqlLike() bool { return q == langMySQL || q == langAlaSQL }

var (
	decimalPattern = regexp.MustCompile(`^-?\d+(\.\d+)?$`)
	namePattern    = regexp.MustCompile(`^[\p{L}\p{M}\p{Nd} _-]*$`)
	settingPattern = regexp.MustCompile(`^(-?\d+\.\d+|[\p{L}\p{M}\p{Nd} _,-]*)$`) // a number or a list of names

	// InlineRefPattern matches @inline(N), which names an inline dependency in a query.
	InlineRefPattern = regexp.MustCompile(`@inline\((\d+)\)`)

	// specFilterPattern matches a column that sets the filter of a component.
	specFilterPattern = regexp.MustCompile(`_spec_\w+_filter`)

	// refusedInPattern matches values that the browser does not take as they are
	// in the IN of a filter, refusedListPattern those of a list.
	refusedInPattern   = regexp.MustCompile(`["\n\r\x{2028}\x{2029}]`)
	refusedListPattern = regexp.MustCompile(`["\n\r\x{2028}\x{2029}]|^ |,([^ ]|$)`)

	// dollarQuotePattern matches the start of a $tag$...$tag$ string,
	// dollarReferencePattern a tag that a value would be part of.
	dollarQuotePattern     = regexp.MustCompile(`^\$(?:[A-Za-z_\x{80}-\x{FDCF}\x{FDF0}-\x{10FFFF}][0-9A-Za-z_\x{80}-\x{FDCF}\x{FDF0}-\x{10FFFF}]*)?\$`)
	dollarReferencePattern = regexp.MustCompile(`^\$[0-9A-Za-z_\x{80}-\x{FDCF}\x{FDF0}-\x{10FFFF}]*` + markerStart)
)

// spot is what the text around a reference allows.
type spot int

const (
	spotOther      spot = iota // no string: only a number or a limited value
	spotUnclear                // inside '...' that is query text itself or is not understood: the same, but no quote
	spotLiteral                // inside '...'
	spotName                   // inside a string that is a path or a name
	spotInFilterIn             // inside '...' in the IN of a filter: as spotLiteral, but see refusedInPattern
	spotListItem               // the whole text of a '...' in the brackets of a plain IN: as spotLiteral, and the only one for a list
)

// fillQuery puts values into query text and returns the names of the request
// values that their place does not take. The author's values are part of the
// text, so they go in first. The values that their type limits come next, then
// the free ones and last the lists: each step reads the text with the values of
// the step before. A free value in it is a number or stays inside its string.
func fillQuery(text string, lang queryLang, resolve func(reference) resolvedValue) (filled string, refused []string) {
	// Also a value that is empty now must not stand next to a list in its string.
	for _, m := range markerPattern.FindAllStringIndex(text, -1) {
		isWhole := strings.HasSuffix(text[:m[0]], "'") && strings.HasPrefix(text[m[1]:], "'")
		replaceReferences(text[m[0]:m[1]], func(ref reference, raw string) string {
			if !isWhole && resolve(ref).List != nil {
				refused = append(refused, ref.name)
			}
			return raw
		})
	}
	var sent []string
	text = replaceReferences(text, func(ref reference, raw string) string {
		v := resolve(ref)
		if v.sent {
			sent = append(sent, ref.name)
		}
		if v.sent {
			return raw
		}
		return v.Text
	})
	inlineRefs := InlineRefPattern.FindAllString(text, -1)
	for step := range 3 {
		l := &queryLexer{text: text, lang: lang, setsFilter: specFilterPattern.MatchString(text)}
		l.fill = func(ref reference, raw string, at spot) string {
			v := resolve(ref)
			if v.queryStep() != step {
				return raw
			}
			if l.setsFilter && (!v.Limited || v.List != nil) {
				at = spotOther
			}
			out, ok := queryValueText(v.QueryValue, lang, at)
			if !ok {
				refused = append(refused, ref.name)
				return ""
			}
			return out
		}
		text = l.run()
	}
	// @inline(N) is rewritten in the filled text and must come from the author.
	if !slices.Equal(inlineRefs, InlineRefPattern.FindAllString(text, -1)) {
		refused = sent
	}
	return text, refused
}

// queryStep is the step of fillQuery that puts v in.
func (v QueryValue) queryStep() int {
	switch {
	case v.List != nil:
		return 2
	case v.Limited:
		return 0
	default:
		return 1
	}
}

// queryValueText is the text of a request value at a spot, or false when the
// spot does not take the value.
func queryValueText(v QueryValue, lang queryLang, at spot) (string, bool) {
	switch {
	case v.List != nil:
		items := make([]string, len(v.List))
		for i, text := range v.List {
			item, ok := queryValueText(QueryValue{Text: text, Limited: v.Limited}, lang, spotLiteral)
			if at != spotListItem || !ok || lang == langAlaSQL && refusedListPattern.MatchString(text) {
				return "", false
			}
			items[i] = item
		}
		return strings.Join(items, "','"), true
	case at == spotUnclear && strings.Contains(v.Text, "'"):
		return "", false
	case at <= spotUnclear:
		return v.Text, v.Limited || decimalPattern.MatchString(v.Text)
	case at == spotName && !v.Limited && !namePattern.MatchString(v.Text):
		return "", false
	case lang == langPRQL:
		// The query runs as (| ... |), so a "|" could end it.
		return v.Text, !strings.ContainsAny(v.Text, `'"\|`)
	case lang != langDuckDB && strings.Contains(v.Text, `\`):
		// \' does not end a string in MySQL and in the browser.
		return "", false
	case lang == langAlaSQL && at >= spotInFilterIn && !v.Limited && refusedInPattern.MatchString(v.Text):
		return "", false
	default:
		return strings.ReplaceAll(v.Text, "'", "''"), true
	}
}

// clause is the part of a statement the lexer is in.
type clause int

const (
	clauseUnknown clause = iota // a string counts as a name
	clauseTable                 // after FROM, JOIN and the like: a string is a path or a name
	clauseOn                    // the condition of a join: a comma leads back to the tables
	clauseExpr
)

var tableWords = map[string]bool{
	"FROM": true, "JOIN": true, "PIVOT": true, "UNPIVOT": true, "SUMMARIZE": true, "DESCRIBE": true, "SHOW": true, "TABLE": true,
}

var exprWords = map[string]bool{
	"SELECT": true, "WHERE": true, "GROUP": true, "HAVING": true, "ORDER": true, "LIMIT": true, "OFFSET": true, "QUALIFY": true, "WINDOW": true,
}

// noTestWords come before an IN that is no test of a value, see queryFrame.
// FOR names the columns of a PIVOT and runs over a list in [x FOR x IN ...].
var noTestWords = map[string]bool{
	"PIVOT": true, "UNPIVOT": true, "PIVOT_WIDER": true, "PIVOT_LONGER": true, "FOR": true,
}

// readWords start a statement that only reads.
var readWords = map[string]bool{
	"SELECT": true, "WITH": true, "FROM": true, "VALUES": true, "PIVOT": true, "UNPIVOT": true, "SUMMARIZE": true, "DESCRIBE": true, "SHOW": true, "TABLE": true,
}

// listState is where the lexer is in the brackets of an IN.
type listState int

const (
	listNone listState = iota // no IN, or its brackets hold more than strings and numbers
	listItem                  // an item can start
	listNext                  // after an item
)

// queryFrame is the state inside one pair of brackets.
type queryFrame struct {
	clause clause
	opaque bool // the strings are query text themselves
	start  bool // nothing was read yet
	list   listState
	// noTest is set where an IN does not compare a value: the one of a PIVOT
	// and of COLUMNS picks columns, the one of POSITION searches in a text.
	noTest bool
	strict bool // in an IN, in {...} or behind an @ of a filter, see spotInFilterIn
}

type tokenKind int

const (
	tokenOther tokenKind = iota
	tokenWord
	tokenDot
)

// queryLexer finds the spot of each reference in query text. It reads only as
// much SQL as that needs. After a construct that it does not know, or that
// dialects read differently, the rest of the text is opaque.
type queryLexer struct {
	text string
	lang queryLang
	fill func(ref reference, raw string, at spot) string

	pos    int
	out    strings.Builder
	frames []queryFrame
	opaque bool

	setsFilter bool // the strings can be filter text for the browser too
	isSetup    bool // the statement does not read, up to its ";" the strings are unclear

	prev  tokenKind // the last token, without spaces and comments
	words [2]string // the last words in a row, the latest first
	isIn  bool      // the last token is the keyword IN
}

func (l *queryLexer) run() string {
	if l.lang == langPRQL {
		l.runPRQL()
		return l.out.String()
	}
	l.startStatement()
	for l.pos < len(l.text) {
		l.next()
	}
	return l.out.String()
}

func (l *queryLexer) startStatement() {
	first := queryFrame{start: true}
	if l.lang != langDuckDB {
		first.clause = clauseExpr
	}
	l.frames = []queryFrame{first}
	l.isSetup = false
}

func (l *queryLexer) frame() *queryFrame { return &l.frames[len(l.frames)-1] }

// emit copies the text up to end and fills its references.
func (l *queryLexer) emit(end int, at spot) {
	for text := l.text[l.pos:end]; text != ""; {
		m := markerPattern.FindStringIndex(text)
		if m == nil {
			l.out.WriteString(text)
			break
		}
		l.out.WriteString(text[:m[0]])
		value := replaceReferences(text[m[0]:m[1]], func(ref reference, raw string) string { return l.fill(ref, raw, at) })
		if at <= spotUnclear && strings.HasPrefix(value, "-") && strings.HasSuffix(l.out.String(), "-") {
			l.out.WriteByte(' ') // "--" starts a comment
		}
		l.out.WriteString(value)
		text = text[m[1]:]
	}
	l.pos = end
}

// skip reads the spaces and comments at pos and reports whether there were any.
func (l *queryLexer) skip() bool {
	for start := l.pos; ; {
		rest := l.text[l.pos:]
		switch {
		case spaceLen(rest) > 0:
			l.emit(l.pos+spaceLen(rest), spotOther)
		case strings.HasPrefix(rest, "--"), strings.HasPrefix(rest, "#") && l.lang == langMySQL:
			l.lineComment(rest)
		case strings.HasPrefix(rest, "/*"):
			l.blockComment(rest)
		default:
			return l.pos > start
		}
	}
}

func (l *queryLexer) next() {
	if l.skip() {
		return
	}
	rest := l.text[l.pos:]
	isIn, list := l.isIn, l.frame().list
	l.isIn, l.frame().list = false, listNone // the tokens of a list set it again
	switch c := rest[0]; {
	case c == '"':
		l.quotedName(rest, `"`)
		return
	case c == '`':
		l.quotedName(rest, "`")
		return
	case c == '[' && l.lang == langAlaSQL:
		l.quotedName(rest, "]")
		return
	case isWordStart(rest):
		l.word(rest)
		return
	case strings.HasPrefix(rest, markerStart):
		l.reference(rest)
	case c == '\'':
		l.literal(rest, list)
	case c == '$':
		l.dollar(rest)
	case strings.IndexByte("([{", c) >= 0:
		l.open(isIn && c == '(')
		return
	case strings.IndexByte(")]}", c) >= 0:
		if len(l.frames) == 1 {
			l.opaque = true
		} else {
			l.frames = l.frames[:len(l.frames)-1]
		}
		l.emit(l.pos+1, spotOther)
	case c == ';':
		l.emit(l.pos+1, spotOther)
		l.startStatement()
		l.prev = tokenOther
		return
	case c == '.':
		l.emit(l.pos+1, spotOther)
		l.prev = tokenDot
		return
	case c >= '0' && c <= '9':
		// Letters behind a number count as a word: some dialects read 1FROM as two tokens.
		digits := strings.TrimLeft(rest, "0123456789_.")
		l.emit(len(l.text)-len(digits), spotOther)
		if list == listItem {
			l.frame().list = listNext
		}
	default:
		if f := l.frame(); c == ',' && f.clause == clauseOn {
			f.clause = clauseTable
		}
		isSign := c == '-' && len(rest) > 1 && rest[1] >= '0' && rest[1] <= '9'
		if c == ',' && list == listNext || isSign && list == listItem {
			l.frame().list = listItem
		}
		l.opaque = l.opaque || c == '#' && l.lang == langAlaSQL
		l.frame().strict = l.frame().strict || c == '@' && l.lang == langAlaSQL
		l.emit(l.pos+1, spotOther)
	}
	l.prev = tokenOther
	l.frame().start = false
}

// reference fills a reference that is not inside a string.
func (l *queryLexer) reference(rest string) {
	marker := markerPattern.FindString(rest)
	if marker == "" || !strings.HasPrefix(rest, marker) {
		marker = markerStart
	}
	l.emit(l.pos+len(marker), spotOther)
}

func (l *queryLexer) lineComment(rest string) {
	comment, _, _ := strings.Cut(rest, "\n")
	// A single \r ends a comment in some dialects, and MySQL wants a space after "--".
	body, isDash := strings.CutPrefix(strings.TrimSuffix(comment, "\r"), "--")
	if strings.Contains(body, "\r") || l.lang.mysqlLike() && isDash && body != "" && body[0] != ' ' && body[0] != '\t' {
		l.opaque = true
	}
	l.emit(l.pos+len(comment), spotOther)
}

func (l *queryLexer) blockComment(rest string) {
	depth, end := 1, 2
	for depth > 0 && end < len(rest) {
		switch {
		case strings.HasPrefix(rest[end:], "/*"):
			depth++
			end += 2
			l.opaque = l.opaque || l.lang.mysqlLike() // nested in some dialects only
		case strings.HasPrefix(rest[end:], "*/"):
			depth--
			end += 2
		default:
			end++
		}
	}
	// MySQL runs the text of /*! ... */.
	if l.lang.mysqlLike() && strings.HasPrefix(rest, "/*!") {
		l.opaque = true
	}
	l.emit(l.pos+end, spotOther)
}

// quotedName reads a name in quotes.
func (l *queryLexer) quotedName(rest, stop string) {
	name, _, closed := strings.Cut(rest[1:], stop)
	end := l.pos + 1 + len(name)
	if closed {
		end++
	}
	switch {
	case !closed,
		stop == `"` && l.lang.mysqlLike() && strings.Contains(name, `\`), // a string with escapes
		stop == "`" && l.lang == langAlaSQL && name == "",                // ``...`` is JavaScript
		stop == "`" && !l.lang.mysqlLike():                               // no quote in DuckDB and PostgreSQL
		l.opaque = true
	default:
	}
	l.emit(end, spotOther)
	l.pushWord(`"` + name)
}

// pushWord remembers a word. A name in quotes starts with a quote.
func (l *queryLexer) pushWord(word string) {
	if l.prev != tokenWord {
		l.words[0] = ""
	}
	l.words = [2]string{strings.ToUpper(word), l.words[0]}
	l.prev = tokenWord
	l.frame().start = false
}

func (l *queryLexer) word(rest string) {
	end := strings.IndexFunc(rest, func(r rune) bool { return !isWordRune(r) && r != '$' })
	if end < 0 {
		end = len(rest)
	}
	word := strings.ToUpper(rest[:end])
	// Next to a reference the word is only a part of a longer one.
	partial := strings.HasPrefix(rest[end:], markerStart) || strings.HasSuffix(l.text[:l.pos], markerEnd)
	left, _ := utf8.DecodeLastRuneInString(l.text[:l.pos]) // a digit, as in 1IN
	l.emit(l.pos+end, spotOther)

	f := l.frame()
	f.noTest = f.noTest || noTestWords[word] && l.prev != tokenDot
	switch before := l.words; {
	case strings.Contains(word, "$"):
		l.opaque = true
	case l.prev == tokenDot:
		// the name of a column or a table
	case word == "EXECUTE", word == "EXEC", word == "PREPARE":
		l.opaque = true
	case l.lang == langDuckDB && len(l.frames) == 1 && f.start && (word == "SET" || word == "LOAD" || word == "INSTALL"):
		l.isSetup = true
	case l.lang == langDuckDB && len(l.frames) == 1 && f.start && !readWords[word]:
		l.opaque = true
	case word == "FROM" && l.prev == tokenWord && before[0] == "DISTINCT" && (before[1] == "IS" || before[1] == "NOT"):
		// IS DISTINCT FROM compares two values
	case tableWords[word], word == "DESC" && f.start:
		f.clause = clauseTable
	case word == "VALUES" && f.start && strings.HasPrefix(strings.TrimLeftFunc(rest[end:], isSpace), "("):
		f.clause = clauseExpr
	case word == "UNION", word == "INTERSECT", word == "EXCEPT":
		f.clause = clauseUnknown
	case partial, l.prev == tokenWord && before[0] == "AS":
		// a longer word or an alias, not a keyword
	case word == "ON" && f.clause == clauseTable:
		f.clause = clauseOn
	case word == "IN":
		l.isIn = !f.noTest && !isWordRune(left)
	case exprWords[word]:
		f.clause = clauseExpr
		if word == "SELECT" || word == "WHERE" || word == "HAVING" {
			f.noTest = false
		}
	default:
	}
	l.pushWord(word)
}

// open reads an opening bracket. isList is set for the one of a plain IN.
func (l *queryLexer) open(isList bool) {
	inner := *l.frame()
	l.frame().start = false
	inner.start = true
	inner.list = listNone
	if isList {
		inner.list = listItem
	}
	if inner.clause == clauseOn {
		inner.clause = clauseExpr
	}
	inner.strict = inner.strict || l.lang == langAlaSQL && (l.text[l.pos] == '{' || l.prev == tokenWord && l.words[0] == "IN")
	if l.prev == tokenWord {
		inner.opaque = inner.opaque || runsText(l.words[0])
		inner.noTest = inner.noTest || l.words[0] == "POSITION" || l.words[0] == "COLUMNS"
	}
	l.emit(l.pos+1, spotOther)
	l.frames = append(l.frames, inner)
	l.prev = tokenOther
}

// runsText reports whether the function name runs its strings as a query, like
// query('...') and postgres_query(db, '...'). An unknown one with QUERY in the
// name counts too.
func runsText(name string) bool {
	name = strings.TrimPrefix(name, `"`)
	switch {
	case name == "QUERY_TABLE", name == "QUERYTREE", strings.HasSuffix(name, "TSQUERY"):
		return false
	case name == "TS_STAT", name == "TS_REWRITE", name == "XPATH_TABLE", strings.HasPrefix(name, "CROSSTAB"):
		return true
	default:
		return strings.Contains(name, "QUERY") || strings.Contains(name, "EXECUTE") || strings.Contains(name, "DBLINK")
	}
}

func (l *queryLexer) dollar(rest string) {
	tag := dollarQuotePattern.FindString(rest)
	end := 1
	switch {
	case tag != "" && !l.lang.mysqlLike():
		end = len(rest)
		if i := strings.Index(rest[len(tag):], tag); i >= 0 {
			end = len(tag) + i + len(tag)
		}
	case tag != "", dollarReferencePattern.MatchString(rest):
		l.opaque = true
	default:
	}
	l.emit(l.pos+end, spotOther)
}

// literal reads a '...'. list is the state of the brackets in front of it.
func (l *queryLexer) literal(rest string, list listState) {
	before, _ := utf8.DecodeLastRuneInString(l.text[:l.pos])
	prefixed := isWordRune(before) || before == '&' || strings.HasSuffix(l.text[:l.pos], markerEnd)
	escapes := prefixed && l.prev == tokenWord && l.words[0] == "E" && !l.lang.mysqlLike()

	end, closed := literalEnd(rest, escapes)
	l.opaque = l.opaque || !closed
	if l.lang.mysqlLike() && strings.Contains(rest[:end], `\`) {
		// MySQL can run with and without escapes. An escape must not reach into a value.
		other, _ := literalEnd(rest, true)
		l.opaque = l.opaque || l.lang == langAlaSQL || other != end || strings.Contains(rest[:end], `\`+markerStart)
	}

	f := l.frame()
	at := spotLiteral
	switch {
	case prefixed || l.opaque || l.isSetup || f.opaque,
		l.setsFilter && strings.Contains(rest[1:end], "''"): // a string in the filter text
		at = spotUnclear
	case f.clause == clauseTable || f.clause == clauseUnknown:
		at = spotName
	case list == listItem && isMarker(rest[1:end-1]) && l.endsItem(l.pos+end):
		at = spotListItem
	case f.strict:
		at = spotInFilterIn
	default:
	}
	if list == listItem {
		f.list = listNext
	}
	l.emit(l.pos+end, at)
	// In PostgreSQL the next string continues this one, with its escapes.
	if escapes && l.lang == langPostgres && strings.HasPrefix(strings.TrimLeftFunc(l.text[l.pos:], isSpace), "'") {
		l.opaque = true
	}
}

// isMarker reports whether text is one marker and nothing else.
func isMarker(text string) bool { return text != "" && markerPattern.FindString(text) == text }

// endsItem reports whether the next token from pos on is a "," or a ")".
func (l *queryLexer) endsItem(pos int) bool {
	ahead := &queryLexer{text: l.text, lang: l.lang, pos: pos, fill: func(_ reference, raw string, _ spot) string { return raw }}
	ahead.skip()
	return !ahead.opaque && (strings.HasPrefix(ahead.text[ahead.pos:], ",") || strings.HasPrefix(ahead.text[ahead.pos:], ")"))
}

// literalEnd returns the end of the '...' that s starts with, with or without
// \ as an escape.
func literalEnd(s string, escapes bool) (end int, closed bool) {
	end = 1
	for !closed && end < len(s) {
		switch {
		case escapes && s[end] == '\\':
			end = min(end+2, len(s))
		case strings.HasPrefix(s[end:], "''"):
			end += 2
		default:
			closed = s[end] == '\''
			end++
		}
	}
	return end, closed
}

// isSpace reports whether DuckDB reads r as a space.
func isSpace(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune("\u200B\u2060\uFEFF", r) }

// spaceLen is the length of the space that s starts with, or 0.
func spaceLen(s string) int {
	if r, size := utf8.DecodeRuneInString(s); isSpace(r) {
		return size
	}
	return 0
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsDigit(r) || isWordStart(string(r))
}

// isWordStart reports whether s starts with a letter that can start a name.
func isWordStart(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
		r >= utf8.RuneSelf && r != utf8.RuneError && !isSpace(r) && !strings.ContainsRune(markerRunes, r)
}

// prqlValueWords start a PRQL step whose strings are values.
var prqlValueWords = map[string]bool{
	"filter": true, "derive": true, "select": true, "aggregate": true, "group": true, "sort": true, "take": true, "window": true,
}

// runPRQL reads PRQL. A string in a step that starts with one of
// prqlValueWords is a value, any other string counts as a name. A step can go
// on over more lines inside brackets, the brackets of group and window hold
// steps of their own.
func (l *queryLexer) runPRQL() {
	start, values, steps := true, false, false
	outer := []bool{false} // values for a new line, by bracket
	for l.pos < len(l.text) {
		rest := l.text[l.pos:]
		switch c := rest[0]; {
		case strings.HasPrefix(rest, "||"):
			l.emit(l.pos+2, spotOther)
		case c == '\n' || c == '\r' || c == '|':
			start, values = true, outer[len(outer)-1]
			l.emit(l.pos+1, spotOther)
		case strings.IndexByte("([{", c) >= 0:
			outer = append(outer, values && !steps)
			l.emit(l.pos+1, spotOther)
		case strings.IndexByte(")]}", c) >= 0:
			if len(outer) > 1 {
				values = outer[len(outer)-1]
				outer = outer[:len(outer)-1]
			}
			l.emit(l.pos+1, spotOther)
		case c == '#':
			comment, _, _ := strings.Cut(rest, "\n")
			l.opaque = l.opaque || strings.Contains(strings.TrimSuffix(comment, "\r"), "\r")
			l.emit(l.pos+len(comment), spotOther)
		case c == '\'' || c == '"':
			l.prqlString(rest, values)
			start = false
		case c == '`':
			name, _, closed := strings.Cut(rest[1:], "`")
			l.opaque = l.opaque || !closed
			l.emit(min(l.pos+len(name)+2, len(l.text)), spotOther)
			start = false
		case strings.HasPrefix(rest, markerStart):
			l.reference(rest)
			start = false
		case isWordStart(rest):
			end := strings.IndexFunc(rest, func(r rune) bool { return !isWordRune(r) })
			if end < 0 {
				end = len(rest)
			}
			word := rest[:end]
			if start {
				values = values || prqlValueWords[word]
				steps = word == "group" || word == "window"
			}
			if word == "from" || word == "join" || word == "append" || strings.HasPrefix(word, "read_") {
				values = false
			}
			start = false
			l.emit(l.pos+end, spotOther)
		default:
			l.emit(l.pos+1, spotOther)
		}
	}
}

func (l *queryLexer) prqlString(rest string, value bool) {
	before, _ := utf8.DecodeLastRuneInString(l.text[:l.pos])
	prefixed := isWordRune(before) || strings.HasSuffix(l.text[:l.pos], markerEnd)
	end, closed := 1, false
	for !closed && end < len(rest) {
		if rest[end] == '\\' {
			end = min(end+2, len(rest))
			continue
		}
		closed = rest[end] == rest[0]
		end++
	}
	// Three quotes start a string over more lines.
	if !closed || strings.HasPrefix(rest, strings.Repeat(rest[:1], 3)) {
		l.opaque = true
	}
	at := spotName
	switch {
	case prefixed || l.opaque:
		at = spotOther
	case value:
		at = spotLiteral
	default:
	}
	l.emit(l.pos+end, at)
}
