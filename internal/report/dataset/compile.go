package dataset

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/datasource"
	reportspec "bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// ViewPrefix starts the name of every view the CLI creates while executing a
// dataset. DataSource and DataSet names must not start with it (see the
// reserved-name-prefix lint rule and the check in executeDataSets).
const ViewPrefix = "_bino_ds_"

// DeriveDeclaration and ShiftDeclaration are the derive and the assert entry of
// a DataSet spec.
type (
	DeriveDeclaration = reportspec.DeriveDeclaration
	ShiftDeclaration  = reportspec.ShiftDeclaration
)

// Compiled is the executable form of a DataSet: the statements to run first
// and the final SELECT. Setup is empty for SQL and source datasets without
// derive/assert, so their query text is exactly what runs today.
type Compiled struct {
	// Setup holds statements to run before Query, in order: the table with the
	// rows of a mapping, the view that materializes the author's query, one view
	// per intermediate derive layer and the macros that the layers call.
	Setup []string
	// Query is the final SELECT.
	Query string
	// Prql reports that the prql extension must be loaded before Setup and Query run.
	Prql bool
	// View is the name of the base view when Setup is non-empty.
	View string
	// Derive and Assert are the validated declarations, keyed by slot.
	Derive map[string]DeriveDeclaration
	Assert map[string]ShiftDeclaration
	// Constants are the columns spec.constants adds to every row after the
	// query has run (see StampConstants).
	Constants []Constant
	// mapping is set when Bino writes the query, see mappingcheck.go.
	mapping *mappingSQL
	// table gets the rows of a mapping, see loadMapping. Drop it after the query
	// in a session that stays.
	table string
}

// Texts returns the SQL of the DataSet without the macros that Bino adds.
func (c Compiled) Texts() []string {
	texts := []string{c.Query}
	for _, stmt := range c.Setup {
		if !strings.HasPrefix(stmt, "CREATE OR REPLACE MACRO ") {
			texts = append(texts, stmt)
		}
	}
	return texts
}

// Declares reports whether the dataset declares any derived or asserted slot.
func (c Compiled) Declares() bool {
	return len(c.Derive) > 0 || len(c.Assert) > 0
}

var (
	slotNames = func() map[string]bool {
		m := map[string]bool{}
		for _, c := range standardColumns {
			if c.Group == "Measures" {
				m[c.Name] = true
			}
		}
		return m
	}()
	shiftPattern = regexp.MustCompile(`^[1-9]\d* (day|week|month|quarter|year)$`)
	grains       = map[string]bool{"day": true, "week": true, "month": true, "quarter": true, "year": true}
)

// The datasource package asks which SQL a DataSet runs, to fetch only the
// gateway sources that are read.
func init() {
	datasource.DataSetTexts = func(doc config.Document) ([]string, error) {
		c, err := Compile(doc)
		if err != nil {
			return nil, err
		}
		return c.Texts(), nil
	}
}

// Compile resolves a DataSet document into the statements that produce its rows.
//
//   - spec.mapping       -> the SELECT that fills our columns from the source,
//     see mappingSQL
//   - spec.source        -> SELECT * FROM "<source>"
//   - spec.query / prql  -> inline text or the $file contents, read relative to
//     the manifest's directory; @inline(N) references are rewritten
//
// PRQL is always materialized as a view in the prql extension's delimited form,
// CREATE OR REPLACE VIEW ... AS (| <prql> |), because bare PRQL cannot be used
// as a subquery. With derive/assert declared the author's query becomes a view
// too, and the final query wraps it in one call per derived slot: bino_shift,
// bino_cum or bino_rolling. A period is the last layer, so derive and assert see every row.
// Nothing the author typed is interpolated into generated text: slot names come
// from a closed set, shift, cumulate, rolling, grain and period are validated against fixed
// patterns, the name of a period is a quoted text, and the view name is chosen
// here. The names and values of a mapping are quoted too.
func Compile(doc config.Document) (Compiled, error) {
	spec, err := parseDataSetSpec(doc.Raw)
	if err != nil {
		return Compiled{}, fmt.Errorf("parse dataset spec: %w", err)
	}
	return compileSpec(doc, spec)
}

