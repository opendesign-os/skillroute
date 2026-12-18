package models

type RolePath struct {
	Role int64 `path:"role" doc:"Custom role ID"`
}

type Role struct {
	ID          int64    `json:"id" doc:"Custom role ID, bound with role_type role"`
	NodeID      int64    `json:"node_id" doc:"Tenant the role belongs to; it can be bound only on scopes of this tenant"`
	Slug        string   `json:"slug" doc:"Identifier unique within the tenant; never changes"`
	Name        string   `json:"name" doc:"Display name"`
	Permissions []string `json:"permissions" doc:"Permission names the role grants, such as iam.members.read"`
}

type Roles struct {
	Roles []Role `json:"roles" doc:"Custom roles of the tenant, sorted by slug"`
}

type RoleQuery struct {
	NodeID int64 `query:"node_id" doc:"Tenant whose custom roles to list; defaults to the caller's tenant"`
}

type RoleDraft struct {
	NodeID      int64    `json:"node_id,omitempty" doc:"Tenant of the role; defaults to the caller's tenant"`
	Slug        string   `json:"slug" minLength:"1" maxLength:"64" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$" doc:"Identifier unique within the tenant; it never changes"`
	Name        string   `json:"name" minLength:"1" maxLength:"200" doc:"Display name"`
	Permissions []string `json:"permissions" minItems:"1" uniqueItems:"true" doc:"Permission names from the registry; the caller must hold each of them on the tenant"`
}

type RoleInput struct {
	Body RoleDraft
}

type RoleChange struct {
	Name        *string  `json:"name,omitempty" minLength:"1" maxLength:"200" doc:"New display name"`
	Permissions []string `json:"permissions,omitempty" minItems:"1" uniqueItems:"true" doc:"The full new list, which takes effect for every binding of the role; the caller must hold each permission being added"`
}

type UpdateRoleInput struct {
	RolePath
	Body RoleChange
}
