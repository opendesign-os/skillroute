package tasks

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/services"
)

type Annotate struct {
	river.WorkerDefaults[domain.Annotate]
	review *services.Review
}

func (w *Annotate) Timeout(*river.Job[domain.Annotate]) time.Duration {
	return 10 * time.Minute
}

func (w *Annotate) Work(ctx context.Context, job *river.Job[domain.Annotate]) error {
	return settle(w.review.Annotate(ctx, job.Args))
}

type Derive struct {
	river.WorkerDefaults[domain.Derive]
	derive *services.Derive
}

func (w *Derive) Timeout(*river.Job[domain.Derive]) time.Duration {
	return 2 * time.Minute
}

func (w *Derive) Work(ctx context.Context, job *river.Job[domain.Derive]) error {
	err := w.derive.Reconcile(ctx, job.Args)
	var status *clients.StatusError
	if errors.As(err, &status) && !clients.Temporary(err) {
		return river.JobCancel(err)
	}
	return settle(err)
}

type Sync struct {
	river.WorkerDefaults[domain.Sync]
	sources *services.Sources
}

func (w *Sync) Timeout(*river.Job[domain.Sync]) time.Duration {
	return w.sources.Timeout()
}

func (w *Sync) Work(ctx context.Context, job *river.Job[domain.Sync]) error {
	err := w.sources.Sync(ctx, job.Args)
	switch {
	case errors.Is(err, services.ErrBusy):
		return river.JobSnooze(10 * time.Second)
	case services.Expected(err):
		return river.JobCancel(err)
	}
	return err
}

type Collect struct {
	river.WorkerDefaults[domain.Collect]
	ingest *services.Ingest
	grace  time.Duration
}

func (w *Collect) Work(ctx context.Context, _ *river.Job[domain.Collect]) error {
	_, err := w.ingest.Collect(ctx, time.Now().Add(-w.grace))
	return err
}

func settle(err error) error {
	if errors.Is(err, repositories.ErrBroken) {
		return river.JobCancel(err)
	}
	return err
}

func Register(workers *river.Workers, s *services.Services, grace time.Duration) {
	river.AddWorker[domain.Annotate](workers, &Annotate{review: s.Review})
	river.AddWorker[domain.Derive](workers, &Derive{derive: s.Derive})
	river.AddWorker[domain.Sync](workers, &Sync{sources: s.Sources})
	river.AddWorker[domain.Collect](workers, &Collect{ingest: s.Ingest, grace: grace})
}
