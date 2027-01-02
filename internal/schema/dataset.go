package schema

// QueryField represents a query that can be either an inline string or a file reference.
// It supports both formats:
//   - Inline: "SELECT * FROM table"
//   - File reference: { "$file": "./queries/sales.sql" }
type QueryField struct {
	// Inline is the query string when specified directly.
	Inline string

	// File is the path to an external file when using $file syntax.
	File string
}

// IsEmpty returns true if the query field has no value.
func (q QueryField) IsEmpty() bool {
	return q.Inline == "" && q.File == ""
}

// HasFile returns true if the query references an external file.
func (q QueryField) HasFile() bool {
	return q.File != ""
}

// HasInline returns true if the query is specified inline.
func (q QueryField) HasInline() bool {
	return q.Inline != ""
}

// DataSetSpec represents the spec section of a DataSet manifest.
// A DataSet transforms data from DataSources using SQL or PRQL queries. It
// cannot read another DataSet.
type DataSetSpec struct {
	// Query is an SQL query string or $file reference.
	// Mutually exclusive with Prql and Source.
	Query *QueryField `yaml:"query,omitempty" json:"query,omitempty"`

	// Prql is a PRQL query string or $file reference.
	// Mutually exclusive with Query and Source.
	Prql *QueryField `yaml:"prql,omitempty" json:"prql,omitempty"`

	// Source is a direct pass-through reference to a DataSource.
	// Without Mapping, the DataSet becomes an alias without transformation.
	// Mutually exclusive with Query and Prql.
	Source *DataSourceRef `yaml:"source,omitempty" json:"source,omitempty"`

	// Dependencies lists the DataSources referenced by the query.
	// Each dependency can be a string reference or inline DataSource.
	// Inline DataSources are referenced in queries via @inline(N) syntax,
	// where N is the zero-based index in this array.
	Dependencies []DataSourceRef `yaml:"dependencies,omitempty" json:"dependencies,omitempty"`

	// Where keeps the rows of Source that match, by column. Only next to Mapping.
	Where map[string]any `yaml:"where,omitempty" json:"where,omitempty"`

	// Mapping says which column of Source fills which column of Bino, by target.
	// Needs Source, excludes Query and Prql.
	Mapping map[string]any `yaml:"mapping,omitempty" json:"mapping,omitempty"`

	// Derive declares scenario slots the CLI produces from another slot: shifted
	// back in time, as a running total or as a rolling sum. The slot must not be
	// in the query result.
	Derive map[string]DeriveDeclaration `yaml:"derive,omitempty" json:"derive,omitempty"`

	// Assert declares previous-period slots (pp1..pp4) the query supplies and
	// the CLI checks against another slot shifted back in time.
	Assert map[string]ShiftDeclaration `yaml:"assert,omitempty" json:"assert,omitempty"`

	// Period keeps the rows of one reporting period: a year as a number, a text
	// such as 2026-Q3 or "latest month", a map with ytd or with from and to, or a
	// list of these.
	Period any `yaml:"period,omitempty" json:"period,omitempty"`

	// Periods maps a name to a period. Each name gives one copy of the rows of
	// its period, with the name in the column setname.
	Periods map[string]any `yaml:"periods,omitempty" json:"periods,omitempty"`

	// Constants declares values that are the same on every row. Every key
	// becomes a `_`-prefixed column; nested keys join with `_`.
	Constants map[string]any `yaml:"constants,omitempty" json:"constants,omitempty"`
}

// ShiftDeclaration says what a previous-period slot means: the slot it is read
// from, how far back, and the period one row stands for.
type ShiftDeclaration struct {
	// From is the slot to read (ac1..ac4, pp1..pp4, fc1..fc4, pl1..pl4).
	From string `yaml:"from" json:"from"`

	// Shift is the distance back in time, "<n> <unit>" with unit day, week,
	// month, quarter or year, e.g. "1 year".
	Shift string `yaml:"shift" json:"shift"`

	// Grain is the period one row stands for: day, week, month, quarter or year.
	Grain string `yaml:"grain" json:"grain"`
}

// DeriveDeclaration says how a derived slot is made from another slot, and the
// period one row stands for. Exactly one of Shift, Cumulate and Rolling is set.
type DeriveDeclaration struct {
	// From is the slot to read (ac1..ac4, pp1..pp4, fc1..fc4, pl1..pl4). It can
	// be another derived slot.
	From string `yaml:"from" json:"from"`

	// Shift is the distance back in time, "<n> <unit>" with unit day, week,
	// month, quarter or year, e.g. "1 year". Only for pp1..pp4.
	Shift string `yaml:"shift,omitempty" json:"shift,omitempty"`

	// Cumulate is where a running total starts again: year, quarter, month or none.
	Cumulate string `yaml:"cumulate,omitempty" json:"cumulate,omitempty"`

	// Rolling is the length of the window of a rolling sum, e.g. "12 months".
	Rolling string `yaml:"rolling,omitempty" json:"rolling,omitempty"`

	// Grain is the period one row stands for: day, week, month, quarter or year.
	Grain string `yaml:"grain" json:"grain"`
}

// HasQuery returns true if a query is specified.
func (ds DataSetSpec) HasQuery() bool {
	return ds.Query != nil && !ds.Query.IsEmpty()
}

// HasPrql returns true if a PRQL query is specified.
func (ds DataSetSpec) HasPrql() bool {
	return ds.Prql != nil && !ds.Prql.IsEmpty()
}

// HasSource returns true if a direct source pass-through is specified.
func (ds DataSetSpec) HasSource() bool {
	return ds.Source != nil && !ds.Source.IsEmpty()
}

// DatasetRef represents a dataset binding that can be either:
//   - A string reference to a named DataSet document (e.g., "my_dataset")
//   - An inline DataSet definition with query and dependencies
//
// This union type enables inline DataSet definitions in component specs
// (ChartStructure, Table, etc.) while maintaining backward compatibility
// with string references.
type DatasetRef struct {
	// Ref is set when the reference is a string (named DataSet).
	Ref string

	// Inline is set when the reference is an inline DataSet definition.
	Inline *DataSetSpec
}

// IsRef returns true if this is a string reference to a named DataSet.
func (d DatasetRef) IsRef() bool {
	return d.Ref != ""
}

// IsInline returns true if this is an inline DataSet definition.
func (d DatasetRef) IsInline() bool {
	return d.Inline != nil
}

// IsEmpty returns true if the reference has no value.
func (d DatasetRef) IsEmpty() bool {
	return d.Ref == "" && d.Inline == nil
}
