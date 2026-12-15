package protocol

const (
	Lexicon = "lexicon"
	Grams   = "grams"
	Dense   = "dense"

	Explicit = "explicit"
	Rule     = "rule"
	Continue = "continue"
	Recall   = "recall"

	Route     = "route"
	Ambiguous = "ambiguous"
	NoRoute   = "no_route"

	Keyword = "keyword"
	Rank    = "rank"
	Offline = "offline"
)

type Task struct {
	Request     string   `json:"request" minLength:"1" doc:"任务请求原文，超过 2000 字时截断"`
	Active      []string `json:"active,omitempty" doc:"会话里已加载的技能 URI，按加载顺序"`
	Explicit    []string `json:"explicit,omitempty" doc:"项目规则命中的技能 URI，由 Edge 填写"`
	OS          string   `json:"os,omitempty" doc:"操作系统，如 linux、macos、windows；不传时不按系统过滤"`
	Commands    []string `json:"commands,omitempty" doc:"可用的命令；不传时不按命令过滤"`
	Harness     string   `json:"harness,omitempty" doc:"宿主标识，取宿主的 clientInfo"`
	Interactive *bool    `json:"interactive,omitempty" doc:"能否反问用户，默认 true"`
}

type Candidate struct {
	URI        string         `json:"uri" example:"skill://acme/billing/refunds"`
	Version    string         `json:"version"`
	Reason     string         `json:"reason" enum:"explicit,rule,continue,recall" doc:"explicit 显式点名，rule 项目规则，continue 会话延续，recall 检索召回"`
	Ranks      map[string]int `json:"ranks" doc:"在 lexicon、grams、dense 三路召回中的排名，没召回的路不出现"`
	Fused      float64        `json:"fused" doc:"三路排名的 RRF 融合分"`
	Score      *float64       `json:"score" nullable:"true" doc:"重排分；没有重排时为 null"`
	P          *float64       `json:"p" nullable:"true" doc:"校准后的概率；没有重排时为 null"`
	Requires   []string       `json:"requires" doc:"依赖的技能 URI"`
	Question   *string        `json:"question" nullable:"true" doc:"向量召回命中的扩展问法；没命中问法时为 null"`
	Evidence   string         `json:"evidence" doc:"和请求用词重叠最多的摘录"`
	Selected   bool           `json:"selected" doc:"是否被推荐"`
	Substitute bool           `json:"substitute" doc:"和已推荐的技能高度相似，被判为替代"`
}

type Trace struct {
	ID         *string            `json:"id" nullable:"true" doc:"路由记录 id，后续加载、执行和反馈时带上；dry_run 时为 null"`
	Decision   string             `json:"decision" enum:"route,ambiguous,no_route" doc:"route 推荐，ambiguous 反问，no_route 不推荐"`
	Skills     []Candidate        `json:"skills" doc:"route 时是推荐的技能，已按依赖排序；ambiguous 时是让用户选择的候选"`
	Candidates []Candidate        `json:"candidates" doc:"进入重排的全部候选，按最终排名"`
	Timings    map[string]float64 `json:"timings" doc:"各阶段耗时（毫秒）：filter、recall、rerank、decide"`
	Fallback   *string            `json:"fallback" nullable:"true" enum:"keyword,rank" doc:"降级：keyword 只用关键词召回，rank 没有重排、按召回排名决策；没有降级时为 null"`
	Config     string             `json:"config" doc:"路由配置版本"`
	Catalog    int64              `json:"catalog" doc:"技能库版本：本地索引已应用的最大事件 id"`
}
