package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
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

type Options struct {
	Store     *repositories.Store
	Storage   *content.Storage
	Encoder   *encoder.ClientWithResponses
	Annotator domain.Annotator
	Detector  domain.Detector
	Remotes   []domain.Remote
	Domains   []string
	Interval  time.Duration
	Grace     time.Duration
	Log       *slog.Logger
}

type Services struct {
	Catalog      *Catalog
	Metadata     *Metadata
	Namespaces   *Namespaces
	Release      *Release
	Review       *Review
	Ingest       *Ingest
	Sources      *Sources
	Derive       *Derive
	Availability *Availability
}

type base struct {
	store   *repositories.Store
	storage *content.Storage
	iam     *iam.Module
	log     *slog.Logger
}

func New(options Options) *Services {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	shared := &base{store: options.Store, storage: options.Storage, log: options.Log}
	services := &Services{
		Catalog:      &Catalog{base: shared},
		Metadata:     &Metadata{base: shared, annotator: options.Annotator, domains: options.Domains},
		Namespaces:   &Namespaces{base: shared},
		Release:      &Release{base: shared},
		Derive:       &Derive{base: shared, encoder: options.Encoder},
		Availability: &Availability{base: shared},
	}
	services.Catalog.availability = services.Availability
	services.Review = &Review{base: shared, metadata: services.Metadata, release: services.Release, encoder: options.Encoder, detector: options.Detector}
	services.Ingest = &Ingest{base: shared, release: services.Release, archive: domain.Archive{}, grace: options.Grace}
	remotes := map[string]domain.Remote{}
	for _, remote := range options.Remotes {
		remotes[remote.Kind()] = remote
	}
	services.Sources = &Sources{base: shared, ingest: services.Ingest, remotes: remotes, interval: options.Interval}
	return services
}

func reference(row schemas.Skill, version string) iam.Reference {
	id := strconv.FormatInt(row.ID, 10)
	if version != "" {
		id += "/" + version
	}
	return iam.Reference{Type: policy.Skill, ID: id}
}

func author(caller iam.Caller) string {
	if caller.Account != "" {
		return caller.Account
	}
	return caller.Principal().String()
}

func (b *base) target(caller iam.Caller, row schemas.Skill) iam.Target {
	return b.iam.Resource(caller, policy.Skill, strconv.FormatInt(row.ID, 10), row.NodeID)
}

func (b *base) place(caller iam.Caller, node iam.Node) iam.Target {
	if node.Personal() {
		return b.iam.Personal(caller, node)
	}
	return b.iam.Node(node.ID)
}

func (b *base) can(ctx context.Context, caller iam.Caller, permission string, target iam.Target) (bool, error) {
	return b.iam.Can(ctx, caller, permission, target)
}

func (b *base) authorize(ctx context.Context, caller iam.Caller, permission string, target iam.Target, action string, node int64, object iam.Reference) error {
	allowed, err := b.can(ctx, caller, permission, target)
	if err != nil || allowed {
		return err
	}
	b.iam.Deny(ctx, caller, action, node, object)
	return b.iam.Forbidden(ctx, caller, permission, target, problem.Forbidden("Permission %s is required", permission))
}

func (b *base) allow(ctx context.Context, caller iam.Caller, row schemas.Skill, permission, action string) error {
	return b.authorize(ctx, caller, permission, b.target(caller, row), action, row.NodeID, reference(row, ""))
}

func (b *base) visible(ctx context.Context, caller iam.Caller, row schemas.Skill) (bool, error) {
	decision, err := b.iam.Decide(ctx, caller, policy.Read)
	if err != nil {
		return false, err
	}
	if policy.Visible(decision, caller, b.target(caller, row), row.Visibility) {
		return true, nil
	}
	if row.Requested == "" {
		return false, nil
	}
	return b.can(ctx, caller, policy.Certify, b.iam.Node(b.root()))
}

func (b *base) root() int64 {
	node, _ := b.iam.Tree().Resolve(iam.Everyone)
	return node.ID
}

func (b *base) find(ctx context.Context, caller iam.Caller, uri string) (schemas.Skill, error) {
	row, err := b.store.Skill(ctx, b.canonical(uri))
	if postgres.Missing(err) {
		return row, problem.NotFound("Skill %s not found", uri)
	}
	if err != nil {
		return row, err
	}
	visible, err := b.visible(ctx, caller, row)
	if err == nil && !visible {
		err = problem.NotFound("Skill %s not found", uri)
	}
	return row, err
}

