package domain

import (
	"cmp"
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

func Fuse(rankings map[string][]string, weights map[string]float64, k int) []Candidate {
	scores := map[string]float64{}
	ranks := map[string]map[string]int{}
	for name, ranking := range rankings {
		for i, uri := range ranking {
			scores[uri] += weights[name] / float64(k+i+1)
			if ranks[uri] == nil {
				ranks[uri] = map[string]int{}
			}
			ranks[uri][name] = i + 1
		}
	}
	candidates := make([]Candidate, 0, len(scores))
	for uri, score := range scores {
		candidates = append(candidates, Candidate{URI: uri, Reason: protocol.Recall, Ranks: ranks[uri], Fused: score})
	}
	slices.SortFunc(candidates, func(a, b Candidate) int {
		return cmp.Or(cmp.Compare(b.Fused, a.Fused), cmp.Compare(a.URI, b.URI))
	})
	return candidates
}

func Agree(c Candidate) bool {
	top := 0
	for _, rank := range c.Ranks {
		if rank == 1 {
			top++
		}
	}
	return top >= 2
}
