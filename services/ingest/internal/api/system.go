package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) Health(ctx context.Context, _ *struct{}) (*rest.Output[models.Health], error) {
	if err := h.ping(ctx); err != nil {
		return nil, huma.Error503ServiceUnavailable("数据库不可用：" + err.Error())
	}
	return rest.Respond(models.Health{Database: "ok"}, nil)
}

func (h *handlers) Rebuild(ctx context.Context, _ *struct{}) (*rest.Output[models.Rebuild], error) {
	return rest.Respond(h.services.Derive.Rebuild(ctx, access.FromContext(ctx)))
}

func (h *handlers) GetCaller(ctx context.Context, _ *struct{}) (*rest.Output[models.Caller], error) {
	caller := access.FromContext(ctx)
	return rest.Respond(models.Caller{User: caller.User, Orgs: list(caller.Orgs), Teams: list(caller.Teams), Admins: list(caller.Admins), Reviewer: caller.Reviewer}, nil)
}

func list(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}