func (b *base) permit(ctx context.Context, caller iam.Caller, uri, permission, action string) (schemas.Skill, error) {
	row, err := b.find(ctx, caller, uri)
	if err != nil {
		return row, err
	}
	return row, b.allow(ctx, caller, row, permission, action)
}

func (b *base) setting(ctx context.Context, node int64, name string, value any) error {
	raw, err := b.iam.Setting(ctx, node, name)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, value)
}

func (b *base) change(ctx context.Context, uri string, run func(tx *repositories.Tx, skill schemas.Skill) error) error {
	err := b.store.Change(ctx, uri, run)
	if postgres.Missing(err) {
		return problem.NotFound("Skill %s not found", uri)
	}
	return err
}

func (b *base) lookup(ctx context.Context, queries *schemas.Queries, key schemas.VersionParams) (schemas.Version, error) {
	version, err := queries.Version(ctx, key)
	if postgres.Missing(err) {
		return version, problem.NotFound("Skill %s has no version %s", key.SkillURI, key.ID)
	}
	return version, err
}

func (b *base) files(ctx context.Context, key schemas.FilesParams) ([]skill.File, error) {
	rows, err := b.store.Files(ctx, key)
	files := make([]skill.File, len(rows))
	for i, row := range rows {
		files[i] = skill.File(row)
	}
	return files, err
}

func (b *base) load(ctx context.Context, uri string, files []skill.File) (domain.Content, error) {
	return b.parse(ctx, uri, files, func(skill.File) bool { return true })
}

func (b *base) spec(ctx context.Context, uri string, files []skill.File) (domain.Content, error) {
	return b.parse(ctx, uri, files, func(file skill.File) bool { return file.Path == skill.Filename || file.Path == domain.ScriptsFile })
}

func (b *base) parse(ctx context.Context, uri string, files []skill.File, wanted func(skill.File) bool) (domain.Content, error) {
	data, err := repositories.Load(ctx, b.storage, uri, slices.DeleteFunc(slices.Clone(files), func(file skill.File) bool { return !wanted(file) }))
	if errors.Is(err, content.ErrBroken) {
		return domain.Content{}, err
	}
	if err != nil {
		return domain.Content{}, problem.BadGateway("%v", err)
	}
	parsed, _ := domain.Parse(domain.Content{Files: files, Data: data}, "")
	return parsed, nil
}

func origin(version schemas.Version) domain.Origin {
	decoded := domain.Origin{Channel: skill.Stable}
	_ = json.Unmarshal(version.Source, &decoded)
	return decoded
}

func annotation(version schemas.Version) *domain.Annotation {
	if len(version.Annotation) == 0 {
		return nil
	}
	var decoded domain.Annotation
	if json.Unmarshal(version.Annotation, &decoded) != nil {
		return nil
	}
	return &decoded
}

func overrides(row schemas.Skill) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	_ = json.Unmarshal(row.Overrides, &out)
	return out
}

func (b *base) skill(row schemas.Skill) models.Skill {
	return models.Skill{URI: row.URI, Visibility: row.Visibility, Requested: string(row.Requested), Status: row.Status, Listed: row.Listed, Successor: string(row.Successor)}
}

func save(ctx context.Context, tx *repositories.Tx, row schemas.Skill) error {
	return tx.UpdateSkill(ctx, schemas.UpdateSkillParams{URI: row.URI, Visibility: row.Visibility, Requested: row.Requested, Status: row.Status, Listed: row.Listed, Successor: row.Successor})
}

func (b *base) version(row schemas.Version) models.Version {
	return models.Version{ID: row.ID, Label: string(row.Label), State: row.State, Source: origin(row), CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt}
}

func (b *base) canonical(uri string) string {
	namespace, name, err := skill.Split(uri)
	if err != nil {
		return uri
	}
	tree := b.iam.Tree()
	node, ok := tree.Resolve(namespace)
	if !ok {
		return uri
	}
	return skill.Join(tree.Address(node.ID), name)
}

func (s *Services) Hooks() iam.Hooks {
	return iam.Hooks{
		Resolve: s.Catalog.Resolve, Approve: s.Availability.Approve, Relocate: s.Catalog.Relocate,
		Remove: s.Catalog.Remove, Changed: s.Availability.Changed, Explain: s.Availability.Explain,
	}
}

func (s *Services) Use(module *iam.Module) {
	s.Catalog.iam = module
}
