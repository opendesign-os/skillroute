package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func (h *handlers) Health(ctx context.Context, _ *struct{}) (*rest.Output[protocol.Health], error) {
	if err := h.ping(ctx); err != nil {
		return nil, problem.Unavailable("Database unavailable: %v", err)
	}
	return rest.Respond(protocol.Health{Database: "ok"}, nil)
}

func (h *handlers) Rebuild(ctx context.Context, _ *struct{}) (*rest.Output[models.Rebuild], error) {
	return rest.Respond(h.services.Derive.Rebuild(ctx, access.FromContext(ctx)))
}

func (h *handlers) GetCaller(ctx context.Context, _ *struct{}) (*rest.Output[models.Caller], error) {
	caller := access.FromContext(ctx)
	return rest.Respond(models.Caller{User: caller.User, Orgs: caller.Orgs, Teams: caller.Teams, Admins: caller.Admins, Reviewer: caller.Reviewer}, nil)
}
