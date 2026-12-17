package iam

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/services"
)

func Write(ctx context.Context, tx pgx.Tx, caller Caller, records ...Record) error {
	return services.Write(ctx, schemas.New(tx), caller, records...)
}

func Order(ctx context.Context, tx pgx.Tx) error {
	return services.Order(ctx, schemas.New(tx))
}
