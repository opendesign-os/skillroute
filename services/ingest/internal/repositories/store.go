package repositories

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

type Database interface {
	schemas.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Store struct {
	*schemas.Queries
	database Database
	queue    *river.Client[pgx.Tx]
}

type Tx struct {
	pgx.Tx
	*schemas.Queries
	queue  *river.Client[pgx.Tx]
	queued map[river.JobArgs]bool
}

func New(database Database, queue *river.Client[pgx.Tx]) *Store {
	return &Store{Queries: schemas.New(database), database: database, queue: queue}
}

func (s *Store) Tx(ctx context.Context, run func(tx *Tx) error) error {
	return pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		return run(s.Bind(tx))
	})
}

func (s *Store) Bind(tx pgx.Tx) *Tx {
	return &Tx{Tx: tx, Queries: s.WithTx(tx), queue: s.queue, queued: map[river.JobArgs]bool{}}
}

func (s *Store) Change(ctx context.Context, uri string, run func(tx *Tx, skill schemas.Skill) error) error {
	return s.Tx(ctx, func(tx *Tx) error {
		skill, err := tx.LockSkill(ctx, uri)
		if err != nil {
			return err
		}
		return run(tx, skill)
	})
}

var unfinished = river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
	rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable, rivertype.JobStateRunning, rivertype.JobStateScheduled,
}}

func (t *Tx) Enqueue(ctx context.Context, job river.JobArgs) error {
	if t.queued[job] {
		return nil
	}
	t.queued[job] = true
	settings := options(job)
	_, err := t.queue.InsertTx(ctx, t.Tx, job, &settings)
	return err
}

func (t *Tx) Schedule(ctx context.Context, job river.JobArgs, at time.Time) error {
	settings := options(job)
	settings.ScheduledAt, settings.UniqueOpts = at, unfinished
	_, err := t.queue.InsertTx(ctx, t.Tx, job, &settings)
	return err
}

func options(job river.JobArgs) river.InsertOpts {
	switch job.(type) {
	case domain.Annotate:
		return river.InsertOpts{UniqueOpts: unfinished}
	case domain.Sync:
		return river.InsertOpts{Queue: job.Kind()}
	}
	return river.InsertOpts{}
}

func (t *Tx) Record(ctx context.Context, caller iam.Caller, action string, node int64, object iam.Reference, details any) error {
	return iam.Write(ctx, t.Tx, caller, iam.Record{Action: action, Node: node, Object: object, Details: details})
}

func (t *Tx) Emit(ctx context.Context, event domain.Event) error {
	var detail json.RawMessage
	if event.Detail != nil {
		detail, _ = json.Marshal(event.Detail)
	}
	if err := iam.Order(ctx, t.Tx); err != nil {
		return err
	}
	row := schemas.InsertEventParams{Action: event.Action, SkillURI: zeronull.Text(event.URI), VersionID: zeronull.Text(event.Version), NodeID: zeronull.Int8(event.Node), Detail: detail}
	if err := t.InsertEvent(ctx, row); err != nil || !event.Derived() {
		return err
	}
	return t.Enqueue(ctx, domain.Derive{URI: event.URI})
}
