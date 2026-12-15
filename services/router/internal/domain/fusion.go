package domain

import (
	"cmp"
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

func Fuse(rankings map[string][]string, weights map[string]float64, smoothing int) []Candidate {
	scores := map[string]float64{}
	ranks := map[string]map[string]int{}
	for name, ranking := range rankings {
		for i, uri := range ranking {
			scores[uri] += weights[name] / float64(smoothing+i+1)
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
	slices.SortFunc(candidates, func(left, right Candidate) int {
		return cmp.Or(cmp.Compare(right.Fused, left.Fused), cmp.Compare(left.URI, right.URI))
	})
	return candidates
}

func Agree(candidate Candidate) bool {
	top := 0
	for _, rank := range candidate.Ranks {
		if rank == 1 {
			top++
		}
	}
	return top >= 2
}
