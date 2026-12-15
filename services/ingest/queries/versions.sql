-- name: Version :one
SELECT * FROM versions WHERE skill_uri = $1 AND id = $2;

-- name: ShareVersion :one
SELECT * FROM versions WHERE skill_uri = $1 AND id = $2 FOR SHARE;

-- name: Versions :many
SELECT * FROM versions WHERE skill_uri = $1 ORDER BY created_at DESC, id;

-- name: Labeled :many
SELECT id FROM versions WHERE skill_uri = $1 AND label = $2::text;

-- name: Pending :many
SELECT v.skill_uri, v.id, coalesce(v.label, '')::text AS label, s.visibility, v.created_by, v.created_at,
  coalesce((SELECT r.verdict FROM reviews r
    WHERE r.skill_uri = v.skill_uri AND r.version_id = v.id AND r.kind = 'scan'
    ORDER BY r.id DESC LIMIT 1), '')::text AS scan
FROM versions v
JOIN skills s ON s.uri = v.skill_uri
WHERE v.state = 'review'
  AND ((s.visibility <> 'public'
      AND (s.owner = @caller::text
        OR @everything::bool
        OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(s.uri || '/', p.path))))
    OR (@reviewer::bool AND s.visibility = 'public'))
ORDER BY v.created_at, v.skill_uri
LIMIT 500;

-- name: InsertVersion :execrows
INSERT INTO versions (skill_uri, id, label, source, created_by) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (skill_uri, id) DO NOTHING;

-- name: SetState :execrows
UPDATE versions SET state = @state WHERE skill_uri = @skill_uri AND id = @id AND state = ANY(@states::text[]);

-- name: SetAnnotation :exec
UPDATE versions SET annotation = $3 WHERE skill_uri = $1 AND id = $2;

-- name: DeleteVersion :exec
DELETE FROM versions WHERE skill_uri = $1 AND id = $2;
