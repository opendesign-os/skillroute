package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func (h *handlers) ListNamespaces(ctx context.Context, _ *struct{}) (*rest.Output[models.Namespaces], error) {
	return rest.Respond(h.services.Namespaces.List(ctx, iam.FromContext(ctx)))
}
