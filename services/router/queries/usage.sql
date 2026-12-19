-- name: Claim :one
SELECT pg_try_advisory_xact_lock(@key::bigint);

-- name: Summary :one
SELECT created_at FROM summaries;

-- name: Summarized :exec
INSERT INTO summaries (created_at) VALUES (@created_at::timestamptz)
ON CONFLICT (id) DO UPDATE SET created_at = excluded.created_at;

-- name: Earliest :one
SELECT coalesce(least((SELECT min(created_at) FROM traces), (SELECT min(created_at) FROM calls)), now())::timestamptz;

-- name: ClearUsage :exec
DELETE FROM usage WHERE day = @day::date;

-- name: ClearRivals :exec
DELETE FROM rivals WHERE day = @day::date;

-- name: SummarizeUsage :exec
INSERT INTO usage (day, node_id, skill_uri, harness, entrypoint, candidates, recommended, adopted, loaded, read, helpful, unhelpful)
SELECT @day::date,
  CASE WHEN nlevel(n.path) > 1 THEN subpath(n.path, 1, 1)::text::bigint ELSE n.id END,
  f.skill_uri, f.harness, f.entrypoint,
  sum(f.candidates), sum(f.recommended), sum(f.adopted), sum(f.loaded), sum(f.read), sum(f.helpful), sum(f.unhelpful)
FROM facts f
JOIN nodes n ON n.id = f.node_id
WHERE f.created_at >= @since::timestamptz AND f.created_at < @until::timestamptz
GROUP BY 2, f.skill_uri, f.harness, f.entrypoint;

-- name: SummarizeRivals :exec
INSERT INTO rivals (day, first, second, together)
SELECT @day::date, x.skill_uri, y.skill_uri, count(x.trace_id)
FROM traces t
JOIN trace_candidates x ON x.trace_id = t.id AND x.position < 5
JOIN trace_candidates y ON y.trace_id = t.id AND y.position < 5 AND x.skill_uri < y.skill_uri
WHERE t.created_at >= @since::timestamptz AND t.created_at < @until::timestamptz
GROUP BY x.skill_uri, y.skill_uri;

-- name: ExpireTraces :exec
DELETE FROM traces WHERE created_at < @before::timestamptz;

-- name: ExpireOutcomes :exec
DELETE FROM outcomes WHERE created_at < @before::timestamptz;

-- name: SkillUsage :many
SELECT u.skill_uri::text AS uri, s.id, s.node_id, s.visibility,
  sum(u.candidates)::bigint AS candidates,
  sum(u.recommended)::bigint AS recommended,
  sum(u.adopted)::bigint AS adopted,
  sum(u.helpful)::bigint AS helpful,
  sum(u.unhelpful)::bigint AS unhelpful
FROM usage u
JOIN skills s ON s.uri = u.skill_uri
JOIN nodes sn ON sn.id = s.node_id
JOIN nodes tn ON tn.id = u.node_id
WHERE u.day >= @since::date
  AND (@namespace::text = '' OR starts_with(u.skill_uri, @namespace::text))
  AND (@everything::boolean OR ((sn.type <> 'personal' AND sn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[])) OR tn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]))
    AND NOT (sn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[]) OR tn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[])))
GROUP BY u.skill_uri, s.id, s.node_id, s.visibility
ORDER BY 1;

-- name: Rivals :many
SELECT r.first::text AS source, r.second::text AS target, sum(r.together)::bigint AS together,
  a.id AS source_id, a.node_id AS source_node, a.visibility AS source_visibility,
  b.id AS target_id, b.node_id AS target_node, b.visibility AS target_visibility
FROM rivals r
JOIN skills a ON a.uri = r.first
JOIN skills b ON b.uri = r.second
WHERE r.day >= @since::date
  AND (@namespace::text = '' OR starts_with(a.uri, @namespace::text) OR starts_with(b.uri, @namespace::text))
GROUP BY r.first, r.second, a.id, a.node_id, a.visibility, b.id, b.node_id, b.visibility
HAVING sum(r.together) >= @least::bigint
ORDER BY 3 DESC, 1, 2;

-- name: Relations :many
WITH links AS (
  SELECT s.uri AS source, r.target, 'requires'::text AS kind, 1::float8 AS weight
  FROM skills s JOIN entries e ON e.skill_uri = s.uri CROSS JOIN unnest(e.requires) AS r(target)
  UNION ALL
  SELECT s.uri, s.successor, 'successor', 1::float8 FROM skills s WHERE s.successor IS NOT NULL
  UNION ALL
  SELECT s.uri, d->>'uri', 'duplicate', (d->>'similarity')::float8
  FROM skills s
  JOIN channels c ON c.skill_uri = s.uri AND c.name = 'stable'
  JOIN reviews w ON w.skill_uri = s.uri AND w.version_id = c.version_id AND w.kind = 'duplicates'
  CROSS JOIN jsonb_array_elements(coalesce(w.detail->'duplicates', '[]')) AS d
)
SELECT l.source::text AS source, l.target::text AS target, l.kind::text AS kind, l.weight::float8 AS weight,
  a.id AS source_id, a.node_id AS source_node, a.visibility AS source_visibility,
  b.id AS target_id, b.node_id AS target_node, b.visibility AS target_visibility
