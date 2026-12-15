package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) GetStats(ctx context.Context, in *models.StatsQuery) (*rest.Output[models.Stats], error) {
	return rest.Respond(h.services.Records.Stats(ctx, access.FromContext(ctx), *in))
}
