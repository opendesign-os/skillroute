-- name: SubjectBindings :many
SELECT b.id, b.principal_type, b.principal_id, b.role_type, b.role_id, b.scope_type, b.scope_id, n.path::text AS path,
  b.effect, b.exceptions, b.expires_at, coalesce(r.permissions, '{}')::text[] AS permissions
FROM bindings b
JOIN nodes n ON n.id = b.node_id
LEFT JOIN roles r ON b.role_type = 'role' AND r.id::text = b.role_id
WHERE (b.expires_at IS NULL OR b.expires_at > now())
  AND ((b.principal_type = 'member' AND b.principal_id = @member::text)
    OR (b.principal_type = 'group' AND b.principal_id = ANY (@groups::text[]))
    OR (b.principal_type = 'key' AND b.principal_id = @key::text)
    OR (b.principal_type = 'node' AND b.principal_id = ANY (@nodes::text[])));

-- name: ListBindings :many
SELECT sqlc.embed(b), n.path::text AS path
FROM bindings b
JOIN nodes n ON n.id = b.node_id
WHERE (@everything::boolean OR n.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]) OR b.scope_type || ':' || b.scope_id = ANY (@resources::text[]))
  AND (@principal_type::text = '' OR b.principal_type = @principal_type::text)
  AND (@principal_id::text = '' OR b.principal_id = @principal_id::text)
  AND (@role_type::text = '' OR b.role_type = @role_type::text)
  AND (@role_id::text = '' OR b.role_id = @role_id::text)
  AND (@scope_type::text = '' OR b.scope_type = @scope_type::text)
  AND (@scope_id::text = '' OR b.scope_id = @scope_id::text)
  AND (@effect::text = '' OR b.effect = @effect::text)
  AND (sqlc.narg(expires_before)::timestamptz IS NULL OR b.expires_at < sqlc.narg(expires_before)::timestamptz)
  AND b.id > @after::bigint
ORDER BY b.id
LIMIT @count;

-- name: ScopeBindings :many
SELECT sqlc.embed(b), n.path::text AS path
FROM bindings b
JOIN nodes n ON n.id = b.node_id
WHERE (b.scope_type = @scope_type::text AND b.scope_id = @scope_id::text)
  OR (b.scope_type = 'node' AND n.path @> sqlc.arg(path)::text::ltree)
ORDER BY nlevel(n.path), b.id;

-- name: GetBinding :one
SELECT sqlc.embed(b), n.path::text AS path, coalesce(r.permissions, '{}')::text[] AS permissions
FROM bindings b
JOIN nodes n ON n.id = b.node_id
LEFT JOIN roles r ON b.role_type = 'role' AND r.id::text = b.role_id
WHERE b.id = @id;

-- name: GetBindings :many
SELECT * FROM bindings WHERE id = ANY (@ids::bigint[]) ORDER BY id;

-- name: FindBinding :one
SELECT * FROM bindings
WHERE principal_type = @principal_type AND principal_id = @principal_id AND role_type = @role_type AND role_id = @role_id
  AND scope_type = @scope_type AND scope_id = @scope_id AND effect = @effect;

-- name: PrincipalBindings :many
SELECT sqlc.embed(b), n.path::text AS path, coalesce(r.permissions, '{}')::text[] AS permissions
FROM bindings b
JOIN nodes n ON n.id = b.node_id
LEFT JOIN roles r ON b.role_type = 'role' AND r.id::text = b.role_id
WHERE b.principal_type = @principal_type AND b.principal_id = @principal_id
ORDER BY b.id;

-- name: PutBinding :one
INSERT INTO bindings (node_id, principal_type, principal_id, role_type, role_id, scope_type, scope_id, effect, exceptions, expires_at)
VALUES (@node_id, @principal_type, @principal_id, @role_type, @role_id, @scope_type, @scope_id, @effect, coalesce(@exceptions::text[], '{}'), sqlc.narg(expires_at))
ON CONFLICT (principal_type, principal_id, role_type, role_id, scope_type, scope_id, effect)
DO UPDATE SET exceptions = excluded.exceptions, expires_at = excluded.expires_at
RETURNING *;

-- name: DeleteBinding :exec
DELETE FROM bindings WHERE id = @id;

-- name: DeleteExpiredBindings :many
DELETE FROM bindings WHERE expires_at <= now() RETURNING *;

-- name: DeletePrincipalBindings :many
DELETE FROM bindings WHERE principal_type = @principal_type AND principal_id = @principal_id RETURNING *;

-- name: DeleteScopeBindings :many
DELETE FROM bindings WHERE scope_type = @scope_type AND scope_id = @scope_id RETURNING *;

-- name: DeleteForeignBindings :many
DELETE FROM bindings b USING nodes n
WHERE b.principal_type = 'node' AND b.scope_type NOT IN ('node', 'relative') AND n.id = b.node_id AND subltree(n.path, 1, 2)::text = @tenant::text
  AND b.principal_id IN (SELECT other.id::text FROM nodes other WHERE NOT other.path <@ n.path AND NOT other.path <@ subltree(n.path, 0, 2))
RETURNING b.*;
