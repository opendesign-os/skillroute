package api

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/services"
)

type handlers struct {
	services *services.Services
}

func Register(public, secured huma.API, services *services.Services) {
	handler := &handlers{services: services}
	register(handler.session(public), secured, handler)
}
