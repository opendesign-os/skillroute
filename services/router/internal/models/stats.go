package models

type StatsQuery struct {
	Namespace string `query:"namespace" doc:"Only count skills under this namespace prefix, matched by whole segments" example:"acme/billing"`
}

type Tally struct {
	URI         string `json:"uri" example:"skill://acme/billing/refunds"`
	Candidates  int64  `json:"candidates" doc:"Times it entered reranking"`
	Recommended int64  `json:"recommended" doc:"Times it was recommended"`
	Adopted     int64  `json:"adopted" doc:"Times it was loaded after a recommendation; adopted / recommended is the adoption rate"`
	Helpful     int64  `json:"helpful" doc:"Times feedback said it helped"`
	Unhelpful   int64  `json:"unhelpful" doc:"Times feedback said it did not help"`
}

type Pair struct {
	Source string  `json:"source" example:"skill://acme/billing/refunds"`
	Target string  `json:"target" example:"skill://acme/billing/orders"`
	Kind   string  `json:"kind" enum:"requires,successor,duplicate,rival" doc:"requires: source requires target; successor: target replaces the deprecated source; duplicate: near duplicates found in review; rival: often in the top 5 candidates together"`
	Weight float64 `json:"weight" doc:"Similarity for duplicate, times in the top 5 candidates together for rival, 1 otherwise"`
}

type Stats struct {
	Days   int     `json:"days" doc:"Number of days counted, up to today"`
	Skills []Tally `json:"skills" doc:"Skills that were candidates in the period; counts need skills.stats.read and cover the skills of the namespaces it is granted on across all tenants, and other skills only as used by the caller's tenant when granted on the tenant"`
	Pairs  []Pair  `json:"pairs" doc:"Relations between skills that are both visible to the caller; rival pairs need skills.stats.read"`
}
