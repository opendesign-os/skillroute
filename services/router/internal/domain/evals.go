package domain

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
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

func ParseCases(tasks, relevance []byte) ([]Case, error) {
	var labels map[string]struct {
		Expected []string           `json:"gt_skill_ids"`
		Grades   map[string]float64 `json:"relevance"`
		Decision string             `json:"expected_decision"`
	}
	if err := json.Unmarshal(relevance, &labels); err != nil {
		return nil, fmt.Errorf("relevance.json 格式错误：%w", err)
	}
	var cases []Case
	scanner := bufio.NewScanner(bytes.NewReader(tasks))
	scanner.Buffer(make([]byte, 0, 1<<20), 1<<24)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		var task struct {
			ID      string   `json:"task_id"`
			Request string   `json:"instruction_text"`
			Active  []string `json:"active"`
		}
		if err := json.Unmarshal([]byte(text), &task); err != nil || task.ID == "" || task.Request == "" {
			return nil, fmt.Errorf("tasks.jsonl 第 %d 行要有 task_id 和 instruction_text", line)
		}
		label := labels[task.ID]
		c := Case{ID: task.ID, Request: task.Request, Active: task.Active, Expected: label.Expected, Grades: label.Grades, Decision: label.Decision}
		for _, uri := range c.Expected {
			if !strings.HasPrefix(uri, skill.Scheme) {
				return nil, fmt.Errorf("任务 %s 的 gt_skill_ids 要是技能 URI：%q", c.ID, uri)
			}
		}
		if c.Decision == "" {
			c.Decision = protocol.Route
			if len(c.Expected) == 0 {
				c.Decision = protocol.NoRoute
			}
		}
		if !slices.Contains([]string{protocol.Route, protocol.Ambiguous, protocol.NoRoute}, c.Decision) {
			return nil, fmt.Errorf("任务 %s 的 expected_decision 只能是 route、ambiguous 或 no_route", c.ID)
		}
		cases = append(cases, c)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("tasks.jsonl 里没有任务")
	}
	return cases, nil
}

type Point struct {
	P        *float64
	Score    *float64
	Relevant bool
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
	Recall   float64 `json:"recall"`
	Full     float64 `json:"full"`
	Hit      float64 `json:"hit"`
	NDCG     float64 `json:"ndcg"`
	Coverage float64 `json:"coverage"`
	ECE      float64 `json:"ece"`
	Cost     float64 `json:"cost"`
	Negative float64 `json:"negative"`
	Success  float64 `json:"success"`
	Adoption float64 `json:"adoption"`
	Ask      float64 `json:"ask"`
	Latency  float64 `json:"latency"`
}

type Bin struct {
	Confidence float64 `json:"confidence"`
	Accuracy   float64 `json:"accuracy"`
	Count      int     `json:"count"`
}

