package models

import (
	"encoding/json"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type SkillPath struct {
	Skill string `path:"skill" doc:"Skill URI without skill://, URL-encoded as a whole" example:"acme/billing/refunds"`
}

func (p SkillPath) URI() string {
	return skill.URI(p.Skill)
}

type Skill struct {
	URI        string `json:"uri" example:"skill://acme/billing/refunds"`
	Visibility string `json:"visibility" enum:"public,internal,private"`
	Requested  string `json:"requested,omitempty" doc:"Visibility request awaiting platform review"`
	Status     string `json:"status" enum:"active,deprecated" doc:"deprecated: still readable but left out of automatic recommendations"`
	Listed     bool   `json:"listed" doc:"Whether the skill appears in partial skills/list results"`
	Successor  string `json:"successor,omitempty" doc:"New URI after a rename or transfer"`
}

type Listing struct {
	Skill
	Stable       string   `json:"stable,omitempty" doc:"Version the stable channel points to"`
	Label        string   `json:"label,omitempty" doc:"Label of the stable version"`
	Description  string   `json:"description"`
	Domain       string   `json:"domain"`
	Tags         []string `json:"tags"`
	Trigger      bool     `json:"trigger" doc:"Whether SKILL.md of the stable version has a trigger section (content under headings such as When to use)"`
	Availability *Verdict `json:"availability,omitempty" doc:"Whether the skill is on for the caller's agents, and the rule or choice that decides it; absent for callers outside any tenant"`
}

type SkillQuery struct {
	Namespace string `query:"namespace" doc:"Namespace, matched by whole segments"`
	Q         string `query:"q" doc:"Search in URIs and descriptions"`
	Domain    string `query:"domain"`
	Tag       string `query:"tag"`
	After     string `query:"after" doc:"Pagination cursor: URI of the last skill on the previous page"`
	Limit     int32  `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type Skills struct {
	Skills []Listing `json:"skills"`
	Next   string    `json:"next,omitempty" doc:"Cursor for the next page; empty when there is no next page"`
}

type Channel struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type SkillDetail struct {
	Skill
	Permissions  []string                   `json:"permissions" doc:"Permissions the caller holds on this skill"`
	Availability *Verdict                   `json:"availability,omitempty" doc:"Whether the skill is on for the caller's agents, and the rule or choice that decides it; absent for callers outside any tenant"`
	Channels     []Channel                  `json:"channels"`
	Certified    []string                   `json:"certified" doc:"Versions approved by a platform reviewer; channels of a public skill can point only to these"`
	Overrides    map[string]json.RawMessage `json:"overrides" doc:"Manual overrides by field; they stay in effect across versions"`
}

type SkillChange struct {
	Status    *string `json:"status,omitempty" enum:"active,deprecated" doc:"deprecated: still readable but left out of automatic recommendations"`
	Listed    *bool   `json:"listed,omitempty" doc:"Whether the skill appears in partial skills/list results"`
	Successor *string `json:"successor,omitempty" doc:"New URI after a rename or transfer, which also deprecates this skill; an empty string clears it"`
}

type UpdateSkillInput struct {
	SkillPath
	Body SkillChange
}

type FieldPath struct {
	SkillPath
	Field string `path:"field" enum:"domain,tags,requires,questions"`
}

type Override struct {
	Field string          `json:"field,omitempty" readOnly:"true"`
	Value json.RawMessage `json:"value" doc:"domain is one of the domain list; tags, requires (skill URIs) and questions are arrays of strings"`
}

type OverrideInput struct {
	FieldPath
	Body Override
}

type Visibility struct {
	Visibility string `json:"visibility" enum:"public,internal,private" doc:"Making a skill public needs platform review: an admin requests it and a platform reviewer decides; submitting the current visibility again withdraws the request"`
}

type VisibilityInput struct {
	SkillPath
	Body Visibility
}

type Rebuild struct {
	Skills int `json:"skills" doc:"Number of skills queued for rebuilding"`
}

type HistoryInput struct {
	SkillPath
	iam.HistoryQuery
}
