package domain

import (
	"context"
	"time"
)

type Source interface {
	Kind() string
	Read(ctx context.Context, request Request) (Snapshot, error)
}

type Remote interface {
	Source
	Locate(location Location) (Location, error)
	Allow(namespace string, location Location) error
	Timeout() time.Duration
}
