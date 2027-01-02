package cli

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"

	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/config"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/pipeline"
)

// newDatasetCommand creates the dataset command group.
func newDatasetCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dataset",
		Short: "Inspect DataSets",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(newDatasetSQLCommand())
	return cmd
}

func newDatasetSQLCommand() *cobra.Command {
	var workdir string
	cmd := &cobra.Command{
		Use:   "sql <name>",
		Short: "Print the SQL of a DataSet with a mapping",
		Long: `Print the SQL that Bino writes for the mapping and the where of a DataSet.

To go on by hand, put it into query, in place of source, mapping and where, and
list the source in dependencies. The rows stay the same. Other fields, like
derive, period and constants, stay in the manifest and are not in the SQL.`,
		Args:        cobra.ExactArgs(1),
		Annotations: map[string]string{annotationStdoutIsData: "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			absDir, err := pipeline.ResolveWorkdir(workdir)
			if err != nil {
				return ConfigError(err)
			}
			var kindProvider config.KindProvider
			if projectCfg, err := pathutil.LoadProjectConfig(absDir); err == nil {
				mgr, err := loadProjectPlugins(ctx, logx.FromContext(ctx).Channel("dataset"), projectCfg, absDir)
				if err != nil {
					return err
				}
				if mgr != nil {
					defer mgr.KillAll()
					kindProvider = mgr.Registry()
				}
			}
			docs, err := config.LoadDirWithOptions(ctx, absDir, config.LoadOptions{KindProvider: kindProvider})
			if err != nil {
				return ConfigError(err)
			}
			docs, ambiguous := config.ResolveForIntrospection(docs)
			if err := ambiguous.Lookup(docs, args[0]); err != nil {
				return ConfigError(err)
			}
			i := slices.IndexFunc(docs, func(d config.Document) bool { return d.Kind == "DataSet" && d.Name == args[0] })
			if i < 0 {
				return ConfigErrorf("DataSet %s not found in %s", args[0], absDir)
			}
			sql, err := dataset.MappingSQL(docs[i])
			if err != nil {
				return ConfigError(err)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), sql)
			return err
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.Flags().StringVarP(&workdir, "work-dir", "w", ".", "Working directory containing report manifests")
	return cmd
}
