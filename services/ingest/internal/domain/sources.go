package domain

type Location map[string]string

type Origin struct {
	Kind     string   `json:"kind" enum:"zip,git" doc:"Source kind"`
	Source   int64    `json:"source,omitzero" doc:"ID of the source binding; empty for direct uploads"`
	Location Location `json:"location,omitempty" doc:"Location in the source; fields depend on the kind: repo, ref and path for git"`
	Revision string   `json:"revision,omitempty" doc:"Revision in the source: the commit for git"`
	Path     string   `json:"path,omitempty" doc:"Path of the skill directory in the source"`
	Channel  string   `json:"channel" doc:"Channel moved after approval"`
}

type Snapshot struct {
	Origin  Origin
	Root    string
	Entries []Entry
}

type Request struct {
	Location Location
	Body     []byte
}
