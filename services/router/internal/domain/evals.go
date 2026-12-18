package domain

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const (
	RecallDepth   = 50
	RankingDepth  = 3
	Bins          = 10
	LatencyBudget = 800
)

type Case struct {
	ID       string
	Request  string
	Active   []string
	Expected []string
	Grades   map[string]float64
	Decision string
}

type Dataset struct {
	Tasks     []byte
	Relevance []byte
}

type task struct {
	ID      string   `json:"task_id"`
	Request string   `json:"instruction_text"`
	Active  []string `json:"active,omitempty"`
}

type label struct {
	Expected []string           `json:"gt_skill_ids"`
	Grades   map[string]float64 `json:"relevance"`
	Decision string             `json:"expected_decision"`
}

func (d Dataset) Parse() ([]Case, error) {
	var labels map[string]label
	if err := json.Unmarshal(d.Relevance, &labels); err != nil {
		return nil, fmt.Errorf("parse relevance.json: %w", err)
	}
	var cases []Case
	scanner := bufio.NewScanner(bytes.NewReader(d.Tasks))
	scanner.Buffer(make([]byte, 0, 1<<20), 1<<24)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		var parsed task
		if err := json.Unmarshal([]byte(text), &parsed); err != nil || parsed.ID == "" || parsed.Request == "" {
			return nil, fmt.Errorf("tasks.jsonl line %d needs task_id and instruction_text", line)
		}
		labeled := labels[parsed.ID]
		example := Case{ID: parsed.ID, Request: parsed.Request, Active: parsed.Active, Expected: labeled.Expected, Grades: labeled.Grades, Decision: labeled.Decision}
		for _, uri := range example.Expected {
			if _, _, err := skill.Split(uri); err != nil {
				return nil, fmt.Errorf("task %s: gt_skill_ids: %w", example.ID, err)
			}
		}
		if example.Decision == "" {
			example.Decision = protocol.Route
			if len(example.Expected) == 0 {
				example.Decision = protocol.NoRoute
			}
		}
		if !slices.Contains(protocol.Decisions, example.Decision) {
			return nil, fmt.Errorf("task %s: expected_decision must be one of %s", example.ID, strings.Join(protocol.Decisions, ", "))
		}
		cases = append(cases, example)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(cases) == 0 {
		return nil, errors.New("tasks.jsonl has no tasks")
	}
	return cases, nil
}

type Point struct {
	Probability *float64
	Score       *float64
	Relevant    bool
}

type Run struct {
	Case     Case
	Decision string
	Ranking  []string
	Recalled []string
	Points   []Point
	Latency  float64
}

type Scores struct {
	Recall   float64 `json:"recall" doc:"Recall@50: fraction of the tasks with expected skills where at least one of them is among the first 50 recalled skills; 0 when no task has expected skills"`
	Full     float64 `json:"full" doc:"FullRecall@50: fraction of the tasks with expected skills where all of them are among the first 50 recalled skills; 0 when no task has expected skills"`
	Hit      float64 `json:"hit" doc:"Hit@1: fraction of the tasks with expected skills whose first candidate in rank order is one of them; 0 when no task has expected skills"`
	NDCG     float64 `json:"ndcg" doc:"nDCG@3: normalized discounted cumulative gain of the first 3 candidates in rank order, graded by the labeled relevance (1 for an expected skill without a grade, 0 for other skills), averaged over the tasks with expected skills; 0 when there are none"`
	Coverage float64 `json:"coverage" doc:"FullCoverage@3: fraction of the tasks with expected skills where all of them are among the first 3 candidates in rank order; 0 when no task has expected skills"`
	ECE      float64 `json:"ece" doc:"Expected calibration error: the gap between accuracy and confidence of each reliability bin, averaged with the bin counts as weights; 0 when no candidate has a probability"`
	Cost     float64 `json:"cost" doc:"Mean cost per task under the routing cost settings: ask for an ambiguous decision, wrong for route when the first candidate is not an expected skill, miss for no_route on a task with expected skills, and 0 otherwise"`
	Negative float64 `json:"negative" doc:"False recommendation rate: fraction of the tasks without expected skills that were routed; 0 when every task has expected skills"`
	Success  float64 `json:"success" doc:"Task success rate over all tasks: no_route on a task without expected skills, or route with an expected skill as the first candidate on a task with expected skills"`
	Adoption float64 `json:"adoption" doc:"Adoption rate in production rather than in the evaluation set: recommendations later reported used divided by all recommendations over the last 30 days including today, from the daily usage summary; 0 when nothing was recommended"`
	Ask      float64 `json:"ask" doc:"Ask rate: fraction of all tasks decided ambiguous"`
	Latency  float64 `json:"latency" doc:"P95 latency per task in milliseconds: the 95th percentile, by nearest rank, of the wall-clock time to route each task during the run"`
}

