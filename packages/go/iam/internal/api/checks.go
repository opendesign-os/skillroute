package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) Check(ctx context.Context, input *models.CheckInput) (*rest.Output[models.Explanation], error) {
	return rest.Respond(h.services.Check(ctx, domain.FromContext(ctx), *input))
}
