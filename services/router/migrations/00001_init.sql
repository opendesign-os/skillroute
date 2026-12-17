-- +goose Up
CREATE TABLE traces (
  id         text PRIMARY KEY,
  created_at timestamptz NOT NULL DEFAULT now(),
  request    text NOT NULL,
  context    jsonb NOT NULL,
  decision   text NOT NULL,
  fallback   text,
  timings    jsonb NOT NULL,
  config     text NOT NULL,
  catalog    bigint NOT NULL
);
CREATE INDEX traces_created ON traces (created_at);

CREATE TABLE trace_candidates (
  trace_id    text NOT NULL REFERENCES traces (id) ON DELETE CASCADE,
  position    int NOT NULL,
  skill_uri   text NOT NULL,
  version_id  text NOT NULL,
  reason      text NOT NULL,
  ranks       jsonb NOT NULL,
  fused       real NOT NULL,
  score       real,
  probability real,
  selected    boolean NOT NULL,
  PRIMARY KEY (trace_id, position)
);

CREATE TABLE outcomes (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  trace_id   text NOT NULL,
  skill_uri  text NOT NULL,
  used       boolean NOT NULL,
  helpful    boolean,
  source     text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outcomes_trace ON outcomes (trace_id);
CREATE INDEX outcomes_created ON outcomes (created_at);

CREATE TABLE calls (
  id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  created_at     timestamptz NOT NULL,
  node_id        bigint NOT NULL,
  member_id      uuid,
  principal_type text NOT NULL,
  principal_id   text,
  client         text,
  harness        text,
  source         text NOT NULL,
  method         text NOT NULL,
  skill_uri      text,
  version_id     text,
  paths          text[] NOT NULL DEFAULT '{}',
  outcome        text,
  reason         text,
  trace_id       text,
  count          integer NOT NULL
);
CREATE INDEX calls_node ON calls (node_id, id);
CREATE INDEX calls_member ON calls (member_id, id);
CREATE INDEX calls_skill ON calls (skill_uri text_pattern_ops, id);
CREATE INDEX calls_trace ON calls (trace_id) WHERE trace_id IS NOT NULL;
CREATE INDEX calls_created ON calls (created_at);

CREATE VIEW facts AS
SELECT t.created_at, r.node_id, r.member_id, r.harness, c.skill_uri,
  1 AS candidates,
  c.selected::int AS recommended,
  (c.selected AND EXISTS (SELECT 1 FROM outcomes o WHERE o.trace_id = c.trace_id AND o.skill_uri = c.skill_uri AND o.used))::int AS adopted,
  0 AS loaded,
  0 AS read,
  (EXISTS (SELECT 1 FROM outcomes o WHERE o.trace_id = c.trace_id AND o.skill_uri = c.skill_uri AND o.helpful))::int AS helpful,
  (EXISTS (SELECT 1 FROM outcomes o WHERE o.trace_id = c.trace_id AND o.skill_uri = c.skill_uri AND NOT o.helpful))::int AS unhelpful
FROM traces t
JOIN trace_candidates c ON c.trace_id = t.id
JOIN calls r ON r.trace_id = t.id AND r.method = 'route'
UNION ALL
SELECT c.created_at, c.node_id, c.member_id, c.harness, c.skill_uri,
  0, 0, 0,
  CASE WHEN c.paths = '{SKILL.md}' THEN c.count ELSE 0 END,
  CASE WHEN c.paths = '{SKILL.md}' THEN 0 ELSE c.count END,
  0, 0
FROM calls c
WHERE c.method = 'read' AND c.outcome = 'ok';

CREATE TABLE usage (
  day         date NOT NULL,
  node_id     bigint NOT NULL,
  skill_uri   text NOT NULL,
  harness     text,
  candidates  bigint NOT NULL,
  recommended bigint NOT NULL,
  adopted     bigint NOT NULL,
  loaded      bigint NOT NULL,
  read        bigint NOT NULL,
  helpful     bigint NOT NULL,
  unhelpful   bigint NOT NULL,
  members     bigint NOT NULL,
  UNIQUE NULLS NOT DISTINCT (day, node_id, skill_uri, harness)
);
CREATE INDEX usage_skill ON usage (skill_uri, day);

CREATE TABLE rivals (
  day      date NOT NULL,
  first    text NOT NULL,
  second   text NOT NULL,
  together bigint NOT NULL,
  PRIMARY KEY (day, first, second)
);

CREATE TABLE summaries (
  id         boolean PRIMARY KEY DEFAULT true CHECK (id),
  created_at timestamptz NOT NULL
);

CREATE TABLE evals (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  created_at timestamptz NOT NULL DEFAULT now(),
  dataset    text NOT NULL,
  cases      integer NOT NULL,
  config     text NOT NULL,
  catalog    bigint NOT NULL,
  model      text NOT NULL,
  passed     boolean NOT NULL,
  report     jsonb NOT NULL
);
