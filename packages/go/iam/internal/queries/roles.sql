-- name: ListRoles :many
SELECT * FROM roles WHERE node_id = @node_id ORDER BY slug;

-- name: GetRole :one
SELECT * FROM roles WHERE id = @id;

-- name: CreateRole :one
INSERT INTO roles (node_id, slug, name, permissions) VALUES (@node_id, @slug, @name, @permissions) RETURNING *;

-- name: UpdateRole :one
UPDATE roles SET name = @name, permissions = @permissions WHERE id = @id RETURNING *;

-- name: DeleteRole :exec
DELETE FROM roles WHERE id = @id;

-- name: CountRoleBindings :one
SELECT count(*) FROM bindings WHERE role_type = 'role' AND role_id = @role_id::text;
