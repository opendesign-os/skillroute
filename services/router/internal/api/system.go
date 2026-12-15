package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) Health(ctx context.Context, _ *struct{}) (*rest.Output[protocol.Health], error) {
	if err := h.ping(ctx); err != nil {
		return nil, problem.Unavailable("Database unavailable: %v", err)
	}
	return rest.Respond(protocol.Health{Database: "ok", Catalog: h.services.Router.Catalog(), Skills: h.services.Router.Size()}, nil)
}
