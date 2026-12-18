package models

import (
	"time"
)

type BindingPath struct {
	Binding int64 `path:"binding" doc:"Binding ID"`
}

type Binding struct {
	ID            int64      `json:"id" doc:"Binding ID"`
	NodeID        int64      `json:"node_id" doc:"Node of the scope: the node, the node of the resource, or the tenant of a relative scope"`
	PrincipalType string     `json:"principal_type" enum:"member,group,key,node" doc:"Who receives the role: a member, a group of members, an API key, or node for the members placed in that node or below it (node 1 is everyone, guests included; other nodes leave guests out)"`
	PrincipalID   string     `json:"principal_id" doc:"Member ID, group ID, key ID or node ID; node 1 is everyone"`
	RoleType      string     `json:"role_type" enum:"preset,role" doc:"preset for a preset role from the registry, role for a custom role"`
	RoleID        string     `json:"role_id" doc:"Preset slug or custom role ID"`
	ScopeType     string     `json:"scope_type" doc:"node for a node and everything below it, relative for a scope relative to each member, or a resource type such as skill"`
	ScopeID       string     `json:"scope_id" doc:"Node ID (1 is the platform), relation (self, node or member), or the product's resource ID"`
	Effect        string     `json:"effect" enum:"allow,deny" doc:"allow grants the role's permissions; deny blocks the deniable ones on the scope for the principal, except for the listed exceptions"`
	Exceptions    []string   `json:"exceptions" doc:"Members and groups a deny rule does not apply to, written as member:<id> or group:<id>"`
	ExpiresAt     *time.Time `json:"expires_at" doc:"When the binding stops applying and is deleted; null for no expiry"`
	CreatedAt     time.Time  `json:"created_at" doc:"When the binding was created"`
	Inherited     bool       `json:"inherited" doc:"Bound on an ancestor of the requested scope, so it cannot be removed there"`
}

type Bindings struct {
	Bindings []Binding `json:"bindings" doc:"Bindings in ID order; with inherited, ordered from the platform down to the scope"`
	Next     int64     `json:"next,omitzero" doc:"Cursor to pass as after for the next page; present whenever this page is full, so the next page may be empty"`
}

type BindingQuery struct {
	PrincipalType string    `query:"principal_type" enum:"member,group,key,node" doc:"Only bindings of this principal type"`
	PrincipalID   string    `query:"principal_id" doc:"Only bindings of this principal: a member ID, group ID, key ID or node ID"`
	RoleType      string    `query:"role_type" enum:"preset,role" doc:"Only bindings of preset roles or only those of custom roles"`
	RoleID        string    `query:"role_id" doc:"Only bindings of this preset slug or custom role ID"`
	ScopeType     string    `query:"scope_type" doc:"Only bindings on this scope type: node, relative or a resource type"`
	ScopeID       string    `query:"scope_id" doc:"Only bindings on this scope ID: a node ID, a relation, or, with a resource scope_type, a resource reference the product resolves, such as acme/billing/refunds for a skill"`
	Effect        string    `query:"effect" enum:"allow,deny" doc:"Only allow bindings or only deny rules"`
	Inherited     bool      `query:"inherited" doc:"With scope_type and scope_id of a node or resource, list every binding in effect there, including those on its ancestors; the other filters and pagination do not apply"`
	ExpiresBefore time.Time `query:"expires_before" doc:"Only bindings that expire before this time"`
	After         int64     `query:"after" doc:"Pagination cursor: ID of the last binding on the previous page"`
	Limit         int32     `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum number of bindings to return; ignored with inherited"`
}

type BindingDraft struct {
	PrincipalType string `json:"principal_type" enum:"member,group,key,node" doc:"Who receives the role: a member, a group, an API key, or node for the members placed in that node or below it"`
	PrincipalID   string `json:"principal_id" minLength:"1" doc:"Member ID, group ID, key ID or node ID; node 1 is everyone"`
	Grant
	Effect     string     `json:"effect,omitempty" enum:"allow,deny" default:"allow" doc:"allow grants the role; deny adds a deny rule, possible only on tenant scopes for principals of that tenant"`
	Exceptions []string   `json:"exceptions,omitempty" doc:"Deny rules only: members and groups the rule does not apply to, written as member:<id> or group:<id>"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty" doc:"When the binding stops applying; must be in the future. Omit for no expiry"`
}

type BindingInput struct {
	Body BindingDraft
}
