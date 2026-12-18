package models

type GroupPath struct {
	Group int64 `path:"group" doc:"Group ID"`
}

type Group struct {
	ID     int64  `json:"id" doc:"Group ID"`
	NodeID int64  `json:"node_id" doc:"Tenant the group belongs to; only members of this tenant can join it"`
	Slug   string `json:"slug" doc:"Identifier unique within the tenant; never changes"`
	Name   string `json:"name" doc:"Display name"`
	Size   int64  `json:"size,omitzero" doc:"Number of members; given in group lists only, and absent when the group has none"`
}

type Groups struct {
	Groups []Group `json:"groups" doc:"Groups of the tenant, sorted by slug"`
}

type GroupQuery struct {
	NodeID int64 `query:"node_id" doc:"Tenant whose groups to list; defaults to the caller's tenant"`
}

type GroupDraft struct {
	NodeID int64  `json:"node_id,omitempty" doc:"Tenant of the group; defaults to the caller's tenant"`
	Slug   string `json:"slug" minLength:"1" maxLength:"64" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$" doc:"Identifier unique within the tenant; it never changes"`
	Name   string `json:"name" minLength:"1" maxLength:"200" doc:"Display name"`
}

type GroupInput struct {
	Body GroupDraft
}

type GroupChange struct {
	Name string `json:"name" minLength:"1" maxLength:"200" doc:"New display name"`
}

type UpdateGroupInput struct {
	GroupPath
	Body GroupChange
}

type Membership struct {
	GroupID  int64  `json:"group_id" doc:"Group ID"`
	MemberID string `json:"member_id" doc:"Member ID"`
	Email    string `json:"email" doc:"Email address of the member"`
	Name     string `json:"name" doc:"Name of the member's account; empty until the invitation is accepted or when the account has no name"`
}

type Memberships struct {
	Memberships []Membership `json:"memberships" doc:"Members of the group, sorted by email"`
}

type MembershipPath struct {
	GroupPath
	MemberPath
}
