package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListSettings(ctx context.Context, input *models.NodePath) (*rest.Output[models.Settings], error) {
	return rest.Respond(h.services.ListSettings(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) PutSetting(ctx context.Context, input *models.PutSettingInput) (*rest.Output[models.Setting], error) {
	return rest.Respond(h.services.PutSetting(ctx, domain.FromContext(ctx), *input))
}

func (h *handlers) DeleteSetting(ctx context.Context, input *models.SettingPath) (*struct{}, error) {
	return rest.Done(h.services.DeleteSetting(ctx, domain.FromContext(ctx), *input))
}
