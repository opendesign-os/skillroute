package services

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

const (
	typeRequest = "request"
	pending     = "pending"
	week        = 7 * 24 * time.Hour
)

var outcomes = map[string]string{"approve": "approved", "reject": "rejected", "cancel": "cancelled"}

type access struct {
	RoleType string `json:"role_type"`
	RoleID   string `json:"role_id"`
	Days     int    `json:"days,omitempty"`
}

func (s *Services) request(row schemas.Request) models.Request {
	return models.Request{ID: row.ID, NodeID: row.NodeID, Type: row.Type, MemberID: row.MemberID, ObjectType: row.ObjectType, ObjectID: row.ObjectID, Details: row.Details, Reason: row.Reason, Status: row.Status, DecidedBy: text(row.DecidedBy), DecidedAt: moment(row.DecidedAt), Comment: text(row.Comment), CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt}
}

func parse(details json.RawMessage, location string) (access, error) {
	var parsed access
	decoder := json.NewDecoder(bytes.NewReader(details))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&parsed); err != nil || parsed.RoleType == "" || parsed.RoleID == "" {
		return access{}, invalid(location, string(details), "details of iam.access are role_type, role_id and days")
	}
	if parsed.Days == 0 {
		parsed.Days = 30
	}
	if parsed.Days < 1 || parsed.Days > 90 {
		return access{}, invalid(location+".days", parsed.Days, "days are 1 to 90")
	}
	return parsed, nil
}

func merge(base, overlay json.RawMessage) (json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(base, &fields); err != nil {
		return nil, err
	}
	var extra map[string]json.RawMessage
	if err := json.Unmarshal(overlay, &extra); err != nil || extra == nil {
		return nil, invalid("body.details", string(overlay), "details are a JSON object")
	}
	maps.Copy(fields, extra)
	return json.Marshal(fields)
}

func (s *Services) object(ctx context.Context, kind, id string) (domain.Node, string, error) {
	if kind != domain.TypeNode {
		return s.resolve(ctx, domain.Reference{Type: kind, ID: id}, "body.object_type")
	}
	number, err := strconv.ParseInt(id, 10, 64)
	node, ok := s.Tree().Node(number)
	if err != nil || !ok {
		return domain.Node{}, "", problem.NotFound("Node %s not found", id)
	}
	return node, FormatID(node.ID), nil
}

func (s *Services) subject(row schemas.Request) domain.Target {
	if row.ObjectType == domain.TypeNode {
		return s.Node(row.NodeID)
	}
	return domain.Target{Path: s.Path(row.NodeID), Type: row.ObjectType, ID: row.ObjectID}
}

func (s *Services) approvable(ctx context.Context, caller domain.Caller, row schemas.Request) (bool, error) {
	kind, ok := s.registry.Request(row.Type)
	if !ok {
		return false, nil
	}
	return s.Can(ctx, caller, kind.Permission, s.subject(row))
}

func (s *Services) entitle(ctx context.Context, row schemas.Request, details json.RawMessage) (grant, error) {
	parsed, err := parse(details, "body.details")
	if err != nil {
		return grant{}, err
	}
	requester, err := s.store.Queries().GetMember(ctx, row.MemberID)
	if err != nil {
		return grant{}, err
	}
	g := grant{path: s.Path(row.NodeID), row: schemas.Binding{
		NodeID:        row.NodeID,
		PrincipalType: domain.TypeMember,
		PrincipalID:   row.MemberID,
		RoleType:      parsed.RoleType,
		RoleID:        parsed.RoleID,
		ScopeType:     row.ObjectType,
		ScopeID:       row.ObjectID,
		Effect:        domain.Allow,
		ExpiresAt:     zeronull.Timestamptz(time.Now().AddDate(0, 0, parsed.Days)),
	}}
	return s.settle(ctx, g, s.Path(requester.TenantID), "body.details.")
}

func (s *Services) ListRequests(ctx context.Context, caller domain.Caller, query models.RequestQuery) (models.Requests, error) {
	branch := domain.Root
	if caller.Tenant != 0 {
		branch = s.Path(caller.Tenant)
	}
	var result models.Requests
	after := query.After
	for {
		rows, err := s.store.Queries().ListRequests(ctx, schemas.ListRequestsParams{Branch: branch, MemberID: query.MemberID, Status: query.Status, Type: query.Type, After: after, Count: query.Limit})
		if err != nil {
			return models.Requests{}, err
		}
		for _, row := range rows {
			after = row.ID
			allowed := row.MemberID == caller.MemberID()
			if !allowed {
				if allowed, err = s.approvable(ctx, caller, row); err != nil {
					return models.Requests{}, err
				}
			}
			if allowed {
				result.Requests = append(result.Requests, s.request(row))
				if len(result.Requests) == int(query.Limit) {
					result.Next = row.ID
					return result, nil
				}
			}
		}
		if len(rows) < int(query.Limit) {
			return result, nil
		}
	}
}

