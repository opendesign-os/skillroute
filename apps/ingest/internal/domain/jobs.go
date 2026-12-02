package domain

import (
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

type Annotate struct {
	URI     string `json:"uri"`
	Version string `json:"version"`
}

func (Annotate) Kind() string { return "annotate" }

func (Annotate) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable, rivertype.JobStateRunning, rivertype.JobStateScheduled,
	}}}
}

type Derive struct {
	URI string `json:"uri"`
}

func (Derive) Kind() string { return "derive" }

type Sync struct {
	Source int64 `json:"source"`
}

func (Sync) Kind() string { return "sync" }

func (s Sync) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: s.Kind()}
}

type Collect struct{}

func (Collect) Kind() string { return "collect" }
