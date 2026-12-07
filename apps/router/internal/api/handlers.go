package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/router/internal/services"
)

type handlers struct {
	services *services.Services
	ping     func(context.Context) error
}
