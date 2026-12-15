package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func (h *handlers) ListNamespaces(ctx context.Context, _ *struct{}) (*rest.Output[models.Namespaces], error) {
	return rest.Respond(h.services.Namespaces.List(ctx, access.FromContext(ctx)))
}

func (h *handlers) ListGrants(ctx context.Context, in *models.NamespacePath) (*rest.Output[models.Grants], error) {
	return rest.Respond(h.services.Namespaces.Grants(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) Grant(ctx context.Context, in *models.GrantInput) (*struct{}, error) {
	return rest.Done(h.services.Namespaces.Grant(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) RemoveGrant(ctx context.Context, in *models.GrantPath) (*struct{}, error) {
	return rest.Done(h.services.Namespaces.Revoke(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) GetPolicy(ctx context.Context, in *models.NamespacePath) (*rest.Output[models.Policy], error) {
	return rest.Respond(h.services.Namespaces.Policy(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) SetPolicy(ctx context.Context, in *models.PolicyInput) (*rest.Output[models.Policy], error) {
	return rest.Respond(h.services.Namespaces.SetPolicy(ctx, access.FromContext(ctx), *in))
}
