package models

import (
	"time"
)

type MemberPath struct {
	Member string `path:"member" format:"uuid" doc:"Member ID"`
}

type Member struct {
	ID        string    `json:"id"`
	NodeID    int64     `json:"node_id" doc:"Node the member sits in, which also decides the tenant; the tenant itself means unassigned"`
	AccountID *string   `json:"account_id" doc:"Null until the person accepts the invitation or signs in"`
	Account   *Account  `json:"account,omitempty"`
	Email     string    `json:"email"`
	Path      string    `json:"path" doc:"Reporting chain: member IDs from the top to this member, separated by dots"`
	Type      string    `json:"type" enum:"member,guest" doc:"guest: only the permissions granted to them explicitly"`
	Status    string    `json:"status" enum:"invited,active,inactive"`
	Source    string    `json:"source" enum:"manual,api,scim,oidc"`
	CreatedAt time.Time `json:"created_at"`
}

type Members struct {
	Members []Member `json:"members"`
	Next    string   `json:"next,omitempty" doc:"Cursor for the next page; empty when there is no next page"`
}

type MemberQuery struct {
	NodeID int64  `query:"node_id" doc:"Members in this node and below; defaults to the caller's tenant"`
	Status string `query:"status" enum:"invited,active,inactive"`
	Type   string `query:"type" enum:"member,guest"`
	Q      string `query:"q" maxLength:"200" doc:"Search in emails and names"`
	After  string `query:"after" doc:"Pagination cursor: ID of the last member on the previous page"`
	Limit  int32  `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type Invitation struct {
	Email    string  `json:"email" format:"email" maxLength:"320"`
	NodeID   int64   `json:"node_id,omitempty" doc:"Node to place the member in; defaults to the caller's tenant"`
	Type     string  `json:"type,omitempty" enum:"member,guest" default:"member"`
	GroupIDs []int64 `json:"group_ids,omitempty" doc:"Groups to add the member to"`
}

type InviteInput struct {
	Body Invitation
}

type MemberChange struct {
	NodeID    *int64  `json:"node_id,omitempty" doc:"New node inside the same tenant"`
	Type      *string `json:"type,omitempty" enum:"member,guest"`
	Status    *string `json:"status,omitempty" enum:"active,inactive" doc:"inactive also revokes the member's user keys"`
	ManagerID *string `json:"manager_id,omitempty" doc:"Direct manager in the same tenant; an empty string makes the member top-level"`
}

type UpdateMemberInput struct {
	MemberPath
	Body MemberChange
}
