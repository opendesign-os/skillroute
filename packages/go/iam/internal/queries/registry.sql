-- name: PublishRegistry :exec
INSERT INTO registry (document) VALUES (@document)
ON CONFLICT (id) DO UPDATE SET document = excluded.document WHERE registry.document IS DISTINCT FROM excluded.document;
