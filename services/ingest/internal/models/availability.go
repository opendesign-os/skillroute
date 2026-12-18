package models

type Rule struct {
	ID        int64  `json:"id" readOnly:"true" doc:"Rule ID assigned by the server; pass it to delete-availability"`
	Principal string `json:"principal" doc:"Who the rule applies to: node:<tenant id> for every member of the caller's tenant, group:<group id> for the members of a group in that tenant, or member:<member id> for the caller's own choice" example:"group:12"`
	Target    string `json:"target" doc:"What the rule covers: skill:<skill URI without skill://>, node:<namespace path> for every skill in that namespace and below it, or source:public or source:shared for the public skills of other tenants or the non-public skills of other tenants that the caller can see. The most specific matching target decides; at the same level group rules take precedence over tenant rules, and the widest tier among them wins" example:"node:acme/billing"`
	Tier      string `json:"tier" enum:"blocked,optional,enabled,required" doc:"blocked: off, and members cannot turn it on; optional: off until a member turns it on; enabled: on until a member turns it off; required: on, and members cannot turn it off. A member's own choice is enabled or blocked"`
}

type RuleInput struct {
	Body Rule
}

type RulePath struct {
	ID int64 `path:"id" doc:"ID of the rule or own choice to delete, as listed by list-availability"`
}

type Rules struct {
	Rules []Rule `json:"rules" doc:"Tenant and group rules of the caller's tenant and the caller's own choices, in creation order"`
}

type Verdict struct {
	Tier   string `json:"tier" enum:"blocked,optional,enabled,required" doc:"Tier in effect for the caller. Without a matching rule it follows the skill's source: required for skills of the caller's tenant, enabled for public skills of other tenants, and blocked for skills shared by other tenants; personal skills ignore rules and are enabled, or blocked when the tenant turned personal skills off"`
	On     bool   `json:"on" doc:"Whether the skill is on for the caller's agents: true for the enabled and required tiers, unless the caller's own choice turns an optional or enabled skill on or off"`
	Rule   *Rule  `json:"rule,omitempty" doc:"Rule that set the tier; absent when the default applies"`
	Choice *Rule  `json:"choice,omitempty" doc:"The caller's own choice when it decides; absent without a choice, and for the blocked and required tiers, where choices do not count"`
}
