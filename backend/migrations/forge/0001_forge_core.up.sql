-- forge_db greenfield DDL = migration_plan.md §6 (R8 增量已并入).
CREATE TABLE forge_jobs (
  id             uuid PRIMARY KEY,
  account_id     uuid NOT NULL,
  spec           jsonb NOT NULL,
  status         text NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','queued','forging','done','failed','rejected')),
  reservation_id uuid,
  skill_id       uuid,
  fail_reason    text,
  queued_at      timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_forge_jobs_account ON forge_jobs (account_id, created_at DESC);
CREATE INDEX ix_forge_jobs_reservation ON forge_jobs (reservation_id);

CREATE TABLE forge_steps (
  id          uuid PRIMARY KEY,
  job_id      uuid NOT NULL REFERENCES forge_jobs(id) ON DELETE CASCADE,
  step        text NOT NULL
              CHECK (step IN ('wind','reserve','fire','earth','engrave','water','void','escalate','fail_release')),
  state       text NOT NULL CHECK (state IN ('started','ok','error')),
  detail      jsonb,
  at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_forge_steps_job ON forge_steps (job_id, at);

CREATE TABLE skills (
  id            uuid PRIMARY KEY,
  account_id    uuid NOT NULL,
  forge_job_id  uuid NOT NULL REFERENCES forge_jobs(id) ON DELETE RESTRICT,
  name          text NOT NULL,
  version       text NOT NULL,
  manifest      jsonb NOT NULL,
  artifact_ref  text NOT NULL,
  doc_status    text NOT NULL DEFAULT 'pending'
                CHECK (doc_status IN ('complete','pending')),
  bundle_state  text NOT NULL DEFAULT 'nail_only'
                CHECK (bundle_state IN ('nail_only','full','degraded')),
  publish_state text NOT NULL DEFAULT 'unpublished'
                CHECK (publish_state IN ('unpublished','published')),
  list_price    numeric(38,8),
  list_currency text CHECK (list_currency IN ('CNY','USDT')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_published_has_price CHECK (publish_state <> 'published' OR list_price IS NOT NULL)
);
CREATE INDEX ix_skills_owner ON skills (account_id, created_at DESC);
CREATE INDEX ix_skills_published ON skills (publish_state) WHERE publish_state = 'published';
CREATE UNIQUE INDEX uq_skills_artifact ON skills (artifact_ref);

CREATE TABLE forge_commit_intents (
  forge_id       uuid PRIMARY KEY REFERENCES forge_jobs(id) ON DELETE RESTRICT,
  reservation_id uuid NOT NULL,
  action         text NOT NULL CHECK (action IN ('commit','commit_free')),
  skill_payload  jsonb NOT NULL,
  skills_landed  boolean NOT NULL DEFAULT false,
  committed_at   timestamptz NOT NULL DEFAULT now(),
  landed_at      timestamptz
);
CREATE INDEX ix_commit_intents_unlanded ON forge_commit_intents (committed_at)
  WHERE skills_landed = false;

CREATE TABLE idempotency_keys (
  key           text PRIMARY KEY,
  endpoint      text NOT NULL,
  account_id    uuid NOT NULL,
  request_hash  text NOT NULL,
  response      jsonb,
  created_at    timestamptz NOT NULL DEFAULT now(),
  expires_at    timestamptz NOT NULL
);
CREATE INDEX ix_idem_keys_expiry ON idempotency_keys (expires_at);

CREATE TABLE outbox (
  id            uuid PRIMARY KEY,
  aggregate_id  uuid NOT NULL,
  event_type    text NOT NULL,
  payload       jsonb NOT NULL,
  occurred_at   timestamptz NOT NULL DEFAULT now(),
  sent_at       timestamptz
);
CREATE INDEX ix_outbox_unsent ON outbox (occurred_at) WHERE sent_at IS NULL;

CREATE TABLE dead_events (
  id           uuid PRIMARY KEY,
  stream       text,
  subject      text,
  event_id     uuid,
  event_type   text,
  payload      jsonb,
  error        text,
  deliveries   int,
  dead_at      timestamptz DEFAULT now(),
  replayed_at  timestamptz
);
