package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) GetStats(ctx context.Context, in *models.StatsQuery) (*rest.Output[models.Stats], error) {
	return rest.Respond(h.services.Records.Stats(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) GetUsage(ctx context.Context, in *models.UsageQuery) (*rest.Output[models.Usage], error) {
	return rest.Respond(h.services.Records.Usage(ctx, iam.FromContext(ctx), *in))
}
