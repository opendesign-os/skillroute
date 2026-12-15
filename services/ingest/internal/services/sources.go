package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Sources struct {
	*base
	ingest  *Ingest
	remotes map[string]domain.Remote
	secret  string
}

func sourceOf(s schemas.Source) models.Source {
	return models.Source{ID: s.ID, Kind: s.Kind, Location: located(s), Namespace: s.Namespace, Channel: s.Channel,
		Revision: string(s.Revision), Error: string(s.Error), SyncedAt: time.Time(s.SyncedAt)}
}

func located(s schemas.Source) domain.Location {
	location := domain.Location{}
	_ = json.Unmarshal(s.Location, &location)
	return location
}

var ErrBusy = conflict("来源正在同步，稍后在来源列表里查看结果")

func (s *Sources) Timeout() time.Duration {
	var longest time.Duration
	for _, remote := range s.remotes {
		longest = max(longest, remote.Timeout())
	}
	return longest + time.Minute
}

func (s *Sources) Bind(ctx context.Context, caller access.Caller, in models.BindInput) (models.Source, error) {
	b := in.Body
	remote, ok := s.remotes[b.Kind]
	if !ok {
		return models.Source{}, unprocessable("不支持 %s 来源", b.Kind)
	}
	location, err := remote.Locate(b.Location)
	if err != nil {
		return models.Source{}, Invalid(err)
	}
	if err := skill.CheckNamespace(b.Namespace); err != nil {
		return models.Source{}, Invalid(err)
	}
	if err := skill.CheckChannel(b.Channel); err != nil {
		return models.Source{}, Invalid(err)
	}
	if err := s.require(ctx, caller, b.Namespace, access.Write); err != nil {
		return models.Source{}, err
	}
	if err := remote.Allow(b.Namespace, location); err != nil {
		return models.Source{}, forbidden("%v", err)
	}
	encoded, err := json.Marshal(location)
	if err != nil {
		return models.Source{}, err
	}
	var bound schemas.Source
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		var err error
		bound, err = tx.InsertSource(ctx, schemas.InsertSourceParams{Kind: b.Kind, Location: encoded, Namespace: b.Namespace, Channel: b.Channel})
		if postgres.Duplicate(err) {
			return conflict("%s 来源 %s 已经绑定", b.Kind, encoded)
		}
		if err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "bind", Detail: sourceOf(bound)})
	})
	return sourceOf(bound), err
}

func (s *Sources) List(ctx context.Context, caller access.Caller, in models.SourceQuery) (models.Sources, error) {
	rows, err := s.store.Sources(ctx)
	if err != nil {
		return models.Sources{}, err
	}
	list := models.Sources{Sources: []models.Source{}}
	for _, row := range rows {
		if in.Namespace != "" && !skill.Covers(in.Namespace, row.Namespace) {
			continue
		}
		role, err := s.role(ctx, caller, row.Namespace)
		if err != nil {
			return models.Sources{}, err
		}
		if role >= access.Write {
			list.Sources = append(list.Sources, sourceOf(row))
		}
	}
	return list, nil
}

func (s *Sources) find(ctx context.Context, caller access.Caller, id int64) (schemas.Source, error) {
	found, err := s.store.Source(ctx, id)
	if postgres.Missing(err) {
		return found, missing("来源 %d 不存在", id)
	}
	if err != nil {
		return found, err
	}
	return found, s.require(ctx, caller, found.Namespace, access.Write)
}

func (s *Sources) Unbind(ctx context.Context, caller access.Caller, in models.SourcePath) error {
	found, err := s.find(ctx, caller, in.ID)
	if err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.DeleteSource(ctx, found.ID); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "unbind", Detail: sourceOf(found)})
	})
}

