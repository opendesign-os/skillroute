package services

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype/zeronull"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

type Sources struct {
	*base
	ingest   *Ingest
	remotes  map[string]domain.Remote
	interval time.Duration
}

func (s *Sources) source(source schemas.Source) models.Source {
	return models.Source{ID: source.ID, Kind: source.Kind, Location: located(source), Namespace: s.iam.Tree().Address(source.NodeID), Channel: source.Channel,
		Revision: string(source.Revision), Error: string(source.Error), SyncedAt: time.Time(source.SyncedAt)}
}

func located(source schemas.Source) domain.Location {
	location := domain.Location{}
	_ = json.Unmarshal(source.Location, &location)
	return location
}

var ErrBusy = problem.Conflict("Source is syncing; check the source list for the result later")

func (s *Sources) Observe() error {
	meter := otel.Meter("github.com/opendesign-os/skillroute/services/ingest/internal/services")
	_, err := meter.Float64ObservableGauge("skillroute.source.lag", metric.WithUnit("s"), metric.WithDescription("Time since the least recently synced source last synced"),
		metric.WithFloat64Callback(func(ctx context.Context, observer metric.Float64Observer) error {
			rows, err := s.store.Sources(ctx)
			if err != nil {
				return err
			}
			var oldest time.Time
			for _, row := range rows {
				if synced := time.Time(row.SyncedAt); !synced.IsZero() && (oldest.IsZero() || synced.Before(oldest)) {
					oldest = synced
				}
			}
			if !oldest.IsZero() {
				observer.Observe(time.Since(oldest).Seconds())
			}
			return nil
		}))
	return err
}

func (s *Sources) Timeout() time.Duration {
	var longest time.Duration
	for _, remote := range s.remotes {
		longest = max(longest, remote.Timeout())
	}
	return longest + time.Minute
}

func (s *Sources) Bind(ctx context.Context, caller iam.Caller, in models.BindInput) (models.Source, error) {
	binding := in.Body
	remote, ok := s.remotes[binding.Kind]
	if !ok {
		return models.Source{}, problem.Invalid("Unsupported source kind: %s", binding.Kind)
	}
	location, err := remote.Locate(binding.Location)
	if err != nil {
		return models.Source{}, problem.Invalid("%v", err)
	}
	if err := skill.CheckChannel(binding.Channel); err != nil {
		return models.Source{}, problem.Invalid("%v", err)
	}
	node, err := s.namespace(ctx, caller, binding.Namespace)
	if err != nil {
		return models.Source{}, err
	}
	const action = "skills.sources.create"
	if err := s.authorize(ctx, caller, policy.Source, s.place(caller, node), action, node.ID, iam.Reference{Type: iam.TypeNode, ID: strconv.FormatInt(node.ID, 10)}); err != nil {
		return models.Source{}, err
	}
	if err := remote.Allow(s.iam.Tree().Address(node.ID), location); err != nil {
		return models.Source{}, problem.Forbidden("%v", err)
	}
	encoded, err := json.Marshal(location)
	if err != nil {
		return models.Source{}, err
	}
	var bound schemas.Source
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		var err error
		bound, err = tx.InsertSource(ctx, schemas.InsertSourceParams{Kind: binding.Kind, Location: encoded, NodeID: node.ID, Channel: binding.Channel})
		if postgres.Duplicate(err) {
			return problem.Conflict("%s source %s is already bound", binding.Kind, encoded)
		}
		if err != nil {
			return err
		}
		return tx.Record(ctx, caller, action, node.ID, sourceReference(bound.ID), s.source(bound))
	})
	return s.source(bound), err
}

func sourceReference(id int64) iam.Reference {
	return iam.Reference{Type: "source", ID: strconv.FormatInt(id, 10)}
}

func (s *Sources) List(ctx context.Context, caller iam.Caller, in models.SourceQuery) (models.Sources, error) {
	rows, err := s.store.Sources(ctx)
	if err != nil {
		return models.Sources{}, err
	}
	decision, err := s.iam.Decide(ctx, caller, policy.Source)
	if err != nil {
		return models.Sources{}, err
	}
	tree := s.iam.Tree()
	list := models.Sources{Sources: []models.Source{}}
	for _, row := range rows {
		node, ok := tree.Node(row.NodeID)
		if !ok || in.Namespace != "" && !skill.Covers(in.Namespace, tree.Address(node.ID)) {
			continue
		}
		if decision.Covers(s.place(caller, node)) {
			list.Sources = append(list.Sources, s.source(row))
		}
	}
	return list, nil
}

func (s *Sources) find(ctx context.Context, caller iam.Caller, id int64, action string) (schemas.Source, error) {
	found, err := s.store.Source(ctx, id)
	if postgres.Missing(err) {
		return found, problem.NotFound("Source %d not found", id)
	}
	if err != nil {
		return found, err
	}
	node, _ := s.iam.Tree().Node(found.NodeID)
	return found, s.authorize(ctx, caller, policy.Source, s.place(caller, node), action, found.NodeID, sourceReference(found.ID))
}

func (s *Sources) Unbind(ctx context.Context, caller iam.Caller, in models.SourcePath) error {
	const action = "skills.sources.delete"
	found, err := s.find(ctx, caller, in.ID, action)
	if err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.DeleteSource(ctx, found.ID); err != nil {
			return err
		}
		return tx.Record(ctx, caller, action, found.NodeID, sourceReference(found.ID), s.source(found))
	})
}

