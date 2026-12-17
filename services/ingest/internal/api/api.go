package api

import (
	"context"
	"embed"
	"log/slog"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
)

//go:embed locales
var locales embed.FS

const description = `Management API of the skillroute ingest service and its embedded organization and permission module: uploads and git sources, review and publishing, channels, overrides, visibility, availability, and the directory, grants, settings, requests and audit log.

- {skill} in a path is the skill URI without skill://, URL-encoded as a whole, such as acme%2Fbilling%2Frefunds.
- Every endpoint except /health and /webhooks/{kind} needs a Bearer token issued by the login service or an API key; /.well-known/oauth-protected-resource (RFC 9728) names the authorization server.
- Error messages follow Accept-Language: en-US (default) or zh-CN.`

type Options struct {
	Services *services.Services
	IAM      *iam.Module
	Ping     func(context.Context) error
	Log      *slog.Logger
}

func New(options Options) *rest.Server {
	public := rest.NewServer(rest.Options{Title: "skillroute ingest", Version: "0.1.0", Description: description, Locales: locales, Log: options.Log})
	secured := options.IAM.Secure(public)
	register(public, secured, &handlers{services: options.Services, ping: options.Ping})
	options.IAM.Register(public, secured)
	public.Handle("GET "+iam.MetadataPath, options.IAM.Metadata())
	return public
}
