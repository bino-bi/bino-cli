package mcp

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"strconv"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// AppsExtension is the MCP Apps extension (2026-01-26): a tool names a ui://
// page, and a host that supports it shows the result in that page.
const AppsExtension = "io.modelcontextprotocol/ui"

const (
	appMIMEType = "text/html;profile=mcp-app"
	reviewURI   = "ui://bino/review.html"
)

// reviewFormat is the version of the data the review page gets from the
// review tools. It goes up only when an older page would read it wrong.
// reviewMinFormat is the oldest one the page of this build can read.
const (
	reviewFormat    = 1
	reviewMinFormat = 1
)

//go:embed apps/review.html
var reviewHTML string

// AppPage is a page this server serves to MCP Apps hosts. A server that runs
// bino in a container reads it from `bino mcp --list-apps --json` and serves
// the same page.
type AppPage struct {
	URI      string `json:"uri"`
	Name     string `json:"name"`
	Title    string `json:"title"`
	MIMEType string `json:"mimeType"`
	Digest   string `json:"digest"`
	// Format and MinFormat are the newest and the oldest version of the tool
	// data the page can read.
	Format    int    `json:"format"`
	MinFormat int    `json:"minFormat"`
	Text      string `json:"text"`
}

// Apps returns the pages this server serves.
func Apps() []AppPage {
	text := strings.NewReplacer(
		"{{FORMAT}}", strconv.Itoa(reviewFormat),
		"{{MIN_FORMAT}}", strconv.Itoa(reviewMinFormat),
	).Replace(reviewHTML)
	sum := sha256.Sum256([]byte(text))
	return []AppPage{{
		URI: reviewURI, Name: "review", Title: "Report review", MIMEType: appMIMEType,
		Digest: "sha256:" + hex.EncodeToString(sum[:]), Format: reviewFormat, MinFormat: reviewMinFormat, Text: text,
	}}
}

func registerApps(srv *mcpsdk.Server) {
	// The page loads nothing from anywhere, so it asks for no origin.
	meta := mcpsdk.Meta{"ui": map[string]any{"csp": map[string]any{}, "prefersBorder": true}}
	for _, a := range Apps() {
		contents := &mcpsdk.ResourceContents{URI: a.URI, MIMEType: a.MIMEType, Text: a.Text, Meta: meta}
		srv.AddResource(&mcpsdk.Resource{
			URI: a.URI, Name: a.Name, Title: a.Title, MIMEType: a.MIMEType, Meta: meta,
			Description: "The page review_report opens in the chat.",
		}, func(context.Context, *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
			return &mcpsdk.ReadResourceResult{Contents: []*mcpsdk.ResourceContents{contents}}, nil
		})
	}
}

// opensApp is the _meta of a tool whose result a page shows. The flat key is
// the older form that some hosts still read.
func opensApp(uri string) mcpsdk.Meta {
	return mcpsdk.Meta{"ui": map[string]any{"resourceUri": uri}, "ui/resourceUri": uri}
}

// appOnly is the _meta of a tool that only a page calls.
func appOnly() mcpsdk.Meta {
	return mcpsdk.Meta{"ui": map[string]any{"visibility": []string{"app"}}}
}
