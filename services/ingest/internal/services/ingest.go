package services

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"path"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/content"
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

type Ingest struct {
	*base
	release *Release
	archive domain.Source
	grace   time.Duration
}

type delivery struct {
	Caller   iam.Caller
	Author   string
	Node     iam.Node
	Channel  string
	Source   int64
	Snapshot domain.Snapshot
}

type submission struct {
	Caller iam.Caller
	Author string
	Node   iam.Node
	Bundle domain.Bundle
	Origin domain.Origin
}

func (b *base) namespace(ctx context.Context, caller iam.Caller, address string) (iam.Node, error) {
	if address == "" {
		return b.space(ctx, caller)
	}
	if err := skill.CheckNamespace(address); err != nil {
		return iam.Node{}, problem.Invalid("%v", err)
	}
	node, ok := b.iam.Tree().Resolve(address)
	if !ok && address == b.address(caller) {
		return b.space(ctx, caller)
	}
	if !ok || node.Root() {
		return iam.Node{}, problem.NotFound("Namespace %s not found", address)
	}
	if node.Status != iam.Active {
		return iam.Node{}, problem.Conflict("Namespace %s is %s", address, node.Status)
	}
	return node, nil
}

func (b *base) space(ctx context.Context, caller iam.Caller) (iam.Node, error) {
	if node, ok := b.home(caller); ok {
		return node, nil
	}
	if caller.Member == nil || caller.Username == "" || caller.Member.Type == iam.Guest {
		return iam.Node{}, problem.Invalid("namespace is required: the caller has no personal space")
	}
	tenant, _ := b.iam.Tree().Node(caller.Member.TenantID)
	slug := skill.Personal + caller.Username
	if err := skill.CheckNamespace(b.iam.Tree().Address(tenant.ID) + "/" + slug); err != nil {
		return iam.Node{}, problem.Invalid("%v", err)
	}
	var enabled bool
	if err := b.setting(ctx, tenant.ID, policy.Space, &enabled); err != nil {
		return iam.Node{}, err
	}
	if !enabled {
		return iam.Node{}, problem.Forbidden("Personal skills are turned off in this tenant")
	}
	err := b.store.Tx(ctx, func(tx *repositories.Tx) error {
		_, err := b.iam.CreateSpace(ctx, tx, caller, tenant.ID, slug)
		return err
	})
	if err != nil && !postgres.Duplicate(err) {
		return iam.Node{}, err
	}
	if err := b.iam.Refresh(ctx); err != nil {
		return iam.Node{}, err
	}
	node, ok := b.home(caller)
	if !ok {
		return node, problem.Conflict("Personal space %s could not be created", slug)
	}
	return node, nil
}

func (s *Ingest) Upload(ctx context.Context, caller iam.Caller, in models.UploadInput) (models.Results, error) {
	if err := skill.CheckChannel(in.Channel); err != nil {
		return models.Results{}, problem.Invalid("%v", err)
	}
	node, err := s.namespace(ctx, caller, in.Namespace)
	if err != nil {
		return models.Results{}, err
	}
	object := iam.Reference{Type: iam.TypeNode, ID: strconv.FormatInt(node.ID, 10)}
	if err := s.authorize(ctx, caller, policy.Write, s.place(caller, node), "skills.versions.create", node.ID, object); err != nil {
		return models.Results{}, err
	}
	snapshot, err := s.archive.Read(ctx, domain.Request{Body: in.RawBody})
	if err != nil {
		return models.Results{}, problem.Invalid("%v", err)
	}
	results := s.receive(ctx, delivery{Caller: caller, Author: author(caller), Node: node, Channel: in.Channel, Snapshot: snapshot})
	if len(results) == 0 {
		return models.Results{}, problem.Invalid("No SKILL.md in the zip: put a skill at the root, or one skill in each top-level directory")
	}
	return models.Results{Results: results}, nil
}