FROM links l
JOIN skills a ON a.uri = l.source
JOIN skills b ON b.uri = l.target
WHERE @namespace::text = '' OR starts_with(l.source, @namespace::text) OR starts_with(l.target, @namespace::text)
ORDER BY 3, 1, 2;

-- name: UsageCounts :many
SELECT (u.day >= @since::date)::boolean AS current,
  GROUPING(date_trunc(@bucket::text, u.day::timestamp)::date, CASE WHEN @by::text = 'harness' THEN coalesce(u.harness, '') WHEN @by::text = 'entrypoint' THEN u.entrypoint ELSE u.skill_uri END)::int AS level,
  coalesce(date_trunc(@bucket::text, u.day::timestamp)::date, 'epoch'::date)::date AS start,
  coalesce(CASE WHEN @by::text = 'harness' THEN coalesce(u.harness, '') WHEN @by::text = 'entrypoint' THEN u.entrypoint ELSE u.skill_uri END, '')::text AS key,
  sum(u.candidates)::bigint AS candidates,
  sum(u.recommended)::bigint AS recommended,
  sum(u.adopted)::bigint AS adopted,
  sum(u.loaded)::bigint AS loaded,
  sum(u.read)::bigint AS read,
  sum(u.helpful)::bigint AS helpful,
  sum(u.unhelpful)::bigint AS unhelpful
FROM usage u
JOIN nodes tn ON tn.id = u.node_id
LEFT JOIN skills s ON s.uri = u.skill_uri
LEFT JOIN nodes sn ON sn.id = s.node_id
WHERE u.day >= @previous::date AND u.day < @until::date
  AND (@everything::boolean OR coalesce((sn.type <> 'personal' AND sn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[])) OR tn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]), false)
    AND NOT coalesce(sn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[]) OR tn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[]), false))
  AND (@skill::text = '' OR u.skill_uri LIKE @skill::text)
  AND (@source::text = '' OR CASE WHEN sn.type = 'personal' THEN 'personal' WHEN subpath(sn.path, 0, least(nlevel(sn.path), 2))::text = @tenant::text THEN 'tenant' WHEN s.visibility = 'public' THEN 'public' ELSE 'shared' END = @source::text)
  AND (@entrypoint::text = '' OR u.entrypoint = @entrypoint::text)
GROUP BY GROUPING SETS (
  ((u.day >= @since::date)),
  ((u.day >= @since::date), date_trunc(@bucket::text, u.day::timestamp)::date),
  ((u.day >= @since::date), CASE WHEN @by::text = 'harness' THEN coalesce(u.harness, '') WHEN @by::text = 'entrypoint' THEN u.entrypoint ELSE u.skill_uri END)
);

-- name: UsageMembers :many
SELECT (c.created_at >= @since::timestamptz)::boolean AS current,
  GROUPING(date_trunc(@bucket::text, c.created_at AT TIME ZONE 'UTC')::date, CASE WHEN @by::text = 'harness' THEN coalesce(c.harness, '') WHEN @by::text = 'entrypoint' THEN c.entrypoint ELSE c.skill_uri END)::int AS level,
  coalesce(date_trunc(@bucket::text, c.created_at AT TIME ZONE 'UTC')::date, 'epoch'::date)::date AS start,
  coalesce(CASE WHEN @by::text = 'harness' THEN coalesce(c.harness, '') WHEN @by::text = 'entrypoint' THEN c.entrypoint ELSE c.skill_uri END, '')::text AS key,
  count(DISTINCT c.member_id)::bigint AS members
FROM calls c
JOIN nodes n ON n.id = c.node_id
LEFT JOIN skills s ON s.uri = c.skill_uri
LEFT JOIN nodes sn ON sn.id = s.node_id
WHERE c.method = 'read' AND c.outcome = 'ok'
  AND c.created_at >= @previous::timestamptz AND c.created_at < @until::timestamptz
  AND (@everything::boolean OR coalesce((sn.type <> 'personal' AND sn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[])) OR subpath(n.path, 0, least(nlevel(n.path), 2)) <@ ANY (sqlc.arg(nodes)::text[]::ltree[]), false)
    AND NOT coalesce(sn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[]) OR subpath(n.path, 0, least(nlevel(n.path), 2)) <@ ANY (sqlc.arg(denied)::text[]::ltree[]), false))
  AND (@skill::text = '' OR c.skill_uri LIKE @skill::text)
  AND (@source::text = '' OR CASE WHEN sn.type = 'personal' THEN 'personal' WHEN subpath(sn.path, 0, least(nlevel(sn.path), 2))::text = @tenant::text THEN 'tenant' WHEN s.visibility = 'public' THEN 'public' ELSE 'shared' END = @source::text)
  AND (@entrypoint::text = '' OR c.entrypoint = @entrypoint::text)
