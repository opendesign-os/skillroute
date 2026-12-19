-- name: InsertAudit :one
INSERT INTO audits (node_id, member_id, principal_type, principal_id, client, address, action, object_type, object_id, outcome, details)
VALUES (@node_id, sqlc.narg(member_id), @principal_type, sqlc.narg(principal_id), sqlc.narg(client), sqlc.narg(address), @action, sqlc.narg(object_type), sqlc.narg(object_id), @outcome, @details)
RETURNING id;

-- name: ListAudits :many
SELECT sqlc.embed(a), coalesce(nullif(mu.name, ''), mb.email, '')::text AS member_name, coalesce(nullif(pu.name, ''), pb.email, '')::text AS principal_name
FROM audits a
LEFT JOIN nodes n ON n.id = a.node_id
LEFT JOIN members mb ON mb.id = a.member_id
LEFT JOIN "user" mu ON mu.id = mb.account_id
LEFT JOIN members pb ON a.principal_type = 'member' AND pb.id::text = a.principal_id
LEFT JOIN "user" pu ON pu.id = pb.account_id
WHERE (@everything::boolean OR n.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]) OR (@self::text <> '' AND a.member_id::text = @self::text))
  AND (@member_id::text = '' OR a.member_id::text = @member_id::text)
  AND (@account_id::text = '' OR a.member_id IN (SELECT m.id FROM members m WHERE m.account_id = @account_id::text))
  AND (@principal_type::text = '' OR a.principal_type = @principal_type::text)
  AND (@principal_id::text = '' OR a.principal_id = @principal_id::text)
  AND (@client::text = '' OR a.client = @client::text)
  AND (@action::text = '' OR a.action = @action::text OR a.action LIKE @action::text || '.%')
  AND (@object_type::text = '' OR a.object_type = @object_type::text)
  AND (@object_id::text = '' OR a.object_id = @object_id::text OR a.object_id LIKE @object_id::text || '/%')
  AND (@outcome::text = '' OR a.outcome = @outcome::text)
  AND a.created_at >= @since::timestamptz AND a.created_at < @until::timestamptz
  AND (@after::bigint = 0 OR (@ascending::boolean AND a.id > @after::bigint) OR (NOT @ascending::boolean AND a.id < @after::bigint))
ORDER BY CASE WHEN @ascending::boolean THEN a.id END ASC, CASE WHEN NOT @ascending::boolean THEN a.id END DESC
LIMIT @count;

-- name: FacetAudits :many
WITH matched AS (
  SELECT a.* FROM audits a LEFT JOIN nodes n ON n.id = a.node_id
  WHERE (@everything::boolean OR n.path <@ ANY (sqlc.arg(nodes)::text[]::ltree[]) OR (@self::text <> '' AND a.member_id::text = @self::text))
    AND (@member_id::text = '' OR a.member_id::text = @member_id::text)
    AND (@account_id::text = '' OR a.member_id IN (SELECT m.id FROM members m WHERE m.account_id = @account_id::text))
    AND (@principal_type::text = '' OR a.principal_type = @principal_type::text)
    AND (@principal_id::text = '' OR a.principal_id = @principal_id::text)
    AND (@client::text = '' OR a.client = @client::text)
    AND (@action::text = '' OR a.action = @action::text OR a.action LIKE @action::text || '.%')
    AND (@object_type::text = '' OR a.object_type = @object_type::text)
    AND (@object_id::text = '' OR a.object_id = @object_id::text OR a.object_id LIKE @object_id::text || '/%')
    AND (@outcome::text = '' OR a.outcome = @outcome::text)
    AND a.created_at >= @since::timestamptz AND a.created_at < @until::timestamptz
)
SELECT 'action'::text AS field, action AS value, ''::text AS label, count(*) AS total FROM matched GROUP BY action
UNION ALL SELECT 'outcome', outcome, '', count(*) FROM matched GROUP BY outcome
UNION ALL SELECT 'principal_type', principal_type, '', count(*) FROM matched GROUP BY principal_type
UNION ALL SELECT 'member_id', coalesce(matched.member_id::text, ''), coalesce(nullif(mu.name, ''), mb.email, ''), count(*)
  FROM matched LEFT JOIN members mb ON mb.id = matched.member_id LEFT JOIN "user" mu ON mu.id = mb.account_id
  GROUP BY matched.member_id, mb.email, mu.name
UNION ALL SELECT 'client', coalesce(client, ''), '', count(*) FROM matched GROUP BY client
UNION ALL SELECT 'object_type', coalesce(object_type, ''), '', count(*) FROM matched GROUP BY object_type
UNION ALL SELECT 'time', to_char(date_trunc(@bucket::text, created_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), '', count(*) FROM matched GROUP BY 2;

-- name: MaintainAudits :exec
SELECT audits_maintain();

-- name: Lock :exec
SELECT pg_advisory_xact_lock(@key::bigint);

-- name: Notify :exec
SELECT pg_notify(@channel::text, @payload::text);
