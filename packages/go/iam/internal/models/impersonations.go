package models

import (
	"time"
)

type ImpersonationPath struct {
	Impersonation string `path:"impersonation" format:"uuid" doc:"Impersonation ID"`
}

type Impersonation struct {
	ID        string    `json:"id" doc:"Impersonation ID"`
	MemberID  string    `json:"member_id" doc:"Member ID of the impersonated member"`
	ActorID   string    `json:"actor_id" doc:"Member ID of the system admin in the system tenant"`
	Actor     *Account  `json:"actor,omitempty" doc:"System admin's account; included only in the caller details of /me"`
	CreatedAt time.Time `json:"created_at" doc:"When the impersonation was started"`
	ExpiresAt time.Time `json:"expires_at" doc:"The single-use grant must be redeemed before this time, one minute after creation"`
	EndsAt    time.Time `json:"ends_at" doc:"The impersonation ends at this time at the latest, one hour after creation"`
	URL       string    `json:"url,omitempty" format:"uri" doc:"Login service address to send the browser to; returned only on creation"`
}

type ImpersonationDraft struct {
	MemberID string `json:"member_id" format:"uuid" doc:"Member to impersonate: an active member of any tenant who has signed in, is not the caller and has no platform bindings"`
}

type ImpersonationInput struct {
	Body ImpersonationDraft
}