func (s *Sources) SyncNow(ctx context.Context, caller iam.Caller, in models.SourcePath) (models.Results, error) {
	const action = "skills.sources.sync"
	found, err := s.find(ctx, caller, in.ID, action)
	if err != nil {
		return models.Results{}, err
	}
	var started schemas.Source
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.RequestSync(ctx, []int64{in.ID}); err != nil {
			return err
		}
		if err := tx.Record(ctx, caller, action, found.NodeID, sourceReference(found.ID), nil); err != nil {
			return err
		}
		var err error
		started, err = tx.StartSync(ctx, schemas.StartSyncParams{ID: in.ID, Seconds: s.Timeout().Seconds()})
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

func (s *Sources) Poll(ctx context.Context) error {
	rows, err := s.store.Sources(ctx)
	if err != nil || len(rows) == 0 {
		return err
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.RequestSync(ctx, ids); err != nil {
			return err
		}
		for _, id := range ids {
			if err := tx.Schedule(ctx, domain.Sync{Source: id}, time.Now().Add(rand.N(s.interval/3))); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Sources) Sync(ctx context.Context, in domain.Sync) error {
	started, err := s.store.StartSync(ctx, schemas.StartSyncParams{ID: in.Source, Seconds: s.Timeout().Seconds()})
	if postgres.Missing(err) {
		return s.blocked(ctx, in.Source)
	}
	if err != nil {
		return err
	}
	head, err := s.head(ctx, started)
	if err != nil {
		return errors.Join(err, s.finish(ctx, started, outcome{revision: string(started.Revision), failure: err.Error()}))
	}
	if head == string(started.Revision) && started.Error == "" {
		return s.finish(ctx, started, outcome{revision: head})
	}
	_, err = s.run(ctx, started)
	return err
}

func (s *Sources) run(ctx context.Context, started schemas.Source) (models.Results, error) {
	results, revision, failure := s.fetch(ctx, started)
	text := failures(results)
	if failure != nil {
		text = failure.Error()
	}
	return models.Results{Results: results}, errors.Join(failure, s.finish(ctx, started, outcome{revision: revision, failure: text}))
}

type outcome struct {
	revision string
	failure  string
}

func (s *Sources) finish(ctx context.Context, started schemas.Source, result outcome) error {
	return s.store.FinishSync(ctx, schemas.FinishSyncParams{ID: started.ID, Revision: zeronull.Text(result.revision), Error: zeronull.Text(result.failure), StartedAt: started.StartedAt})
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

func pending(source schemas.Source) bool {
	return time.Time(source.SyncedAt).Before(time.Time(source.RequestedAt))
}

func (s *Sources) remote(found schemas.Source) (domain.Remote, domain.Location, error) {
	remote, ok := s.remotes[found.Kind]
	if !ok {
		return nil, nil, problem.Invalid("Unsupported source kind: %s", found.Kind)
	}
	location := located(found)
	if err := remote.Allow(s.iam.Tree().Address(found.NodeID), location); err != nil {
		return nil, nil, problem.Forbidden("%v", err)
	}
	return remote, location, nil
}

func (s *Sources) head(ctx context.Context, found schemas.Source) (string, error) {
	remote, location, err := s.remote(found)
	if err != nil {
		return "", err
	}
	revision, err := remote.Revision(ctx, location)
	if err != nil {
		return "", problem.BadGateway("%v", err)
	}
	return revision, nil
}

func (s *Sources) fetch(ctx context.Context, found schemas.Source) ([]models.Result, string, error) {
	revision := string(found.Revision)
	remote, location, err := s.remote(found)
	if err != nil {
		return nil, revision, err
	}
	snapshot, err := remote.Read(ctx, domain.Request{Location: location})
	if err != nil {
		return nil, revision, problem.BadGateway("%v", err)
	}
	node, ok := s.iam.Tree().Node(found.NodeID)
	if !ok {
		return nil, revision, problem.NotFound("Namespace of source %d not found", found.ID)
	}
	results := s.ingest.receive(ctx, delivery{Author: sourceReference(found.ID).String(), Node: node, Channel: found.Channel, Source: found.ID, Snapshot: snapshot})
	return results, snapshot.Origin.Revision, nil
}

func failures(results []models.Result) string {
	if len(results) == 0 {
		return "No SKILL.md under the directory"
	}
	var lines []string
	for _, result := range results {
		if result.Error != "" {
			lines = append(lines, result.URI+": "+result.Error)
		}
	}
	return strings.Join(lines, "\n")
}

func (s *Sources) Push(ctx context.Context, in models.PushInput) (models.Push, error) {
	pushed := models.Push{}
	hook, ok := s.remotes[in.Kind].(domain.Hook)
	if !ok {
		return pushed, problem.NotFound("Source kind %s does not accept webhooks", in.Kind)
	}
	change, err := hook.Verify(domain.Webhook{Header: in.Header, Body: in.RawBody})
	switch {
	case errors.Is(err, domain.ErrSecret):
		return pushed, problem.Unavailable("%v", err)
	case errors.Is(err, domain.ErrSignature), errors.Is(err, domain.ErrUnsigned):
		return pushed, problem.Unauthorized("%v", err)
	case err != nil:
		return pushed, problem.Invalid("%v", err)
	}
	rows, err := s.store.Sources(ctx)
	if err != nil {
		return pushed, err
	}
	for _, row := range rows {
		if row.Kind == in.Kind && change.Matches(located(row)) {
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
