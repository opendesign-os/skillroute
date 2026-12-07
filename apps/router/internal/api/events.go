package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/access"
	"github.com/opendesign-os/skillroute/libs/go/rest"
)

func (h *handlers) ListEvents(ctx context.Context, in *models.EventQuery) (*rest.Output[models.Events], error) {
	return rest.Respond(h.services.Catalog.Events(ctx, access.FromContext(ctx), *in))
}
