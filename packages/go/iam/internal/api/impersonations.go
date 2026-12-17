package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) Impersonate(ctx context.Context, input *models.ImpersonationInput) (*rest.Output[models.Impersonation], error) {
	return rest.Respond(h.services.Impersonate(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) EndImpersonation(ctx context.Context, input *models.ImpersonationPath) (*struct{}, error) {
	return rest.Done(h.services.EndImpersonation(ctx, domain.FromContext(ctx), *input))
}
