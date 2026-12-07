package domain

import (
	"slices"
	"testing"
)

var (
	cost      = Cost{Wrong: 1, Miss: 0.5, Ask: 0.2}
	selection = Selection{Cap: 3, Add: 0.5, Penalty: 0.5, Alike: 0.85, Gap: 0.1}
)

func scored(uri string, p float64, requires ...string) Candidate {
	return Candidate{URI: uri, P: &p, Requires: requires}
}

func TestChoose(t *testing.T) {
	cases := []struct {
		p           float64
		interactive bool
		want        string
	}{
		{0.85, true, Route},
		{0.8, true, Route},
		{0.6, true, Ambiguous},
		{0.4, true, NoRoute},
		{0.3, true, NoRoute},
		{0.7, false, Route},
		{0.6, false, NoRoute},
	}
	for _, c := range cases {
		if got := Choose(c.p, cost, c.interactive); got != c.want {
			t.Errorf("Choose(%v, interactive=%v) = %s, want %s", c.p, c.interactive, got, c.want)
		}
	}
}

func TestConfident(t *testing.T) {
	if got := cost.Confident(); got < 0.799 || got > 0.801 {
		t.Fatalf("Confident() = %v, want 0.8", got)
	}
}

func TestDecide(t *testing.T) {
	complementary := [][]float64{{1, 0.2, 0.9}, {0.2, 1, 0.1}, {0.9, 0.1, 1}}
	decision, chosen, substitutes := Decide([]Candidate{scored("a", 0.95), scored("b", 0.7), scored("c", 0.9)}, complementary, true, cost, selection)
	if decision != Route || !slices.Equal(chosen, []int{0, 1}) || !slices.Equal(substitutes, []int{2}) {
		t.Fatalf("got %s %v %v, want route [0 1] [2]", decision, chosen, substitutes)
	}

	alike := [][]float64{{1, 0.9}, {0.9, 1}}
	if decision, chosen, _ := Decide([]Candidate{scored("a", 0.9), scored("b", 0.85)}, alike, true, cost, selection); decision != Ambiguous || !slices.Equal(chosen, []int{0, 1}) {
		t.Fatalf("close substitutes: got %s %v, want ambiguous [0 1]", decision, chosen)
	}
	if decision, chosen, _ := Decide([]Candidate{scored("a", 0.9), scored("b", 0.85)}, alike, false, cost, selection); decision != Route || !slices.Equal(chosen, []int{0}) {
		t.Fatalf("non-interactive substitutes: got %s %v, want route [0]", decision, chosen)
	}

	if decision, chosen, _ := Decide([]Candidate{scored("a", 0.95), scored("b", 0.9)}, nil, true, cost, selection); decision != Route || !slices.Equal(chosen, []int{0}) {
		t.Fatalf("without overlap: got %s %v, want route [0]", decision, chosen)
	}
	if decision, chosen, _ := Decide([]Candidate{scored("a", 0.6), scored("b", 0.5), scored("c", 0.4), scored("d", 0.3)}, nil, true, cost, selection); decision != Ambiguous || len(chosen) != 3 {
		t.Fatalf("uncertain: got %s %v, want ambiguous with 3 options", decision, chosen)
	}
	if decision, _, _ := Decide(nil, nil, true, cost, selection); decision != NoRoute {
		t.Fatalf("empty: got %s, want no_route", decision)
	}
}

func TestOrder(t *testing.T) {
	ordered := Order([]Candidate{scored("deploy", 0.9, "build"), scored("build", 0.8), scored("notify", 0.7)})
	if got := uris(ordered); !slices.Equal(got, []string{"build", "deploy", "notify"}) {
		t.Fatalf("Order = %v", got)
	}
	cycle := []Candidate{scored("a", 0.9, "b"), scored("b", 0.8, "a")}
	if got := uris(Order(cycle)); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("cycle keeps probability order, got %v", got)
	}
}

func TestFuse(t *testing.T) {
	fused := Fuse(map[string][]string{Lexicon: {"a", "b"}, Grams: {"b"}, Dense: {"c", "a"}}, map[string]float64{Lexicon: 1, Grams: 0.5, Dense: 1}, 60)
	if got := uris(fused); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("Fuse order = %v", got)
	}
	if fused[0].Ranks[Lexicon] != 1 || fused[0].Ranks[Dense] != 2 || fused[0].Reason != Recall {
		t.Fatalf("Fuse ranks = %v", fused[0].Ranks)
	}
	if !Agree(Candidate{Ranks: map[string]int{Lexicon: 1, Dense: 1}}) {
		t.Fatal("rank 1 in two paths should agree")
	}
	if Agree(fused[0]) {
		t.Fatal("a is first only in lexicon")
	}
}

func uris(candidates []Candidate) []string {
	out := make([]string, len(candidates))
	for i, c := range candidates {
		out[i] = c.URI
	}
	return out
}
