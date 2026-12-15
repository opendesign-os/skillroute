package domain

import (
	"math"
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type Calibration struct {
	A float64 `yaml:"a" json:"a"`
	B float64 `yaml:"b" json:"b"`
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
	Loaded      int64
}

func (p Prior) Shifts(usage []Usage) map[string]float64 {
	var recommended, loaded int64
	for _, u := range usage {
		recommended, loaded = recommended+u.Recommended, loaded+u.Loaded
	}
	shifts := map[string]float64{}
	if recommended == 0 || p.Cap == 0 {
		return shifts
	}
	overall := float64(loaded) / float64(recommended)
	for _, u := range usage {
		if u.Recommended >= p.Samples {
			shifts[u.URI] = math.Max(-p.Cap, math.Min(p.Cap, float64(u.Loaded)/float64(u.Recommended)-overall))
		}
	}
	return shifts
}

func Shift(p, shift float64) float64 {
	return math.Max(0, math.Min(1, p+shift))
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

func Choose(p float64, cost Cost, interactive bool) string {
	decision, least := protocol.Route, (1-p)*cost.Wrong
	if miss := p * cost.Miss; miss < least {
		decision, least = protocol.NoRoute, miss
	}
	if interactive && cost.Ask < least {
		decision = protocol.Ambiguous
	}
	return decision
}

func Decide(candidates []Candidate, overlap [][]float64, interactive bool, cost Cost, selection Selection) (string, []int, []int) {
	if len(candidates) == 0 || candidates[0].P == nil {
		return protocol.NoRoute, nil, nil
	}
	first := *candidates[0].P
	switch Choose(first, cost, interactive) {
	case protocol.NoRoute:
		return protocol.NoRoute, nil, nil
	case protocol.Ambiguous:
		return protocol.Ambiguous, options(len(candidates)), nil
	}
	chosen := []int{0}
	if overlap == nil {
		return protocol.Route, chosen, nil
	}
	var substitutes []int
	for i := 1; i < len(candidates) && candidates[i].P != nil; i++ {
		p := *candidates[i].P
		similar := math.Inf(-1)
		for _, j := range chosen {
			similar = max(similar, overlap[i][j])
		}
		if similar > selection.Alike {
			if i == 1 && interactive && first-p < selection.Gap {
				return protocol.Ambiguous, []int{0, 1}, nil
			}
			substitutes = append(substitutes, i)
			continue
		}
		if len(chosen) < selection.Cap && p-selection.Penalty*max(similar, 0) >= selection.Add {
			chosen = append(chosen, i)
		}
	}
	return protocol.Route, chosen, substitutes
}

func options(n int) []int {
	out := make([]int, min(n, 3))
	for i := range out {
		out[i] = i
	}
	return out
}

func Order(chosen []Candidate) []Candidate {
	ordered := make([]Candidate, 0, len(chosen))
	placed := map[string]bool{}
	for len(ordered) < len(chosen) {
		next := slices.IndexFunc(chosen, func(c Candidate) bool { return !placed[c.URI] && ready(c, chosen, placed) })
		if next < 0 {
			return chosen
		}
		placed[chosen[next].URI] = true
		ordered = append(ordered, chosen[next])
	}
	return ordered
}

func ready(c Candidate, chosen []Candidate, placed map[string]bool) bool {
	for _, other := range chosen {
		if other.URI != c.URI && !placed[other.URI] && slices.Contains(c.Requires, other.URI) {
			return false
		}
	}
	return true
}
