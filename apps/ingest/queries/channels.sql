-- name: Channels :many
SELECT name, version_id FROM channels WHERE skill_uri = $1 ORDER BY name;

-- name: Channel :one
SELECT coalesce((SELECT version_id FROM channels WHERE skill_uri = $1 AND name = $2), '')::text;

-- name: SetChannel :exec
INSERT INTO channels (skill_uri, name, version_id) VALUES ($1, $2, $3)
ON CONFLICT (skill_uri, name) DO UPDATE SET version_id = excluded.version_id;

-- name: DeleteChannel :execrows
DELETE FROM channels WHERE skill_uri = $1 AND name = $2;
