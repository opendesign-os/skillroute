package domain

type Candidate struct {
	URI         string
	Version     string
	Reason      string
	Ranks       map[string]int
	Fused       float64
	Score       *float64
	Probability *float64
	Requires    []string
	Question    *string
	Evidence    string
	Selected    bool
	Substitute  bool
}

func URIs(candidates []Candidate) []string {
	uris := make([]string, len(candidates))
	for i, candidate := range candidates {
		uris[i] = candidate.URI
	}
	return uris
}
