package models

import (
	"time"

	"github.com/opendesign-os/skillroute/services/router/internal/domain"
)

type EvalQuery struct {
	After int64 `query:"after" doc:"Pagination cursor: id of the last evaluation on the previous page; newest first"`
	Limit int32 `query:"limit" default:"20" minimum:"1" maximum:"100"`
}

type EvalPath struct {
	ID int64 `path:"id" doc:"Evaluation id"`
}

type Cell struct {
	Expected string `json:"expected" enum:"route,ambiguous,no_route" doc:"Decision labeled in the evaluation set"`
	Actual   string `json:"actual" enum:"route,ambiguous,no_route" doc:"Decision made by the router"`
	Count    int    `json:"count"`
}

type Eval struct {
	ID          int64               `json:"id"`
	CreatedAt   time.Time           `json:"created_at"`
	Dataset     string              `json:"dataset" doc:"Evaluation set name; the gate only compares against the last passing run of the same set"`
	Cases       int                 `json:"cases" doc:"Number of tasks"`
	Config      string              `json:"config" doc:"Routing configuration version"`
	Catalog     int64               `json:"catalog" doc:"Catalog version"`
	Model       string              `json:"model" doc:"Rerank model; empty without reranking"`
	Passed      bool                `json:"passed" doc:"Whether the release gate passed"`
	Baseline    *int64              `json:"baseline" nullable:"true" doc:"Id of the evaluation the gate compared against; null when there is none"`
	Scores      domain.Scores       `json:"scores" doc:"Stage metrics: recall and full are Recall@50 and FullRecall@50; hit, ndcg and coverage are Hit@1, nDCG@3 and FullCoverage@3; ece is the calibration error; cost is the mean expected cost; negative is the false recommendation rate on negative cases; success and ask are the task success and ask rates; adoption is the production adoption rate over the last 30 days; latency is the P95 latency in milliseconds"`
	Confusion   []Cell              `json:"confusion" doc:"Confusion matrix of decisions"`
	Reliability []domain.Bin        `json:"reliability" doc:"Reliability curve: calibrated probabilities in 10 bins, each with its mean probability, observed hit rate and sample count"`
	Checks      []domain.Check      `json:"checks" doc:"Gate checks: recall must not drop, hit must not drop by more than 1 percentage point, negative must not rise, latency must stay within 800 ms"`
	Calibration *domain.Calibration `json:"calibration,omitempty" doc:"Calibration fitted to this run's rerank scores, ready for the calibration setting; absent without rerank scores"`
}

type Evals struct {
	Evals []Eval `json:"evals"`
	Next  int64  `json:"next,omitzero" doc:"Cursor for the next page, passed as after; empty when there is no next page"`
}