func compileSpec(doc config.Document, spec dataSetSpec) (Compiled, error) {
	baseDir := filepath.Dir(doc.File)

	constants, err := FlattenConstants(spec.Constants)
	if err != nil {
		return Compiled{}, err
	}

	var (
		query   string
		mapping *mappingSQL
	)
	prql, mapped := false, spec.maps()
	switch {
	case mapped:
		q, err := mappingOf(spec)
		if err != nil {
			return Compiled{}, err
		}
		mapping, query = &q, q.statement(q.sortsByIndex(constants))
	case spec.Source != "":
		query = fmt.Sprintf("SELECT * FROM %q", spec.Source)
	case !spec.Prql.IsEmpty():
		prql = true
		query, err = spec.Prql.ResolveQuery(baseDir)
		if err != nil {
			return Compiled{}, fmt.Errorf("resolve prql: %w", err)
		}
	default:
		query, err = spec.Query.ResolveQuery(baseDir)
		if err != nil {
			return Compiled{}, fmt.Errorf("resolve query: %w", err)
		}
	}
	if query == "" {
		return Compiled{}, fmt.Errorf("no query, prql, or source specified")
	}

	if !mapped && HasInlineRefs(query) {
		query, err = RewriteInlineRefs(query, spec.Dependencies)
		if err != nil {
			return Compiled{}, fmt.Errorf("rewrite inline refs: %w", err)
		}
	}

	if err := validateDeclarations(spec.Derive, spec.Assert); err != nil {
		return Compiled{}, err
	}

	copies, err := periodCopies(spec)
	if err != nil {
		return Compiled{}, err
	}

	c := Compiled{Query: query, Prql: prql, Derive: spec.Derive, Assert: spec.Assert, Constants: constants, mapping: mapping}
	if mapped {
		// A document name has no space, so no view has the name of the table.
		c.table = ViewPrefix + doc.Name + " mapping"
	}
	if !prql && !c.Declares() && len(copies) == 0 {
		return c, nil
	}

	c.View = ViewPrefix + doc.Name
	if mapped {
		// Every layer reads the rows again, and a database can give them in another
		// order then, so a category could get two numbers.
		c.Setup = append(c.Setup, fmt.Sprintf("CREATE OR REPLACE TABLE %s AS (%s)", quoteIdent(c.table), query))
		query = "SELECT * FROM " + quoteIdent(c.table)
	}
	if prql {
		body := strings.TrimRight(strings.TrimSpace(query), "; \t\r\n")
		c.Setup = append(c.Setup, fmt.Sprintf("CREATE OR REPLACE VIEW %q AS (| %s |)", c.View, body))
	} else {
		if body := strings.TrimSpace(query); strings.HasSuffix(body, ";") {
			query = strings.TrimRight(body, "; \t\r\n")
		}
		if last := query[strings.LastIndex(query, "\n")+1:]; strings.Contains(last, "--") {
			query += "\n" // a comment must not take the closing bracket
		}
		c.Setup = append(c.Setup, fmt.Sprintf("CREATE OR REPLACE VIEW %q AS (%s)", c.View, query))
	}
	c.Query = fmt.Sprintf("SELECT * FROM %q", c.View)

	// One layer per derived slot, after the slot it reads. Every layer but the
	// last becomes a view (a macro argument must be a name); the last is the query,
	// unless a period reads it.
	prev := c.View
	for _, slot := range sortedSlots(c.Assert) {
		if _, macro := c.shiftMacro(slot); macro != "" {
			c.Setup = append(c.Setup, macro)
		}
	}
	slots, _ := reportspec.DeriveOrder(c.Derive)
	for i, slot := range slots {
		macro, layer := c.deriveLayer(slot, prev)
		if macro != "" {
			c.Setup = append(c.Setup, macro)
		}
		if i == len(slots)-1 && len(copies) == 0 {
			c.Query = layer
			break
		}
		name := c.View + "__" + slot
		c.Setup = append(c.Setup, fmt.Sprintf("CREATE OR REPLACE VIEW %q AS (%s)", name, layer))
		prev = name
	}
	if len(copies) > 0 {
		c.Query = periodQuerySQL(prev, copies)
	}
	return c, nil
}

// deriveLayer returns the query that adds slot to the rows of the view prev, and
// the statement for the macro it calls, which is empty when each session has it.
func (c Compiled) deriveLayer(slot, prev string) (macro, layer string) {
	d := c.Derive[slot]
	name, macro := c.shiftMacro(slot)
	column, length := shiftColumn, d.Shift
	switch {
	case d.Cumulate != "":
		name, macro = duckdb.SlotCumMacro(slot)
		column, length = cumColumn, d.Cumulate
	case d.Rolling != "":
		name, macro = duckdb.SlotRollingMacro(slot)
		column, length = rollingColumn, d.Rolling
	}
	return macro, fmt.Sprintf("SELECT * EXCLUDE (%[1]s), %[1]s AS %[2]s FROM %[3]s('%[4]s', '%[5]s', '%[6]s', '%[7]s')",
		column, slot, name, prev, d.From, length, d.Grain)
}

