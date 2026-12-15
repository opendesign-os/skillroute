package models

type StatsQuery struct {
	Namespace string `query:"namespace" doc:"只统计这个命名空间前缀下的技能，按整段匹配" example:"acme/billing"`
}

type Usage struct {
	URI         string `json:"uri" example:"skill://acme/billing/refunds"`
	Candidates  int64  `json:"candidates" doc:"进入重排的次数"`
	Recommended int64  `json:"recommended" doc:"被推荐的次数"`
	Loaded      int64  `json:"loaded" doc:"推荐后被加载的次数；loaded / recommended 是采纳率"`
	Helpful     int64  `json:"helpful" doc:"反馈有帮助的次数"`
	Unhelpful   int64  `json:"unhelpful" doc:"反馈没帮助的次数"`
}

type Pair struct {
	Source string  `json:"source" example:"skill://acme/billing/refunds"`
	Target string  `json:"target" example:"skill://acme/billing/orders"`
	Kind   string  `json:"kind" enum:"requires,successor,duplicate,rival" doc:"requires：source 依赖 target；successor：target 接替停用的 source；duplicate：审核时近似重复；rival：经常一起进入前 5 名候选"`
	Weight float64 `json:"weight" doc:"duplicate 是相似度，rival 是一起进入前 5 名候选的次数，其余为 1"`
}

type Stats struct {
	Days   int     `json:"days" doc:"统计的天数，到今天为止"`
	Skills []Usage `json:"skills" doc:"统计期内进入过候选的技能；没出现的技能各项都是 0"`
	Pairs  []Pair  `json:"pairs" doc:"技能之间的关系，两端都是调用方可见的技能"`
}
