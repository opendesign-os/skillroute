-- name: InsertTrace :exec
INSERT INTO traces (id, harness, caller, request, context, decision, fallback, timings, config, catalog)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: InsertCandidates :copyfrom
INSERT INTO trace_candidates (trace_id, position, skill_uri, version_id, reason, ranks, fused, score, probability, selected)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: InsertOutcome :exec
INSERT INTO outcomes (trace_id, skill_uri, used, helpful, source) VALUES ($1, $2, $3, $4, $5);
