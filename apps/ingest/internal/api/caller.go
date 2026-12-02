package api

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
)

type Verifier interface {
	Verify(ctx context.Context, token string) (domain.Caller, error)
}

type callerKey struct{}

func WithCaller(ctx context.Context, caller domain.Caller) context.Context {
	return context.WithValue(ctx, callerKey{}, caller)
}

func Caller(ctx context.Context) domain.Caller {
	caller, _ := ctx.Value(callerKey{}).(domain.Caller)
	return caller
}
