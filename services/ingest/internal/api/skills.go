package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func (h *handlers) ListSkills(ctx context.Context, in *models.SkillQuery) (*rest.Output[models.Skills], error) {
	return rest.Respond(h.services.Catalog.List(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) GetSkill(ctx context.Context, in *models.SkillPath) (*rest.Output[models.SkillDetail], error) {
	return rest.Respond(h.services.Catalog.Get(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) UpdateSkill(ctx context.Context, in *models.UpdateSkillInput) (*rest.Output[models.Skill], error) {
	return rest.Respond(h.services.Catalog.Update(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) ListSkillEvents(ctx context.Context, in *models.EventsInput) (*rest.Output[models.Events], error) {
	return rest.Respond(h.services.Catalog.Events(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) ListEvents(ctx context.Context, in *models.EventQuery) (*rest.Output[models.Events], error) {
	return rest.Respond(h.services.Catalog.Feed(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) SetVisibility(ctx context.Context, in *models.VisibilityInput) (*rest.Output[models.Skill], error) {
	return rest.Respond(h.services.Review.SetVisibility(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) DecideVisibility(ctx context.Context, in *models.DecideSkillInput) (*rest.Output[models.Skill], error) {
	return rest.Respond(h.services.Review.DecideVisibility(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) SetOverride(ctx context.Context, in *models.OverrideInput) (*rest.Output[models.Override], error) {
	return rest.Respond(h.services.Metadata.SetOverride(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) RemoveOverride(ctx context.Context, in *models.FieldPath) (*struct{}, error) {
	return rest.Done(h.services.Metadata.ClearOverride(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) MoveChannel(ctx context.Context, in *models.ChannelInput) (*struct{}, error) {
	return rest.Done(h.services.Release.MoveChannel(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) RemoveChannel(ctx context.Context, in *models.ChannelPath) (*struct{}, error) {
	return rest.Done(h.services.Release.RemoveChannel(ctx, access.FromContext(ctx), *in))
}
