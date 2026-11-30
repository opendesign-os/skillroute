package controllers

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
	"github.com/opendesign-os/skillroute/apps/ingest/src/services"
)

type Controllers struct {
	services *services.Services
	ping     func(context.Context) error
	personal bool
}

func New(s *services.Services, ping func(context.Context) error, personal bool) *Controllers {
	return &Controllers{services: s, ping: ping, personal: personal}
}

func respond[T any](body T, err error) (*schemas.Output[T], error) {
	if err != nil {
		return nil, err
	}
	return &schemas.Output[T]{Body: body}, nil
}

func done(err error) (*struct{}, error) {
	return nil, err
}
