-- admin_db core (admin_console_spec §4): user feedback + idempotency floor.
CREATE TABLE feedback (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  category    text NOT NULL DEFAULT 'general'
              CHECK (category IN ('general','bug','billing','feature','abuse')),
  content     text NOT NULL CHECK (char_length(content) BETWEEN 1 AND 4000),
  contact     text CHECK (char_length(contact) <= 200),
  status      text NOT NULL DEFAULT 'new'
              CHECK (status IN ('new','triaged','resolved')),
  admin_note  text,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_feedback_cursor ON feedback (created_at DESC, id DESC);
CREATE INDEX ix_feedback_status ON feedback (status, created_at DESC);

-- Same shape as every other service (api_spec §0, 24h window).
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
