package repositories

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/messaging"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/queries"
)

type Store struct {
	*queries.Queries
	*Writer
	Pool  *pgxpool.Pool
	Queue *messaging.Queue
}

type Tx struct {
	*queries.Queries
	*Writer
	tx     pgx.Tx
	queue  *messaging.Queue
	queued map[river.JobArgs]bool
}

func New(pool *pgxpool.Pool, queue *messaging.Queue) *Store {
	return &Store{Queries: queries.New(pool), Writer: &Writer{db: pool}, Pool: pool, Queue: queue}
}

func (s *Store) Tx(ctx context.Context, fn func(tx *Tx) error) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		return fn(&Tx{Queries: queries.New(tx), Writer: &Writer{db: tx}, tx: tx, queue: s.Queue, queued: map[river.JobArgs]bool{}})
	})
}

func (s *Store) Change(ctx context.Context, uri string, fn func(tx *Tx, skill models.Skill) error) error {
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
	_, err := t.queue.InsertTx(ctx, t.tx, args, nil)
	return err
}

func (t *Tx) Emit(ctx context.Context, e events.Event) error {
	var detail json.RawMessage
	if e.Detail != nil {
		detail, _ = json.Marshal(e.Detail)
	}
	if err := t.Lock(ctx, "events"); err != nil {
		return err
	}
	err := t.InsertEvent(ctx, models.Event{Actor: e.Actor, Action: e.Action, SkillURI: zeronull.Text(e.URI), VersionID: zeronull.Text(e.Version), Detail: detail})
	if err != nil || !e.Derived() {
		return err
	}
	return t.Enqueue(ctx, messaging.Derive{URI: e.URI})
}
