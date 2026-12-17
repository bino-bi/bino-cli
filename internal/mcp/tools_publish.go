package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"bino.bi/bino/internal/registry"
	"bino.bi/bino/internal/report/config"
)

type registryPublishInput struct {
	Bump       string `json:"bump,omitempty" jsonschema:"version increment: patch, minor or major (required unless dry_run)"`
	DryRun     bool   `json:"dry_run,omitempty" jsonschema:"run the registry's validation gate without minting a version"`
	Visibility string `json:"visibility,omitempty" jsonschema:"visibility for a first publish: public or private (the registry owns it afterwards)"`
	// The signing options map to `bino publish --sign`.
	SignKeyless   bool   `json:"sign_keyless,omitempty" jsonschema:"sign keyless through the public Sigstore; only works in CI (GitHub Actions with id-token: write, or SIGSTORE_ID_TOKEN set) and only for public packages"`
	SignKey       string `json:"sign_key,omitempty" jsonschema:"path of an unencrypted PKCS #8 PEM private key to sign the release with, inside the project and relative to its root"`
	SignCertChain string `json:"sign_cert_chain,omitempty" jsonschema:"with sign_key: path of the PEM certificate chain for that key, leaf first, inside the project"`
}

// publishOutcome mirrors the --json shape of `bino publish` (internal/cli
// publishOutcome) so the agent and other tooling read one shape.
type publishOutcome struct {
	Package   string               `json:"package"`
	Version   string               `json:"version"`
	Digest    string               `json:"digest"`
	Tag       string               `json:"tag,omitempty"`
	Kinds     []string             `json:"kinds,omitempty"`
	Files     []registry.FileEntry `json:"files"`
	Unchanged bool                 `json:"unchanged"`
	DryRun    bool                 `json:"dryRun"`
	Warnings  []string             `json:"warnings,omitempty"`
	Signer    string               `json:"signer,omitempty"`
	RootKind  string               `json:"rootKind,omitempty"`
}

type registryPublishOutput struct {
	Success  bool `json:"success"`
	ExitCode int  `json:"exitCode"`
	// Output is `bino publish`'s stderr: progress, lint advice, and on a
	// rejection the registry's gate findings with the bino/engine it ran.
	Output string          `json:"output"`
	Result *publishOutcome `json:"result,omitempty"`
}

type registryPublishCheckInput struct {
	Bump string `json:"bump,omitempty" jsonschema:"version increment to preview: patch, minor or major; the result then names the version a publish would mint"`
}

func (h *handlers) registerPublishTool(srv *mcpsdk.Server) {
	// The dry run mints nothing, so it needs no opt-in: an agent can always
	// check a package against the registry's gate before a human publishes it.
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "registry_publish_check",
		Title:       "Check a package before publish",
		Annotations: readOnlyTool("Check a package before publish"),
		Description: "Check this project's [package] against the registry's validation gate by running `bino publish --dry-run --json` (network). It uploads the package files for validation but mints no version, so it is safe to repeat. Run validate_project first; the registry's gate is the authority, so a package that validates locally can still be rejected - `output` then carries the gate findings to fix. Needs a credential; if none resolves the human must run `bino registry login` (never try to obtain one). In a GitHub Actions job with an OIDC token and no credential, `bino publish` uses Trusted Publishing by itself. Publishing itself is registry_publish, or `bino publish --bump <level>` run by the human.",
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in registryPublishCheckInput) (*mcpsdk.CallToolResult, registryPublishOutput, error) {
		return h.runPublish(ctx, req, registryPublishInput{Bump: in.Bump, DryRun: true})
	})

	if !h.deps.AllowPublish {
		return
	}
	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "registry_publish",
		Title:       "Publish package version",
		Annotations: destructiveTool("Publish package version"),
		Description: "Publish this project's [package] to the registry by running `bino publish --json` - this is IRREVERSIBLE: it mints an immutable version that cannot be deleted, and a first publish with visibility=public makes the package public. Only available because the human started the server with --allow-publish. Use dry_run=true first: the registry runs its validation gate without minting anything. bump (patch|minor|major) is required unless dry_run. Republishing unchanged content succeeds with unchanged=true. To sign the release set sign_key (a private key file, optionally with sign_cert_chain) or, in CI only, sign_keyless; the result then names the signer and rootKind. When the registry rejects the package, `output` carries its gate findings - fix those, not the local lint. Needs a credential; if none resolves the human must run `bino registry login` (never try to obtain one). In a GitHub Actions job with an OIDC token and no credential, `bino publish` uses Trusted Publishing by itself.",
	}, h.runPublish)
}

func (h *handlers) runPublish(ctx context.Context, _ *mcpsdk.CallToolRequest, in registryPublishInput) (*mcpsdk.CallToolResult, registryPublishOutput, error) {
	buildMu.Lock()
	defer buildMu.Unlock()

	exe, err := os.Executable()
	if err != nil {
		return nil, registryPublishOutput{}, fmt.Errorf("resolve executable: %w", err)
	}
	args := []string{"publish", "--json"}
	if in.Bump != "" {
		args = append(args, "--bump", in.Bump)
	}
	if in.DryRun {
		args = append(args, "--dry-run")
	}
	if in.Visibility != "" {
		args = append(args, "--visibility", in.Visibility)
	}
	for _, f := range []string{in.SignKey, in.SignCertChain} {
		// The human allowed publishing, not signing with any key on disk.
		if f != "" && !filepath.IsLocal(f) {
			out := registryPublishOutput{ExitCode: 1}
			return errorResultWith(fmt.Errorf("sign_key and sign_cert_chain must be paths inside the project, got %q", f), out), out, nil
		}
	}
	if in.SignKeyless || in.SignKey != "" || in.SignCertChain != "" {
		args = append(args, "--sign")
	}
	if in.SignKeyless {
		args = append(args, "--keyless")
	}
	if in.SignKey != "" {
		args = append(args, "--key="+in.SignKey)
	}
	if in.SignCertChain != "" {
		args = append(args, "--cert-chain="+in.SignCertChain)
	}

	cmd := exec.CommandContext(ctx, exe, args...) //nolint:gosec // G204: exe is our own binary, args are controlled
	// `bino publish` has no --work-dir and resolves the project from its cwd.
	// The server is long-lived and shared, so never os.Chdir here.
	cmd.Dir = h.root()
	cmd.Env = config.ChildEnv("BINO_DISABLE_UPDATE_CHECK=1", "NO_COLOR=1")
	// With --json stdout carries only the JSON object; progress and the
	// registry's gate findings go to stderr.
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	exitCode := 0
	if runErr := cmd.Run(); runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			return nil, registryPublishOutput{}, fmt.Errorf("run bino publish: %w", runErr)
		}
		exitCode = exitErr.ExitCode()
	}
	out := registryPublishOutput{Success: exitCode == 0, ExitCode: exitCode, Output: tail(stderr.String(), maxBuildOutput)}
	if exitCode != 0 {
		msg := strings.TrimSpace(out.Output)
		if msg == "" {
			msg = fmt.Sprintf("bino publish exited with code %d", exitCode)
		}
		return errorResultWith(errors.New(msg), out), out, nil
	}
	var res publishOutcome
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		return errorResultWith(fmt.Errorf("parse `bino publish --json` output: %w", err), out), out, nil
	}
	out.Result = &res
	return nil, out, nil
}
