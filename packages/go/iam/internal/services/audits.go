package services

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json/v2"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
)

var (
	always     = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	activities = map[string]int{"create": 1, "read": 2, "update": 3, "delete": 4}
	names      = map[int]string{1: "Create", 2: "Read", 3: "Update", 4: "Delete", 99: "Other"}
	columns    = []string{"id", "created_at", "node_id", "member_id", "member_name", "principal_type", "principal_id", "principal_name", "client", "address", "action", "object_type", "object_id", "outcome", "details"}
)

type scope struct {
	everything bool
	nodes      []string
	self       string
}

func (s *Services) audit(row schemas.ListAuditsRow) models.Audit {
	audit := row.Audit
	return models.Audit{ID: audit.ID, CreatedAt: audit.CreatedAt, NodeID: audit.NodeID, MemberID: text(audit.MemberID), MemberName: text(zeronull.Text(row.MemberName)), PrincipalType: audit.PrincipalType, PrincipalID: text(audit.PrincipalID), PrincipalName: text(zeronull.Text(row.PrincipalName)), Client: text(audit.Client), Address: text(audit.Address), Action: audit.Action, ObjectType: text(audit.ObjectType), ObjectID: text(audit.ObjectID), Outcome: audit.Outcome, Details: audit.Details}
}

func window(filter models.AuditFilter) (time.Time, time.Time) {
	until := filter.Until
	if until.IsZero() {
		until = time.Now().Add(time.Minute)
	}
	if filter.Since.IsZero() {
		return always, until
	}
	return filter.Since, until
}

func (s *Services) auditor(ctx context.Context, caller domain.Caller) (scope, error) {
	decision, err := s.Decide(ctx, caller, domain.AuditsRead)
	return scope{everything: decision.Platform || decision.Allow.All, nodes: decision.Allow.Nodes, self: decision.Allow.Self}, err
}

func (s *Services) audits(ctx context.Context, visible scope, filter models.AuditFilter, order string, after int64, limit int32) ([]schemas.ListAuditsRow, error) {
	since, until := window(filter)
	return s.store.Queries().ListAudits(ctx, schemas.ListAuditsParams{
		Everything:    visible.everything,
		Nodes:         visible.nodes,
		Self:          visible.self,
		MemberID:      filter.MemberID,
		AccountID:     filter.AccountID,
		PrincipalType: filter.PrincipalType,
		PrincipalID:   filter.PrincipalID,
		Client:        filter.Client,
		Action:        filter.Action,
		ObjectType:    filter.ObjectType,
		ObjectID:      filter.ObjectID,
		Outcome:       filter.Outcome,
		Since:         since,
		Until:         until,
		After:         after,
		Ascending:     order == "asc",
		Count:         limit,
	})
}

func (s *Services) page(rows []schemas.ListAuditsRow, limit int32) models.Audits {
	result := models.Audits{Audits: s.listing(rows)}
	if len(rows) == int(limit) {
		result.Next = rows[len(rows)-1].Audit.ID
	}
	return result
}

func (s *Services) listing(rows []schemas.ListAuditsRow) []models.Audit {
	var audits []models.Audit
	for _, row := range rows {
		audits = append(audits, s.audit(row))
	}
	return audits
}

func (s *Services) ListAudits(ctx context.Context, caller domain.Caller, query models.AuditQuery) (models.Audits, error) {
	visible, err := s.auditor(ctx, caller)
	if err != nil {
		return models.Audits{}, err
	}
	rows, err := s.audits(ctx, visible, query.AuditFilter, query.Order, query.After, query.Limit)
	if err != nil {
		return models.Audits{}, err
	}
	return s.page(rows, query.Limit), nil
}

func (s *Services) History(ctx context.Context, object domain.Reference, query models.HistoryQuery) (models.Audits, error) {
	rows, err := s.audits(ctx, scope{everything: true}, models.AuditFilter{ObjectType: object.Type, ObjectID: object.ID}, "desc", query.After, query.Limit)
	if err != nil {
		return models.Audits{}, err
	}
	return s.page(rows, query.Limit), nil
}