GROUP BY GROUPING SETS (
  ((c.created_at >= @since::timestamptz)),
  ((c.created_at >= @since::timestamptz), date_trunc(@bucket::text, c.created_at AT TIME ZONE 'UTC')::date),
  ((c.created_at >= @since::timestamptz), CASE WHEN @by::text = 'harness' THEN coalesce(c.harness, '') WHEN @by::text = 'entrypoint' THEN c.entrypoint ELSE c.skill_uri END)
);

-- name: UsageGroups :many
SELECT ms.group_id::text AS key,
  sum(f.candidates)::bigint AS candidates,
  sum(f.recommended)::bigint AS recommended,
  sum(f.adopted)::bigint AS adopted,
  sum(f.loaded)::bigint AS loaded,
  sum(f.read)::bigint AS read,
  sum(f.helpful)::bigint AS helpful,
  sum(f.unhelpful)::bigint AS unhelpful,
  count(DISTINCT f.member_id) FILTER (WHERE f.loaded > 0 OR f.read > 0)::bigint AS members
FROM facts f
JOIN memberships ms ON ms.member_id = f.member_id
JOIN nodes n ON n.id = f.node_id
LEFT JOIN skills s ON s.uri = f.skill_uri
LEFT JOIN nodes sn ON sn.id = s.node_id
WHERE f.created_at >= @since::timestamptz AND f.created_at < @until::timestamptz
  AND (@everything::boolean OR coalesce((sn.type <> 'personal' AND sn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[])) OR subpath(n.path, 0, least(nlevel(n.path), 2)) <@ ANY (sqlc.arg(nodes)::text[]::ltree[]), false)
    AND NOT coalesce(sn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[]) OR subpath(n.path, 0, least(nlevel(n.path), 2)) <@ ANY (sqlc.arg(denied)::text[]::ltree[]), false))
  AND (@skill::text = '' OR f.skill_uri LIKE @skill::text)
  AND (@source::text = '' OR CASE WHEN sn.type = 'personal' THEN 'personal' WHEN subpath(sn.path, 0, least(nlevel(sn.path), 2))::text = @tenant::text THEN 'tenant' WHEN s.visibility = 'public' THEN 'public' ELSE 'shared' END = @source::text)
  AND (@entrypoint::text = '' OR f.entrypoint = @entrypoint::text)
GROUP BY ms.group_id
HAVING count(DISTINCT f.member_id) >= @least::bigint
ORDER BY 1;

-- name: UsagePeople :many
SELECT f.member_id::text AS key,
  sum(f.candidates)::bigint AS candidates,
  sum(f.recommended)::bigint AS recommended,
  sum(f.adopted)::bigint AS adopted,
  sum(f.loaded)::bigint AS loaded,
  sum(f.read)::bigint AS read,
  sum(f.helpful)::bigint AS helpful,
  sum(f.unhelpful)::bigint AS unhelpful,
  1::bigint AS members
FROM facts f
JOIN nodes n ON n.id = f.node_id
JOIN members m ON m.id = f.member_id
JOIN nodes mn ON mn.id = m.node_id
LEFT JOIN skills s ON s.uri = f.skill_uri
LEFT JOIN nodes sn ON sn.id = s.node_id
WHERE f.created_at >= @since::timestamptz AND f.created_at < @until::timestamptz
  AND (@everything::boolean OR coalesce((n.type <> 'personal' AND n.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]))
      OR mn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[])
      OR m.path <@ ANY (sqlc.arg(chains)::text[]::ltree[])
      OR f.member_id::text = ANY (@members::text[]), false)
    AND NOT coalesce(n.path <@ ANY (sqlc.arg(denied)::text[]::ltree[])
      OR mn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[])
      OR m.path <@ ANY (sqlc.arg(barred)::text[]::ltree[])
      OR f.member_id::text = ANY (@excluded::text[]), false))
  AND (@skill::text = '' OR f.skill_uri LIKE @skill::text)
  AND (@source::text = '' OR CASE WHEN sn.type = 'personal' THEN 'personal' WHEN subpath(sn.path, 0, least(nlevel(sn.path), 2))::text = @tenant::text THEN 'tenant' WHEN s.visibility = 'public' THEN 'public' ELSE 'shared' END = @source::text)
  AND (@entrypoint::text = '' OR f.entrypoint = @entrypoint::text)
GROUP BY f.member_id
ORDER BY 1;

-- name: Totals :many
SELECT skill_uri::text AS uri, sum(recommended)::bigint AS recommended, sum(adopted)::bigint AS adopted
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
WHERE t.created_at >= @since::timestamptz
GROUP BY t.id, t.request, t.context
ORDER BY t.id;
