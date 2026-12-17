package models

type RolePath struct {
	Role int64 `path:"role" doc:"Custom role ID"`
}

type Role struct {
	ID          int64    `json:"id"`
	NodeID      int64    `json:"node_id" doc:"Tenant of the role"`
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

type Roles struct {
	Roles []Role `json:"roles"`
}

type RoleQuery struct {
	NodeID int64 `query:"node_id" doc:"Tenant of the roles; defaults to the caller's tenant"`
}

type RoleDraft struct {
	NodeID      int64    `json:"node_id,omitempty" doc:"Tenant of the role; defaults to the caller's tenant"`
	Slug        string   `json:"slug" minLength:"1" maxLength:"64" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$"`
	Name        string   `json:"name" minLength:"1" maxLength:"200"`
	Permissions []string `json:"permissions" minItems:"1" uniqueItems:"true"`
}

type RoleInput struct {
	Body RoleDraft
}

type RoleChange struct {
	Name        *string  `json:"name,omitempty" minLength:"1" maxLength:"200"`
	Permissions []string `json:"permissions,omitempty" minItems:"1" uniqueItems:"true" doc:"The full list; changes every binding of the role"`
}

type UpdateRoleInput struct {
	RolePath
	Body RoleChange
}
