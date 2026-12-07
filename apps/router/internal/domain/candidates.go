package domain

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

type Candidate struct {
	URI        string
	Version    string
	Reason     string
	Ranks      map[string]int
	Fused      float64
	Score      *float64
	P          *float64
	Requires   []string
	Question   *string
	Evidence   string
	Selected   bool
	Substitute bool
}
