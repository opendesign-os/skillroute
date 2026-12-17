package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListRoles(ctx context.Context, input *models.RoleQuery) (*rest.Output[models.Roles], error) {
	return rest.Respond(h.services.ListRoles(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) CreateRole(ctx context.Context, input *models.RoleInput) (*rest.Output[models.Role], error) {
	return rest.Respond(h.services.CreateRole(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) UpdateRole(ctx context.Context, input *models.UpdateRoleInput) (*rest.Output[models.Role], error) {
	return rest.Respond(h.services.UpdateRole(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) DeleteRole(ctx context.Context, input *models.RolePath) (*struct{}, error) {
	return rest.Done(h.services.DeleteRole(ctx, domain.FromContext(ctx), *input))
}
