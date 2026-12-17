-- name: Skill :one
SELECT * FROM skills WHERE uri = $1;

-- name: SkillByID :one
SELECT * FROM skills WHERE id = $1;

-- name: LockSkill :one
SELECT * FROM skills WHERE uri = $1 FOR UPDATE;

-- name: SkillsNamed :many
SELECT * FROM skills
WHERE right(uri, char_length(@name::text) + 1) = '/' || @name::text
ORDER BY uri;

-- name: Nested :one
SELECT coalesce((
  SELECT uri FROM skills
  WHERE owner = @owner::text
    AND (starts_with(uri, @uri::text || '/') OR starts_with(@uri::text, uri || '/'))
  ORDER BY uri
  LIMIT 1
), '')::text;

-- name: SkillURIs :many
SELECT uri FROM skills ORDER BY uri;

-- name: Requested :many
SELECT sqlc.embed(s), coalesce(a.created_by, '')::text AS created_by, coalesce(a.created_at, '-infinity')::timestamptz AS created_at
FROM skills s
LEFT JOIN LATERAL (
  SELECT coalesce(m.account_id, x.principal_type || ':' || coalesce(x.principal_id, '')) AS created_by, x.created_at
  FROM audits x
  LEFT JOIN members m ON m.id = x.member_id
  WHERE x.object_type = 'skill' AND x.object_id = s.id::text AND x.action = 'skills.visibility.request'
  ORDER BY x.id DESC
  LIMIT 1
) a ON true
WHERE s.requested IS NOT NULL AND (@uri::text = '' OR s.uri = @uri::text)
ORDER BY a.created_at, s.uri;

-- name: ListSkills :many
SELECT sqlc.embed(s),
  coalesce(c.version_id, '')::text AS stable,
  coalesce(v.label, '')::text AS label,
  coalesce(e.description, '')::text AS description,
  coalesce(e.domain, '')::text AS domain,
  coalesce(e.tags, '{}')::text[] AS tags,
  (coalesce(e.triggers, '') <> '')::boolean AS trigger
FROM skills s
JOIN nodes n ON n.id = s.node_id
LEFT JOIN channels c ON c.skill_uri = s.uri AND c.name = 'stable'
LEFT JOIN versions v ON v.skill_uri = c.skill_uri AND v.id = c.version_id
LEFT JOIN entries e ON e.skill_uri = s.uri
WHERE s.uri > @after::text
  AND (s.node_id = @space::bigint OR (n.type <> 'personal' AND (@platform::bool OR (
    (@everything::bool OR s.visibility = 'public'
      OR (s.visibility = 'internal' AND subltree(n.path, 0, 2) = sqlc.arg(tenant)::text::ltree)
      OR n.path <@ sqlc.arg(allow)::text[]::ltree[]
      OR s.id = ANY(@resources::bigint[]))
    AND NOT n.path <@ sqlc.arg(deny)::text[]::ltree[]
    AND NOT s.id = ANY(@denied::bigint[])))))
  AND (@prefix::text = '' OR starts_with(s.uri, @prefix::text))
  AND (@query::text = '' OR strpos(lower(s.uri || ' ' || coalesce(e.description, '')), lower(@query::text)) > 0)
  AND (@domain::text = '' OR e.domain = @domain::text)
  AND (@tag::text = '' OR @tag::text = ANY(e.tags))
ORDER BY s.uri
LIMIT @count::bigint;

-- name: CountSkills :many
SELECT node_id, count(*)::bigint AS skills FROM skills WHERE node_id = ANY(@nodes::bigint[]) GROUP BY node_id;

-- name: InsertSkill :exec
INSERT INTO skills (uri, node_id) VALUES (@uri, @node_id) ON CONFLICT (uri) DO NOTHING;

-- name: UpdateSkill :exec
UPDATE skills SET visibility = $2, requested = $3, status = $4, listed = $5, successor = $6 WHERE uri = $1;

-- name: DeleteSkill :exec
DELETE FROM skills WHERE uri = $1;

-- name: SetOverride :exec
UPDATE skills SET overrides = overrides || jsonb_build_object(@field::text, @value::jsonb) WHERE uri = @uri;

-- name: ClearOverride :execrows
UPDATE skills SET overrides = overrides - @field::text WHERE uri = @uri AND overrides -> @field::text IS NOT NULL;

-- name: Relocate :many
UPDATE skills SET uri = @target::text || substring(uri FROM char_length(@source::text) + 1)
WHERE starts_with(uri, @source::text || '/')
RETURNING id, uri, node_id;

-- name: Occupied :one
SELECT (EXISTS (SELECT 1 FROM skills WHERE node_id = @node::bigint) OR EXISTS (SELECT 1 FROM sources WHERE node_id = @node::bigint))::boolean;
