package interfaces

import (
	"context"
	"time"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

type Source interface {
	Kind() string
	Read(ctx context.Context, request value_objects.Request) (value_objects.Snapshot, error)
}

type Remote interface {
	Source
	Locate(location value_objects.Location) (value_objects.Location, error)
	Allow(namespace string, location value_objects.Location) error
	Timeout() time.Duration
}
