package controllers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api/dependencies"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

func (c *Controllers) Health(ctx context.Context, _ *struct{}) (*schemas.Output[schemas.Health], error) {
	if err := c.ping(ctx); err != nil {
		return nil, huma.Error503ServiceUnavailable("数据库不可用：" + err.Error())
	}
	health := schemas.Health{Mode: "team", Database: "ok"}
	if c.personal {
		health.Mode = "personal"
	}
	return respond(health, nil)
}

func (c *Controllers) Rebuild(ctx context.Context, _ *struct{}) (*schemas.Output[schemas.Rebuild], error) {
	return respond(c.services.Derive.Rebuild(ctx, dependencies.Caller(ctx)))
}
