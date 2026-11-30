package controllers

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api/dependencies"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

func (c *Controllers) ListVersions(ctx context.Context, in *schemas.SkillPath) (*schemas.Output[schemas.Versions], error) {
	return respond(c.services.Catalog.Versions(ctx, dependencies.Caller(ctx), in.URI()))
}

func (c *Controllers) GetVersion(ctx context.Context, in *schemas.VersionPath) (*schemas.Output[schemas.VersionDetail], error) {
	return respond(c.services.Catalog.Version(ctx, dependencies.Caller(ctx), in.URI(), in.Version))
}

func (c *Controllers) WithdrawVersion(ctx context.Context, in *schemas.WithdrawInput) (*schemas.Output[schemas.Version], error) {
	return respond(c.services.Release.Withdraw(ctx, dependencies.Caller(ctx), in.URI(), in.Version, in.Body.State))
}

func (c *Controllers) DeleteVersion(ctx context.Context, in *schemas.VersionPath) (*struct{}, error) {
	return done(c.services.Release.Delete(ctx, dependencies.Caller(ctx), in.URI(), in.Version))
}

func (c *Controllers) ReviewVersion(ctx context.Context, in *schemas.DecideVersionInput) (*schemas.Output[schemas.Version], error) {
	return respond(c.services.Review.Decide(ctx, dependencies.Caller(ctx), in.URI(), in.Version, in.Body))
}

func (c *Controllers) ListReviews(ctx context.Context, _ *struct{}) (*schemas.Output[schemas.Approvals], error) {
	return respond(c.services.Review.Queue(ctx, dependencies.Caller(ctx)))
}
