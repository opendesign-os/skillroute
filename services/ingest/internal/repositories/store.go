package repositories

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

type Database interface {
	schemas.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Store struct {
	*schemas.Queries
	db    Database
	queue *river.Client[pgx.Tx]
}

type Tx struct {
	*schemas.Queries
	tx     pgx.Tx
	queue  *river.Client[pgx.Tx]
	queued map[river.JobArgs]bool
}

func New(db Database, queue *river.Client[pgx.Tx]) *Store {
	return &Store{Queries: schemas.New(db), db: db, queue: queue}
}

func (s *Store) Tx(ctx context.Context, fn func(tx *Tx) error) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		return fn(&Tx{Queries: s.WithTx(tx), tx: tx, queue: s.queue, queued: map[river.JobArgs]bool{}})
	})
}

func (s *Store) Change(ctx context.Context, uri string, fn func(tx *Tx, skill schemas.Skill) error) error {
	return s.Tx(ctx, func(tx *Tx) error {
		skill, err := tx.LockSkill(ctx, uri)
		if err != nil {
			return err
		}
		return fn(tx, skill)
	})
}

func (t *Tx) Enqueue(ctx context.Context, args river.JobArgs) error {
	if t.queued[args] {
		return nil
	}
	t.queued[args] = true
	_, err := t.queue.InsertTx(ctx, t.tx, args, options(args))
	return err
}

func options(args river.JobArgs) *river.InsertOpts {
	switch args.(type) {
	case domain.Annotate:
		return &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
			rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable, rivertype.JobStateRunning, rivertype.JobStateScheduled,
		}}}
	case domain.Sync:
		return &river.InsertOpts{Queue: args.Kind()}
	}
	return nil
}

func (t *Tx) Emit(ctx context.Context, e domain.Event) error {
	var detail json.RawMessage
	if e.Detail != nil {
		detail, _ = json.Marshal(e.Detail)
	}
	if err := t.Lock(ctx, "events"); err != nil {
		return err
	}
	event := schemas.InsertEventParams{Actor: e.Actor, Action: e.Action, SkillURI: zeronull.Text(e.URI), VersionID: zeronull.Text(e.Version), Detail: detail}
	if err := t.InsertEvent(ctx, event); err != nil || !e.Derived() {
		return err
	}
	return t.Enqueue(ctx, domain.Derive{URI: e.URI})
}
