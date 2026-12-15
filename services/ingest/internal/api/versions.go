package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func (h *handlers) ListVersions(ctx context.Context, in *models.SkillPath) (*rest.Output[models.Versions], error) {
	return rest.Respond(h.services.Catalog.Versions(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) GetVersion(ctx context.Context, in *models.VersionPath) (*rest.Output[models.VersionDetail], error) {
	return rest.Respond(h.services.Catalog.Version(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) WithdrawVersion(ctx context.Context, in *models.WithdrawInput) (*rest.Output[models.Version], error) {
	return rest.Respond(h.services.Release.Withdraw(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) DeleteVersion(ctx context.Context, in *models.VersionPath) (*struct{}, error) {
	return rest.Done(h.services.Release.Delete(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) ReviewVersion(ctx context.Context, in *models.DecideVersionInput) (*rest.Output[models.Version], error) {
	return rest.Respond(h.services.Review.Decide(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) ListReviews(ctx context.Context, _ *struct{}) (*rest.Output[models.Approvals], error) {
	return rest.Respond(h.services.Review.Queue(ctx, access.FromContext(ctx)))
}
