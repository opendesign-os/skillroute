package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
)

func (h *handlers) Health(ctx context.Context, _ *struct{}) (*models.Output[models.Health], error) {
	if err := h.ping(ctx); err != nil {
		return nil, huma.Error503ServiceUnavailable("数据库不可用：" + err.Error())
	}
	health := models.Health{Mode: "team", Database: "ok"}
	if h.personal {
		health.Mode = "personal"
	}
	return respond(health, nil)
}

func (h *handlers) Rebuild(ctx context.Context, _ *struct{}) (*models.Output[models.Rebuild], error) {
	return respond(h.services.Derive.Rebuild(ctx, Caller(ctx)))
}
