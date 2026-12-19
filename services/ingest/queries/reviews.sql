-- name: Reviews :many
SELECT * FROM reviews WHERE skill_uri = $1 AND version_id = $2 ORDER BY id;

-- name: PlatformApproved :one
SELECT EXISTS (
  SELECT 1 FROM reviews
  WHERE skill_uri = @skill_uri AND version_id = @version_id AND kind = 'platform' AND verdict = 'approved'
);

-- name: InsertReview :exec
INSERT INTO reviews (skill_uri, version_id, kind, verdict, detail, created_by) VALUES ($1, $2, $3, $4, $5, $6);

-- name: Certified :many
SELECT DISTINCT version_id FROM reviews
WHERE skill_uri = $1 AND kind = 'platform' AND verdict = 'approved'
ORDER BY version_id;
