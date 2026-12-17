package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListAudits(ctx context.Context, input *models.AuditQuery) (*rest.Output[models.Audits], error) {
	return rest.Respond(h.services.ListAudits(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) FacetAudits(ctx context.Context, input *models.FacetQuery) (*rest.Output[models.AuditFacets], error) {
	return rest.Respond(h.services.FacetAudits(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) ExportAudits(ctx context.Context, input *models.ExportQuery) (*models.Export, error) {
	export, err := h.services.ExportAudits(ctx, domain.FromContext(ctx), *input)
	if err != nil {
		return nil, err
	}
	return &export, nil
}
