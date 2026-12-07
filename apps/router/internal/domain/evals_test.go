package domain

import (
	"math"
	"testing"
)

func TestParseCases(t *testing.T) {
	tasks := []byte(`{"task_id": "a", "instruction_text": "给订单退款"}
{"task_id": "b", "instruction_text": "今天天气怎么样"}
{"task_id": "c", "instruction_text": "继续", "active": ["skill://acme/refunds"]}
`)
	relevance := []byte(`{"a": {"gt_skill_ids": ["skill://acme/refunds"], "relevance": {"skill://acme/refunds": 2}}, "c": {"gt_skill_ids": ["skill://acme/refunds"], "expected_decision": "route"}}`)
	cases, err := ParseCases(tasks, relevance)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 3 || cases[0].Decision != Route || cases[1].Decision != NoRoute || cases[2].Active[0] != "skill://acme/refunds" || cases[0].Grades["skill://acme/refunds"] != 2 {
		t.Fatalf("cases = %+v", cases)
	}
	if _, err := ParseCases([]byte(`{"task_id": "a"}`), []byte(`{}`)); err == nil {
		t.Fatal("a task without instruction_text should be rejected")
	}
	if _, err := ParseCases(tasks, []byte(`{"a": {"gt_skill_ids": ["refunds"]}}`)); err == nil {
		t.Fatal("ids must be skill URIs")
	}
}

func TestMeasureAndGate(t *testing.T) {
	high, low := 0.9, 0.2
	refunds, invoices := "skill://acme/refunds", "skill://acme/invoices"
	runs := []Run{
		{Case: Case{Expected: []string{refunds}, Decision: Route}, Decision: Route, Ranking: []string{refunds, invoices}, Recalled: []string{refunds, invoices}, Points: []Point{{P: &high, Relevant: true}, {P: &low}}, Latency: 300},
		{Case: Case{Expected: []string{invoices}, Decision: Route}, Decision: Ambiguous, Ranking: []string{refunds, invoices}, Recalled: []string{refunds, invoices}, Latency: 500},
		{Case: Case{Decision: NoRoute}, Decision: Route, Ranking: []string{refunds}, Latency: 900},
	}
	scores, confusion, bins := Measure(runs, Cost{Wrong: 1, Miss: 0.5, Ask: 0.2})
	near := func(got, want float64) bool { return math.Abs(got-want) < 1e-9 }
	if !near(scores.Recall, 1) || !near(scores.Hit, 0.5) || !near(scores.Coverage, 1) || !near(scores.Negative, 1) || !near(scores.Ask, 1.0/3) || !near(scores.Success, 1.0/3) || !near(scores.Cost, 1.2/3) || scores.Latency != 900 {
		t.Fatalf("scores = %+v", scores)
	}
	if !near(scores.NDCG, (1+0.63092975357)/2) && !near(scores.NDCG, 0.5*(1+1/math.Log2(3))) {
		t.Fatalf("ndcg = %v", scores.NDCG)
	}
	if confusion[Route][Ambiguous] != 1 || confusion[NoRoute][Route] != 1 || bins[9].Count != 1 || bins[2].Count != 1 || !near(scores.ECE, (0.1+0.2)/2) {
		t.Fatalf("confusion = %v bins = %+v ece = %v", confusion, bins, scores.ECE)
	}
	if passed, checks := Gate(scores, nil); passed || len(checks) != 4 || checks[3].Passed {
		t.Fatalf("gate without baseline = %v %+v", passed, checks)
	}
	baseline := Scores{Recall: 1, Hit: 0.505, Negative: 1}
	scores.Latency = 700
	if passed, checks := Gate(scores, &baseline); !passed || *checks[1].Baseline != 0.505 {
		t.Fatalf("gate within 1pt = %v %+v", passed, checks)
	}
	baseline.Hit = 0.6
	if passed, _ := Gate(scores, &baseline); passed {
		t.Fatal("a Hit@1 drop of more than 1pt must fail the gate")
	}
}

func TestFit(t *testing.T) {
	var points []Point
	for i := range 200 {
		score := float64(i)/20 - 5
		relevant := score > 0.5
		if i%17 == 0 {
			relevant = !relevant
		}
		points = append(points, Point{Score: &score, Relevant: relevant})
	}
	fitted, ok := Fit(points)
	if !ok || fitted.A <= 0 || math.Abs(-fitted.B/fitted.A-0.5) > 0.6 {
		t.Fatalf("fit = %+v %v", fitted, ok)
	}
	if _, ok := Fit(points[:1]); ok {
		t.Fatal("too few points should not fit")
	}
}
