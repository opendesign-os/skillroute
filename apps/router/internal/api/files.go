package api

import (
	"context"
	"fmt"

	"github.com/opendesign-os/skillroute/apps/router/internal/domain"
	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/access"
	"github.com/opendesign-os/skillroute/libs/go/rest"
)

func (h *handlers) ReadFile(ctx context.Context, in *models.FilePath) (*models.Blob, error) {
	content, err := h.services.Catalog.Read(ctx, access.FromContext(ctx), *in)
	if err != nil {
		return nil, err
	}
	scope, seconds := domain.Cache(content.Public, in.Version != "")
	control := fmt.Sprintf("%s, max-age=%d", scope, seconds)
	if in.Version != "" {
		control += ", immutable"
	}
	return &models.Blob{ContentType: content.Type, ETag: `"` + content.Digest + `"`, CacheControl: control, Body: content.Data}, nil
}

func (h *handlers) ListCommands(ctx context.Context, _ *struct{}) (*rest.Output[models.Commands], error) {
	return rest.Respond(h.services.Catalog.Commands(ctx, access.FromContext(ctx)))
}
