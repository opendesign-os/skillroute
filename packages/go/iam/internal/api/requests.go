package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListRequests(ctx context.Context, input *models.RequestQuery) (*rest.Output[models.Requests], error) {
	return rest.Respond(h.services.ListRequests(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) CreateRequest(ctx context.Context, input *models.RequestInput) (*rest.Output[models.Request], error) {
	return rest.Respond(h.services.CreateRequest(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) ApproveRequest(ctx context.Context, input *models.ResolveInput) (*rest.Output[models.Request], error) {
	return rest.Respond(h.services.ApproveRequest(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) RejectRequest(ctx context.Context, input *models.ResolveInput) (*rest.Output[models.Request], error) {
	return rest.Respond(h.services.RejectRequest(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) CancelRequest(ctx context.Context, input *models.ResolveInput) (*rest.Output[models.Request], error) {
	return rest.Respond(h.services.CancelRequest(ctx, domain.FromContext(ctx), *input))
}
