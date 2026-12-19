-- +goose Up
CREATE TABLE skills (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uri        text NOT NULL UNIQUE,
  node_id    bigint NOT NULL REFERENCES nodes (id),
  owner      text NOT NULL GENERATED ALWAYS AS (CASE WHEN split_part(uri, '/', 4) LIKE '~%' THEN split_part(uri, '/', 3) || '/' || split_part(uri, '/', 4) ELSE split_part(uri, '/', 3) END) STORED,
  visibility text NOT NULL DEFAULT 'private',
  requested  text,
  status     text NOT NULL DEFAULT 'active',
  listed     boolean NOT NULL DEFAULT false,
  successor  text REFERENCES skills (uri) ON UPDATE CASCADE ON DELETE SET NULL,
  overrides  jsonb NOT NULL DEFAULT '{}'
);
CREATE INDEX skills_node ON skills (node_id);
CREATE INDEX skills_owner ON skills (owner);

CREATE TABLE versions (
  skill_uri  text NOT NULL REFERENCES skills (uri) ON UPDATE CASCADE ON DELETE CASCADE,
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
  FOREIGN KEY (skill_uri, version_id) REFERENCES versions (skill_uri, id) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX files_digest ON files (digest);

CREATE TABLE blobs (
  owner      text NOT NULL,
  digest     text NOT NULL,
  used_at    timestamptz NOT NULL DEFAULT now(),
  revoked_at timestamptz,
  deleted_at timestamptz,
  PRIMARY KEY (owner, digest)
);

CREATE TABLE channels (
  skill_uri  text NOT NULL REFERENCES skills (uri) ON UPDATE CASCADE ON DELETE CASCADE,
  name       text NOT NULL,
  version_id text NOT NULL,
  PRIMARY KEY (skill_uri, name),
  FOREIGN KEY (skill_uri, version_id) REFERENCES versions (skill_uri, id) ON UPDATE CASCADE
);

CREATE TABLE sources (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  kind         text NOT NULL,
  location     jsonb NOT NULL,
  node_id      bigint NOT NULL REFERENCES nodes (id),
  channel      text NOT NULL,
  revision     text,
  error        text,
  synced_at    timestamptz,
  requested_at timestamptz,
  started_at   timestamptz,
  UNIQUE (kind, location)
);
CREATE INDEX sources_node ON sources (node_id);

CREATE TABLE reviews (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  skill_uri  text NOT NULL REFERENCES skills (uri) ON UPDATE CASCADE ON DELETE CASCADE,
  version_id text NOT NULL,
  kind       text NOT NULL,
  verdict    text NOT NULL,
  detail     jsonb NOT NULL,
  created_by text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (skill_uri, version_id) REFERENCES versions (skill_uri, id) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX reviews_version ON reviews (skill_uri, version_id);

CREATE TABLE availability (
  id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  node_id        bigint NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
  principal_type text NOT NULL,
  principal_id   text NOT NULL,
  target_type    text NOT NULL,
  target_id      text NOT NULL,
  tier           text NOT NULL,
  UNIQUE (node_id, principal_type, principal_id, target_type, target_id)
);
CREATE INDEX availability_target ON availability (target_type, target_id);

CREATE TABLE events (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  created_at timestamptz NOT NULL DEFAULT now(),
  action     text NOT NULL,
  skill_uri  text,
  version_id text,
  node_id    bigint,
  detail     jsonb
);

CREATE TABLE entries (
  skill_uri   text PRIMARY KEY REFERENCES skills (uri) ON UPDATE CASCADE ON DELETE CASCADE,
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