func Measure(runs []Run, cost Cost) (Scores, map[string]map[string]int, []Bin) {
	var scores Scores
	confusion := map[string]map[string]int{}
	for _, expected := range []string{protocol.Route, protocol.Ambiguous, protocol.NoRoute} {
		confusion[expected] = map[string]int{protocol.Route: 0, protocol.Ambiguous: 0, protocol.NoRoute: 0}
	}
	bins := make([]Bin, Bins)
	var positives, negatives, asks, successes, misplaced float64
	var latencies []float64
	for _, run := range runs {
		c := run.Case
		confusion[c.Decision][run.Decision]++
		latencies = append(latencies, run.Latency)
		if run.Decision == protocol.Ambiguous {
			asks++
		}
		top := len(run.Ranking) > 0 && slices.Contains(c.Expected, run.Ranking[0])
		switch {
		case len(c.Expected) == 0:
			negatives++
			if run.Decision == protocol.Route {
				misplaced++
			}
		default:
			positives++
			scores.Recall += hits(run.Recalled, c.Expected, RecallDepth, false)
			scores.Full += hits(run.Recalled, c.Expected, RecallDepth, true)
			scores.Hit += flag(top)
			scores.NDCG += ndcg(run.Ranking, c, RankingDepth)
			scores.Coverage += hits(run.Ranking, c.Expected, RankingDepth, true)
		}
		scores.Cost += spend(run.Decision, len(c.Expected) > 0, top, cost)
		successes += flag(len(c.Expected) == 0 && run.Decision == protocol.NoRoute || len(c.Expected) > 0 && run.Decision == protocol.Route && top)
		for _, point := range run.Points {
			if point.P == nil {
				continue
			}
			i := min(int(*point.P*Bins), Bins-1)
			bins[i].Count++
			bins[i].Confidence += *point.P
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
	Name     string   `json:"name"`
	Passed   bool     `json:"passed"`
	Current  float64  `json:"current"`
	Baseline *float64 `json:"baseline"`
}

func Gate(current Scores, baseline *Scores) (bool, []Check) {
	compare := func(name string, value float64, base func(Scores) float64, ok func(value, base float64) bool) Check {
		check := Check{Name: name, Passed: true, Current: value}
		if baseline != nil {
			b := base(*baseline)
			check.Baseline, check.Passed = &b, ok(value, b)
		}
		return check
	}
	checks := []Check{
		compare("recall", current.Recall, func(s Scores) float64 { return s.Recall }, func(v, b float64) bool { return v >= b }),
		compare("hit", current.Hit, func(s Scores) float64 { return s.Hit }, func(v, b float64) bool { return v >= b-0.01 }),
		compare("negative", current.Negative, func(s Scores) float64 { return s.Negative }, func(v, b float64) bool { return v <= b }),
		{Name: "latency", Passed: current.Latency <= LatencyBudget, Current: current.Latency},
	}
	return !slices.ContainsFunc(checks, func(c Check) bool { return !c.Passed }), checks
}

func Fit(points []Point) (Calibration, bool) {
	var xs, ys []float64
	for _, point := range points {
		if point.Score != nil {
			xs, ys = append(xs, *point.Score), append(ys, flag(point.Relevant))
		}
	}
	if len(xs) < 2 || !slices.Contains(ys, 0) || !slices.Contains(ys, 1) {
		return Calibration{}, false
	}
	a, b := 1.0, 0.0
	const ridge = 1e-3
	for range 50 {
		var ga, gb, haa, hab, hbb float64
		for i, x := range xs {
			p := 1 / (1 + math.Exp(-(a*x + b)))
			w := p * (1 - p)
			ga += (p - ys[i]) * x
			gb += p - ys[i]
			haa += w * x * x
			hab += w * x
			hbb += w
		}
		ga, haa, hbb = ga+ridge*a, haa+ridge, hbb+ridge
		det := haa*hbb - hab*hab
		if det <= 0 {
			break
		}
		da, db := (hbb*ga-hab*gb)/det, (haa*gb-hab*ga)/det
		a, b = a-da, b-db
		if math.Abs(da)+math.Abs(db) < 1e-9 {
			break
		}
	}
	return Calibration{A: a, B: b}, true
}

func hits(ranking, expected []string, depth int, all bool) float64 {
	top := ranking[:min(depth, len(ranking))]
	found := 0
	for _, uri := range expected {
		if slices.Contains(top, uri) {
			found++
		}
	}
	if all {
		return flag(found == len(expected))
	}
	return flag(found > 0)
}

func ndcg(ranking []string, c Case, depth int) float64 {
	grade := func(uri string) float64 {
		if g, ok := c.Grades[uri]; ok {
			return g
		}
		return flag(slices.Contains(c.Expected, uri))
	}
	var dcg float64
	for i, uri := range ranking[:min(depth, len(ranking))] {
		dcg += grade(uri) / math.Log2(float64(i)+2)
	}
	ideal := make([]float64, 0, len(c.Expected))
	for _, uri := range c.Expected {
		ideal = append(ideal, grade(uri))
	}
	slices.SortFunc(ideal, func(x, y float64) int { return cmp.Compare(y, x) })
	var idcg float64
	for i, g := range ideal[:min(depth, len(ideal))] {
		idcg += g / math.Log2(float64(i)+2)
	}
	if idcg == 0 {
		return 0
	}
	return dcg / idcg
}

func spend(decision string, positive, top bool, cost Cost) float64 {
	switch {
	case decision == protocol.Ambiguous:
		return cost.Ask
	case decision == protocol.Route && (!positive || !top):
		return cost.Wrong
	case decision == protocol.NoRoute && positive:
		return cost.Miss
	}
	return 0
}

func percentile(values []float64, q float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(values))
	return sorted[min(int(math.Ceil(q*float64(len(sorted))))-1, len(sorted)-1)]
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

func EncodeCases(cases []Case) ([]byte, []byte, error) {
	type label struct {
		Expected []string           `json:"gt_skill_ids"`
		Grades   map[string]float64 `json:"relevance"`
		Decision string             `json:"expected_decision"`
	}
	var tasks bytes.Buffer
	labels := map[string]label{}
	encoder := json.NewEncoder(&tasks)
	encoder.SetEscapeHTML(false)
	for _, c := range cases {
		task := struct {
			ID      string   `json:"task_id"`
			Request string   `json:"instruction_text"`
			Active  []string `json:"active,omitempty"`
		}{c.ID, c.Request, c.Active}
		if err := encoder.Encode(task); err != nil {
			return nil, nil, err
		}
		labels[c.ID] = label{Expected: c.Expected, Grades: c.Grades, Decision: c.Decision}
	}
	relevance, err := json.MarshalIndent(labels, "", "  ")
	return tasks.Bytes(), relevance, err
}
