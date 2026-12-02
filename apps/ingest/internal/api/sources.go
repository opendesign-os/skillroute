package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
)

func (h *handlers) Upload(ctx context.Context, in *models.UploadInput) (*models.Output[models.Outcomes], error) {
	return respond(h.services.Ingest.Upload(ctx, Caller(ctx), *in))
}

func (h *handlers) ListSources(ctx context.Context, in *models.SourceQuery) (*models.Output[models.Sources], error) {
	return respond(h.services.Sources.List(ctx, Caller(ctx), *in))
}

func (h *handlers) BindSource(ctx context.Context, in *models.BindInput) (*models.Output[models.Source], error) {
	return respond(h.services.Sources.Bind(ctx, Caller(ctx), *in))
}

func (h *handlers) UnbindSource(ctx context.Context, in *models.SourcePath) (*struct{}, error) {
	return done(h.services.Sources.Unbind(ctx, Caller(ctx), *in))
}

func (h *handlers) SyncSource(ctx context.Context, in *models.SourcePath) (*models.Output[models.Outcomes], error) {
	return respond(h.services.Sources.SyncNow(ctx, Caller(ctx), *in))
}

func (h *handlers) Push(ctx context.Context, in *models.PushInput) (*models.Output[models.Push], error) {
	return respond(h.services.Sources.Push(ctx, *in))
}
