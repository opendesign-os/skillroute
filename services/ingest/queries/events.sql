-- name: InsertEvent :exec
INSERT INTO events (action, skill_uri, version_id, node_id, detail) VALUES ($1, $2, $3, $4, $5);
