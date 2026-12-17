package services

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/jackc/pgx/v5"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/locale"
)

type signing struct {
	mutex  sync.Mutex
	keys   map[string]*jose.JSONWebKey
	loaded time.Time
}

type claims struct {
	Username string   `json:"preferred_username"`
	Tenant   string   `json:"tenant"`
	Scope    string   `json:"scope"`
	Client   string   `json:"client_id"`
	Groups   []string `json:"groups"`
	Act      *struct {
		Subject string `json:"sub"`
	} `json:"act"`
}

func (s *Services) Authenticate(ctx context.Context, raw, address string) (domain.Caller, error) {
	var caller domain.Caller
	var err error
	if _, ok := domain.KeyPrefix(raw); ok || strings.HasPrefix(raw, "ak_") {
		caller, err = s.unlock(ctx, raw)
	} else {
		caller, err = s.verify(ctx, raw)
	}
	caller.Address = address
	return caller, err
}

func (s *Services) unlock(ctx context.Context, raw string) (domain.Caller, error) {
	if _, ok := domain.KeyPrefix(raw); !ok {
		return domain.Caller{}, locale.Errorf("malformed API key")
	}
	found, err := remember(s, "key:"+string(domain.Hash(raw)), time.Minute, func() (schemas.FindKeyRow, time.Time, error) {
		row, err := s.store.Queries().FindKey(ctx, domain.Hash(raw))
		return row, row.ExpiresAt, err
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.Caller{}, locale.Errorf("unknown API key")
	case err != nil:
		return domain.Caller{}, err
	case !time.Time(found.RevokedAt).IsZero() || !found.ExpiresAt.After(time.Now()) || !found.Valid:
		return domain.Caller{}, locale.Errorf("API key is revoked or expired")
	}
	key := credential(found.ID, found.NodeID, string(found.MemberID), found.Path, found.Name, found.Suffix, found.CreatedAt, found.ExpiresAt)
	s.touch(ctx, key.ID)
	caller := domain.Caller{Key: &key}
	if key.MemberID == "" {
		if key.NodeID != 1 {
			caller.Tenant = key.NodeID
			if node, ok := s.Tree().Node(key.NodeID); !ok || node.Status != domain.Active {
				return domain.Caller{}, locale.Errorf("tenant of the API key is archived")
			}
		}
		return caller, nil
	}
	member, err := s.lookup(ctx, "id:"+key.MemberID, func(queries *schemas.Queries) (schemas.Member, error) { return queries.GetMember(ctx, key.MemberID) })
	if err != nil {
		return domain.Caller{}, err
	}
	account, err := s.account(ctx, member.AccountID)
	if err != nil {
		return domain.Caller{}, err
	}
	caller.Account, caller.Username, caller.Tenant, caller.Member = member.AccountID, account.Username, member.TenantID, &member
	caller.Groups, err = s.groups(ctx, member, nil)
	return caller, err
}

func (s *Services) touch(ctx context.Context, id int64) {
	now := time.Now()
	if last, ok := s.touched.Load(id); ok && now.Sub(last.(time.Time)) < time.Minute {
		return
	}
	s.touched.Store(id, now)
	if err := s.store.Queries().TouchKey(context.WithoutCancel(ctx), id); err != nil {
		s.log.Warn("record API key use", "key", id, "error", err)
	}
}

func (s *Services) verify(ctx context.Context, raw string) (domain.Caller, error) {
	parsed, err := jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.ES256, jose.EdDSA, jose.RS256, jose.PS256, jose.ES384, jose.ES512})
	if err != nil || len(parsed.Headers) != 1 {
		return domain.Caller{}, locale.Errorf("malformed token")
	}
	key, err := s.signingKey(ctx, parsed.Headers[0].KeyID)
	if err != nil {
		return domain.Caller{}, err
	}
	var standard jwt.Claims
	var custom claims
	if err := parsed.Claims(key, &standard, &custom); err != nil {
		return domain.Caller{}, locale.Errorf("token signature is invalid")
	}
	if err := standard.ValidateWithLeeway(jwt.Expected{Issuer: s.issuer, Time: time.Now()}, 30*time.Second); err != nil {
		return domain.Caller{}, locale.Errorf("token is expired or not issued by %s", s.issuer)
	}
	audience := []string(standard.Audience)
	if !slices.Contains(audience, s.audience) && !slices.ContainsFunc(s.resources, func(resource string) bool { return oauthex.MatchesResource(audience, resource) }) {
		return domain.Caller{}, locale.Errorf("token audience %q names neither %q nor a resource URL of this service", audience, s.audience)
	}
	tenant, err := strconv.ParseInt(custom.Tenant, 10, 64)
	if err != nil || standard.Subject == "" {
		return domain.Caller{}, locale.Errorf("token has no tenant")
	}
	if node, ok := s.Tree().Node(tenant); !ok || node.Status != domain.Active || node.Parent() != domain.Root {
		return domain.Caller{}, locale.Errorf("tenant of the token is not active")
	}
	member, err := s.lookup(ctx, "account:"+custom.Tenant+":"+standard.Subject, func(queries *schemas.Queries) (schemas.Member, error) {
		return queries.FindMember(ctx, schemas.FindMemberParams{TenantID: tenant, AccountID: standard.Subject})
	})
	if err != nil {
		return domain.Caller{}, err
	}
	caller := domain.Caller{Account: standard.Subject, Username: custom.Username, Tenant: tenant, Member: &member, Client: custom.Client, Scopes: strings.Fields(custom.Scope), Token: true}
	if caller.Groups, err = s.groups(ctx, member, custom.Groups); err != nil {
		return domain.Caller{}, err
	}
	if custom.Act != nil && custom.Act.Subject != "" {
		actor, err := s.actor(ctx, custom.Act.Subject)
		if err != nil {
			return domain.Caller{}, err
		}
		caller.Actor = &actor
	}
	return caller, nil
}

