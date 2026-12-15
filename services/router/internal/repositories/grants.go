package repositories

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/access"
)

func (s *Store) Grants(ctx context.Context, principals []string) ([]access.Grant, error) {
	rows, err := s.Queries.Grants(ctx, principals)
	grants := make([]access.Grant, len(rows))
	for i, row := range rows {
		grants[i] = access.Grant(row)
	}
	return grants, err
}
