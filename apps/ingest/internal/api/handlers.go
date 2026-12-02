package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/services"
)

type handlers struct {
	services *services.Services
	ping     func(context.Context) error
	personal bool
}

func respond[T any](body T, err error) (*models.Output[T], error) {
	if err != nil {
		return nil, err
	}
	return &models.Output[T]{Body: body}, nil
}

func done(err error) (*struct{}, error) {
	return nil, err
}
