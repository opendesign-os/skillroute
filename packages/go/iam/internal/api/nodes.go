package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListNodes(ctx context.Context, input *models.NodeQuery) (*rest.Output[models.Nodes], error) {
	return rest.Respond(h.services.ListNodes(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) CreateNode(ctx context.Context, input *models.NodeInput) (*rest.Output[models.Node], error) {
	return rest.Respond(h.services.CreateNode(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) UpdateNode(ctx context.Context, input *models.UpdateNodeInput) (*rest.Output[models.Node], error) {
	return rest.Respond(h.services.UpdateNode(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) DeleteNode(ctx context.Context, input *models.NodePath) (*struct{}, error) {
	return rest.Done(h.services.DeleteNode(ctx, domain.FromContext(ctx), *input))
}
