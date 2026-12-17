package models

type Rule struct {
	ID        int64  `json:"id" readOnly:"true"`
	Principal string `json:"principal" doc:"Who the rule applies to: node:<tenant id> for the whole tenant, group:<group id>, or member:<member id> for the caller's own choice" example:"group:12"`
	Target    string `json:"target" doc:"skill:<path>, node:<namespace path> or source:public|shared" example:"node:acme/billing"`
	Tier      string `json:"tier" enum:"blocked,optional,enabled,required" doc:"A member's own choice is enabled or blocked"`
}

type RuleInput struct {
	Body Rule
}

type RulePath struct {
	ID int64 `path:"id" doc:"Rule ID"`
}

type Rules struct {
	Rules []Rule `json:"rules"`
}

type Verdict struct {
	Tier   string `json:"tier" enum:"blocked,optional,enabled,required"`
	On     bool   `json:"on" doc:"Whether the skill is on for the caller's agents"`
	Rule   *Rule  `json:"rule,omitempty" doc:"Rule that set the tier; absent when the default applies"`
	Choice *Rule  `json:"choice,omitempty" doc:"The caller's own choice when it decides"`
}
