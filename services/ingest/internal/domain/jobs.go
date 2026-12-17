package domain

type Annotate struct {
	URI     string `json:"uri"`
	Version string `json:"version"`
}

func (Annotate) Kind() string { return "annotate" }

type Derive struct {
	URI string `json:"uri"`
}

func (Derive) Kind() string { return "derive" }

type Sync struct {
	Source int64 `json:"source"`
}

func (Sync) Kind() string { return "sync" }

type Collect struct{}

func (Collect) Kind() string { return "collect" }

type Poll struct{}

func (Poll) Kind() string { return "poll" }

type Maintain struct{}

func (Maintain) Kind() string { return "maintain" }
