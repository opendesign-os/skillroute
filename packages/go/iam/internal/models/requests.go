package models

import (
	"encoding/json"
	"time"
)

type RequestPath struct {
	Request int64 `path:"request" doc:"Request ID"`
}

type Request struct {
	ID         int64           `json:"id" doc:"Request ID"`
	NodeID     int64           `json:"node_id" doc:"Node the decision applies to: the node of the object, or the requester's tenant for an object of another tenant"`
	Type       string          `json:"type" doc:"Request type from the registry, such as iam.access"`
	MemberID   string          `json:"member_id" doc:"Member ID of the requester"`
	ObjectType string          `json:"object_type" doc:"node or a product resource type"`
	ObjectID   string          `json:"object_id" doc:"Node ID or the product's resource ID"`
	Details    json.RawMessage `json:"details" doc:"Content of the request; after approval, merged with the approver's choices"`
	Reason     string          `json:"reason" doc:"Requester's explanation; empty when none was given"`
	Status     string          `json:"status" enum:"pending,approved,rejected,cancelled,expired" doc:"pending until decided; approved, rejected or cancelled by a decision; expired when nobody decided before expires_at"`
	DecidedBy  *string         `json:"decided_by" doc:"Member ID of the member who approved, rejected or cancelled the request; null while pending and for expired requests"`
	DecidedAt  *time.Time      `json:"decided_at" doc:"When the request was decided or expired; null while pending"`
	Comment    *string         `json:"comment" doc:"Comment given with the decision; null when none was given"`
	CreatedAt  time.Time       `json:"created_at" doc:"When the request was made"`
	ExpiresAt  time.Time       `json:"expires_at" doc:"A pending request expires at this time"`
}

type Requests struct {
	Requests []Request `json:"requests" doc:"Requests of this page, newest first"`
	Next     int64     `json:"next,omitzero" doc:"Cursor to pass as after for the next page; present whenever this page is full, so the next page may be empty"`
}

type RequestQuery struct {
	MemberID string `query:"member_id" doc:"Only the requests of this member"`
	Status   string `query:"status" enum:"pending,approved,rejected,cancelled,expired" doc:"Only requests with this status"`
	Type     string `query:"type" doc:"Only requests of this type, such as iam.access"`
	After    int64  `query:"after" doc:"Pagination cursor: ID of the last request on the previous page"`
	Limit    int32  `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum number of requests to return"`
}

type RequestDraft struct {
	Type       string          `json:"type" minLength:"1" doc:"Request type from the registry, such as iam.access"`
	ObjectType string          `json:"object_type" minLength:"1" doc:"node or a resource type: iam.access takes a node or any resource type, other request types the object type the registry declares for them"`
	ObjectID   string          `json:"object_id" minLength:"1" doc:"Node ID or a resource reference the product resolves, such as acme/billing/refunds"`
	Details    json.RawMessage `json:"details,omitempty" doc:"Content of the request as a JSON object; for iam.access: role_type, role_id and days (1 to 90, default 30)"`
	Reason     string          `json:"reason,omitempty" maxLength:"2000" doc:"Why the requester needs it, for the approvers"`
}

type RequestInput struct {
	Body RequestDraft
}

type Resolution struct {
	Comment string          `json:"comment,omitempty" maxLength:"2000" doc:"Comment stored with the decision"`
	Details json.RawMessage `json:"details,omitempty" doc:"Approver's choices as a JSON object, merged over the request's details; for iam.access only a smaller days. Ignored when rejecting or cancelling"`
}

type ResolveInput struct {
	RequestPath
	Body *Resolution
}
