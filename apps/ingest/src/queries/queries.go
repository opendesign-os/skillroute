package queries

import (
	"slices"

	"github.com/Masterminds/squirrel"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
)

type Queries struct {
	db database.DB
}

func New(db database.DB) *Queries {
	return &Queries{db: db}
}

func covered(column string, prefixes []string) squirrel.Sqlizer {
	if slices.Contains(prefixes, value_objects.Everything) {
		return squirrel.Expr("true")
	}
	matches := squirrel.Or{}
	for _, prefix := range prefixes {
		matches = append(matches, squirrel.Expr("starts_with("+column+" || '/', ?::text)", value_objects.Scheme+prefix+"/"))
	}
	return matches
}
