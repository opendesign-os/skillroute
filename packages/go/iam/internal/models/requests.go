package models

import (
	"encoding/json"
	"time"
)

type RequestPath struct {
	Request int64 `path:"request" doc:"Request ID"`
}

type Request struct {
	ID         int64           `json:"id"`
	NodeID     int64           `json:"node_id" doc:"Node the decision applies to: the node of the object, or the requester's tenant for an object of another tenant"`
	Type       string          `json:"type"`
	MemberID   string          `json:"member_id" doc:"Requester"`
	ObjectType string          `json:"object_type"`
	ObjectID   string          `json:"object_id" doc:"Node ID or the product's resource ID"`
	Details    json.RawMessage `json:"details" doc:"Content of the request; after approval, merged with the approver's choices"`
	Reason     string          `json:"reason"`
	Status     string          `json:"status" enum:"pending,approved,rejected,cancelled,expired"`
	DecidedBy  *string         `json:"decided_by" doc:"Member who decided"`
	DecidedAt  *time.Time      `json:"decided_at"`
	Comment    *string         `json:"comment"`
	CreatedAt  time.Time       `json:"created_at"`
	ExpiresAt  time.Time       `json:"expires_at" doc:"A pending request expires at this time"`
}

type Requests struct {
	Requests []Request `json:"requests"`
	Next     int64     `json:"next,omitzero" doc:"Cursor for the next page; absent when there is no next page"`
}

type RequestQuery struct {
	MemberID string `query:"member_id" doc:"Only the requests of this member"`
	Status   string `query:"status" enum:"pending,approved,rejected,cancelled,expired"`
	Type     string `query:"type"`
	After    int64  `query:"after" doc:"Pagination cursor: ID of the last request on the previous page"`
	Limit    int32  `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type RequestDraft struct {
	Type       string          `json:"type" minLength:"1" doc:"Request type from the registry, such as iam.access"`
	ObjectType string          `json:"object_type" minLength:"1" doc:"node or a resource type"`
	ObjectID   string          `json:"object_id" minLength:"1" doc:"Node ID or a resource reference the product resolves, such as acme/billing/refunds"`
	Details    json.RawMessage `json:"details,omitempty" doc:"Content of the request as a JSON object; for iam.access: role_type, role_id and days (1 to 90, default 30)"`
	Reason     string          `json:"reason,omitempty" maxLength:"2000"`
}

type RequestInput struct {
	Body RequestDraft
}

type Resolution struct {
	Comment string          `json:"comment,omitempty" maxLength:"2000"`
	Details json.RawMessage `json:"details,omitempty" doc:"Approver's choices as a JSON object, merged over the request's details; for iam.access only a smaller days"`
}

type ResolveInput struct {
	RequestPath
	Body *Resolution
}
