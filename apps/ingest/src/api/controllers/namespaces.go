package controllers

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api/dependencies"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

func (c *Controllers) ListGrants(ctx context.Context, in *schemas.NamespacePath) (*schemas.Output[schemas.Grants], error) {
	return respond(c.services.Namespaces.Grants(ctx, dependencies.Caller(ctx), in.Namespace))
}

func (c *Controllers) Grant(ctx context.Context, in *schemas.GrantInput) (*struct{}, error) {
	grant := value_objects.Grant{Prefix: in.Namespace, Principal: in.Principal, Role: in.Body.Role}
	return done(c.services.Namespaces.Grant(ctx, dependencies.Caller(ctx), grant))
}

func (c *Controllers) RemoveGrant(ctx context.Context, in *schemas.GrantPath) (*struct{}, error) {
	return done(c.services.Namespaces.Revoke(ctx, dependencies.Caller(ctx), in.Namespace, in.Principal))
}

func (c *Controllers) GetPolicy(ctx context.Context, in *schemas.NamespacePath) (*schemas.Output[schemas.Policy], error) {
	return respond(c.services.Namespaces.Policy(ctx, dependencies.Caller(ctx), in.Namespace))
}

func (c *Controllers) SetPolicy(ctx context.Context, in *schemas.PolicyInput) (*schemas.Output[schemas.Policy], error) {
	return respond(c.services.Namespaces.SetPolicy(ctx, dependencies.Caller(ctx), in.Namespace, in.Body.Review))
}
