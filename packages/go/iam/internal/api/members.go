package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListMembers(ctx context.Context, input *models.MemberQuery) (*rest.Output[models.Members], error) {
	return rest.Respond(h.services.ListMembers(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) GetMember(ctx context.Context, input *models.MemberPath) (*rest.Output[models.Member], error) {
	return rest.Respond(h.services.GetMember(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) InviteMember(ctx context.Context, input *models.InviteInput) (*rest.Output[models.Member], error) {
	return rest.Respond(h.services.InviteMember(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) UpdateMember(ctx context.Context, input *models.UpdateMemberInput) (*rest.Output[models.Member], error) {
	return rest.Respond(h.services.UpdateMember(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) DeleteMember(ctx context.Context, input *models.MemberPath) (*struct{}, error) {
	return rest.Done(h.services.DeleteMember(ctx, domain.FromContext(ctx), *input))
}
