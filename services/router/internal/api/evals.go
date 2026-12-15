package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) ListEvals(ctx context.Context, in *models.EvalQuery) (*rest.Output[models.Evals], error) {
	return rest.Respond(h.services.Evals.List(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) GetEval(ctx context.Context, in *models.EvalPath) (*rest.Output[models.Eval], error) {
	return rest.Respond(h.services.Evals.Get(ctx, access.FromContext(ctx), *in))
}
