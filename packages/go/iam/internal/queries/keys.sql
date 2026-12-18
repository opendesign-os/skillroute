-- name: CreateKey :one
WITH next AS (SELECT nextval(pg_get_serial_sequence('keys', 'id')) AS id)
INSERT INTO keys (id, node_id, member_id, path, name, digest, suffix, expires_at)
SELECT next.id, @node_id::bigint, sqlc.narg(member_id)::uuid,
  CASE WHEN @parent::text = '' THEN next.id::text::ltree ELSE (@parent::text || '.' || next.id)::ltree END,
  @name::text, @digest::bytea, @suffix::text, @expires_at::timestamptz
FROM next
RETURNING *;

-- name: GetKey :one
SELECT * FROM keys WHERE id = @id;

-- name: FindKey :one
SELECT k.*, NOT EXISTS (
  SELECT 1 FROM keys issuer WHERE issuer.path @> k.path AND (issuer.revoked_at IS NOT NULL OR issuer.expires_at <= now())
) AS valid
FROM keys k WHERE k.digest = @digest;

-- name: ListKeys :many
SELECT k.* FROM keys k JOIN nodes n ON n.id = k.node_id
WHERE n.path <@ (SELECT top.path FROM nodes top WHERE top.id = @node_id) AND (@member_id::text = '' OR k.member_id::text = @member_id::text)
ORDER BY k.id DESC;

-- name: RotateKey :one
UPDATE keys SET digest = @digest, suffix = @suffix, expires_at = @expires_at WHERE id = @id AND revoked_at IS NULL RETURNING *;

-- name: RevokeKey :one
UPDATE keys SET revoked_at = now() WHERE id = @id AND revoked_at IS NULL RETURNING *;

-- name: RevokeMemberKeys :many
UPDATE keys SET revoked_at = now() WHERE member_id = @member_id AND revoked_at IS NULL RETURNING id;

-- name: TouchKey :exec
UPDATE keys SET used_at = now() WHERE id = @id;
