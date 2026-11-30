package tasks

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/external"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/messaging"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/storage"
	"github.com/opendesign-os/skillroute/apps/ingest/src/services"
)

type Annotate struct {
	river.WorkerDefaults[messaging.Annotate]
	review *services.Review
}

func (w *Annotate) Timeout(*river.Job[messaging.Annotate]) time.Duration {
	return 10 * time.Minute
}

func (w *Annotate) Work(ctx context.Context, job *river.Job[messaging.Annotate]) error {
	return settle(w.review.Annotate(ctx, job.Args.URI, job.Args.Version))
}

type Derive struct {
	river.WorkerDefaults[messaging.Derive]
	derive *services.Derive
}

func (w *Derive) Timeout(*river.Job[messaging.Derive]) time.Duration {
	return 2 * time.Minute
}

func (w *Derive) Work(ctx context.Context, job *river.Job[messaging.Derive]) error {
	err := w.derive.Reconcile(ctx, job.Args.URI)
	var status *external.StatusError
	if errors.As(err, &status) && !external.Temporary(err) {
		return river.JobCancel(err)
	}
	return settle(err)
}

type Sync struct {
	river.WorkerDefaults[messaging.Sync]
	sources *services.Sources
}

func (w *Sync) Timeout(*river.Job[messaging.Sync]) time.Duration {
	return w.sources.Timeout() + time.Minute
}

func (w *Sync) Work(ctx context.Context, job *river.Job[messaging.Sync]) error {
	err := w.sources.Sync(ctx, job.Args.Source)
	if services.Expected(err) {
		return river.JobCancel(err)
	}
	return err
}

type Collect struct {
	river.WorkerDefaults[messaging.Collect]
	ingest *services.Ingest
	grace  time.Duration
}

func (w *Collect) Work(ctx context.Context, _ *river.Job[messaging.Collect]) error {
	_, err := w.ingest.Collect(ctx, time.Now().Add(-w.grace))
	return err
}

func settle(err error) error {
	if errors.Is(err, storage.ErrBroken) {
		return river.JobCancel(err)
	}
	return err
}

func Register(workers *river.Workers, s *services.Services, grace time.Duration) {
	river.AddWorker[messaging.Annotate](workers, &Annotate{review: s.Review})
	river.AddWorker[messaging.Derive](workers, &Derive{derive: s.Derive})
	river.AddWorker[messaging.Sync](workers, &Sync{sources: s.Sources})
	river.AddWorker[messaging.Collect](workers, &Collect{ingest: s.Ingest, grace: grace})
}
