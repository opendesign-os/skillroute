package repositories

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

func (s *Store) GrantsFor(ctx context.Context, principals []string) ([]access.Grant, error) {
	return grants(s.Queries.GrantsFor(ctx, principals))
}

func (s *Store) GrantsAround(ctx context.Context, prefix string) ([]access.Grant, error) {
	return grants(s.Queries.GrantsAround(ctx, prefix))
}

func grants(rows []schemas.Grant, err error) ([]access.Grant, error) {
	out := make([]access.Grant, len(rows))
	for i, row := range rows {
		out[i] = access.Grant(row)
	}
	return out, err
}
