-- name: KnownBlobs :many
SELECT digest FROM blobs WHERE owner = @owner AND digest = ANY(@digests::text[]);

-- name: TouchBlobs :exec
INSERT INTO blobs (owner, digest) SELECT @owner::text, unnest(@digests::text[])
ON CONFLICT (owner, digest) DO UPDATE SET used_at = now();

-- name: Barred :many
SELECT digest, (revoked_at IS NOT NULL)::boolean AS revoked FROM blobs
WHERE owner = @owner AND digest = ANY(@digests::text[]) AND (revoked_at IS NOT NULL OR deleted_at IS NOT NULL)
ORDER BY digest;

-- name: RevokeBlob :exec
INSERT INTO blobs (owner, digest, revoked_at) VALUES (@owner, @digest, now())
ON CONFLICT (owner, digest) DO UPDATE SET revoked_at = now();

-- name: EraseBlob :exec
INSERT INTO blobs (owner, digest, deleted_at) VALUES (@owner, @digest, now())
ON CONFLICT (owner, digest) DO UPDATE SET deleted_at = now();

-- name: Referencing :many
SELECT DISTINCT f.skill_uri, f.version_id FROM files f JOIN skills s ON s.uri = f.skill_uri
WHERE s.owner = @owner AND f.digest = @digest
ORDER BY f.skill_uri, f.version_id;

-- name: Orphan :one
SELECT b.* FROM blobs b
WHERE b.used_at < $1
  AND b.revoked_at IS NULL
  AND b.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM files f JOIN skills s ON s.uri = f.skill_uri WHERE s.owner = b.owner AND f.digest = b.digest)
  AND NOT EXISTS (SELECT 1 FROM versions v JOIN skills s ON s.uri = v.skill_uri WHERE s.owner = b.owner AND v.id = b.digest)
ORDER BY b.owner, b.digest
LIMIT 1
FOR UPDATE OF b SKIP LOCKED;

-- name: DeleteBlob :exec
DELETE FROM blobs WHERE owner = $1 AND digest = $2;