// shiftMacro returns the copy of bino_shift for slot, and the statement for it
// when the session does not have it. Without a sum, the periods are those in
// the zone of the machine, as they always were.
func (c Compiled) shiftMacro(slot string) (name, create string) {
	if reportspec.AddsUp(c.Derive) {
		return duckdb.SlotUTCShiftMacro(slot)
	}
	return duckdb.SlotShiftMacro(slot), ""
}

// day is the SQL for the day of a row in the checks, as the macros cut it.
func (c Compiled) day() string {
	if reportspec.AddsUp(c.Derive) {
		return duckdb.UTCDaySQL(`"date"`)
	}
	return `"date"::DATE`
}

// The columns that bino_shift, bino_cum and bino_rolling add.
const (
	shiftColumn   = "shifted"
	cumColumn     = "cum"
	rollingColumn = "rolled"
)

func validateDeclarations(derive map[string]DeriveDeclaration, assert map[string]ShiftDeclaration) error {
	if errs := reportspec.CheckDerive(derive); len(errs) > 0 {
		return errs[0]
	}
	for _, slot := range sortedSlots(assert) {
		d := assert[slot]
		if !strings.HasPrefix(slot, "pp") || !slotNames[slot] {
			return fmt.Errorf("assert: %q is not a previous-period slot (pp1..pp4)", slot)
		}
		if !slotNames[d.From] {
			return fmt.Errorf("assert %s: from %q is not a scenario slot", slot, d.From)
		}
		if !shiftPattern.MatchString(d.Shift) {
			return fmt.Errorf("assert %s: shift %q must be '<n> <day|week|month|quarter|year>'", slot, d.Shift)
		}
		if !grains[d.Grain] {
			return fmt.Errorf("assert %s: grain %q must be one of day, week, month, quarter, year", slot, d.Grain)
		}
	}
	for _, slot := range sortedSlots(derive) {
		if _, ok := assert[slot]; ok {
			return fmt.Errorf("slot %s declared in both derive and assert", slot)
		}
	}
	return nil
}

func sortedSlots[D any](m map[string]D) []string {
	return slices.Sorted(maps.Keys(m))
}

// LimitQuery wraps a compiled query so that at most limit rows are returned.
// A trailing semicolon is stripped so the text can be used as a subquery.
func LimitQuery(query string, limit int) string {
	body := strings.TrimRight(strings.TrimSpace(query), "; \t\r\n")
	return fmt.Sprintf("SELECT * FROM (%s) AS _q LIMIT %d", body, limit)
}

// NeedsPrql reports whether any DataSet document uses a PRQL query.
func NeedsPrql(docs []config.Document) bool {
	for _, doc := range docs {
		if doc.Kind != "DataSet" {
			continue
		}
		spec, err := parseDataSetSpec(doc.Raw)
		if err != nil {
			continue
		}
		if !spec.Prql.IsEmpty() {
			return true
		}
	}
	return false
}

// RunSetup executes the compiled setup statements on the session, for a question
// about the columns. Of a mapping without a setup it checks only what needs no
// row, so the question stays cheap.
func RunSetup(ctx context.Context, session *duckdb.Session, c Compiled) error {
	if c.mapping != nil && len(c.Setup) == 0 {
		if _, err := checkMappingColumns(ctx, session, c.mapping); err != nil {
			return fmt.Errorf("check: %w", err)
		}
		return nil
	}
	_, err := RunRowsSetup(ctx, session, &c)
	return err
}

// RunRowsSetup is RunSetup for a question about the rows. It checks all cells of
// a mapping and returns the warnings about its source. Query can read the rows from
// a table then, so call DropRows after it in a session that stays.
func RunRowsSetup(ctx context.Context, session *duckdb.Session, c *Compiled) (warnings []string, err error) {
	notes, err := c.setupRows(ctx, session, 0, func(stmt string) error {
		session.LogQuery(stmt)
		_, err := session.DB().ExecContext(ctx, stmt)
		return err
	})
	if len(notes) > 0 {
		warnings = noteTexts(notes)
	}
	return warnings, err
}

// DropRows drops the table that RunRowsSetup has made for Query. The one that a
// view reads stays: another question can use the view.
func (c *Compiled) DropRows(ctx context.Context, session *duckdb.Session) error {
	if c.table == "" || len(c.Setup) > 0 {
		return nil
	}
	return dropTable(ctx, session, c.table)
}

