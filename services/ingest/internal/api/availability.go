package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func (h *handlers) ListAvailability(ctx context.Context, _ *struct{}) (*rest.Output[models.Rules], error) {
	return rest.Respond(h.services.Availability.List(ctx, iam.FromContext(ctx)))
}

func (h *handlers) SetAvailability(ctx context.Context, in *models.RuleInput) (*rest.Output[models.Rule], error) {
	return rest.Respond(h.services.Availability.Put(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) DeleteAvailability(ctx context.Context, in *models.RulePath) (*struct{}, error) {
	return rest.Done(h.services.Availability.Delete(ctx, iam.FromContext(ctx), *in))
}
