package controllers

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api/dependencies"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

func (c *Controllers) Upload(ctx context.Context, in *schemas.UploadInput) (*schemas.Output[schemas.Outcomes], error) {
	return respond(c.services.Ingest.Upload(ctx, dependencies.Caller(ctx), in.Upload, in.RawBody))
}

func (c *Controllers) ListSources(ctx context.Context, in *schemas.SourceQuery) (*schemas.Output[schemas.Sources], error) {
	return respond(c.services.Sources.List(ctx, dependencies.Caller(ctx), in.Namespace))
}

func (c *Controllers) BindSource(ctx context.Context, in *schemas.BindInput) (*schemas.Output[schemas.Source], error) {
	return respond(c.services.Sources.Bind(ctx, dependencies.Caller(ctx), in.Body))
}

func (c *Controllers) UnbindSource(ctx context.Context, in *schemas.SourcePath) (*struct{}, error) {
	return done(c.services.Sources.Unbind(ctx, dependencies.Caller(ctx), in.ID))
}

func (c *Controllers) SyncSource(ctx context.Context, in *schemas.SourcePath) (*schemas.Output[schemas.Outcomes], error) {
	return respond(c.services.Sources.SyncNow(ctx, dependencies.Caller(ctx), in.ID))
}

func (c *Controllers) Push(ctx context.Context, in *schemas.PushInput) (*schemas.Output[schemas.Push], error) {
	return respond(c.services.Sources.Push(ctx, in.Signature, in.Token, in.RawBody))
}
