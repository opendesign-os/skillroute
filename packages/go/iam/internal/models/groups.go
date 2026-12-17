package models

type GroupPath struct {
	Group int64 `path:"group" doc:"Group ID"`
}

type Group struct {
	ID     int64  `json:"id"`
	NodeID int64  `json:"node_id" doc:"Tenant of the group"`
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Source string `json:"source" enum:"manual,api,scim,oidc"`
	Size   int64  `json:"size,omitzero" doc:"Number of members"`
}

type Groups struct {
	Groups []Group `json:"groups"`
}

type GroupQuery struct {
	NodeID int64 `query:"node_id" doc:"Tenant of the groups; defaults to the caller's tenant"`
}

type GroupDraft struct {
	NodeID int64  `json:"node_id,omitempty" doc:"Tenant of the group; defaults to the caller's tenant"`
	Slug   string `json:"slug" minLength:"1" maxLength:"64" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$"`
	Name   string `json:"name" minLength:"1" maxLength:"200"`
}

type GroupInput struct {
	Body GroupDraft
}

type GroupChange struct {
	Name string `json:"name" minLength:"1" maxLength:"200"`
}

type UpdateGroupInput struct {
	GroupPath
	Body GroupChange
}

type Membership struct {
	GroupID  int64  `json:"group_id"`
	MemberID string `json:"member_id"`
	Source   string `json:"source" enum:"manual,api,scim,oidc"`
	Email    string `json:"email"`
	Name     string `json:"name"`
}

type Memberships struct {
	Memberships []Membership `json:"memberships"`
}

type MembershipPath struct {
	GroupPath
	MemberPath
}
