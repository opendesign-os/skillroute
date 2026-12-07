package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/access"
	"github.com/opendesign-os/skillroute/libs/go/rest"
)

func (h *handlers) ListEvals(ctx context.Context, in *models.EvalQuery) (*rest.Output[models.Evals], error) {
	return rest.Respond(h.services.Evals.List(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) GetEval(ctx context.Context, in *models.EvalPath) (*rest.Output[models.Eval], error) {
	return rest.Respond(h.services.Evals.Get(ctx, access.FromContext(ctx), *in))
}
