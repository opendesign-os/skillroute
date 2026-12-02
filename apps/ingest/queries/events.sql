-- name: Events :many
SELECT * FROM events WHERE skill_uri = $1::text AND id > $2 ORDER BY id LIMIT $3::bigint;

-- name: InsertEvent :exec
INSERT INTO events (actor, action, skill_uri, version_id, detail) VALUES ($1, $2, $3, $4, $5);