func (s *Ingest) Update(ctx context.Context, caller iam.Caller, in models.Update) (models.Results, error) {
	row, err := s.find(ctx, caller, in.URI)
	if err != nil {
		return models.Results{}, err
	}
	namespace, name, err := skill.Split(row.URI)
	if err != nil {
		return models.Results{}, err
	}
	version, err := s.revision(ctx, caller, row, in.Version)
	if err != nil {
		return models.Results{}, err
	}
	files, err := s.files(ctx, schemas.FilesParams{SkillURI: row.URI, VersionID: version})
	if err != nil {
		return models.Results{}, err
	}
	loaded, err := s.load(ctx, row.URI, files)
	if err != nil {
		return models.Results{}, err
	}
	data := loaded.Data
	for _, path := range in.Remove {
		if _, ok := data[path]; !ok || path == skill.Filename {
			return models.Results{}, problem.Invalid("%s cannot be removed: it is SKILL.md or not in version %s", path, version)
		}
		delete(data, path)
	}
	for _, entry := range in.Files {
		data[entry.Path] = entry.Data
	}
	frontmatter, _, err := skill.Frontmatter(data[skill.Filename])
	if err != nil {
		return models.Results{}, problem.Invalid("%v", err)
	}
	if frontmatter["name"] != name {
		return models.Results{}, problem.Invalid("The name in SKILL.md must stay %s; upload the skill under a new name to rename it", name)
	}
	entries := make([]domain.Entry, 0, len(data))
	for _, path := range slices.Sorted(maps.Keys(data)) {
		entries = append(entries, domain.Entry{Path: path, Data: data[path]})
	}
	archive, err := domain.Zip(entries)
	if err != nil {
		return models.Results{}, problem.Invalid("%v", err)
	}
	return s.Upload(ctx, caller, models.UploadInput{Upload: models.Upload{Namespace: namespace, Channel: in.Channel}, RawBody: archive})
}

func (s *Ingest) revision(ctx context.Context, caller iam.Caller, row schemas.Skill, version string) (string, error) {
	if version == "" {
		stable, err := s.store.Channel(ctx, schemas.ChannelParams{SkillURI: row.URI, Name: skill.Stable})
		if err != nil {
			return "", err
		}
		if stable == "" {
			return "", problem.NotFound("Skill %s has no version on the stable channel; pass the version to change", row.URI)
		}
		version = stable
	}
	found, err := s.lookup(ctx, s.store.Queries, schemas.VersionParams{SkillURI: row.URI, ID: version})
	if err != nil {
		return "", err
	}
	if skill.Released(found.State) {
		return found.ID, nil
	}
	inspector, err := s.inspector(ctx, caller, row)
	if err != nil {
		return "", err
	}
	if !inspector || found.State == skill.Revoked {
		return "", problem.NotFound("Skill %s has no version %s", row.URI, version)
	}
	return found.ID, nil
}

func (s *Ingest) receive(ctx context.Context, delivered delivery) []models.Result {
	rooted := domain.Rooted(delivered.Snapshot.Entries)
	var results []models.Result
	for _, bundle := range domain.Discover(delivered.Snapshot.Entries, delivered.Snapshot.Root) {
		origin := delivered.Snapshot.Origin
		origin.Source, origin.Channel = delivered.Source, delivered.Channel
		if !rooted {
			origin.Path = path.Join(origin.Path, bundle.Dir)
		}
		results = append(results, s.submit(ctx, submission{Caller: delivered.Caller, Author: delivered.Author, Node: delivered.Node, Bundle: bundle, Origin: origin}))
	}
	return results
}

func (s *Ingest) submit(ctx context.Context, submitted submission) models.Result {
	namespace := s.iam.Tree().Address(submitted.Node.ID)
	parsed, err := domain.Inspect(submitted.Bundle)
	if err != nil {
		out := models.Result{URI: skill.Join(namespace, cmp.Or(submitted.Bundle.Dir, "?")), Error: err.Error()}
		var invalid *domain.Invalid
		if errors.As(err, &invalid) {
			out.Findings = invalid.Findings
		}
		return out
	}
	uri := skill.Join(namespace, parsed.Document.Name)
	out := models.Result{URI: uri, Version: parsed.Version, Label: parsed.Document.Label, Findings: parsed.Warnings}
	version, created, err := s.write(ctx, uri, parsed, submitted)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	out.State, out.Created = version.State, created
	return out
}

