package tasks

import (
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"github.com/riverqueue/rivercontrib/otelriver"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

func Queue(pool *pgxpool.Pool, workers *river.Workers, log *slog.Logger, poll time.Duration) (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 8}, domain.Sync{}.Kind(): {MaxWorkers: 4}},
		Logger:  log,
		Plugins: []rivertype.Plugin{otelriver.NewMiddleware(&otelriver.MiddlewareConfig{EnableTracePropagation: true, EnableWorkSpanJobKindSuffix: true})},
		PeriodicJobs: []*river.PeriodicJob{
			periodic(domain.Collect{}, 24*time.Hour),
			periodic(domain.Poll{}, poll),
			periodic(domain.Maintain{}, time.Hour),
		},
	})
}

func periodic(job river.JobArgs, interval time.Duration) *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(interval), func() (river.JobArgs, *river.InsertOpts) { return job, nil }, &river.PeriodicJobOpts{RunOnStart: true})
}
