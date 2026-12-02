-- +goose Up
CREATE TABLE skills (
  uri        text PRIMARY KEY,
  owner      text NOT NULL GENERATED ALWAYS AS (split_part(uri, '/', 3)) STORED,
  visibility text NOT NULL DEFAULT 'private',
  requested  text,
  status     text NOT NULL DEFAULT 'active',
  listed     boolean NOT NULL DEFAULT false,
  successor  text REFERENCES skills (uri),
  overrides  jsonb NOT NULL DEFAULT '{}'
);
CREATE INDEX skills_owner ON skills (owner);

CREATE TABLE versions (
  skill_uri  text NOT NULL REFERENCES skills (uri),
  id         text NOT NULL,
  label      text,
  state      text NOT NULL DEFAULT 'draft',
  source     jsonb NOT NULL,
  annotation jsonb,
  created_by text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (skill_uri, id),
  UNIQUE (skill_uri, label)
);
CREATE INDEX versions_state ON versions (state, created_at);
CREATE INDEX versions_id ON versions (id);

CREATE TABLE files (
  skill_uri  text NOT NULL,
  version_id text NOT NULL,
  path       text NOT NULL,
  digest     text NOT NULL,
  size       bigint NOT NULL,
  PRIMARY KEY (skill_uri, version_id, path),
  FOREIGN KEY (skill_uri, version_id) REFERENCES versions (skill_uri, id) ON DELETE CASCADE
);
CREATE INDEX files_digest ON files (digest);

CREATE TABLE blobs (
  owner   text NOT NULL,
  digest  text NOT NULL,
  used_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (owner, digest)
);

CREATE TABLE channels (
  skill_uri  text NOT NULL REFERENCES skills (uri),
  name       text NOT NULL,
  version_id text NOT NULL,
  PRIMARY KEY (skill_uri, name),
  FOREIGN KEY (skill_uri, version_id) REFERENCES versions (skill_uri, id)
);

CREATE TABLE sources (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  kind         text NOT NULL,
  location     jsonb NOT NULL,
  namespace    text NOT NULL,
  channel      text NOT NULL,
  revision     text,
  error        text,
  synced_at    timestamptz,
  requested_at timestamptz,
  started_at   timestamptz,
  UNIQUE (kind, location)
);

CREATE TABLE grants (
  prefix    text NOT NULL,
  principal text NOT NULL,
  role      text NOT NULL,
  PRIMARY KEY (prefix, principal)
);
CREATE INDEX grants_principal ON grants (principal);

CREATE TABLE policies (
  prefix text PRIMARY KEY,
  review text NOT NULL
);

CREATE TABLE reviews (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  skill_uri  text NOT NULL REFERENCES skills (uri),
  version_id text,
  kind       text NOT NULL,
  verdict    text NOT NULL,
  detail     jsonb NOT NULL,
  actor      text NOT NULL,
  at         timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (skill_uri, version_id) REFERENCES versions (skill_uri, id) ON DELETE CASCADE
);
CREATE INDEX reviews_version ON reviews (skill_uri, version_id);

CREATE TABLE events (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  at         timestamptz NOT NULL DEFAULT now(),
  actor      text NOT NULL,
  action     text NOT NULL,
  skill_uri  text,
  version_id text,
  detail     jsonb
);
CREATE INDEX events_skill ON events (skill_uri, id);

CREATE TABLE entries (
  skill_uri   text PRIMARY KEY REFERENCES skills (uri),
  version_id  text NOT NULL,
  description text NOT NULL,
  headings    text NOT NULL,
  triggers    text NOT NULL,
  summary     text NOT NULL,
  body        text NOT NULL,
  domain      text NOT NULL,
  tags        text[] NOT NULL,
  requires    text[] NOT NULL,
  questions   text[] NOT NULL,
  os          text[] NOT NULL,
  commands    text[] NOT NULL
);
