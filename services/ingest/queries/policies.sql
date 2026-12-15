-- name: Policies :many
SELECT coalesce(r.prefix, '')::text AS prefix, coalesce(r.review, '')::text AS review
FROM unnest(@paths::text[]) WITH ORDINALITY AS p(path, position)
LEFT JOIN LATERAL (
  SELECT prefix, review FROM policies
  WHERE starts_with(p.path || '/', policies.prefix || '/')
  ORDER BY char_length(policies.prefix) DESC
  LIMIT 1
) r ON true
ORDER BY p.position;

-- name: SetPolicy :exec
INSERT INTO policies (prefix, review) VALUES ($1, $2) ON CONFLICT (prefix) DO UPDATE SET review = excluded.review;
