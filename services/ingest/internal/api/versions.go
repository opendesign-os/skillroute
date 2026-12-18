package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func (h *handlers) ListVersions(ctx context.Context, in *models.SkillPath) (*rest.Output[models.Versions], error) {
	return rest.Respond(h.services.Catalog.Versions(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) CreateVersion(ctx context.Context, in *models.RevisionInput) (*rest.Output[models.Results], error) {
	return rest.Respond(h.services.Ingest.Update(ctx, iam.FromContext(ctx), in.Update()))
}

func (h *handlers) GetVersion(ctx context.Context, in *models.VersionPath) (*rest.Output[models.VersionDetail], error) {
	return rest.Respond(h.services.Catalog.Version(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) WithdrawVersion(ctx context.Context, in *models.WithdrawInput) (*rest.Output[models.Version], error) {
	return rest.Respond(h.services.Release.Withdraw(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) DeleteVersion(ctx context.Context, in *models.VersionPath) (*struct{}, error) {
	return rest.Done(h.services.Release.Delete(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) ReviewVersion(ctx context.Context, in *models.DecideVersionInput) (*rest.Output[models.Version], error) {
	return rest.Respond(h.services.Review.Decide(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) ListReviews(ctx context.Context, _ *struct{}) (*rest.Output[models.Approvals], error) {
	return rest.Respond(h.services.Review.Queue(ctx, iam.FromContext(ctx)))
}

func (h *handlers) EraseBlob(ctx context.Context, in *models.BlobPath) (*rest.Output[models.Erasure], error) {
	return rest.Respond(h.services.Release.Erase(ctx, iam.FromContext(ctx), *in))
}
