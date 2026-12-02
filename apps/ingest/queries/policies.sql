-- name: Policy :one
SELECT * FROM policies WHERE starts_with($1::text || '/', prefix || '/') ORDER BY char_length(prefix) DESC LIMIT 1;

-- name: SetPolicy :exec
INSERT INTO policies (prefix, review) VALUES ($1, $2) ON CONFLICT (prefix) DO UPDATE SET review = excluded.review;