type Bin struct {
	Confidence float64 `json:"confidence" doc:"Mean probability of the candidates in the bin; 0 for an empty bin"`
	Accuracy   float64 `json:"accuracy" doc:"Observed hit rate: fraction of the candidates in the bin that are expected skills of their task; 0 for an empty bin"`
	Count      int     `json:"count" doc:"Number of candidates, over all tasks, whose probability falls in the bin; candidates without a probability are left out"`
}

func Measure(runs []Run, cost Cost) (Scores, map[string]map[string]int, []Bin) {
	var scores Scores
	confusion := map[string]map[string]int{}
	for _, expected := range protocol.Decisions {
		confusion[expected] = map[string]int{}
	}
	bins := make([]Bin, Bins)
	var positives, negatives, asks, successes, misplaced float64
	var latencies []float64
	for _, run := range runs {
		example := run.Case
		confusion[example.Decision][run.Decision]++
		latencies = append(latencies, run.Latency)
		if run.Decision == protocol.Ambiguous {
			asks++
		}
		top := run.top()
		switch {
		case len(example.Expected) == 0:
			negatives++
			if run.Decision == protocol.Route {
				misplaced++
			}
		default:
			positives++
			recalled, ranked := example.hits(run.Recalled, RecallDepth), example.hits(run.Ranking, RankingDepth)
			scores.Recall += flag(recalled > 0)
			scores.Full += flag(recalled == len(example.Expected))
			scores.Hit += flag(top)
			scores.NDCG += example.ndcg(run.Ranking, RankingDepth)
			scores.Coverage += flag(ranked == len(example.Expected))
		}
		scores.Cost += run.spend(cost)
		successes += flag(len(example.Expected) == 0 && run.Decision == protocol.NoRoute || len(example.Expected) > 0 && run.Decision == protocol.Route && top)
		for _, point := range run.Points {
			if point.Probability == nil {
				continue
			}
			i := min(int(*point.Probability*Bins), Bins-1)
			bins[i].Count++
			bins[i].Confidence += *point.Probability
			bins[i].Accuracy += flag(point.Relevant)
		}
	}
	total := float64(len(runs))
	if positives > 0 {
		scores.Recall, scores.Full, scores.Hit, scores.NDCG, scores.Coverage = scores.Recall/positives, scores.Full/positives, scores.Hit/positives, scores.NDCG/positives, scores.Coverage/positives
	}
	if negatives > 0 {
		scores.Negative = misplaced / negatives
	}
	if total > 0 {
		scores.Cost, scores.Success, scores.Ask = scores.Cost/total, successes/total, asks/total
	}
	scores.Latency = percentile(latencies, 0.95)
	counted := 0
	for i := range bins {
		counted += bins[i].Count
	}
	for i := range bins {
		if bins[i].Count > 0 {
			bins[i].Confidence /= float64(bins[i].Count)
			bins[i].Accuracy /= float64(bins[i].Count)
			scores.ECE += float64(bins[i].Count) / float64(counted) * math.Abs(bins[i].Accuracy-bins[i].Confidence)
		}
	}
	return scores, confusion, bins
}

type Check struct {
	Name     string   `json:"name" doc:"Metric checked: recall, which must not fall below the baseline; hit, which must not fall more than 0.01 below it; negative, which must not rise above it; or latency, which must stay within 800 ms"`
	Passed   bool     `json:"passed" doc:"Whether the metric meets its rule; without a baseline run only latency can fail"`
	Current  float64  `json:"current" doc:"Value of the metric in this run, as in scores: a fraction from 0 to 1, or milliseconds for latency"`
	Baseline *float64 `json:"baseline" doc:"Value of the metric in the baseline run; null for latency and when there is no baseline run"`
}

func Gate(current Scores, baseline *Scores) (bool, []Check) {
	compare := func(name string, value float64, base func(Scores) float64, ok func(value, base float64) bool) Check {
		check := Check{Name: name, Passed: true, Current: value}
		if baseline != nil {
			reference := base(*baseline)
			check.Baseline, check.Passed = &reference, ok(value, reference)
		}
		return check
	}
	checks := []Check{
		compare("recall", current.Recall, func(scores Scores) float64 { return scores.Recall }, func(value, base float64) bool { return value >= base }),
		compare("hit", current.Hit, func(scores Scores) float64 { return scores.Hit }, func(value, base float64) bool { return value >= base-0.01 }),
		compare("negative", current.Negative, func(scores Scores) float64 { return scores.Negative }, func(value, base float64) bool { return value <= base }),
		{Name: "latency", Passed: current.Latency <= LatencyBudget, Current: current.Latency},
	}
	return !slices.ContainsFunc(checks, func(check Check) bool { return !check.Passed }), checks
}

