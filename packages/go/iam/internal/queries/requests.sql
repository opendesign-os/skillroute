-- name: CreateRequest :one
INSERT INTO requests (node_id, type, member_id, object_type, object_id, details, reason, expires_at)
VALUES (@node_id, @type, @member_id, @object_type, @object_id, @details, @reason, @expires_at)
RETURNING *;

-- name: GetRequest :one
SELECT * FROM requests WHERE id = @id;

-- name: ListRequests :many
SELECT r.* FROM requests r JOIN nodes n ON n.id = r.node_id
WHERE n.path <@ sqlc.arg(branch)::text::ltree
  AND (@member_id::text = '' OR r.member_id::text = @member_id::text)
  AND (@status::text = '' OR r.status = @status::text)
  AND (@type::text = '' OR r.type = @type::text)
  AND (@after::bigint = 0 OR r.id < @after::bigint)
ORDER BY r.id DESC
LIMIT @count;

-- name: DecideRequest :one
UPDATE requests SET status = @status, details = @details, decided_by = sqlc.narg(decided_by), decided_at = now(), comment = sqlc.narg(comment)
WHERE id = @id AND status = 'pending' AND expires_at > now()
RETURNING *;

-- name: ExpireRequests :many
UPDATE requests SET status = 'expired', decided_at = now() WHERE status = 'pending' AND expires_at <= now() RETURNING *;
