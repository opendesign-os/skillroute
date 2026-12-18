package models

import (
	"time"
)

type KeyPath struct {
	Key int64 `path:"key" doc:"Key ID"`
}

type Key struct {
	ID        int64      `json:"id" doc:"Key ID"`
	NodeID    int64      `json:"node_id" doc:"Tenant of the key; 1, the platform, for system keys"`
	MemberID  *string    `json:"member_id" doc:"Member a user key acts for; null for system and tenant keys"`
	Type      string     `json:"type" enum:"system,tenant,user" doc:"system: a platform key on node 1; tenant: a key of one tenant that acts for no member; user: a key that acts for member_id within its grants"`
	Path      string     `json:"path" doc:"Issuance chain: key IDs from the key that issued this one down to this key, separated by dots; only the key's own ID when a person created it"`
	Name      string     `json:"name" doc:"Display name"`
	Suffix    string     `json:"suffix" doc:"Last 4 characters of the secret, to tell keys apart"`
	CreatedAt time.Time  `json:"created_at" doc:"When the key was created"`
	ExpiresAt time.Time  `json:"expires_at" doc:"When the key stops working; rotation moves it to the full lifetime from then"`
	UsedAt    *time.Time `json:"used_at" doc:"Last time the key authenticated a request, recorded at most once a minute; null when never used"`
	RevokedAt *time.Time `json:"revoked_at" doc:"When the key was revoked; null otherwise. A key also stops working when a key in its issuance chain is revoked or expires, without its own revoked_at being set"`
}

type Keys struct {
	Keys []Key `json:"keys" doc:"Keys, newest first, including revoked and expired ones"`
}

type KeyQuery struct {
	NodeID   int64  `query:"node_id" doc:"Keys in this node and below: a tenant lists its own keys, 1 lists the system keys and the keys of every tenant; defaults to the caller's tenant"`
	MemberID string `query:"member_id" doc:"Only the user keys of this member ID; callers without iam.keys.read always get only their own user keys"`
}

type Grant struct {
	RoleType  string `json:"role_type" enum:"preset,role" doc:"preset for a preset role from the registry, role for a custom role"`
	RoleID    string `json:"role_id" minLength:"1" doc:"Preset slug such as owner, or custom role ID; a custom role must belong to the tenant of the scope"`
	ScopeType string `json:"scope_type" minLength:"1" doc:"node for a node and everything below it, relative for a scope relative to each member, or a resource type such as skill"`
	ScopeID   string `json:"scope_id" minLength:"1" doc:"Node ID (1 is the platform); for relative, self (the member themself and their personal space), node (the member's node and below, nothing for members placed directly in the tenant) or member (the member and everyone reporting to them), only for principals inside a tenant; or a resource reference the product resolves, such as acme/billing/refunds"`
}

type KeyDraft struct {
	Type      string     `json:"type" enum:"system,tenant,user" doc:"system: a platform key, which needs iam.platform.write; tenant: a key of one tenant that acts for no member; user: a key that acts for a member within its grants"`
	NodeID    int64      `json:"node_id,omitempty" doc:"Tenant of a tenant key; defaults to the caller's tenant. Ignored for system and user keys"`
	MemberID  string     `json:"member_id,omitempty" format:"uuid" doc:"Member a user key acts for; defaults to the signed-in member. Only system keys create user keys for other members"`
	Name      string     `json:"name" minLength:"1" maxLength:"200" doc:"Display name of the key"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" doc:"Expiry; must be in the future and no further ahead than the iam.keys.lifetime setting allows, which is also the default"`
	Grants    []Grant    `json:"grants,omitempty" doc:"Roles on scopes granted to the key as allow bindings, inside the key's tenant or on the platform for system keys; required for user keys, whose grants cap them for good"`
}

type KeyInput struct {
	Body KeyDraft
}

type KeySecret struct {
	Key
	Secret string `json:"secret" doc:"The full key to send as a Bearer token: ak_sys_, ak_tnt_ or ak_usr_ followed by 38 characters; returned only in this response"`
}
