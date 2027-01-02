package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/spec"
	"bino.bi/bino/pkg/duckdb"
)

// mappingFlags returns the where and the mapping of the --where and --map flags.
// Each flag is an entry as in the manifest. Without --map there is no mapping.
func mappingFlags(source string, whereFlags, mapFlags []string) (where, mapping map[string]any, err error) {
	switch {
	case len(mapFlags) == 0 && len(whereFlags) > 0:
		return nil, nil, fmt.Errorf("--where needs --map")
	case len(mapFlags) == 0:
		return nil, nil, nil
	case source == "":
		return nil, nil, fmt.Errorf("--map needs --source, the DataSource of the mapping")
	}
	entries := func(flag string, texts []string) (*yaml.Node, error) {
		all := &yaml.Node{Kind: yaml.MappingNode}
		for _, text := range texts {
			var doc yaml.Node
			if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
				return nil, fmt.Errorf("%s %q: %w", flag, text, err)
			}
			if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
				return nil, fmt.Errorf("%s %q is no entry of a manifest, write for example 'category: Region' with a space after the colon", flag, text)
			}
			all.Content = append(all.Content, doc.Content[0].Content...)
		}
		return all, nil
	}
	whereNode, err := entries("--where", whereFlags)
	if err != nil {
		return nil, nil, err
	}
	mapNode, err := entries("--map", mapFlags)
	if err != nil {
		return nil, nil, err
	}
	// As part of a DataSet the values keep the text of the author: 0400 is not 256.
	name := func(text string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: text} }
	root := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{name("kind"), name("DataSet"), name("spec"),
		{Kind: yaml.MappingNode, Content: []*yaml.Node{name("where"), whereNode, name("mapping"), mapNode}}}}
	spec.MappingTexts(root, func(string) bool { return false })
	var doc struct {
		Spec struct {
			Where   map[string]any `yaml:"where"`
			Mapping map[string]any `yaml:"mapping"`
		} `yaml:"spec"`
	}
	if err := root.Decode(&doc); err != nil {
		return nil, nil, fmt.Errorf("--map: %w", err)
	}
	if len(whereFlags) > 0 {
		where = doc.Spec.Where
	}
	return where, doc.Spec.Mapping, nil
}

