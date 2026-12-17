package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListTenants(ctx context.Context, _ *struct{}) (*rest.Output[models.Tenants], error) {
	account, _, err := h.account(ctx)
	if err != nil {
		return nil, err
	}
	return rest.Respond(h.services.ListTenants(ctx, account))
}

func (h *handlers) CreateTenant(ctx context.Context, input *models.TenantInput) (*rest.Output[models.Tenant], error) {
	account, address, err := h.account(ctx)
	if err != nil {
		return nil, err
	}
	return rest.Respond(h.services.CreateTenant(ctx, account, address, *input))
}

func (h *handlers) SelectTenant(ctx context.Context, input *models.TenantPath) (*rest.Output[models.Tenant], error) {
	account, address, err := h.account(ctx)
	if err != nil {
		return nil, err
	}
	return rest.Respond(h.services.SelectTenant(ctx, account, address, *input))
}
