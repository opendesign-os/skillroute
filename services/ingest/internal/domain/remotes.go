package domain

import (
	"context"
	"net/http"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/locale"
)

type Source interface {
	Kind() string
	Read(ctx context.Context, request Request) (Snapshot, error)
}

type Remote interface {
	Source
	Locate(location Location) (Location, error)
	Allow(namespace string, location Location) error
	Revision(ctx context.Context, location Location) (string, error)
	Timeout() time.Duration
}

var (
	ErrSecret    = locale.Errorf("No webhook secret is configured")
	ErrSignature = locale.Errorf("Webhook signature does not match")
	ErrUnsigned  = locale.Errorf("Webhook signature is missing")
)

type Webhook struct {
	Header http.Header
	Body   []byte
}

type Change interface {
	Matches(location Location) bool
}

type Hook interface {
	Verify(request Webhook) (Change, error)
}
