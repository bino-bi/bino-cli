package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"bino.bi/bino/internal/daemon"
	"bino.bi/bino/internal/logx"
	"bino.bi/bino/internal/mcp"
	"bino.bi/bino/internal/pathutil"
	"bino.bi/bino/internal/report/dataset"
	"bino.bi/bino/internal/report/datasource"
	"bino.bi/bino/internal/report/pipeline"
	"bino.bi/bino/internal/version"
)

func newMCPCommand() *cobra.Command {
	var (
		workdir      string
		noProxy      bool
		allowPublish bool
		readOnly     bool
		listTools    bool
		listSkills   bool
		listApps     bool
		jsonOut      bool
	)

	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Run a Model Context Protocol server over stdio for AI agents",
		Long: `Runs a Model Context Protocol (MCP) server over stdio, exposing bino's
introspection, validation, authoring, and build surface to AI agent clients
(Claude Code/Desktop, Cursor, ...).

When a bino daemon is already running for the project (e.g. VS Code is open),
this command proxies to that daemon's /mcp endpoint so the agent reuses the
already-loaded DuckDB session and file watcher instead of starting a second one.
With no daemon running, it serves the MCP directly from its own project state.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			datasource.SetGatewayReuse(datasource.LiveGatewayReuse)
			// Route ALL logging to stderr - stdout is the JSON-RPC channel and
			// must carry nothing but MCP protocol traffic.
			verbose := logx.DebugEnabled(cmd.Context())
			logger := logx.NewTerminalWithColor(cmd.ErrOrStderr(), cmd.ErrOrStderr(), verbose, true).Channel("mcp")
			ctx := logx.WithLogger(cmd.Context(), logger)

			projectRoot, initialized, err := resolveMCPRoot(workdir)
			if err != nil {
				return ConfigError(err)
			}
			if listTools {
				return printMCPTools(ctx, cmd.OutOrStdout(), projectRoot, allowPublish, readOnly, jsonOut)
			}
			if listSkills {
				return printMCPSkills(cmd.OutOrStdout(), jsonOut)
			}
			if listApps {
				return printMCPApps(cmd.OutOrStdout(), jsonOut)
			}
			if readOnly {
				dataset.DisableProjectCache()
			}
			if !initialized {
				logger.Infof("No bino.toml found; starting MCP rooted at %s - not yet a bino project (use init_bundle to scaffold a bundle here)", projectRoot)
			}

			// Proxy to a running daemon when one exists, so the agent reuses the
			// daemon's loaded State rather than spinning up a second DuckDB session.
			// The daemon decides its own tool set, so a read-only server never proxies.
			if !noProxy && !readOnly {
				if pf, _ := daemon.ReadPortFile(projectRoot); pf != nil { //nolint:errcheck // a missing or unreadable port file means no daemon to proxy to
					endpoint := fmt.Sprintf("http://127.0.0.1:%d/mcp", pf.Port)
					logger.Infof("Proxying to daemon MCP at %s", endpoint)
					if allowPublish {
						logger.Warnf("--allow-publish has no effect when proxying; the daemon's --mcp-allow-publish decides whether registry_publish is exposed")
					}
					if err := runMCPProxy(ctx, endpoint, pf.Token); err != nil {
						logger.Warnf("Proxy to daemon failed (%v); falling back to standalone", err)
					} else {
						return nil
					}
				}
			}

			return runMCPStandalone(ctx, logger, projectRoot, allowPublish, readOnly)
		},
	}

	cmd.Flags().StringVarP(&workdir, "work-dir", "w", ".", "Working directory (project root)")
	cmd.Flags().BoolVar(&noProxy, "no-proxy", false, "Always run standalone, even if a daemon is running")
	cmd.Flags().BoolVar(&allowPublish, "allow-publish", false, "Expose the registry_publish tool (irreversible: mints an immutable, possibly public, registry version)")
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "Serve only tools that change nothing: no authoring, registry, build, layout, review, publish, preview or source probe")
	cmd.Flags().BoolVar(&listTools, "list-tools", false, "Print the tools this server offers and exit (honors --read-only and --allow-publish)")
	cmd.Flags().BoolVar(&listSkills, "list-skills", false, "Print the skills this server serves and exit")
	cmd.Flags().BoolVar(&listApps, "list-apps", false, "Print the MCP Apps pages this server serves and exit")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "With --list-tools: print name, title, annotations and input schema as JSON; with --list-skills: every skill with its files, digests and text; with --list-apps: every page with its digest and text")
	cmd.MarkFlagsMutuallyExclusive("list-tools", "list-skills", "list-apps")
	cmd.MarkFlagsMutuallyExclusive("read-only", "allow-publish")
	return cmd
}

// resolveMCPRoot resolves the project root for the MCP server. Unlike the other
// commands, the MCP server must start even in a folder that is not yet a bino
// project, so an agent can scaffold a bundle in place (init_bundle /
// create_manifest) instead of being forced to bootstrap with a separate CLI
// call first. When no bino.toml is found up the tree, it roots the server at the
// working directory itself; initialized reports whether an existing project was
// found.
func resolveMCPRoot(workdir string) (root string, initialized bool, err error) {
	root, err = pipeline.ResolveProjectRoot(workdir)
	if err == nil {
		return root, true, nil
	}
	if !errors.Is(err, pathutil.ErrProjectRootNotFound) {
		return "", false, err
	}
	root, err = pathutil.ResolveWorkdir(workdir)
	if err != nil {
		return "", false, err
	}
	return root, false, nil
}

// runMCPStandalone serves the MCP directly over stdio (no daemon involved). The
// project State is opened on the first call that needs it (see lazyProject).
func runMCPStandalone(ctx context.Context, logger logx.Logger, projectRoot string, allowPublish, readOnly bool) error {
	// Plugins are loaded with the State so plugin kinds/linters appear in
	// schema/validate (parity with the daemon and `bino schema`); the build tool
	// shells out to `bino build`, which enforces engine-compat itself.
	project := newLazyProject(ctx, logger, projectRoot)
	defer project.close()

	preview := daemon.NewPreviewProcess(projectRoot, logger)
	defer preview.Shutdown(5 * time.Second)

	logger.Infof("bino MCP server ready (standalone) for %s", projectRoot)
	deps := newStandaloneDeps(project, allowPublish)
	deps.Preview = preview
	deps.ReadOnly = readOnly
	srv := mcp.NewServer(deps)
	return srv.Run(ctx, &mcpsdk.StdioTransport{})
}

func newStandaloneDeps(project *lazyProject, allowPublish bool) mcp.Deps {
	authoring := newCLIAuthoring(project.root, lazyKinds{project})
	return mcp.Deps{
		ProjectRoot:  project.root,
		Load:         project.load,
		Authoring:    authoring,
		Annotations:  authoring,
		LoadDraft:    authoring.LoadDraft,
		Packages:     newLazyCLIPackages(project.root, project.state),
		AllowPublish: allowPublish,
	}
}

// runMCPProxy bridges this stdio entrypoint to a running daemon's /mcp endpoint:
// it connects to the daemon, mirrors its tools/resources onto a local stdio
// server that forwards each call, and relays progress notifications back. The
// daemon is connected first so a connect failure can fall back to standalone
// before any byte is written to stdout.
func runMCPProxy(ctx context.Context, endpoint, token string) error {
	var localSession atomic.Pointer[mcpsdk.ServerSession]

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "bino-mcp-proxy", Version: version.Version}, &mcpsdk.ClientOptions{
		// Relay progress notifications from the daemon to our stdio client. The
		// progress token is forwarded verbatim on each CallTool, so the client
		// correlates it with the original request.
		ProgressNotificationHandler: func(ctx context.Context, req *mcpsdk.ProgressNotificationClientRequest) {
			if ls := localSession.Load(); ls != nil {
				_ = ls.NotifyProgress(ctx, req.Params) //nolint:errcheck // progress relay; a gone client must not fail the proxy
			}
		},
	})

	upstream, err := client.Connect(ctx, &mcpsdk.StreamableClientTransport{Endpoint: endpoint, HTTPClient: daemon.TokenClient(token)}, nil)
	if err != nil {
		return fmt.Errorf("connect daemon: %w", err)
	}
	defer func() { _ = upstream.Close() }() //nolint:errcheck // session teardown at proxy shutdown

	local := newProxyServer()
	if err := mirrorUpstream(ctx, local, upstream); err != nil {
		return err
	}
	// skills/list and skills/get are no standard methods the mirror sees;
	// this binary embeds the same skills, so it answers them itself.
	entries, err := mcp.SkillCatalog()
	if err != nil {
		return err
	}
	if err := mcp.RegisterSkills(local, entries); err != nil {
		return err
	}

	session, err := local.Connect(ctx, &mcpsdk.StdioTransport{}, nil)
	if err != nil {
		return fmt.Errorf("serve stdio: %w", err)
	}
	localSession.Store(session)
	return session.Wait()
}

func newProxyServer() *mcpsdk.Server {
	return mcpsdk.NewServer(&mcpsdk.Implementation{Name: "bino", Title: "bino - Report-as-Code", Version: version.Version},
		&mcpsdk.ServerOptions{Capabilities: mcp.Capabilities(true)})
}

// mirrorUpstream registers forwarding tools, resources and prompts on local
// that proxy each call to the connected upstream daemon. bino exposes well under one page
// of tools/resources, so pagination is not needed.
func mirrorUpstream(ctx context.Context, local *mcpsdk.Server, upstream *mcpsdk.ClientSession) error {
	tools, err := upstream.ListTools(ctx, nil)
	if err != nil {
		return fmt.Errorf("list tools: %w", err)
	}
	for _, t := range tools.Tools {
		local.AddTool(t, func(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
			params := &mcpsdk.CallToolParams{Name: req.Params.Name, Arguments: req.Params.Arguments}
			if tok := req.Params.GetProgressToken(); tok != nil {
				params.SetProgressToken(tok)
			}
			return upstream.CallTool(ctx, params)
		})
	}

	if resources, err := upstream.ListResources(ctx, nil); err == nil {
		for _, r := range resources.Resources {
			local.AddResource(r, func(ctx context.Context, req *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
				return upstream.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: req.Params.URI})
			})
		}
	}
	if templates, err := upstream.ListResourceTemplates(ctx, nil); err == nil {
		for _, tmpl := range templates.ResourceTemplates {
			local.AddResourceTemplate(tmpl, func(ctx context.Context, req *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
				return upstream.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: req.Params.URI})
			})
		}
	}
	if prompts, err := upstream.ListPrompts(ctx, nil); err == nil {
		for _, p := range prompts.Prompts {
			local.AddPrompt(p, func(ctx context.Context, req *mcpsdk.GetPromptRequest) (*mcpsdk.GetPromptResult, error) {
				return upstream.GetPrompt(ctx, &mcpsdk.GetPromptParams{Name: req.Params.Name, Arguments: req.Params.Arguments})
			})
		}
	}
	return nil
}

// printMCPTools lists the tools a server with these flags offers, without
// opening the project: the tool set does not depend on its content.
func printMCPTools(ctx context.Context, out io.Writer, projectRoot string, allowPublish, readOnly, jsonOut bool) error {
	project := newLazyProject(ctx, logx.Nop(), projectRoot)
	defer project.close()
	deps := newStandaloneDeps(project, allowPublish)
	deps.Preview = daemon.NewPreviewProcess(projectRoot, logx.Nop())
	deps.ReadOnly = readOnly
	tools, err := mcp.ListTools(ctx, mcp.NewServer(deps))
	if err != nil {
		return RuntimeError(err)
	}
	if jsonOut {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"version": version.Version, "tools": tools})
	}
	for _, t := range tools {
		fmt.Fprintf(out, "%-28s %s\n", t.Name, t.Title)
	}
	return nil
}

// printMCPSkills lists the skills the server serves: their URIs, or with
// jsonOut every skill with its frontmatter and files, so a host can serve the
// same skills without running bino.
func printMCPSkills(out io.Writer, jsonOut bool) error {
	skills, err := mcp.SkillCatalog()
	if err != nil {
		return RuntimeError(err)
	}
	if jsonOut {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"version": version.Version, "skills": skills})
	}
	for _, s := range skills {
		fmt.Fprintf(out, "%-40s %d file(s)\n", s.URI, len(s.Files))
	}
	return nil
}

// printMCPApps lists the MCP Apps pages the server serves. With jsonOut the
// text of each page is included, so a host can serve the same page itself.
func printMCPApps(out io.Writer, jsonOut bool) error {
	apps := mcp.Apps()
	if jsonOut {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"version": version.Version, "apps": apps})
	}
	for _, a := range apps {
		fmt.Fprintf(out, "%-28s %s\n", a.URI, a.Title)
	}
	return nil
}
