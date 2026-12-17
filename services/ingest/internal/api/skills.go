package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func (h *handlers) ListSkills(ctx context.Context, in *models.SkillQuery) (*rest.Output[models.Skills], error) {
	return rest.Respond(h.services.Catalog.List(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) GetSkill(ctx context.Context, in *models.SkillPath) (*rest.Output[models.SkillDetail], error) {
	return rest.Respond(h.services.Catalog.Get(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) UpdateSkill(ctx context.Context, in *models.UpdateSkillInput) (*rest.Output[models.Skill], error) {
	return rest.Respond(h.services.Catalog.Update(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) DeleteSkill(ctx context.Context, in *models.SkillPath) (*struct{}, error) {
	return rest.Done(h.services.Catalog.Delete(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) SetVisibility(ctx context.Context, in *models.VisibilityInput) (*rest.Output[models.Skill], error) {
	return rest.Respond(h.services.Review.SetVisibility(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) DecideVisibility(ctx context.Context, in *models.DecideSkillInput) (*rest.Output[models.Skill], error) {
	return rest.Respond(h.services.Review.DecideVisibility(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) SetOverride(ctx context.Context, in *models.OverrideInput) (*rest.Output[models.Override], error) {
	return rest.Respond(h.services.Metadata.SetOverride(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) RemoveOverride(ctx context.Context, in *models.FieldPath) (*struct{}, error) {
	return rest.Done(h.services.Metadata.ClearOverride(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) MoveChannel(ctx context.Context, in *models.ChannelInput) (*struct{}, error) {
	return rest.Done(h.services.Release.MoveChannel(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) RemoveChannel(ctx context.Context, in *models.ChannelPath) (*struct{}, error) {
	return rest.Done(h.services.Release.RemoveChannel(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) ListSkillAudits(ctx context.Context, in *models.HistoryInput) (*rest.Output[iam.Audits], error) {
	return rest.Respond(h.services.Catalog.History(ctx, iam.FromContext(ctx), *in))
}
