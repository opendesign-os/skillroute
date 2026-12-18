package models

import (
	"time"

	"github.com/opendesign-os/skillroute/services/router/internal/domain"
)

type EvalQuery struct {
	After int64 `query:"after" doc:"Pagination cursor: next from the previous page, an evaluation id; only older runs follow; omitted or 0 starts at the newest run"`
	Limit int32 `query:"limit" default:"20" minimum:"1" maximum:"100" doc:"Maximum number of evaluation runs on the page"`
}

type EvalPath struct {
	ID int64 `path:"id" doc:"Id of the evaluation run, as listed by list-evals"`
}

type Cell struct {
	Expected string `json:"expected" enum:"route,ambiguous,no_route" doc:"Decision labeled in the evaluation set"`
	Actual   string `json:"actual" enum:"route,ambiguous,no_route" doc:"Decision made by the router"`
	Count    int    `json:"count" doc:"Number of tasks with this labeled and actual decision"`
}

type Eval struct {
	ID          int64               `json:"id" doc:"Id of the evaluation run, increasing with each run"`
	CreatedAt   time.Time           `json:"created_at" doc:"Time the run was recorded, RFC 3339"`
	Dataset     string              `json:"dataset" doc:"Evaluation set name, by default the name of the directory holding tasks.jsonl; the gate only compares against the last passing run of the same set"`
	Cases       int                 `json:"cases" doc:"Number of tasks run"`
	Config      string              `json:"config" doc:"Routing configuration version: the first 12 hex characters of the SHA-256 of the routing parameters"`
	Catalog     int64               `json:"catalog" doc:"Catalog version the run used: the largest event id applied to the local index"`
	Model       string              `json:"model" doc:"Rerank model name; empty when no rerank model is configured"`
	Passed      bool                `json:"passed" doc:"Whether every gate check passed; without a baseline only the latency check can fail"`
	Baseline    *int64              `json:"baseline" nullable:"true" doc:"Id of the last earlier passing run of the same dataset, which the gate compared against; null when there is none"`
	Scores      domain.Scores       `json:"scores" doc:"Stage metrics, rates as fractions from 0 to 1: recall and full are Recall@50 and FullRecall@50; hit, ndcg and coverage are Hit@1, nDCG@3 and FullCoverage@3; ece is the expected calibration error; cost is the mean cost each task's decision incurred under the routing cost settings; negative is the false recommendation rate on negative cases; success and ask are the task success and ask rates; adoption is the production adoption rate over the last 30 days; latency is the P95 latency per task in milliseconds"`
	Confusion   []Cell              `json:"confusion" doc:"Confusion matrix of decisions: one cell for each of the 9 pairs of labeled and actual decision"`
	Reliability []domain.Bin        `json:"reliability" doc:"Reliability curve: probabilities of the candidates (calibrated rerank score plus the skill's adoption shift) in 10 equal-width bins from 0 to 1, each with confidence (mean probability), accuracy (observed hit rate) and count (samples); empty bins hold zeros"`
	Checks      []domain.Check      `json:"checks" doc:"Gate checks named recall, hit, negative and latency, each with passed, current and baseline (the value of the baseline run; null for latency and when there is no baseline run): recall must not drop, hit must not drop by more than 1 percentage point, negative must not rise, and latency must stay within 800 ms"`
	Calibration *domain.Calibration `json:"calibration,omitempty" doc:"Logistic calibration fitted to this run's rerank scores, giving probability = 1 / (1 + exp(-(a * score + b))), ready for the calibration setting; absent without rerank scores of both relevant and irrelevant candidates"`
}

type Evals struct {
	Evals []Eval `json:"evals" doc:"Evaluation runs, newest first"`
	Next  int64  `json:"next,omitzero" doc:"Id of the last run when the page is full, passed as after for the next page; absent when the page holds fewer than limit runs"`
}
