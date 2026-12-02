-- name: Files :many
SELECT path, digest, size FROM files WHERE skill_uri = $1 AND version_id = $2 ORDER BY path;

-- name: InsertFiles :copyfrom
INSERT INTO files (skill_uri, version_id, path, digest, size) VALUES ($1, $2, $3, $4, $5);
