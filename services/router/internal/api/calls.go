package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) CreateCalls(ctx context.Context, in *models.ReportInput) (*struct{}, error) {
	return rest.Done(h.services.Calls.Report(ctx, iam.FromContext(ctx), in.Body))
}

func (h *handlers) ListCalls(ctx context.Context, in *models.CallQuery) (*rest.Output[models.Calls], error) {
	return rest.Respond(h.services.Calls.List(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) ListCallFacets(ctx context.Context, in *models.CallFilter) (*rest.Output[models.Facets], error) {
	return rest.Respond(h.services.Calls.Facets(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) ExportCalls(ctx context.Context, in *models.CallExport) (*models.Download, error) {
	download, err := h.services.Calls.Export(ctx, iam.FromContext(ctx), *in)
	if err != nil {
		return nil, err
	}
	return &download, nil
}
