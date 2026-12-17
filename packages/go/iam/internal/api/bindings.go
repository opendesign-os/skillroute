package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListBindings(ctx context.Context, input *models.BindingQuery) (*rest.Output[models.Bindings], error) {
	return rest.Respond(h.services.ListBindings(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) CreateBinding(ctx context.Context, input *models.BindingInput) (*rest.Output[models.Binding], error) {
	return rest.Respond(h.services.CreateBinding(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) DeleteBinding(ctx context.Context, input *models.BindingPath) (*struct{}, error) {
	return rest.Done(h.services.DeleteBinding(ctx, domain.FromContext(ctx), *input))
}
