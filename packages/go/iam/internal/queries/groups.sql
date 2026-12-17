-- name: ListGroups :many
SELECT sqlc.embed(g), (SELECT count(*) FROM memberships ms WHERE ms.group_id = g.id) AS size
FROM groups g WHERE g.node_id = @node_id ORDER BY g.slug;

-- name: GetGroup :one
SELECT * FROM groups WHERE id = @id;

-- name: GetGroups :many
SELECT * FROM groups WHERE id = ANY (@ids::bigint[]) ORDER BY slug;

-- name: FindGroups :many
SELECT * FROM groups WHERE node_id = @node_id AND slug = ANY (@slugs::text[]);

-- name: CreateGroup :one
INSERT INTO groups (node_id, slug, name) VALUES (@node_id, @slug, @name) RETURNING *;

-- name: UpdateGroup :one
UPDATE groups SET name = @name WHERE id = @id RETURNING *;

-- name: DeleteGroup :exec
DELETE FROM groups WHERE id = @id;

-- name: MemberGroups :many
SELECT g.* FROM memberships ms JOIN groups g ON g.id = ms.group_id WHERE ms.member_id = @member_id ORDER BY g.slug;

-- name: ListMemberships :many
SELECT ms.group_id, ms.member_id, ms.source, m.email, coalesce(u.name, '') AS name
FROM memberships ms
JOIN members m ON m.id = ms.member_id
LEFT JOIN "user" u ON u.id = m.account_id
WHERE ms.group_id = @group_id
ORDER BY m.email;

-- name: AddMembership :exec
INSERT INTO memberships (group_id, member_id) VALUES (@group_id, @member_id) ON CONFLICT DO NOTHING;

-- name: RemoveMembership :execrows
DELETE FROM memberships WHERE group_id = @group_id AND member_id = @member_id;
