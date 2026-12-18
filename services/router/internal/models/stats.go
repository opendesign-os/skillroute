package models

type StatsQuery struct {
	Namespace string `query:"namespace" doc:"Namespace path without skill://, matched by whole segments: only skills under it are counted and only pairs with at least one skill under it are listed; all skills when omitted" example:"acme/billing"`
}

type Tally struct {
	URI         string `json:"uri" example:"skill://acme/billing/refunds" doc:"URI of the skill these counts are for"`
	Candidates  int64  `json:"candidates" doc:"Times it was a candidate in a route record, by entering reranking or being matched explicitly"`
	Recommended int64  `json:"recommended" doc:"Times it was recommended"`
	Adopted     int64  `json:"adopted" doc:"Times it was recommended and then reported used, by loading it with the trace or by feedback; adopted / recommended is the adoption rate"`
	Helpful     int64  `json:"helpful" doc:"Route records in which feedback said it helped"`
	Unhelpful   int64  `json:"unhelpful" doc:"Route records in which feedback said it did not help"`
}

type Pair struct {
	Source string  `json:"source" example:"skill://acme/billing/refunds" doc:"URI of the skill on the source side: the requiring skill, the deprecated skill, the reviewed skill of a duplicate pair, or the lexicographically smaller URI of a rival pair"`
	Target string  `json:"target" example:"skill://acme/billing/orders" doc:"URI of the skill on the target side: the required skill, the successor, the near duplicate or the other rival"`
	Kind   string  `json:"kind" enum:"requires,successor,duplicate,rival" doc:"requires: source requires target; successor: target replaces the deprecated source; duplicate: near duplicates found in review; rival: often in the top 5 candidates together"`
	Weight float64 `json:"weight" doc:"Similarity score from the duplicate review for duplicate; for rival, the number of route records in the period with both in the top 5 candidates; 1 otherwise"`
}

type Stats struct {
	Days   int     `json:"days" doc:"Length of the counting period in days, ending today (UTC); always 30"`
	Skills []Tally `json:"skills" doc:"Skills that were candidates in the period, sorted by URI; empty without skills.stats.read, and otherwise covering the skills of the namespaces it is granted on across all tenants, and other skills only as used by the caller's tenant when granted on the tenant"`
	Pairs  []Pair  `json:"pairs" doc:"Relations between skills that are both visible to the caller; rival pairs need skills.stats.read, appear only when the two were top 5 candidates together at least 3 times in the period, and are capped at 500"`
}
