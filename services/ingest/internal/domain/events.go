package domain

const System = "system"

type Event struct {
	Actor   string
	Action  string
	URI     string
	Version string
	Detail  any
}

var derived = map[string]bool{"channel": true, "yank": true, "revoke": true, "visibility": true, "status": true, "override": true}

func (e Event) Derived() bool {
	return derived[e.Action]
}