func (s *Services) CreateRequest(ctx context.Context, caller domain.Caller, input models.RequestInput) (models.Request, error) {
	draft := input.Body
	if caller.Member == nil {
		return models.Request{}, problem.Forbidden("Only members make requests")
	}
	kind, ok := s.registry.Request(draft.Type)
	if !ok {
		return models.Request{}, invalid("body.type", draft.Type, "unknown request type %s", draft.Type)
	}
	access := draft.Type == domain.Access
	if access && draft.ObjectType != domain.TypeNode && !s.registry.Resource(draft.ObjectType) || !access && draft.ObjectType != kind.Object {
		return models.Request{}, invalid("body.object_type", draft.ObjectType, "requests of type %s are not about %s", draft.Type, draft.ObjectType)
	}
	details := draft.Details
	if len(details) == 0 {
		details = json.RawMessage(`{}`)
	}
	if fields := map[string]json.RawMessage(nil); json.Unmarshal(details, &fields) != nil || fields == nil {
		return models.Request{}, invalid("body.details", string(details), "details are a JSON object")
	}
	node, id, err := s.object(ctx, draft.ObjectType, draft.ObjectID)
	if err != nil {
		return models.Request{}, err
	}
	if node.Personal() {
		return models.Request{}, problem.NotFound("Resource %s not found", draft.ObjectType+":"+draft.ObjectID)
	}
	tenant := caller.Member.TenantID
	inside := s.tenant(node.Path) == tenant
	if draft.ObjectType == domain.TypeNode && (!inside || caller.Member.Type == domain.Guest) {
		return models.Request{}, problem.NotFound("Node %s not found", draft.ObjectID)
	}
	row := schemas.CreateRequestParams{NodeID: node.ID, Type: draft.Type, MemberID: caller.Member.ID, ObjectType: draft.ObjectType, ObjectID: id, Details: details, Reason: draft.Reason, ExpiresAt: time.Now().Add(week)}
	if !inside {
		row.NodeID = tenant
	}
	if access {
		if !inside {
			return models.Request{}, problem.Conflict("Access to objects of other tenants is granted by their own admins")
		}
		parsed, err := parse(details, "body.details")
		if err != nil {
			return models.Request{}, err
		}
		if row.Details, err = json.Marshal(parsed); err != nil {
			return models.Request{}, err
		}
		if _, err := s.entitle(ctx, schemas.Request{NodeID: row.NodeID, MemberID: row.MemberID, ObjectType: row.ObjectType, ObjectID: row.ObjectID}, row.Details); err != nil {
			return models.Request{}, err
		}
	}
	var created schemas.Request
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if created, err = queries.CreateRequest(ctx, row); err != nil {
			return err
		}
		return Write(ctx, queries, caller, Record{Action: "iam.requests.create", Node: created.NodeID, Object: reference(typeRequest, created.ID), Details: change{After: s.request(created)}, Event: true})
	})
	if postgres.Duplicate(err) {
		return models.Request{}, problem.Conflict("A pending request of this type for this object already exists")
	}
	if err != nil {
		return models.Request{}, err
	}
	return s.request(created), nil
}

func (s *Services) open(ctx context.Context, caller domain.Caller, id int64) (schemas.Request, error) {
	missing := problem.NotFound("Request %d not found", id)
	row, err := s.store.Queries().GetRequest(ctx, id)
	if err != nil {
		return schemas.Request{}, absent(err, missing)
	}
	if row.MemberID != caller.MemberID() {
		approver, err := s.approvable(ctx, caller, row)
		if err != nil {
			return schemas.Request{}, err
		}
		if !approver {
			return schemas.Request{}, missing
		}
	}
	if row.Status != pending || !row.ExpiresAt.After(time.Now()) {
		return schemas.Request{}, problem.Conflict("Request %d is no longer pending", id)
	}
	return row, nil
}

func (s *Services) arbiter(ctx context.Context, caller domain.Caller, row schemas.Request) error {
	if err := s.human(caller); err != nil {
		return err
	}
	requester, err := s.store.Queries().GetMember(ctx, row.MemberID)
	if err != nil {
		return err
	}
	if string(requester.AccountID) == caller.Account {
		return problem.Forbidden("Requesters do not decide their own requests")
	}
	return nil
}

