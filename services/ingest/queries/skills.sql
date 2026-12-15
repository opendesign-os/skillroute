-- name: Skill :one
SELECT * FROM skills WHERE uri = $1;

-- name: LockSkill :one
SELECT * FROM skills WHERE uri = $1 FOR UPDATE;

-- name: SkillsNamed :many
SELECT * FROM skills
WHERE right(uri, char_length(@name::text) + 1) = '/' || @name::text
ORDER BY uri;

-- name: Nested :one
SELECT coalesce((
  SELECT uri FROM skills
  WHERE owner = split_part(@uri::text, '/', 3)
    AND (starts_with(uri, @uri::text || '/') OR starts_with(@uri::text, uri || '/'))
  ORDER BY uri
  LIMIT 1
), '')::text;

-- name: SkillURIs :many
SELECT uri FROM skills ORDER BY uri;

-- name: Requested :many
SELECT s.uri, s.requested::text AS requested, e.actor, e.at
FROM skills s
JOIN LATERAL (
  SELECT actor, at FROM events
  WHERE skill_uri = s.uri AND action = 'request'
  ORDER BY id DESC
  LIMIT 1
) e ON true
WHERE s.requested IS NOT NULL
ORDER BY e.at, s.uri;

-- name: ListSkills :many
SELECT sqlc.embed(s),
  coalesce(c.version_id, '')::text AS stable,
  coalesce(v.label, '')::text AS label,
  coalesce(e.description, '')::text AS description,
  coalesce(e.domain, '')::text AS domain,
  coalesce(e.tags, '{}')::text[] AS tags,
  (coalesce(e.triggers, '') <> '')::boolean AS trigger
FROM skills s
LEFT JOIN channels c ON c.skill_uri = s.uri AND c.name = 'stable'
LEFT JOIN versions v ON v.skill_uri = c.skill_uri AND v.id = c.version_id
LEFT JOIN entries e ON e.skill_uri = s.uri
WHERE s.uri > @after::text
  AND (s.visibility = 'public'
    OR s.owner = @caller::text
    OR (s.visibility = 'internal' AND s.owner = ANY(@orgs::text[]))
    OR @everything::bool
    OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(s.uri || '/', p.path)))
  AND (@namespace::text = '' OR starts_with(s.uri, @namespace::text))
  AND (@query::text = '' OR strpos(lower(s.uri || ' ' || coalesce(e.description, '')), lower(@query::text)) > 0)
  AND (@domain::text = '' OR e.domain = @domain::text)
  AND (@tag::text = '' OR @tag::text = ANY(e.tags))
ORDER BY s.uri
LIMIT @count::bigint;

-- name: InsertSkill :exec
INSERT INTO skills (uri) VALUES ($1) ON CONFLICT (uri) DO NOTHING;

-- name: UpdateSkill :exec
UPDATE skills SET visibility = $2, requested = $3, status = $4, listed = $5, successor = $6 WHERE uri = $1;

-- name: SetOverride :exec
UPDATE skills SET overrides = overrides || jsonb_build_object($2::text, $3::jsonb) WHERE uri = $1;

-- name: ClearOverride :execrows
UPDATE skills SET overrides = overrides - $2::text WHERE uri = $1 AND overrides -> $2::text IS NOT NULL;