func (s *Ingest) write(ctx context.Context, uri string, parsed domain.Content, submitted submission) (schemas.Version, bool, error) {
	existing, err := s.store.Version(ctx, schemas.VersionParams{SkillURI: uri, ID: parsed.Version})
	switch {
	case err == nil && existing.State == skill.Draft:
		return existing, false, s.store.Tx(ctx, func(tx *repositories.Tx) error {
			return tx.Enqueue(ctx, domain.Annotate{URI: uri, Version: existing.ID})
		})
	case err == nil:
		return existing, false, s.follow(ctx, submitted.Caller, existing, submitted.Origin)
	case !postgres.Missing(err):
		return schemas.Version{}, false, err
	}
	owner := skill.Owner(uri)
	blobs := map[string][]byte{}
	for _, file := range parsed.Files {
		blobs[file.Digest] = parsed.Data[file.Path]
	}
	digests := slices.Sorted(maps.Keys(blobs))
	tracked := slices.Clone(digests)
	if !slices.Contains(tracked, parsed.Version) {
		tracked = append(tracked, parsed.Version)
	}
	if err := s.refuse(ctx, s.store.Queries, owner, parsed.Version, tracked); err != nil {
		return schemas.Version{}, false, err
	}
	if label := parsed.Document.Label; label != "" {
		ids, err := s.store.Labeled(ctx, schemas.LabeledParams{SkillURI: uri, Label: label})
		if err != nil {
			return schemas.Version{}, false, err
		}
		if len(ids) > 0 {
			return schemas.Version{}, false, problem.Conflict("metadata.version %q is already used by version %s; it must be unique within a skill", label, ids[0])
		}
	}
	if err := s.claim(ctx, s.store.Queries, uri, submitted.Origin); err != nil {
		return schemas.Version{}, false, err
	}
	known, err := s.store.KnownBlobs(ctx, schemas.KnownBlobsParams{Owner: owner, Digests: tracked})
	if err != nil {
		return schemas.Version{}, false, err
	}
	fresh := slices.DeleteFunc(slices.Clone(tracked), func(digest string) bool { return slices.Contains(known, digest) })
	if err := s.store.TouchBlobs(ctx, schemas.TouchBlobsParams{Owner: owner, Digests: fresh}); err != nil {
		return schemas.Version{}, false, err
	}
	for _, digest := range fresh {
		data, ok := blobs[digest]
		if !ok {
			continue
		}
		if err := s.storage.Put(ctx, content.Blob(owner, digest), data); err != nil {
			return schemas.Version{}, false, problem.BadGateway("Failed to write to content storage: %v", err)
		}
	}
	if err := s.storage.Put(ctx, content.Manifest(owner, parsed.Version), parsed.Manifest); err != nil {
		return schemas.Version{}, false, problem.BadGateway("Failed to write to content storage: %v", err)
	}
	source, _ := json.Marshal(submitted.Origin)
	created := false
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		row, err := s.create(ctx, tx, uri, submitted.Node)
		if err != nil {
			return err
		}
		if err := tx.TouchBlobs(ctx, schemas.TouchBlobsParams{Owner: owner, Digests: tracked}); err != nil {
			return err
		}
		if err := s.refuse(ctx, tx.Queries, owner, parsed.Version, tracked); err != nil {
			return err
		}
		for _, digest := range digests {
			if err := s.storage.Ensure(ctx, content.Blob(owner, digest), blobs[digest]); err != nil {
				return problem.BadGateway("Failed to write to content storage: %v", err)
			}
		}
		if err := s.storage.Ensure(ctx, content.Manifest(owner, parsed.Version), parsed.Manifest); err != nil {
			return problem.BadGateway("Failed to write to content storage: %v", err)
		}
		added, err := tx.InsertVersion(ctx, schemas.InsertVersionParams{SkillURI: uri, ID: parsed.Version, Label: zeronull.Text(parsed.Document.Label), Source: source, CreatedBy: submitted.Author})
		if err != nil || added == 0 {
			return err
		}
		files := make([]schemas.InsertFilesParams, len(parsed.Files))
		for i, file := range parsed.Files {
			files[i] = schemas.InsertFilesParams{SkillURI: uri, VersionID: parsed.Version, Path: file.Path, Digest: file.Digest, Size: file.Size}
		}
		if _, err := tx.InsertFiles(ctx, files); err != nil {
			return err
		}
		if err := tx.Record(ctx, submitted.Caller, "skills.versions.create", row.NodeID, reference(row, parsed.Version), map[string]any{"uri": uri, "source": submitted.Origin}); err != nil {
			return err
		}
		if err := tx.Emit(ctx, domain.Event{Action: "ingest", URI: uri, Version: parsed.Version, Node: row.NodeID, Detail: submitted.Origin}); err != nil {
			return err
		}
		created = true
		return tx.Enqueue(ctx, domain.Annotate{URI: uri, Version: parsed.Version})
	})
	if postgres.Duplicate(err) {
		return schemas.Version{}, false, problem.Conflict("metadata.version %q is already used by another version; it must be unique within a skill", parsed.Document.Label)
	}
	if err != nil {
		return schemas.Version{}, false, err
	}
	version, err := s.store.Version(ctx, schemas.VersionParams{SkillURI: uri, ID: parsed.Version})
	return version, created, err
}

