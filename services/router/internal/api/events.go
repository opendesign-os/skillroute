package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListEvents(ctx context.Context, in *protocol.EventQuery) (*rest.Output[protocol.Events], error) {
	return rest.Respond(h.services.Catalog.Events(ctx, iam.FromContext(ctx), *in))
}