func Fit(points []Point) (Calibration, bool) {
	var scores, outcomes []float64
	for _, point := range points {
		if point.Score != nil {
			scores, outcomes = append(scores, *point.Score), append(outcomes, flag(point.Relevant))
		}
	}
	if len(scores) < 2 || !slices.Contains(outcomes, 0) || !slices.Contains(outcomes, 1) {
		return Calibration{}, false
	}
	slope, intercept := 1.0, 0.0
	const ridge = 1e-3
	for range 50 {
		var gradientSlope, gradientIntercept, hessianSlope, hessianCross, hessianIntercept float64
		for i, score := range scores {
			probability := 1 / (1 + math.Exp(-(slope*score + intercept)))
			weight := probability * (1 - probability)
			gradientSlope += (probability - outcomes[i]) * score
			gradientIntercept += probability - outcomes[i]
			hessianSlope += weight * score * score
			hessianCross += weight * score
			hessianIntercept += weight
		}
		gradientSlope, hessianSlope, hessianIntercept = gradientSlope+ridge*slope, hessianSlope+ridge, hessianIntercept+ridge
		determinant := hessianSlope*hessianIntercept - hessianCross*hessianCross
		if determinant <= 0 {
			break
		}
		stepSlope, stepIntercept := (hessianIntercept*gradientSlope-hessianCross*gradientIntercept)/determinant, (hessianSlope*gradientIntercept-hessianCross*gradientSlope)/determinant
		slope, intercept = slope-stepSlope, intercept-stepIntercept
		if math.Abs(stepSlope)+math.Abs(stepIntercept) < 1e-9 {
			break
		}
	}
	return Calibration{A: slope, B: intercept}, true
}

func (c Case) hits(ranking []string, depth int) int {
	top := ranking[:min(depth, len(ranking))]
	found := 0
	for _, uri := range c.Expected {
		if slices.Contains(top, uri) {
			found++
		}
	}
	return found
}

func (c Case) ndcg(ranking []string, depth int) float64 {
	grade := func(uri string) float64 {
		if value, ok := c.Grades[uri]; ok {
			return value
		}
		return flag(slices.Contains(c.Expected, uri))
	}
	var gain float64
	for i, uri := range ranking[:min(depth, len(ranking))] {
		gain += grade(uri) / math.Log2(float64(i)+2)
	}
	grades := make([]float64, 0, len(c.Expected))
	for _, uri := range c.Expected {
		grades = append(grades, grade(uri))
	}
	slices.SortFunc(grades, func(left, right float64) int { return cmp.Compare(right, left) })
	var best float64
	for i, value := range grades[:min(depth, len(grades))] {
		best += value / math.Log2(float64(i)+2)
	}
	if best == 0 {
		return 0
	}
	return gain / best
}

func (r Run) top() bool {
	return len(r.Ranking) > 0 && slices.Contains(r.Case.Expected, r.Ranking[0])
}

func (r Run) spend(cost Cost) float64 {
	positive := len(r.Case.Expected) > 0
	switch {
	case r.Decision == protocol.Ambiguous:
		return cost.Ask
	case r.Decision == protocol.Route && (!positive || !r.top()):
		return cost.Wrong
	case r.Decision == protocol.NoRoute && positive:
		return cost.Miss
	}
	return 0
}

func percentile(values []float64, quantile float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(values))
	return sorted[min(int(math.Ceil(quantile*float64(len(sorted))))-1, len(sorted)-1)]
}

func flag(ok bool) float64 {
	if ok {
		return 1
	}
	return 0
}

type Labeled struct {
	ID          string
	Request     string
	Active      []string
	Recommended []string
	Used        []string
}

func Labels(rows []Labeled) []Case {
	var cases []Case
	for _, row := range rows {
		if len(row.Used) == 0 {
			continue
		}
		grades := map[string]float64{}
		for _, uri := range row.Recommended {
			grades[uri] = 0
		}
		for _, uri := range row.Used {
			grades[uri] = 1
		}
		cases = append(cases, Case{ID: row.ID, Request: row.Request, Active: row.Active, Expected: row.Used, Grades: grades, Decision: protocol.Route})
	}
	return cases
}

func Encode(cases []Case) (Dataset, error) {
	var tasks bytes.Buffer
	labels := map[string]label{}
	encoder := json.NewEncoder(&tasks)
	encoder.SetEscapeHTML(false)
	for _, example := range cases {
		if err := encoder.Encode(task{ID: example.ID, Request: example.Request, Active: example.Active}); err != nil {
			return Dataset{}, err
		}
		labels[example.ID] = label{Expected: example.Expected, Grades: example.Grades, Decision: example.Decision}
	}
	relevance, err := json.MarshalIndent(labels, "", "  ")
	return Dataset{Tasks: tasks.Bytes(), Relevance: relevance}, err
}
