package models

import (
	"time"
)

type ImpersonationPath struct {
	Impersonation string `path:"impersonation" format:"uuid" doc:"Impersonation ID"`
}

type Impersonation struct {
	ID        string    `json:"id"`
	MemberID  string    `json:"member_id" doc:"Impersonated member"`
	ActorID   string    `json:"actor_id" doc:"System admin's member in the system tenant"`
	Actor     *Account  `json:"actor,omitempty" doc:"System admin's account"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at" doc:"The grant must be used before this time"`
	EndsAt    time.Time `json:"ends_at" doc:"The impersonation ends at this time at the latest"`
	URL       string    `json:"url,omitempty" format:"uri" doc:"Login service address to send the browser to; returned only on creation"`
}

type ImpersonationDraft struct {
	MemberID string `json:"member_id" format:"uuid" doc:"Active member of any tenant without platform bindings"`
}

type ImpersonationInput struct {
	Body ImpersonationDraft
}
