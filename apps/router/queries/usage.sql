-- name: Claim :one
SELECT pg_try_advisory_xact_lock(@key::bigint);

-- name: Summarized :one
SELECT coalesce(max(day), (coalesce(min(t.at), now()) AT TIME ZONE 'UTC')::date)::date
FROM usage FULL JOIN (SELECT min(at) AS at FROM traces) t ON false;

-- name: ClearUsage :exec
DELETE FROM usage WHERE day = @target::date;

-- name: ClearRivals :exec
DELETE FROM rivals WHERE day = @target::date;

-- name: SummarizeUsage :exec
INSERT INTO usage (day, skill_uri, candidates, recommended, loaded, helpful, unhelpful)
SELECT b.day, c.skill_uri,
  count(c.trace_id),
  count(c.trace_id) FILTER (WHERE c.selected),
  count(c.trace_id) FILTER (WHERE c.selected AND EXISTS (SELECT 1 FROM outcomes o WHERE o.trace_id = c.trace_id AND o.skill_uri = c.skill_uri AND o.used)),
  count(c.trace_id) FILTER (WHERE EXISTS (SELECT 1 FROM outcomes o WHERE o.trace_id = c.trace_id AND o.skill_uri = c.skill_uri AND o.helpful)),
  count(c.trace_id) FILTER (WHERE EXISTS (SELECT 1 FROM outcomes o WHERE o.trace_id = c.trace_id AND o.skill_uri = c.skill_uri AND NOT o.helpful))
FROM (SELECT @target::date AS day) b
JOIN traces t ON t.at >= b.day::timestamp AT TIME ZONE 'UTC' AND t.at < (b.day + 1)::timestamp AT TIME ZONE 'UTC'
JOIN trace_candidates c ON c.trace_id = t.id
GROUP BY b.day, c.skill_uri;

-- name: SummarizeRivals :exec
INSERT INTO rivals (day, first, second, together)
SELECT b.day, x.skill_uri, y.skill_uri, count(x.trace_id)
FROM (SELECT @target::date AS day) b
JOIN traces t ON t.at >= b.day::timestamp AT TIME ZONE 'UTC' AND t.at < (b.day + 1)::timestamp AT TIME ZONE 'UTC'
JOIN trace_candidates x ON x.trace_id = t.id AND x.position < 5
JOIN trace_candidates y ON y.trace_id = t.id AND y.position < 5 AND x.skill_uri < y.skill_uri
GROUP BY b.day, x.skill_uri, y.skill_uri;

-- name: ExpireTraces :exec
DELETE FROM traces WHERE at < @before::timestamptz;

-- name: ExpireOutcomes :exec
DELETE FROM outcomes WHERE at < @before::timestamptz;

-- name: Usage :many
SELECT u.skill_uri::text AS uri,
  sum(u.candidates)::bigint AS candidates,
  sum(u.recommended)::bigint AS recommended,
  sum(u.loaded)::bigint AS loaded,
  sum(u.helpful)::bigint AS helpful,
  sum(u.unhelpful)::bigint AS unhelpful
FROM usage u
JOIN skills s ON s.uri = u.skill_uri
WHERE u.day >= @since::date
  AND (@namespace::text = '' OR starts_with(s.uri, @namespace::text))
  AND (s.visibility = 'public'
    OR s.owner = @caller::text
    OR (s.visibility = 'internal' AND s.owner = ANY(@orgs::text[]))
    OR @everything::bool
    OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(s.uri || '/', p.path)))
GROUP BY u.skill_uri
ORDER BY 1;

-- name: Rivals :many
SELECT r.first::text AS source, r.second::text AS target, sum(r.together)::bigint AS together
FROM rivals r
JOIN skills a ON a.uri = r.first
JOIN skills b ON b.uri = r.second
WHERE r.day >= @since::date
  AND (@namespace::text = '' OR starts_with(a.uri, @namespace::text) OR starts_with(b.uri, @namespace::text))
  AND (a.visibility = 'public' OR a.owner = @caller::text OR (a.visibility = 'internal' AND a.owner = ANY(@orgs::text[])) OR @everything::bool
    OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(a.uri || '/', p.path)))
  AND (b.visibility = 'public' OR b.owner = @caller::text OR (b.visibility = 'internal' AND b.owner = ANY(@orgs::text[])) OR @everything::bool
    OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(b.uri || '/', p.path)))
GROUP BY r.first, r.second
HAVING sum(r.together) >= @least::bigint
ORDER BY 3 DESC, 1, 2
LIMIT 500;

-- name: Relations :many
WITH visible AS (
  SELECT s.uri, s.successor
  FROM skills s
  WHERE s.visibility = 'public'
    OR s.owner = @caller::text
    OR (s.visibility = 'internal' AND s.owner = ANY(@orgs::text[]))
    OR @everything::bool
    OR EXISTS (SELECT 1 FROM unnest(@paths::text[]) AS p(path) WHERE starts_with(s.uri || '/', p.path))
), links AS (
  SELECT v.uri AS source, r.target, 'requires' AS kind, 1::float8 AS weight
  FROM visible v JOIN entries e ON e.skill_uri = v.uri CROSS JOIN unnest(e.requires) AS r(target)
  UNION ALL
  SELECT v.uri, v.successor, 'successor', 1::float8 FROM visible v WHERE v.successor IS NOT NULL
  UNION ALL
  SELECT v.uri, d->>'uri', 'duplicate', (d->>'similarity')::float8
  FROM visible v
  JOIN channels c ON c.skill_uri = v.uri AND c.name = 'stable'
  JOIN reviews w ON w.skill_uri = v.uri AND w.version_id = c.version_id AND w.kind = 'duplicates'
  CROSS JOIN jsonb_array_elements(coalesce(w.detail->'duplicates', '[]')) AS d
)
SELECT l.source::text AS source, l.target::text AS target, l.kind::text AS kind, l.weight::float8 AS weight
FROM links l
JOIN visible t ON t.uri = l.target
WHERE @namespace::text = '' OR starts_with(l.source, @namespace::text) OR starts_with(l.target, @namespace::text)
ORDER BY 3, 1, 2;

-- name: Totals :many
SELECT skill_uri::text AS uri, sum(recommended)::bigint AS recommended, sum(loaded)::bigint AS loaded
FROM usage
WHERE day >= @since::date
GROUP BY skill_uri
ORDER BY 1;

-- name: Labels :many
SELECT t.id, t.request, t.context,
  coalesce(array_agg(DISTINCT c.skill_uri) FILTER (WHERE c.selected), '{}')::text[] AS recommended,
  coalesce(array_agg(DISTINCT o.skill_uri) FILTER (WHERE o.used AND o.helpful IS NOT false), '{}')::text[] AS used
FROM traces t
LEFT JOIN trace_candidates c ON c.trace_id = t.id
LEFT JOIN outcomes o ON o.trace_id = t.id
WHERE t.at >= @since::timestamptz
GROUP BY t.id, t.request, t.context
ORDER BY t.id;
