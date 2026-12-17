-- name: ChainSettings :many
SELECT DISTINCT ON (s.name) s.name, s.node_id, s.value
FROM settings s JOIN nodes n ON n.id = s.node_id
WHERE n.path @> sqlc.arg(path)::text::ltree
ORDER BY s.name, nlevel(n.path) DESC;

-- name: PutSetting :exec
INSERT INTO settings (node_id, name, value) VALUES (@node_id, @name, @value) ON CONFLICT (node_id, name) DO UPDATE SET value = excluded.value;

-- name: DeleteSetting :execrows
DELETE FROM settings WHERE node_id = @node_id AND name = @name;
