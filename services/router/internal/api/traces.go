package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) CreateTrace(ctx context.Context, in *models.TraceInput) (*rest.Output[protocol.Trace], error) {
	caller := access.FromContext(ctx)
	if in.DryRun {
		trace, _, err := h.services.Router.Replay(ctx, caller, in.Body)
		return rest.Respond(trace, err)
	}
	return rest.Respond(h.services.Router.Route(ctx, caller, in.Body))
}
