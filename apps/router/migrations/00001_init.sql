-- +goose Up
CREATE TABLE traces (
  id       text PRIMARY KEY,
  at       timestamptz NOT NULL DEFAULT now(),
  harness  text,
  caller   text NOT NULL,
  request  text NOT NULL,
  context  jsonb NOT NULL,
  decision text NOT NULL,
  fallback text,
  timings  jsonb NOT NULL,
  config   text NOT NULL,
  catalog  bigint NOT NULL
);

CREATE TABLE trace_candidates (
  trace_id   text NOT NULL REFERENCES traces (id) ON DELETE CASCADE,
  position   int NOT NULL,
  skill_uri  text NOT NULL,
  version_id text NOT NULL,
  reason     text NOT NULL,
  ranks      jsonb NOT NULL,
  fused      real NOT NULL,
  score      real,
  p          real,
  selected   boolean NOT NULL,
  PRIMARY KEY (trace_id, position)
);

CREATE TABLE outcomes (
  id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  trace_id  text NOT NULL,
  skill_uri text NOT NULL,
  used      boolean NOT NULL,
  helpful   boolean,
  source    text NOT NULL,
  at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE usage (
  day         date NOT NULL,
  skill_uri   text NOT NULL,
  candidates  bigint NOT NULL,
  recommended bigint NOT NULL,
  loaded      bigint NOT NULL,
  helpful     bigint NOT NULL,
  unhelpful   bigint NOT NULL,
  PRIMARY KEY (day, skill_uri)
);

CREATE TABLE rivals (
  day      date NOT NULL,
  first    text NOT NULL,
  second   text NOT NULL,
  together bigint NOT NULL,
  PRIMARY KEY (day, first, second)
);

CREATE TABLE evals (
  id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  at      timestamptz NOT NULL DEFAULT now(),
  dataset text NOT NULL,
  cases   integer NOT NULL,
  config  text NOT NULL,
  catalog bigint NOT NULL,
  model   text NOT NULL,
  passed  boolean NOT NULL,
  report  jsonb NOT NULL
);
