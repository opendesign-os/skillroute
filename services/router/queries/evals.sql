-- name: InsertEval :one
INSERT INTO evals (dataset, cases, config, catalog, model, passed, report)
VALUES (@dataset, @cases::bigint, @config, @catalog, @model, @passed, @report)
RETURNING *;

-- name: Evals :many
SELECT * FROM evals
WHERE @after::bigint = 0 OR id < @after::bigint
ORDER BY id DESC
LIMIT @count::bigint;

-- name: Eval :one
SELECT * FROM evals WHERE id = $1;

-- name: Baseline :one
SELECT * FROM evals WHERE dataset = $1 AND passed ORDER BY id DESC LIMIT 1;

-- name: Adoption :one
SELECT coalesce(sum(adopted)::float8 / nullif(sum(recommended), 0), 0)::float8
FROM usage
WHERE day >= @since::date;