func (s *Services) FacetAudits(ctx context.Context, caller domain.Caller, query models.FacetQuery) (models.AuditFacets, error) {
	visible, err := s.auditor(ctx, caller)
	if err != nil {
		return models.AuditFacets{}, err
	}
	since, until := window(query.AuditFilter)
	filter := query.AuditFilter
	rows, err := s.store.Queries().FacetAudits(ctx, schemas.FacetAuditsParams{
		Everything:    visible.everything,
		Nodes:         visible.nodes,
		Self:          visible.self,
		MemberID:      filter.MemberID,
		AccountID:     filter.AccountID,
		PrincipalType: filter.PrincipalType,
		PrincipalID:   filter.PrincipalID,
		Client:        filter.Client,
		Action:        filter.Action,
		ObjectType:    filter.ObjectType,
		ObjectID:      filter.ObjectID,
		Outcome:       filter.Outcome,
		Since:         since,
		Until:         until,
		Bucket:        query.Bucket,
	})
	if err != nil {
		return models.AuditFacets{}, err
	}
	var result models.AuditFacets
	for _, row := range rows {
		if row.Field != "time" {
			result.Facets = append(result.Facets, models.Facet{Field: row.Field, Value: row.Value, Label: text(zeronull.Text(row.Label)), Count: row.Total})
			continue
		}
		start, err := time.Parse(time.RFC3339, row.Value)
		if err != nil {
			return models.AuditFacets{}, err
		}
		result.Histogram = append(result.Histogram, models.Bucket{CreatedAt: start, Count: row.Total})
	}
	return result, nil
}

func (s *Services) ExportAudits(ctx context.Context, caller domain.Caller, query models.ExportQuery) (models.Export, error) {
	visible, err := s.auditor(ctx, caller)
	if err != nil {
		return models.Export{}, err
	}
	rows, err := s.audits(ctx, visible, query.AuditFilter, query.Order, query.After, query.Limit)
	if err != nil {
		return models.Export{}, err
	}
	export := models.Export{ContentType: "application/json", ContentDisposition: `attachment; filename="audits.` + query.Format + `"`}
	switch query.Format {
	case "csv":
		export.ContentType = "text/csv; charset=utf-8"
		export.Body, err = table(rows)
	case "ocsf":
		export.ContentDisposition = `attachment; filename="audits.ocsf.json"`
		export.Body, err = json.Marshal(activity(rows))
	default:
		export.Body, err = json.Marshal(s.listing(rows))
	}
	if err != nil || caller.Key != nil {
		return export, err
	}
	node := root
	if caller.Tenant != 0 {
		node = caller.Tenant
	}
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		return Write(ctx, queries, caller, Record{Action: "iam.audits.export", Node: node, Details: map[string]any{"filter": query, "count": len(rows)}})
	})
	return export, err
}

func table(rows []schemas.ListAuditsRow) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write(columns); err != nil {
		return nil, err
	}
	for _, item := range rows {
		row := item.Audit
		record := []string{strconv.FormatInt(row.ID, 10), row.CreatedAt.UTC().Format(time.RFC3339Nano), strconv.FormatInt(row.NodeID, 10), string(row.MemberID), item.MemberName, row.PrincipalType, string(row.PrincipalID), item.PrincipalName, string(row.Client), string(row.Address), row.Action, string(row.ObjectType), string(row.ObjectID), row.Outcome, string(row.Details)}
		if err := writer.Write(record); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	return buffer.Bytes(), writer.Error()
}

func activity(rows []schemas.ListAuditsRow) []map[string]any {
	events := make([]map[string]any, 0, len(rows))
	for _, item := range rows {
		row := item.Audit
		verb := row.Action[strings.LastIndexByte(row.Action, '.')+1:]
		id, ok := activities[verb]
		if !ok {
			id = 99
		}
		status := 1
		if row.Outcome == Denied {
			status = 2
		}
		user := map[string]any{}
		if row.MemberID != "" {
			user["uid"] = string(row.MemberID)
		}
		if item.MemberName != "" {
			user["name"] = item.MemberName
		}
		unmapped := map[string]any{"details": row.Details}
		switch {
		case row.PrincipalType == domain.TypeKey:
			user["credential_uid"] = string(row.PrincipalID)
		case row.PrincipalType == domain.TypeMember && row.PrincipalID != row.MemberID:
			unmapped["actor"] = map[string]string{"type": row.PrincipalType, "uid": string(row.PrincipalID), "name": item.PrincipalName}
		}
		actor := map[string]any{"user": user}
		if row.Client != "" {
			actor["app_uid"] = string(row.Client)
		}
		event := map[string]any{
			"class_uid":     6003,
			"class_name":    "API Activity",
			"category_uid":  6,
			"category_name": "Application Activity",
			"activity_id":   id,
			"activity_name": names[id],
			"type_uid":      600300 + id,
			"severity_id":   1,
			"status_id":     status,
			"time":          row.CreatedAt.UnixMilli(),
			"metadata":      map[string]any{"uid": strconv.FormatInt(row.ID, 10), "tenant_uid": strconv.FormatInt(row.NodeID, 10), "version": "1.3.0", "product": map[string]string{"name": "iam", "vendor_name": "opendesign-os"}},
			"api":           map[string]any{"operation": row.Action},
			"actor":         actor,
			"src_endpoint":  map[string]any{"ip": string(row.Address)},
			"unmapped":      unmapped,
		}
		if row.ObjectType != "" {
			event["resources"] = []map[string]string{{"type": string(row.ObjectType), "uid": string(row.ObjectID)}}
		}
		events = append(events, event)
	}
	return events
}
