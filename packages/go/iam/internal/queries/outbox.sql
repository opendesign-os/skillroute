-- name: InsertOutbox :one
INSERT INTO outbox (action, node_id, object_type, object_id, details) VALUES (@action, sqlc.narg(node_id), @object_type, @object_id, @details) RETURNING id;

-- name: PruneOutbox :exec
DELETE FROM outbox WHERE created_at < now() - interval '30 days';

-- name: Lock :exec
SELECT pg_advisory_xact_lock(@key::bigint);

-- name: TryLock :one
SELECT pg_try_advisory_lock(@key::bigint);

-- name: Notify :exec
SELECT pg_notify(@channel::text, @payload::text);
