-- name: Catalog :one
SELECT coalesce(max(id), 0)::bigint FROM events;

-- name: Changes :many
SELECT id, skill_uri FROM events WHERE id > @after::bigint ORDER BY id LIMIT @count::int;

-- name: Documents :many
SELECT e.skill_uri, e.version_id, e.description, e.headings, e.triggers, e.summary, e.tags, e.questions, e.requires, e.os, e.commands, s.owner, s.visibility
FROM entries e
JOIN skills s ON s.uri = e.skill_uri
WHERE s.status = 'active' AND (cardinality(@uris::text[]) = 0 OR e.skill_uri = ANY(@uris::text[]))
ORDER BY e.skill_uri;

-- name: Passages :many
SELECT skill_uri, description, headings, triggers, summary, body FROM entries WHERE skill_uri = ANY(@uris::text[]);

-- name: Stable :many
SELECT s.uri, s.owner, s.visibility, e.version_id, e.requires
FROM skills s
JOIN entries e ON e.skill_uri = s.uri
WHERE s.uri = ANY(@uris::text[]) OR (@name::text <> '' AND right(s.uri, char_length(@name::text) + 1) = '/' || @name::text)
ORDER BY s.uri;

-- name: Skill :one
SELECT uri, owner, visibility, coalesce(requested, '')::text AS requested FROM skills WHERE uri = ANY(@uris::text[]) ORDER BY char_length(uri) DESC LIMIT 1;

-- name: Channel :one
SELECT coalesce((SELECT version_id FROM channels WHERE skill_uri = $1 AND name = $2), '')::text;

-- name: State :one
SELECT state FROM versions WHERE skill_uri = @skill::text AND id = @version::text;

-- name: Files :many
SELECT path, digest, size FROM files WHERE skill_uri = $1 AND version_id = $2 ORDER BY path;

-- name: File :one
SELECT path, digest, size FROM files WHERE skill_uri = $1 AND version_id = $2 AND path = $3;

-- name: Grants :many
SELECT prefix, principal, role FROM grants WHERE principal = ANY(@principals::text[]);

-- name: Listed :many
SELECT s.uri, e.version_id, e.description
FROM skills s
JOIN entries e ON e.skill_uri = s.uri
WHERE s.listed AND s.status = 'active' AND s.uri > @after::text
  AND (s.visibility = 'public'
    OR s.owner = @caller::text
    OR (s.visibility = 'internal' AND s.owner = ANY(@orgs::text[]))
    OR @everything::bool
    OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(s.uri || '/', p.path)))
ORDER BY s.uri
LIMIT @count::bigint;

-- name: Events :many
SELECT e.id, e.at, e.action, s.uri, coalesce(e.version_id, '')::text AS version
FROM events e
JOIN skills s ON s.uri = e.skill_uri
WHERE e.id > @after::bigint
  AND (s.visibility = 'public'
    OR s.owner = @caller::text
    OR (s.visibility = 'internal' AND s.owner = ANY(@orgs::text[]))
    OR @everything::bool
    OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(s.uri || '/', p.path)))
ORDER BY e.id
LIMIT @count::bigint;

-- name: Commands :many
SELECT DISTINCT c.command::text
FROM skills s
JOIN entries e ON e.skill_uri = s.uri
CROSS JOIN unnest(e.commands) AS c(command)
WHERE s.status = 'active'
  AND (s.visibility = 'public'
    OR s.owner = @caller::text
    OR (s.visibility = 'internal' AND s.owner = ANY(@orgs::text[]))
    OR @everything::bool
    OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(s.uri || '/', p.path)))
ORDER BY 1;
