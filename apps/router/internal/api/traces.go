package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/access"
	"github.com/opendesign-os/skillroute/libs/go/rest"
)

func (h *handlers) CreateTrace(ctx context.Context, in *models.TraceInput) (*rest.Output[models.Trace], error) {
	return rest.Respond(h.services.Router.Route(ctx, access.FromContext(ctx), in.Body, in.DryRun))
}
