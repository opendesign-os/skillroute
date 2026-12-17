package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) CreateTrace(ctx context.Context, in *models.TraceInput) (*rest.Output[protocol.Trace], error) {
	caller := iam.FromContext(ctx)
	if in.DryRun {
		return rest.Respond(h.services.Router.Replay(ctx, caller, in.Body))
	}
	return rest.Respond(h.services.Router.Route(ctx, caller, in.Body))
}
