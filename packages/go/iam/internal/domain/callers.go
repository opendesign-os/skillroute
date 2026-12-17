package domain

import (
	"context"
	"strconv"
	"time"
)

type Member struct {
	ID        string `json:"id"`
	TenantID  int64  `json:"tenant_id"`
	NodeID    int64  `json:"node_id"`
	AccountID string `json:"account_id,omitempty"`
	Email     string `json:"email"`
	Path      string `json:"path"`
	Type      string `json:"type"`
	Status    string `json:"status"`
}

type Key struct {
	ID        int64     `json:"id"`
	NodeID    int64     `json:"node_id"`
	MemberID  string    `json:"member_id,omitempty"`
	Path      string    `json:"path"`
	Name      string    `json:"name"`
	Suffix    string    `json:"suffix"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	UsedAt    time.Time `json:"used_at,omitzero"`
	RevokedAt time.Time `json:"revoked_at,omitzero"`
}

func (k Key) Level() string {
	switch {
	case k.MemberID != "":
		return UserKey
	case k.NodeID == 1:
		return SystemKey
	}
	return TenantKey
}

type Caller struct {
	Account  string
	Username string
	Tenant   int64
	Member   *Member
	Groups   []string
	Key      *Key
	Client   string
	Scopes   []string
	Token    bool
	Actor    *Member
	Address  string
}

func (c Caller) Principal() Reference {
	switch {
	case c.Key != nil:
		return Reference{Type: TypeKey, ID: strconv.FormatInt(c.Key.ID, 10)}
	case c.Actor != nil:
		return Reference{Type: TypeMember, ID: c.Actor.ID}
	case c.Member != nil:
		return Reference{Type: TypeMember, ID: c.Member.ID}
	}
	return Reference{Type: TypeSystem}
}

func (c Caller) MemberID() string {
	if c.Member == nil {
		return ""
	}
	return c.Member.ID
}

func (c Caller) Impersonated() bool {
	return c.Actor != nil
}

type callerKey struct{}

func NewContext(ctx context.Context, caller Caller) context.Context {
	return context.WithValue(ctx, callerKey{}, caller)
}

func FromContext(ctx context.Context) Caller {
	caller, _ := ctx.Value(callerKey{}).(Caller)
	return caller
}
