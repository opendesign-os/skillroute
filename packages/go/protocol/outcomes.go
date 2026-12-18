package protocol

const (
	Load   = "load"
	Choice = "choice"
)

type Outcome struct {
	Trace   string `json:"trace" minLength:"1" doc:"Handle of the route record, the id returned by POST /traces"`
	URI     string `json:"uri" doc:"Skill URI"`
	Used    bool   `json:"used" doc:"Whether the skill was used"`
	Helpful *bool  `json:"helpful,omitempty" doc:"Whether it helped; omit when unknown"`
	Source  string `json:"source" enum:"feedback,load,choice" doc:"feedback is explicit feedback; load is implicit feedback from loading with a trace; choice is the skill the user picked when asked"`
}
