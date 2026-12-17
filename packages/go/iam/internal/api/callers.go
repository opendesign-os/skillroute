package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) GetMe(ctx context.Context, _ *struct{}) (*rest.Output[models.Me], error) {
	return rest.Respond(h.services.Me(ctx, domain.FromContext(ctx)))
}

func (h *handlers) GetRegistry(_ context.Context, _ *struct{}) (*rest.Output[models.Registry], error) {
	return rest.Respond(h.services.Describe(), nil)
}
