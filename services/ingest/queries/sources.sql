-- name: Source :one
SELECT * FROM sources WHERE id = $1;

-- name: Sources :many
SELECT * FROM sources ORDER BY namespace, kind, id;

-- name: InsertSource :one
INSERT INTO sources (kind, location, namespace, channel) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: DeleteSource :exec
DELETE FROM sources WHERE id = $1;

-- name: RequestSync :exec
UPDATE sources SET requested_at = now() WHERE id = ANY(@ids::bigint[]);

-- name: StartSync :one
UPDATE sources SET started_at = now()
WHERE id = @id
  AND coalesce(synced_at, '-infinity') < requested_at
  AND (started_at IS NULL OR started_at < now() - make_interval(secs => @seconds::float8))
RETURNING *;

-- name: FinishSync :exec
UPDATE sources SET revision = @revision, error = @error, synced_at = started_at, started_at = NULL
WHERE id = @id AND started_at = @started_at;
