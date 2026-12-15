-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION visible(skill skills, caller text, orgs text[], everything boolean, paths text[]) RETURNS boolean
LANGUAGE sql STABLE
AS $$ SELECT skill.visibility = 'public' OR skill.owner = caller OR (skill.visibility = 'internal' AND skill.owner = ANY (orgs)) OR everything OR (skill.uri || '/') ^@ ANY (paths) $$;
-- +goose StatementEnd
