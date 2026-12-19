-- name: InsertCalls :copyfrom
INSERT INTO calls (created_at, node_id, member_id, principal_type, principal_id, client, harness, source, entrypoint, method, skill_uri, version_id, paths, outcome, reason, trace_id, count)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17);

-- name: ListCalls :many
SELECT c.id, c.created_at, coalesce(c.member_id::text, '')::text AS member_id, c.principal_type, c.principal_id, c.client, c.harness, c.source, c.entrypoint, c.method,
  c.skill_uri, c.version_id, c.paths, c.outcome,
  coalesce(CASE WHEN @everything::boolean OR subpath(n.path, 0, least(nlevel(n.path), 2)) = ANY (sqlc.arg(tenants)::text[]::ltree[]) THEN c.reason END, '')::text AS reason,
  c.trace_id, c.count
FROM calls c
JOIN nodes n ON n.id = c.node_id
LEFT JOIN members m ON m.id = c.member_id
LEFT JOIN nodes mn ON mn.id = m.node_id
WHERE (@everything::boolean OR coalesce((n.type <> 'personal' AND n.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]))
      OR mn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[])
      OR m.path <@ ANY (sqlc.arg(chains)::text[]::ltree[])
      OR c.member_id::text = ANY (@members::text[]), false)
    AND NOT coalesce(n.path <@ ANY (sqlc.arg(denied)::text[]::ltree[])
      OR mn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[])
      OR m.path <@ ANY (sqlc.arg(barred)::text[]::ltree[])
      OR c.member_id::text = ANY (@excluded::text[]), false))
  AND (@member_id::text = '' OR c.member_id::text = @member_id::text)
  AND (@skill::text = '' OR c.skill_uri LIKE @skill::text)
  AND (@harness::text = '' OR c.harness = @harness::text)
  AND (@client::text = '' OR c.client = @client::text)
  AND (@method::text = '' OR c.method = @method::text)
  AND (@outcome::text = '' OR c.outcome = @outcome::text)
  AND (@source::text = '' OR c.source = @source::text)
  AND (@entrypoint::text = '' OR c.entrypoint = @entrypoint::text)
  AND c.created_at >= @since::timestamptz AND c.created_at < @until::timestamptz
  AND (@after::bigint = 0 OR (@ascending::boolean AND c.id > @after::bigint) OR (NOT @ascending::boolean AND c.id < @after::bigint))
ORDER BY CASE WHEN @ascending::boolean THEN c.id END ASC, CASE WHEN NOT @ascending::boolean THEN c.id END DESC
LIMIT @count::bigint;

-- name: FacetCalls :many
WITH matched AS (
  SELECT c.method, c.outcome, c.source, c.entrypoint, c.harness, c.client, c.member_id, c.skill_uri, c.created_at, c.count
  FROM calls c
  JOIN nodes n ON n.id = c.node_id
  LEFT JOIN members m ON m.id = c.member_id
  LEFT JOIN nodes mn ON mn.id = m.node_id
  WHERE (@everything::boolean OR coalesce((n.type <> 'personal' AND n.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]))
        OR mn.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[])
        OR m.path <@ ANY (sqlc.arg(chains)::text[]::ltree[])
        OR c.member_id::text = ANY (@members::text[]), false)
      AND NOT coalesce(n.path <@ ANY (sqlc.arg(denied)::text[]::ltree[])
        OR mn.path <@ ANY (sqlc.arg(denied)::text[]::ltree[])
        OR m.path <@ ANY (sqlc.arg(barred)::text[]::ltree[])
        OR c.member_id::text = ANY (@excluded::text[]), false))
    AND (@member_id::text = '' OR c.member_id::text = @member_id::text)
    AND (@skill::text = '' OR c.skill_uri LIKE @skill::text)
    AND (@harness::text = '' OR c.harness = @harness::text)
    AND (@client::text = '' OR c.client = @client::text)
    AND (@method::text = '' OR c.method = @method::text)
    AND (@outcome::text = '' OR c.outcome = @outcome::text)
    AND (@source::text = '' OR c.source = @source::text)
    AND (@entrypoint::text = '' OR c.entrypoint = @entrypoint::text)
    AND c.created_at >= @since::timestamptz AND c.created_at < @until::timestamptz
)
SELECT 'method'::text AS field, method::text AS value, ''::text AS outcome, sum(count)::bigint AS total FROM matched GROUP BY method
UNION ALL SELECT 'outcome', coalesce(outcome, ''), '', sum(count)::bigint FROM matched GROUP BY outcome
UNION ALL SELECT 'source', source, '', sum(count)::bigint FROM matched GROUP BY source
UNION ALL SELECT 'entrypoint', coalesce(entrypoint, ''), '', sum(count)::bigint FROM matched GROUP BY entrypoint
UNION ALL SELECT 'harness', coalesce(harness, ''), '', sum(count)::bigint FROM matched GROUP BY harness
UNION ALL SELECT 'client', coalesce(client, ''), '', sum(count)::bigint FROM matched GROUP BY client
UNION ALL SELECT 'member_id', coalesce(member_id::text, ''), '', sum(count)::bigint FROM matched GROUP BY member_id
UNION ALL SELECT 'skill_uri', coalesce(skill_uri, ''), '', sum(count)::bigint FROM matched GROUP BY skill_uri
UNION ALL SELECT 'time', to_char(date_trunc(@bucket::text, created_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), coalesce(outcome, ''), sum(count)::bigint FROM matched GROUP BY 2, 3;

-- name: ExpireCalls :exec
DELETE FROM calls c USING nodes n
WHERE n.id = c.node_id
  AND subpath(n.path, 0, least(nlevel(n.path), 2)) = sqlc.arg(tenant)::text::ltree
  AND c.created_at < @before::timestamptz;