func (s *Services) signingKey(ctx context.Context, id string) (*jose.JSONWebKey, error) {
	s.signing.mutex.Lock()
	defer s.signing.mutex.Unlock()
	if key, ok := s.signing.keys[id]; ok {
		return key, nil
	}
	if time.Since(s.signing.loaded) < 10*time.Second {
		return nil, locale.Errorf("token signing key %q is unknown", id)
	}
	rows, err := s.store.Queries().ListSigningKeys(ctx)
	if err != nil {
		return nil, err
	}
	keys := make(map[string]*jose.JSONWebKey, len(rows))
	for _, row := range rows {
		var key jose.JSONWebKey
		if err := json.Unmarshal([]byte(row.PublicKey), &key); err != nil {
			s.log.Warn("skip unreadable signing key", "kid", row.ID, "error", err)
			continue
		}
		key.KeyID = row.ID
		keys[row.ID] = &key
	}
	s.signing.keys, s.signing.loaded = keys, time.Now()
	if key, ok := keys[id]; ok {
		return key, nil
	}
	return nil, locale.Errorf("token signing key %q is unknown", id)
}

func (s *Services) lookup(ctx context.Context, key string, find func(*schemas.Queries) (schemas.Member, error)) (domain.Member, error) {
	member, err := remember(s, "member:"+key, time.Minute, func() (domain.Member, time.Time, error) {
		row, err := find(s.store.Queries())
		return person(row), time.Time{}, err
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.Member{}, locale.Errorf("caller is not a member of the tenant")
	case err != nil:
		return domain.Member{}, err
	case member.Status != domain.Active:
		return domain.Member{}, locale.Errorf("membership is not active")
	}
	return member, nil
}

func (s *Services) groups(ctx context.Context, member domain.Member, claimed []string) ([]string, error) {
	stored, err := remember(s, "groups:"+member.ID, time.Minute, func() ([]string, time.Time, error) {
		rows, err := s.store.Queries().MemberGroups(ctx, member.ID)
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, strconv.FormatInt(row.ID, 10))
		}
		return ids, time.Time{}, err
	})
	if err != nil || len(claimed) == 0 {
		return stored, err
	}
	rows, err := s.store.Queries().FindGroups(ctx, schemas.FindGroupsParams{NodeID: member.TenantID, Slugs: claimed})
	if err != nil {
		return nil, err
	}
	ids := slices.Clone(stored)
	for _, row := range rows {
		if id := strconv.FormatInt(row.ID, 10); !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (s *Services) actor(ctx context.Context, account string) (domain.Member, error) {
	system, err := s.System(ctx)
	if err != nil {
		return domain.Member{}, err
	}
	return s.lookup(ctx, "account:"+strconv.FormatInt(system, 10)+":"+account, func(queries *schemas.Queries) (schemas.Member, error) {
		return queries.FindMember(ctx, schemas.FindMemberParams{TenantID: system, AccountID: account})
	})
}

type account struct {
	ID       string
	Email    string
	Name     string
	Username string
}

func (s *Services) account(ctx context.Context, id string) (account, error) {
	return remember(s, "account:"+id, 5*time.Minute, func() (account, time.Time, error) {
		row, err := s.store.Queries().GetAccount(ctx, id)
		return account{ID: row.ID, Email: row.Email, Name: row.Name, Username: row.Username}, time.Time{}, err
	})
}

func person(row schemas.Member) domain.Member {
	return domain.Member{ID: row.ID, TenantID: row.TenantID, NodeID: row.NodeID, AccountID: string(row.AccountID), Email: row.Email, Path: row.Path, Type: row.Type, Status: row.Status}
}

func credential(id, node int64, member, path, name, suffix string, created, expires time.Time) domain.Key {
	return domain.Key{ID: id, NodeID: node, MemberID: member, Path: path, Name: name, Suffix: suffix, CreatedAt: created, ExpiresAt: expires}
}

func Address(request *http.Request) string {
	if forwarded := request.Header.Get("X-Forwarded-For"); forwarded != "" {
		first, _, _ := strings.Cut(forwarded, ",")
		return strings.TrimSpace(first)
	}
	host, _, err := net.SplitHostPort(request.RemoteAddr)
	if err != nil {
		return request.RemoteAddr
	}
	return host
}
