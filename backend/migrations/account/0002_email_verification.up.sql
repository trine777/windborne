CREATE TABLE email_verification_challenges (
  id           uuid PRIMARY KEY,
  email        text NOT NULL,
  code_hash    text NOT NULL UNIQUE,
  purpose      text NOT NULL CHECK (purpose IN ('register_verify')),
  issued_at    timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL,
  attempts     integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  consumed_at  timestamptz,
  request_ip   text NOT NULL DEFAULT ''
);
CREATE INDEX ix_email_verification_latest ON email_verification_challenges (email, purpose, issued_at DESC);
CREATE INDEX ix_email_verification_ip ON email_verification_challenges (request_ip, issued_at DESC);
CREATE INDEX ix_email_verification_expiry ON email_verification_challenges (expires_at);
