package models

type Outcome struct {
	Trace   string `json:"trace" minLength:"1" doc:"路由记录 id"`
	URI     string `json:"uri" doc:"技能 URI"`
	Used    bool   `json:"used" doc:"是否用了这个技能"`
	Helpful *bool  `json:"helpful,omitempty" doc:"是否有帮助；不清楚时不传"`
	Source  string `json:"source" enum:"feedback,load,choice" doc:"feedback 是显式反馈；load 是带 trace 加载时的隐式反馈；choice 是反问后用户选中的技能"`
}

type OutcomeInput struct {
	Body Outcome
}
