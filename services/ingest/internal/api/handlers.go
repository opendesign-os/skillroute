package api

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
)

type handlers struct {
	services *services.Services
	module   *iam.Module
	ping     func(context.Context) error
}