func (s *Ingest) refuse(ctx context.Context, queries *schemas.Queries, owner, version string, digests []string) error {
	barred, err := queries.Barred(ctx, schemas.BarredParams{Owner: owner, Digests: digests})
	if err != nil || len(barred) == 0 {
		return err
	}
	for _, row := range barred {
		if row.Digest != version || !row.Revoked {
			if err := s.storage.Delete(ctx, content.Blob(owner, row.Digest)); err != nil {
				return problem.BadGateway("Failed to delete from content storage: %v", err)
			}
		}
	}
	if row := barred[0]; row.Digest == version && row.Revoked {
		return problem.Conflict("Version %s was revoked under %s and cannot be ingested again; change the content to make a new version", version, owner)
	}
	return problem.Conflict("Content %s was erased under %s and cannot be ingested again", barred[0].Digest, owner)
}

func (s *Ingest) create(ctx context.Context, tx *repositories.Tx, uri string, node iam.Node) (schemas.Skill, error) {
	if row, err := tx.LockSkill(ctx, uri); !postgres.Missing(err) {
		return row, err
	}
	owner := skill.Owner(uri)
	if err := tx.Lock(ctx, "skills:"+owner); err != nil {
		return schemas.Skill{}, err
	}
	nested, err := tx.Nested(ctx, schemas.NestedParams{Owner: owner, URI: uri})
	if err != nil {
		return schemas.Skill{}, err
	}
	if nested != "" {
		return schemas.Skill{}, problem.Conflict("Skill %s and the existing skill %s are prefixes of each other, so their files cannot be told apart", uri, nested)
	}
	if err := tx.InsertSkill(ctx, schemas.InsertSkillParams{URI: uri, NodeID: node.ID}); err != nil {
		return schemas.Skill{}, err
	}
	return tx.LockSkill(ctx, uri)
}

func (s *Ingest) claim(ctx context.Context, queries *schemas.Queries, uri string, incoming domain.Origin) error {
	current, err := queries.Channel(ctx, schemas.ChannelParams{SkillURI: uri, Name: incoming.Channel})
	if err != nil || current == "" {
		return err
	}
	version, err := queries.Version(ctx, schemas.VersionParams{SkillURI: uri, ID: current})
	if err != nil {
		return err
	}
	writer := origin(version)
	if writer.Source == 0 || writer.Source == incoming.Source {
		return nil
	}
	if _, err := queries.Source(ctx, writer.Source); postgres.Missing(err) {
		return nil
	} else if err != nil {
		return err
	}
	return problem.Conflict("Skill %s: channel %s is written by source %d (%s), and a channel can have only one source", uri, incoming.Channel, writer.Source, writer.Kind)
}

func (s *Ingest) follow(ctx context.Context, caller iam.Caller, version schemas.Version, incoming domain.Origin) error {
	if version.State != skill.Published {
		return nil
	}
	err := s.change(ctx, version.SkillURI, func(tx *repositories.Tx, row schemas.Skill) error {
		current, err := tx.Channel(ctx, schemas.ChannelParams{SkillURI: version.SkillURI, Name: incoming.Channel})
		if err != nil || current == version.ID {
			return err
		}
		if err := s.claim(ctx, tx.Queries, version.SkillURI, incoming); err != nil {
			return err
		}
		return s.release.move(ctx, tx, caller, row, schemas.Channel{Name: incoming.Channel, VersionID: version.ID})
	})
	if errors.Is(err, errUnreviewed) {
		return nil
	}
	return err
}

func (s *Ingest) Collect(ctx context.Context, _ domain.Collect) error {
	before := time.Now().Add(-s.grace)
	for {
		err := s.store.Tx(ctx, func(tx *repositories.Tx) error {
			orphan, err := tx.Orphan(ctx, schemas.OrphanParams{Before: zeronull.Timestamptz(before)})
			if err != nil {
				return err
			}
			return s.drop(ctx, tx, orphan.Owner, orphan.Digest)
		})
		if postgres.Missing(err) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
