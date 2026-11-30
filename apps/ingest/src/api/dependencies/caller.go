package dependencies

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
)

type Verifier interface {
	Verify(ctx context.Context, token string) (entities.Caller, error)
}

type callerKey struct{}

func WithCaller(ctx context.Context, caller entities.Caller) context.Context {
	return context.WithValue(ctx, callerKey{}, caller)
}

func Caller(ctx context.Context) entities.Caller {
	caller, _ := ctx.Value(callerKey{}).(entities.Caller)
	return caller
}
