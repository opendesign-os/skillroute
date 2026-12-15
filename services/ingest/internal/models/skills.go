package models

import (
	"encoding/json"
	"time"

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
	Stable      string   `json:"stable,omitempty" doc:"Version the stable channel points to"`
	Label       string   `json:"label,omitempty" doc:"Label of the stable version"`
	Description string   `json:"description"`
	Domain      string   `json:"domain"`
	Tags        []string `json:"tags"`
	Trigger     bool     `json:"trigger" doc:"Whether SKILL.md of the stable version has a trigger section (content under headings such as When to use)"`
}

type SkillQuery struct {
	Namespace string `query:"namespace" doc:"Namespace prefix, matched by whole segments"`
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
	Role      string                     `json:"role" enum:"none,read,write,admin" doc:"Caller's role on this skill"`
	Channels  []Channel                  `json:"channels"`
	Certified []string                   `json:"certified" doc:"Versions approved by a platform reviewer; channels of a public skill can point only to these"`
	Overrides map[string]json.RawMessage `json:"overrides" doc:"Manual overrides by field; they stay in effect across versions"`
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

type Event struct {
	ID      int64           `json:"id"`
	At      time.Time       `json:"at"`
	Actor   string          `json:"actor"`
	Action  string          `json:"action"`
	URI     string          `json:"uri,omitempty" doc:"Skill URI; absent for namespace changes such as grants, review policies and source bindings"`
	Version string          `json:"version,omitempty"`
	Label   string          `json:"label,omitempty" doc:"Version label; empty when the version was deleted or has no label"`
	Detail  json.RawMessage `json:"detail,omitzero"`
}

type EventQuery struct {
	After int64 `query:"after" doc:"Pagination cursor: id of the last event on the previous page; events are newest first"`
	Limit int32 `query:"limit" default:"100" minimum:"1" maximum:"500"`
}

type EventsInput struct {
	SkillPath
	EventQuery
}

type Events struct {
	Events []Event `json:"events"`
	Next   int64   `json:"next,omitzero" doc:"Cursor for the next page, passed as after; empty when there is no next page"`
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

type Caller struct {
	User     string   `json:"user" doc:"User name, which is also the user's own namespace"`
	Orgs     []string `json:"orgs" doc:"Organizations of the user"`
	Teams    []string `json:"teams" doc:"Teams of the user, written as org/team"`
	Admins   []string `json:"admins" doc:"Admin prefixes mapped from identity provider groups; * means platform admin"`
	Reviewer bool     `json:"reviewer" doc:"Whether the user is a platform reviewer"`
}
