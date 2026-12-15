package api

import (
	"context"

	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) Upload(ctx context.Context, in *models.UploadInput) (*rest.Output[models.Results], error) {
	return rest.Respond(h.services.Ingest.Upload(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) ListSources(ctx context.Context, in *models.SourceQuery) (*rest.Output[models.Sources], error) {
	return rest.Respond(h.services.Sources.List(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) BindSource(ctx context.Context, in *models.BindInput) (*rest.Output[models.Source], error) {
	return rest.Respond(h.services.Sources.Bind(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) UnbindSource(ctx context.Context, in *models.SourcePath) (*struct{}, error) {
	return rest.Done(h.services.Sources.Unbind(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) SyncSource(ctx context.Context, in *models.SourcePath) (*rest.Output[models.Results], error) {
	return rest.Respond(h.services.Sources.SyncNow(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) Push(ctx context.Context, in *models.PushInput) (*rest.Output[models.Push], error) {
	return rest.Respond(h.services.Sources.Push(ctx, *in))
}
