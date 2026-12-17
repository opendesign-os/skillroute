-- name: ListNodes :many
SELECT id, type, slug, name, path::text AS path, status FROM nodes;

-- name: ListAliases :many
SELECT name, node_id FROM aliases;

-- name: CreateNode :one
WITH next AS (SELECT nextval(pg_get_serial_sequence('nodes', 'id')) AS id)
INSERT INTO nodes (id, type, slug, name, path)
SELECT next.id, @type::text, @slug::text, @name::text, (@parent::text || '.' || next.id)::ltree FROM next
RETURNING id, type, slug, name, path::text AS path, status;

-- name: UpdateNode :exec
UPDATE nodes SET type = @type::text, name = @name::text, status = @status::text WHERE id = @id;

-- name: RenameNode :exec
UPDATE nodes SET slug = @slug::text WHERE id = @id;

-- name: MoveNodes :exec
UPDATE nodes SET path = sqlc.arg(target)::text::ltree || subpath(path, nlevel(sqlc.arg(source)::text::ltree) - 1) WHERE path <@ sqlc.arg(source)::text::ltree;

-- name: DeleteNode :exec
DELETE FROM nodes WHERE id = @id;

-- name: CountContents :one
SELECT
  (SELECT count(*) FROM nodes child WHERE child.path <@ sqlc.arg(path)::text::ltree AND child.path <> sqlc.arg(path)::text::ltree) AS children,
  (SELECT count(*) FROM members WHERE members.node_id = @id::bigint OR members.tenant_id = @id::bigint) AS members,
  (SELECT count(*) FROM groups WHERE groups.node_id = @id::bigint) AS groups,
  (SELECT count(*) FROM roles WHERE roles.node_id = @id::bigint) AS roles,
  (SELECT count(*) FROM keys WHERE keys.node_id = @id::bigint AND keys.revoked_at IS NULL AND keys.expires_at > now()) AS keys;

-- name: PutAliases :exec
INSERT INTO aliases (name, node_id) SELECT unnest(@names::text[]), unnest(@node_ids::bigint[])
ON CONFLICT (name) DO UPDATE SET node_id = excluded.node_id;

-- name: DeleteAliases :exec
DELETE FROM aliases WHERE name = ANY (@names::text[]);
