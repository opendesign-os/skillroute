package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/interfaces"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/messaging"
	"github.com/opendesign-os/skillroute/apps/ingest/src/integrations"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

type Sources struct {
	*base
	ingest  *Ingest
	remotes map[string]interfaces.Remote
	secret  string
}

func sourceOf(s models.Source) schemas.Source {
	return schemas.Source{ID: s.ID, Kind: s.Kind, Location: located(s), Namespace: s.Namespace, Channel: s.Channel,
		Revision: string(s.Revision), Error: string(s.Error), SyncedAt: time.Time(s.SyncedAt)}
}

func located(s models.Source) value_objects.Location {
	location := value_objects.Location{}
	_ = json.Unmarshal(s.Location, &location)
	return location
}

func (s *Sources) Timeout() time.Duration {
	var longest time.Duration
	for _, remote := range s.remotes {
		longest = max(longest, remote.Timeout())
	}
	return longest
}

func (s *Sources) Bind(ctx context.Context, caller entities.Caller, b schemas.Binding) (schemas.Source, error) {
	remote, ok := s.remotes[b.Kind]
	if !ok {
		return schemas.Source{}, unprocessable("不支持 %s 来源", b.Kind)
	}
	location, err := remote.Locate(b.Location)
	if err != nil {
		return schemas.Source{}, Invalid(err)
	}
	if err := value_objects.CheckNamespace(b.Namespace); err != nil {
		return schemas.Source{}, Invalid(err)
	}
	if err := value_objects.CheckChannel(b.Channel); err != nil {
		return schemas.Source{}, Invalid(err)
	}
	if err := s.require(ctx, caller, b.Namespace, value_objects.Write); err != nil {
		return schemas.Source{}, err
	}
	if err := remote.Allow(b.Namespace, location); err != nil {
		return schemas.Source{}, forbidden("%v", err)
	}
	encoded, err := json.Marshal(location)
	if err != nil {
		return schemas.Source{}, err
	}
	var bound models.Source
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		var err error
		bound, err = tx.InsertSource(ctx, models.Source{Kind: b.Kind, Location: encoded, Namespace: b.Namespace, Channel: b.Channel})
		if database.Duplicate(err) {
			return conflict("%s 来源 %s 已经绑定", b.Kind, encoded)
		}
		if err != nil {
			return err
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "bind", Detail: sourceOf(bound)})
	})
	return sourceOf(bound), err
}

func (s *Sources) List(ctx context.Context, caller entities.Caller, namespace string) (schemas.Sources, error) {
	rows, err := s.store.Sources(ctx)
	if err != nil {
		return schemas.Sources{}, err
	}
	list := schemas.Sources{Sources: []schemas.Source{}}
	for _, row := range rows {
		if namespace != "" && !value_objects.Covers(namespace, row.Namespace) {
			continue
		}
		role, err := s.role(ctx, caller, row.Namespace)
		if err != nil {
			return schemas.Sources{}, err
		}
		if role >= value_objects.Write {
			list.Sources = append(list.Sources, sourceOf(row))
		}
	}
	return list, nil
}

func (s *Sources) find(ctx context.Context, caller entities.Caller, id int64) (models.Source, error) {
	found, err := s.store.Source(ctx, id)
	if database.Missing(err) {
		return found, missing("来源 %d 不存在", id)
	}
	if err != nil {
		return found, err
	}
	return found, s.require(ctx, caller, found.Namespace, value_objects.Write)
}

func (s *Sources) Unbind(ctx context.Context, caller entities.Caller, id int64) error {
	found, err := s.find(ctx, caller, id)
	if err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.DeleteSource(ctx, found.ID); err != nil {
			return err
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "unbind", Detail: sourceOf(found)})
	})
}

func (s *Sources) SyncNow(ctx context.Context, caller entities.Caller, id int64) (schemas.Outcomes, error) {
	found, err := s.find(ctx, caller, id)
	if err != nil {
		return schemas.Outcomes{}, err
	}
	return s.sync(ctx, found)
}

func (s *Sources) Sync(ctx context.Context, id int64) error {
	found, err := s.store.Source(ctx, id)
	if database.Missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.sync(ctx, found)
	return err
}

func (s *Sources) sync(ctx context.Context, found models.Source) (schemas.Outcomes, error) {
	outcomes := schemas.Outcomes{Outcomes: []schemas.Outcome{}}
	err := s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.Lock(ctx, fmt.Sprintf("sync:%d", found.ID)); err != nil {
			return err
		}
		var err error
		outcomes.Outcomes, err = s.fetch(ctx, found)
		return err
	})
	return outcomes, err
}

func (s *Sources) fetch(ctx context.Context, found models.Source) ([]schemas.Outcome, error) {
	remote, ok := s.remotes[found.Kind]
	if !ok {
		failure := unprocessable("不支持 %s 来源", found.Kind)
		return nil, errors.Join(failure, s.finish(ctx, found, string(found.Revision), failure.Error()))
	}
	location := located(found)
	if err := remote.Allow(found.Namespace, location); err != nil {
		return nil, errors.Join(forbidden("%v", err), s.finish(ctx, found, string(found.Revision), err.Error()))
	}
	snapshot, err := remote.Read(ctx, value_objects.Request{Location: location})
	if err != nil {
		return nil, errors.Join(unavailable("%v", err), s.finish(ctx, found, string(found.Revision), err.Error()))
	}
	outcomes := s.ingest.Receive(ctx, Delivery{Actor: fmt.Sprintf("source:%d", found.ID), Namespace: found.Namespace, Channel: found.Channel, Source: found.ID, Snapshot: snapshot})
	var failures []string
	for _, outcome := range outcomes {
		if outcome.Error != "" {
			failures = append(failures, outcome.URI+"："+outcome.Error)
		}
	}
	if len(outcomes) == 0 {
		failures = append(failures, "目录下没有 SKILL.md")
	}
	return outcomes, s.finish(ctx, found, snapshot.Origin.Revision, strings.Join(failures, "\n"))
}

func (s *Sources) finish(ctx context.Context, found models.Source, revision, failure string) error {
	return s.store.FinishSync(ctx, found.ID, revision, failure)
}

func (s *Sources) Push(ctx context.Context, signature, token string, body []byte) (schemas.Push, error) {
	pushed := schemas.Push{Sources: []int64{}}
	switch err := integrations.Verify(s.secret, signature, token, body); {
	case errors.Is(err, integrations.ErrSecret):
		return pushed, disabled("%v", err)
	case err != nil:
		return pushed, Unauthorized("%v", err)
	}
	push, ok, err := integrations.ParsePush(body)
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
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		for _, row := range rows {
			if row.Kind != "git" || !push.Matches(located(row)) {
				continue
			}
			if err := tx.Enqueue(ctx, messaging.Sync{Source: row.ID}); err != nil {
				return err
			}
			pushed.Sources = append(pushed.Sources, row.ID)
		}
		return nil
	})
	return pushed, err
}
