package services

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/messaging"
	"github.com/opendesign-os/skillroute/apps/ingest/src/integrations"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

var refPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

type Sources struct {
	*base
	ingest  *Ingest
	fetcher *integrations.Fetcher
	secret  string
}

func sourceOf(s models.Source) schemas.Source {
	return schemas.Source{ID: s.ID, Repo: s.Repo, Ref: s.Ref, Path: s.Path, Namespace: s.Namespace, Channel: s.Channel,
		Head: string(s.Head), Error: string(s.Error), SyncedAt: time.Time(s.SyncedAt)}
}

func (s *Sources) Timeout() time.Duration {
	return s.fetcher.Timeout
}

func (s *Sources) Bind(ctx context.Context, caller entities.Caller, b schemas.Binding) (schemas.Source, error) {
	repo := strings.TrimSpace(b.Repo)
	if err := integrations.Check(repo); err != nil {
		return schemas.Source{}, Invalid(err)
	}
	if !refPattern.MatchString(b.Ref) || strings.Contains(b.Ref, "..") || strings.HasSuffix(b.Ref, "/") || strings.HasSuffix(b.Ref, ".lock") {
		return schemas.Source{}, unprocessable("分支名无效：%q", b.Ref)
	}
	dir := strings.Trim(b.Path, "/")
	if dir != "" {
		normalized, err := value_objects.CheckPath(dir, map[string]struct{}{})
		if err != nil {
			return schemas.Source{}, Invalid(err)
		}
		dir = normalized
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
	if !s.fetcher.Allows(b.Namespace, repo) {
		return schemas.Source{}, forbidden("仓库 %s 不在命名空间 %s 允许绑定的范围内，由平台在配置的 git.repos 里设置", repo, b.Namespace)
	}
	var bound models.Source
	err := s.store.Tx(ctx, func(tx *repositories.Tx) error {
		var err error
		bound, err = tx.InsertSource(ctx, models.Source{Repo: repo, Ref: b.Ref, Path: dir, Namespace: b.Namespace, Channel: b.Channel})
		if database.Duplicate(err) {
			return conflict("%s 的 %s 分支 %q 目录已经绑定", repo, b.Ref, dir)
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
	if !s.fetcher.Allows(found.Namespace, found.Repo) {
		err := forbidden("仓库 %s 已不在命名空间 %s 允许绑定的范围内", found.Repo, found.Namespace)
		return nil, errors.Join(err, s.finish(ctx, found, string(found.Head), err.Error()))
	}
	snapshot, err := s.fetcher.Fetch(ctx, found.Repo, found.Ref, found.Path)
	if err != nil {
		failure := unavailable("拉取 %s 的 %s 失败：%v", found.Repo, found.Ref, err)
		return nil, errors.Join(failure, s.finish(ctx, found, string(found.Head), err.Error()))
	}
	bundles := domain.Discover(snapshot.Entries, integrations.Name(found.Repo, found.Path))
	single := domain.Rooted(snapshot.Entries)
	actor := fmt.Sprintf("source:%d", found.ID)
	outcomes := []schemas.Outcome{}
	var failures []string
	for _, b := range bundles {
		dir := found.Path
		if !single {
			dir = path.Join(found.Path, b.Dir)
		}
		origin := value_objects.Origin{Kind: "git", Source: found.ID, Repo: found.Repo, Ref: found.Ref, Commit: snapshot.Commit, Path: dir, Channel: found.Channel}
		outcome := s.ingest.Submit(ctx, Submission{Actor: actor, Namespace: found.Namespace, Bundle: b, Origin: origin})
		if outcome.Error != "" {
			failures = append(failures, outcome.URI+"："+outcome.Error)
		}
		outcomes = append(outcomes, outcome)
	}
	if len(bundles) == 0 {
		failures = append(failures, "目录下没有 SKILL.md")
	}
	return outcomes, s.finish(ctx, found, snapshot.Commit, strings.Join(failures, "\n"))
}

func (s *Sources) finish(ctx context.Context, found models.Source, head, failure string) error {
	return s.store.FinishSync(ctx, found.ID, head, failure)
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
			if row.Ref != push.Branch || !push.Repos[integrations.Key(row.Repo)] {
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
