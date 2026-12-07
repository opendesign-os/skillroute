-- name: Prefixes :many
SELECT owner::text AS prefix FROM skills
UNION SELECT prefix FROM grants
UNION SELECT prefix FROM policies WHERE prefix <> ''
ORDER BY 1;

-- name: Counts :many
SELECT p.prefix::text AS prefix,
  (SELECT count(*) FROM skills s WHERE starts_with(s.uri || '/', 'skill://' || p.prefix || '/'))::bigint AS skills,
  (SELECT count(*) FROM grants g WHERE starts_with(g.prefix || '/', p.prefix || '/'))::bigint AS grants
FROM unnest(@prefixes::text[]) AS p(prefix)
ORDER BY 1;
