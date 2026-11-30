package controllers

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api/dependencies"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

func (c *Controllers) ListSkills(ctx context.Context, in *schemas.SkillQuery) (*schemas.Output[schemas.Skills], error) {
	return respond(c.services.Catalog.List(ctx, dependencies.Caller(ctx), *in))
}

func (c *Controllers) GetSkill(ctx context.Context, in *schemas.SkillPath) (*schemas.Output[schemas.SkillDetail], error) {
	return respond(c.services.Catalog.Get(ctx, dependencies.Caller(ctx), in.URI()))
}

func (c *Controllers) UpdateSkill(ctx context.Context, in *schemas.UpdateSkillInput) (*schemas.Output[schemas.Skill], error) {
	return respond(c.services.Catalog.Update(ctx, dependencies.Caller(ctx), in.URI(), in.Body))
}

func (c *Controllers) ListEvents(ctx context.Context, in *schemas.EventsInput) (*schemas.Output[schemas.Events], error) {
	return respond(c.services.Catalog.Events(ctx, dependencies.Caller(ctx), in.URI(), in.EventQuery))
}

func (c *Controllers) SetVisibility(ctx context.Context, in *schemas.VisibilityInput) (*schemas.Output[schemas.Skill], error) {
	return respond(c.services.Review.SetVisibility(ctx, dependencies.Caller(ctx), in.URI(), in.Body.Visibility))
}

func (c *Controllers) DecideVisibility(ctx context.Context, in *schemas.DecideSkillInput) (*schemas.Output[schemas.Skill], error) {
	return respond(c.services.Review.DecideVisibility(ctx, dependencies.Caller(ctx), in.URI(), in.Body))
}

func (c *Controllers) SetOverride(ctx context.Context, in *schemas.OverrideInput) (*schemas.Output[schemas.Override], error) {
	return respond(c.services.Metadata.SetOverride(ctx, dependencies.Caller(ctx), in.URI(), in.Field, in.Body.Value))
}

func (c *Controllers) RemoveOverride(ctx context.Context, in *schemas.FieldPath) (*struct{}, error) {
	return done(c.services.Metadata.ClearOverride(ctx, dependencies.Caller(ctx), in.URI(), in.Field))
}

func (c *Controllers) MoveChannel(ctx context.Context, in *schemas.ChannelInput) (*struct{}, error) {
	return done(c.services.Release.MoveChannel(ctx, dependencies.Caller(ctx), in.URI(), in.Channel, in.Body.Version))
}

func (c *Controllers) RemoveChannel(ctx context.Context, in *schemas.ChannelPath) (*struct{}, error) {
	return done(c.services.Release.RemoveChannel(ctx, dependencies.Caller(ctx), in.URI(), in.Channel))
}
