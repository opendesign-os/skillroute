package domain

const System = "system"

type Event struct {
	Action  string
	URI     string
	Version string
	Node    int64
	Detail  any
}

var derived = map[string]bool{"channel": true, "yank": true, "revoke": true, "visibility": true, "status": true, "override": true, "delete": true}

func (e Event) Derived() bool {
	return derived[e.Action] && (e.Action != "delete" || e.Version == "")
}