func (s *Services) decide(ctx context.Context, caller domain.Caller, row schemas.Request, verb string, details json.RawMessage, resolution *models.Resolution, work func(pgx.Tx, *schemas.Queries, schemas.Request) ([]Record, error)) (models.Request, error) {
	comment := ""
	if resolution != nil {
		comment = resolution.Comment
	}
	var decided schemas.Request
	err := s.transact(ctx, func(tx pgx.Tx, queries *schemas.Queries) error {
		var err error
		decided, err = queries.DecideRequest(ctx, schemas.DecideRequestParams{Status: outcomes[verb], Details: details, DecidedBy: zeronull.Text(caller.MemberID()), Comment: zeronull.Text(comment), ID: row.ID})
		if err != nil {
			return absent(err, problem.Conflict("Request %d is no longer pending", row.ID))
		}
		records := []Record{{Action: "iam.requests." + verb, Node: row.NodeID, Object: reference(typeRequest, row.ID), Details: change{Before: s.request(row), After: s.request(decided)}, Event: true}}
		if work != nil {
			more, err := work(tx, queries, decided)
			if err != nil {
				return err
			}
			records = append(records, more...)
		}
		return Write(ctx, queries, caller, records...)
	})
	if err != nil {
		return models.Request{}, err
	}
	s.changed(ctx)
	return s.request(decided), nil
}

func (s *Services) ApproveRequest(ctx context.Context, caller domain.Caller, input models.ResolveInput) (models.Request, error) {
	row, err := s.open(ctx, caller, input.Request)
	if err != nil {
		return models.Request{}, err
	}
	if err := s.arbiter(ctx, caller, row); err != nil {
		return models.Request{}, err
	}
	details := row.Details
	if input.Body != nil && len(input.Body.Details) > 0 {
		if details, err = merge(row.Details, input.Body.Details); err != nil {
			return models.Request{}, err
		}
	}
	record := Record{Action: "iam.requests.approve", Node: row.NodeID, Object: reference(typeRequest, row.ID)}
	if row.Type != domain.Access {
		kind, _ := s.registry.Request(row.Type)
		if err := s.require(ctx, caller, kind.Permission, s.subject(row), record); err != nil {
			return models.Request{}, err
		}
		if s.hooks.Approve == nil {
			return models.Request{}, problem.Conflict("No product handles requests of type %s", row.Type)
		}
		return s.decide(ctx, caller, row, "approve", details, input.Body, func(tx pgx.Tx, _ *schemas.Queries, decided schemas.Request) ([]Record, error) {
			return nil, s.hooks.Approve(ctx, tx, caller, s.request(decided))
		})
	}
	requested, err := parse(row.Details, "body.details")
	if err != nil {
		return models.Request{}, err
	}
	approved, err := parse(details, "body.details")
	if err != nil {
		return models.Request{}, err
	}
	if approved.RoleType != requested.RoleType || approved.RoleID != requested.RoleID || approved.Days > requested.Days {
		return models.Request{}, invalid("body.details", string(input.Body.Details), "approvers only shorten the days of an iam.access request")
	}
	if details, err = json.Marshal(approved); err != nil {
		return models.Request{}, err
	}
	g, err := s.entitle(ctx, row, details)
	if err != nil {
		return models.Request{}, err
	}
	if err := s.permit(ctx, caller, g, record); err != nil {
		return models.Request{}, err
	}
	return s.decide(ctx, caller, row, "approve", details, input.Body, func(_ pgx.Tx, queries *schemas.Queries, _ schemas.Request) ([]Record, error) {
		_, bound, err := s.put(ctx, queries, g)
		return []Record{bound}, err
	})
}

func (s *Services) RejectRequest(ctx context.Context, caller domain.Caller, input models.ResolveInput) (models.Request, error) {
	row, err := s.open(ctx, caller, input.Request)
	if err != nil {
		return models.Request{}, err
	}
	if err := s.arbiter(ctx, caller, row); err != nil {
		return models.Request{}, err
	}
	kind, _ := s.registry.Request(row.Type)
	if err := s.require(ctx, caller, kind.Permission, s.subject(row), Record{Action: "iam.requests.reject", Node: row.NodeID, Object: reference(typeRequest, row.ID)}); err != nil {
		return models.Request{}, err
	}
	return s.decide(ctx, caller, row, "reject", row.Details, input.Body, nil)
}

func (s *Services) CancelRequest(ctx context.Context, caller domain.Caller, input models.ResolveInput) (models.Request, error) {
	row, err := s.open(ctx, caller, input.Request)
	if err != nil {
		return models.Request{}, err
	}
	if row.MemberID != caller.MemberID() {
		return models.Request{}, problem.Forbidden("Only the requester cancels a request")
	}
	return s.decide(ctx, caller, row, "cancel", row.Details, input.Body, nil)
}
