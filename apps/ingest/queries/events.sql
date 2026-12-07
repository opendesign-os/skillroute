-- name: Events :many
SELECT sqlc.embed(e), coalesce(v.label, '')::text AS label
FROM events e
LEFT JOIN versions v ON v.skill_uri = e.skill_uri AND v.id = e.version_id
WHERE e.skill_uri = @uri::text AND (@after::bigint = 0 OR e.id < @after::bigint)
ORDER BY e.id DESC
LIMIT @count::bigint;

-- name: Feed :many
SELECT sqlc.embed(e), coalesce(v.label, '')::text AS label
FROM events e
LEFT JOIN skills s ON s.uri = e.skill_uri
LEFT JOIN versions v ON v.skill_uri = e.skill_uri AND v.id = e.version_id
WHERE (@after::bigint = 0 OR e.id < @after::bigint)
  AND (@everything::bool
    OR (e.skill_uri IS NULL AND (
      split_part(coalesce(e.detail->>'prefix', e.detail->>'namespace', ''), '/', 1) = @caller::text
      OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with('skill://' || coalesce(e.detail->>'prefix', e.detail->>'namespace', '') || '/', p.path))))
    OR (e.skill_uri IS NOT NULL AND (
      s.visibility = 'public'
      OR s.owner = @caller::text
      OR (s.visibility = 'internal' AND s.owner = ANY(@orgs::text[]))
      OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(s.uri || '/', p.path)))))
ORDER BY e.id DESC
LIMIT @count::bigint;

-- name: InsertEvent :exec
INSERT INTO events (actor, action, skill_uri, version_id, detail) VALUES ($1, $2, $3, $4, $5);
