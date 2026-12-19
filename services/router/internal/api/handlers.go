package api

import (
	"context"
	"log/slog"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

type handlers struct {
	services *services.Services
	module   *iam.Module
	guard    *iam.Guard
	prefix   string
	ping     func(context.Context) error
	log      *slog.Logger
}
