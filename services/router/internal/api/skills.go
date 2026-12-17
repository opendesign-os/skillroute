package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func (h *handlers) ListSkills(ctx context.Context, in *protocol.SkillQuery) (*rest.Output[protocol.Skills], error) {
	return rest.Respond(h.services.Catalog.List(ctx, iam.FromContext(ctx), *in))
}

func (h *handlers) GetSkill(ctx context.Context, in *protocol.SkillPath) (*rest.Output[protocol.Manifest], error) {
	return rest.Respond(h.services.Catalog.Get(ctx, iam.FromContext(ctx), *in))
}
