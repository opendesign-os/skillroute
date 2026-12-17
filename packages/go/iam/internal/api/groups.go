package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListGroups(ctx context.Context, input *models.GroupQuery) (*rest.Output[models.Groups], error) {
	return rest.Respond(h.services.ListGroups(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) CreateGroup(ctx context.Context, input *models.GroupInput) (*rest.Output[models.Group], error) {
	return rest.Respond(h.services.CreateGroup(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) UpdateGroup(ctx context.Context, input *models.UpdateGroupInput) (*rest.Output[models.Group], error) {
	return rest.Respond(h.services.UpdateGroup(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) DeleteGroup(ctx context.Context, input *models.GroupPath) (*struct{}, error) {
	return rest.Done(h.services.DeleteGroup(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) ListMemberships(ctx context.Context, input *models.GroupPath) (*rest.Output[models.Memberships], error) {
	return rest.Respond(h.services.ListMemberships(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) AddMembership(ctx context.Context, input *models.MembershipPath) (*struct{}, error) {
	return rest.Done(h.services.AddMembership(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) RemoveMembership(ctx context.Context, input *models.MembershipPath) (*struct{}, error) {
	return rest.Done(h.services.RemoveMembership(ctx, domain.FromContext(ctx), *input))
}
