-- name: InsertTrace :exec
INSERT INTO traces (id, request, context) VALUES ($1, $2, $3);

-- name: InsertCandidates :copyfrom
INSERT INTO trace_candidates (trace_id, position, skill_uri, selected) VALUES ($1, $2, $3, $4);

-- name: InsertOutcome :exec
INSERT INTO outcomes (trace_id, skill_uri, used, helpful) VALUES ($1, $2, $3, $4);
