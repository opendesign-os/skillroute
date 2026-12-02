package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
)

func (h *handlers) ListGrants(ctx context.Context, in *models.NamespacePath) (*models.Output[models.Grants], error) {
	return respond(h.services.Namespaces.Grants(ctx, Caller(ctx), *in))
}

func (h *handlers) Grant(ctx context.Context, in *models.GrantInput) (*struct{}, error) {
	return done(h.services.Namespaces.Grant(ctx, Caller(ctx), *in))
}

func (h *handlers) RemoveGrant(ctx context.Context, in *models.GrantPath) (*struct{}, error) {
	return done(h.services.Namespaces.Revoke(ctx, Caller(ctx), *in))
}

func (h *handlers) GetPolicy(ctx context.Context, in *models.NamespacePath) (*models.Output[models.Policy], error) {
	return respond(h.services.Namespaces.Policy(ctx, Caller(ctx), *in))
}

func (h *handlers) SetPolicy(ctx context.Context, in *models.PolicyInput) (*models.Output[models.Policy], error) {
	return respond(h.services.Namespaces.SetPolicy(ctx, Caller(ctx), *in))
}
