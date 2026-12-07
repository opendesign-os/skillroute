package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/rest"
)

func (h *handlers) Health(ctx context.Context, _ *struct{}) (*rest.Output[models.Health], error) {
	if err := h.ping(ctx); err != nil {
		return nil, huma.Error503ServiceUnavailable("数据库不可用：" + err.Error())
	}
	return rest.Respond(models.Health{Database: "ok", Catalog: h.services.Router.Catalog(), Skills: h.services.Router.Size()}, nil)
}
