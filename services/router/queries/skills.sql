-- name: Catalog :one
SELECT coalesce(max(id), 0)::bigint FROM events;

-- name: Changes :many
SELECT id, skill_uri, coalesce(detail->>'from', '')::text AS origin FROM events WHERE id > @after::bigint ORDER BY id LIMIT @count::int;

-- name: Documents :many
SELECT s.id, s.uri, s.node_id, s.owner, s.visibility, s.listed, e.version_id, e.description, e.headings, e.triggers, e.summary, e.tags, e.questions, e.requires, e.os, e.commands
FROM entries e
JOIN skills s ON s.uri = e.skill_uri
WHERE s.status = 'active' AND (cardinality(@uris::text[]) = 0 OR e.skill_uri = ANY(@uris::text[]))
ORDER BY s.uri;

-- name: Passages :many
SELECT skill_uri, description, headings, triggers, summary, body FROM entries WHERE skill_uri = ANY(@uris::text[]);

-- name: Stable :many
SELECT s.id, s.uri, s.node_id, s.visibility, e.version_id, e.requires
FROM skills s
JOIN entries e ON e.skill_uri = s.uri
WHERE s.uri = ANY(@uris::text[]) OR (@name::text <> '' AND right(s.uri, char_length(@name::text) + 1) = '/' || @name::text)
ORDER BY s.uri;

-- name: Skill :one
SELECT id, uri, node_id, owner, visibility, coalesce(requested, '')::text AS requested
FROM skills
WHERE uri = ANY(@uris::text[])
ORDER BY char_length(uri) DESC
LIMIT 1;

-- name: Skills :many
SELECT id, uri, node_id, visibility FROM skills WHERE uri = ANY(@uris::text[]);

-- name: Channel :one
SELECT coalesce((SELECT version_id FROM channels WHERE skill_uri = $1 AND name = $2), '')::text;

-- name: State :one
SELECT state FROM versions WHERE skill_uri = @skill::text AND id = @version::text;

-- name: Files :many
SELECT path, digest, size FROM files WHERE skill_uri = $1 AND version_id = $2 ORDER BY path;

-- name: File :one
SELECT path, digest, size FROM files WHERE skill_uri = $1 AND version_id = $2 AND path = $3;

-- name: Events :many
SELECT e.id, e.created_at, e.action, coalesce(e.skill_uri, '')::text AS uri, coalesce(e.version_id, '')::text AS version,
  coalesce(s.id, (e.detail->>'id')::bigint, 0)::bigint AS skill_id,
  coalesce(s.node_id, e.node_id, 0)::bigint AS node_id,
  coalesce(s.visibility, e.detail->>'visibility', '')::text AS visibility,
  coalesce(e.detail->>'from', '')::text AS origin
FROM events e
LEFT JOIN skills s ON s.uri = e.skill_uri
WHERE e.id > @after::bigint
ORDER BY e.id
LIMIT @count::bigint;

-- name: Latest :many
SELECT e.id, e.created_at, e.action, coalesce(e.skill_uri, '')::text AS uri, coalesce(e.version_id, '')::text AS version,
  coalesce(s.id, (e.detail->>'id')::bigint, 0)::bigint AS skill_id,
  coalesce(s.node_id, e.node_id, 0)::bigint AS node_id,
  coalesce(s.visibility, e.detail->>'visibility', '')::text AS visibility,
  coalesce(e.detail->>'from', '')::text AS origin
FROM events e
LEFT JOIN skills s ON s.uri = e.skill_uri
WHERE @before::bigint = 0 OR e.id < @before::bigint
ORDER BY e.id DESC
LIMIT @count::bigint;

-- name: Rules :many
SELECT sqlc.embed(a), coalesce(s.uri, '')::text AS uri, coalesce(s.visibility, '')::text AS visibility, coalesce(n.path::text, '')::text AS path
FROM availability a
LEFT JOIN skills s ON a.target_type = 'skill' AND s.id::text = a.target_id
LEFT JOIN nodes n ON n.id = s.node_id
WHERE a.node_id = @tenant AND (a.principal_type <> 'member' OR a.principal_id = @member::text)
ORDER BY a.id;
