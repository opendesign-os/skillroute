package models

import (
	"time"
)

type MemberPath struct {
	Member string `path:"member" format:"uuid" doc:"Member ID"`
}

type Member struct {
	ID        string    `json:"id" doc:"Member ID; a person has one member in each tenant they belong to"`
	NodeID    int64     `json:"node_id" doc:"Node the member sits in, which also decides the tenant; the tenant itself means unassigned"`
	AccountID *string   `json:"account_id" doc:"Login service account linked to the member; null until the person accepts the invitation or signs in"`
	Account   *Account  `json:"account,omitempty" doc:"The linked account; absent while account_id is null"`
	Email     string    `json:"email" doc:"Email address the member was invited or created with; unique within the tenant"`
	Path      string    `json:"path" doc:"Reporting chain: member IDs from the top to this member, separated by dots"`
	Type      string    `json:"type" enum:"member,guest" doc:"member: gets the implicit member role and the bindings of their node and its ancestors; guest: gets only what is granted to them, their groups and node 1 (everyone)"`
	Status    string    `json:"status" enum:"invited,active,inactive" doc:"invited: waiting for the person to accept, and deleted when not accepted within 7 days; active: can sign in and act; inactive: the member's tokens and keys are refused"`
	CreatedAt time.Time `json:"created_at" doc:"When the member was invited or created"`
}

type Members struct {
	Members []Member `json:"members" doc:"Members of this page, sorted by email"`
	Next    string   `json:"next,omitempty" doc:"Cursor to pass as after for the next page; present whenever this page is full, so the next page may be empty"`
}

type MemberQuery struct {
	NodeID int64  `query:"node_id" doc:"Members in this node and below; defaults to the caller's tenant, or every tenant for callers without one"`
	Status string `query:"status" enum:"invited,active,inactive" doc:"Only members with this status"`
	Type   string `query:"type" enum:"member,guest" doc:"Only regular members or only guests"`
	Q      string `query:"q" maxLength:"200" doc:"Case-insensitive search for this text in member emails and account names"`
	After  string `query:"after" doc:"Pagination cursor: ID of the last member on the previous page"`
	Limit  int32  `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum number of members to return"`
}

type Invitation struct {
	Email    string  `json:"email" format:"email" maxLength:"320" doc:"Email address to invite; stored in lower case and unique within the tenant"`
	NodeID   int64   `json:"node_id,omitempty" doc:"Node to place the member in: an active tenant or node below it, not a personal space; defaults to the caller's tenant"`
	Type     string  `json:"type,omitempty" enum:"member,guest" default:"member" doc:"member, or guest for someone who gets only the permissions granted to them explicitly"`
	GroupIDs []int64 `json:"group_ids,omitempty" doc:"Groups of the same tenant to add the member to; each needs the rights of adding a member to that group"`
}

type InviteInput struct {
	Body Invitation
}

type MemberChange struct {
	NodeID    *int64  `json:"node_id,omitempty" doc:"New node inside the same tenant; it must be active and not a personal space"`
	Type      *string `json:"type,omitempty" enum:"member,guest" doc:"New type: member, or guest for only the permissions granted explicitly"`
	Status    *string `json:"status,omitempty" enum:"active,inactive" doc:"inactive refuses the member's tokens and keys and revokes their user keys; active lets the member back in"`
	ManagerID *string `json:"manager_id,omitempty" doc:"Direct manager in the same tenant, who cannot be the member or one of their reports; the member's reports move along. An empty string makes the member top-level"`
}

type UpdateMemberInput struct {
	MemberPath
	Body MemberChange
}