// onSource calls read with a session that has the view of a DataSource of the
// project.
func onSource(ctx context.Context, workdir, name string, read func(session *duckdb.Session) error) error {
	docs, err := config.LoadDirWithOptions(ctx, workdir, config.LoadOptions{Lenient: true})
	if err != nil {
		return err
	}
	docs, ambiguous := config.ResolveForIntrospection(docs)
	if err := ambiguous.Lookup(docs, "$"+name); err != nil {
		return err
	}
	docs = slices.DeleteFunc(docs, func(d config.Document) bool {
		return d.Kind != "ConnectionSecret" && (d.Kind != "DataSource" || d.Name != name)
	})
	if !slices.ContainsFunc(docs, func(d config.Document) bool { return d.Kind == "DataSource" }) {
		return fmt.Errorf("there is no DataSource %s", name)
	}
	opts, err := duckdb.DefaultOptions()
	if err != nil {
		return err
	}
	session, err := duckdb.OpenSession(ctx, opts)
	if err != nil {
		return err
	}
	defer session.Close() //nolint:errcheck // teardown of an ephemeral in-memory session
	tempDir, err := os.MkdirTemp("", "bino-add-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)
	diags, err := datasource.RegisterViews(ctx, session, docs, &datasource.ViewsOptions{TempDir: tempDir, GatewayAll: true})
	if err != nil {
		return err
	}
	if len(diags) > 0 {
		return diags[0].Err
	}
	return read(session)
}

// checkMappingOnSource runs the checks of the build for the mapping in data and
// returns the warnings. A source that cannot be read now is only a warning,
// because its file or its DataSource can come later.
func checkMappingOnSource(ctx context.Context, workdir string, data DataSetManifestData) (warnings []string, err error) {
	if data.Mapping == nil {
		return nil, nil
	}
	err = onSource(ctx, workdir, data.Source, func(session *duckdb.Session) error {
		warnings, err = dataset.CheckDraftMapping(ctx, session, data.Source, data.Where, data.Mapping)
		return err
	})
	return mappingCheckResult(warnings, err)
}

// mappingCheckResult makes a warning of an error that is no fault of the mapping.
func mappingCheckResult(warnings []string, err error) ([]string, error) {
	var fault spec.MappingError
	if err == nil || errors.As(err, &fault) {
		return warnings, err
	}
	return []string{fmt.Sprintf("the mapping is not checked with the data: %v", err)}, nil
}

// mappingPrompts are the questions of promptMapping and of the steps before it. Tests answer them, because
// huh cannot run without a terminal.
var mappingPrompts = struct {
	choose func(title string, options []SelectOption) (int, error)
	text   func(title string) (string, error)
}{
	choose: addPromptSelect,
	text:   func(title string) (string, error) { return addPromptString(title, "") },
}

// scenarioSlots are the kinds of slots with what they mean.
var scenarioSlots = []struct{ name, meaning string }{
	{"ac", "actual"}, {"pp", "previous period"}, {"fc", "forecast"}, {"pl", "plan"},
}

// promptMapping asks for the mapping of data on source and returns the warnings
// of the check. It never offers a column as the plan or the previous period by
// its name: a wrong one gives a wrong variance.
func promptMapping(ctx context.Context, out io.Writer, workdir, source string, data *DataSetManifestData) (warnings []string, err error) {
	data.Source = source
	err = onSource(ctx, workdir, source, func(session *duckdb.Session) error {
		columns, err := datasource.ViewColumns(ctx, session.DB(), source)
		if err != nil {
			return err
		}
		ask := mappingQuestions{columns: columns, values: func(column string) []string {
			return datasource.ViewValues(ctx, session.DB(), source, column)
		}}
		for {
			data.Mapping = map[string]any{}
			if err := ask.fill(out, data.Mapping); err != nil {
				return err
			}
			warnings, err = mappingCheckResult(dataset.CheckDraftMapping(ctx, session, source, nil, data.Mapping))
			if err == nil {
				return nil
			}
			fmt.Fprintf(out, "This mapping does not work. %v\n", err)
			if i, err := mappingPrompts.choose("What next?", []SelectOption{{Label: "Answer again"}, {Label: "Cancel"}}); err != nil || i == 1 {
				return cmp.Or(err, errAddCanceled)
			}
		}
	})
	if err != nil && !errors.Is(err, errAddCanceled) {
		err = fmt.Errorf("mapping of DataSource %s: %w", source, err)
	}
	return warnings, err
}

// mappingQuestions asks for a mapping of columns.
type mappingQuestions struct {
	columns []datasource.ProbeColumn
	values  func(column string) []string
}

func (q mappingQuestions) fill(out io.Writer, mapping map[string]any) error {
	category, err := q.column("Which column has the category, the rows of a table or the bars of a chart?", "No category")
	if err != nil {
		return err
	}
	if category != "" {
		mapping["category"] = category
	}
	date, err := q.column("Which column has the date?", "No date")
	if err != nil {
		return err
	}
	if date != "" {
		if mapping["date"], err = q.date(date); err != nil {
			return err
		}
	}

	fmt.Fprintln(out, "Bino adds up the numbers of the rows with the same category and date.")
	next := map[string]int{}
	for {
		var names []string
		var options []SelectOption
		for _, slot := range scenarioSlots {
			if next[slot.name] < 4 {
				name := fmt.Sprintf("%s%d", slot.name, next[slot.name]+1)
				names, options = append(names, name), append(options, SelectOption{Label: name, Description: slot.meaning})
			}
		}
		if len(next) > 0 {
			names = append([]string{""}, names...)
			options = append([]SelectOption{{Label: "Done", Description: "leave the other slots open"}}, options...)
		}
		i, err := mappingPrompts.choose("Which slot do you fill next?", options)
		if err != nil {
			return err
		}
		if names[i] == "" {
			return nil
		}
		target, err := q.slot(names[i])
		if err != nil {
			return err
		}
		mapping[names[i]] = target
		next[names[i][:2]]++
	}
}

// date returns the target date. DuckDB has read a column of the type DATE or
// TIMESTAMP already, every other column needs a form or a year.
func (q mappingQuestions) date(column string) (any, error) {
	if kind := q.typeOf(column); kind == "DATE" || strings.HasPrefix(kind, "TIMESTAMP") {
		return column, nil
	}
	form, err := mappingPrompts.choose(fmt.Sprintf("How do the cells of %s look?", column), []SelectOption{
		{Label: "2026-01-31 or 2026-01"},
		{Label: "Another form of a date", Description: "for example 31.01.2026 or 202601"},
		{Label: "Only months", Description: "a number or a name, the year is not in the cell"},
	})
	if err != nil || form == 0 {
		return column, err
	}
	if form == 1 {
		format, err := mappingPrompts.text("Form of the dates, for example %d.%m.%Y for 31.01.2026 or %Y%m for 202601")
		return dateWith(column, "format", format), err
	}
	year, err := q.column("Which column has the year?", "The same year for all rows")
	if err == nil && year == "" {
		year, err = mappingPrompts.text("Year, for example 2026")
	}
	return dateWith(column, "year", year), err
}

// dateWith leaves out an empty answer, the check of the mapping then says what
// is missing.
func dateWith(column, field, value string) any {
	if value = strings.TrimSpace(value); value == "" {
		return column
	}
	return map[string]any{"column": column, field: value}
}

func (q mappingQuestions) slot(name string) (any, error) {
	column, err := q.column(fmt.Sprintf("Which column has the numbers of %s?", name), "")
	if err != nil {
		return nil, err
	}
	some, err := mappingPrompts.choose(fmt.Sprintf("Which rows count for %s?", name), []SelectOption{
		{Label: "All rows"},
		{Label: "Only some rows", Description: "when another column says what is actual and what is plan"},
	})
	if err != nil || some == 0 {
		return column, err
	}
	by, err := q.column("Which column says what a row is?", "")
	if err != nil {
		return nil, err
	}
	question := fmt.Sprintf("Value of %s of %s", by, name)
	values := q.values(by)
	if len(values) == 0 {
		value, err := mappingPrompts.text(question)
		return map[string]any{"column": column, "where": map[string]any{by: value}}, err
	}
	options := make([]SelectOption, len(values))
	for i, value := range values {
		options[i] = SelectOption{Label: value}
	}
	i, err := mappingPrompts.choose(question, options)
	if err != nil {
		return nil, err
	}
	return map[string]any{"column": column, "where": map[string]any{by: values[i]}}, nil
}

// column asks for a column. none is the first answer and gives "", when it is set.
func (q mappingQuestions) column(title, none string) (string, error) {
	names, options := make([]string, 0, len(q.columns)+1), make([]SelectOption, 0, len(q.columns)+1)
	if none != "" {
		names, options = append(names, ""), append(options, SelectOption{Label: none})
	}
	for _, c := range q.columns {
		names, options = append(names, c.Name), append(options, SelectOption{Label: c.Name, Description: c.Type})
	}
	i, err := mappingPrompts.choose(title, options)
	if err != nil {
		return "", err
	}
	return names[i], nil
}

func (q mappingQuestions) typeOf(column string) string {
	i := slices.IndexFunc(q.columns, func(c datasource.ProbeColumn) bool { return c.Name == column })
	return q.columns[i].Type
}
