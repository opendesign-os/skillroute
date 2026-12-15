package api

import (
	"context"
	"fmt"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
)

func (h *handlers) ReadFile(ctx context.Context, in *protocol.FilePath) (*models.Blob, error) {
	content, err := h.services.Catalog.Read(ctx, access.FromContext(ctx), *in)
	if err != nil {
		return nil, err
	}
	control := fmt.Sprintf("%s, max-age=%d", content.Scope(), skill.Period)
	if in.Version != "" {
		control = fmt.Sprintf("%s, max-age=%d, immutable", content.Scope(), skill.Forever)
	}
	return &models.Blob{ContentType: content.Type, ETag: `"` + content.Digest + `"`, CacheControl: control, Body: content.Data}, nil
}

func (h *handlers) ListCommands(ctx context.Context, _ *struct{}) (*rest.Output[protocol.Commands], error) {
	return rest.Respond(h.services.Catalog.Commands(ctx, access.FromContext(ctx)))
}
