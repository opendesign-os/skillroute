-- name: Entry :one
SELECT * FROM entries WHERE skill_uri = $1;

-- name: SaveEntry :exec
INSERT INTO entries (skill_uri, version_id, description, headings, triggers, summary, body, domain, tags, requires, questions, os, commands)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (skill_uri) DO UPDATE SET
  version_id = excluded.version_id,
  description = excluded.description,
  headings = excluded.headings,
  triggers = excluded.triggers,
  summary = excluded.summary,
  body = excluded.body,
  domain = excluded.domain,
  tags = excluded.tags,
  requires = excluded.requires,
  questions = excluded.questions,
  os = excluded.os,
  commands = excluded.commands;

-- name: DeleteEntry :execrows
DELETE FROM entries WHERE skill_uri = $1;
