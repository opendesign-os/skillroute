package value_objects

type Location map[string]string

type Origin struct {
	Kind     string   `json:"kind" enum:"zip,git" doc:"来源类型"`
	Source   int64    `json:"source,omitempty" doc:"来源绑定的 ID；直接上传时为空"`
	Location Location `json:"location,omitempty" doc:"来源的位置，字段随类型而定：git 是 repo、ref、path"`
	Revision string   `json:"revision,omitempty" doc:"来源的修订号：git 是 commit"`
	Path     string   `json:"path,omitempty" doc:"技能目录在来源里的路径"`
	Channel  string   `json:"channel" doc:"审核通过后移动的通道"`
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
