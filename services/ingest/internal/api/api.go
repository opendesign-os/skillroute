package api

import (
	"context"
	"embed"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
)

//go:embed locales
var locales embed.FS

const (
	version  = "0.1.0"
	endpoint = "/mcp"
	limit    = 24 << 20
)

const description = `Management API of the skillroute ingest service and its embedded organization and permission module: uploads and git sources, review and publishing, channels, overrides, visibility, availability, and the directory, grants, settings, requests and audit log.

- {skill} in a path is the skill URI without skill://, URL-encoded as a whole, such as acme%2Fbilling%2Frefunds.
- Every endpoint except /health and /webhooks/{kind} needs a Bearer token issued by the login service or an API key; /.well-known/oauth-protected-resource (RFC 9728) names the authorization server.
- Error messages follow Accept-Language: en-US (default) or zh-CN.
- MCP (Streamable HTTP, stateless) with the upload and update tools is at /mcp and needs skills.versions.write.`

type Options struct {
	Services *services.Services
	IAM      *iam.Module
	URL      string
	Ping     func(context.Context) error
	Log      *slog.Logger
}

func Resources(url string) []string {
	return []string{url, url + endpoint}
}

func New(options Options) *rest.Server {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	public := rest.NewServer(rest.Options{Title: "skillroute ingest", Version: version, Description: description, Locales: locales, Log: options.Log})
	secured := options.IAM.Secure(public)
	register(public, secured, &handlers{services: options.Services, ping: options.Ping})
	options.IAM.Register(public, secured)
	public.Handle("GET "+iam.MetadataPath, options.IAM.Metadata())
	guard := options.IAM.Protect(options.URL + endpoint)
	public.Handle("GET "+iam.MetadataPath+endpoint, guard.Metadata())
	server := adapter.NewIngestServer(ingester{options.Services}, version, options.Log)
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: limit, Logger: options.Log})
	public.Handle(endpoint, guard.Require(guard.Demand(policy.Write, options.Log, transport)))
	return public
}
