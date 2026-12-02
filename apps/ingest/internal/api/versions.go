package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
)

func (h *handlers) ListVersions(ctx context.Context, in *models.SkillPath) (*models.Output[models.Versions], error) {
	return respond(h.services.Catalog.Versions(ctx, Caller(ctx), *in))
}

func (h *handlers) GetVersion(ctx context.Context, in *models.VersionPath) (*models.Output[models.VersionDetail], error) {
	return respond(h.services.Catalog.Version(ctx, Caller(ctx), *in))
}

func (h *handlers) WithdrawVersion(ctx context.Context, in *models.WithdrawInput) (*models.Output[models.Version], error) {
	return respond(h.services.Release.Withdraw(ctx, Caller(ctx), *in))
}

func (h *handlers) DeleteVersion(ctx context.Context, in *models.VersionPath) (*struct{}, error) {
	return done(h.services.Release.Delete(ctx, Caller(ctx), *in))
}

func (h *handlers) ReviewVersion(ctx context.Context, in *models.DecideVersionInput) (*models.Output[models.Version], error) {
	return respond(h.services.Review.Decide(ctx, Caller(ctx), *in))
}

func (h *handlers) ListReviews(ctx context.Context, _ *struct{}) (*models.Output[models.Approvals], error) {
	return respond(h.services.Review.Queue(ctx, Caller(ctx)))
}
