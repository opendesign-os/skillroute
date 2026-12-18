package domain

import (
	"math"
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type Calibration struct {
	A float64 `yaml:"a" json:"a" doc:"Slope: weight of the rerank score in probability = 1 / (1 + exp(-(a * score + b)))"`
	B float64 `yaml:"b" json:"b" doc:"Intercept: offset added to a * score in probability = 1 / (1 + exp(-(a * score + b)))"`
}

func (c Calibration) Probability(score float64) float64 {
	return 1 / (1 + math.Exp(-(c.A*score + c.B)))
}

type Prior struct {
	Samples int64   `yaml:"samples" json:"samples"`
	Cap     float64 `yaml:"cap" json:"cap"`
}

type Usage struct {
	URI         string
	Recommended int64
	Adopted     int64
}

type Shifts map[string]float64

func (p Prior) Shifts(usage []Usage) Shifts {
	var recommended, adopted int64
	for _, entry := range usage {
		recommended, adopted = recommended+entry.Recommended, adopted+entry.Adopted
	}
	shifts := Shifts{}
	if recommended == 0 || p.Cap == 0 {
		return shifts
	}
	overall := float64(adopted) / float64(recommended)
	for _, entry := range usage {
		if entry.Recommended >= p.Samples {
			shifts[entry.URI] = math.Max(-p.Cap, math.Min(p.Cap, float64(entry.Adopted)/float64(entry.Recommended)-overall))
		}
	}
	return shifts
}

func (s Shifts) Apply(uri string, probability float64) float64 {
	return math.Max(0, math.Min(1, probability+s[uri]))
}

type Cost struct {
	Wrong float64 `yaml:"wrong" json:"wrong"`
	Miss  float64 `yaml:"miss" json:"miss"`
	Ask   float64 `yaml:"ask" json:"ask"`
}

func (c Cost) Confident() float64 {
	return 1 - c.Ask/c.Wrong
}

type Selection struct {
	Cap     int     `yaml:"cap" json:"cap"`
	Add     float64 `yaml:"add" json:"add"`
	Penalty float64 `yaml:"penalty" json:"penalty"`
	Alike   float64 `yaml:"alike" json:"alike"`
	Gap     float64 `yaml:"gap" json:"gap"`
}

func (c Cost) Cheapest(probability float64) (string, float64) {
	wrong, miss := (1-probability)*c.Wrong, probability*c.Miss
	if miss < wrong {
		return protocol.NoRoute, miss
	}
	return protocol.Route, wrong
}

type Choice struct {
	Candidates  []Candidate
	Overlap     [][]float64
	Interactive bool
	Cost        Cost
	Selection   Selection
}

func Decide(choice Choice) (string, []int, []int) {
	candidates, selection := choice.Candidates, choice.Selection
	if len(candidates) == 0 || candidates[0].Probability == nil {
		return protocol.NoRoute, nil, nil
	}
	first := *candidates[0].Probability
	decision, least := choice.Cost.Cheapest(first)
	switch {
	case choice.Interactive && choice.Cost.Ask < least:
		return protocol.Ambiguous, options(len(candidates)), nil
	case decision == protocol.NoRoute:
		return protocol.NoRoute, nil, nil
	}
	chosen := []int{0}
	if choice.Overlap == nil {
		return protocol.Route, chosen, nil
	}
	var substitutes []int
	for i := 1; i < len(candidates) && candidates[i].Probability != nil; i++ {
		probability := *candidates[i].Probability
		similar := math.Inf(-1)
		for _, j := range chosen {
			similar = max(similar, choice.Overlap[i][j])
		}
		if similar > selection.Alike {
			if i == 1 && choice.Interactive && first-probability < selection.Gap {
				return protocol.Ambiguous, []int{0, 1}, nil
			}
			substitutes = append(substitutes, i)
			continue
		}
		if len(chosen) < selection.Cap && probability-selection.Penalty*max(similar, 0) >= selection.Add {
			chosen = append(chosen, i)
		}
	}
	return protocol.Route, chosen, substitutes
}

func options(count int) []int {
	out := make([]int, min(count, 3))
	for i := range out {
		out[i] = i
	}
	return out
}

func Order(chosen []Candidate) []Candidate {
	ordered := make([]Candidate, 0, len(chosen))
	placed := map[string]bool{}
	for len(ordered) < len(chosen) {
		next := slices.IndexFunc(chosen, func(candidate Candidate) bool { return !placed[candidate.URI] && ready(candidate, chosen, placed) })
		if next < 0 {
			return chosen
		}
		placed[chosen[next].URI] = true
		ordered = append(ordered, chosen[next])
	}
	return ordered
}

func ready(candidate Candidate, chosen []Candidate, placed map[string]bool) bool {
	for _, other := range chosen {
		if other.URI != candidate.URI && !placed[other.URI] && slices.Contains(candidate.Requires, other.URI) {
			return false
		}
	}
	return true
}
