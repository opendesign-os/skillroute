package models

import (
	"encoding/json"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type SkillPath struct {
	Skill string `path:"skill" doc:"Skill URI without the skill:// prefix, URL-encoded as a whole, so skill://acme/billing/refunds is sent as acme%2Fbilling%2Frefunds" example:"acme/billing/refunds"`
}

func (p SkillPath) URI() string {
	return skill.URI(p.Skill)
}

type Skill struct {
	URI        string `json:"uri" doc:"Skill URI skill://<namespace>/<name>; the namespace path starts with the tenant slug, or is <tenant>/~<username> for a personal skill, and the name comes from SKILL.md" example:"skill://acme/billing/refunds"`
	Visibility string `json:"visibility" enum:"public,internal,private" doc:"public: visible to every caller; internal: visible to members of the owning tenant except guests; private: visible only to callers granted skills.skills.read on the skill or its namespace. Deny rules hide public and internal skills from callers without such a grant. New skills start as private, and personal skills are always private"`
	Requested  string `json:"requested,omitempty" doc:"Visibility requested by an admin and awaiting a platform reviewer's decision, currently always public; omitted when no request is pending"`
	Status     string `json:"status" enum:"active,deprecated" doc:"active, or deprecated: still readable but left out of automatic recommendations. New skills are active"`
	Listed     bool   `json:"listed" doc:"Whether the router may include the skill in its MCP skills/list results and offer it as an MCP prompt, which hosts show as a slash command; false for new skills"`
	Successor  string `json:"successor,omitempty" doc:"URI of the skill that replaces this one after a rename or transfer; omitted when not set, and cleared when that skill is deleted"`
}

type Listing struct {
	Skill
	Stable       string   `json:"stable,omitempty" doc:"ID of the version the stable channel points to; omitted when the skill has no stable version"`
	Label        string   `json:"label,omitempty" doc:"metadata.version of the stable version, for display only; omitted when it has none"`
	Description  string   `json:"description" doc:"Description from the frontmatter of the stable version, cut to 600 characters; empty until derived data for the stable version exists"`
	Domain       string   `json:"domain" doc:"Effective domain of the stable version, one of the platform's domain list: the override when set, otherwise the merged metadata; empty when there is none"`
	Tags         []string `json:"tags" doc:"Effective tags of the stable version in lowercase: the override when set, otherwise the merged metadata; empty when there are none"`
	Trigger      bool     `json:"trigger" doc:"Whether SKILL.md of the stable version has a trigger section (content under headings such as When to use)"`
	Availability *Verdict `json:"availability,omitempty" doc:"Whether the skill is on for the caller's agents, and the rule or choice that decides it; absent for callers outside any tenant"`
}

type SkillQuery struct {
	Namespace string `query:"namespace" doc:"Only skills in this namespace or below it, such as acme/billing; matched by whole path segments"`
	Q         string `query:"q" doc:"Case-insensitive text that the URI or the description of the stable version must contain"`
	Domain    string `query:"domain" doc:"Only skills whose effective domain is this value from the platform's domain list"`
	Tag       string `query:"tag" doc:"Only skills that have this effective tag; tags are lowercase and matched exactly"`
	After     string `query:"after" doc:"Pagination cursor: the next value of the previous page, which is the URI of its last skill; omit for the first page"`
	Limit     int32  `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum number of skills on the page"`
}

type Skills struct {
	Skills []Listing `json:"skills" doc:"Skills on this page, sorted by URI"`
	Next   string    `json:"next,omitempty" doc:"Cursor to pass as after for the next page: the URI of the last skill here. Set whenever this page is full, so the next page can be empty; omitted otherwise"`
}

type Channel struct {
	Name    string `json:"name" doc:"Channel name such as stable or beta: up to 32 lowercase letters and digits, separated by single dots, underscores or hyphens"`
	Version string `json:"version" doc:"ID of the published version the channel points to"`
}

type SkillDetail struct {
	Skill
	Permissions  []string                   `json:"permissions" doc:"Permissions the caller holds for this skill: always skills.skills.read, plus any of skills.versions.read, skills.versions.write, skills.versions.review, skills.skills.manage and iam.bindings.write (grant access to this skill) the caller holds on the skill, and skills.public.review when held on the platform"`
	Availability *Verdict                   `json:"availability,omitempty" doc:"Whether the skill is on for the caller's agents, and the rule or choice that decides it; absent for callers outside any tenant"`
	Channels     []Channel                  `json:"channels" doc:"Channels of the skill and the versions they point to, sorted by name"`
	Certified    []string                   `json:"certified" doc:"IDs of the versions a platform reviewer approved, sorted by ID; channels of a public skill can point only to these"`
	Overrides    map[string]json.RawMessage `json:"overrides" doc:"Manual overrides keyed by field (domain, tags, requires, questions); each replaces the merged value of that field for every version until it is removed"`
}

type SkillChange struct {
	Status    *string `json:"status,omitempty" enum:"active,deprecated" doc:"active, or deprecated: still readable but left out of automatic recommendations. Omit to keep the current status"`
	Listed    *bool   `json:"listed,omitempty" doc:"Whether the router may include the skill in its MCP skills/list results and offer it as an MCP prompt, which hosts show as a slash command; omit to keep the current value"`
	Successor *string `json:"successor,omitempty" doc:"Full URI of an existing skill that replaces this one after a rename or transfer, such as skill://acme/billing/refunds-v2; setting it also deprecates this skill unless status is given, and an empty string clears it"`
}

type UpdateSkillInput struct {
	SkillPath
	Body SkillChange
}

type FieldPath struct {
	SkillPath
	Field string `path:"field" enum:"domain,tags,requires,questions" doc:"Field to override: domain, tags, requires (skills this one depends on) or questions (expanded questions used for recall)"`
}

type Override struct {
	Field string          `json:"field,omitempty" readOnly:"true" doc:"Field the override applies to, taken from the path"`
	Value json.RawMessage `json:"value" doc:"domain: a value from the platform's domain list; tags: up to 16 strings of at most 64 characters, stored in lowercase; requires: up to 20 skill URIs; questions: up to 20 strings of at most 500 characters. Blank and duplicate items and items over the length limit are dropped, and the response holds the stored value"`
}

type OverrideInput struct {
	FieldPath
	Body Override
}

type Visibility struct {
	Visibility string `json:"visibility" enum:"public,internal,private" doc:"Target visibility. internal and private apply at once and drop a pending request; public records a request that a platform reviewer decides, and submitting the current visibility withdraws a pending request. Personal skills can only be private"`
}

type VisibilityInput struct {
	SkillPath
	Body Visibility
}

type Rebuild struct {
	Skills int `json:"skills" doc:"Number of skills a rebuild job was queued for, which is every skill on the platform"`
}

type HistoryInput struct {
	SkillPath
	iam.HistoryQuery
}