func dropTable(ctx context.Context, session *duckdb.Session, name string) error {
	_, err := session.DB().ExecContext(context.WithoutCancel(ctx), "DROP TABLE IF EXISTS "+quoteIdent(name))
	return err
}

// setupRows loads a mapping and runs the setup with exec. limit is the longest
// time that ctx gives, for the errors.
func (c *Compiled) setupRows(ctx context.Context, session *duckdb.Session, limit time.Duration, exec func(stmt string) error) (notes []mappingNote, err error) {
	fault := func(step string, err error) error {
		return fmt.Errorf("%s: %w", step, datasource.DescribeQueryLimitError(ctx, err, limit))
	}
	if c.mapping != nil {
		copies := datasource.CopyHelps(ctx, session, c.mapping.source)
		if copies {
			loaded := *c
			notes, err = loaded.loadMapping(ctx, session, exec, fault)
			if err == nil {
				*c = loaded
			}
			// A source of an unknown size can be too big for a copy.
			copies = err == nil || ctx.Err() != nil || !strings.Contains(err.Error(), "Out of Memory Error: ")
		}
		if !copies {
			if notes, err = checkMappingData(ctx, session, c.mapping); err != nil {
				err = fault("check", err)
			}
		}
		if err != nil {
			return nil, err
		}
	}
	for _, stmt := range c.Setup {
		if err := exec(stmt); err != nil {
			return nil, fault("setup", err)
		}
	}
	return notes, nil
}

// mappingRuns numbers the tables of the mappings. Sessions are shared, and two
// questions about a DataSet can come at the same time.
var mappingRuns atomic.Int64

// copySlots lets one copy be in memory at a time in this process. DuckDB makes it
// with all threads, and two of them can need more than a small container has.
var copySlots = make(chan struct{}, 1)

// loadMapping reads the source of a mapping once, into a table. The checks and the
// mapping read this copy, so they see the same rows, and DuckDB uses all threads.
// The copy is gone when the result is in c.table, from where c reads it then.
func (c *Compiled) loadMapping(ctx context.Context, session *duckdb.Session, exec func(stmt string) error, fault func(step string, err error) error) (notes []mappingNote, err error) {
	q := *c.mapping
	columns, err := checkMappingColumns(ctx, session, &q)
	if err != nil {
		return nil, fault("check", err)
	}
	if columns == nil {
		return nil, nil // the query reports a source that cannot be read
	}
	select {
	case copySlots <- struct{}{}:
		defer func() { <-copySlots }()
	case <-ctx.Done():
		return nil, fault("check", ctx.Err())
	}
	run := mappingRuns.Add(1)
	q.copied = fmt.Sprintf("%s source %d", c.table, run)
	defer func() {
		if dropErr := dropTable(ctx, session, q.copied); err == nil {
			err = dropErr
		}
	}()
	notes, err = checkMappingRows(ctx, session, &q, columns, func() error {
		return exec(fmt.Sprintf("CREATE TABLE %s AS (%s)", quoteIdent(q.copied), q.copySQL()))
	})
	if err != nil {
		return nil, fault("check", err)
	}
	step := "setup"
	if len(c.Setup) == 0 {
		step, c.table = "query", fmt.Sprintf("%s %d", c.table, run)
	}
	if err := exec(fmt.Sprintf("CREATE OR REPLACE TABLE %s AS (%s)", quoteIdent(c.table), q.statement(q.sortsByIndex(c.Constants)))); err != nil {
		return nil, fault(step, err)
	}
	if len(c.Setup) == 0 {
		c.Query = "SELECT * FROM " + quoteIdent(c.table)
	} else {
		c.Setup = c.Setup[1:] // it makes the same table from the source
	}
	return notes, nil
}

// RegisterDataSetViews compiles every DataSet document and runs its setup, so
// a long-lived session holds the views a compiled query refers to. Failures
// are returned as warnings; the other datasets are still registered.
func RegisterDataSetViews(ctx context.Context, session *duckdb.Session, docs []config.Document) []Warning {
	var warnings []Warning
	for _, doc := range docs {
		if doc.Kind != "DataSet" {
			continue
		}
		c, err := Compile(doc)
		if err != nil {
			warnings = append(warnings, Warning{DataSet: doc.Name, Message: err.Error()})
			continue
		}
		if err := RunSetup(ctx, session, c); err != nil {
			warnings = append(warnings, Warning{DataSet: doc.Name, Message: err.Error()})
		}
	}
	return warnings
}
