package services

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

type Archive struct{}

func (a Archive) Kind() string {
	return "zip"
}

func (a Archive) Read(_ context.Context, request value_objects.Request) (value_objects.Snapshot, error) {
	entries, err := Unzip(request.Body)
	return value_objects.Snapshot{Origin: value_objects.Origin{Kind: a.Kind()}, Entries: entries}, err
}