func (s *Sources) SyncNow(ctx context.Context, caller access.Caller, in models.SourcePath) (models.Results, error) {
	if _, err := s.find(ctx, caller, in.ID); err != nil {
		return models.Results{}, err
	}
	var started schemas.Source
	err := s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.RequestSync(ctx, []int64{in.ID}); err != nil {
			return err
		}
		var err error
		started, err = tx.StartSync(ctx, in.ID, s.Timeout().Seconds())
		if postgres.Missing(err) {
			return ErrBusy
		}
		return err
	})
	if err != nil {
		return models.Results{}, err
	}
	return s.run(ctx, started)
}

func (s *Sources) Sync(ctx context.Context, in domain.Sync) error {
	started, err := s.store.StartSync(ctx, in.Source, s.Timeout().Seconds())
	if postgres.Missing(err) {
		return s.blocked(ctx, in.Source)
	}
	if err != nil {
		return err
	}
	_, err = s.run(ctx, started)
	return err
}

func (s *Sources) run(ctx context.Context, started schemas.Source) (models.Results, error) {
	results, revision, problem := s.fetch(ctx, started)
	started.Revision, started.Error = zeronull.Text(revision), zeronull.Text(failures(results))
	if problem != nil {
		started.Error = zeronull.Text(problem.Error())
	}
	finished := schemas.FinishSyncParams{ID: started.ID, Revision: started.Revision, Error: started.Error, StartedAt: started.StartedAt}
	return models.Results{Results: append([]models.Result{}, results...)}, errors.Join(problem, s.store.FinishSync(ctx, finished))
}

func (s *Sources) blocked(ctx context.Context, id int64) error {
	current, err := s.store.Source(ctx, id)
	switch {
	case postgres.Missing(err):
		return nil
	case err != nil:
		return err
	case pending(current):
		return ErrBusy
	}
	return nil
}

func pending(s schemas.Source) bool {
	return time.Time(s.SyncedAt).Before(time.Time(s.RequestedAt))
}

func (s *Sources) fetch(ctx context.Context, found schemas.Source) ([]models.Result, string, error) {
	revision := string(found.Revision)
	remote, ok := s.remotes[found.Kind]
	if !ok {
		return nil, revision, unprocessable("不支持 %s 来源", found.Kind)
	}
	location := located(found)
	if err := remote.Allow(found.Namespace, location); err != nil {
		return nil, revision, forbidden("%v", err)
	}
	snapshot, err := remote.Read(ctx, domain.Request{Location: location})
	if err != nil {
		return nil, revision, unavailable("%v", err)
	}
	results := s.ingest.Receive(ctx, Delivery{Actor: fmt.Sprintf("source:%d", found.ID), Namespace: found.Namespace, Channel: found.Channel, Source: found.ID, Snapshot: snapshot})
	return results, snapshot.Origin.Revision, nil
}

func failures(results []models.Result) string {
	if len(results) == 0 {
		return "目录下没有 SKILL.md"
	}
	var lines []string
	for _, result := range results {
		if result.Error != "" {
			lines = append(lines, result.URI+"："+result.Error)
		}
	}
	return strings.Join(lines, "\n")
}

func (s *Sources) Push(ctx context.Context, in models.PushInput) (models.Push, error) {
	pushed := models.Push{Sources: []int64{}}
	switch err := clients.Verify(s.secret, in.Signature, in.Token, in.RawBody); {
	case errors.Is(err, clients.ErrSecret):
		return pushed, disabled("%v", err)
	case err != nil:
		return pushed, Unauthorized("%v", err)
	}
	push, ok, err := clients.ParsePush(in.RawBody)
	if err != nil {
		return pushed, unprocessable("%v", err)
	}
	if !ok {
		return pushed, nil
	}
	rows, err := s.store.Sources(ctx)
	if err != nil {
		return pushed, err
	}
	for _, row := range rows {
		if row.Kind == "git" && push.Matches(located(row)) {
			pushed.Sources = append(pushed.Sources, row.ID)
		}
	}
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.RequestSync(ctx, pushed.Sources); err != nil {
			return err
		}
		for _, id := range pushed.Sources {
			if err := tx.Enqueue(ctx, domain.Sync{Source: id}); err != nil {
				return err
			}
		}
		return nil
	})
	return pushed, err
}
