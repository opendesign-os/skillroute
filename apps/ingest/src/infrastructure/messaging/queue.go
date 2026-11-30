package messaging

import (
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

type Annotate struct {
	URI     string `json:"uri"`
	Version string `json:"version"`
}

func (Annotate) Kind() string { return "annotate" }

type Derive struct {
	URI string `json:"uri"`
}

func (Derive) Kind() string { return "derive" }

type Sync struct {
	Source int64 `json:"source"`
}

func (Sync) Kind() string { return "sync" }

type Collect struct{}

func (Collect) Kind() string { return "collect" }

type Queue = river.Client[pgx.Tx]

func New(pool *pgxpool.Pool, workers *river.Workers, poll time.Duration, log *slog.Logger) (*Queue, error) {
	config := &river.Config{
		Workers: workers,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 8}},
		Logger:  log,
		PeriodicJobs: []*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour),
			func() (river.JobArgs, *river.InsertOpts) { return Collect{}, nil }, nil)},
	}
	if poll > 0 {
		config.FetchPollInterval, config.FetchCooldown = poll, poll
	}
	return river.NewClient(riverpgxv5.New(pool), config)
}
