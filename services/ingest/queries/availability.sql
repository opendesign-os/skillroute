-- name: Rules :many
SELECT sqlc.embed(a), coalesce(s.uri, '')::text AS uri, coalesce(s.visibility, '')::text AS visibility, coalesce(n.path::text, '')::text AS path
FROM availability a
LEFT JOIN skills s ON a.target_type = 'skill' AND s.id::text = a.target_id
LEFT JOIN nodes n ON n.id = s.node_id
WHERE a.node_id = @tenant AND (a.principal_type <> 'member' OR a.principal_id = @member::text)
ORDER BY a.id;

-- name: Rule :one
SELECT * FROM availability WHERE id = $1;

-- name: PutRule :one
INSERT INTO availability (node_id, principal_type, principal_id, target_type, target_id, tier)
VALUES (@node_id, @principal_type, @principal_id, @target_type, @target_id, @tier)
ON CONFLICT (node_id, principal_type, principal_id, target_type, target_id) DO UPDATE SET tier = excluded.tier
RETURNING *;

-- name: DeleteRule :exec
DELETE FROM availability WHERE id = $1;

-- name: DeleteTargetRules :exec
DELETE FROM availability WHERE target_type = @target_type AND target_id = @target_id;