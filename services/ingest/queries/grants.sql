-- name: GrantsFor :many
SELECT * FROM grants WHERE principal = ANY($1::text[]) ORDER BY prefix, principal;

-- name: GrantsAround :many
SELECT * FROM grants
WHERE starts_with(prefix || '/', $1::text || '/') OR starts_with($1::text || '/', prefix || '/')
ORDER BY prefix, principal;

-- name: SetGrant :exec
INSERT INTO grants (prefix, principal, role) VALUES ($1, $2, $3)
ON CONFLICT (prefix, principal) DO UPDATE SET role = excluded.role;

-- name: DeleteGrant :execrows
DELETE FROM grants WHERE prefix = $1 AND principal = $2;
