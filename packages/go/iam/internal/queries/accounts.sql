-- name: SessionAccount :one
SELECT u.id, u.email, u.name, coalesce(u.username, '') AS username, u.email_verified
FROM session s JOIN "user" u ON u.id = s.user_id
WHERE s.token = @token AND s.expires_at > now() AT TIME ZONE 'UTC';

-- name: GetAccount :one
SELECT id, email, name, coalesce(username, '') AS username FROM "user" WHERE id = @id;

-- name: FindAccount :one
SELECT id, email, name, coalesce(username, '') AS username FROM "user" WHERE email = @email;

-- name: ListSigningKeys :many
SELECT id, public_key, coalesce(alg, '') AS alg FROM jwks WHERE expires_at IS NULL OR expires_at > now() - interval '30 days';

-- name: GetInstallation :one
SELECT tenant_id FROM installation;

-- name: ClaimInstallation :one
UPDATE installation SET tenant_id = @tenant_id WHERE tenant_id IS NULL RETURNING tenant_id;

-- name: CreateImpersonation :one
INSERT INTO impersonations (id, digest, member_id, actor_id, expires_at) VALUES (@id, @digest, @member_id, @actor_id, @expires_at) RETURNING *;

-- name: GetImpersonation :one
SELECT * FROM impersonations WHERE id = @id;

-- name: LatestImpersonation :one
SELECT * FROM impersonations WHERE member_id = @member_id AND actor_id = @actor_id ORDER BY created_at DESC LIMIT 1;

-- name: DeleteImpersonation :exec
DELETE FROM impersonations WHERE id = @id;

-- name: PruneImpersonations :exec
DELETE FROM impersonations WHERE created_at < now() - interval '1 day';
