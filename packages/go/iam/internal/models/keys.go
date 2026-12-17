package models

import (
	"time"
)

type KeyPath struct {
	Key int64 `path:"key" doc:"Key ID"`
}

type Key struct {
	ID        int64      `json:"id"`
	NodeID    int64      `json:"node_id" doc:"Tenant of the key; 1, the platform, for system keys"`
	MemberID  *string    `json:"member_id" doc:"Member a user key acts for"`
	Type      string     `json:"type" enum:"system,tenant,user"`
	Path      string     `json:"path" doc:"Issuance chain: key IDs from the issuing system key to this key"`
	Name      string     `json:"name"`
	Suffix    string     `json:"suffix" doc:"Last 4 characters of the key"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	RevokedAt *time.Time `json:"revoked_at"`
}

type Keys struct {
	Keys []Key `json:"keys"`
}

type KeyQuery struct {
	NodeID   int64  `query:"node_id" doc:"Tenant of the keys, or 1 for system keys; defaults to the caller's tenant"`
	MemberID string `query:"member_id" doc:"Only the user keys of this member"`
}

type Grant struct {
	RoleType  string `json:"role_type" enum:"preset,role"`
	RoleID    string `json:"role_id" minLength:"1" doc:"Preset slug or custom role ID"`
	ScopeType string `json:"scope_type" minLength:"1" doc:"node, relative or a resource type such as skill"`
	ScopeID   string `json:"scope_id" minLength:"1" doc:"Node ID (1 is the platform), relation (self, node or member), or a resource reference the product resolves, such as acme/billing/refunds"`
}

type KeyDraft struct {
	Type      string     `json:"type" enum:"system,tenant,user"`
	NodeID    int64      `json:"node_id,omitempty" doc:"Tenant of a tenant key; defaults to the caller's tenant"`
	Name      string     `json:"name" minLength:"1" maxLength:"200"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" doc:"Defaults to the longest lifetime the iam.keys.lifetime setting allows"`
	Grants    []Grant    `json:"grants,omitempty" doc:"Roles and scopes granted to the key; required for user keys, whose grants cap them for good"`
}

type KeyInput struct {
	Body KeyDraft
}

type KeySecret struct {
	Key
	Secret string `json:"secret" doc:"The full key; returned only now"`
}
