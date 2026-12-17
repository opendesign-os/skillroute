package tasks

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
)

type annotate struct {
	river.WorkerDefaults[domain.Annotate]
	review *services.Review
}

func (w *annotate) Timeout(*river.Job[domain.Annotate]) time.Duration {
	return 10 * time.Minute
}

func (w *annotate) Work(ctx context.Context, job *river.Job[domain.Annotate]) error {
	return settle(w.review.Annotate(ctx, job.Args))
}

type derive struct {
	river.WorkerDefaults[domain.Derive]
	derive *services.Derive
}

func (w *derive) Timeout(*river.Job[domain.Derive]) time.Duration {
	return 2 * time.Minute
}

func (w *derive) Work(ctx context.Context, job *river.Job[domain.Derive]) error {
	err := w.derive.Reconcile(ctx, job.Args)
	if problem.Status(err) != 0 && !encoder.Temporary(err) {
		return river.JobCancel(err)
	}
	return settle(err)
}

type sync struct {
	river.WorkerDefaults[domain.Sync]
	sources *services.Sources
}

func (w *sync) Timeout(*river.Job[domain.Sync]) time.Duration {
	return w.sources.Timeout()
}

func (w *sync) Work(ctx context.Context, job *river.Job[domain.Sync]) error {
	err := w.sources.Sync(ctx, job.Args)
	switch {
	case errors.Is(err, services.ErrBusy):
		return river.JobSnooze(10 * time.Second)
	case problem.Status(err) != 0:
		return river.JobCancel(err)
	}
	return err
}

type poll struct {
	river.WorkerDefaults[domain.Poll]
	sources *services.Sources
}

func (w *poll) Work(ctx context.Context, _ *river.Job[domain.Poll]) error {
	return w.sources.Poll(ctx)
}

type collect struct {
	river.WorkerDefaults[domain.Collect]
	ingest *services.Ingest
}

func (w *collect) Work(ctx context.Context, job *river.Job[domain.Collect]) error {
	return w.ingest.Collect(ctx, job.Args)
}

type maintain struct {
	river.WorkerDefaults[domain.Maintain]
	module *iam.Module
}

func (w *maintain) Work(ctx context.Context, _ *river.Job[domain.Maintain]) error {
	return w.module.Maintain(ctx)
}

func settle(err error) error {
	if errors.Is(err, content.ErrBroken) {
		return river.JobCancel(err)
	}
	return err
}

func Register(workers *river.Workers, service *services.Services, module *iam.Module) {
	river.AddWorker[domain.Annotate](workers, &annotate{review: service.Review})
	river.AddWorker[domain.Derive](workers, &derive{derive: service.Derive})
	river.AddWorker[domain.Sync](workers, &sync{sources: service.Sources})
	river.AddWorker[domain.Poll](workers, &poll{sources: service.Sources})
	river.AddWorker[domain.Collect](workers, &collect{ingest: service.Ingest})
	river.AddWorker[domain.Maintain](workers, &maintain{module: module})
}
