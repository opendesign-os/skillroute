package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/rest"
)

func (h *handlers) CreateOutcome(ctx context.Context, in *models.OutcomeInput) (*struct{}, error) {
	return rest.Done(h.services.Router.Feedback(ctx, in.Body))
}
