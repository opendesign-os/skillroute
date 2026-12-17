package models

import (
	"time"
)

type BindingPath struct {
	Binding int64 `path:"binding" doc:"Binding ID"`
}

type Binding struct {
	ID            int64      `json:"id"`
	NodeID        int64      `json:"node_id" doc:"Node of the scope: the node, the node of the resource, or the tenant of a relative scope"`
	PrincipalType string     `json:"principal_type" enum:"member,group,key,node"`
	PrincipalID   string     `json:"principal_id" doc:"Member ID, group ID, key ID or node ID; node 1 is everyone"`
	RoleType      string     `json:"role_type" enum:"preset,role"`
	RoleID        string     `json:"role_id"`
	ScopeType     string     `json:"scope_type" doc:"node, relative or a resource type"`
	ScopeID       string     `json:"scope_id" doc:"Node ID (1 is the platform), relation, or the product's resource ID"`
	Effect        string     `json:"effect" enum:"allow,deny"`
	Exceptions    []string   `json:"exceptions" doc:"Members and groups a deny rule does not apply to, written as member:<id> or group:<id>"`
	ExpiresAt     *time.Time `json:"expires_at"`
	CreatedAt     time.Time  `json:"created_at"`
	Inherited     bool       `json:"inherited" doc:"Bound on an ancestor of the requested scope, so it cannot be removed there"`
}

type Bindings struct {
	Bindings []Binding `json:"bindings"`
	Next     int64     `json:"next,omitzero" doc:"Cursor for the next page; absent when there is no next page"`
}

type BindingQuery struct {
	PrincipalType string    `query:"principal_type" enum:"member,group,key,node"`
	PrincipalID   string    `query:"principal_id"`
	RoleType      string    `query:"role_type" enum:"preset,role"`
	RoleID        string    `query:"role_id"`
	ScopeType     string    `query:"scope_type"`
	ScopeID       string    `query:"scope_id" doc:"Resource references are resolved by the product, such as acme/billing/refunds for a skill"`
	Effect        string    `query:"effect" enum:"allow,deny"`
	Inherited     bool      `query:"inherited" doc:"With scope_type and scope_id of a node or resource, list every binding in effect there, including those on its ancestors; the other filters and pagination do not apply"`
	ExpiresBefore time.Time `query:"expires_before" doc:"Only bindings that expire before this time"`
	After         int64     `query:"after" doc:"Pagination cursor: ID of the last binding on the previous page"`
	Limit         int32     `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type BindingDraft struct {
	PrincipalType string `json:"principal_type" enum:"member,group,key,node"`
	PrincipalID   string `json:"principal_id" minLength:"1" doc:"Member ID, group ID, key ID or node ID; node 1 is everyone"`
	Grant
	Effect     string     `json:"effect,omitempty" enum:"allow,deny" default:"allow"`
	Exceptions []string   `json:"exceptions,omitempty" doc:"Deny rules only: members and groups the rule does not apply to, written as member:<id> or group:<id>"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

type BindingInput struct {
	Body BindingDraft
}
