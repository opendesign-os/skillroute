package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) ListEvals(ctx context.Context, in *models.EvalQuery) (*rest.Output[models.Evals], error) {
	return rest.Respond(h.services.Evals.List(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) GetEval(ctx context.Context, in *models.EvalPath) (*rest.Output[models.Eval], error) {
	return rest.Respond(h.services.Evals.Get(ctx, iam.FromContext(ctx), *in))
}
