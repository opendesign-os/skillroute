package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/locale"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

const root int64 = 1

type change struct {
	Before any `json:"before,omitempty"`
	After  any `json:"after,omitempty"`
}

func invalid(location string, value any, format string, args ...any) error {
	failure := problem.New(http.StatusUnprocessableEntity, locale.New("Request validation failed"))
	failure.Errors = []problem.ErrorDetail{problem.Field(locale.Errorf(format, args...), location, value)}
	return failure
}

func absent(err, fallback error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fallback
	}
	return err
}

func reference(kind string, id int64) domain.Reference {
	return domain.Reference{Type: kind, ID: strconv.FormatInt(id, 10)}
}

func text(value zeronull.Text) *string {
	if value == "" {
		return nil
	}
	copied := string(value)
	return &copied
}

func moment(value zeronull.Timestamptz) *time.Time {
	instant := time.Time(value)
	if instant.IsZero() {
		return nil
	}
	return &instant
}

func same(first, second json.RawMessage) bool {
	var left, right any
	return json.Unmarshal(first, &left) == nil && json.Unmarshal(second, &right) == nil && reflect.DeepEqual(left, right)
}

func (s *Services) Forbidden(ctx context.Context, caller domain.Caller, permission string, target domain.Target, err error) error {
	return s.Challenge(ctx, caller, permission, target, err, s.metadata)
}

func (s *Services) Challenge(ctx context.Context, caller domain.Caller, permission string, target domain.Target, err error, metadata string) error {
	scopes := s.Insufficient(ctx, caller, permission, target)
	if len(scopes) == 0 {
		return err
	}
	headers := http.Header{}
	headers.Set("WWW-Authenticate", fmt.Sprintf("Bearer error=%q, scope=%q, resource_metadata=%q", "insufficient_scope", strings.Join(scopes, " "), metadata))
	return huma.ErrorWithHeaders(problem.Forbidden("Token scope does not include %s", permission), headers)
}

func (s *Services) System(ctx context.Context) (int64, error) {
	if id := s.system.Load(); id != 0 {
		return id, nil
	}
	row, err := s.store.Queries().GetInstallation(ctx)
	if err != nil {
		return 0, err
	}
	s.system.Store(int64(row.TenantID))
	return int64(row.TenantID), nil
}

func (s *Services) tenant(path string) int64 {
	id, _ := strconv.ParseInt(domain.Last(domain.Head(path, 2)), 10, 64)
	return id
}

func (s *Services) target(row schemas.Member) domain.Target {
	return domain.Target{Path: s.Path(row.NodeID), Member: row.ID, Chain: row.Path}
}

func (s *Services) visible(ctx context.Context, caller domain.Caller, target domain.Target, permissions ...string) (bool, error) {
	for _, permission := range permissions {
		if allowed, err := s.Can(ctx, caller, permission, target); err != nil || allowed {
			return allowed, err
		}
	}
	return false, nil
}

func (s *Services) require(ctx context.Context, caller domain.Caller, permission string, target domain.Target, record Record) error {
	allowed, err := s.Can(ctx, caller, permission, target)
	if err != nil || allowed {
		return err
	}
	if record.Action != "" {
		s.Deny(ctx, caller, record.Action, record.Node, record.Object)
	}
	return s.Forbidden(ctx, caller, permission, target, problem.Forbidden("Permission %s is required", permission))
}

func (s *Services) authorize(ctx context.Context, caller domain.Caller, permission string, target domain.Target, record Record) error {
	if err := s.require(ctx, caller, permission, target, record); err != nil {
		return err
	}
	return s.guard(ctx, caller, target.Path, record)
}

func (s *Services) guard(ctx context.Context, caller domain.Caller, path string, record Record) error {
	system, err := s.System(ctx)
	if err != nil || system == 0 || !domain.Below(path, s.Path(system)) {
		return err
	}
	return s.require(ctx, caller, domain.PlatformWrite, s.Node(root), record)
}

func (s *Services) human(caller domain.Caller) error {
	switch {
	case caller.Member == nil || caller.Key != nil:
		return problem.Forbidden("Only a signed-in member can do this")
	case caller.Impersonated():
		return problem.Forbidden("Not allowed while impersonating")
	}
	return nil
}
