package adapter

import (
	"context"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ingestion = "This server uploads skills to the skill library. Use upload with every file of a new skill, or of a new version that replaces a skill as a whole; use update to change some files of an existing skill. Each call creates a version that is checked and reviewed before others can use it; the result gives its state and the findings of the checks."

var writing = &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: true, OpenWorldHint: new(false)}

type Ingester interface {
	Upload(ctx context.Context, in UploadParams) (Submission, error)
	Update(ctx context.Context, in UpdateParams) (Submission, error)
}

type File struct {
	Path string `json:"path" jsonschema:"Path relative to the skill directory, such as SKILL.md or references/policy.md"`
	Text string `json:"text,omitempty" jsonschema:"Content of a text file"`
	Data string `json:"data,omitempty" jsonschema:"Content of a binary file, base64-encoded; leave text empty"`
}

type UploadParams struct {
	Files     []File `json:"files" jsonschema:"Every file of one skill, with paths relative to the skill directory; SKILL.md must be at the root"`
	Namespace string `json:"namespace,omitempty" jsonschema:"Namespace to upload to, such as acme/billing; defaults to your personal space"`
	Channel   string `json:"channel,omitempty" jsonschema:"Channel moved to the version once it is approved; defaults to stable"`
}

type UpdateParams struct {
	URI     string   `json:"uri" jsonschema:"URI of the skill's SKILL.md, such as skill://acme/billing/refunds/SKILL.md"`
	Version string   `json:"version,omitempty" jsonschema:"Version to change; defaults to the version on the stable channel"`
	Files   []File   `json:"files,omitempty" jsonschema:"Files to add or replace"`
	Remove  []string `json:"remove,omitempty" jsonschema:"Paths of files to delete, relative to the skill directory; SKILL.md cannot be deleted"`
	Channel string   `json:"channel,omitempty" jsonschema:"Channel moved to the version once it is approved; defaults to stable"`
}

type Finding struct {
	Severity string `json:"severity" jsonschema:"error blocks the upload; warning is advisory"`
	Field    string `json:"field" jsonschema:"Field or file with the problem"`
	Message  string `json:"message"`
}

type Submission struct {
	URI      string    `json:"uri" jsonschema:"URI of the skill's SKILL.md"`
	Version  string    `json:"version" jsonschema:"Version made from the files"`
	Label    string    `json:"label,omitempty" jsonschema:"metadata.version from the frontmatter"`
	State    string    `json:"state" jsonschema:"draft: generating metadata before review; review: awaiting review; published: approved; rejected: turned down in review"`
	Created  bool      `json:"created" jsonschema:"false when the same content was uploaded before, so the existing version is returned"`
	Findings []Finding `json:"findings" jsonschema:"Warnings from the checks"`
}

func NewIngestServer(backend Ingester, version string, log *slog.Logger) *mcp.Server {
	watcher := newObserver(log)
	server := mcp.NewServer(&mcp.Implementation{Name: Name + "-ingest", Version: version}, &mcp.ServerOptions{Instructions: ingestion, Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}}, SupportedProtocolVersions: []string{revision}})
	register(server, watcher, &mcp.Tool{Name: "upload", Title: "Upload skill", Annotations: writing, Description: "Upload a skill: pass every file of the skill, with SKILL.md at the root, to create the skill or a new version of it. The skill is named by the name in its SKILL.md and goes into namespace, or into your personal space when namespace is empty. Uploading the same content again returns the existing version. To change a few files of an existing skill, use update instead."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in UploadParams) (*mcp.CallToolResult, Submission, error) {
			out, err := backend.Upload(ctx, in)
			return nil, out, err
		})
	register(server, watcher, &mcp.Tool{Name: "update", Title: "Update skill", Annotations: writing, Description: "Update a skill without sending its unchanged files: name it by its SKILL.md URI, pass the files to add or replace and the paths to remove, and the result of applying them to the given version, by default the one on the stable channel, is uploaded as a new version. The name in SKILL.md must stay the same."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in UpdateParams) (*mcp.CallToolResult, Submission, error) {
			out, err := backend.Update(ctx, in)
			return nil, out, err
		})
	server.AddReceivingMiddleware(watcher.observe, watcher.identify)
	return server
}
