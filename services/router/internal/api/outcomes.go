package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) CreateOutcome(ctx context.Context, in *models.OutcomeInput) (*struct{}, error) {
	return rest.Done(h.services.Router.Feedback(ctx, iam.FromContext(ctx), in.Body))
}
