package services

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/repositories"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
)

const Lock int64 = 0x736b696c6c

const (
	Success = "success"
	Denied  = "denied"
)

type Record struct {
	Action  string
	Node    int64
	Object  domain.Reference
	Outcome string
	Details any
	Event   bool
}

func Order(ctx context.Context, queries *schemas.Queries) error {
	return queries.Lock(ctx, Lock)
}

func Write(ctx context.Context, queries *schemas.Queries, caller domain.Caller, records ...Record) error {
	if err := Order(ctx, queries); err != nil {
		return err
	}
	principal := caller.Principal()
	notify := false
	for _, record := range records {
		payload, err := json.Marshal(details(record.Details, caller))
		if err != nil {
			return err
		}
		outcome := record.Outcome
		if outcome == "" {
			outcome = Success
		}
		if _, err := queries.InsertAudit(ctx, schemas.InsertAuditParams{
			NodeID:        record.Node,
			MemberID:      zeronull.Text(caller.MemberID()),
			PrincipalType: principal.Type,
			PrincipalID:   zeronull.Text(principal.ID),
			Client:        zeronull.Text(caller.Client),
			Address:       zeronull.Text(caller.Address),
			Action:        record.Action,
			ObjectType:    zeronull.Text(record.Object.Type),
			ObjectID:      zeronull.Text(record.Object.ID),
			Outcome:       outcome,
			Details:       payload,
		}); err != nil {
			return err
		}
		if record.Event {
			notify = true
			if _, err := queries.InsertOutbox(ctx, schemas.InsertOutboxParams{Action: record.Action, NodeID: zeronull.Int8(record.Node), ObjectType: record.Object.Type, ObjectID: record.Object.ID, Details: payload}); err != nil {
				return err
			}
		}
	}
	if notify {
		return queries.Notify(ctx, schemas.NotifyParams{Channel: repositories.Channel})
	}
	return nil
}

func details(value any, caller domain.Caller) any {
	if caller.Actor == nil {
		if value == nil {
			return map[string]any{}
		}
		return value
	}
	return map[string]any{"act": map[string]string{"sub": caller.Actor.AccountID}, "change": value}
}

func (s *Services) Deny(ctx context.Context, caller domain.Caller, action string, node int64, object domain.Reference) {
	err := s.store.Transact(ctx, func(tx pgx.Tx) error {
		return Write(ctx, schemas.New(tx), caller, Record{Action: action, Node: node, Object: object, Outcome: Denied})
	})
	if err != nil {
		s.log.Error("record denied request", "action", action, "error", err)
	}
}
