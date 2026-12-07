package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/access"
	"github.com/opendesign-os/skillroute/libs/go/rest"
)

func (h *handlers) ListSkills(ctx context.Context, in *models.SkillQuery) (*rest.Output[models.Skills], error) {
	return rest.Respond(h.services.Catalog.List(ctx, access.FromContext(ctx), *in))
}

func (h *handlers) GetSkill(ctx context.Context, in *models.SkillPath) (*rest.Output[models.Manifest], error) {
	return rest.Respond(h.services.Catalog.Get(ctx, access.FromContext(ctx), *in))
}
