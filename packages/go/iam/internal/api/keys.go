package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListKeys(ctx context.Context, input *models.KeyQuery) (*rest.Output[models.Keys], error) {
	return rest.Respond(h.services.ListKeys(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) CreateKey(ctx context.Context, input *models.KeyInput) (*rest.Output[models.KeySecret], error) {
	return rest.Respond(h.services.CreateKey(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) RotateKey(ctx context.Context, input *models.KeyPath) (*rest.Output[models.KeySecret], error) {
	return rest.Respond(h.services.RotateKey(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) RevokeKey(ctx context.Context, input *models.KeyPath) (*rest.Output[models.Key], error) {
	return rest.Respond(h.services.RevokeKey(ctx, domain.FromContext(ctx), *input))
}
