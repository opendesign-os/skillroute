package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/access"
	"github.com/opendesign-os/skillroute/libs/go/rest"
)

func (h *handlers) GetStats(ctx context.Context, in *models.StatsQuery) (*rest.Output[models.Stats], error) {
	return rest.Respond(h.services.Records.Stats(ctx, access.FromContext(ctx), *in))
}
