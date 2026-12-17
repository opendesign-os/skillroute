package services

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
)

type Hooks struct {
	Resolve  func(ctx context.Context, reference domain.Reference) (node int64, id string, err error)
	Approve  func(ctx context.Context, tx pgx.Tx, caller domain.Caller, request models.Request) error
	Relocate func(ctx context.Context, tx pgx.Tx, from, to string) error
	Remove   func(ctx context.Context, tx pgx.Tx, node int64) error
	Changed  func(ctx context.Context, tx pgx.Tx, caller domain.Caller, node int64, name string, value json.RawMessage) error
	Explain  func(ctx context.Context, subject domain.Caller, reference domain.Reference) (any, error)
}
