-- name: GetMember :one
SELECT * FROM members WHERE id = @id;

-- name: FindMember :one
SELECT * FROM members WHERE tenant_id = @tenant_id AND account_id = @account_id::text;

-- name: MatchMember :one
SELECT * FROM members WHERE tenant_id = @tenant_id AND email = @email;

-- name: ListMembers :many
SELECT sqlc.embed(m), coalesce(u.email, '') AS address, coalesce(u.name, '') AS name, coalesce(u.username, '') AS username
FROM members m
JOIN nodes n ON n.id = m.node_id
LEFT JOIN "user" u ON u.id = m.account_id
WHERE n.path <@ sqlc.arg(branch)::text::ltree
  AND (@everything::boolean OR n.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]) OR m.path <@ ANY (sqlc.arg(chains)::text[]::ltree[]) OR m.id::text = ANY (@members::text[]))
  AND (@status::text = '' OR m.status = @status::text)
  AND (@type::text = '' OR m.type = @type::text)
  AND (@search::text = '' OR m.email ILIKE '%' || @search::text || '%' OR u.name ILIKE '%' || @search::text || '%')
  AND (@after::text = '' OR (m.email, m.id::text) > (SELECT a.email, a.id::text FROM members a WHERE a.id::text = @after::text))
ORDER BY m.email, m.id
LIMIT @count;

-- name: CreateMember :one
INSERT INTO members (id, tenant_id, node_id, account_id, email, path, type, status)
VALUES (@id, @tenant_id, @node_id, sqlc.narg(account_id), @email, sqlc.arg(path)::text::ltree, @type, @status)
RETURNING *;

-- name: UpdateMember :one
UPDATE members SET node_id = @node_id, type = @type, status = @status WHERE id = @id RETURNING *;

-- name: MoveChains :exec
UPDATE members SET path = sqlc.arg(target)::text::ltree || subpath(path, nlevel(sqlc.arg(source)::text::ltree) - 1)
WHERE tenant_id = @tenant_id AND path <@ sqlc.arg(source)::text::ltree;

-- name: LinkMember :one
UPDATE members SET account_id = @account_id::text, status = 'active' WHERE id = @id RETURNING *;

-- name: DeleteMember :exec
DELETE FROM members WHERE id = @id;

-- name: ExpireInvitations :many
DELETE FROM members WHERE status = 'invited' AND created_at < now() - interval '7 days' RETURNING id, tenant_id, email;

-- name: Entrances :many
SELECT m.id, m.tenant_id, m.status, m.account_id, n.slug, n.name
FROM members m
JOIN nodes n ON n.id = m.tenant_id
WHERE n.status = 'active'
  AND ((m.account_id = @account_id::text AND m.status = 'active')
    OR (m.account_id IS NULL AND m.email = @email::text AND m.status IN ('invited', 'active')))
ORDER BY n.slug;
