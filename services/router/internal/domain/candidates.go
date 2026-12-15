package domain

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
