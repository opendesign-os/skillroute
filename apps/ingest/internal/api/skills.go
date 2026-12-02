package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
)

func (h *handlers) ListSkills(ctx context.Context, in *models.SkillQuery) (*models.Output[models.Skills], error) {
	return respond(h.services.Catalog.List(ctx, Caller(ctx), *in))
}

func (h *handlers) GetSkill(ctx context.Context, in *models.SkillPath) (*models.Output[models.SkillDetail], error) {
	return respond(h.services.Catalog.Get(ctx, Caller(ctx), *in))
}

func (h *handlers) UpdateSkill(ctx context.Context, in *models.UpdateSkillInput) (*models.Output[models.Skill], error) {
	return respond(h.services.Catalog.Update(ctx, Caller(ctx), *in))
}

func (h *handlers) ListEvents(ctx context.Context, in *models.EventsInput) (*models.Output[models.Events], error) {
	return respond(h.services.Catalog.Events(ctx, Caller(ctx), *in))
}

func (h *handlers) SetVisibility(ctx context.Context, in *models.VisibilityInput) (*models.Output[models.Skill], error) {
	return respond(h.services.Review.SetVisibility(ctx, Caller(ctx), *in))
}

func (h *handlers) DecideVisibility(ctx context.Context, in *models.DecideSkillInput) (*models.Output[models.Skill], error) {
	return respond(h.services.Review.DecideVisibility(ctx, Caller(ctx), *in))
}

func (h *handlers) SetOverride(ctx context.Context, in *models.OverrideInput) (*models.Output[models.Override], error) {
	return respond(h.services.Metadata.SetOverride(ctx, Caller(ctx), *in))
}

func (h *handlers) RemoveOverride(ctx context.Context, in *models.FieldPath) (*struct{}, error) {
	return done(h.services.Metadata.ClearOverride(ctx, Caller(ctx), *in))
}

func (h *handlers) MoveChannel(ctx context.Context, in *models.ChannelInput) (*struct{}, error) {
	return done(h.services.Release.MoveChannel(ctx, Caller(ctx), *in))
}

func (h *handlers) RemoveChannel(ctx context.Context, in *models.ChannelPath) (*struct{}, error) {
	return done(h.services.Release.RemoveChannel(ctx, Caller(ctx), *in))
}
