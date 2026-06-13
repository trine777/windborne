CREATE TABLE accounts (
  id          uuid PRIMARY KEY,
  status      text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE identities (
  id           uuid PRIMARY KEY,
  account_id   uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  provider     text NOT NULL CHECK (provider IN ('account','wallet','wechat')),
  provider_uid text NOT NULL,
  union_id     text,
  linked_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_identity_provider UNIQUE (provider, provider_uid)
);
CREATE INDEX ix_identities_account ON identities (account_id);

CREATE TABLE credentials (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  kind        text NOT NULL DEFAULT 'password' CHECK (kind IN ('password')),
  hash        text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_credentials_account ON credentials (account_id);
CREATE UNIQUE INDEX uq_credential_password ON credentials (account_id) WHERE kind = 'password';

CREATE TABLE wallets (
  account_id        uuid PRIMARY KEY,
  balance           bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),
  reserved          bigint NOT NULL DEFAULT 0 CHECK (reserved >= 0 AND reserved <= balance),
  free_forge_quota  integer NOT NULL DEFAULT 1 CHECK (free_forge_quota >= 0),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE credit_ledger (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  delta       bigint NOT NULL,
  reason      text NOT NULL,
  ref_no      text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_ledger_acct_ref UNIQUE (account_id, ref_no)
);
CREATE INDEX ix_ledger_account_created ON credit_ledger (account_id, created_at DESC);

CREATE TABLE reservations (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  amount      bigint NOT NULL CHECK (amount >= 0),
  kind        text NOT NULL DEFAULT 'paid' CHECK (kind IN ('paid','free')),
  ref_no      text NOT NULL,
  state       text NOT NULL DEFAULT 'held' CHECK (state IN ('held','committed','released')),
  expires_at  timestamptz NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_reservation_acct_ref UNIQUE (account_id, ref_no)
);
CREATE INDEX ix_reservations_sweep ON reservations (state, expires_at) WHERE state = 'held';

CREATE TABLE nonces (
  address      text NOT NULL,
  nonce        text NOT NULL,
  issued_at    timestamptz NOT NULL DEFAULT now(),
  consumed_at  timestamptz,
  expires_at   timestamptz NOT NULL,
  CONSTRAINT pk_nonce PRIMARY KEY (address, nonce)
);
CREATE INDEX ix_nonces_expiry ON nonces (expires_at);

CREATE TABLE outbox (
  id            uuid PRIMARY KEY,
  aggregate_id  uuid NOT NULL,
  event_type    text NOT NULL,
  payload       jsonb NOT NULL,
  occurred_at   timestamptz NOT NULL DEFAULT now(),
  sent_at       timestamptz
);
CREATE INDEX ix_outbox_unsent ON outbox (occurred_at) WHERE sent_at IS NULL;

CREATE TABLE refresh_tokens (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  family_id   uuid NOT NULL,
  token_hash  text NOT NULL,
  issued_at   timestamptz NOT NULL DEFAULT now(),
  expires_at  timestamptz NOT NULL,
  rotated_to  uuid,
  revoked_at  timestamptz,
  CONSTRAINT uq_refresh_hash UNIQUE (token_hash)
);
CREATE INDEX ix_refresh_account ON refresh_tokens (account_id, expires_at);
CREATE INDEX ix_refresh_family ON refresh_tokens (family_id) WHERE revoked_at IS NULL;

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

CREATE TABLE one_time_tokens (
  id           uuid PRIMARY KEY,
  account_id   uuid NOT NULL,
  token_hash   text NOT NULL UNIQUE,
  purpose      text NOT NULL CHECK (purpose IN ('password_reset')),
  issued_at    timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL,
  consumed_at  timestamptz
);
CREATE INDEX ix_ott_expiry ON one_time_tokens (expires_at);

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
