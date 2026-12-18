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

var Decisions = []string{Route, Ambiguous, NoRoute}

type Task struct {
	Request     string   `json:"request" minLength:"1" doc:"Task request as written; truncated beyond 2000 characters"`
	Active      []string `json:"active,omitempty" doc:"Skill URIs already loaded in the session, in load order"`
	Explicit    []string `json:"explicit,omitempty" doc:"Skill URIs matched by project rules, filled in by Edge"`
	OS          string   `json:"os,omitempty" doc:"Operating system, such as linux, macos or windows; no OS filter when omitted"`
	Commands    []string `json:"commands,omitzero" doc:"Available commands; no command filter when omitted; an empty list keeps only skills that need no commands"`
	Interactive *bool    `json:"interactive,omitempty" doc:"Whether the user can be asked a question; defaults to true"`
}

type Candidate struct {
	URI         string         `json:"uri" example:"skill://acme/billing/refunds" doc:"Skill URI"`
	Version     string         `json:"version" doc:"ID of the version on the stable channel that routing considered"`
	Reason      string         `json:"reason" enum:"explicit,rule,continue,recall" doc:"explicit: named in the request; rule: project rule; continue: carried over from the session; recall: retrieved"`
	Ranks       map[string]int `json:"ranks" doc:"Rank in each of the lexicon, grams and dense recalls; recalls that missed are absent"`
	Fused       float64        `json:"fused" doc:"RRF fusion score of the three ranks"`
	Score       *float64       `json:"score" nullable:"true" doc:"Rerank score; null without reranking"`
	Probability *float64       `json:"probability" nullable:"true" doc:"Probability from 0 to 1 that the skill fits the task: the calibrated rerank score plus the skill's adoption shift from production feedback, clamped to 0..1; null without reranking"`
	Requires    []string       `json:"requires" doc:"URIs of required skills"`
	Question    *string        `json:"question" nullable:"true" doc:"Expanded question matched by dense recall; null when no question matched"`
	Evidence    string         `json:"evidence" doc:"Excerpt with the most word overlap with the request"`
	Selected    bool           `json:"selected" doc:"Whether it was recommended"`
	Substitute  bool           `json:"substitute" doc:"Judged a substitute because it is highly similar to a recommended skill"`
}

type Trace struct {
	ID         *string            `json:"id" nullable:"true" doc:"Handle of the route record to pass unchanged when loading, running and giving feedback: it is signed for the caller and accepted while the route record is kept; null on dry_run"`
	Decision   string             `json:"decision" enum:"route,ambiguous,no_route" doc:"route: recommend; ambiguous: ask the user; no_route: recommend nothing"`
	Skills     []Candidate        `json:"skills" doc:"For route, the recommended skills sorted by dependency; for ambiguous, the candidates for the user to choose from"`
	Candidates []Candidate        `json:"candidates" doc:"All candidates that entered reranking, in final rank order"`
	Timings    map[string]float64 `json:"timings" doc:"Duration of each stage in milliseconds: filter, recall, rerank, decide"`
	Fallback   *string            `json:"fallback" nullable:"true" enum:"keyword,rank" doc:"Fallback: keyword uses keyword recall only; rank skips reranking and decides by recall rank; null without fallback"`
	Config     string             `json:"config" doc:"Routing configuration version"`
	Catalog    int64              `json:"catalog" doc:"Catalog version: the largest event id applied to the local index"`
}
